package server

import (
	"context"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/larsartmann/webphone/internal/config"
	"github.com/larsartmann/webphone/internal/crm"
	"github.com/larsartmann/webphone/internal/domain"
)

// crmStub is a Ledger machine-API double for the server tests.
type crmStub struct {
	mu         sync.Mutex
	logBodies  []map[string]any
	lookupJSON string
	logStatus  int
	// lookupStatus defaults to 200 when zero; 401 stands in for a
	// revoked bearer token (the health leg's revocation pin).
	lookupStatus int

	// Wire evidence for the cross-repo contract tests: every request's
	// Authorization header, and the decoded number of every lookup.
	auths         []string
	lookupNumbers []string

	// contextJSON/contextStatus answer GET /api/contacts/01M/context. The
	// default is a 404: a CRM that predates the context product must leave
	// the phone rendering no strip at all.
	contextJSON   string
	contextStatus int
}

func (s *crmStub) handler(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.auths = append(s.auths, r.Header.Get("Authorization"))
	s.mu.Unlock()
	if r.URL.Path == "/api/contacts/by-phone" {
		s.mu.Lock()
		s.lookupNumbers = append(s.lookupNumbers, r.URL.Query().Get("number"))
		status := s.lookupStatus
		s.mu.Unlock()
		if status == 0 {
			status = http.StatusOK
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(s.lookupJSON))
		return
	}
	if r.URL.Path == "/api/contacts/01M/context" && r.Method == http.MethodGet {
		s.mu.Lock()
		status := s.contextStatus
		body := s.contextJSON
		s.mu.Unlock()
		if status == 0 {
			status = http.StatusNotFound
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
		return
	}
	if r.URL.Path == "/api/contacts/01M/calls" && r.Method == http.MethodPost {
		s.mu.Lock()
		var got map[string]any
		_ = json.UnmarshalRead(r.Body, &got) //nolint:errcheck // test stub decode
		s.logBodies = append(s.logBodies, got)
		status := s.logStatus
		s.mu.Unlock()

		w.WriteHeader(status)
		return
	}
	http.NotFound(w, r)
}

// crmResolverFor boots a stub CRM that knows exactly one number.
func crmResolverFor(t *testing.T, stub *crmStub) *crm.Resolver {
	t.Helper()
	stub.lookupJSON = `{"results":[{"id":"01M","first_name":"Ada","last_name":"Lovelace","email":"ada@example.com"}]}`
	stub.logStatus = http.StatusNoContent
	srv := httptest.NewServer(http.HandlerFunc(stub.handler))
	t.Cleanup(srv.Close)

	client, err := crm.NewClient(srv.URL, "crm-token", "")
	if err != nil {
		t.Fatalf("crm client: %v", err)
	}
	return crm.NewResolver(client, "", nil)
}

func TestAPICallLoggingContract(t *testing.T) {
	report := func(t *testing.T, c *client, payload map[string]any) (int, string) {
		t.Helper()
		resp, body := postJSONRaw(t, c, "/api/calls", payload)
		return resp.StatusCode, body
	}

	t.Run("anonymous callers are refused", func(t *testing.T) {
		server := newTestServer(t)
		anon := clientFor(t, server)
		anon.token = ""

		resp, _ := anon.do(http.MethodPost, "/api/calls", []byte(`{}`), "application/json")
		if resp.StatusCode != http.StatusUnauthorized && resp.StatusCode != http.StatusForbidden {
			t.Fatalf("anonymous report: %d (want 401/403)", resp.StatusCode)
		}
	})

	t.Run("matched number journals the call upstream", func(t *testing.T) {
		stub := &crmStub{}
		resolver := crmResolverFor(t, stub)
		server := newTestServerWithPhoneAPI(t, "", func(d *Deps) { d.CRM = resolver })
		c := signIn(t, server)

		status, body := report(t, c, map[string]any{
			"number": "+493012345678", "direction": "in", "seconds": 123, "disposition": "unknown",
		})
		if status != http.StatusNoContent {
			t.Fatalf("report: %d %s", status, body)
		}

		stub.mu.Lock()
		defer stub.mu.Unlock()

		if len(stub.logBodies) != 1 {
			t.Fatalf("upstream saw %d call logs", len(stub.logBodies))
		}

		got := stub.logBodies[0]
		// "unknown" has no honest CRM counterpart, so the bridge omits the
		// outcome rather than guessing no_answer (vocabulary.go).
		if got["direction"] != "in" || got["seconds"] != float64(123) {
			t.Fatalf("forwarded facts: %+v", got)
		}
		if outcome, present := got["outcome"]; present {
			t.Fatalf("unknown disposition must omit the outcome, got %v", outcome)
		}
	})

	t.Run("disposition travels through the CRM vocabulary bridge", func(t *testing.T) {
		stub := &crmStub{}
		resolver := crmResolverFor(t, stub)
		server := newTestServerWithPhoneAPI(t, "", func(d *Deps) { d.CRM = resolver })
		c := signIn(t, server)

		if status, body := report(t, c, map[string]any{
			"number": "+493012345678", "direction": "out", "disposition": "missed",
		}); status != http.StatusNoContent {
			t.Fatalf("report: %d %s", status, body)
		}

		stub.mu.Lock()
		defer stub.mu.Unlock()
		// The phone says "missed", the CRM's closed vocabulary says
		// "no_answer": the number travels verbatim, the VOCABULARY does not
		// (internal/crm/vocabulary.go).
		if got := stub.logBodies[0]["outcome"]; got != "no_answer" {
			t.Fatalf("forwarded disposition: %q (want no_answer)", got)
		}
	})

	t.Run("legacy outcome field demotes answered to unknown", func(t *testing.T) {
		// A stale island tab still reports the retired outcome field. Its
		// "answered" was connection-derived and cannot be trusted (issue
		// #6), so the handler demotes it; "missed" survives.
		stub := &crmStub{}
		resolver := crmResolverFor(t, stub)
		server := newTestServerWithPhoneAPI(t, "", func(d *Deps) { d.CRM = resolver })
		c := signIn(t, server)

		if status, body := report(t, c, map[string]any{
			"number": "+493012345678", "direction": "in", "outcome": "answered",
		}); status != http.StatusNoContent {
			t.Fatalf("legacy report: %d %s", status, body)
		}

		stub.mu.Lock()
		_, present := stub.logBodies[0]["outcome"]
		stub.mu.Unlock()
		// "unknown" has no honest CRM counterpart, so it is recorded as "no
		// outcome" instead of being guessed into no_answer.
		if present {
			t.Fatalf("a demoted legacy answered must journal no outcome, got %v", stub.logBodies[0]["outcome"])
		}
	})

	t.Run("foreign disposition values are refused", func(t *testing.T) {
		stub := &crmStub{}
		resolver := crmResolverFor(t, stub)
		server := newTestServerWithPhoneAPI(t, "", func(d *Deps) { d.CRM = resolver })
		c := signIn(t, server)

		status, _ := report(t, c, map[string]any{
			"number": "+493012345678", "direction": "in", "disposition": "picked-up",
		})
		if status != http.StatusBadRequest {
			t.Fatalf("foreign disposition: %d (want 400)", status)
		}

		stub.mu.Lock()
		defer stub.mu.Unlock()
		if len(stub.logBodies) != 0 {
			t.Fatalf("a refused report must never journal: %+v", stub.logBodies)
		}
	})

	t.Run("unknown number is a silent 204", func(t *testing.T) {
		stub := &crmStub{}
		resolver := crmResolverFor(t, stub)
		stub.lookupJSON = `{"results":[]}`
		server := newTestServerWithPhoneAPI(t, "", func(d *Deps) { d.CRM = resolver })
		c := signIn(t, server)

		status, _ := report(t, c, map[string]any{"number": "+449900000000", "direction": "out"})
		if status != http.StatusNoContent {
			t.Fatalf("unknown-number report: %d (want 204)", status)
		}

		stub.mu.Lock()
		defer stub.mu.Unlock()

		if len(stub.logBodies) != 0 {
			t.Fatalf("unknown numbers must never reach the CRM: %+v", stub.logBodies)
		}
	})

	t.Run("CRM outage is a 502", func(t *testing.T) {
		stub := &crmStub{}
		resolver := crmResolverFor(t, stub)
		stub.logStatus = http.StatusInternalServerError
		server := newTestServerWithPhoneAPI(t, "", func(d *Deps) { d.CRM = resolver })
		c := signIn(t, server)

		status, _ := report(t, c, map[string]any{"number": "+493012345678", "direction": "in"})
		if status != http.StatusBadGateway {
			t.Fatalf("CRM outage: %d (want 502)", status)
		}
	})

	t.Run("the report carries its provenance: source webphone, the key as the ref", func(t *testing.T) {
		stub := &crmStub{}
		resolver := crmResolverFor(t, stub)
		server := newTestServerWithPhoneAPI(t, "", func(d *Deps) { d.CRM = resolver })
		c := signIn(t, server)

		if status, body := report(t, c, map[string]any{
			"number": "+493012345678", "direction": "in", "disposition": "missed",
			"key": "33333333-3333-4333-8333-333333333333",
		}); status != http.StatusNoContent {
			t.Fatalf("report: %d %s", status, body)
		}

		stub.mu.Lock()
		defer stub.mu.Unlock()

		// The CRM dedupes a replay on this pair, so a retry that outlives
		// the local dedupe window journals nothing there either.
		got := stub.logBodies[0]
		if got["source"] != "webphone" || got["source_ref"] != "33333333-3333-4333-8333-333333333333" {
			t.Fatalf("provenance on the wire: %+v", got)
		}
		if _, present := got["occurred_at"]; present {
			t.Fatalf("an island report states no instant (the CRM stamps now): %+v", got)
		}
	})

	t.Run("a keyless report sends no provenance pair", func(t *testing.T) {
		stub := &crmStub{}
		resolver := crmResolverFor(t, stub)
		server := newTestServerWithPhoneAPI(t, "", func(d *Deps) { d.CRM = resolver })
		c := signIn(t, server)

		if status, body := report(t, c, map[string]any{"number": "+493012345678", "direction": "in", "disposition": "missed"}); status != http.StatusNoContent {
			t.Fatalf("keyless report: %d %s", status, body)
		}

		stub.mu.Lock()
		defer stub.mu.Unlock()

		// Half a pair is no pair: a report without its key is unsourced,
		// which the CRM journals every time (the legacy shape).
		got := stub.logBodies[0]
		for _, field := range []string{"source", "source_ref"} {
			if _, present := got[field]; present {
				t.Fatalf("a keyless report must not send %s: %+v", field, got)
			}
		}
	})

	t.Run("a failed lookup is a 502, never a dropped call", func(t *testing.T) {
		stub := &crmStub{}
		resolver := crmResolverFor(t, stub)
		stub.lookupStatus = http.StatusInternalServerError
		server := newTestServerWithPhoneAPI(t, "", func(d *Deps) { d.CRM = resolver })
		c := signIn(t, server)
		payload := map[string]any{
			"number": "+493012345678", "direction": "in", "disposition": "missed",
			"key": "44444444-4444-4444-8444-444444444444",
		}

		if status, _ := report(t, c, payload); status != http.StatusBadGateway {
			t.Fatalf("lookup outage: %d (want 502)", status)
		}

		// The key was not recorded as delivered: the same report journals
		// once the CRM answers again.
		stub.lookupStatus = http.StatusOK
		if status, body := report(t, c, payload); status != http.StatusNoContent {
			t.Fatalf("retry after the outage: %d %s", status, body)
		}
		stub.mu.Lock()
		defer stub.mu.Unlock()
		if len(stub.logBodies) != 1 {
			t.Fatalf("the retry must journal exactly once: %+v", stub.logBodies)
		}
	})

	t.Run("same key journals once, replay is an inert 204", func(t *testing.T) {
		stub := &crmStub{}
		resolver := crmResolverFor(t, stub)
		server := newTestServerWithPhoneAPI(t, "", func(d *Deps) { d.CRM = resolver })
		c := signIn(t, server)
		payload := func(key string) map[string]any {
			return map[string]any{"number": "+493012345678", "direction": "in", "key": key}
		}

		if status, body := report(t, c, payload("11111111-1111-4111-8111-111111111111")); status != http.StatusNoContent {
			t.Fatalf("first report: %d %s", status, body)
		}
		if status, _ := report(t, c, payload("11111111-1111-4111-8111-111111111111")); status != http.StatusNoContent {
			t.Fatalf("replayed report: %d (want inert 204)", status)
		}
		if status, _ := report(t, c, payload("22222222-2222-4222-8222-222222222222")); status != http.StatusNoContent {
			t.Fatalf("different-key report: %d (want 204)", status)
		}

		stub.mu.Lock()
		defer stub.mu.Unlock()
		if len(stub.logBodies) != 2 {
			t.Fatalf("dedupe is key-scoped: journaled %d times (want 2: once per key)", len(stub.logBodies))
		}
	})

	t.Run("502 keeps the key retryable", func(t *testing.T) {
		stub := &crmStub{}
		resolver := crmResolverFor(t, stub)
		stub.logStatus = http.StatusInternalServerError
		server := newTestServerWithPhoneAPI(t, "", func(d *Deps) { d.CRM = resolver })
		c := signIn(t, server)
		payload := map[string]any{"number": "+493012345678", "direction": "in", "key": "33333333-3333-4333-8333-333333333333"}

		if status, _ := report(t, c, payload); status != http.StatusBadGateway {
			t.Fatalf("failing report: %d (want 502)", status)
		}

		stub.mu.Lock()
		stub.logStatus = http.StatusNoContent
		stub.mu.Unlock()

		if status, body := report(t, c, payload); status != http.StatusNoContent {
			t.Fatalf("retry after 502: %d %s (want 204)", status, body)
		}
		// The stub journals before answering, so the 502 attempt already
		// left one entry (received-but-failed). The retry must ADD the
		// second; a further replay must then be deduped by the key.
		if status, _ := report(t, c, payload); status != http.StatusNoContent {
			t.Fatalf("replay after success: %d (want inert 204)", status)
		}

		stub.mu.Lock()
		defer stub.mu.Unlock()
		if len(stub.logBodies) != 2 {
			t.Fatalf("retry+replay journaled %d times (want 2: failed attempt, retry; replay deduped)", len(stub.logBodies))
		}
	})

	t.Run("absent key never dedupes", func(t *testing.T) {
		stub := &crmStub{}
		resolver := crmResolverFor(t, stub)
		server := newTestServerWithPhoneAPI(t, "", func(d *Deps) { d.CRM = resolver })
		c := signIn(t, server)
		payload := map[string]any{"number": "+493012345678", "direction": "in"}

		for i := range 2 {
			if status, _ := report(t, c, payload); status != http.StatusNoContent {
				t.Fatalf("report %d: got %d (want 204)", i+1, status)
			}
		}

		stub.mu.Lock()
		defer stub.mu.Unlock()
		if len(stub.logBodies) != 2 {
			t.Fatalf("legacy no-key shape must journal every call, saw %d", len(stub.logBodies))
		}
	})

	t.Run("unknown-number drop consumes the key", func(t *testing.T) {
		stub := &crmStub{}
		resolver := crmResolverFor(t, stub)
		stub.lookupJSON = `{"results":[]}`
		server := newTestServerWithPhoneAPI(t, "", func(d *Deps) { d.CRM = resolver })
		c := signIn(t, server)
		key := "44444444-4444-4444-8444-444444444444"

		if status, _ := report(t, c, map[string]any{"number": "+449900000000", "direction": "out", "key": key}); status != http.StatusNoContent {
			t.Fatalf("dropped report: %d (want 204)", status)
		}

		stub.mu.Lock()
		stub.lookupJSON = `{"results":[{"id":"01M","first_name":"Ada","last_name":"Lovelace","email":"ada@example.com"}]}`
		stub.mu.Unlock()

		if status, _ := report(t, c, map[string]any{"number": "+493012345678", "direction": "in", "key": key}); status != http.StatusNoContent {
			t.Fatalf("same-key report for a known number: %d (want inert 204)", status)
		}

		stub.mu.Lock()
		defer stub.mu.Unlock()
		if len(stub.logBodies) != 0 {
			t.Fatalf("a consumed key must never journal later, saw %+v", stub.logBodies)
		}
	})

	t.Run("disabled CRM is a no-op 204", func(t *testing.T) {
		server := newTestServer(t)
		c := signIn(t, server)

		status, _ := report(t, c, map[string]any{"number": "+493012345678", "direction": "in"})
		if status != http.StatusNoContent {
			t.Fatalf("disabled CRM report: %d (want 204)", status)
		}
	})

	t.Run("malformed bodies are 400", func(t *testing.T) {
		server := newTestServer(t)
		c := signIn(t, server)

		resp, _ := c.do(http.MethodPost, "/api/calls", []byte(`{"direction":"sideways"}`), "application/json")
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("bad direction: %d (want 400)", resp.StatusCode)
		}

		resp, _ = c.do(http.MethodPost, "/api/calls", []byte(`not-json`), "application/json")
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("not-json: %d (want 400)", resp.StatusCode)
		}
	})
}

