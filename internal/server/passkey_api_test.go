// Passkey handler tests: the HTTP surface's gates — mode-off 404s, the
// uniform anti-enumeration 401, the finish→session mint (the one place
// a passkey becomes a webphone session), and the one-time enroll token
// burn. The identity layer runs with the deterministic stub provider
// (see internal/userauth tests), so every ceremony succeeds and the
// HANDLER's mapping is what's under test.
package server

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"encoding/json/jsontext"

	identitymodel "github.com/larsartmann/cqrs-htmx/identity-model/v4"
	"github.com/larsartmann/webphone/internal/authmap"
	"github.com/larsartmann/webphone/internal/config"
	"github.com/larsartmann/webphone/internal/cqrs"
	"github.com/larsartmann/webphone/internal/domain"
	"github.com/larsartmann/webphone/internal/sipcred"
	"github.com/larsartmann/webphone/internal/userauth"
)

const (
	pkEmail       = "lars@example.com"
	pkUnknown     = "nobody@example.com"
	pkPassword    = "dir-password"
	uniformBody   = "unknown email or no passkey enrolled\n"
	passkeyBegin  = `/api/auth/webauthn/login/begin`
	passkeyFinish = `/api/auth/webauthn/login/finish`
)

// pkStub mirrors userauth's test stub: every ceremony succeeds.
type pkStub struct{}

func (pkStub) BeginRegistration(_ context.Context, _ []byte) ([]byte, []byte, error) {
	return []byte(`{"publicKey":{"challenge":"dGVzdA=="}}`), []byte(`{}`), nil
}

func (pkStub) FinishRegistration(_ context.Context, _, _, _ []byte) ([]byte, error) {
	return []byte(`{"id":"dGVzdA==","public_key":"dGVzdA==","attestation_type":"none","sign_count":0}`), nil
}

func (pkStub) BeginLogin(_ context.Context, _ []byte) ([]byte, []byte, error) {
	return []byte(`{"publicKey":{}}`), []byte(`{}`), nil
}

// Mirrors userauth's stub: the returned credential carries the advanced
// signature counter the service persists (clone detection depends on it).
func (pkStub) FinishLogin(_ context.Context, _, _, _ []byte) ([]byte, error) {
	return []byte(`{"id":"dGVzdA==","public_key":"dGVzdA==","attestation_type":"none","sign_count":1,"user_present":true,"user_verified":true}`), nil
}

// newPasskeyServer wires the identity layer (stub provider, mapped
// lars→1000, password file) into the standard fixture and returns the
// service alongside, so tests can register accounts and mint tokens
// the way the CLI does.
func newPasskeyServer(t *testing.T) (*testServer, *userauth.Service) {
	return newPasskeyServerWithConfig(t, nil)
}

