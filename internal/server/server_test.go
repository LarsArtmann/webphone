package server

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/webphone/internal/blob"
	"github.com/larsartmann/webphone/internal/config"
	"github.com/larsartmann/webphone/internal/config/phoneapi"
	"github.com/larsartmann/webphone/internal/domain"
	"github.com/larsartmann/webphone/internal/fax"
	"github.com/larsartmann/webphone/internal/gateway"
	"github.com/larsartmann/webphone/internal/messaging"
	"github.com/larsartmann/webphone/internal/pbx"
	"github.com/larsartmann/webphone/internal/readmodels"
	"github.com/larsartmann/webphone/internal/session"
	"github.com/larsartmann/webphone/internal/store"
	"github.com/larsartmann/webphone/internal/web/assets"
	"github.com/larsartmann/webphone/internal/web/views"

	"github.com/larsartmann/go-cqrs-lite/system/v4"
	cqrs "github.com/larsartmann/webphone/internal/cqrs"
)

// domContractIDs loads the island DOM-contract id list from
// docs/dom-contract.md — the file is the single source of truth
// (AGENTS and the stack runbook link it), so the asserted list can
// never drift from the documented one. Marker comments fence the
// block; the emptiness guard stops a truncated file from passing
// vacuously.
func domContractIDs(t testing.TB) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "docs", "dom-contract.md"))
	if err != nil {
		t.Fatalf("read docs/dom-contract.md: %v", err)
	}
	const (
		beginMark = "<!-- dom-contract:begin -->"
		endMark   = "<!-- dom-contract:end -->"
	)
	body := string(raw)
	i := strings.Index(body, beginMark)
	j := strings.Index(body, endMark)
	if i < 0 || j < 0 || j < i {
		t.Fatal("docs/dom-contract.md lost its dom-contract marker comments")
	}
	var ids []string
	for line := range strings.SplitSeq(body[i+len(beginMark):j], "\n") {
		if id := strings.TrimSpace(line); id != "" {
			ids = append(ids, id)
		}
	}
	if len(ids) < 20 {
		t.Fatalf("docs/dom-contract.md carries only %d ids — truncated?", len(ids))
	}
	return ids
}

// testServer bundles the httptest server with the internals the SSE and
// phone API tests need to reach (hubs for subscriptions, the session
// store, phone API wiring).
type testServer struct {
	*httptest.Server
	handler     http.Handler
	hubs        *ExtensionHubs
	sessions    session.Store
	messages    readmodels.ThreadGate
	faxes       *cqrs.Faxes
	transcripts *cqrs.Transcripts
	phoneAPI    *pbx.Client
}

func newTestServer(t testing.TB) *testServer {
	t.Helper()
	return newTestServerWithPhoneAPI(t, nil)
}

// newTestServerWithPhoneAPI builds the full server over the given phone
// API seam (nil = the seam off); the variadic mutators let a test swap
// individual Deps (e.g. a closed DB for healthz 503 tests) after the
// standard wiring but before the handler is built.
func newTestServerWithPhoneAPI(t testing.TB, phoneAPI *pbx.Client, mutate ...func(*Deps)) *testServer {
	return newTestServerWithConfig(t, phoneAPI, nil, mutate...)
}

