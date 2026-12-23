package crm

import (
	"context"
	"encoding/json/v2"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/larsartmann/webphone/internal/domain"
)

// stubCRM is a configurable Ledger machine-API double.
type stubCRM struct {
	lookupBodies atomic.Int64
	lookupStatus int
	lookupJSON   string
	logStatus    int
	logCalls     []map[string]any
}

func (s *stubCRM) handler(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer sekrit" {
		w.Header().Set("WWW-Authenticate", `Bearer realm="ledger-api"`)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/api/contacts/by-phone":
		s.lookupBodies.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(s.lookupStatus)
		_, _ = w.Write([]byte(s.lookupJSON))
	case r.Method == http.MethodPost && r.URL.Path == "/api/contacts/01M/contact/calls":
		var got map[string]any
		_ = json.UnmarshalRead(r.Body, &got) //nolint:errcheck // test stub decode
		s.logCalls = append(s.logCalls, got)
		w.WriteHeader(s.logStatus)
	default:
		http.NotFound(w, r)
	}
}

func newStubServer(t *testing.T, stub *stubCRM) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(stub.handler))
	t.Cleanup(srv.Close)
	return srv
}

func TestClientDisabledByDefault(t *testing.T) {
	client, err := NewClient("", "token", "")
	if err != nil {
		t.Fatalf("NewClient empty: %v", err)
	}
	if client.Enabled() {
		t.Fatal("empty base URL must mean disabled")
	}

	resolver := NewResolver(client, "", nil)
	if resolver.Enabled() {
		t.Fatal("resolver over a disabled client must be disabled")
	}
	if _, ok := resolver.Resolve(context.Background(), "+493012345678"); ok {
		t.Fatal("disabled resolver must never match")
	}
	if err := resolver.LogCall(context.Background(), NewContactRef("x"), callFact("in", "+493012345678", 1, domain.DispositionAnswered)); !errors.Is(err, ErrDisabled) {
		t.Fatalf("LogCall on disabled client: %v", err)
	}

	// A nil *Client (a Deps field nobody wired) must behave exactly like
	// a zero client: disabled, never a panic on the base-URL deref.
	var nilClient *Client
	if nilClient.Enabled() {
		t.Fatal("nil client must report disabled")
	}
	if _, err := nilClient.LookupByPhone(context.Background(), "+493012345678"); !errors.Is(err, ErrDisabled) {
		t.Fatalf("LookupByPhone on nil client: %v", err)
	}
	if err := nilClient.LogCall(context.Background(), NewContactRef("x"), callFact("in", "+493012345678", 1, domain.DispositionAnswered)); !errors.Is(err, ErrDisabled) {
		t.Fatalf("LogCall on nil client: %v", err)
	}
}

func TestLookupByPhone(t *testing.T) {
	stub := &stubCRM{
		lookupStatus: http.StatusOK,
		lookupJSON:   `{"results":[{"id":"01M","first_name":"Ada","last_name":"Lovelace","email":"ada@x","phones":["+49 30 12345678"]}]}`,
		logStatus:    http.StatusNoContent,
	}
	srv := newStubServer(t, stub)

	client, err := NewClient(srv.URL, "sekrit", "")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	person, err := client.LookupByPhone(context.Background(), "+49 30 12345678")
	if err != nil {
		t.Fatalf("lookup: %v", err)
	}
	if person.Ref.Get() != "01M" || person.Name != "Ada Lovelace" {
		t.Fatalf("person: %+v", person)
	}

	// The stub answers every number with the same document; an empty
	// result list is the miss case (the CRM owns number matching).
	stub.lookupJSON = `{"results":[]}`
	if _, err := client.LookupByPhone(context.Background(), "+449900000000"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("miss: want ErrNotFound, got %v", err)
	}

	bad, err := NewClient(srv.URL, "wrong", "")
	if err != nil {
		t.Fatalf("NewClient wrong: %v", err)
	}
	if _, err := bad.LookupByPhone(context.Background(), "+493012345678"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("bad token: want ErrUnauthorized, got %v", err)
	}
}

