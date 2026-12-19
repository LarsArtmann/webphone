// The OIDC/SSO handler surface: mode-off 404s, the begin hand-off (state,
// nonce and PKCE parked in short-lived cookies), the callback's state
// gate, and the one place an IdP identity becomes a webphone session.
// The IdP itself is a stub (the real wire protocol lives in internal/sso's
// suite), so what is under test here is the HANDLER contract.
package server

import (
	"context"
	"encoding/json/v2"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/larsartmann/go-error-family"

	"github.com/larsartmann/webphone/internal/authmap"
	"github.com/larsartmann/webphone/internal/domain"
	"github.com/larsartmann/webphone/internal/server/auth"
	"github.com/larsartmann/webphone/internal/session"
	"github.com/larsartmann/webphone/internal/sso"
)

type ssoStub struct {
	challenge sso.Challenge
	user      authmap.User
	password  string
	err       error

	gotCode     string
	gotVerifier string
	gotNonce    string
}

func (s *ssoStub) Challenge(context.Context) (sso.Challenge, error) {
	return s.challenge, s.err
}

func (s *ssoStub) Complete(_ context.Context, code, verifier, nonce string) (authmap.User, string, error) {
	s.gotCode, s.gotVerifier, s.gotNonce = code, verifier, nonce
	return s.user, s.password, s.err
}

func (s *ssoStub) MappedByLogin(extension domain.Extension, loginEmail string) (authmap.User, bool) {
	if s.user.Has(extension) && s.user.Email == loginEmail {
		return s.user, true
	}
	return authmap.User{}, false
}

func newSSOServer(t *testing.T, stub *ssoStub) *testServer {
	t.Helper()
	return newTestServerWithConfig(t, nil, nil, func(deps *Deps) {
		deps.SSO = stub
	})
}

func happySSOStub() *ssoStub {
	return &ssoStub{
		challenge: sso.Challenge{
			URL:      "https://auth.example.org/authorize?client_id=webphone",
			State:    "state-1",
			Nonce:    "nonce-1",
			Verifier: "verifier-1",
		},
		user: authmap.User{
			Email:       "lars@example.com",
			DisplayName: "Lars",
			Lines:       lines(domain.MustParseExtension("1000")),
		},
		password: "dir-password",
	}
}

func cookieFor(name, value string) *http.Cookie {
	return &http.Cookie{Name: name, Value: value, Path: auth.SSOCallbackPath}
}

func TestSSOOffAnswersTheStyled404(t *testing.T) {
	server := newTestServer(t) // standard fixture: no SSO
	client := server.Client()
	// The handoff's two routes join the off-mode 404 set: a server with
	// the OIDC seam off answers exactly like one that predates them.
	for _, path := range []string{"/api/auth/oauth2/begin", "/api/auth/oauth2/callback", "/api/auth/oauth2/shell", "/api/auth/oauth2/finish?ticket=x"} {
		resp, err := client.Get(server.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		body := readAll(t, resp)
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("%s: status %d, want 404 (mode off)", path, resp.StatusCode)
		}
		if !strings.Contains(string(body), "WebPhone") {
			t.Errorf("%s: the 404 must stay the styled shell, got %q", path, body)
		}
	}
}

func TestSSOBeginParksTheAttemptAndRedirects(t *testing.T) {
	stub := happySSOStub()
	server := newSSOServer(t, stub)
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse // observe the 302, do not follow it
	}}
	resp, err := client.Get(server.URL + "/api/auth/oauth2/begin")
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("begin: status %d, want 302", resp.StatusCode)
	}
	if got := resp.Header.Get("Location"); got != stub.challenge.URL {
		t.Errorf("Location = %q, want the IdP authorize URL", got)
	}
	// Issue #21: the Android shell judges the begin hop by its
	// server-redirect shape, so the hop must also stay referrer-free
	// and uncached; both are part of the device-proven contract.
	if got := resp.Header.Get("Referrer-Policy"); got != "no-referrer" {
		t.Errorf("Referrer-Policy = %q, want no-referrer", got)
	}
	if got := resp.Header.Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	cookies := map[string]*http.Cookie{}
	for _, cookie := range resp.Cookies() {
		cookies[cookie.Name] = cookie
	}
	for name, want := range map[string]string{
		auth.SSOStateCookie:    stub.challenge.State,
		auth.SSONonceCookie:    stub.challenge.Nonce,
		auth.SSOVerifierCookie: stub.challenge.Verifier,
	} {
		cookie, ok := cookies[name]
		if !ok {
			t.Fatalf("begin did not set %s", name)
		}
		if cookie.Value != want {
			t.Errorf("%s = %q, want %q", name, cookie.Value, want)
		}
		if !cookie.HttpOnly || cookie.MaxAge <= 0 || cookie.Path != auth.SSOCallbackPath {
			t.Errorf("%s cookie attributes = %+v", name, cookie)
		}
	}
}

