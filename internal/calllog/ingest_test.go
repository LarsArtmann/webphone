package calllog

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/larsartmann/go-error-family"
	errorfamilytest "github.com/larsartmann/go-error-family/errorfamilytest"
	idempotency "github.com/larsartmann/go-idempotency"

	"github.com/larsartmann/webphone/internal/crm"
	"github.com/larsartmann/webphone/internal/domain"
)

// The ingest's two numbers: one the CRM knows, one it does not.
const (
	known    = "+4917012345678"
	stranger = "+493012345678"
)

var ada = crm.Person{Ref: crm.NewContactRef("01M/ada"), Name: "Ada"}

// fakeCRM is the ingest's CRM seam double: `known` resolves to Ada,
// every other number is a miss, and each half can be told to fail.
type fakeCRM struct {
	lookups   int
	logged    []crm.CallFact
	refs      []crm.ContactRef
	lookupErr error
	logErr    error
	// onLog, when set, runs while a journal write is in flight.
	onLog func(crm.CallFact)
}

func (f *fakeCRM) Lookup(_ context.Context, number string) (crm.Person, error) {
	f.lookups++
	if f.lookupErr != nil {
		return crm.Person{}, f.lookupErr
	}
	if number == known {
		return ada, nil
	}

	return crm.Person{}, crm.ErrNotFound
}

func (f *fakeCRM) LogCall(_ context.Context, contactID crm.ContactRef, fact crm.CallFact) error {
	if f.logErr != nil {
		return f.logErr
	}
	if f.onLog != nil {
		f.onLog(fact)
	}
	f.logged = append(f.logged, fact)
	f.refs = append(f.refs, contactID)

	return nil
}

// fakeClaims is the ingest's claims store double: the set of claims
// with the TTL each was recorded under, and a failure each half can be
// told to answer.
type fakeClaims struct {
	mu       sync.Mutex
	claims   map[string]time.Duration
	seenErr  error
	writeErr error
}

func newClaims() *fakeClaims {
	return &fakeClaims{claims: map[string]time.Duration{}}
}

func (c *fakeClaims) Seen(_ context.Context, key string) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.seenErr != nil {
		return false, c.seenErr
	}
	_, seen := c.claims[key]

	return seen, nil
}

func (c *fakeClaims) Record(_ context.Context, key string, ttl time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.writeErr != nil {
		return c.writeErr
	}
	c.claims[key] = ttl

	return nil
}

func (c *fakeClaims) CheckAndRecord(ctx context.Context, key string, ttl time.Duration) error {
	seen, err := c.Seen(ctx, key)
	if err != nil {
		return err
	}
	if seen {
		return idempotency.ErrDuplicate
	}

	return c.Record(ctx, key, ttl)
}

// ttl answers the TTL a ref was claimed under; false when it never was.
func (c *fakeClaims) ttl(ref string) (time.Duration, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	ttl, ok := c.claims[ref]

	return ttl, ok
}

// callRow is one incoming call with media, to the number the test names.
func callRow(id int, number string) Row {
	return Row{ID: strconv.Itoa(id), Number: number, Type: typeIncoming, Date: 1732759020000, Duration: 60}
}

// newIngest builds the ingest under test with no pause between writes.
func newIngest(seam CRM, claims idempotency.Store) *Service {
	ingest := New(Options{Device: "edge60", Token: "token", CRM: seam, Claims: claims})
	ingest.pace = 0

	return ingest
}

// ref is the settled ref of callRow's row id under the ingest's device.
func ref(id int) string {
	return "edge60:" + strconv.Itoa(id) + ":1732759020000"
}

// requireClaimsForGood fails when a ref is not claimed, or claimed for
// less than for good.
func requireClaimsForGood(t *testing.T, claims *fakeClaims, refs ...string) {
	t.Helper()

	for _, ref := range refs {
		ttl, ok := claims.ttl(ref)
		if !ok {
			t.Fatalf("ref %q is not claimed", ref)
		}
		if ttl != idempotency.Forever {
			t.Fatalf("ref %q is claimed until %s, want for good", ref, ttl)
		}
	}
}