func TestLogCall(t *testing.T) {
	stub := &stubCRM{logStatus: http.StatusNoContent}
	srv := newStubServer(t, stub)

	client, err := NewClient(srv.URL, "sekrit", "")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	if err := client.LogCall(context.Background(), NewContactRef("01M/contact"), callFact("in", "+49 30 12345678", 123, domain.DispositionAnswered)); err != nil {
		t.Fatalf("log call: %v", err)
	}

	if len(stub.logCalls) != 1 {
		t.Fatalf("upstream saw %d calls", len(stub.logCalls))
	}

	got := stub.logCalls[0]
	if got["direction"] != "in" || got["seconds"] != float64(123) || got["outcome"] != "connected" {
		t.Fatalf("forwarded body: %+v", got)
	}

	// An honest unknown carries NO outcome: the CRM's vocabulary has no
	// "unknown", and claiming no_answer for a call whose media flowed would
	// write a lie into the customer's journal.
	if err := client.LogCall(context.Background(), NewContactRef("01M/contact"), callFact("in", "+49 30 12345678", 45, domain.DispositionUnknown)); err != nil {
		t.Fatalf("log unknown-disposition call: %v", err)
	}
	if outcome, present := stub.logCalls[1]["outcome"]; present {
		t.Fatalf("unknown disposition must omit the outcome, got %v", outcome)
	}

	stub.logStatus = http.StatusInternalServerError
	if err := client.LogCall(context.Background(), NewContactRef("01M/contact"), callFact("in", "+49 30 12345678", 0, domain.DispositionUnknown)); err == nil {
		t.Fatal("5xx must surface as an error")
	}
}

// TestClientHealthCheck pins the authenticated health leg (issue #9):
// 200 with zero results proves reachable AND authorized (the probe's
// never-matching number rides the real lookup endpoint); a rejected
// token yields the naming rejection; 5xx and transport failures are
// the transient arms; a disabled client answers ErrDisabled; the probe
// never touches the lookup cache; and it remembers SUCCESS for the
// memo TTL only (the dashboard's once-a-second batches must not become
// once-a-second requests against the CRM) while a failure is re-probed
// on the very next call.
func TestClientHealthCheck(t *testing.T) {
	newStub := func(status int) (*stubCRM, *Client) {
		stub := &stubCRM{lookupStatus: status}
		srv := newStubServer(t, stub)
		client, err := NewClient(srv.URL, "sekrit", "")
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}
		return stub, client
	}

	ctx := context.Background()
	// Reachable + authorized (the 200-with-no-results shape).
	_, ok := newStub(http.StatusOK)
	if err := ok.HealthCheck(ctx); err != nil {
		t.Fatalf("200 empty results must be a green leg: %v", err)
	}

	// Revoked token: the operator reads the fix from the message.
	_, denied := newStub(http.StatusUnauthorized)
	err := denied.HealthCheck(ctx)
	if err == nil || !strings.Contains(err.Error(), "rotate the CRM token credential") {
		t.Fatalf("401: %v, want the rotate-the-token message", err)
	}

	// CRM broken (5xx): transient red.
	_, broken := newStub(http.StatusInternalServerError)
	if err := broken.HealthCheck(ctx); err == nil {
		t.Fatal("5xx must redden the leg")
	}

	// Disabled client: the sentinel (the leg is never registered when
	// the seam is off; the sentinel keeps do()'s contract).
	var disabled *Client
	if err := disabled.HealthCheck(ctx); !errors.Is(err, ErrDisabled) {
		t.Fatalf("disabled: %v, want ErrDisabled", err)
	}

	// Success is remembered for the memo TTL: three probes inside it
	// cost the CRM ONE request. The probe bypasses the lookup cache —
	// only the health verdict is memoized.
	stub, probe := newStub(http.StatusOK)
	probe.healthTTL = 40 * time.Millisecond
	for range 3 {
		if err := probe.HealthCheck(ctx); err != nil {
			t.Fatalf("probe inside the memo TTL: %v", err)
		}
	}
	if hits := stub.lookupBodies.Load(); hits != 1 {
		t.Fatalf("probe hit upstream %d times for 3 probes inside the memo TTL, want 1", hits)
	}

	// The token is revoked while the memo is fresh: the leg stays green
	// no longer than the TTL, then goes red and STAYS red — a failure
	// is never remembered, so every later call re-probes.
	stub.lookupStatus = http.StatusUnauthorized
	deadline := time.Now().Add(2 * time.Second)
	var revoked error
	for revoked == nil {
		if time.Now().After(deadline) {
			t.Fatal("an expired memo must re-probe: the revoked token stayed green for 2s")
		}
		revoked = probe.HealthCheck(ctx)
	}
	if !strings.Contains(revoked.Error(), "rotate the CRM token credential") {
		t.Fatalf("after the memo expired: %v, want the rotate-the-token message", revoked)
	}
	for range 2 {
		if err := probe.HealthCheck(ctx); err == nil {
			t.Fatal("a failure is never memoized: the leg must stay red on every call")
		}
	}
}

