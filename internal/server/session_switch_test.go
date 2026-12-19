// Line-switcher handler tests (D1): the switch surface's gates — the
// mapped-membership authorization, the no-op switch, the CSRF + cookie
// rotation, the audit line naming the human move, and the mode-off 404.
// The identity layer runs with the deterministic stub provider (see
// internal/userauth tests), mapped to TWO extensions so a switch has a
// legal target.
package server

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/larsartmann/webphone/internal/authmap"
	"github.com/larsartmann/webphone/internal/config"
	"github.com/larsartmann/webphone/internal/cqrs"
	"github.com/larsartmann/webphone/internal/domain"
	"github.com/larsartmann/webphone/internal/pbx/pbxtest"
	"github.com/larsartmann/webphone/internal/session"
	"github.com/larsartmann/webphone/internal/userauth"
)

const (
	switchTargetPassword = "dir-password-1001"
	switchPath           = "/api/session/switch"
)

// newSwitchIdentity builds the identity layer mapped to TWO extensions
// (1000 + 1001, one password file each): the switch's legal caller and
// its legal target.
func newSwitchIdentity(t *testing.T) *userauth.Service {
	t.Helper()
	dir := t.TempDir()
	fileFor := func(ext, password string) string {
		file := filepath.Join(dir, "ext"+ext)
		if err := os.WriteFile(file, []byte(password+"\n"), 0o640); err != nil {
			t.Fatal(err)
		}
		return file
	}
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
			// DID-bearing lines, mirroring the app.PasskeyRuntime join
			// (the settings account section reads THESE, not the config
			// identities map directly).
			pkEmail: {Email: pkEmail, DisplayName: "Lars", Lines: []authmap.Line{
				{Extension: domain.MustParseExtension("1000"), DID: "+17287289311"},
				{Extension: domain.MustParseExtension("1001"), DID: "+17287289312"},
			}},
		},
		ExtensionPasswordFiles: map[string]string{
			"1000": fileFor("1000", pkPassword),
			"1001": fileFor("1001", switchTargetPassword),
		},
		WebAuthn: pkStub{},
	}, dir, enroll, slog.Default())
	if err != nil {
		t.Fatalf("userauth.New: %v", err)
	}
	t.Cleanup(func() { _ = svc.Shutdown() })
	return svc
}

// passkeyLoginOn walks the stubbed ceremony on the given server and
// adopts the rotated CSRF token, leaving the client signed in as the
// mapped user.
func passkeyLoginOn(t *testing.T, c *client, svc *userauth.Service) {
	t.Helper()
	enrollCredential(t, svc, pkEmail)
	begun, err := svc.BeginLogin(context.Background(), pkEmail)
	if err != nil {
		t.Fatalf("begin login: %v", err)
	}
	resp, body := c.do(http.MethodPost,
		passkeyFinish+"?user_id="+begun.SessionKey,
		[]byte(`{"id":"x","rawId":"eA","type":"public-key","response":{"clientDataJSON":"eA"}}`),
		"application/json")
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("passkey finish: %d %s", resp.StatusCode, body)
	}
	c.adoptCsrfToken()
}

// newSwitchServer wires the switch identity into the loopback fixture
// (directory verify skipped, like every dev boot) and signs in via the
// stubbed passkey ceremony.
func newSwitchServer(t *testing.T) (*testServer, *client) {
	t.Helper()
	svc := newSwitchIdentity(t)
	server := newTestServerWithConfig(t, nil, func(cfg *config.Config) {
		cfg.Identities = map[domain.Extension]string{domain.MustParseExtension("1000"): "+17287289311", domain.MustParseExtension("1001"): "+17287289312"}
	}, func(deps *Deps) {
		deps.UserAuth = svc
	})
	c := clientFor(t, server)
	passkeyLoginOn(t, c, svc)
	return server, c
}

// sessionCookie snapshots the client's current session cookie value, so
// a test can replay a token that a later mint should have invalidated.
func (c *client) sessionCookie() *http.Cookie {
	c.t.Helper()
	parsed, err := url.Parse(c.base)
	if err != nil {
		c.t.Fatal(err)
	}
	for _, cookie := range c.http.Jar.Cookies(parsed) {
		if cookie.Name == session.CookieName {
			return cookie
		}
	}
	c.t.Fatalf("no %s cookie in the jar", session.CookieName)
	return nil
}

