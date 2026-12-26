package server

import (
	"context"
	"encoding/json/v2"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	cqrshtmx "github.com/larsartmann/cqrs-htmx/v4"

	"github.com/larsartmann/webphone/internal/store"
)

// TestHealthzReportsOkWhenBackingResourcesAnswer pins the honest-healthz
// contract (200 path): the endpoint reflects real probes, not a constant.
func TestHealthzReportsOkWhenBackingResourcesAnswer(t *testing.T) {
	server := newTestServer(t)
	c := clientFor(t, server)

	resp, body := c.do(http.MethodGet, "/healthz", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("healthz status %d, want 200", resp.StatusCode)
	}

	var report struct {
		Status string `json:"status"`
		Checks map[string]struct {
			Status string `json:"status"`
		} `json:"checks"`
	}
	if err := json.Unmarshal(body, &report); err != nil {
		t.Fatalf("healthz body is not the readiness JSON: %v (%s)", err, body)
	}
	if report.Status != "ok" {
		t.Errorf("healthz status %q, want ok", report.Status)
	}
	for _, name := range []string{"sqlite", "blob-dir"} {
		check, ok := report.Checks[name]
		if !ok {
			t.Errorf("healthz missing %q check", name)
			continue
		}
		if check.Status != "ok" {
			t.Errorf("%s check status %q, want ok", name, check.Status)
		}
	}
}

// TestHealthzNamesTheFailingCheck pins the 503 path: a broken resource
// turns the endpoint degraded AND says which check failed — the old
// constant "ok" could never do this.
func TestHealthzNamesTheFailingCheck(t *testing.T) {
	t.Run("closed sqlite", func(t *testing.T) {
		db, err := store.Open(":memory:")
		if err != nil {
			t.Fatal(err)
		}
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
		server := newTestServerWithPhoneAPI(t, nil, func(d *Deps) { d.DB = db })
		c := clientFor(t, server)

		resp, body := c.do(http.MethodGet, "/healthz", nil, "")
		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Fatalf("healthz status %d, want 503 (body %s)", resp.StatusCode, body)
		}
		if !strings.Contains(string(body), `"sqlite"`) {
			t.Errorf("503 body does not name the sqlite check: %s", body)
		}
	})

	t.Run("unwritable blob dir", func(t *testing.T) {
		blocked := filepath.Join(t.TempDir(), "file", "blocked")
		if err := os.WriteFile(filepath.Dir(blocked), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		server := newTestServerWithPhoneAPI(t, nil, func(d *Deps) { d.BlobRoot = blocked })
		c := clientFor(t, server)

		resp, body := c.do(http.MethodGet, "/healthz", nil, "")
		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Fatalf("healthz status %d, want 503 (body %s)", resp.StatusCode, body)
		}
		if !strings.Contains(string(body), `"blob-dir"`) {
			t.Errorf("503 body does not name the blob-dir check: %s", body)
		}
	})
}

// TestHealthzProbesThePasskeyIdentityLayer pins the conditional third
// leg: a wired identity layer joins the readiness truth — a broken
// usermgmt.db degrades healthz naming "userauth" instead of surfacing as
// unexplained passkey 503s — while mode-off deployments (the tests
// above) keep probing exactly the two resources they have.
func TestHealthzProbesThePasskeyIdentityLayer(t *testing.T) {
	t.Run("wired and healthy", func(t *testing.T) {
		server, _ := newPasskeyServer(t)
		c := clientFor(t, server)

		resp, body := c.do(http.MethodGet, "/healthz", nil, "")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("healthz status %d, want 200 (body %s)", resp.StatusCode, body)
		}
		if !strings.Contains(string(body), `"userauth"`) {
			t.Errorf("healthz body does not carry the userauth check: %s", body)
		}
	})

	t.Run("closed usermgmt db", func(t *testing.T) {
		server, svc := newPasskeyServer(t)
		// Shutdown closes usermgmt.db; the rest of the app stays healthy,
		// so the 503 must come from the userauth leg alone.
		if err := svc.Shutdown(); err != nil {
			t.Fatal(err)
		}
		c := clientFor(t, server)

		resp, body := c.do(http.MethodGet, "/healthz", nil, "")
		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Fatalf("healthz status %d, want 503 (body %s)", resp.StatusCode, body)
		}
		if !strings.Contains(string(body), `"userauth"`) {
			t.Errorf("503 body does not name the userauth check: %s", body)
		}
	})
}

