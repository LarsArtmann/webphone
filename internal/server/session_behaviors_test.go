// Black-box behavior specs for the session surface: what a signed-in
// extension (or an attacker with her browser) can observe through HTTP.
// These run beside the white-box suite in package server; the Ginkgo
// specs describe the login/logout contract from the outside, the way the
// island experiences it.
package server_test

import (
	"bytes"
	"encoding/json/v2"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/larsartmann/webphone/internal/blob"
	"github.com/larsartmann/webphone/internal/config"
	"github.com/larsartmann/webphone/internal/config/phoneapi"
	"github.com/larsartmann/webphone/internal/fax"
	"github.com/larsartmann/webphone/internal/gateway"
	"github.com/larsartmann/webphone/internal/messaging"
	"github.com/larsartmann/webphone/internal/pbx"
	"github.com/larsartmann/webphone/internal/server"
	"github.com/larsartmann/webphone/internal/session"
	"github.com/larsartmann/webphone/internal/store"
	"github.com/larsartmann/webphone/internal/web/views"

	"path/filepath"

	"context"
	cqrs "github.com/larsartmann/webphone/internal/cqrs"
)

// webphone is the subject under test: one running instance on a random
// port, plus the cookie-carrying browser client that talks to it.
type webphone struct {
	base   string
	client *http.Client
	token  string
}

// start boots a fresh instance; phoneAPI is the seam the login
// credential proof rides (nil = loopback dev mode, no verification).
func start(t GinkgoTInterface, phoneAPI *pbx.Client, mutate ...func(*config.Config)) *webphone {
	db, err := store.Open(":memory:")
	Expect(err).NotTo(HaveOccurred())
	t.Cleanup(func() { _ = db.Close() })

	blobs, err := blob.New(t.TempDir())
	Expect(err).NotTo(HaveOccurred())
	if phoneAPI == nil {
		phoneAPI, err = pbx.NewClient(phoneapi.Config{})
		Expect(err).NotTo(HaveOccurred())
	}

	hubs := server.NewHubs()
	coreSys, err := cqrs.NewCoreSystem(context.Background(), "file:"+filepath.Join(t.TempDir(), "system.db"))
	Expect(err).NotTo(HaveOccurred())
	t.Cleanup(func() { _ = coreSys.Close() })
	notifier := server.NewNotifier(hubs, cqrs.NewThreads(coreSys), cqrs.NewFaxes(coreSys), nil, nil, false, views.FaxCapability{Send: true, Receive: true})
	cfg := config.Config{
		Addr: ":0", DataDir: t.TempDir(), WebsocketPath: "/sip",
		SessionTTL: time.Hour,
		Gateway:    config.Gateway{Mode: config.GatewayLoopback, WebhookSecret: "test-secret"},
	}
	for _, m := range mutate {
		m(&cfg)
	}
	coreSys, sysErr := cqrs.NewCoreSystem(context.Background(), "file:"+filepath.Join(t.TempDir(), "system.db"))
	if sysErr != nil {
		t.Fatal(sysErr)
	}
	t.Cleanup(func() { _ = coreSys.Close() })
	messages := cqrs.NewThreads(coreSys)
	faxes := cqrs.NewFaxes(coreSys)
	handler := server.New(server.Deps{
		Config:    cfg,
		Messages:  messages,
		Faxes:     faxes,
		Contacts:  cqrs.NewContacts(coreSys),
		Messaging: messaging.New(messages, blobs, gateway.NewMessageGateway(cfg.Gateway, gateway.DefaultClient()), notifier.Project, cfg.Identities),
		Fax:       fax.New(faxes, blobs, gateway.NewFaxGateway(cfg.Gateway, gateway.DefaultClient()), notifier.Project, cfg.Identities, nil),
		PhoneAPI:  phoneAPI,
		Hubs:      hubs,
		DB:        db,
		BlobRoot:  blobs.Root(),
		// The store row must live and die by the configured idle window,
		// exactly like the production SQLite wiring (app.go passes
		// cfg.SessionTTL); renewal specs shrink the window through the
		// mutate hook and would never see expiry with a hardcoded hour.
		Sessions: session.NewMemStore(cfg.SessionTTL),
	})

	jars, err := cookiejar.New(nil)
	Expect(err).NotTo(HaveOccurred())
	httpClient := &http.Client{Jar: jars}
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	wp := &webphone{base: srv.URL, client: httpClient}
	wp.token = wp.csrfToken()
	return wp
}