// TestIngestJournalsEachCallOnce pins the ingest's whole contract on one
// batch: a known number journals under its ref, an unknown number is
// settled without a journal entry, every settled row is claimed for
// good, and the app's resend of the same tail costs the CRM nothing.
func TestIngestJournalsEachCallOnce(t *testing.T) {
	t.Parallel()

	seam, claims := &fakeCRM{}, newClaims()
	ingest := newIngest(seam, claims)
	rows := []Row{callRow(1, known), callRow(2, stranger), callRow(3, known)}

	report, err := ingest.Ingest(t.Context(), rows, false)
	if err != nil {
		t.Fatalf("ingest: %v", err)
	}
	if want := (Report{Logged: 2, Unmatched: 1}); report != want {
		t.Fatalf("report: want %+v, got %+v", want, report)
	}
	if !report.Settled() {
		t.Fatal("a fully worked batch must be settled")
	}
	if len(seam.logged) != 2 {
		t.Fatalf("the CRM saw %d calls, want 2", len(seam.logged))
	}
	assertFact(t, seam.logged[0], crm.CallFact{
		Direction: crm.DirectionIn, Number: domain.MustParsePhone(known), Seconds: 60,
		Disposition: domain.DispositionUnknown, Source: crm.SourceCalllog, SourceRef: ref(1),
		OccurredAt: time.UnixMilli(1732759020000).UTC(),
	})
	if seam.logged[1].SourceRef != ref(3) {
		t.Fatalf("second journaled call: want edge60:3, got %s", seam.logged[1].SourceRef)
	}
	for _, ref := range seam.refs {
		if ref != ada.Ref {
			t.Fatalf("a call journaled under %s, want Ada's %s", ref, ada.Ref)
		}
	}
	requireClaimsForGood(t, claims, ref(1), ref(2), ref(3))

	lookups := seam.lookups
	report, err = ingest.Ingest(t.Context(), rows, false)
	if err != nil {
		t.Fatalf("resend: %v", err)
	}
	if want := (Report{Skipped: 3}); report != want {
		t.Fatalf("resend report: want %+v, got %+v", want, report)
	}
	if !report.Settled() {
		t.Fatal("a resend of settled rows must be settled")
	}
	if seam.lookups != lookups || len(seam.logged) != 2 {
		t.Fatalf("a resend must cost the CRM nothing: lookups %d (were %d), journaled %d", seam.lookups, lookups, len(seam.logged))
	}
}

// TestIngestClaimsOnlyAfterTheJournalWrite pins the claim order: while
// the CRM write is in flight the ref is still unclaimed (a claim taken
// first would strand the row on a crash between the two), and it is
// claimed for good once the write answered.
func TestIngestClaimsOnlyAfterTheJournalWrite(t *testing.T) {
	t.Parallel()

	seam, claims := &fakeCRM{}, newClaims()
	ingest := newIngest(seam, claims)
	seam.onLog = func(fact crm.CallFact) {
		if _, claimed := claims.ttl(fact.SourceRef); claimed {
			t.Errorf("ref %q is claimed while the CRM write is in flight", fact.SourceRef)
		}
	}

	if _, err := ingest.Ingest(t.Context(), []Row{callRow(1, known)}, false); err != nil {
		t.Fatalf("ingest: %v", err)
	}
	requireClaimsForGood(t, claims, ref(1))
}

