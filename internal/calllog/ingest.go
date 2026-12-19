package calllog

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/larsartmann/go-error-family"
	idempotency "github.com/larsartmann/go-idempotency"

	"github.com/larsartmann/webphone/internal/crm"
)

// The ingest's work bounds and pace. The sync app gives up on a request
// after 25 s (its connect and read timeouts), so a backfill of thousands
// of rows is settled over several requests instead of one that dies:
// rows past the bound stay unclaimed and the request answers non-200,
// which is the only answer the app does not advance its cursor on.
const (
	// MaxWorkRows is how many rows one request may ASK the CRM about (a
	// lookup, a write); rows settled on an earlier request skip for
	// free. A batch past it answers 503 and is finished by the resend.
	MaxWorkRows = 500
	// workWindow is how long one request may keep starting rows.
	workWindow = 12 * time.Second
	// writePace is the pause between two journal writes. The CRM's
	// journal is a single-writer store with async projections, and a
	// machine writer that floods it delays the owner's own page.
	writePace = 50 * time.Millisecond
	// clockSkewBudget is how far ahead of this server's clock a call
	// may be dated before the ingest holds it back. It mirrors the
	// CRM's own budget for a declared occurrence: a call dated beyond
	// it is refused there, and a refusal is settled for good here, so
	// a phone clock running fast must cost one resend, never the call.
	clockSkewBudget = 5 * time.Minute
)

// CRM is what the ingest needs from the CRM seam.
// branching-flow IFACE_COMPLETE (baselined): consumer-side seam kept
// small on purpose: *crm.Resolver is the production implementer, the
// ingest's tests hold a fake.
type CRM interface {
	Lookup(ctx context.Context, number string) (crm.Person, error)
	LogCall(ctx context.Context, contactID crm.ContactRef, fact crm.CallFact) error
}

// Service settles the call rows one device reports into the CRM.
type Service struct {
	device string
	token  string
	crm    CRM
	claims idempotency.Store
	log    *slog.Logger

	maxRows int
	window  time.Duration
	pace    time.Duration
	now     func() time.Time
	sleep   func(context.Context, time.Duration) error

	// gate holds one ingest at a time: the app's periodic worker and a
	// manual sync may overlap, and two ingests racing the same unclaimed
	// rows would journal each of them twice on the way to the same claim.
	gate sync.Mutex
}

// Options is what New builds the ingest from. A struct, not a parameter
// list: the device name and the token are both strings, and two
// neighbouring string parameters swap without a compiler complaint.
type Options struct {
	// Device is the configured device's name: the first half of every
	// settled ref.
	Device string
	// Token is the credential the phone presents (compared by the
	// hook, never logged).
	Token string
	// CRM is the seam the calls journal through.
	CRM CRM
	// Claims is the journal's dedup store bound to the ingest's own
	// collection (the composition root adapts it): every settled row's
	// ref is recorded there for good.
	Claims idempotency.Store
	// Log is the ingest's logger; nil means the process default.
	Log *slog.Logger
}

// New builds the ingest for one device.
func New(opts Options) *Service {
	log := opts.Log
	if log == nil {
		log = slog.Default()
	}

	return &Service{
		device:  opts.Device,
		token:   opts.Token,
		crm:     opts.CRM,
		claims:  opts.Claims,
		log:     log,
		maxRows: MaxWorkRows,
		window:  workWindow,
		pace:    writePace,
		now:     time.Now,
		sleep:   sleepContext,
	}
}

// Device is the name the settled refs are staged under.
func (s *Service) Device() string { return s.device }

// Token is the device's credential: what the hook compares the app's
// Device-Token header against.
func (s *Service) Token() string { return s.token }

// Report is what one ingest did, counted per row. The stock sync app
// reads nothing but the status code, so the counts are for the operator
// (the app's log shows the body) and for the tests.
type Report struct {
	// Logged: journaled into the CRM by this request.
	Logged int `json:"logged"`
	// Skipped: already settled on an earlier request.
	Skipped int `json:"skipped"`
	// Unmatched: no CRM contact holds the number. Settled, not journaled.
	Unmatched int `json:"unmatched"`
	// Refused: the CRM refused the call (a rule of its own, a contact
	// marked do-not-contact). Settled, not journaled.
	Refused int `json:"refused"`
	// Unsupported: a row this version cannot read. Settled by the same
	// cheap decision on every resend; never journaled and never claimed,
	// so the claims hold calls only.
	Unsupported int `json:"unsupported"`
	// Remaining: rows this request did not settle, so the app resends
	// them with its next request: past its work bound, or dated ahead
	// of this server's clock.
	Remaining int `json:"remaining"`
	// DryRun: nothing was written; the counts say what a real run does.
	DryRun bool `json:"dry_run"`
}