func mustURL(base string) *url.URL {
	parsed, err := url.Parse(base)
	Expect(err).NotTo(HaveOccurred())
	return parsed
}

var _ = Describe("Signing in", func() {
	var wp *webphone

	When("the PBX directory accepts the credentials (loopback dev: no phone API)", func() {
		BeforeEach(func() {
			wp = start(GinkgoT(), nil)
		})

		It("opens a session cookie that unlocks the tab data", func() {
			wp.loginExpecting("1001", "secret", http.StatusCreated)
			Expect(wp.sessionCookie()).NotTo(BeNil())

			resp, _ := wp.get("/partials/nav")
			Expect(resp.StatusCode).To(Equal(http.StatusOK))
		})

		It("rotates the CSRF token so the very next POST still validates", func() {
			wp.loginExpecting("1001", "secret", http.StatusCreated)
			wp.adoptFreshCSRFToken()

			resp, _ := wp.postRaw("/messages/not-a-thread/read", nil)
			Expect(resp.StatusCode).To(Equal(http.StatusNotFound))
		})
	})

	When("the extension carries no dialable characters", func() {
		BeforeEach(func() {
			wp = start(GinkgoT(), nil)
		})

		It("rejects the login without minting a session", func() {
			// Punctuation-only is invalid after sanitization. Letters, by
			// contrast, ARE valid extensions server-side (some PBXs use
			// alphanumeric SIP user parts) — unlike the island's dial-field
			// regex, which strips them.
			wp.loginExpecting("!!!", "secret", http.StatusBadRequest)
			Expect(wp.sessionCookie()).To(BeNil())
		})
	})

	DescribeTable("rejecting broken login bodies",
		func(body string, wantStatus int) {
			wp = start(GinkgoT(), nil)
			resp, _ := wp.postRaw("/api/session", []byte(body))
			Expect(resp.StatusCode).To(Equal(wantStatus))
		},
		Entry("a missing password", `{"extension":"1001"}`, http.StatusBadRequest),
		Entry("invalid JSON", `{oops`, http.StatusBadRequest),
	)
})

var _ = Describe("Signing out", func() {
	It("ends the session so the tab data stops answering", func() {
		wp := start(GinkgoT(), nil)
		wp.loginExpecting("1001", "secret", http.StatusCreated)
		wp.adoptFreshCSRFToken()

		resp, _ := wp.do(http.MethodDelete, "/api/session", nil)
		Expect(resp.StatusCode).To(Equal(http.StatusNoContent))

		// The nav partial renders anonymously by design; a session-gated
		// tab partial is the honest probe for "signed out".
		resp, _ = wp.get("/partials/messages")
		Expect(resp.StatusCode).To(Equal(http.StatusUnauthorized))
	})
})

var _ = Describe("A forged login without a reachable PBX", func() {
	It("fails closed instead of minting an unverified session", func() {
		// A phone API configured but unreachable must NOT fall back to
		// trust: the forged-session fix deliberately fails closed (502).
		wp := start(GinkgoT(), deadPhoneAPI(GinkgoT()))
		wp.loginExpecting("1001", "anything", http.StatusBadGateway)
		Expect(wp.sessionCookie()).To(BeNil())
	})
})