func TestResolverCachesLookups(t *testing.T) {
	stub := &stubCRM{
		lookupStatus: http.StatusOK,
		lookupJSON:   `{"results":[{"id":"01M","first_name":"Ada"}]}`,
	}
	srv := newStubServer(t, stub)

	client, err := NewClient(srv.URL, "sekrit", "")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	resolver := NewResolver(client, "", nil)
	ctx := context.Background()

	for range 3 {
		if got := resolver.Name(ctx, "+49 30 12345678"); got != "Ada" {
			t.Fatalf("name: %q", got)
		}
	}

	if hits := stub.lookupBodies.Load(); hits != 1 {
		t.Fatalf("upstream hit %d times for 3 lookups (cache failed)", hits)
	}

	// Negative caching: a miss is remembered too.
	stub.lookupJSON = `{"results":[]}`
	if _, ok := resolver.Resolve(ctx, "+449900000000"); ok {
		t.Fatal("unexpected match for unknown number")
	}
	stub.lookupJSON = `{"results":[{"id":"late","first_name":"Late"}]}`
	if _, ok := resolver.Resolve(ctx, "+449900000000"); ok {
		t.Fatal("negative cache entry must hold until its TTL expires")
	}
}

func TestResolverDegradesQuietly(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)

	client, err := NewClient(srv.URL, "sekrit", "")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	resolver := NewResolver(client, "", nil)
	if name := resolver.Name(context.Background(), "+493012345678"); name != "" {
		t.Fatalf("CRM failure must degrade to empty name, got %q", name)
	}
}

// A burst of concurrent Resolves for one number (history and tab renders
// racing) must cost the CRM ONE upstream lookup: the first caller leads
// the round-trip, the rest join its flight. Also pins the upstream
// outcome counters (2026-09-22 single-flight train).
func TestResolveSingleFlightsConcurrentLookups(t *testing.T) {
	stub := &stubCRM{
		lookupStatus: http.StatusOK,
		lookupJSON:   `{"results":[{"id":"01M/contact","first_name":"Ada"}]}`,
	}
	srv := newStubServer(t, stub)

	client, err := NewClient(srv.URL, "sekrit", "")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	resolver := NewResolver(client, "", nil)

	const racers = 10
	var wg sync.WaitGroup
	start := make(chan struct{})
	for range racers {
		wg.Go(func() {
			<-start
			if _, ok := resolver.Resolve(context.Background(), "+493012345678"); !ok {
				t.Error("a joined Resolve must inherit the leader's match")
			}
		})
	}
	close(start)
	wg.Wait()

	if got := stub.lookupBodies.Load(); got != 1 {
		t.Fatalf("concurrent Resolve for one number hit the CRM %d times (want 1)", got)
	}
	hit, miss, failure := resolver.LookupCounters()
	if hit != 1 || miss != 0 || failure != 0 {
		t.Fatalf("counters after one upstream hit: hit=%d miss=%d failure=%d", hit, miss, failure)
	}
}