// TestAPICallLoggingIslandWireContract pins the CROSS-REPO wire at HTTP
// level end to end: the exact object panels.js recordCrmCall posts after
// a terminated call must (a) reach the CRM machine API with the
// configured bearer token on every request, (b) carry the number
// VERBATIM (E.164, post-sanitize — the CRM owns all matching), and
// (c) journal exactly the island contract's facts with the observed
// disposition (media flowed ⇒ unknown — never a claimed answer; issue
// #6), plus the report's provenance since 2026-12-18: the seam and the
// island's key as the ref.
func TestAPICallLoggingIslandWireContract(t *testing.T) {
	stub := &crmStub{}
	resolver := crmResolverFor(t, stub)
	server := newTestServerWithPhoneAPI(t, "", func(d *Deps) { d.CRM = resolver })
	c := signIn(t, server)

	resp, body := postJSONRaw(t, c, "/api/calls", map[string]any{
		"number": "+493012345678", "direction": "out", "seconds": 42,
		"disposition": "unknown", "key": "71111111-1111-4111-8111-111111111111",
	})
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("island-shaped report: %d %s", resp.StatusCode, body)
	}

	stub.mu.Lock()
	defer stub.mu.Unlock()

	if len(stub.logBodies) != 1 {
		t.Fatalf("upstream saw %d call logs", len(stub.logBodies))
	}
	for _, auth := range stub.auths {
		if auth != "Bearer crm-token" {
			t.Fatalf("machine-API auth: got %q, want the configured bearer on every request", auth)
		}
	}
	if len(stub.lookupNumbers) != 1 || stub.lookupNumbers[0] != "+493012345678" {
		t.Fatalf("lookup must carry the number verbatim: %q", stub.lookupNumbers)
	}
	got := stub.logBodies[0]
	// The island reports an honest "unknown" (media flowed, no human verdict
	// yet). The CRM's closed outcome vocabulary has no such value, and
	// guessing no_answer would write a lie into the customer's journal, so
	// the bridge omits the field entirely: no outcome. The provenance pair
	// rides along: source webphone, the island's key as the ref.
	if len(got) != 5 || got["direction"] != "out" || got["number"] != "+493012345678" ||
		got["seconds"] != float64(42) {
		t.Fatalf("journaled body must carry the island contract's facts and no guessed outcome: %+v", got)
	}
	if got["source"] != "webphone" || got["source_ref"] != "71111111-1111-4111-8111-111111111111" {
		t.Fatalf("journaled body must carry the report's provenance: %+v", got)
	}
	if outcome, present := got["outcome"]; present {
		t.Fatalf("an unknown disposition must omit the outcome, got %v", outcome)
	}
}