// TestSessionSwitchKeepsTheChosenLanguage: language lives in the
// request-scoped wp-lang cookie, never in the session row — a switch
// to another owned line re-mints the session but must not touch the
// browser's language choice. The post-switch shell stays German.
func TestSessionSwitchKeepsTheChosenLanguage(t *testing.T) {
	_, c := newSwitchServer(t)
	c.http.Jar.SetCookies(mustURL(t, c.base), []*http.Cookie{{Name: "wp-lang", Value: "de"}})
	if resp, body := c.do(http.MethodPost, switchPath, []byte(`{"extension":"1001"}`), "application/json"); resp.StatusCode != http.StatusOK {
		t.Fatalf("switch: %d %s", resp.StatusCode, body)
	}
	resp, body := c.do(http.MethodGet, "/", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("post-switch shell: %d %s", resp.StatusCode, body)
	}
	if !strings.Contains(string(body), `<html lang="de"`) {
		t.Errorf("the switched session must keep the wp-lang language:\n%.400s", body)
	}
}

func TestSessionSwitchReMintsForMappedExtension(t *testing.T) {
	_, c := newSwitchServer(t)

	// The mapped identity carries every line: the switcher's render
	// condition (more than one) and the wire the island reads.
	resp, body := c.do(http.MethodGet, "/api/session", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("resume: %d %s", resp.StatusCode, body)
	}
	var identity struct {
		Extension string `json:"extension"`
		Lines     []struct {
			Extension string `json:"extension"`
			DID       string `json:"did"`
		} `json:"lines"`
	}
	if err := json.Unmarshal(body, &identity); err != nil {
		t.Fatalf("resume body %q: %v", body, err)
	}
	// The mapped identity carries every owned line (the switcher's
	// render condition: more than one) with its presented number —
	// the labeled-lines wire of the 2026-11-18 ownership model.
	if identity.Extension != "1000" || len(identity.Lines) != 2 ||
		identity.Lines[0].Extension != "1000" || identity.Lines[1].Extension != "1001" {
		t.Fatalf("mapped identity = %+v, want two lines 1000+1001", identity)
	}

	// Snapshot the pre-switch session cookie: the switch must kill this
	// row, and the proof is a raw replay of the old cookie afterwards.
	oldCookie := c.sessionCookie()

	resp, body = c.do(http.MethodPost, switchPath, []byte(`{"extension":"1001"}`), "application/json")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("switch: %d %s", resp.StatusCode, body)
	}
	var switched struct {
		Extension string `json:"extension"`
		Lines     []struct {
			Extension string `json:"extension"`
			DID       string `json:"did"`
		} `json:"lines"`
		Password string `json:"password"`
	}
	if err := json.Unmarshal(body, &switched); err != nil {
		t.Fatalf("switch body %q: %v", body, err)
	}
	if switched.Extension != "1001" {
		t.Fatalf("switched extension = %q", switched.Extension)
	}
	if len(switched.Lines) != 2 || switched.Lines[0].Extension != "1000" || switched.Lines[1].Extension != "1001" {
		t.Fatalf("switched lines = %+v (the ownership does not change)", switched.Lines)
	}
	// Legacy mode answers no credential on switch (the reload's boot
	// probe fetches the row's own payload) — mirror of createSession.
	if switched.Password != "" {
		t.Errorf("switch body must not carry the password: %q", switched.Password)
	}

	// The new cookie resumes on the new line.
	resp, body = c.do(http.MethodGet, "/api/session", nil, "")
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), `"extension":"1001"`) {
		t.Fatalf("resume after switch: %d %s", resp.StatusCode, body)
	}
	// The OLD row is dead: a raw replay of the old cookie gets 401.
	oldOnly := &http.Client{Transport: c.http.Transport}
	req, _ := http.NewRequest(http.MethodGet, c.base+"/api/session", nil)
	req.AddCookie(oldCookie)
	if oldResp, _ := oldOnly.Do(req); oldResp.StatusCode != http.StatusUnauthorized {
		t.Errorf("old session cookie must be dead after the switch, got %d", oldResp.StatusCode)
	}
}