var _ = Describe("A TLS-fronted deployment (https trusted origins)", func() {
	It("mints the session cookie Secure and rotates CSRF with matching attributes", func() {
		// Behind the consuming stack's TLS-terminating proxy r.TLS is nil
		// on every request; the https trusted-origin signal must carry the
		// Secure flag for BOTH cookies (the CSRF one always did — this pins
		// the session cookie joining it, and the login-rotation deletion
		// cookie matching what it deletes).
		wp := start(GinkgoT(), nil, func(c *config.Config) {
			c.CSRF.TrustedOrigins = []string{"https://pbx.example.com"}
		})
		payload, err := json.Marshal(map[string]string{"extension": "1001", "password": "pw"})
		Expect(err).NotTo(HaveOccurred())
		resp, _ := wp.postRaw("/api/session", payload)
		Expect(resp.StatusCode).To(Equal(http.StatusCreated))

		// Assert on the raw Set-Cookie headers (not the client jar):
		// cookie jars rightly refuse to store Secure cookies received over
		// the suite's plain-HTTP test server, so the jar is the wrong oracle
		// for the flag.
		var sessionCookie, csrfDeletion *http.Cookie
		for _, cookie := range resp.Cookies() {
			switch {
			case cookie.Name == "webphone_session":
				sessionCookie = cookie
			case cookie.Name == "csrf_token" && cookie.MaxAge < 0:
				csrfDeletion = cookie
			}
		}
		Expect(sessionCookie).NotTo(BeNil())
		Expect(sessionCookie.Secure).To(BeTrue(), "proxy-fronted deployments derive Secure from the https trusted origins")
		Expect(csrfDeletion).NotTo(BeNil(), "login must rotate the CSRF cookie")
		Expect(csrfDeletion.Secure).To(BeTrue(), "the deletion cookie must match the real CSRF cookie's Secure attribute")
	})

	It("re-issues the sliding-renewal cookie Secure", func() {
		// Renewal (activity past the idle window's halfway point) re-issues
		// the cookie through the same CookiePolicy login used. This drives
		// one past-half-life request under TLS-fronted config — r.TLS stays
		// nil behind the suite's plain-HTTP server, so a re-issue that
		// forgot the policy would downgrade the browser cookie mid-session.
		const idle = 1200 * time.Millisecond
		wp := start(GinkgoT(), nil, func(c *config.Config) {
			c.CSRF.TrustedOrigins = []string{"https://pbx.example.com"}
			c.SessionTTL = idle
			c.SessionMaxTTL = 3 * idle
		})
		payload, err := json.Marshal(map[string]string{"extension": "1001", "password": "pw"})
		Expect(err).NotTo(HaveOccurred())
		loginResp, _ := wp.postRaw("/api/session", payload)
		Expect(loginResp.StatusCode).To(Equal(http.StatusCreated))
		minted := setCookieNamed(loginResp, session.CookieName)
		Expect(minted).NotTo(BeNil())
		Expect(minted.Secure).To(BeTrue(), "login behind the proxy mints Secure; the renewal ride starts from this state")

		// While more than half the idle window remains, the half-life
		// throttle must re-issue nothing at all.
		young := wp.probeSession(minted.Value)
		Expect(young.StatusCode).To(Equal(http.StatusOK))
		Expect(setCookieNamed(young, session.CookieName)).To(BeNil(), "young sessions re-issue nothing (the half-life throttle)")

		// Past the halfway point the same activity re-issues the cookie —
		// Secure, same token, with the server's remaining lifetime.
		time.Sleep(idle/2 + 100*time.Millisecond)
		renewedResp := wp.probeSession(minted.Value)
		Expect(renewedResp.StatusCode).To(Equal(http.StatusOK))
		renewed := setCookieNamed(renewedResp, session.CookieName)
		Expect(renewed).NotTo(BeNil(), "past-half-life activity must re-issue the session cookie")
		Expect(renewed.Secure).To(BeTrue(), "the re-issue must carry Secure exactly like the login Set-Cookie")
		Expect(renewed.Value).To(Equal(minted.Value), "sliding renewal keeps the token; only the window moves")
		Expect(renewed.MaxAge).To(BeNumerically(">", 0), "the re-issue carries the server's remaining lifetime")
	})
})

// --- helpers -------------------------------------------------------------

func (wp *webphone) csrfToken() string {
	resp, err := wp.client.Get(wp.base + "/")
	Expect(err).NotTo(HaveOccurred())
	defer func() { _ = resp.Body.Close() }()
	body := readAllBody(resp)
	match := regexp.MustCompile(`name="csrf-token" content="([^"]+)"`).FindSubmatch(body)
	Expect(match).NotTo(BeNil(), "served page must carry the csrf meta tag")
	return string(match[1])
}