// newCoreSystem boots the throwaway journal system (every gate decl
// registered) — the store-failure and direct-backend tests' helper.
func newCoreSystem(t testing.TB) *system.System {
	t.Helper()
	sys, err := cqrs.NewCoreSystem(context.Background(), "file:"+filepath.Join(t.TempDir(), "system.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sys.Close() })
	return sys
}

// newTestReadmodels boots the throwaway journal system's contacts
// backend (the cqrs backend is the one contacts implementation since
// the engine store retired — 2026-11-11 ladder train C).
func newTestReadmodels(t testing.TB) *cqrs.Contacts {
	t.Helper()
	return cqrs.NewContacts(newCoreSystem(t))
}

// newTestServerWithConfig additionally tweaks the config BEFORE the deps
// are wired (so services like Messaging pick up the tweaked gateway).
func newTestServerWithConfig(
	t testing.TB, phoneAPI *pbx.Client, tweakCfg func(*config.Config), mutate ...func(*Deps),
) *testServer {
	t.Helper()

	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	blobs, err := blob.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if phoneAPI == nil {
		var err error
		if phoneAPI, err = pbx.NewClient(phoneapi.Config{}); err != nil {
			t.Fatal(err)
		}
	}

	hubs := NewHubs()
	cfg := config.Config{
		Addr: ":0", DataDir: t.TempDir(), WebsocketPath: "/sip",
		SessionTTL: time.Hour,
		Gateway:    config.Gateway{Mode: config.GatewayLoopback, WebhookSecret: "test-secret"},
	}
	if tweakCfg != nil {
		tweakCfg(&cfg)
	}
	// ONE journal system per composition: the notifier and the messaging
	// service must share the same gate — a second system would split-brain
	// the SSE pushes away from the writes (the seam's read path).
	coreSys, err := cqrs.NewCoreSystem(context.Background(), "file:"+filepath.Join(t.TempDir(), "system.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = coreSys.Close() })
	messages := cqrs.NewThreads(coreSys)
	// The notifier reads the capability from the SAME config the panels
	// do (mirroring app.go): a test that declares a fax lane off must get
	// SSE payloads that agree with the full render.
	notifier := NewNotifier(hubs, messages, cqrs.NewFaxes(coreSys), nil, nil, false, views.FaxCapability{
		Send:    cfg.Fax.SendEnabled(),
		Receive: cfg.Fax.ReceiveEnabled(),
	})
	faxes := cqrs.NewFaxes(coreSys)
	transcripts := cqrs.NewTranscripts(coreSys)
	// SQLite session store (not the mem store): the /metrics aggregates
	// count the sessions TABLE, which only the SQLite store's schema
	// creates — TestMetricsServesAggregatesOnly pins that surface.
	sessions, err := session.NewSQLiteStore(db, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	deps := Deps{
		Config:      cfg,
		Sessions:    sessions,
		Messages:    messages,
		Faxes:       faxes,
		Contacts:    cqrs.NewContacts(coreSys),
		Snippets:    cqrs.NewSnippets(coreSys),
		Transcripts: transcripts,
		Notes:       cqrs.NewNotes(coreSys),
		Reviews:     cqrs.NewReviews(coreSys),
		Dials:       cqrs.NewDialWindows(coreSys),
		Messaging:   messaging.New(messages, blobs, gateway.NewMessageGateway(cfg.Gateway, gateway.DefaultClient()), notifier.Project, cfg.Identities),
		Fax:         fax.New(faxes, blobs, gateway.NewFaxGateway(cfg.Gateway, gateway.DefaultClient()), notifier.Project, cfg.Identities, nil),
		PhoneAPI:    phoneAPI,
		Hubs:        hubs,
		Notifier:    notifier,
		Shared:      []domain.SharedContact{{Name: "Support", Number: "2000"}},
		DB:          db,
		BlobRoot:    blobs.Root(),
	}
	for _, m := range mutate {
		m(&deps)
	}
	handler := New(deps)

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return &testServer{Server: server, handler: handler, hubs: hubs, sessions: sessions, messages: messages, faxes: faxes, transcripts: transcripts, phoneAPI: phoneAPI}
}

type client struct {
	t      testing.TB
	base   string
	server *testServer
	token  string
	http   *http.Client
}

func newClient(t *testing.T) *client {
	return clientFor(t, newTestServer(t))
}

func clientFor(t testing.TB, server *testServer) *client {
	t.Helper()
	// server.Client() returns the SAME cached *http.Client on every
	// call — setting Jar on it directly would hijack the cookies of
	// every client built earlier in the test (the first two-client test
	// tripped this as mysterious CSRF 403s). Build a private client
	// sharing only the TLS-configured transport.
	base := server.Client()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	httpClient := &http.Client{Transport: base.Transport, Jar: jar}
	c := &client{t: t, base: server.URL, server: server, http: httpClient}
	c.token = c.csrfToken()
	return c
}

func (c *client) csrfToken() string {
	resp, err := c.http.Get(c.base + "/")
	if err != nil {
		c.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body := readAll(c.t, resp)
	match := regexp.MustCompile(`name="csrf-token" content="([^"]+)"`).FindSubmatch(body)
	if match == nil {
		c.t.Fatal("no csrf token in page")
	}
	return string(match[1])
}

func readAll(t testing.TB, resp *http.Response) []byte {
	t.Helper()
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(resp.Body); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func (c *client) do(method, path string, body []byte, contentType string) (*http.Response, []byte) {
	c.t.Helper()
	var req *http.Request
	var err error
	if body == nil {
		req, err = http.NewRequest(method, c.base+path, nil)
	} else {
		req, err = http.NewRequest(method, c.base+path, bytes.NewReader(body))
	}
	if err != nil {
		c.t.Fatal(err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if c.token != "" {
		req.Header.Set("X-CSRF-Token", c.token)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	return resp, readAll(c.t, resp)
}

// login creates the server session the way the island does and then adopts
// the CSRF token the login rotated: createSession invalidates the old CSRF
// cookie (fixation defense), so a fresh masked token must come from
// GET /api/csrf before any further POST. The same dance session.js
// performs in the browser.
func (c *client) login(extension, password string) {
	c.t.Helper()
	payload, err := json.Marshal(map[string]string{"extension": extension, "password": password})
	if err != nil {
		c.t.Fatal(err)
	}
	resp, body := c.do(http.MethodPost, "/api/session", payload, "application/json")
	if resp.StatusCode != http.StatusCreated {
		c.t.Fatalf("session create: %d %s", resp.StatusCode, body)
	}
	c.adoptCsrfToken()
}

// loginRaw posts the session create WITHOUT the adoption follow-up:
// flood/limiter tests inspect the raw status themselves and re-arm via
// adoptCsrfToken only on the attempts that actually succeeded.
func (c *client) loginRaw(extension, password string) *http.Response {
	c.t.Helper()
	payload, err := json.Marshal(map[string]string{"extension": extension, "password": password})
	if err != nil {
		c.t.Fatal(err)
	}
	resp, _ := c.do(http.MethodPost, "/api/session", payload, "application/json")
	return resp
}

// adoptCsrfToken mirrors the island's post-login token adoption.
func (c *client) adoptCsrfToken() {
	c.t.Helper()
	resp, body := c.do(http.MethodGet, "/api/csrf", nil, "")
	if resp.StatusCode != http.StatusOK {
		c.t.Fatalf("csrf adoption: %d %s", resp.StatusCode, body)
	}
	var got struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(body, &got); err != nil || got.Token == "" {
		c.t.Fatalf("csrf adoption body %q: %v", body, err)
	}
	c.token = got.Token
}

// multipartBody builds a multipart form with fields and files.
func multipartBody(t *testing.T, fields map[string]string, files map[string]struct {
	Name    string
	Content []byte
}) ([]byte, string) {
	t.Helper()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	for name, value := range fields {
		if err := writer.WriteField(name, value); err != nil {
			t.Fatal(err)
		}
	}
	for field, file := range files {
		part, err := writer.CreateFormFile(field, file.Name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(file.Content); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes(), writer.FormDataContentType()
}

func TestServedPageHoldsTheDomContract(t *testing.T) {
	c := newClient(t)
	// The shell renders only for a session: an anonymous root navigation
	// redirects to /login (the dedicated front door), so every shell id
	// here is a signed-in fact. The /login page's own ids are pinned by
	// login_page_test.go against their contract block in the same file.
	c.login("1001", "pw")
	resp, body := c.do(http.MethodGet, "/", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("page status %d", resp.StatusCode)
	}
	page := string(body)
	for _, id := range domContractIDs(t) {
		if !strings.Contains(page, fmt.Sprintf("id=%q", id)) {
			t.Errorf("DOM contract broken: id %q missing from served page", id)
		}
	}
	for _, script := range []string{"/config.js", "/assets/vendor/sip.min.js", "/assets/island/app/main.js", "/htmx.min.js"} {
		if !strings.Contains(page, script) {
			t.Errorf("island script %s not referenced", script)
		}
	}
	if !strings.Contains(page, "WebPhone") {
		t.Error("brand missing")
	}
	// F19: a signed-out page is a door, not a floor plan — the tab row
	// renders only for a session that can use it. The anonymous shell
	// (deep links keep the door; / redirects to the login page) keeps the
	// #wp-nav region (the post-login re-fetch target) with zero links.
	// A FRESH client: this test's own cookie jar holds the session above.
	anon := newClient(t)
	anonResp, anonBody := anon.do(http.MethodGet, "/messages", nil, "")
	if anonResp.StatusCode != http.StatusOK {
		t.Fatalf("anonymous deep link status %d", anonResp.StatusCode)
	}
	if strings.Contains(string(anonBody), "wp-nav-link") {
		t.Error("anonymous page renders nav links — the signed-out shape is nav-free (F19)")
	}
	// The active tab is announced to screen readers with the spec-exact
	// aria-current="page"; every other tab states "false" explicitly, so
	// the shell's swap-time toggle flips between two definite values
	// (shell.js §1) instead of adding/removing the attribute.
	if !strings.Contains(page, `aria-current="page"`) {
		t.Error("served page lost aria-current=page on the active tab")
	}
	if !strings.Contains(page, `aria-current="false"`) {
		t.Error("served page lost aria-current=false on the inactive tabs")
	}
	// The toast host is the WHOLE feedback channel's live region: without
	// role="status" + aria-live, every toast (action feedback, errors,
	// the dead-session 401 notice) is invisible to screen readers. The
	// island and shell only append children to this host — they never
	// set the attributes (pinned client-side by ui.test).
	if !strings.Contains(page, `id="toasts" role="status" aria-live="polite"`) {
		t.Error("toast host lost its live-region attributes (screen readers go blind)")
	}
	// The durable inline error slot + the responseHandling override are
	// one contract: 4xx/5xx panel errors swap the server's .wp-error
	// banner into #wp-tab-error (outside #tab-content so tab swaps can
	// never remove the retarget anchor), while 401 stays swap-free (its
	// plain body must never land in a tab). Dropping either half silently
	// reverts failed actions to toast-only feedback.
	if !strings.Contains(page, `id="wp-tab-error"`) {
		t.Error("error slot #wp-tab-error missing from the shell")
	}
	configMeta := regexp.MustCompile(`name="htmx-config" content='([^']+)'`).FindStringSubmatch(page)
	if configMeta == nil {
		t.Fatal("htmx-config meta missing")
	}
	for _, marker := range []string{`"responseHandling"`, `"401","swap":false`, `"select":".wp-error"`, `"target":"#wp-tab-error"`} {
		if !strings.Contains(configMeta[1], marker) {
			t.Errorf("htmx-config responseHandling contract broken: %q missing", marker)
		}
	}
}

// TestAnonymousDeepLinksRenderTheDoorOnly pins the anonymous deep-link
// shape: every tab URL answers 200 with the shell whose tab region is
// the SignInHint door (the SPA-style entry the post-login island boot
// expects), and NO tab content — panel rows and affordances are built
// only inside the session block of renderShell, so an anonymous request
// can neither leak data nor promise an affordance (the live deployment
// answers /voicemail with this shape; pinned here so it stays a door,
// never a floor plan).
func TestAnonymousDeepLinksRenderTheDoorOnly(t *testing.T) {
	c := newClient(t)
	leaks := map[string]string{
		"/messages":  "wp-thread-rowwrap",
		"/voicemail": "wp-vm-play",
		"/reports":   "wp-reports-totals",
		"/settings":  "wp-settings-head",
	}
	for _, path := range []string{"/messages", "/messages/t1", "/fax", "/voicemail", "/history", "/reports", "/contacts", "/settings"} {
		resp, body := c.do(http.MethodGet, path, nil, "")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("anonymous %s: status %d, want 200 (the shell is the door)", path, resp.StatusCode)
		}
		page := string(body)
		if !strings.Contains(page, "wp-welcome-hint") {
			t.Errorf("anonymous %s lost the SignInHint door", path)
		}
		if marker := leaks[path]; marker != "" && strings.Contains(page, marker) {
			t.Errorf("anonymous %s leaked panel markup (%s) — tab content must build only for a session", path, marker)
		}
	}
}

// TestServedPagePreloadsIslandGraph pins the head preload contract: one
// modulepreload link per island ES module (the graph list is generated
// from the embedded files — it can only drift if the rendering loop is
// dropped) plus the preload hint for the one big classic script. The
// entry script tag sits at the END of body; without these head hints the
// browser discovers each module only after fetching and parsing its
// parent (a 17-step waterfall).
func TestServedPagePreloadsIslandGraph(t *testing.T) {
	c := newClient(t)
	// The shell renders only for a session (anonymous / redirects to the
	// login page) — the graph is a signed-in fact.
	c.login("1001", "pw")
	resp, body := c.do(http.MethodGet, "/", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("page status %d", resp.StatusCode)
	}
	page := string(body)
	before, _, ok := strings.Cut(page, "</head>")
	if !ok {
		t.Fatal("no </head> in served page")
	}
	head := before
	for _, module := range assets.IslandModules() {
		link := fmt.Sprintf(`<link rel="modulepreload" href=%q`, module)
		if !strings.Contains(head, link) {
			t.Errorf("modulepreload for %s missing from <head>", module)
		}
	}
	if got := strings.Count(head, `rel="modulepreload"`); got != len(assets.IslandModules()) {
		t.Errorf("modulepreload link count = %d, want %d (exactly the island graph)", got, len(assets.IslandModules()))
	}
	if !strings.Contains(head, `<link rel="preload" as="script" href="/assets/vendor/sip.min.js"`) {
		t.Error("preload hint for the vendored sip.js bundle missing from <head>")
	}
}

// TestShellHtmlLangFollowsSessionLang pins the <html lang> contract from
// the language leg: the served shell announces the NEGOTIATED language
// so German sessions hyphenate/announce as de. Order is wp-lang cookie
// (the island's switch) → Accept-Language "de*" → English.
func TestShellHtmlLangFollowsSessionLang(t *testing.T) {
	c := newClient(t)
	// Language negotiation is a shell fact; the shell renders only for a
	// session (anonymous / redirects to the login page).
	c.login("1001", "pw")
	cases := []struct {
		name   string
		cookie string
		accept string
		want   string
	}{
		{"cookie de beats Accept-Language en", "wp-lang=de", "en-US,en;q=0.9", `<html lang="de"`},
		{"cookie en beats Accept-Language de", "wp-lang=en", "de-DE,de;q=0.9", `<html lang="en"`},
		{"German Accept-Language without a cookie", "", "de-DE,de;q=0.9", `<html lang="de"`},
		{"English is the default", "", "en-US,en;q=0.9", `<html lang="en"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodGet, c.base+"/", nil)
			if err != nil {
				t.Fatal(err)
			}
			if tc.cookie != "" {
				req.Header.Set("Cookie", tc.cookie)
			}
			if tc.accept != "" {
				req.Header.Set("Accept-Language", tc.accept)
			}
			resp, err := c.http.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			body := readAll(t, resp)
			_ = resp.Body.Close()
			if !bytes.Contains(body, []byte(tc.want)) {
				t.Errorf("served shell missing %s", tc.want)
			}
		})
	}
}

// TestNotFoundRendersTheShell pins error-page parity (re-verified
// 2026-09-20 after the templ-components adoption): unknown paths answer
// 404 with the app shell and the styled error panel, not Go's bare
// "404 page not found" text — a stray deep link keeps the chrome and the
// reload affordance.
func TestFaviconAnswersBothNames(t *testing.T) {
	c := newClient(t)
	for _, path := range []string{"/favicon.svg", "/favicon.ico"} {
		resp, body := c.do(http.MethodGet, path, nil, "")
		if resp.StatusCode != http.StatusOK {
			t.Errorf("%s: status %d", path, resp.StatusCode)
			continue
		}
		if ct := resp.Header.Get("Content-Type"); ct != "image/svg+xml" {
			t.Errorf("%s: content-type %q", path, ct)
		}
		if len(body) == 0 {
			t.Errorf("%s: empty body", path)
		}
	}
}

// TestServedPageSatisfiesStrictCSP guards the strict-CSP contract: the
// page serves ZERO inline scripts and script-src allows none — no hashes,
// no unsafe-inline — so a dependency bump can never silently change
// served script bytes (the theme preload ships as the same-origin
// /assets/theme-preload.js instead; see contentSecurityPolicy in
// server.go). It also pins the htmx-config meta (keeps htmx from
// injecting CSP-hostile inline indicator styles) and the icon link
// (without it browsers request /favicon.ico and 404).
func TestServedPageSatisfiesStrictCSP(t *testing.T) {
	c := newClient(t)
	// The shell renders only for a session (anonymous / redirects to the
	// login page, whose nonce lane has its own test).
	c.login("1001", "pw")
	resp, body := c.do(http.MethodGet, "/", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("page status %d", resp.StatusCode)
	}
	page := string(body)

	scriptSrc := regexp.MustCompile(`script-src[^;]*`).FindString(resp.Header.Get("Content-Security-Policy"))
	if scriptSrc == "" {
		t.Fatal("no script-src directive in CSP header")
	}
	if hashes := regexp.MustCompile(`'sha256-[^']+'|'unsafe-inline'`).FindAllString(scriptSrc, -1); len(hashes) > 0 {
		t.Errorf("script-src must allow no hashes and no unsafe-inline (zero inline scripts), found %v", hashes)
	}
	for _, match := range regexp.MustCompile(`(?s)<script([^>]*)>`).FindAllSubmatch(body, -1) {
		if !strings.Contains(string(match[1]), "src=") {
			t.Errorf("page serves an inline <script> without src: %.80s", match[0])
		}
	}
	if !strings.Contains(page, `<script src="/assets/theme-preload.js"></script>`) {
		t.Error("theme preload script tag missing: forced themes would flash the OS theme before shell.js runs")
	}
	if !strings.Contains(page, `interactive-widget=resizes-content`) {
		t.Error("keyboard viewport meta missing: the on-screen keyboard would cover the sticky composer on Chromium")
	}

	for _, forbidden := range []string{" onclick=", " onload=", " javascript:"} {
		if strings.Contains(page, forbidden) {
			t.Errorf("page contains CSP-hostile inline handler %q", forbidden)
		}
	}
	if !strings.Contains(page, `"includeIndicatorStyles":false`) {
		t.Error("htmx-config meta missing: htmx would inject CSP-hostile inline indicator styles")
	}
	if !strings.Contains(page, `<link rel="icon" href="/favicon.svg">`) {
		t.Error("icon link missing: browsers would request /favicon.ico and 404")
	}
	if !strings.Contains(page, `<link rel="manifest" href="/manifest.webmanifest">`) {
		t.Error("manifest link missing: install-as-app would never be offered")
	}
}

func TestStaticAssetsServe(t *testing.T) {
	c := newClient(t)
	for path, wantContains := range map[string]string{
		"/htmx.min.js":                    "htmx",
		"/htmx-ext.js":                    "Idiomorph",
		"/assets/app.css":                 "--accent",
		"/assets/shell.js":                "data-dial",
		"/assets/island/app/main.js":      "resumeSession",
		"/assets/island/app/shortcuts.js": "MediaPlayPause",
		"/assets/island/app/session.js":   "initSseLiveIndicator",
		// The dial alphabet is a cross-side contract: the island regex must
		// keep letters exactly like domain.sanitizeDialable (see
		// TestParsePhoneSanitizesLikeTheIsland). Grepping the literal pins
		// a one-sided regex drift at build time.
		"/assets/island/app/calls.js":      "replace(/[^\\d+*#a-zA-Z]/g, \"\")",
		"/assets/island/app/panels.js":     "replace(/[^\\d+*#a-zA-Z]/g, \"\")",
		"/assets/vendor/sip.min.js":        "UserAgent",
		"/assets/login-page.js":            "api/session",
		"/config.js":                       "window.PBX_CONFIG",
		"/favicon.svg":                     "<svg",
		"/assets/island/icon-192.png":      "\x89PNG\r\n\x1a\n",
		"/assets/island/icon-512.png":      "\x89PNG\r\n\x1a\n",
		"/assets/island/icon-maskable.svg": "<svg",
	} {
		resp, body := c.do(http.MethodGet, path, nil, "")
		if resp.StatusCode != http.StatusOK {
			t.Errorf("%s: status %d", path, resp.StatusCode)
			continue
		}
		if !strings.Contains(string(body), wantContains) {
			t.Errorf("%s: body does not contain %q", path, wantContains)
		}
	}
}

// TestAppStylesheetCarriesTheIslandRules pins the ONE-stylesheet merge
// (2026-12-01): the phone island's rules ride app.css — the served
// bytes must carry the island's fixed chrome (the SSE live dot) and its
// scoped generic classes, and no island stylesheet may come back.
func TestAppStylesheetCarriesTheIslandRules(t *testing.T) {
	c := newClient(t)
	for path, want := range map[string]string{
		"/assets/app.css":               "#wp-sse-live",
		"/assets/app.css:island":        ".island .card",
		"/assets/app.css:keypad":        "#keypad button",
		"/assets/island/style.css:gone": "",
	} {
		fetchPath := path
		if before, _, ok := strings.Cut(path, ":"); ok {
			fetchPath = before
		}
		resp, body := c.do(http.MethodGet, fetchPath, nil, "")
		if strings.HasSuffix(path, ":gone") {
			if resp.StatusCode != http.StatusNotFound {
				t.Errorf("%s: status %d, want 404 (the island stylesheet was merged into app.css)", fetchPath, resp.StatusCode)
			}
			continue
		}
		if resp.StatusCode != http.StatusOK {
			t.Errorf("%s: status %d", fetchPath, resp.StatusCode)
			continue
		}
		if !strings.Contains(string(body), want) {
			t.Errorf("%s: body does not contain %q", fetchPath, want)
		}
	}
}

// TestManifestAnswersInstallabilityContract pins the PWA-LITE install
// surface (2026-10-23 native-app decision, P0; the service-worker NOT-DO
// of the 2026-09-22 spike stands): the manifest serves as
// application/manifest+json, parses, carries the standalone-install
// minimums, and every declared icon actually serves — a manifest pointing
// at a 404 would silently kill installability while every other gate
// stays green.
func TestManifestAnswersInstallabilityContract(t *testing.T) {
	c := newClient(t)
	resp, body := c.do(http.MethodGet, "/manifest.webmanifest", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("manifest status %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "application/manifest+json" {
		t.Errorf("manifest content-type %q, want application/manifest+json", ct)
	}
	var m struct {
		Name       string `json:"name"`
		StartURL   string `json:"start_url"`
		Display    string `json:"display"`
		ThemeColor string `json:"theme_color"`
		Icons      []struct {
			Src     string `json:"src"`
			Type    string `json:"type"`
			Purpose string `json:"purpose"`
		} `json:"icons"`
	}
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("manifest is not valid JSON: %v", err)
	}
	if m.Name != "WebPhone" {
		t.Errorf("manifest name %q", m.Name)
	}
	if m.StartURL != "/" || m.Display != "standalone" {
		t.Errorf("manifest start_url %q display %q, want / + standalone", m.StartURL, m.Display)
	}
	if m.ThemeColor == "" {
		t.Error("manifest theme_color missing: the install splash and title bar would fall back to browser defaults")
	}
	maskable := 0
	for _, icon := range m.Icons {
		if icon.Purpose == "maskable" {
			maskable++
		}
		iresp, ibody := c.do(http.MethodGet, icon.Src, nil, "")
		if iresp.StatusCode != http.StatusOK {
			t.Errorf("manifest icon %s: status %d", icon.Src, iresp.StatusCode)
			continue
		}
		if icon.Type == "image/png" {
			if ct := iresp.Header.Get("Content-Type"); ct != "image/png" {
				t.Errorf("manifest icon %s: content-type %q", icon.Src, ct)
			}
			if len(ibody) < 8 || string(ibody[:8]) != "\x89PNG\r\n\x1a\n" {
				t.Errorf("manifest icon %s: body is not a PNG", icon.Src)
			}
		}
	}
	if maskable < 2 {
		t.Errorf("manifest declares %d maskable icons, want at least the 192 and 512 pair", maskable)
	}
}

func TestConfigJSContract(t *testing.T) {
	c := newClient(t)
	resp, body := c.do(http.MethodGet, "/config.js", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatal(resp.StatusCode)
	}
	cfg := string(body)
	for _, fragment := range []string{"window.PBX_CONFIG", `"websocketPath":"/sip"`, `"phoneApi":false`} {
		if !strings.Contains(cfg, fragment) {
			t.Errorf("config.js missing %s", fragment)
		}
	}
}

func TestMetricsServesAggregatesOnly(t *testing.T) {
	c := newClient(t)
	c.login("1001", "pw")

	form, contentType := multipartBody(t, map[string]string{"to": "+441632960961", "body": "metric probe"}, nil)
	if resp, _ := c.do(http.MethodPost, "/messages/send", form, contentType); resp.StatusCode != http.StatusOK {
		t.Fatalf("send: %d", resp.StatusCode)
	}

	resp, body := c.do(http.MethodGet, "/metrics", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("metrics: %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Fatalf("metrics content-type: %q", ct)
	}
	page := string(body)
	for _, want := range []string{
		"webphone_build_info",
		"webphone_uptime_seconds",
		"webphone_threads_total 1",
		"webphone_messages_total 1",
		"webphone_transcripts_total 0",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("metrics missing %s:\n%s", want, page)
		}
	}
	// AGGREGATES ONLY: a scraped metrics body must never carry
	// per-extension or per-number data. The extension is asserted in its
	// LABEL form only — a bare `1001` can legitimately appear inside a
	// float's decimal digits (CI run 43159504844: a duration sum,
	// 0.027210017000000003, happened to contain the digit sequence and
	// red the suite as a phantom extension leak). The phone number and
	// body text are not float-representable, so they stay whole-string.
	for _, leak := range []string{`"1001"`, "+441632960961", "metric probe"} {
		if strings.Contains(page, leak) {
			t.Errorf("metrics leaks %q — aggregates only:\n%s", leak, page)
		}
	}
	// The CRM integration is off in this deployment: its metric family
	// must be absent entirely, not published as zeros.
	if strings.Contains(page, "webphone_crm_lookups_total") {
		t.Errorf("metrics publishes CRM lookups with the integration off:\n%s", page)
	}
}

// threadGateForTest boots the journal-backed thread store (the notifier's
// messages seam since SUPERB A34).
func threadGateForTest(t testing.TB) readmodels.ThreadGate {
	t.Helper()
	sys, err := cqrs.NewThreadsSystem(context.Background(), "file:"+filepath.Join(t.TempDir(), "system.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sys.Close() })
	return cqrs.NewThreads(sys)
}

// faxGateForTest boots the journal-backed fax store (the notifier's
// fax seam since SUPERB Phase 6).
func faxGateForTest(t testing.TB) readmodels.FaxGate {
	t.Helper()
	sys, err := cqrs.NewFaxesSystem(context.Background(), "file:"+filepath.Join(t.TempDir(), "system.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sys.Close() })
	return cqrs.NewFaxes(sys)
}