// TestIngestSettlesRowsItCannotJournal pins the two settled non-writes:
// a row this version cannot read, and a call the CRM refuses by its own
// rule. Neither journals, the batch is settled (the app only advances on
// one), the refused call is claimed for good, and the unreadable row is
// settled again by the same cheap decision on every resend.
func TestIngestSettlesRowsItCannotJournal(t *testing.T) {
	t.Parallel()

	seam, claims := &fakeCRM{}, newClaims()
	seam.logErr = errorfamily.NewRejection("crm.call_log.rejected", "contact is do-not-contact")
	ingest := newIngest(seam, claims)
	rows := []Row{{ID: "9", Number: known, Type: 9, Date: 1732759020000, Duration: 60}, callRow(10, known)}

	report, err := ingest.Ingest(t.Context(), rows, false)
	if err != nil {
		t.Fatalf("ingest: %v", err)
	}
	if want := (Report{Refused: 1, Unsupported: 1}); report != want {
		t.Fatalf("report: want %+v, got %+v", want, report)
	}
	if !report.Settled() {
		t.Fatal("a refused and an unreadable row are settled")
	}
	if len(seam.logged) != 0 {
		t.Fatalf("nothing may journal, got %d calls", len(seam.logged))
	}
	requireClaimsForGood(t, claims, ref(10))
	if _, claimed := claims.ttl(ref(9)); claimed {
		t.Fatal("a row this version cannot read is settled, never claimed")
	}

	report, err = ingest.Ingest(t.Context(), rows, false)
	if err != nil {
		t.Fatalf("resend: %v", err)
	}
	if want := (Report{Skipped: 1, Unsupported: 1}); report != want {
		t.Fatalf("resend report: want %+v, got %+v", want, report)
	}
	if !report.Settled() {
		t.Fatal("a resend of settled rows must be settled")
	}
}

// TestIngestStopsAtTheFirstCRMFailure pins the failure contract: a CRM
// that fails stops the batch, the failed row stays unclaimed so the
// app's next attempt retries it, and the error keeps the CRM's own code
// when it carries one.
func TestIngestStopsAtTheFirstCRMFailure(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		logErr error
		code   string
	}{
		{name: "the CRM's own failure keeps its code", logErr: errorfamily.NewTransient("crm.transport", "connection refused"), code: "crm.transport"},
		{name: "a bare failure gains the ingest's code", logErr: errors.New("boom"), code: "calllog.crm_log"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			seam, claims := &fakeCRM{}, newClaims()
			seam.logErr = tc.logErr
			ingest := newIngest(seam, claims)
			rows := []Row{callRow(1, known), callRow(2, known)}

			report, err := ingest.Ingest(t.Context(), rows, false)
			if err == nil {
				t.Fatal("a failed CRM write must stop the batch")
			}
			errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
			errorfamilytest.AssertCode(t, err, tc.code)
			if report != (Report{}) {
				t.Fatalf("report so far: want the zero report, got %+v", report)
			}
			if _, claimed := claims.ttl(ref(1)); claimed {
				t.Fatal("a row whose write failed must not be claimed")
			}

			seam.logErr = nil
			report, err = ingest.Ingest(t.Context(), rows, false)
			if err != nil {
				t.Fatalf("retry: %v", err)
			}
			if want := (Report{Logged: 2}); report != want {
				t.Fatalf("retry report: want %+v, got %+v", want, report)
			}
			requireClaimsForGood(t, claims, ref(1), ref(2))
		})
	}
}

// TestIngestLookupFailureIsNotAMiss pins the seam's one trap: a CRM that
// cannot answer is an outage, never "no contact". The row stays
// unclaimed and journals on the retry.
func TestIngestLookupFailureIsNotAMiss(t *testing.T) {
	t.Parallel()

	seam, claims := &fakeCRM{}, newClaims()
	seam.lookupErr = errorfamily.NewTransient("crm.transport", "connection refused")
	ingest := newIngest(seam, claims)
	rows := []Row{callRow(1, stranger)}

	_, err := ingest.Ingest(t.Context(), rows, false)
	if err == nil {
		t.Fatal("a failed lookup must stop the batch")
	}
	errorfamilytest.AssertCode(t, err, "crm.transport")
	if _, claimed := claims.ttl(ref(1)); claimed {
		t.Fatal("a row whose lookup failed must not be claimed as unmatched")
	}

	seam.lookupErr = nil
	report, err := ingest.Ingest(t.Context(), rows, false)
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if want := (Report{Unmatched: 1}); report != want {
		t.Fatalf("retry report: want %+v, got %+v", want, report)
	}
}