func TestSessionSwitchRotatesCsrfAndNamesTheHumanMove(t *testing.T) {
	_, c := newSwitchServer(t)

	var audit bytes.Buffer
	prevLog := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&audit, nil)))
	t.Cleanup(func() { slog.SetDefault(prevLog) })

	resp, _ := c.do(http.MethodPost, switchPath, []byte(`{"extension":"1001"}`), "application/json")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("switch: %d", resp.StatusCode)
	}
	// The switch response invalidated the CSRF cookie: the NEXT POST
	// with the stale token must 403 before the adoption.
	req, _ := http.NewRequest(http.MethodPost, c.base+"/messages/send", bytes.NewReader(nil))
	req.Header.Set("X-CSRF-Token", c.token)
	if staleResp, _ := c.http.Do(req); staleResp.StatusCode != http.StatusForbidden {
		t.Errorf("stale CSRF token after switch must 403, got %d", staleResp.StatusCode)
	}
	c.adoptCsrfToken()

	if !strings.Contains(audit.String(), "auth switch") ||
		!strings.Contains(audit.String(), "email="+pkEmail) ||
		!strings.Contains(audit.String(), "1000 -> 1001") {
		t.Errorf("switch audit must name the human move:\n%s", audit.String())
	}
}

func TestSessionSwitchGates(t *testing.T) {
	_, c := newSwitchServer(t)

	// Not mapped to this account: one 403 for a foreign extension.
	resp, body := c.do(http.MethodPost, switchPath, []byte(`{"extension":"1099"}`), "application/json")
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("unmapped target: %d %s", resp.StatusCode, body)
	}
	// No dialable characters at all: 400 (letters alone are legal
	// dialable — sanitizeDialable keeps them — and die at the 403
	// membership gate instead).
	resp, _ = c.do(http.MethodPost, switchPath, []byte(`{"extension":"---"}`), "application/json")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("undialable extension: %d", resp.StatusCode)
	}
	// Switching to the session's OWN extension is an idempotent no-op:
	// the same cookie stays live (no re-mint, no rotation).
	resp, body = c.do(http.MethodPost, switchPath, []byte(`{"extension":"1000"}`), "application/json")
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), `"extension":"1000"`) {
		t.Fatalf("no-op switch: %d %s", resp.StatusCode, body)
	}
	if resp, body = c.do(http.MethodGet, "/api/session", nil, ""); resp.StatusCode != http.StatusOK {
		t.Fatalf("session must survive the no-op switch: %d %s", resp.StatusCode, body)
	}
}

func TestSessionSwitchRequiresMappedLogin(t *testing.T) {
	// An extension login on an identity-wired server: LoginEmail is
	// empty, and the switch must refuse without consulting the mapping
	// (the classic login authenticated exactly one line).
	server, _ := newSwitchServer(t)
	ext := clientFor(t, server)
	ext.login("1000", pkPassword)
	resp, body := ext.do(http.MethodPost, switchPath, []byte(`{"extension":"1001"}`), "application/json")
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("extension-login switch: %d %s", resp.StatusCode, body)
	}
	// The refusing switch leaves the session untouched.
	if resp, body = ext.do(http.MethodGet, "/api/session", nil, ""); resp.StatusCode != http.StatusOK ||
		!strings.Contains(string(body), `"extension":"1000"`) {
		t.Fatalf("session must survive the refused switch: %d %s", resp.StatusCode, body)
	}
}

func TestSessionSwitchDirectoryRejectedKeepsTheOldLine(t *testing.T) {
	// The PBX directory rejects the TARGET line's credentials: the
	// switch answers 401 and the old session stays minted (a failed
	// switch must leave the operator on their working line).
	svc := newSwitchIdentity(t)
	// The directory answers 1000's password (the login verify) and
	// another one for 1001 (the switch verify).
	options := rigPeerOptions()
	options.Extension = "1000"
	options.Planted = map[string]string{
		"api user_data 1000@pbx.test param password": pbxtest.APIResponse(pkPassword),
		"api user_data 1001@pbx.test param password": pbxtest.APIResponse("not-the-target-password"),
	}
	rig := newPhoneAPIRig(t, options)
	server := newTestServerWithPhoneAPI(t, rig.client, func(deps *Deps) {
		deps.UserAuth = svc
	})
	c := clientFor(t, server)
	passkeyLoginOn(t, c, svc)

	resp, body := c.do(http.MethodPost, switchPath, []byte(`{"extension":"1001"}`), "application/json")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("directory-rejected switch: %d %s", resp.StatusCode, body)
	}
	if resp, body = c.do(http.MethodGet, "/api/session", nil, ""); resp.StatusCode != http.StatusOK ||
		!strings.Contains(string(body), `"extension":"1000"`) {
		t.Fatalf("the old line must stay minted: %d %s", resp.StatusCode, body)
	}
}

func TestSessionSwitchOffAnswers404(t *testing.T) {
	c := newClient(t) // standard fixture: no identity layer, no route
	resp, body := c.do(http.MethodPost, switchPath, []byte(`{"extension":"1001"}`), "application/json")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("mode-off switch: %d %s", resp.StatusCode, body)
	}
}