// Settled reports whether every row of the batch is done: the caller's
// "200" condition, the one answer the sync app advances its cursor on.
func (r Report) Settled() bool { return r.Remaining == 0 && !r.DryRun }

// outcome is what became of one row.
type outcome int

const (
	outcomeLogged outcome = iota
	outcomeSkipped
	outcomeUnmatched
	outcomeRefused
	outcomeUnsupported
	// outcomeNotYet: a call dated ahead of the server's clock. Neither
	// journaled nor claimed; the next request reads it again.
	outcomeNotYet
)

// Ingest settles rows in order and stops at the first failure: settled
// rows stay settled, the error is returned with the counts so far, and
// the app resends the rest. A dry run reads everything a real run reads
// (which rows would journal, which numbers have no contact) and writes
// nothing.
func (s *Service) Ingest(ctx context.Context, rows []Row, dryRun bool) (Report, error) {
	s.gate.Lock()
	defer s.gate.Unlock()

	report := Report{DryRun: dryRun}
	deadline := s.now().Add(s.window)

	for i, row := range rows {
		if (i > 0 && !s.now().Before(deadline)) || report.Logged+report.Unmatched+report.Refused >= s.maxRows {
			report.Remaining += len(rows) - i
			break
		}

		result, err := s.settle(ctx, row, dryRun)
		switch {
		case errors.Is(err, idempotency.ErrDuplicate):
			report.Skipped++
		case err != nil:
			return report, err
		default:
			s.count(&report, result)
		}
	}

	return report, nil
}

func (s *Service) count(report *Report, result outcome) {
	switch result {
	case outcomeLogged:
		report.Logged++
	case outcomeUnmatched:
		report.Unmatched++
	case outcomeRefused:
		report.Refused++
	case outcomeUnsupported:
		report.Unsupported++
	case outcomeNotYet:
		report.Remaining++
	case outcomeSkipped:
		report.Skipped++
	}
}

// settle journals one row's call and claims its ref. The claim is
// written AFTER the work: a crash between the CRM's answer and the claim
// re-sends the row, and the CRM's own ref dedupe answers the repeat as a
// replay; the reverse order would strand the row forever. A ref that is
// already claimed answers idempotency.ErrDuplicate.
func (s *Service) settle(ctx context.Context, row Row, dryRun bool) (outcome, error) {
	fact, err := parseRow(s.device, row)
	if errors.Is(err, ErrUnsupported) {
		s.log.Warn("calllog: row states a call this version cannot read", "row", row.ID, "type", row.Type)
		return outcomeUnsupported, nil
	}

	if fact.OccurredAt.After(s.now().Add(clockSkewBudget)) {
		s.log.Warn("calllog: a call is dated ahead of this server's clock; the phone's clock runs fast",
			"ref", fact.SourceRef, "occurred_at", fact.OccurredAt)

		return outcomeNotYet, nil
	}

	seen, err := s.claims.Seen(ctx, fact.SourceRef)
	if err != nil {
		return 0, errorfamily.WrapOncef(err, errorfamily.Infrastructure, "calllog.claims", "calllog: claims store read for %q", fact.SourceRef)
	}
	if seen {
		return outcomeSkipped, idempotency.ErrDuplicate
	}

	person, err := s.crm.Lookup(ctx, fact.Number.String())
	unmatched := errors.Is(err, crm.ErrNotFound)
	if err != nil && !unmatched {
		return 0, errorfamily.WrapOncef(err, errorfamily.Transient, "calllog.crm_lookup", "calllog: the CRM could not say who %q is", fact.Number.String())
	}

	result := outcomeLogged
	switch {
	case unmatched:
		result = outcomeUnmatched
	case dryRun:
		// A dry run stops short of the write and reports what it would do.
	default:
		if logErr := s.crm.LogCall(ctx, person.Ref, fact); logErr != nil {
			if errorfamily.Classify(logErr) != errorfamily.Rejection {
				return 0, errorfamily.WrapOncef(logErr, errorfamily.Transient, "calllog.crm_log", "calllog: the CRM could not record %q", fact.SourceRef)
			}
			s.log.Warn("calllog: the CRM refused the call", "ref", fact.SourceRef, "error", logErr)

			result = outcomeRefused
		}
	}

	if dryRun {
		return result, nil
	}

	if err := s.claims.Record(ctx, fact.SourceRef, idempotency.Forever); err != nil {
		return 0, errorfamily.WrapOncef(err, errorfamily.Infrastructure, "calllog.claims", "calllog: claims store write for %q", fact.SourceRef)
	}

	if result == outcomeLogged {
		if err := s.sleep(ctx, s.pace); err != nil {
			return result, errorfamily.WrapOncef(err, errorfamily.Transient, "calllog.pace", "calllog: stopped between two writes")
		}
	}

	return result, nil
}

// sleepContext waits for d or the context's end.
func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