func TestResolverLookupCounters(t *testing.T) {
	stub := &stubCRM{
		lookupStatus: http.StatusOK,
		lookupJSON:   `{"results":[{"id":"01M/contact","first_name":"Ada"}]}`,
	}
	srv := newStubServer(t, stub)

	client, err := NewClient(srv.URL, "sekrit", "")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	resolver := NewResolver(client, "", nil)
	ctx := context.Background()

	if _, ok := resolver.Resolve(ctx, "+493011111111"); !ok {
		t.Fatal("known number must match")
	}
	stub.lookupJSON = `{"results":[]}`
	if _, ok := resolver.Resolve(ctx, "+493022222222"); ok {
		t.Fatal("unknown number must miss")
	}

	srv.Close() // the next lookup now fails at the transport
	if _, ok := resolver.Resolve(ctx, "+493033333333"); ok {
		t.Fatal("dead CRM must not match")
	}

	hit, miss, failure := resolver.LookupCounters()
	if hit != 1 || miss != 1 || failure != 1 {
		t.Fatalf("counters after hit+miss+failure: hit=%d miss=%d failure=%d", hit, miss, failure)
	}

	// A cache hit is not CRM traffic: the counters must not move.
	if _, ok := resolver.Resolve(ctx, "+493011111111"); !ok {
		t.Fatal("cached number must still match")
	}
	if hit, _, _ := resolver.LookupCounters(); hit != 1 {
		t.Fatalf("cache hit counted as an upstream lookup (%d)", hit)
	}

	// Counters are per-resolver: a fresh resolver starts at zero even
	// over the same client.
	fresh := NewResolver(client, "", nil)
	if _, ok := fresh.Resolve(context.Background(), "+493044444444"); ok {
		t.Fatal("fresh resolver over a dead CRM must not match")
	}
	if _, miss, failure := fresh.LookupCounters(); miss != 0 || failure != 1 {
		t.Fatalf("fresh resolver must own its counters, got miss=%d failure=%d", miss, failure)
	}
}

// callFact builds the fact the call-log tests vary; every number here is
// dialable.
func callFact(direction, number string, seconds int, disposition domain.Disposition) CallFact {
	phone, err := domain.ParsePhone(number)
	if err != nil {
		panic(err)
	}

	return CallFact{Direction: Direction(direction), Number: phone, Seconds: seconds, Disposition: disposition}
}

// TestLogCallSendsProvenance pins what a sourced report carries: the
// seam and its ref as one pair, and when the call happened in the one
// spelling the CRM's journal dedupe compares a replay against. A report
// with no pair, or half of one, carries neither field and no instant
// (the CRM stamps "now").
func TestLogCallSendsProvenance(t *testing.T) {
	t.Parallel()

	stub := &stubCRM{logStatus: http.StatusNoContent}
	srv := newStubServer(t, stub)

	client, err := NewClient(srv.URL, "sekrit", "")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	fact := callFact("in", "+49 30 12345678", 60, domain.DispositionAnswered)
	fact.Source, fact.SourceRef = SourceCalllog, "edge60:42:1732759020000"
	fact.OccurredAt = time.Date(2026, time.November, 28, 1, 2, 3, 0, time.FixedZone("CET", 3600))

	if err := client.LogCall(t.Context(), NewContactRef("01M/contact"), fact); err != nil {
		t.Fatalf("sourced call: %v", err)
	}

	got := stub.logCalls[0]
	if got["source"] != "calllog" || got["source_ref"] != "edge60:42:1732759020000" || got["occurred_at"] != "2026-11-28T00:02:03Z" {
		t.Fatalf("provenance on the wire: %+v", got)
	}

	// Half a pair is no pair: a ref without its seam reports an
	// unsourced call, never a sourced one the CRM refuses (400). The
	// instant is the report's own fact and travels on.
	fact.SourceRef = ""
	if err := client.LogCall(t.Context(), NewContactRef("01M/contact"), fact); err != nil {
		t.Fatalf("half a pair: %v", err)
	}

	got = stub.logCalls[1]
	for _, field := range []string{"source", "source_ref"} {
		if _, present := got[field]; present {
			t.Fatalf("a report with half a pair must not send %s: %+v", field, got)
		}
	}
	if got["occurred_at"] != "2026-11-28T00:02:03Z" {
		t.Fatalf("the instant travels with an unsourced report too: %+v", got)
	}

	// Unsourced and undated: the wire the island's own reports send.
	plain := callFact("out", "+49 30 12345678", 5, domain.DispositionMissed)
	if err := client.LogCall(t.Context(), NewContactRef("01M/contact"), plain); err != nil {
		t.Fatalf("plain call: %v", err)
	}

	got = stub.logCalls[2]
	if got["direction"] != "out" || got["outcome"] != "no_answer" {
		t.Fatalf("plain call on the wire: %+v", got)
	}
	if _, present := got["occurred_at"]; present {
		t.Fatalf("an undated report leaves the instant to the CRM: %+v", got)
	}
}