func (wp *webphone) adoptFreshCSRFToken() {
	resp, err := wp.client.Get(wp.base + "/api/csrf")
	Expect(err).NotTo(HaveOccurred())
	defer func() { _ = resp.Body.Close() }()
	Expect(resp.StatusCode).To(Equal(http.StatusOK))
	var got struct {
		Token string `json:"token"`
	}
	Expect(json.Unmarshal(readAllBody(resp), &got)).To(Succeed())
	Expect(got.Token).NotTo(BeEmpty())
	wp.token = got.Token
}

func (wp *webphone) loginExpecting(extension, password string, wantStatus int) {
	payload, err := json.Marshal(map[string]string{"extension": extension, "password": password})
	Expect(err).NotTo(HaveOccurred())
	resp, _ := wp.postRaw("/api/session", payload)
	Expect(resp.StatusCode).To(Equal(wantStatus))
}

func (wp *webphone) postRaw(path string, body []byte) (*http.Response, []byte) {
	req, err := http.NewRequest(http.MethodPost, wp.base+path, bytes.NewReader(body))
	Expect(err).NotTo(HaveOccurred())
	req.Header.Set("Content-Type", "application/json")
	if wp.token != "" {
		req.Header.Set("X-CSRF-Token", wp.token)
	}
	resp, err := wp.client.Do(req)
	Expect(err).NotTo(HaveOccurred())
	return resp, readAllBody(resp)
}

func (wp *webphone) get(path string) (*http.Response, []byte) {
	return wp.do(http.MethodGet, path, nil)
}

func (wp *webphone) do(method, path string, body []byte) (*http.Response, []byte) {
	req, err := http.NewRequest(method, wp.base+path, bytes.NewReader(body))
	Expect(err).NotTo(HaveOccurred())
	if wp.token != "" {
		req.Header.Set("X-CSRF-Token", wp.token)
	}
	resp, err := wp.client.Do(req)
	Expect(err).NotTo(HaveOccurred())
	return resp, readAllBody(resp)
}

// setCookieNamed picks one Set-Cookie by name from a raw response: the
// specs assert attributes on the raw Set-Cookie bytes because cookie
// jars refuse to store Secure cookies received over plain HTTP.
func setCookieNamed(resp *http.Response, name string) *http.Cookie {
	for _, cookie := range resp.Cookies() {
		if cookie.Name == name {
			return cookie
		}
	}
	return nil
}

// probeSession GETs /api/session carrying the raw session token by hand:
// the jar never stored the Secure cookie over the suite's plain HTTP, so
// the spec drives the header itself.
func (wp *webphone) probeSession(token string) *http.Response {
	req, err := http.NewRequest(http.MethodGet, wp.base+"/api/session", nil)
	Expect(err).NotTo(HaveOccurred())
	req.Header.Set("Cookie", session.CookieName+"="+token)
	resp, err := wp.client.Do(req)
	Expect(err).NotTo(HaveOccurred())
	_ = readAllBody(resp)
	return resp
}

func (wp *webphone) sessionCookie() *http.Cookie {
	for _, cookie := range wp.client.Jar.Cookies(mustURL(wp.base)) {
		if cookie.Name == "webphone_session" && cookie.Value != "" {
			return cookie
		}
	}
	return nil
}

func readAllBody(resp *http.Response) []byte {
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(resp.Body)
	return buf.Bytes()
}

// deadPhoneAPI builds a configured seam whose event socket port is
// closed: a deployment whose PBX cannot be asked at all.
func deadPhoneAPI(t GinkgoTInterface) *pbx.Client {
	passwordFile := filepath.Join(t.TempDir(), "esl-password")
	Expect(os.WriteFile(passwordFile, []byte("stub socket secret\n"), 0o600)).To(Succeed())
	client, err := pbx.NewClient(phoneapi.Config{
		ESLHost:         "127.0.0.1",
		ESLPort:         1,
		ESLPasswordFile: passwordFile,
		Domain:          "pbx.test",
		VoicemailDB:     "/nonexistent/voicemail_default.db",
		CDRFile:         "/nonexistent/Master.csv",
	})
	Expect(err).NotTo(HaveOccurred())
	t.Cleanup(func() { _ = client.Close() })
	return client
}
