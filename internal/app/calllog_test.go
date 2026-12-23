package app

import (
	"context"
	"errors"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
	idempotency "github.com/larsartmann/go-idempotency"
	idemtest "github.com/larsartmann/go-idempotency/idemtest"

	"github.com/larsartmann/webphone/internal/calllog"
	"github.com/larsartmann/webphone/internal/config"
	"github.com/larsartmann/webphone/internal/crm"
)

// drillCallLogCRM is the call-log ingest's CRM seam double in the drills:
// every number is Ada's, and the journal write is the drill's counted
// execution.
type drillCallLogCRM struct {
	exec *idemtest.Executions
}

func (c *drillCallLogCRM) Lookup(_ context.Context, _ string) (crm.Person, error) {
	return crm.Person{Ref: crm.NewContactRef("01M/ada"), Name: "Ada"}, nil
}

func (c *drillCallLogCRM) LogCall(ctx context.Context, _ crm.ContactRef, _ crm.CallFact) error {
	return c.exec.Fn()(ctx)
}

// drillCallLogRow is one row of the drilled device; drillRef is the
// claim key the row settles under.
func drillCallLogRow(id string) calllog.Row {
	return calllog.Row{ID: id, Number: "+493012345678", Type: 1, Date: 1732759020000, Duration: 60}
}

func drillRef(id string) string {
	return "drill:" + id + ":1732759020000"
}

// TestNewCallLogFollowsTheConfigBlock pins the composition: an unset
// block yields no ingest (the hook answers 404), a set one yields the
// device's ingest with its name and its credential.
func TestNewCallLogFollowsTheConfigBlock(t *testing.T) {
	t.Parallel()

	if unset := newCallLog(config.Config{}, nil, nil, nil); unset != nil {
		t.Fatalf("an unset calllog block must yield no ingest, got %+v", unset)
	}

	set := config.Config{CallLog: config.CallLog{Device: "edge60", Token: "phone-secret"}}
	ingest := newCallLog(set, nil, newFakeDedup(), quietLog())
	if ingest == nil {
		t.Fatal("a set calllog block must yield the ingest")
	}
	if ingest.Device() != "edge60" || ingest.Token() != "phone-secret" {
		t.Fatalf("device %q, token %q", ingest.Device(), ingest.Token())
	}
}

// TestCallLogClaimsDrills runs the idemtest contract drills through the
// ingest itself, over the REAL CAS window (the production home, not a
// hand-rolled map): a resend storm journals once, 25 requests at once
// journal once (the ingest's gate plus the claim), every claim is for
// good, and a failing window journals nothing. The CRM's journal-side
// ref dedupe stays outside these drills: it is the second fence for a
// crash between the journal write and the claim.
func TestCallLogClaimsDrills(t *testing.T) {
	t.Parallel()

	seam := &drillCallLogCRM{}
	dedup := drillDedup(t)
	claims := dedupIdempotencyStore{store: dedup, collection: calllogClaimsCollection}
	recorder := idemtest.NewRecorder(claims)
	ingest := calllog.New(calllog.Options{Device: "drill", Token: "token", CRM: seam, Claims: recorder})

	// dispatchOf arms the seam's counted execution and answers the
	// drill's dispatch: one request per attempt, carrying the drilled row.
	dispatchOf := func(exec *idemtest.Executions, id string) idemtest.Dispatch {
		seam.exec = exec
		rows := []calllog.Row{drillCallLogRow(id)}

		return func(ctx context.Context, _ string) error {
			report, err := ingest.Ingest(ctx, rows, false)
			if err != nil {
				return err
			}
			// A resend of settled rows is answered as a skipped batch
			// (the caller's 200): that is this seam's spelling of the
			// window's duplicate, and what the drill counts.
			if report.Skipped == len(rows) {
				return idempotency.ErrDuplicate
			}

			return nil
		}
	}

	storm := idemtest.NewExecutions()
	idemtest.RequireExactlyOnce(t, dispatchOf(storm, "1"), "drill:storm", 5, storm)
	requireClaimedAfterTheRead(t, recorder, drillRef("1"))

	race := idemtest.NewExecutions()
	idemtest.RequireOneWinner(t, dispatchOf(race, "2"), "drill:race", 25, race)
	requireClaimedAfterTheRead(t, recorder, drillRef("2"))

	broken := dedupIdempotencyStore{
		store:      failingDedup{err: errors.New("window down")},
		collection: calllogClaimsCollection,
	}
	failed := idemtest.NewExecutions()
	seam.exec = failed
	failing := calllog.New(calllog.Options{Device: "drill", Token: "token", CRM: seam, Claims: broken})
	if _, err := failing.Ingest(t.Context(), []calllog.Row{drillCallLogRow("3")}, false); err == nil {
		t.Fatal("a failing claims window must stop the ingest")
	}
	idemtest.RequireExecutions(t, failed, 0)

	// The two collections are two namespaces on one window: the ingest's
	// claims never answer for a command key, and the other way round.
	commandKey := dedupIdempotencyStore{store: dedup, collection: commandIdemCollection}
	if seen, err := claims.Seen(t.Context(), drillRef("1")); err != nil || !seen {
		t.Fatalf("the drilled ref must stay claimed: seen %v, %v", seen, err)
	}
	if seen, err := commandKey.Seen(t.Context(), drillRef("1")); err != nil || seen {
		t.Fatalf("a call-log claim must not answer on the command window: seen %v, %v", seen, err)
	}
}

// requireClaimedAfterTheRead pins the ingest's claim discipline on the
// recorder: the ref is read (Seen) before the first claim, exactly one
// Record for good follows (later arrivals only read), and no
// CheckAndRecord ever runs. The ingest claims AFTER its work on
// purpose; the library's RequireClaimed reads the claim-first
// discipline and would not fit it.
func requireClaimedAfterTheRead(t *testing.T, recorder *idemtest.Recorder, ref string) {
	t.Helper()

	reads, claims := 0, 0
	for _, call := range recorder.Calls() {
		if call.Key != ref {
			continue
		}

		switch call.Op {
		case idemtest.OpSeen:
			reads++
		case idemtest.OpRecord:
			if reads == 0 {
				t.Fatalf("ref %q was claimed before it was read", ref)
			}
			if call.TTL != idempotency.Forever {
				t.Fatalf("ref %q is claimed until %s, want for good", ref, call.TTL)
			}
			claims++
		case idemtest.OpCheckAndRecord:
			t.Fatalf("ref %q was claimed with CheckAndRecord; the ingest claims only after its work", ref)
		}
	}
	if reads == 0 || claims != 1 {
		t.Fatalf("ref %q: %d reads and %d claims on the window, want at least one read and exactly one claim", ref, reads, claims)
	}
}

// drillDedup boots a real composition and returns its CAS window: the
// drills must hit the production home, not a hand-rolled map.
func drillDedup(t *testing.T) metaengine.DedupStore {
	t.Helper()

	cqrs, err := newCqrs(config.Config{DataDir: t.TempDir()}, quietLog(), testDomainForDispatch())
	if err != nil {
		t.Fatalf("boot: %v", err)
	}
	t.Cleanup(func() { _ = cqrs.Shutdown() })

	dedup, err := cqrs.Sys.Dedup()
	if err != nil {
		t.Fatalf("dedup: %v", err)
	}

	return dedup
}