// TestIngestFailsClosedWhenTheClaimsStoreFails pins the two halves: a
// store that cannot answer the read stops the batch before the CRM is
// asked for anything; a store that cannot take the claim fails after the
// journal write and leaves the row unclaimed, so the app's next attempt
// re-sends it and the CRM's own ref dedupe answers the repeat as a
// replay (the second fence, outside this seam).
func TestIngestFailsClosedWhenTheClaimsStoreFails(t *testing.T) {
	t.Parallel()

	t.Run("the read fails before any journal write", func(t *testing.T) {
		t.Parallel()

		seam, claims := &fakeCRM{}, newClaims()
		claims.seenErr = errors.New("window down")
		ingest := newIngest(seam, claims)

		_, err := ingest.Ingest(t.Context(), []Row{callRow(1, known)}, false)
		if err == nil {
			t.Fatal("a failing claims store must stop the batch")
		}
		errorfamilytest.AssertFamily(t, err, errorfamily.Infrastructure)
		errorfamilytest.AssertCode(t, err, "calllog.claims")
		if len(seam.logged) != 0 {
			t.Fatalf("nothing may journal behind a failing store, got %d calls", len(seam.logged))
		}
	})

	t.Run("the write fails after the journal write", func(t *testing.T) {
		t.Parallel()

		seam, claims := &fakeCRM{}, newClaims()
		claims.writeErr = errors.New("window down")
		ingest := newIngest(seam, claims)

		_, err := ingest.Ingest(t.Context(), []Row{callRow(1, known)}, false)
		if err == nil {
			t.Fatal("a failing claims store must stop the batch")
		}
		errorfamilytest.AssertCode(t, err, "calllog.claims")
		if len(seam.logged) != 1 {
			t.Fatalf("the journal write precedes the claim, saw %d calls", len(seam.logged))
		}
		if _, claimed := claims.ttl(ref(1)); claimed {
			t.Fatal("the claim must not exist after a failed write")
		}

		claims.writeErr = nil
		report, err := ingest.Ingest(t.Context(), []Row{callRow(1, known)}, false)
		if err != nil {
			t.Fatalf("retry: %v", err)
		}
		if want := (Report{Logged: 1}); report != want {
			t.Fatalf("retry report: want %+v, got %+v", want, report)
		}
	})
}

// TestIngestStopsAtItsWorkBound pins both halves of the bound: the row
// count and the time window. Rows past the bound stay unclaimed and are
// journaled by the next request.
func TestIngestStopsAtItsWorkBound(t *testing.T) {
	t.Parallel()

	t.Run("by rows", func(t *testing.T) {
		t.Parallel()

		seam, claims := &fakeCRM{}, newClaims()
		ingest := newIngest(seam, claims)
		ingest.maxRows = 2
		rows := []Row{callRow(1, known), callRow(2, known), callRow(3, known)}

		report, err := ingest.Ingest(t.Context(), rows, false)
		if err != nil {
			t.Fatalf("ingest: %v", err)
		}
		if want := (Report{Logged: 2, Remaining: 1}); report != want {
			t.Fatalf("report: want %+v, got %+v", want, report)
		}
		if report.Settled() {
			t.Fatal("a batch with rows left is not settled")
		}
		if _, claimed := claims.ttl(ref(3)); claimed {
			t.Fatal("a row past the bound must stay unclaimed")
		}

		report, err = ingest.Ingest(t.Context(), rows, false)
		if err != nil {
			t.Fatalf("next request: %v", err)
		}
		if want := (Report{Logged: 1, Skipped: 2}); report != want {
			t.Fatalf("next report: want %+v, got %+v", want, report)
		}
	})

	t.Run("by time: the first row always runs", func(t *testing.T) {
		t.Parallel()

		seam, claims := &fakeCRM{}, newClaims()
		ingest := newIngest(seam, claims)
		ingest.window = 0
		rows := []Row{callRow(1, known), callRow(2, known)}

		report, err := ingest.Ingest(t.Context(), rows, false)
		if err != nil {
			t.Fatalf("ingest: %v", err)
		}
		if want := (Report{Logged: 1, Remaining: 1}); report != want {
			t.Fatalf("report: want %+v, got %+v", want, report)
		}
	})
}

