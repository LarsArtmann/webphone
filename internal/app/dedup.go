package app

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"

	"github.com/samber/do/v2"

	"github.com/larsartmann/webphone/internal/server/hooks"
)

// dedupSweepInterval reclaims expired engine dedup rows. Expiry is
// honored on read regardless, so the sweep is space reclamation, not
// correctness: a lazy cadence is the honest choice for a single-writer
// sqlite the hot webhook lane also writes to.
const dedupSweepInterval = 15 * time.Minute

// engineDedupWindow adapts the metaengine DedupStore capability into
// the hooks.DedupWindow port (method names differ; the adapter lives
// here because readmodels must stay server-free and the hooks lane
// stays metaengine-free — the composition root is the one place that
// may see both).
type engineDedupWindow struct {
	store metaengine.DedupStore
}

var _ hooks.DedupWindow = engineDedupWindow{}

func (w engineDedupWindow) Seen(ctx context.Context, collection, key string, now time.Time) (bool, error) { //nolint:branching-flow // verbatim port of metaengine.DedupStore's parameter order — the engine API IS the contract
	return w.store.DedupSeen(ctx, collection, key, now)
}

func (w engineDedupWindow) CheckAndRecord(
	ctx context.Context, collection, key string, ttl time.Duration, now time.Time, //nolint:branching-flow // verbatim port of metaengine.DedupStore's parameter order — the engine API IS the contract
) (bool, error) {
	return w.store.DedupCheckAndRecord(ctx, collection, key, ttl, now)
}

func (w engineDedupWindow) Sweep(ctx context.Context, collection string, now time.Time) (int, error) {
	return w.store.DedupSweep(ctx, collection, now)
}

// startDedupSweeper runs the expired-row reclamation loop until ctx
// ends. Started from App.Start alongside the retention sweep — the
// same lifecycle home for every background loop.
func startDedupSweeper(ctx context.Context, log *slog.Logger, window hooks.DedupWindow) {
	go func() {
		ticker := time.NewTicker(dedupSweepInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				sweepOnce(ctx, log, window, now)
			}
		}
	}()
}

// sweepOnce runs one expired-row reclaim pass. The recover keeps a
// panicking sweep from killing the whole process (goroutines are
// outside RecoveryMiddleware's reach); the loop outlives any tick.
func sweepOnce(ctx context.Context, log *slog.Logger, window hooks.DedupWindow, now time.Time) {
	defer func() {
		if rec := recover(); rec != nil {
			log.Error("dedup sweep PANIC recovered; tick skipped, sweeper survives", "panic", rec, "collection", hooks.DedupCollection)
		}
	}()
	for _, collection := range dedupCollections {
		sweepCollection(ctx, log, window, now, collection)
	}
}

// dedupCollections are every dedup namespace on the system's CAS home;
// one tick reclaims them all.
var dedupCollections = []string{hooks.DedupCollection, commandIdemCollection, calllogClaimsCollection}

func sweepCollection(ctx context.Context, log *slog.Logger, window hooks.DedupWindow, now time.Time, collection string) {
	removed, err := window.Sweep(ctx, collection, now)
	if err != nil {
		log.Warn("dedup sweep failed", "error", err, "collection", collection)
		return
	}
	if removed > 0 {
		log.Info("dedup sweep", "collection", collection, "expired_removed", removed)
	}
}

// systemDedup resolves the SYSTEM's dedup capability (system.db's CAS
// window — the one dedup home since A43; readmodels.db's window
// retired with the engine). A missing capability is a boot-time
// miswire and panics loudly, mirroring the backend capability asserts.
func systemDedup(i do.Injector) metaengine.DedupStore {
	svc := do.MustInvokeNamed[*CqrsService](i, cqrsProviderName)
	dedup, err := svc.Sys.Dedup()
	if err != nil {
		panic(fmt.Sprintf("app: system dedup capability: %v", err)) //cqrs-lint:ignore(C009) post-validation impossible state: fail loudly at boot (DO-1)
	}
	return dedup
}