// newPasskeyServerWithConfig builds the passkey fixture with an optional
// config tweak (e.g. the SIP credential-brokering secret) and optional
// Deps mutates (e.g. the projections-readiness override) applied alongside
// the UserAuth wiring, before the handler is built.
func newPasskeyServerWithConfig(t *testing.T, tweak func(*config.Config), depsMutate ...func(*Deps)) (*testServer, *userauth.Service) {
	t.Helper()
	dir := t.TempDir()
	passFile := filepath.Join(dir, "ext1000")
	if err := os.WriteFile(passFile, []byte(pkPassword+"\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	ext := domain.MustParseExtension("1000")
	sys, err := cqrs.NewEnrollSystem(context.Background(), filepath.Join(dir, "system.db"))
	if err != nil {
		t.Fatalf("cqrs.NewEnrollSystem: %v", err)
	}
	t.Cleanup(func() { _ = sys.GracefulClose(context.Background()) })
	enroll := cqrs.NewEnrollTokens(sys)
	svc, err := userauth.New(context.Background(), userauth.PasskeyRuntime{
		RPID:          "localhost",
		RPDisplayName: "WebPhone",
		RPOrigins:     []string{"http://" + "localhost"},
		Users: map[string]userauth.MappedUser{
			pkEmail: {Email: pkEmail, DisplayName: "Lars", Lines: []authmap.Line{{Extension: ext, DID: "+17287289311"}}},
		},
		ExtensionPasswordFiles: map[string]string{"1000": passFile},
		WebAuthn:               pkStub{},
	}, dir, enroll, slog.Default())
	if err != nil {
		t.Fatalf("userauth.New: %v", err)
	}
	t.Cleanup(func() { _ = svc.Shutdown() })

	server := newTestServerWithConfig(t, nil, func(cfg *config.Config) {
		cfg.Identities = map[domain.Extension]string{domain.MustParseExtension("1000"): "+17287289311"}
		if tweak != nil {
			tweak(cfg)
		}
	}, append(depsMutate, func(deps *Deps) {
		deps.UserAuth = svc
	})...)
	return server, svc
}

// enrollCredential registers the account and walks the enrollment
// ceremony so BeginLogin stops answering ErrNoCredentials.
func enrollCredential(t *testing.T, svc *userauth.Service, email string) identitymodel.UserID {
	t.Helper()
	ctx := context.Background()
	userID, err := svc.Register(ctx, email)
	if err != nil {
		t.Fatal(err)
	}
	begun, err := svc.BeginRegistration(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, "/finish?user_id="+begun.SessionKey, strings.NewReader(`{}`))
	if err := svc.FinishRegistration(ctx, identitymodel.MustParseUserID(begun.SessionKey), r, "test-device"); err != nil {
		t.Fatal(err)
	}
	return userID
}

func TestPasskeyOffAnswersTheStyled404(t *testing.T) {
	c := newClient(t) // standard fixture: no UserAuth
	for _, target := range []struct{ method, path string }{
		{http.MethodPost, passkeyBegin},
		{http.MethodPost, passkeyFinish + "?user_id=x"},
		{http.MethodPost, "/api/auth/passkey/enroll/verify"},
		{http.MethodGet, "/enroll"},
	} {
		resp, body := c.do(target.method, target.path, []byte(`{}`), "application/json")
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("%s %s: status %d, want 404 (mode off)", target.method, target.path, resp.StatusCode)
		}
		if !strings.Contains(string(body), "WebPhone") {
			t.Errorf("%s %s: the 404 must stay the styled shell, got %q", target.method, target.path, body)
		}
	}
	// /login is NOT in this list anymore: the page exists in every mode
	// (the extension form is the mode-off sign-in; login_page_test.go
	// pins its shape).
}

func TestPasskeyBeginIsUniformAgainstEnumeration(t *testing.T) {
	server, svc := newPasskeyServer(t)
	_ = svc
	c := clientFor(t, server)

	// Unknown email and enrolled-account-less email must answer the
	// SAME 401 body — begin must not double as an account oracle.
	payload, _ := json.Marshal(map[string]string{"email": pkUnknown})
	resp, body := c.do(http.MethodPost, passkeyBegin, payload, "application/json")
	if resp.StatusCode != http.StatusUnauthorized || string(body) != uniformBody {
		t.Fatalf("unknown email: %d %q", resp.StatusCode, body)
	}

	payload, _ = json.Marshal(map[string]string{"email": pkEmail}) // registered later? not yet: same class
	resp, body = c.do(http.MethodPost, passkeyBegin, payload, "application/json")
	if resp.StatusCode != http.StatusUnauthorized || string(body) != uniformBody {
		t.Fatalf("credential-less email: %d %q — must match the unknown-email verdict", resp.StatusCode, body)
	}

	// Malformed bodies are honest 400s (the class is different: the
	// caller, not the account, is wrong).
	resp, _ = c.do(http.MethodPost, passkeyBegin, []byte(`not-json`), "application/json")
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("garbage body: %d, want 400", resp.StatusCode)
	}
}

