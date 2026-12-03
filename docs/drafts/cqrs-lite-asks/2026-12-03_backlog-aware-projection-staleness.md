> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation, not at my request. The evidence below was read in source and observed live in the webphone repo; nothing here has been filed upstream.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

**TL;DR**
`WorkerState.Lag` (and `LagPerProjection`) measures the time since the worker's LAST processed event, so it grows on every idle system. **Ask:** expose a BACKLOG-aware staleness signal (how far the worker's position sits behind the journal's global tail) so a consumer can threshold it without paging a quiet system.

## Problem

```go
// projectionhost/v4@v4.7.2/worker.go:379-388
// lagDuration returns how long since the most recently processed event for this
// worker. Returns 0 if the worker has not processed any event yet.
func (w *worker) lagDuration() time.Duration {
	ts := w.lastProcessedAt()
	if ts.IsZero() {
		return 0
	}

	return time.Since(ts)
}
```

The value is a wall-clock distance to the last activity, not a distance to
the work. Two consequences:

1. A worker subscribed to a rare event type reads as "lagging" most of the
   time, because it has nothing to process.
2. A worker that is genuinely stuck behind a backlog of COMMON events reads
   the same number as a healthy worker on a quiet journal. The metric cannot
   tell the two apart.

`System.WorkerStatus()` surfaces the value as `WorkerState.Lag` (json `lag`),
and `Host.LagPerProjection()` (documented "for per-projection dashboards")
returns the same per-name map. The documentation is honest about the
definition; the NAME is what consumers threshold.

## Consumer evidence (webphone)

webphone's composition root gated its journal health on `Lag > 30 s`:

```
cqrs warn [infrastructure:cqrs.worker_lag] projection worker "projections" lag 32.2s beyond the 30s bound
```

Observed live on 2026-12-02: boot, ONE inbound message through the webhook,
wait. At event+32 s the dashboard's `readyz` read the warn above on a healthy,
merely quiet, system. The check sat on a non-critical dashboard row, so the
false warn was noise there. Promoting the leg to the readiness endpoint the
stack's health job pages on would have paged every phone quiet for 30 s
(webphone commit `c498e15e` removed the clause and gates on engine health
plus `WorkerFailed` only).

## Repro

```go
sys, _ := system.New(ctx, decl, deployment)
sys.Start(ctx)
dispatchOneCommand(ctx, sys)          // one event; the worker processes it
time.Sleep(35 * time.Second)
for _, w := range sys.WorkerStatus() {
    fmt.Println(w.Name, w.Status, w.Lag) // "projections running 35s" with an EMPTY backlog
}
```

## Ask

A signal that compares the worker's position with the journal, for example
on `WorkerState`:

- `Backlog int64` — events the worker is subscribed to that sit after its
  checkpoint (or an approximation: journal tail sequence minus the worker's
  last processed sequence, when the engine can answer both cheaply).
- or `Staleness time.Duration` — the age of the OLDEST unprocessed event the
  worker is subscribed to (0 when the backlog is empty).

Either lets a consumer say "behind by work" instead of "behind by the clock".
Keeping `Lag` as-is (documented as idle time) is fine; renaming it is the
owner's call.

## Verify before filing (owner)

- [ ] Re-read `lagDuration` at the CURRENT projectionhost tag (read at
      v4.7.2): the definition still is `time.Since(lastProcessedAt)`.
- [ ] Check no backlog field already exists on `WorkerState` / the
      introspection API (`system/v4/introspection_extended.go` at v4.19.1
      carried none).
- [ ] Search open issues and ADRs for "lag" / "backlog" / "staleness" in
      LarsArtmann/go-cqrs-lite.
- [ ] Decide the shape (count vs oldest-event age) against the engines'
      cost of answering a journal tail.

## Workaround

Gate on `WorkerStatus == WorkerFailed` plus the engine's own health check,
and treat `Lag` as an informational dashboard number only.