// TestMetricsRendersCRMLookupCounters pins the metrics family: with the
// integration on, /metrics carries the resolver's upstream-outcome
// counters (one lookup each classified hit / miss / failure); aggregates
// only, never a number or a contact name.
func TestMetricsRendersCRMLookupCounters(t *testing.T) {
	stub := &crmStub{}
	stub.lookupJSON = `{"results":[{"id":"01M","first_name":"Ada","last_name":"Lovelace","email":"ada@example.com"}]}`
	stub.logStatus = http.StatusNoContent
	upstream := httptest.NewServer(http.HandlerFunc(stub.handler))
	client, err := crm.NewClient(upstream.URL, "crm-token", "")
	if err != nil {
		t.Fatalf("crm client: %v", err)
	}
	resolver := crm.NewResolver(client, "", nil)

	server := newTestServerWithPhoneAPI(t, "", func(d *Deps) { d.CRM = resolver })
	c := signIn(t, server)
	report := func(t *testing.T, number, key string) int {
		t.Helper()
		resp, _ := postJSONRaw(t, c, "/api/calls", map[string]any{"number": number, "direction": "in", "key": key})
		return resp.StatusCode
	}

	if status := report(t, "+493012345678", "61111111-1111-4111-8111-111111111111"); status != http.StatusNoContent {
		t.Fatalf("known-number report: %d", status)
	}

	stub.mu.Lock()
	stub.lookupJSON = `{"results":[]}`
	stub.mu.Unlock()
	if status := report(t, "+449900000001", "62222222-2222-4222-8222-222222222222"); status != http.StatusNoContent {
		t.Fatalf("unknown-number report: %d", status)
	}

	// An unreachable CRM is a 502, never a dropped call (2026-12-18):
	// before, the failed lookup passed for "no contact" and the report
	// was discarded as an unknown number.
	upstream.Close()
	if status := report(t, "+493012345679", "63333333-3333-4333-8333-333333333333"); status != http.StatusBadGateway {
		t.Fatalf("unreachable-CRM report: %d, want 502", status)
	}

	resp, body := c.do(http.MethodGet, "/metrics", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("metrics: %d", resp.StatusCode)
	}
	page := string(body)
	for _, want := range []string{
		"# TYPE webphone_crm_lookups_total counter",
		`webphone_crm_lookups_total{outcome="hit"} 1`,
		`webphone_crm_lookups_total{outcome="miss"} 1`,
		`webphone_crm_lookups_total{outcome="failure"} 1`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("metrics missing %q:\n%s", want, page)
		}
	}
	for _, leak := range []string{"+493012345678", "Ada"} {
		if strings.Contains(page, leak) {
			t.Errorf("metrics leaks %q — aggregates only:\n%s", leak, page)
		}
	}
}