func TestPasskeyFinishMintsTheSessionWithIdentity(t *testing.T) {
	server, svc := newPasskeyServer(t)
	enrollCredential(t, svc, pkEmail)
	c := clientFor(t, server)

	begun, err := svc.BeginLogin(context.Background(), pkEmail)
	if err != nil {
		t.Fatalf("begin login: %v", err)
	}
	resp, body := c.do(http.MethodPost,
		"/api/auth/webauthn/login/finish?user_id="+begun.SessionKey,
		[]byte(`{"id":"x","rawId":"eA","type":"public-key","response":{"clientDataJSON":"eA"}}`),
		"application/json")
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("finish: %d %s", resp.StatusCode, body)
	}
	var identity struct {
		Extension   string `json:"extension"`
		Password    string `json:"password"`
		DisplayName string `json:"display_name"`
		Lines       []struct {
			Extension string `json:"extension"`
			DID       string `json:"did"`
		} `json:"lines"`
	}
	if err := json.Unmarshal(body, &identity); err != nil {
		t.Fatalf("finish body %q: %v", body, err)
	}
	if identity.Extension != "1000" || identity.Password != pkPassword {
		t.Errorf("session credentials = %+v", identity)
	}
	if identity.DisplayName != "Lars" {
		t.Errorf("display_name = %q, want Lars", identity.DisplayName)
	}
	// The line inventory rides LABELED: the finish answer carries the
	// owned line with its presented number — the shape the switcher
	// renders (2026-11-18 line-ownership model).
	if len(identity.Lines) != 1 || identity.Lines[0].Extension != "1000" || identity.Lines[0].DID != "+17287289311" {
		t.Errorf("lines = %+v, want one labeled line 1000/+17287289311", identity.Lines)
	}

	// The minted cookie is a real webphone session: the resume endpoint
	// hands the same credentials back.
	resp, body = c.do(http.MethodGet, "/api/session", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("resume with the minted cookie: %d %s", resp.StatusCode, body)
	}
	if !strings.Contains(string(body), `"extension":"1000"`) || !strings.Contains(string(body), pkPassword) {
		t.Errorf("resume body %q lost the session credentials", body)
	}

	// The multi-user substrate (2026-10-28): the session row remembers
	// WHO minted it. The logout audit line is the observable probe — a
	// passkey session logs out under its email, an extension session
	// under its extension, so two humans on one line stay distinguishable.
	var audit bytes.Buffer
	prevLog := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&audit, nil)))
	t.Cleanup(func() { slog.SetDefault(prevLog) })
	c.adoptCsrfToken() // the mint rotated the CSRF token
	if resp, body := c.do(http.MethodDelete, "/api/session", nil, ""); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("logout: %d %s", resp.StatusCode, body)
	}
	if !strings.Contains(audit.String(), "auth logout") || !strings.Contains(audit.String(), "email="+pkEmail) {
		t.Errorf("logout audit must name the passkey actor %s:\n%s", pkEmail, audit.String())
	}
}

func TestPasskeyFinishWithoutUserIDIsA400(t *testing.T) {
	server, _ := newPasskeyServer(t)
	c := clientFor(t, server)
	resp, _ := c.do(http.MethodPost, "/api/auth/webauthn/login/finish", []byte(`{}`), "application/json")
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("missing user_id: %d, want 400", resp.StatusCode)
	}
}

// TestPasskeyFinishRejectsAMalformedUserID pins the strict door: a
// garbage ceremony key is malformed input (400) — never silently hashed
// into a pseudo-user that then answers the unknown-account 401.
func TestPasskeyFinishRejectsAMalformedUserID(t *testing.T) {
	server, _ := newPasskeyServer(t)
	c := clientFor(t, server)
	resp, _ := c.do(http.MethodPost, "/api/auth/webauthn/login/finish?user_id=not-a-ulid", []byte(`{}`), "application/json")
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("garbage user_id: %d, want 400", resp.StatusCode)
	}
}