// TestResolverLookupSeparatesAMissFromAFailure pins the read the call-log
// ingest rides: a number without a contact answers ErrNotFound, a CRM
// that cannot answer answers the failure (never a miss, never cached),
// and a resolver without a CRM answers ErrDisabled.
func TestResolverLookupSeparatesAMissFromAFailure(t *testing.T) {
	t.Parallel()

	stub := &stubCRM{lookupStatus: http.StatusOK, lookupJSON: `{"results":[{"id":"01M/contact","first_name":"Ada"}]}`}
	srv := newStubServer(t, stub)

	client, err := NewClient(srv.URL, "sekrit", "")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	resolver := NewResolver(client, "", nil)

	person, err := resolver.Lookup(t.Context(), "+493012345678")
	if err != nil || person.Ref != NewContactRef("01M/contact") {
		t.Fatalf("found: %+v, %v", person, err)
	}

	stub.lookupJSON = `{"results":[]}`
	if _, err := resolver.Lookup(t.Context(), "+49301234999"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a miss: %v, want ErrNotFound", err)
	}

	// A third number, never looked up before: the miss above is cached
	// for its own number and must not answer for this one.
	const failing = "+49301234777"
	stub.lookupStatus = http.StatusInternalServerError
	before := stub.lookupBodies.Load()
	for range 2 {
		if _, err := resolver.Lookup(t.Context(), failing); err == nil || errors.Is(err, ErrNotFound) {
			t.Fatalf("a failed lookup must be the failure, never a miss: %v", err)
		}
	}
	if got := stub.lookupBodies.Load(); got != before+2 {
		t.Fatalf("a failure is never cached: %d upstream reads for 2 attempts, want %d", got-before, 2)
	}

	stub.lookupStatus, stub.lookupJSON = http.StatusOK, `{"results":[{"id":"01M/contact","first_name":"Ada"}]}`
	if _, err := resolver.Lookup(t.Context(), failing); err != nil {
		t.Fatalf("recovered: %v", err)
	}

	empty, err := NewClient("", "token", "")
	if err != nil {
		t.Fatalf("NewClient empty: %v", err)
	}
	if _, err := NewResolver(empty, "", nil).Lookup(t.Context(), "+493012345678"); !errors.Is(err, ErrDisabled) {
		t.Fatalf("no CRM configured: %v, want ErrDisabled", err)
	}
	if _, err := resolver.Lookup(t.Context(), ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("no number: %v, want ErrNotFound", err)
	}
}

// TestLookupJoinersNeverReadAFailureAsAMiss pins the single-flight
// contract on the failing side: racers that join a leader whose upstream
// call failed all answer the failure, because a flight carries its error
// (a miss and an outage must never share one answer on this lane).
func TestLookupJoinersNeverReadAFailureAsAMiss(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)

	client, err := NewClient(srv.URL, "sekrit", "")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	resolver := NewResolver(client, "", nil)

	const racers = 10
	var wg sync.WaitGroup
	start := make(chan struct{})
	for range racers {
		wg.Go(func() {
			<-start
			if _, err := resolver.Lookup(context.Background(), "+493012345678"); err == nil || errors.Is(err, ErrNotFound) {
				t.Errorf("a racing Lookup must answer the failure, got %v", err)
			}
		})
	}
	close(start)
	wg.Wait()

	if _, miss, _ := resolver.LookupCounters(); miss != 0 {
		t.Fatalf("a failed lookup counted as a miss %d times", miss)
	}
}