// postJSONRaw posts a JSON payload without the >=500 guard of postJSON —
// the 502 path of the CRM contract is exactly what this test asserts.
func postJSONRaw(t *testing.T, c *client, path string, payload any) (*http.Response, string) {
	t.Helper()
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	resp, respBody := c.do(http.MethodPost, path, body, "application/json")
	return resp, string(respBody)
}

// TestReportsPanelPrefersPersonalContactNames pins the directory merge
// (2026-11-10): the owner's saved contact names the report's top talker
// with the CRM entirely OFF, and with the CRM ON the personal name wins
// — the curated personal record beats the machine feed. The SSE push
// lane merges through the same directoryFor home, so a live morph can
// never rename the row back to a raw number.
func TestReportsPanelPrefersPersonalContactNames(t *testing.T) {
	contacts := newTestReadmodels(t)
	owner := domain.MustParseExtension("1001")
	phone := domain.MustParsePhone("+441632960961")
	if err := contacts.Save(context.Background(), domain.Contact{
		ID: domain.GenerateContactID(), Owner: owner,
		Name: "Pifo Labs", Phone: phone, CreatedAt: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}

	t.Run("crm off", func(t *testing.T) {
		server := newTestServerWithPhoneAPI(t, reportsStub(t).URL, func(d *Deps) { d.Contacts = contacts })
		c := signIn(t, server)
		_, body := c.do(http.MethodGet, "/partials/reports", nil, "")
		if page := string(body); !strings.Contains(page, "Pifo Labs") {
			t.Errorf("personal contact did not name the report row: %.600s", page)
		}
	})

	t.Run("personal beats crm", func(t *testing.T) {
		stub := &crmStub{}
		resolver := crmResolverFor(t, stub)
		server := newTestServerWithPhoneAPI(t, reportsStub(t).URL, func(d *Deps) {
			d.Contacts = contacts
			d.CRM = resolver
		})
		c := signIn(t, server)
		_, body := c.do(http.MethodGet, "/partials/reports", nil, "")
		page := string(body)
		if !strings.Contains(page, "Pifo Labs") {
			t.Errorf("personal name must beat the CRM answer: %.600s", page)
		}
		if !strings.Contains(page, "Ada Lovelace") {
			t.Errorf("the CRM still answers the numbers nobody saved: %.600s", page)
		}

		stub.mu.Lock()
		lookups := append([]string(nil), stub.lookupNumbers...)
		stub.mu.Unlock()
		for _, asked := range lookups {
			if asked == "+441632960961" {
				t.Errorf("a personally-named number must not reach the CRM: lookups %v", lookups)
			}
		}
	})
}

// TestHistoryRendersCRMNames pins the enrichment: with the integration
// enabled, a matched CDR party renders the CRM name (the number stays on
// the data-dial button), and the island learns about the integration via
// PBX_CONFIG.crm.
func TestHistoryRendersCRMNames(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.RequestURI(), "/phone-api/voicemail/") {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"new":0,"saved":0}`))
			return
		}
		if !strings.HasPrefix(r.URL.RequestURI(), "/phone-api/history") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"entries":[
			{"context":"from-internal","caller_id_number":"1001","caller_id_name":"","destination_number":"+493012345678","start":"2026-09-18 10:00","billsec":12}
		]}`))
	}))
	t.Cleanup(upstream.Close)

	stub := &crmStub{}
	resolver := crmResolverFor(t, stub)
	server := newTestServerWithPhoneAPI(t, upstream.URL, func(d *Deps) { d.CRM = resolver })
	c := signIn(t, server)

	_, body := c.do(http.MethodGet, "/partials/history", nil, "")
	page := string(body)
	if !strings.Contains(page, "Ada Lovelace") {
		t.Errorf("CRM name missing from the history row: %.400s", page)
	}
	if !strings.Contains(page, `data-dial="+493012345678"`) {
		t.Errorf("the number must stay on the dial button: %.400s", page)
	}

	_, cfg := c.do(http.MethodGet, "/config.js", nil, "")
	if !strings.Contains(string(cfg), `"crm":true`) {
		t.Errorf("config.js must advertise the CRM integration: %.200s", cfg)
	}
}

