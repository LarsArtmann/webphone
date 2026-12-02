package app

import (
	"context"
	"errors"
	"testing"
	"time"

	idemtest "github.com/larsartmann/go-idempotency/idemtest"

	"github.com/larsartmann/webphone/internal/config"
)

// drillStore boots a real composition and returns its CAS window behind
// the idempotency adapter: the drills must hit the production home, not
// a hand-rolled map.
func drillStore(t *testing.T) dedupIdempotencyStore {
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
	return dedupIdempotencyStore{store: dedup}
}

// drill is the keyed-dispatch pipeline under test: claim the key on the
// CAS window, then run the side effect only when the claim is fresh.
func drill(store dedupIdempotencyStore, exec *idemtest.Executions) idemtest.Dispatch {
	return func(ctx context.Context, key string) error {
		if err := store.CheckAndRecord(ctx, key, commandIdempotencyTTL); err != nil {
			return err
		}
		return exec.Fn()(ctx)
	}
}

// TestDedupIdempotencyStoreDrills runs the idemtest contract drills over
// the adapter on the real CAS window: a retry storm executes once, a
// concurrent race has exactly one winner (the TOCTOU detector), and a
// failing window never executes.
func TestDedupIdempotencyStoreDrills(t *testing.T) {
	store := drillStore(t)

	storm := idemtest.NewExecutions()
	idemtest.RequireExactlyOnce(t, drill(store, storm), "drill:storm", 5, storm)

	race := idemtest.NewExecutions()
	idemtest.RequireOneWinner(t, drill(store, race), "drill:race", 25, race)

	broken := dedupIdempotencyStore{store: failingDedup{err: errors.New("window down")}}
	failed := idemtest.NewExecutions()
	idemtest.RequireFailClosed(t, drill(broken, failed), "drill:fail", failed)
}

// failingDedup is a CAS window whose every answer is the injected error.
type failingDedup struct {
	*fakeDedup
	err error
}

func (f failingDedup) DedupCheckAndRecord(context.Context, string, string, time.Duration, time.Time) (bool, error) {
	return false, f.err
}

func (f failingDedup) DedupSeen(context.Context, string, string, time.Time) (bool, error) {
	return false, f.err
}
