// Command webphone serves the unified-communications web app: the SIP call
// island, SMS/MMS threads, fax, voicemail, history, contacts and settings —
// one binary, one page, one login against the PBX directory.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/larsartmann/httputil"

	"github.com/larsartmann/webphone/internal/app"
	"github.com/larsartmann/webphone/internal/authwiring"
	"github.com/larsartmann/webphone/internal/config"
	"github.com/larsartmann/webphone/internal/cqrs"
	"github.com/larsartmann/webphone/internal/errwrap"
	"github.com/larsartmann/webphone/internal/userauth"
)

// main reports and exits: run()'s designed errors render the five-part
// operator contract and exit 1 (bootreport.go); a panic escaping run()
// renders the block plus the trace and exits 2. Taxonomy + copy:
// docs/error-contract.md, "Boot surface".
func main() {
	if err := run(); err != nil {
		reportBootFailure(err)
	}
}

// propagatef is the ONE home for startup wiring's family-neutral
// wraps (family-adoption train, 2026-09-30): each run() step wraps an
// inner error whose family varies by cause (config mistakes are
// Rejections, storage failures Infrastructure), so a fixed-family
// wrap here would clobber the constructor's classification. The inner
// error owns the family; this only adds context. The product is the
// typed bootStepError — an unclassified bootError — so the report's
// classifier treats it as transparent and walks through to the cause.
func propagatef(format string, args ...any) *bootStepError {
	return &bootStepError{err: errwrap.Errorf(format, args...)}
}

// bootStepError is propagatef's product: boot context around an inner
// error whose family (if any) stays authoritative. Unclassified on
// purpose — bootreport's classifier walks through it.
type bootStepError struct {
	err error
}

func (e *bootStepError) Error() string { return e.err.Error() }

func (e *bootStepError) Unwrap() error { return e.err }

// staticBootError is a designed one-shot refusal with a fixed message
// (no cause to wrap, no family to propagate): the bootError class owns
// the five-part operator surface, so the text is the whole error.
type staticBootError string

func (e staticBootError) Error() string { return string(e) }