func TestPasskeyEnrollVerifyBurnsTheToken(t *testing.T) {
	server, svc := newPasskeyServer(t)
	userID := enrollCredential(t, svc, pkEmail)
	c := clientFor(t, server)

	token, err := svc.MintEnrollToken(context.Background(), pkEmail, userID)
	if err != nil {
		t.Fatal(err)
	}

	verify := func(tok string) (*http.Response, []byte) {
		payload, _ := json.Marshal(map[string]string{"token": tok})
		return c.do(http.MethodPost, "/api/auth/passkey/enroll/verify", payload, "application/json")
	}

	resp, body := verify(token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("first verify: %d %s", resp.StatusCode, body)
	}
	var resolved struct {
		Email  string `json:"email"`
		UserID string `json:"user_id"`
	}
	if err := json.Unmarshal(body, &resolved); err != nil || resolved.Email != pkEmail || resolved.UserID != userID.Get().String() {
		t.Fatalf("verify body %q: %v", body, err)
	}

	// The burn: the same token answers 503 like every other rejection.
	resp, _ = verify(token)
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("replayed token: %d, want 503", resp.StatusCode)
	}
	resp, _ = verify("not-a-token-at-all-1234")
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("garbage token: %d, want 503 (same shape)", resp.StatusCode)
	}
}

// TestPasskeyEnrollHandlersWalkTheCeremony covers the two thin enroll
// handlers the service-level suite leaves unpinned: begin answers the
// ceremony options for a token-verified user, finish persists the
// attested credential — after which the account can passkey-log in.
func TestPasskeyEnrollHandlersWalkTheCeremony(t *testing.T) {
	server, svc := newPasskeyServer(t)
	userID, err := svc.Register(context.Background(), pkEmail)
	if err != nil {
		t.Fatal(err)
	}
	c := clientFor(t, server)

	// begin: the registration options for the verified user
	payload, _ := json.Marshal(map[string]string{"user_id": userID.Get().String()})
	resp, body := c.do(http.MethodPost, "/api/auth/passkey/enroll/begin", payload, "application/json")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("enroll begin: %d %s", resp.StatusCode, body)
	}
	var begun struct {
		Options    jsontext.Value `json:"options"`
		SessionKey string         `json:"session_key"`
	}
	if err := json.Unmarshal(body, &begun); err != nil || len(begun.Options) == 0 || begun.SessionKey == "" {
		t.Fatalf("enroll begin body %q: %v", body, err)
	}
	// Open the options object: the wire nests the ceremony dictionary under
	// "publicKey" (go-webauthn's CredentialCreation shape) and both JS
	// consumers read the challenge through that envelope — a body that is
	// non-empty but shapeless would strand the ceremony client-side.
	var creationOptions struct {
		PublicKey struct {
			Challenge string `json:"challenge"`
		} `json:"publicKey"`
	}
	if err := json.Unmarshal(begun.Options, &creationOptions); err != nil ||
		creationOptions.PublicKey.Challenge == "" {
		t.Fatalf("enroll begin options %q: no publicKey.challenge (%v)", begun.Options, err)
	}

	// finish: persist the attested credential (the stub provider accepts
	// any ceremony body, exactly like the service-level suite)
	finishURL := "/api/auth/passkey/enroll/finish?user_id=" + begun.SessionKey + "&credential_name=laptop"
	resp, body = c.do(http.MethodPost, finishURL, []byte(`{}`), "application/json")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("enroll finish: %d %s", resp.StatusCode, body)
	}
	if !strings.Contains(string(body), `"registered"`) {
		t.Errorf("enroll finish body %q, want the registered verdict", body)
	}

	// The account can now start a passkey LOGIN (the credential exists —
	// begin no longer answers the uniform 401)
	payload, _ = json.Marshal(map[string]string{"email": pkEmail})
	resp, body = c.do(http.MethodPost, passkeyBegin, payload, "application/json")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login begin after enrollment: %d %s", resp.StatusCode, body)
	}
}