// TestIngestHoldsACallDatedAheadOfTheClock pins the clock-skew arm: a
// call dated beyond the CRM's future budget is neither journaled nor
// claimed (the CRM's refusal would be settled for good here), the batch
// is not settled, and once the server's clock has passed the call it
// journals like any other.
func TestIngestHoldsACallDatedAheadOfTheClock(t *testing.T) {
	t.Parallel()

	seam, claims := &fakeCRM{}, newClaims()
	ingest := newIngest(seam, claims)
	now := time.Date(2026, 12, 18, 20, 0, 0, 0, time.UTC)
	ingest.now = func() time.Time { return now }

	ahead := callRow(1, known)
	ahead.Date = now.Add(clockSkewBudget + time.Minute).UnixMilli()
	aheadRef := "edge60:1:" + strconv.FormatInt(ahead.Date, 10)
	rows := []Row{callRow(2, known), ahead}

	report, err := ingest.Ingest(t.Context(), rows, false)
	if err != nil {
		t.Fatalf("ingest: %v", err)
	}
	if want := (Report{Logged: 1, Remaining: 1}); report != want {
		t.Fatalf("report: want %+v, got %+v", want, report)
	}
	if report.Settled() {
		t.Fatal("a batch holding a call for a later request is not settled")
	}
	if _, claimed := claims.ttl(aheadRef); claimed {
		t.Fatal("a call dated ahead of the clock must stay unclaimed")
	}
	if seam.lookups != 1 {
		t.Fatalf("a call dated ahead of the clock is not asked about yet: %d lookups", seam.lookups)
	}

	now = now.Add(2 * clockSkewBudget)
	report, err = ingest.Ingest(t.Context(), rows, false)
	if err != nil {
		t.Fatalf("next request: %v", err)
	}
	if want := (Report{Logged: 1, Skipped: 1}); report != want {
		t.Fatalf("next report: want %+v, got %+v", want, report)
	}
	requireClaimsForGood(t, claims, aheadRef)
}

// TestIngestDryRunWritesNothing pins the operator's preview: it reads
// what a real run reads (which rows journal, which numbers have no
// contact), reports the same counts, journals nothing, claims nothing,
// and is never settled.
func TestIngestDryRunWritesNothing(t *testing.T) {
	t.Parallel()

	seam, claims := &fakeCRM{}, newClaims()
	ingest := newIngest(seam, claims)
	rows := []Row{callRow(1, known), callRow(2, stranger), {ID: "3", Number: known, Type: 9, Date: 1732759020000}}

	report, err := ingest.Ingest(t.Context(), rows, true)
	if err != nil {
		t.Fatalf("dry run: %v", err)
	}
	if want := (Report{Logged: 1, Unmatched: 1, Unsupported: 1, DryRun: true}); report != want {
		t.Fatalf("report: want %+v, got %+v", want, report)
	}
	if report.Settled() {
		t.Fatal("a dry run is never settled: it must not advance the app's cursor")
	}
	if len(seam.logged) != 0 || len(claims.claims) != 0 {
		t.Fatalf("a dry run writes nothing: journaled %d, claimed %d", len(seam.logged), len(claims.claims))
	}

	report, err = ingest.Ingest(t.Context(), rows, false)
	if err != nil {
		t.Fatalf("real run: %v", err)
	}
	if want := (Report{Logged: 1, Unmatched: 1, Unsupported: 1}); report != want {
		t.Fatalf("real report: want %+v, got %+v", want, report)
	}
	if !report.Settled() {
		t.Fatal("the real run must settle the batch")
	}
}

// TestReportSettled pins the one answer the sync app advances on.
func TestReportSettled(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		report Report
		want   bool
	}{
		{name: "every row settled", report: Report{Logged: 2, Skipped: 1, Unmatched: 1}, want: true},
		{name: "rows left past the bound", report: Report{Logged: 2, Remaining: 1}},
		{name: "a dry run", report: Report{Logged: 2, DryRun: true}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.report.Settled(); got != tc.want {
				t.Fatalf("Settled: want %v, got %v", tc.want, got)
			}
		})
	}
}