func TestSSOCallbackMintsTheSession(t *testing.T) {
	stub := happySSOStub()
	server := newSSOServer(t, stub)
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse // the 303 IS the assertion
	}}

	u, err := url.Parse(server.URL + "/api/auth/oauth2/callback")
	if err != nil {
		t.Fatal(err)
	}
	query := u.Query()
	query.Set("code", "good-code")
	query.Set("state", stub.challenge.State)
	u.RawQuery = query.Encode()
	request, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		t.Fatal(err)
	}
	request.AddCookie(cookieFor(auth.SSOStateCookie, stub.challenge.State))
	request.AddCookie(cookieFor(auth.SSONonceCookie, stub.challenge.Nonce))
	request.AddCookie(cookieFor(auth.SSOVerifierCookie, stub.challenge.Verifier))

	resp, err := client.Do(request)
	if err != nil {
		t.Fatalf("callback: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("callback: status %d, want 303", resp.StatusCode)
	}
	if got := resp.Header.Get("Location"); got != "/" {
		t.Errorf("Location = %q, want /", got)
	}
	if stub.gotCode != "good-code" || stub.gotVerifier != stub.challenge.Verifier || stub.gotNonce != stub.challenge.Nonce {
		t.Errorf("Complete arguments = (%q, %q, %q), want the code/cookie values",
			stub.gotCode, stub.gotVerifier, stub.gotNonce)
	}
	var sessionCookie *http.Cookie
	for _, cookie := range resp.Cookies() {
		if cookie.Name == session.CookieName && cookie.Value != "" {
			sessionCookie = cookie
		}
	}
	if sessionCookie == nil {
		t.Fatal("callback minted no webphone session cookie")
	}
	// The 303 clears the attempt cookies so a replay has nothing to use.
	for _, cookie := range resp.Cookies() {
		switch cookie.Name {
		case auth.SSOStateCookie, auth.SSONonceCookie, auth.SSOVerifierCookie:
			if cookie.MaxAge >= 0 {
				t.Errorf("%s must be expired on the callback, got MaxAge=%d", cookie.Name, cookie.MaxAge)
			}
		}
	}
}

// TestSSOOnlySessionResolvesIdentity pins the SSO branch of the ONE
// identity resolution (MappedIdentityWith): an SSO-ONLY deployment —
// passkey off, deps.UserAuth nil — must still resolve whoami's display
// name and owned lines through the SSO seam's own mapping. Before the
// 2026-11-18 line-ownership join this silently resolved nothing: every
// OIDC login rendered a bare-extension whoami with no line labels.
func TestSSOOnlySessionResolvesIdentity(t *testing.T) {
	stub := happySSOStub()
	stub.user.Lines = []authmap.Line{didLine("1000", "+17165550100")}
	server := newSSOServer(t, stub)
	c := clientFor(t, server)
	// The IdP authorize URL is off-host: observe the hops, follow nothing.
	c.http.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}

	resp, err := c.http.Get(c.base + "/api/auth/oauth2/begin")
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("begin: status %d, want 302", resp.StatusCode)
	}

	resp, err = c.http.Get(c.base + "/api/auth/oauth2/callback?code=good-code&state=" + url.QueryEscape(stub.challenge.State))
	if err != nil {
		t.Fatalf("callback: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("callback: status %d, want 303", resp.StatusCode)
	}

	// The minted cookie is a real session: the resume endpoint (the
	// island's boot probe) must resolve the mapped identity over it.
	resp, body := c.do(http.MethodGet, "/api/session", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("resume with the minted cookie: %d %s", resp.StatusCode, body)
	}
	var identity struct {
		Extension   string `json:"extension"`
		DisplayName string `json:"display_name"`
		Lines       []struct {
			Extension string `json:"extension"`
			DID       string `json:"did"`
		} `json:"lines"`
	}
	if err := json.Unmarshal(body, &identity); err != nil {
		t.Fatalf("resume body %q: %v", body, err)
	}
	if identity.Extension != "1000" || identity.DisplayName != "Lars" {
		t.Errorf("resume identity = extension %q display_name %q, want 1000/Lars resolved through the SSO mapping",
			identity.Extension, identity.DisplayName)
	}
	if len(identity.Lines) != 1 || identity.Lines[0].Extension != "1000" || identity.Lines[0].DID != "+17165550100" {
		t.Errorf("lines = %+v, want one labeled line 1000/+17165550100", identity.Lines)
	}
}