// TestPasskeyEnrollHandlersRejectMissingUserID pins the honest 400s: a
// caller that lost the ceremony key is wrong, not the token.
func TestPasskeyEnrollHandlersRejectMissingUserID(t *testing.T) {
	server, _ := newPasskeyServer(t)
	c := clientFor(t, server)

	resp, _ := c.do(http.MethodPost, "/api/auth/passkey/enroll/begin", []byte(`{}`), "application/json")
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("begin without user_id: %d, want 400", resp.StatusCode)
	}
	resp, _ = c.do(http.MethodPost, "/api/auth/passkey/enroll/finish", []byte(`{}`), "application/json")
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("finish without user_id: %d, want 400", resp.StatusCode)
	}
}

func TestPasskeySurfacesRequireCSRF(t *testing.T) {
	server, svc := newPasskeyServer(t)
	enrollCredential(t, svc, pkEmail)

	// A POST without the CSRF header must never reach the ceremony.
	req, err := http.NewRequest(http.MethodPost, server.URL+passkeyBegin,
		strings.NewReader(`{"email":"`+pkEmail+`"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("headerless POST: %d, want 403", resp.StatusCode)
	}
}

// TestPasskeyFinishAnswersTheDerivedCredentialWhenBrokeringIsOn pins the
// B contract on the passkey path: with the credential-brokering secret
// set, the finish answer carries the session-derived REGISTER credential
// (never the file-sourced directory password) and the resume endpoint
// answers the SAME credential for the minted cookie — one shape, both
// login surfaces.
func TestPasskeyFinishAnswersTheDerivedCredentialWhenBrokeringIsOn(t *testing.T) {
	server, svc := newPasskeyServerWithConfig(t, func(cfg *config.Config) {
		cfg.SIP = config.SIP{CredentialSecret: dirSecret}
	})
	enrollCredential(t, svc, pkEmail)
	c := clientFor(t, server)

	begun, err := svc.BeginLogin(context.Background(), pkEmail)
	if err != nil {
		t.Fatalf("begin login: %v", err)
	}
	resp, body := c.do(http.MethodPost,
		"/api/auth/webauthn/login/finish?user_id="+begun.SessionKey,
		[]byte(`{"id":"x","rawId":"eA","type":"public-key","response":{"clientDataJSON":"eA"}}`),
		"application/json")
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("finish: %d %s", resp.StatusCode, body)
	}
	var token string
	for _, cookie := range resp.Cookies() {
		if cookie.Name == "webphone_session" {
			token = cookie.Value
		}
	}
	if token == "" {
		t.Fatal("finish minted no session cookie")
	}
	var identity struct {
		Extension     string `json:"extension"`
		Password      string `json:"password"`
		SIPCredential string `json:"sip_credential"`
	}
	if err := json.Unmarshal(body, &identity); err != nil {
		t.Fatalf("finish body %q: %v", body, err)
	}
	want := sipcred.Derive(dirSecret, token)
	if identity.SIPCredential != want {
		t.Errorf("sip_credential = %q, want the derived credential", identity.SIPCredential)
	}
	if identity.Password != "" {
		t.Errorf("password = %q: the directory password must NEVER ride the finish answer when brokering is on", identity.Password)
	}

	// Parity: the resume endpoint answers the same derived credential for
	// the minted cookie, and never the directory password either.
	resp, body = c.do(http.MethodGet, "/api/session", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("resume: %d %s", resp.StatusCode, body)
	}
	var resumed struct {
		Extension     string `json:"extension"`
		Password      string `json:"password"`
		SIPCredential string `json:"sip_credential"`
	}
	if err := json.Unmarshal(body, &resumed); err != nil {
		t.Fatalf("resume body %q: %v", body, err)
	}
	if resumed.SIPCredential != want {
		t.Errorf("resume sip_credential = %q, want %q (finish/resume parity)", resumed.SIPCredential, want)
	}
	if resumed.Password != "" {
		t.Errorf("resume password = %q: legacy wire must stay silent when brokering is on", resumed.Password)
	}
}

// TestPasskeySettingsListsAndRevokes covers the A2 slice end to end: a
// PASSKEY-MINTED session (the session's own login identity) lists the
// mapped account's enrolled passkeys and revokes the named credential;
// classic extension logins authenticated the line, not a human — they
// render no passkeys section at all and revocation answers the uniform
// 404 (the own-account contract, C7 review fix).
func TestPasskeySettingsListsAndRevokes(t *testing.T) {
	server, svc := newPasskeyServer(t)
	enrollCredential(t, svc, pkEmail)
	c := clientFor(t, server)

	// Sign in through the ceremony so the session carries the login
	// identity: begin server-side, finish over HTTP with the
	// deterministic stub assertion.
	begun, err := svc.BeginLogin(context.Background(), pkEmail)
	if err != nil {
		t.Fatalf("begin login: %v", err)
	}
	resp, body := c.do(http.MethodPost,
		"/api/auth/webauthn/login/finish?user_id="+begun.SessionKey,
		[]byte(`{"id":"x","rawId":"eA","type":"public-key","response":{"clientDataJSON":"eA"}}`),
		"application/json")
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("passkey login: %d %s", resp.StatusCode, body)
	}
	// The mint rotated the CSRF cookie (fixation defense); the client
	// adopts the fresh token exactly as the island does post-login.
	c.token = c.csrfToken()

	creds, ok := svc.Credentials(pkEmail)
	if !ok || len(creds) != 1 {
		t.Fatalf("Credentials(%q) = %v, %v; want one enrolled key", pkEmail, creds, ok)
	}
	resp, body = c.do(http.MethodGet, "/partials/settings", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("settings partial: %d %s", resp.StatusCode, body)
	}
	if !strings.Contains(string(body), "wp-passkeys-list") || !strings.Contains(string(body), "test-device") {
		t.Errorf("settings partial must list the enrolled passkey with its name:\n%s", body)
	}

	resp, body = c.do(http.MethodDelete, "/api/passkeys/"+creds[0].ID, nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("revoke: %d %s", resp.StatusCode, body)
	}
	for _, want := range []string{"showMessage", "Passkey revoked."} {
		if !strings.Contains(resp.Header.Get("HX-Trigger"), want) {
			t.Errorf("revoke response HX-Trigger must carry %q, got %q", want, resp.Header.Get("HX-Trigger"))
		}
	}
	creds, _ = svc.Credentials(pkEmail)
	if len(creds) != 0 {
		t.Fatalf("after revoke Credentials = %v, want none", creds)
	}
	_, body = c.do(http.MethodGet, "/partials/settings", nil, "")
	if !strings.Contains(string(body), "wp-passkeys-empty") {
		t.Errorf("settings partial must render the empty state after revoke:\n%s", body)
	}

	// A classic extension login on the SAME mapped extension has no login
	// identity: no passkeys section, and revocation answers 404 before
	// touching any account (a line-password session must not manage the
	// sorted-first human's credentials).
	c2 := clientFor(t, server)
	c2.login("1000", pkPassword)
	_, body = c2.do(http.MethodGet, "/partials/settings", nil, "")
	if strings.Contains(string(body), "wp-passkeys-head") {
		t.Errorf("extension login must not render the passkeys section:\n%s", body)
	}
	if resp, _ := c2.do(http.MethodDelete, "/api/passkeys/some-credential", nil, ""); resp.StatusCode != http.StatusNotFound {
		t.Errorf("extension-login revoke: %d, want 404", resp.StatusCode)
	}

	// An extension without a mapped account gets no passkeys section.
	c3 := clientFor(t, server)
	c3.login("2001", pkPassword)
	_, body = c3.do(http.MethodGet, "/partials/settings", nil, "")
	if strings.Contains(string(body), "wp-passkeys-head") {
		t.Errorf("unmapped extension must not render the passkeys section:\n%s", body)
	}
}