// TestHealthzProbesTheCRMSeam pins the conditional CRM leg (issue #9):
// a configured CRM joins readiness with an AUTHENTICATED probe — a
// revoked token reddens healthz naming "crm", and because a failure is
// never memoized it stays red on every request — while an unconfigured
// deployment keeps probing exactly the resources it has (no crm check
// in the body at all). A SUCCESS is remembered for the client's memo
// TTL, so repeat readiness reads cost the CRM one request.
func TestHealthzProbesTheCRMSeam(t *testing.T) {
	t.Run("configured and authorized", func(t *testing.T) {
		stub := &crmStub{}
		resolver := crmResolverFor(t, stub)
		server := newTestServerWithPhoneAPI(t, nil, func(d *Deps) { d.CRM = resolver })
		c := clientFor(t, server)

		resp, body := c.do(http.MethodGet, "/healthz", nil, "")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("healthz status %d, want 200 (body %s)", resp.StatusCode, body)
		}
		if !strings.Contains(string(body), `"crm"`) {
			t.Errorf("healthz body does not carry the crm check: %s", body)
		}
		// Repeat reads inside the health memo TTL cost the CRM ONE
		// request (the dashboard's once-a-second batches ride this leg).
		for range 2 {
			if resp, body := c.do(http.MethodGet, "/healthz", nil, ""); resp.StatusCode != http.StatusOK {
				t.Fatalf("repeat healthz: %d (body %s)", resp.StatusCode, body)
			}
		}
		stub.mu.Lock()
		hits := len(stub.lookupNumbers)
		stub.mu.Unlock()
		if hits != 1 {
			t.Errorf("CRM saw %d lookup(s) for 3 readiness reads inside the memo TTL, want 1", hits)
		}
	})

	t.Run("revoked token reddens every request", func(t *testing.T) {
		// The token is revoked: every authenticated round trip 401s.
		stub := &crmStub{lookupStatus: http.StatusUnauthorized}
		resolver := crmResolverFor(t, stub)
		server := newTestServerWithPhoneAPI(t, nil, func(d *Deps) { d.CRM = resolver })
		c := clientFor(t, server)

		resp, body := c.do(http.MethodGet, "/healthz", nil, "")
		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Fatalf("healthz with a revoked token: %d, want 503 (body %s)", resp.StatusCode, body)
		}
		if !strings.Contains(string(body), `"crm"`) {
			t.Errorf("503 body does not name the crm check: %s", body)
		}
		if !strings.Contains(string(body), "rotate the CRM token credential") {
			t.Errorf("503 body does not carry the fix: %s", body)
		}
		// A failure is never memoized: the second read asks the CRM again
		// and answers the same 503.
		if resp, body := c.do(http.MethodGet, "/healthz", nil, ""); resp.StatusCode != http.StatusServiceUnavailable {
			t.Fatalf("second healthz with a revoked token: %d, want 503 (a failure must not be memoized; body %s)", resp.StatusCode, body)
		}
		stub.mu.Lock()
		hits := len(stub.lookupNumbers)
		stub.mu.Unlock()
		if hits != 2 {
			t.Errorf("CRM saw %d lookup(s) for 2 readiness reads with a revoked token, want 2", hits)
		}
	})

	t.Run("unconfigured deployment carries no crm check", func(t *testing.T) {
		server := newTestServerWithPhoneAPI(t, nil, func(d *Deps) { d.CRM = nil })
		c := clientFor(t, server)

		resp, body := c.do(http.MethodGet, "/healthz", nil, "")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("healthz status %d, want 200 (body %s)", resp.StatusCode, body)
		}
		if strings.Contains(string(body), `"crm"`) {
			t.Errorf("CRM-less deployment must not carry a crm check: %s", body)
		}
	})
}

// failedProjectionProvider reports one worker past its restart budget —
// the state the real projectionhost reaches when a projection keeps
// erroring. It stands in for the wired service so the wiring's honesty is
// pinnable without manufacturing a real failed worker.
type failedProjectionProvider struct{}