func TestSSOCallbackStateMismatchReturnsToTheLoginCard(t *testing.T) {
	stub := happySSOStub()
	server := newSSOServer(t, stub)
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	request, err := http.NewRequest(http.MethodGet,
		server.URL+"/api/auth/oauth2/callback?code=good-code&state=forged", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.AddCookie(cookieFor(auth.SSOStateCookie, stub.challenge.State))
	request.AddCookie(cookieFor(auth.SSONonceCookie, stub.challenge.Nonce))
	request.AddCookie(cookieFor(auth.SSOVerifierCookie, stub.challenge.Verifier))

	resp, err := client.Do(request)
	if err != nil {
		t.Fatalf("callback: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if got := resp.Header.Get("Location"); got != "/login?sso_error=stale" {
		t.Errorf("Location = %q, want the stale-attempt verdict on the login page", got)
	}
	if stub.gotCode != "" {
		t.Error("a forged state must never reach the token exchange")
	}
}

func TestSSOCallbackFailuresMapOntoTheLoginCardVocabulary(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"unmapped email", errorfamily.NewRejection("sso.unmapped_email", "no mapping"), "/login?sso_error=unmapped"},
		{"unverified email", errorfamily.NewRejection("sso.email_unverified", "unverified"), "/login?sso_error=unverified"},
		{"bad secret", errorfamily.NewRejection("sso.client_secret.read", "gone"), "/login?sso_error=config"},
		{"idp down", errorfamily.NewRejection("sso.discovery", "unreachable"), "/login?sso_error=unavailable"},
		{"anything else", errorfamily.NewRejection("sso.code", "no code"), "/login?sso_error=failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stub := happySSOStub()
			stub.err = tc.err
			server := newSSOServer(t, stub)
			client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			}}
			request, err := http.NewRequest(http.MethodGet,
				server.URL+"/api/auth/oauth2/callback?code=c&state="+stub.challenge.State, nil)
			if err != nil {
				t.Fatal(err)
			}
			request.AddCookie(cookieFor(auth.SSOStateCookie, stub.challenge.State))
			request.AddCookie(cookieFor(auth.SSONonceCookie, stub.challenge.Nonce))
			request.AddCookie(cookieFor(auth.SSOVerifierCookie, stub.challenge.Verifier))
			resp, err := client.Do(request)
			if err != nil {
				t.Fatalf("callback: %v", err)
			}
			defer func() { _ = resp.Body.Close() }()
			if got := resp.Header.Get("Location"); got != tc.want {
				t.Errorf("Location = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSSOCallbackWithoutAttemptCookiesIsStale(t *testing.T) {
	stub := happySSOStub()
	server := newSSOServer(t, stub)
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := client.Get(server.URL + "/api/auth/oauth2/callback?code=c&state=whatever")
	if err != nil {
		t.Fatalf("callback: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if got := resp.Header.Get("Location"); got != "/login?sso_error=stale" {
		t.Errorf("Location = %q, want the stale-attempt verdict on the login page", got)
	}
}

func TestSSOErrorCodeVocabulary(t *testing.T) {
	for code, want := range map[string]string{
		"sso.unmapped_email":            "unmapped",
		"authmap.password_file.missing": "directory",
		"authmap.password_file.read":    "directory",
		"authmap.password_file.empty":   "directory",
		"sso.email_unverified":          "unverified",
		"sso.state.mismatch":            "stale",
		"sso.nonce.mismatch":            "stale",
		"sso.attempt.missing":           "stale",
		"sso.handoff.ticket":            "stale",
		"sso.client_secret.read":        "config",
		"sso.client_secret.empty":       "config",
		"sso.exchange":                  "config",
		"sso.discovery":                 "unavailable",
		"sso.userinfo":                  "unavailable",
		"sso.id_token.verify":           "unavailable",
		"sso.something.unclassified":    "failed",
	} {
		if got := auth.SSOErrorCode(errorfamily.NewRejection(code, "x")); got != want {
			t.Errorf("auth.SSOErrorCode(%q) = %q, want %q", code, got, want)
		}
	}
}