// enrollPasskey serves the `-enroll-passkey <email>` one-shot: it must
// run under the SAME config and data dir as the server, registers the
// account idempotently and mints the one-time token INTO THE JOURNAL
// the server verifies from (system.db — the P7 unification removed the
// readmodels engine from the server, so the old readmodels.db mint
// split-brained CLI-mint from server-verify: the stack's enroll-verify
// VM check caught it as a fresh-token 503). The printed URL names the
// first configured origin; the token itself is single-use and expires
// after userauth.EnrollTokenTTL.
func enrollPasskey(email string) error {
	cfg, err := config.Load()
	if err != nil {
		return bootErr(bootConfigInvalid, propagatef("load config: %w", err))
	}
	if !cfg.Auth.Passkey.Enabled() {
		return bootErr(bootConfigInvalid, staticBootError("passkey mode is not configured (auth.passkey.*) — enable and map the email before enrolling"))
	}
	if _, mapped := cfg.Auth.Passkey.Users[email]; !mapped {
		return bootErr(bootConfigInvalid, staticBootError(fmt.Sprintf("email %q is not mapped in auth.passkey.users — add it to the config first", email)))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	sys, err := cqrs.NewEnrollSystem(ctx, filepath.Join(cfg.DataDir, "system.db"))
	if err != nil {
		return propagatef("open enroll journal: %w", err)
	}
	defer func() {
		if err := sys.Close(); err != nil {
			slog.Warn("enroll system shutdown failed after enrollment", "error", err)
		}
	}()
	svc, err := userauth.New(ctx, authwiring.PasskeyRuntime(cfg.Auth.Passkey, cfg.Identities), cfg.DataDir, cqrs.NewEnrollTokens(sys), slog.Default())
	if err != nil {
		return propagatef("open identity store: %w", err)
	}
	defer func() {
		if err := svc.Shutdown(); err != nil {
			slog.Warn("identity store shutdown failed after enrollment", "error", err)
		}
	}()
	userID, err := svc.Register(ctx, email)
	if err != nil {
		return propagatef("register %s: %w", email, err)
	}
	token, err := svc.MintEnrollToken(ctx, email, userID)
	if err != nil {
		return propagatef("mint enrollment token: %w", err)
	}
	fmt.Printf("Passkey enrollment link for %s (single use, expires after %s):\n\n  %s/enroll?token=%s\n\nOpen it in a browser on a device you carry, then follow the passkey prompt.\n", email, userauth.EnrollTokenTTL, cfg.Auth.Passkey.RPOrigins[0], token)
	return nil
}

func run() error {
	// First-registered defer runs last: a panic from ANY boot step (or
	// from the defers below) still lands in the operator report.
	defer recoverBootPanic()
	// The one-shot enrollment surface runs BEFORE any server wiring:
	// `webphone -enroll-passkey lars@example.com` opens the same
	// identity store the server uses, registers the account if needed
	// and prints a 15-minute one-time enrollment link (D5: the operator
	// is the identity authority; no self-serve email round-trip).
	if len(os.Args) >= 3 && os.Args[1] == "-enroll-passkey" {
		return enrollPasskey(os.Args[2])
	}
	// The catalog one-shot renders the eventcatalog export tree and
	// exits — same pre-server slot as enrollment: neither touches the
	// app composition root.
	if len(os.Args) >= 2 && os.Args[1] == "catalog" {
		return runCatalog(os.Args[2:])
	}
	// The wire-contracts one-shot renders the machine-to-machine lanes
	// (hooks, gateway receipt, SSE) as AsyncAPI and exits — same
	// pre-server slot as the catalog export.
	if len(os.Args) >= 2 && os.Args[1] == "contracts" {
		return runContracts(os.Args[2:])
	}
	// The export-legacy one-shot is the §5 DROP-window safety tool:
	// dump the legacy contacts table read-only (sha256 + count header)
	// or classify it against the journal projection (-check exits
	// nonzero while legacy-only rows lack written confirmations).
	if len(os.Args) >= 2 && os.Args[1] == "export-legacy" {
		return runExportLegacy(os.Args[2:])
	}
	cfg, err := config.Load()
	if err != nil {
		return bootErr(bootConfigInvalid, propagatef("load config: %w", err))
	}
	slog.Info("webphone starting",
		"addr", cfg.Addr, "dataDir", cfg.DataDir, "gateway", string(cfg.Gateway.Mode))
	// Operators must SEE the fronting shape at boot: an empty list pair is
	// the exact configuration that 403s every browser login behind a
	// TLS-terminating proxy (hosts only, never secret material).
	slog.Info("csrf fronting",
		"trustedProxies", len(cfg.CSRF.TrustedProxies), "trustedOrigins", cfg.CSRF.TrustedOrigins)
	// Login honesty: with a phone API configured, POST /api/session
	// verifies the submitted credentials against the PBX directory and
	// fails closed (401/502). Without one (loopback dev), logins are
	// unverified by construction — operators must see that state.
	if cfg.PhoneAPIURL == "" {
		slog.Warn("pbx credential verification disabled (no phone_api_url configured; logins are not verified)")
	} else {
		slog.Info("pbx credential verification", "mode", "enforced")
	}
	// CRM integration visibility: off is the default and fine; on means
	// caller names in tabs and post-call journal entries in the CRM.
	if cfg.CRM.URL != "" {
		slog.Info("crm integration", "mode", "enabled", "url", cfg.CRM.URL)
	}
	if cfg.Dashboard.Enable {
		slog.Info("health dashboard", "mode", "enabled", "path", "/health")
	}
	// Passkey mode visibility: on means the login card's front door is
	// the email + WebAuthn ceremony (extension login stays as
	// break-glass); off is the default and logs nothing — the login
	// card is byte-shaped like the pre-passkey one.
	if cfg.Auth.Passkey.Enabled() {
		slog.Info("passkey auth",
			"mode", "enabled", "rpid", cfg.Auth.Passkey.RPID, "users", len(cfg.Auth.Passkey.Users))
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// The container (internal/app) owns object lifetime: every service,
	// the go-health probe over the container's health-checkable
	// services, and the optional dashboard.
	application, err := app.New(cfg, slog.Default())
	if err != nil {
		return propagatef("build app: %w", err)
	}
	if err := application.Start(ctx); err != nil {
		// Start can fail PARTWAY (a rejected chat-network config after
		// the cqrs workers and the probe came up): the container
		// cascade must still run — same shape as the listener-failure
		// path below (DO-2: every do.New() reaches a Shutdown).
		return bootJoin(bootErr(bootGeneric, propagatef("start app: %w", err)), application.Shutdown())
	}

	// httputil.Server owns the lifecycle — the same tested primitive the
	// cqrs-htmx setup bundle's RunHandler wraps (footprint train
	// 2026-09-30: the setup ADOPTION measured +10.4 MB / +68.2% binary
	// delta and failed the recorded go/no-go gate, so the bundle stays
	// rejected; the lifecycle value rides the wrapper's own dependency).
	// SSE-safe timeout set: ReadHeaderTimeout bounds slowloris, IdleTimeout
	// reaps dead keep-alives, NO Read/Write deadlines — SSE streams outlive
	// any fixed deadline. The 30s shutdown budget covers the SSE hub drain.
	httpServer, err := httputil.NewServer(httputil.ServerConfig{
		Addr:              cfg.Addr,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
		ShutdownTimeout:   30 * time.Second,
	}, application.Handler)
	if err != nil {
		return bootJoin(bootErr(bootListen, err), application.Shutdown())
	}

	slog.Info("listening", "addr", cfg.Addr)
	errCh := httpServer.Start()

	select {
	case err := <-errCh:
		return bootJoin(bootErr(bootListen, propagatef("serve: %w", err)), application.Shutdown())
	case <-ctx.Done():
		slog.Info("shutting down")
		// Order matters: the SSE hubs close FIRST (every live /events
		// handler returns the moment its subscriber channel closes, so an
		// open tab cannot hold the drain for the full 30s budget), THEN
		// the HTTP drain finishes the remaining in-flight responses, THEN
		// the container closes the dashboard pusher and the SQLite handle.
		application.Hubs.Shutdown()
		if err := httpServer.Shutdown(context.WithoutCancel(ctx)); err != nil {
			return bootJoin(propagatef("http shutdown: %w", err), application.Shutdown())
		}
		return application.Shutdown()
	}
}

// bootJoinError aggregates independently-stamped boot failures (the
// listener's verdict plus the app container's shutdown verdict). It
// reproduces errors.Join's message format (one line per cause, nils
// dropped) and traversal (Unwrap() []error), so the boot report's
// AsType classifier finds the tagged bootError inside exactly as
// before.
type bootJoinError struct {
	errs []error
}

func (e *bootJoinError) Error() string {
	switch len(e.errs) {
	case 0:
		return ""
	case 1:
		return e.errs[0].Error()
	}
	var b strings.Builder
	for i, err := range e.errs {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(err.Error())
	}
	return b.String()
}

func (e *bootJoinError) Unwrap() []error { return e.errs }

// bootJoin aggregates boot failures, dropping nils like errors.Join;
// an all-nil input answers nil.
func bootJoin(errs ...error) error {
	kept := make([]error, 0, len(errs))
	for _, err := range errs {
		if err != nil {
			kept = append(kept, err)
		}
	}
	if len(kept) == 0 {
		return nil
	}
	return &bootJoinError{errs: kept}
}