func (failedProjectionProvider) ProjectionStatuses() []cqrshtmx.ProjectionStatusEntry {
	return []cqrshtmx.ProjectionStatusEntry{{
		Name:      "user-views",
		Status:    cqrshtmx.ProjectionStatusFailed,
		LastError: "boom: projection kept erroring",
	}}
}

// TestHealthzNamesAFailedIdentityProjection pins the projections leg of
// the passkey-gated readiness truth (deep-dive finding 1): a projection
// worker that exhausted its restart budget degrades healthz — the DB ping
// alone stays green while logins cannot be served — naming BOTH the
// "projections" check and the failed worker.
func TestHealthzNamesAFailedIdentityProjection(t *testing.T) {
	t.Run("failed worker", func(t *testing.T) {
		server, _ := newPasskeyServerWithConfig(t, nil, func(d *Deps) {
			d.ProjectionStatus = failedProjectionProvider{}
		})
		c := clientFor(t, server)

		resp, body := c.do(http.MethodGet, "/healthz", nil, "")
		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Fatalf("healthz status %d, want 503 (body %s)", resp.StatusCode, body)
		}
		if !strings.Contains(string(body), `"projections"`) {
			t.Errorf("503 body does not name the projections check: %s", body)
		}
		if !strings.Contains(string(body), "user-views") {
			t.Errorf("503 body does not name the failed projection: %s", body)
		}
	})

	t.Run("wired and drained", func(t *testing.T) {
		// The default provider (the real service) joins healthz and stays
		// green once workers drained: passkey-on deployments keep a 200.
		server, _ := newPasskeyServer(t)
		c := clientFor(t, server)

		resp, body := c.do(http.MethodGet, "/healthz", nil, "")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("healthz status %d, want 200 (body %s)", resp.StatusCode, body)
		}
		if !strings.Contains(string(body), `"projections"`) {
			t.Errorf("healthz body does not carry the projections check: %s", body)
		}
	})
}

// TestHealthzProbesTheJournal pins the journal leg: a failing journal
// verdict is a 503 naming "cqrs" on /healthz, and the nil-fallback probe
// grades the same leg CRITICAL — /startupz stays 503 while the journal is
// broken (as for sqlite and blob-dir), because core threads ride it.
func TestHealthzProbesTheJournal(t *testing.T) {
	t.Run("failing verdict", func(t *testing.T) {
		verdict := errors.New(`[infrastructure:cqrs.worker_failed] projection worker "projections" failed (last error: boom)`)
		server := newTestServerWithPhoneAPI(t, nil, func(d *Deps) {
			d.CQRSHealth = func(context.Context) error { return verdict }
		})
		c := clientFor(t, server)

		resp, body := c.do(http.MethodGet, "/healthz", nil, "")
		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Fatalf("healthz status %d, want 503 (body %s)", resp.StatusCode, body)
		}
		for _, want := range []string{`"cqrs":{"status":"fail"`, "projections"} {
			if !strings.Contains(string(body), want) {
				t.Errorf("503 body missing %s: %s", want, body)
			}
		}

		resp, body = c.do(http.MethodGet, "/startupz", nil, "")
		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Fatalf("startupz status %d, want 503 while the journal is broken (body %s)", resp.StatusCode, body)
		}
		if !strings.Contains(string(body), `"cqrs"`) {
			t.Errorf("startupz 503 body does not name the cqrs check: %s", body)
		}
	})

	t.Run("healthy verdict", func(t *testing.T) {
		server := newTestServerWithPhoneAPI(t, nil, func(d *Deps) {
			d.CQRSHealth = func(context.Context) error { return nil }
		})
		c := clientFor(t, server)

		resp, body := c.do(http.MethodGet, "/healthz", nil, "")
		if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), `"cqrs":{"status":"ok"}`) {
			t.Fatalf("healthz status %d, want 200 with an ok cqrs check (body %s)", resp.StatusCode, body)
		}
		if resp, body := c.do(http.MethodGet, "/startupz", nil, ""); resp.StatusCode != http.StatusOK {
			t.Fatalf("startupz status %d, want 200 with a healthy journal (body %s)", resp.StatusCode, body)
		}
	})
}