// TestConfigJSCarriesCRMKey keeps the wire contract honest when the
// integration is off: the key exists (false), so the island's gate is a
// plain feature test, not an existence probe.
func TestConfigJSCarriesCRMKey(t *testing.T) {
	server := newTestServerWithConfig(t, "", func(cfg *config.Config) {})
	c := signIn(t, server)

	_, cfg := c.do(http.MethodGet, "/config.js", nil, "")
	if !strings.Contains(string(cfg), `"crm":false`) {
		t.Errorf("config.js must carry the crm key even when off: %.200s", cfg)
	}
}

// TestSettingsPanelCRMTriState pins the Settings row's bounded-probe
// tri-state (T7): connected on a 200 probe, sign-in failed names the
// rotated-token fix on 401, a failing transport falls open to the
// honest configured-but-unanswered rendering, and no CRM at all keeps
// the historical not-configured row.
func TestSettingsPanelCRMTriState(t *testing.T) {
	cases := []struct {
		name         string
		lookupStatus int
		want         string
		notWant      string
	}{
		{"connected", http.StatusOK, ">connected<", "sign-in failed"},
		{"auth failed", http.StatusUnauthorized, "sign-in failed — rotate the CRM token", ">connected<"},
		{"transport failure", http.StatusInternalServerError, "configured (unreachable)", ">connected<"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stub := &crmStub{lookupStatus: tc.lookupStatus}
			resolver := crmResolverFor(t, stub)
			server := newTestServerWithPhoneAPI(t, "", func(d *Deps) { d.CRM = resolver })
			c := signIn(t, server)
			_, body := c.do(http.MethodGet, "/partials/settings", nil, "")
			page := string(body)
			if !strings.Contains(page, tc.want) {
				t.Errorf("settings page missing %q: %.600s", tc.want, page)
			}
			if strings.Contains(page, tc.notWant) {
				t.Errorf("settings page must not render %q: %.600s", tc.notWant, page)
			}
		})
	}
}
