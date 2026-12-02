# SUPERB plan: leverage cqrs-htmx and go-cqrs-lite to the max
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
> STATUS: PLAN, not started. Created 2026-12-02 06:25 at HEAD `9ed31c23` (tree clean).
sk: `trimBackend` resolves the adapter through the decorator#
> Inputs: three read-only research reports of this session (composition map, go-cqrs-lite
sk: `trimBackend` resolves the adapter through the decorator#
> defaults API at the pins, cqrs-htmx surface at v4.19.0), the cqrs-lint scorecard
sk: `trimBackend` resolves the adapter through the decorator#
> (11/25 relevant, Fair), owner policy ADR-0170, and TODO_LIST section
sk: `trimBackend` resolves the adapter through the decorator#
> "2026-12-01 cqrs-lint owner-policy alignment". Living backlog stays TODO_LIST.md;
sk: `trimBackend` resolves the adapter through the decorator#
> this file is the snapshot.
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
## 0. What the research established (facts the plan rests on)
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
- `cqrsdomain.Domain` (internal/cqrs/domain.go:10) merges only `Commands`,
sk: `trimBackend` resolves the adapter through the decorator#
  `Projections`, `Events`, `ProjectionHostOptions`. The other 12 `DomainConfig` fields
sk: `trimBackend` resolves the adapter through the decorator#
  set on a decl are silently dropped: `Queries`, `Timers`, `Evolutions`, `Schema`,
sk: `trimBackend` resolves the adapter through the decorator#
  `StampSchemaFingerprints`, decoders, `Middleware`, `CheckpointStore`,
sk: `trimBackend` resolves the adapter through the decorator#
  `ShutdownDependencies`. Every capability below rides one of the dropped fields.
sk: `trimBackend` resolves the adapter through the decorator#
- 30 journal event types in 11 aggregates, all stamped `WithSchemaVersion(1)`, zero
sk: `trimBackend` resolves the adapter through the decorator#
  schema declarations. Event names are derived from the Go type via
sk: `trimBackend` resolves the adapter through the decorator#
  `metaengine.EventTypeName(domain.X{})` on both sides (decider and `*StreamEventTypes`),
sk: `trimBackend` resolves the adapter through the decorator#
  so there is NO literal duplication to remove (errata: the 2026-12-02 05-37 status
sk: `trimBackend` resolves the adapter through the decorator#
  report listed "single event-name home" as a task; it is already one home).
sk: `trimBackend` resolves the adapter through the decorator#
- `system.New` at v4.19.0 has no option for signing, encryption, durable dispatch or
sk: `trimBackend` resolves the adapter through the decorator#
  catalog (ADR-0170 says so verbatim). Store-level signing/encryption transforms exist
sk: `trimBackend` resolves the adapter through the decorator#
  but cannot be injected; bus-level wiring alone trips lint S010 (bus without store) and
sk: `trimBackend` resolves the adapter through the decorator#
  is security theater. These are upstream asks, not webphone tasks.
sk: `trimBackend` resolves the adapter through the decorator#
- Wireable today around `system.New`: schema declarations, derived catalog,
sk: `trimBackend` resolves the adapter through the decorator#
  dispatcher middleware (recovery, retry, idempotency over `sys.Dedup()`), command
sk: `trimBackend` resolves the adapter through the decorator#
  lifecycle, OTel bundle, Prometheus provider (labels: command/event/query type and
sk: `trimBackend` resolves the adapter through the decorator#
  status only, no stream ids).
sk: `trimBackend` resolves the adapter through the decorator#
- cqrs-htmx v4.19.0: App pipeline takes `sys.CommandDispatcher()` directly (large);
sk: `trimBackend` resolves the adapter through the decorator#
  `systemadapter` is the identity domain as a `system.New` payload (not applicable);
sk: `trimBackend` resolves the adapter through the decorator#
  client tracking is not in the tag. Standing conflicts stay out:
sk: `trimBackend` resolves the adapter through the decorator#
  `RecommendedSecurityMiddleware` (nonce'd inline scripts, denies microphone), adminui
sk: `trimBackend` resolves the adapter through the decorator#
  (identity writes vs read-only admin), datastar (NO-GO), setup (rejected), CDN tags.
sk: `trimBackend` resolves the adapter through the decorator#
- Catalog ruling conflict: `systemcatalog.DeriveInto` would add the 30 journal events
sk: `trimBackend` resolves the adapter through the decorator#
  to the catalog export; `internal/domain/catalog.go:66-70` rules the catalog documents
sk: `trimBackend` resolves the adapter through the decorator#
  the 5 seam events and never journal events. Derived catalog is an owner call.
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
## 1. Pareto breakdown
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
### The 1% that delivers 51%
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
| # | Task                                                                      | Why it is the core                                                                                   |
sk: `trimBackend` resolves the adapter through the decorator#
| - | ------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
sk: `trimBackend` resolves the adapter through the decorator#
| 1 | Complete the `Domain` merge (T02)                                         | One 40-line change turns a silent drop point into the carrier for every other adoption               |
sk: `trimBackend` resolves the adapter through the decorator#
| 2 | Schema declarations for the 30 events (T03)                               | Locked rule E021, owner default "declared from day one", boot-time validation, upcaster ladder ready |
sk: `trimBackend` resolves the adapter through the decorator#
| 3 | Dispatcher middleware: recovery, retry, keyed idempotency (T05 to T07)    | Locked F007; a panicking decider stops crashing a request; durable dedup for client-keyed retries    |
sk: `trimBackend` resolves the adapter through the decorator#
| 4 | OTel bundle + Prometheus provider on the existing `/metrics` (T08 to T10) | Locked F003 and F004; CQRS-path latency and error rates with type labels only                        |
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
### The 4% that delivers 64% (adds to the 51%)
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
| # | Task                                                  | Why                                                                                |
sk: `trimBackend` resolves the adapter through the decorator#
| - | ----------------------------------------------------- | ---------------------------------------------------------------------------------- |
sk: `trimBackend` resolves the adapter through the decorator#
| 5 | Dependency train (T01)                                | Prerequisite: promotes middleware/otel/commandlifecycle to direct, adds prometheus |
sk: `trimBackend` resolves the adapter through the decorator#
| 6 | Config and NixOS typed fronts for the new keys (T11)  | Without it the stack cannot switch the seams on, and the module-check goes stale   |
sk: `trimBackend` resolves the adapter through the decorator#
| 7 | cqrs-lint re-pin (T12)                                | Satisfied rules leave keep-visible; counts stay honest                             |
sk: `trimBackend` resolves the adapter through the decorator#
| 8 | One `DeploymentConfig` helper for six composers (T15) | Already TODO row F9; removes five copies before more knobs arrive                  |
sk: `trimBackend` resolves the adapter through the decorator#
| 9 | `systemscenario` pilot on one seam suite (T16)        | The library's own test posture over the production composition                     |
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
### The 20% that delivers 80% (adds to the 64%)
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
| #  | Task                                                | Why                                                      |
sk: `trimBackend` resolves the adapter through the decorator#
| -- | --------------------------------------------------- | -------------------------------------------------------- |
sk: `trimBackend` resolves the adapter through the decorator#
| 10 | Command lifecycle spike + adoption (T13, T14)       | Command fates as events, DLQ/retry/failure projections   |
sk: `trimBackend` resolves the adapter through the decorator#
| 11 | Derived catalog evaluation and decision memo (T17)  | Owner ruling needed (section 0)                          |
sk: `trimBackend` resolves the adapter through the decorator#
| 12 | cqrs-htmx error mapping (T18)                       | `httperr` family replaces three hand writers             |
sk: `trimBackend` resolves the adapter through the decorator#
| 13 | Projection status JSON route + small swaps (T19)    | `ProjectionStatusHandler`, `ServeAsset`, health bridge   |
sk: `trimBackend` resolves the adapter through the decorator#
| 14 | Dispatch gate, audit-only (T20)                     | Non-HTTP dispatch authz seam on system's dispatchers     |
sk: `trimBackend` resolves the adapter through the decorator#
| 15 | `authztest` for the four-401-writers contract (T22) | Declarative proof instead of a hand test                 |
sk: `trimBackend` resolves the adapter through the decorator#
| 16 | SSE replay spike (T23)                              | Decide owner-scoped replay via `JournalSSEStore`         |
sk: `trimBackend` resolves the adapter through the decorator#
| 17 | Snapshot strategies where measured (T24)            | Ten aggregates have none; measure before adding          |
sk: `trimBackend` resolves the adapter through the decorator#
| 18 | Docs and memory (T25), upstream asks (T26)          | Nothing is folklore; gaps are filed where they are owned |
sk: `trimBackend` resolves the adapter through the decorator#
| 19 | Full verification battery (T27)                     | The gate is the claim                                    |
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
### The other 80% to reach 100% (owner-gated or upstream-blocked, NOT in the task tables)
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
| Item                                               | Blocker                                                                                                    |
sk: `trimBackend` resolves the adapter through the decorator#
| -------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- |
sk: `trimBackend` resolves the adapter through the decorator#
| cqrs-htmx App command/query pipeline migration     | Owner question 3: replaces hand-rolled handlers on 11 session-gated surfaces with per-lane limiter buckets |
sk: `trimBackend` resolves the adapter through the decorator#
| dashboardui over the own store                     | Needs a read-only, owner-scoped fence (nil `Authorizer` is allow-all; carries write ops)                   |
sk: `trimBackend` resolves the adapter through the decorator#
| Event signing and encryption AT REST               | Upstream: `system` store-transform option (ADR-0171, not shipped); bus-level is refused                    |
sk: `trimBackend` resolves the adapter through the decorator#
| Durable at-least-once dispatch (`queue/`)          | Upstream: no `system` facade at v4.19.0                                                                    |
sk: `trimBackend` resolves the adapter through the decorator#
| OTLP exporter                                      | Owner question 2 (endpoint) + new module `otel/otlp` (dependency train)                                    |
sk: `trimBackend` resolves the adapter through the decorator#
| Key provisioning for signing/encryption            | Owner question 1; moot until the at-rest option exists                                                     |
sk: `trimBackend` resolves the adapter through the decorator#
| Client tracking, sync pull                         | Tracking is not in v4.19.0; sync pull has no consumer need today                                           |
sk: `trimBackend` resolves the adapter through the decorator#
| `scheduling` via `DomainConfig.Timers` for tickers | Only after the dedup and retention loops are measured as a problem                                         |
sk: `trimBackend` resolves the adapter through the decorator#
| `listing` for retention scans, `kv` for sessions   | Sessions stay SQL per the D2 ruling (owner call)                                                           |
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
## 2. Execution graph
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
```mermaid
sk: `trimBackend` resolves the adapter through the decorator#
flowchart TD
sk: `trimBackend` resolves the adapter through the decorator#
  T01[T01 deps train] --> T02[T02 Domain merge]
sk: `trimBackend` resolves the adapter through the decorator#
  T02 --> T03[T03 schema declarations]
sk: `trimBackend` resolves the adapter through the decorator#
  T03 --> T04{T04 type decoder adopt?}
sk: `trimBackend` resolves the adapter through the decorator#
  T01 --> T05[T05 Dedup adapter]
sk: `trimBackend` resolves the adapter through the decorator#
  T05 --> T06[T06 idempotency mw]
sk: `trimBackend` resolves the adapter through the decorator#
  T05 --> T07[T07 recovery + retry mw]
sk: `trimBackend` resolves the adapter through the decorator#
  T06 --> T07
sk: `trimBackend` resolves the adapter through the decorator#
  T01 --> T08[T08 OTel setup seam]
sk: `trimBackend` resolves the adapter through the decorator#
  T01 --> T09[T09 Prometheus provider]
sk: `trimBackend` resolves the adapter through the decorator#
  T08 --> T10[T10 OTel bundle]
sk: `trimBackend` resolves the adapter through the decorator#
  T09 --> T10
sk: `trimBackend` resolves the adapter through the decorator#
  T10 --> T11[T11 config + NixOS fronts]
sk: `trimBackend` resolves the adapter through the decorator#
  T11 --> T12[T12 cqrs-lint re-pin]
sk: `trimBackend` resolves the adapter through the decorator#
  T03 --> T13{T13 lifecycle spike}
sk: `trimBackend` resolves the adapter through the decorator#
  T13 -->|GO| T14[T14 lifecycle adoption]
sk: `trimBackend` resolves the adapter through the decorator#
  T14 --> T12
sk: `trimBackend` resolves the adapter through the decorator#
  T07 --> T15[T15 deployment helper]
sk: `trimBackend` resolves the adapter through the decorator#
  T15 --> T16[T16 systemscenario pilot]
sk: `trimBackend` resolves the adapter through the decorator#
  T02 --> T17{T17 derived catalog}
sk: `trimBackend` resolves the adapter through the decorator#
  T12 --> T18[T18 httperr]
sk: `trimBackend` resolves the adapter through the decorator#
  T18 --> T19[T19 status route + swaps]
sk: `trimBackend` resolves the adapter through the decorator#
  T19 --> T20[T20 dispatch gate]
sk: `trimBackend` resolves the adapter through the decorator#
  T20 --> T22[T22 authztest]
sk: `trimBackend` resolves the adapter through the decorator#
  T15 --> T23{T23 SSE replay spike}
sk: `trimBackend` resolves the adapter through the decorator#
  T16 --> T24[T24 snapshots]
sk: `trimBackend` resolves the adapter through the decorator#
  T14 --> T25[T25 docs + memory]
sk: `trimBackend` resolves the adapter through the decorator#
  T24 --> T25
sk: `trimBackend` resolves the adapter through the decorator#
  T25 --> T26[T26 upstream asks]
sk: `trimBackend` resolves the adapter through the decorator#
  T26 --> T27[T27 full verification]
sk: `trimBackend` resolves the adapter through the decorator#
  O1[Owner Q1 keys] -.-> X1[At-rest signing/encryption: blocked upstream]
sk: `trimBackend` resolves the adapter through the decorator#
  O2[Owner Q2 OTLP endpoint] -.-> T08
sk: `trimBackend` resolves the adapter through the decorator#
  O3[Owner Q3 App pipeline] -.-> X2[App migration: gated]
sk: `trimBackend` resolves the adapter through the decorator#
  T17 -.-> O4[Owner: catalog ruling]
sk: `trimBackend` resolves the adapter through the decorator#
```
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
## 3. Comprehensive plan (30 to 100 min per task, 26 tasks, sorted by impact, effort, customer value)
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
Impact: H/M/L on the "max leverage" goal and on operators. Effort in minutes.
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
| Rank | ID  | Task                                                              | Impact | Effort | Depends on | Tier |
sk: `trimBackend` resolves the adapter through the decorator#
| ---- | --- | ----------------------------------------------------------------- | ------ | ------ | ---------- | ---- |
sk: `trimBackend` resolves the adapter through the decorator#
| 1    | T02 | Complete the `Domain` merge for all 16 `DomainConfig` fields      | H      | 40     | none       | 1%   |
sk: `trimBackend` resolves the adapter through the decorator#
| 2    | T03 | Schema declarations for the 30 journal event types                | H      | 90     | T02        | 1%   |
sk: `trimBackend` resolves the adapter through the decorator#
| 3    | T05 | `metaengine.DedupStore` to `idempotency.Store` adapter            | H      | 45     | T01        | 1%   |
sk: `trimBackend` resolves the adapter through the decorator#
| 4    | T06 | Keyed command idempotency middleware + dedup sweep                | H      | 60     | T05        | 1%   |
sk: `trimBackend` resolves the adapter through the decorator#
| 5    | T07 | Command recovery + retry middleware (Transient only)              | H      | 60     | T05, T06   | 1%   |
sk: `trimBackend` resolves the adapter through the decorator#
| 6    | T10 | OTel bundle on dispatcher and bus                                 | H      | 45     | T08, T09   | 1%   |
sk: `trimBackend` resolves the adapter through the decorator#
| 7    | T09 | Prometheus provider merged into `/metrics`                        | H      | 75     | T01        | 1%   |
sk: `trimBackend` resolves the adapter through the decorator#
| 8    | T08 | OTel setup seam (config `off`/`stdout`, provider lifecycle)       | H      | 75     | T01        | 1%   |
sk: `trimBackend` resolves the adapter through the decorator#
| 9    | T01 | Dependency train (direct promotions + prometheus)                 | H      | 45     | none       | 4%   |
sk: `trimBackend` resolves the adapter through the decorator#
| 10   | T11 | Config keys + NixOS module typed fronts                           | H      | 45     | T08, T09   | 4%   |
sk: `trimBackend` resolves the adapter through the decorator#
| 11   | T12 | cqrs-lint re-pin and scorecard refresh                            | M      | 30     | T10, T14   | 4%   |
sk: `trimBackend` resolves the adapter through the decorator#
| 12   | T15 | One `DeploymentConfig` helper for the six composers               | M      | 60     | T07        | 4%   |
sk: `trimBackend` resolves the adapter through the decorator#
| 13   | T16 | `systemscenario` pilot on one seam suite                          | M      | 75     | T15        | 4%   |
sk: `trimBackend` resolves the adapter through the decorator#
| 14   | T13 | Command lifecycle spike with numbers (GO/NO-GO)                   | M      | 45     | T03        | 20%  |
sk: `trimBackend` resolves the adapter through the decorator#
| 15   | T14 | Command lifecycle adoption (only on GO)                           | M      | 90     | T13        | 20%  |
sk: `trimBackend` resolves the adapter through the decorator#
| 16   | T18 | `httperr` error mapping replaces hand writers                     | M      | 60     | T12        | 20%  |
sk: `trimBackend` resolves the adapter through the decorator#
| 17   | T20 | `DispatchGate` on system dispatchers, audit-only posture          | M      | 45     | T19        | 20%  |
sk: `trimBackend` resolves the adapter through the decorator#
| 18   | T22 | `authztest` suite for the four 401 writers                        | M      | 60     | T20        | 20%  |
sk: `trimBackend` resolves the adapter through the decorator#
| 19   | T04 | `ProjectionTypeDecoder` evaluation: adopt or written decline      | M      | 40     | T03        | 20%  |
sk: `trimBackend` resolves the adapter through the decorator#
| 20   | T17 | Derived catalog evaluation + decision memo                        | M      | 40     | T02        | 20%  |
sk: `trimBackend` resolves the adapter through the decorator#
| 21   | T19 | `ProjectionStatusHandler` route, `ServeAsset`, health bridge      | M      | 60     | T18        | 20%  |
sk: `trimBackend` resolves the adapter through the decorator#
| 22   | T24 | Snapshot strategies where stream lengths justify                  | M      | 60     | T16        | 20%  |
sk: `trimBackend` resolves the adapter through the decorator#
| 23   | T25 | Docs and memory: AGENTS, CHANGELOG, TODO harvest, lessons, README | M      | 60     | T14, T24   | 20%  |
sk: `trimBackend` resolves the adapter through the decorator#
| 24   | T23 | SSE replay spike (owner-scoped `JournalSSEStore`)                 | L      | 45     | T15        | 20%  |
sk: `trimBackend` resolves the adapter through the decorator#
| 25   | T26 | Upstream asks, source-verified before filing                      | L      | 60     | T25        | 20%  |
sk: `trimBackend` resolves the adapter through the decorator#
| 26   | T27 | Full verification battery                                         | H      | 60     | all        | 20%  |
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
Total medium effort: about 24.5 hours.
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
## 4. Task cards (what "done" means, and the trap each one carries)
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
- **T01**: go.mod carries direct requires for `middleware/v4`, `otel/v4`, `commandlifecycle/v4`, plus `prometheus/v4`; `go mod tidy`, vendorHash re-pin and push in ONE command (the blank-hash window rule); dependency-bump commit shape. Trap: the daemon must never carry a bare go.mod delta.
sk: `trimBackend` resolves the adapter through the decorator#
- **T02**: `Domain` concatenates `Schema`, `Evolutions`, `Middleware`, `ProjectionHostOptions`; chains `Commands`, `Queries`, `Timers`; ORs `StampSchemaFingerprints`, `DisableCoeffectValidation`; rejects (panics at composition, DO-1) double-set `CheckpointStore`, decoders, `ShutdownDependencies`. Pin: `TestDomainMergeCarriesEveryField` by reflection over the struct fields. Trap: none functional today; the test is the value.
sk: `trimBackend` resolves the adapter through the decorator#
- **T03**: each `*DomainDecl` adds `Schema` via `system.Schemas()` + `SchemaEvent[domain.X]`; production boot sets `StampSchemaFingerprints: true` only after a journal-metadata compatibility check. Pin: boot test that every `*StreamEventTypes` entry is declared, plus an upcaster smoke (declare v2 with `RenameField` in a test, read a v1 payload). Trap: `ProjectionTypeDecoder` side effect is T04, not here.
sk: `trimBackend` resolves the adapter through the decorator#
- **T04**: set `decls.TypeDecoder()` in ONE seam test composition; run the full cqrs suite. Green and byte-identical reads: adopt; otherwise decline in writing at the composition site.
sk: `trimBackend` resolves the adapter through the decorator#
- **T05**: adapter `dedupIdempotencyStore` (`Seen` to `DedupSeen`, `CheckAndRecord`/`Record` to `DedupCheckAndRecord`, `true` maps to `idempotency.ErrDuplicate`), collection `command_idem`. Pin: live-engine test through `newCqrs`, restart survival.
sk: `trimBackend` resolves the adapter through the decorator#
- **T06**: `CommandIdempotency(store, 1h, extractor)` where the extractor returns a key ONLY when the command carries a client idempotency key (custom metadata), else empty string (pass-through). Reason: a fresh command id per dispatch means `cmd.ID()` default keys never fire, and a recorded failed attempt would poison the retry middleware. `DedupSweep` joins the existing dedup sweeper ticker. Pin: duplicate key answers the duplicate verdict; retry path never sees ErrDuplicate.
sk: `trimBackend` resolves the adapter through the decorator#
- **T07**: `CommandRecovery(WithLogger)` then `CommandRetry(DefaultRetryConfig)` (Transient only, `OnDeadLetter` WARN with command type and stream); final order outer to inner: recovery, retry, idempotency. Trap: `sys.Dispatch` must map `ErrDuplicate` to the existing idempotency verdict, not 502.
sk: `trimBackend` resolves the adapter through the decorator#
- **T08**: config `observability.otel.mode` = `off` (default, byte-identical) | `stdout` | `otlp` (refused at boot until Q2 adds the exporter module). Provider built in `internal/app`, `Shutdown` last in `App.Shutdown` after `Trace` drain. No-exporter mode is refused (records nothing, exports nothing). Trap: global registration vs the dashboard's own OTel usage; use `WithoutGlobalRegistration` and hand providers to the bundle explicitly.
sk: `trimBackend` resolves the adapter through the decorator#
- **T09**: `prometheus.Setup(WithRegistry(existing Gatherer), WithViews(cqrsotel.NewCQRSViews()...))`; the existing `/metrics` handler serves ONE registry. Pin: extend `TestMetrics...` leak test to assert no `extension`/path/stream label on the new series and that command-type series appear. Trap: `/metrics` fencing (loopback or vhost) must cover the merged handler; the httputil text format and promhttp cannot share one endpoint without one registry.
sk: `trimBackend` resolves the adapter through the decorator#
- **T10**: `NewOTelBundle(tracer, meter)`; `DomainConfig.Middleware` gets `bundle.Command()`; after `New`, before `Start`: `sys.Bus().Use(bundle.Event()...)`, `UsePublish(bundle.Publish()...)`. Pin: a dispatched command produces one span and one histogram observation in a test SDK.
sk: `trimBackend` resolves the adapter through the decorator#
- **T11**: `settings.observability.{otel,prometheus}` documented; NixOS module gets typed fronts with eval-time assertions (mode without enable; otlp without endpoint); README operations section. Trap: module-check stand-in options need the new keys.
sk: `trimBackend` resolves the adapter through the decorator#
- **T12**: drop F003, F004, F007 from the keep-visible prose as each goes to zero findings; EXPECTED SCOPED COUNTS re-pinned; scorecard row updated in `docs/review/libs/index.html`. Trap: embedded v4.21.0 may lag the standalone; pin both numbers.
sk: `trimBackend` resolves the adapter through the decorator#
- **T13**: measure journal growth with lifecycle events on for the smoke workload, list the new event types (declared in `Events` and `Schema`), retention and backup impact. Write the numbers into this file's errata section; GO/NO-GO is an owner call if growth exceeds the retention window.
sk: `trimBackend` resolves the adapter through the decorator#
- **T14**: `system.WithCommandLifecycle(sys.EventStore())`; `Middleware` order: lifecycle outer, retry, idempotency, lifecycle attempt; projections into the composition; DLQ projection surfaced beside the existing DLQ WARN. Trap: lifecycle events are journal events and must pass the coeffect gate.
sk: `trimBackend` resolves the adapter through the decorator#
- **T15**: `cqrs.SQLiteDeployment(dsn, opts...)` used by `newCqrs` and the five one-shot/test composers; test-only backoff stays an option. Closes TODO row F9's first half.
sk: `trimBackend` resolves the adapter through the decorator#
- **T16**: one seam suite (dial windows) rewritten as `systemscenario.System(t, ctx, domain, deploy)` Given/When/Then with `TimeAdvances` instead of sleeps; the rest stays as is until the pilot reads better.
sk: `trimBackend` resolves the adapter through the decorator#
- **T17**: run `DeriveInto` in a test against the current builder; diff the catalog; memo in this file: adopt (changes the "never journal events" ruling), scope it to a second `internal` catalog, or decline. No production change without the owner.
sk: `trimBackend` resolves the adapter through the decorator#
- **T18**: `httperr.MapError` + `ProblemDetailsErrorHandler`/`JSONErrorHandler` replace the three hand writers (`pages.go:165`, `panels.go:845`, `hooks/webhooks.go:92`); `.wp-error` element stays byte-identical for htmx `responseHandling`. Trap: the 202 lane and `.wp-error` literal pins in server_test.go:422.
sk: `trimBackend` resolves the adapter through the decorator#
- **T19**: `ProjectionStatusHandler` under `/internal/` (machine surface, loopback fence, passkey-gated like `/healthz`'s leg); `ServeAsset`/`AssetETag` replaces the hand ETag path only if `TestConditionalGETRootDocuments` stays green; health bridge `NewProbe` replaces the hand per-projection go-health checks.
sk: `trimBackend` resolves the adapter through the decorator#
- **T20**: `NewDispatchGate` in `AuditOnly` posture, `CommandMiddleware()` on `sys.CommandDispatcher()`; decisions logged. Trap: enforce mode is a later owner call.
sk: `trimBackend` resolves the adapter through the decorator#
- **T22**: `authztest.Suite` proves the four 401 writers plus the anonymous deep-link door; the hand contract test shrinks to what the suite cannot express.
sk: `trimBackend` resolves the adapter through the decorator#
- **T23**: spike: `JournalSSEStore` filtered per extension; measure replay cost on a 10k-event journal; decide. SSE is refresh hints today; replay must stay owner-scoped.
sk: `trimBackend` resolves the adapter through the decorator#
- **T24**: measure max stream length per aggregate on the smoke dataset and the prod backup (read-only); add `EveryNEvents` only where folds are the dominant read cost.
sk: `trimBackend` resolves the adapter through the decorator#
- **T25**: AGENTS.md paragraphs (new seams, one home each), CHANGELOG `[Unreleased]`, TODO harvest with pre-flight BEFORE the edit, `docs/lessons.md` (pre-flight-after-edit mistake; pinning silences F003; waiver mutes F009), README operations.
sk: `trimBackend` resolves the adapter through the decorator#
- **T26**: file, source-verified: `system` store-transform option for at-rest signing/encryption; durable dispatch facade; BuildFlow toolspec stale-suppression flag; rule-by-count pin; D005 token attachment.
sk: `trimBackend` resolves the adapter through the decorator#
- **T27**: `buildflow` (no result cache), `go test ./...` (race), `nix flake check`, smoke script, `scripts/docs-gates.sh --check`, `scripts/ci-verdict.sh <sha>` unpiped.
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
## 5. Detailed breakdown (max 12 min per step, sorted as the task table)
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
Legend: each line is one step with its minutes.
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
| Rank | Task | Steps (min each)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
sk: `trimBackend` resolves the adapter through the decorator#
| ---- | ---- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
sk: `trimBackend` resolves the adapter through the decorator#
| 1    | T02  | S1 list DomainConfig fields by reflection in a scratch test (8) · S2 extend merge for slices (10) · S3 chain Commands/Queries/Timers (10) · S4 OR flags, reject double-set singles (12) · S5 write `TestDomainMergeCarriesEveryField` (12) · S6 run cqrs + app tests (10) · S7 CHANGELOG line + commit (6)                                                                                                                                                                                                                                                                                                                                           |
sk: `trimBackend` resolves the adapter through the decorator#
| 2    | T03  | S1 read `system.Schemas()` and `SchemaEvent` signatures at the pin (10) · S2 declare threads (8 events) (12) · S3 declare dial, faxes, agentaudit (12) · S4 declare notes, reviews, contacts, enroll (12) · S5 declare pushdevices, snippets, transcripts (12) · S6 wire `Schema` through each decl and `Domain` (10) · S7 boot test: every stream type declared (12) · S8 upcaster smoke test in a scratch composition (12) · S9 journal-metadata check for fingerprints on an existing system.db copy (12) · S10 decide `StampSchemaFingerprints` and record why (6) · S11 run cqrs suite + cqrs-lint standalone (12) · S12 CHANGELOG + commit (6) |
sk: `trimBackend` resolves the adapter through the decorator#
| 3    | T05  | S1 read `idempotency.Store` and `DedupStore` interfaces (8) · S2 write adapter file `internal/app/dedup_idempotency.go` (12) · S3 unit test with a fake DedupStore (12) · S4 live-engine test via `newCqrs` (12) · S5 restart-survival test (10) · S6 commit (4)                                                                                                                                                                                                                                                                                                                                                                                     |
sk: `trimBackend` resolves the adapter through the decorator#
| 4    | T06  | S1 define the custom metadata key for client idempotency keys (10) · S2 extractor function + unit test (12) · S3 middleware wiring in `newCqrs` (10) · S4 duplicate-key test through the real dispatcher (12) · S5 fresh-command pass-through test (10) · S6 `DedupSweep` call added to `startDedupSweeper` + test (12) · S7 `ErrDuplicate` verdict mapping at the dispatch helpers (10) · S8 commit (5)                                                                                                                                                                                                                                             |
sk: `trimBackend` resolves the adapter through the decorator#
| 5    | T07  | S1 read `RetryConfig` and recovery options at the pin (8) · S2 recovery middleware wiring + panic test (12) · S3 retry config (Transient only) + dead-letter WARN closure (12) · S4 transient-retry test with a counting fake (12) · S5 rejection-not-retried test (10) · S6 order test: recovery, retry, idempotency, lifecycle slot (12) · S7 error registry regen if new codes (8) · S8 CHANGELOG + commit (6)                                                                                                                                                                                                                                    |
sk: `trimBackend` resolves the adapter through the decorator#
| 6    | T10  | S1 read `NewOTelBundle` and its slices (8) · S2 provider seam in `internal/app` (tracer, meter) (12) · S3 `DomainConfig.Middleware` + bundle.Command (10) · S4 bus `Use` and `UsePublish` before `Start` (10) · S5 sdk test: one span per dispatched command (12) · S6 sdk test: one histogram observation (12) · S7 shutdown ordering test (provider after bus) (10) · S8 commit (5)                                                                                                                                                                                                                                                                |
sk: `trimBackend` resolves the adapter through the decorator#
| 7    | T09  | S1 read `prometheus.Setup` options and the existing `/metrics` handler (10) · S2 find the single registry seam (httputil.Metrics gatherer) (12) · S3 provider with `WithRegistry` + views (12) · S4 wiring in `internal/app` (10) · S5 label assertions in the leak test (12) · S6 series-presence test after one dispatch (12) · S7 fencing check: module `metrics-fencing` case still covers the merged handler (12) · S8 README ops paragraph (5)                                                                                                                                                                                                 |
sk: `trimBackend` resolves the adapter through the decorator#
| 8    | T08  | S1 read `cqrsotel.Setup` options at the pin (10) · S2 config struct + loader + unknown-key test (12) · S3 mode validation (otlp refused with a named error code) (10) · S4 provider lifecycle in `App` (Start, Shutdown last) (12) · S5 stdout-mode boot test capturing output (12) · S6 off-mode byte-identical check (config.js, /metrics) (10) · S7 error registry regen + commit (12)                                                                                                                                                                                                                                                            |
sk: `trimBackend` resolves the adapter through the decorator#
| 9    | T01  | S1 `buildflow update` or `go get` for the four modules (10) · S2 `go mod tidy` (5) · S3 build (5) · S4 vendorHash re-pin: `nix build .#webphone.goModules --rebuild`, read `got`, apply (12) · S5 commit + push in one call with the bump message (8) · S6 CI verdict poll with `scripts/ci-verdict.sh` (5)                                                                                                                                                                                                                                                                                                                                          |
sk: `trimBackend` resolves the adapter through the decorator#
| 10   | T11  | S1 list new config keys (5) · S2 document in README config table (10) · S3 NixOS typed front for `observability.otel` (12) · S4 NixOS typed front for `observability.prometheus` (12) · S5 eval-time assertions + module-check cases (12) · S6 run `nix build .#checks.x86_64-linux.webphone-module` (10)                                                                                                                                                                                                                                                                                                                                            |
sk: `trimBackend` resolves the adapter through the decorator#
| 11   | T12  | S1 run standalone + HEAD cqrs-lint (8) · S2 run BuildFlow embedded step (8) · S3 edit keep-visible prose and EXPECTED SCOPED COUNTS (10) · S4 scorecard JSON and `docs/review/libs/index.html` row (10)                                                                                                                                                                                                                                                                                                                                                                                                                                              |
sk: `trimBackend` resolves the adapter through the decorator#
| 12   | T15  | S1 list the six literals (5) · S2 write `SQLiteDeployment` helper (10) · S3 switch `newCqrs` (8) · S4 switch the five composers (12) · S5 run cqrs + fax + app suites (12) · S6 strike the F9 first half in TODO (pre-flight first) (8)                                                                                                                                                                                                                                                                                                                                                                                                              |
sk: `trimBackend` resolves the adapter through the decorator#
| 13   | T16  | S1 read `systemscenario` API and recipe 2.43 (12) · S2 add the test-only module (tidy, vendorHash, one command) (12) · S3 pick the dial suite and list its cases (8) · S4 write Given/When/Then for the first three cases (12) · S5 replace sleeps with `TimeAdvances` (12) · S6 run and compare coverage (10) · S7 record the verdict in TODO row (8)                                                                                                                                                                                                                                                                                               |
sk: `trimBackend` resolves the adapter through the decorator#
| 14   | T13  | S1 wire lifecycle in a scratch composition (12) · S2 smoke workload, count lifecycle events (12) · S3 size per event and per day estimate (10) · S4 list new event types and coeffect impact (8)                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
sk: `trimBackend` resolves the adapter through the decorator#
| 15   | T14  | S1 `WithCommandLifecycle` in `newCqrs` (10) · S2 middleware order (12) · S3 projections into the composition (12) · S4 declare lifecycle events (Events + Schema) (10) · S5 DLQ surface beside the WARN (12) · S6 tests: received/completed/failed/retried (12) · S7 retention check for lifecycle streams (10) · S8 CHANGELOG + commit (10)                                                                                                                                                                                                                                                                                                         |
sk: `trimBackend` resolves the adapter through the decorator#
| 16   | T18  | S1 read `httperr` handlers at the pin (10) · S2 map the three sites' current outputs byte-for-byte into golden tests (12) · S3 swap `pages.go:165` (10) · S4 swap `panels.go:845` (12) · S5 swap `hooks/webhooks.go:92` (10) · S6 run server suite incl. `server_test.go:422` pin (10)                                                                                                                                                                                                                                                                                                                                                               |
sk: `trimBackend` resolves the adapter through the decorator#
| 17   | T20  | S1 read `NewDispatchGate` and `AuditOnly` (10) · S2 declare the command postures (12) · S3 install on system's dispatcher after `New` (10) · S4 decision-log test (8)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
sk: `trimBackend` resolves the adapter through the decorator#
| 18   | T22  | S1 read `authztest.Suite` (10) · S2 list the four writers + anonymous door cases (8) · S3 write the suite (12) · S4 shrink the hand contract test (10) · S5 run (10)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
sk: `trimBackend` resolves the adapter through the decorator#
| 19   | T04  | S1 set `decls.TypeDecoder()` in one test composition (10) · S2 run the cqrs suite (12) · S3 compare read bytes on a fixture journal (12) · S4 adopt or write the decline (6)                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
sk: `trimBackend` resolves the adapter through the decorator#
| 20   | T17  | S1 `DeriveInto` in a test builder (12) · S2 diff against `BuildCatalog` output (10) · S3 write the memo with three options (12)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
sk: `trimBackend` resolves the adapter through the decorator#
| 21   | T19  | S1 `ProjectionStatusHandler` under `/internal/` + fence test (12) · S2 `ServeAsset` evaluation against the go-etag pins (12) · S3 health bridge `NewProbe` swap (12) · S4 run health tests (10) · S5 CHANGELOG (5)                                                                                                                                                                                                                                                                                                                                                                                                                                   |
sk: `trimBackend` resolves the adapter through the decorator#
| 22   | T24  | S1 measure stream lengths on smoke data (10) · S2 measure on the prod backup copy, read-only (12) · S3 add strategies where justified (12) · S4 tests (10)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
sk: `trimBackend` resolves the adapter through the decorator#
| 23   | T25  | S1 AGENTS paragraphs (12) · S2 CHANGELOG (8) · S3 TODO pre-flight on a pristine worktree, then rows (12) · S4 lessons entries (12) · S5 README ops (10) · S6 `dprint check` on every md (6)                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
sk: `trimBackend` resolves the adapter through the decorator#
| 24   | T23  | S1 read `JournalSSEStore` and filters (10) · S2 spike per-extension replay in a test (12) · S3 cost measurement on a 10k journal (12) · S4 decision note (8)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
sk: `trimBackend` resolves the adapter through the decorator#
| 25   | T26  | S1 verify the `system` gap in source, draft the at-rest option ask (12) · S2 verify the durable-dispatch gap, draft (10) · S3 BuildFlow toolspec flag ask (10) · S4 rule-by-count pin ask (8) · S5 D005 reminder on the existing draft (5) · S6 file with `gh`, links recorded here (12)                                                                                                                                                                                                                                                                                                                                                             |
sk: `trimBackend` resolves the adapter through the decorator#
| 26   | T27  | S1 buildflow no cache (12) · S2 `go test -race ./...` (12) · S3 `nix flake check` (12) · S4 smoke script on a fresh binary (12) · S5 `scripts/docs-gates.sh --check` (10) · S6 `scripts/ci-verdict.sh <sha>` unpiped (5)                                                                                                                                                                                                                                                                                                                                                                                                                             |
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
Fine steps: 158 steps, about 24.5 hours, same order as the task table.
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
## 6. Owner questions that gate parts of this plan
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
1. OTLP: is there an exporter endpoint (then T08 grows by the `otel/otlp` module in T01), or is `stdout` the mode for now?
sk: `trimBackend` resolves the adapter through the decorator#
2. Catalog: may `systemcatalog` derivation add the 30 journal events to a second, internal catalog (T17), or does the "never journal events" ruling stand as is?
sk: `trimBackend` resolves the adapter through the decorator#
3. App pipeline: migrate the 11 session-gated JSON surfaces onto `cqrshtmx.App.Command/Query` (large, touches the `auth:` convention), or keep hand-rolled handlers and adopt only the building blocks in T18 to T23?
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
## 7. Errata
sk: `trimBackend` resolves the adapter through the decorator#

sk: `trimBackend` resolves the adapter through the decorator#
- 2026-12-02 05-37 status report, section f item 4 ("single event-name home"): withdrawn. Event names are already derived from the Go type on both sides.
sk: `trimBackend` resolves the adapter through the decorator#
- 2026-12-02 05-37 status report, section c items 5 and 7: derived catalog is owner-gated (ruling conflict), not a plain task.
sk: `trimBackend` resolves the adapter through the decorator#
- Signing and encryption move from "adoption tasks" to "upstream asks" (no `system` option at v4.19.0).
sk: `trimBackend` resolves the adapter through the decorator#
- 2026-12-02 leverage train, task verdicts (evidence in tree; owner calls marked):
sk: `trimBackend` resolves the adapter through the decorator#
  - **T03 deviation stands**: schemas are declared and VALIDATED at every composition, not armed. `System.trimBackend` asserts `*EventAdapter`; `applySchemaDeclaration` swaps `sys.eventStore` for `event.DecorateStore`'s wrapper, so every `TrimStream` (the GDPR arm) answers `ErrTrimUnavailable`. Filed as go-cqrs-lite#170 (draft: docs/drafts/cqrs-lite-asks/); ask: `trimBackend` resolves the adapter through the decorator (an `Unwrap()` walk, or the System keeps the inner adapter beside the decorated store).
sk: `trimBackend` resolves the adapter through the decorator#
  - **T04 DECLINED** (`internal/cqrs/domain.go` carries the reason): `SchemaDeclarations.TypeDecoder()` hands every fold an `EventWithID[T]`; this repo's folds take the raw payload type, and the pilot poisoned every projection collection at boot. Reopen only with a decoder option that yields the bare payload.
sk: `trimBackend` resolves the adapter through the decorator#
  - **T13 measured** (`TestCommandLifecycleSpikeMeasuresJournalGrowth`): 10 commands → 30 journal events, 11 streams, 2 650 payload bytes. Per command the recorder adds exactly 2 events (`command.received`, `command.completed`) on ONE new stream (`CommandLifecycle/<cmd-id>`), about 265 bytes, and no measurable wall time (254 ms/command with vs 255 ms without — that figure is the pre-existing D7 visibility budget expiring under rapid saves, lifecycle or not). Growth is per COMMAND, outside every aggregate's retention trim, and rides every backup. New event types to declare for `Events` + `Schema`: `command.received`, `command.failed`, `command.rejected`, `command.retried`, `command.dead-lettered`, `command.completed`. **GO/NO-GO is the owner's call** (T14 stays unstarted): at the smoke workload this is a few hundred bytes per write; a retention trim for `CommandLifecycle/*` streams would have to ship in the same train.
sk: `trimBackend` resolves the adapter through the decorator#
  - **T18 DECLINED**: `httperr` writes plain text, JSON or problem+json; the three hand writers emit the `.wp-error` element that htmx's `responseHandling` selects (pinned at `server_test.go` and two literal class pins). No byte-compatible replacement exists at cqrs-htmx v4.19.0.
sk: `trimBackend` resolves the adapter through the decorator#
  - **T19 DECLINED**: `ProjectionStatusHandler` wants a `ProjectionStatusProvider` (usermgmt-shaped entries) that `system.System` does not implement; `ServeAsset`/`AssetETag` replace the RFC weak-compare `go-etag` mount with an FNV strong tag (a downgrade, and `TestConditionalGETRootDocuments` would red); the health bridge lives in the unpinned `cqrs-htmx/health` module. Reopen on a `system.System` → provider adapter upstream.
sk: `trimBackend` resolves the adapter through the decorator#
  - **T20 NOT STARTED (owner call)**: `DispatchGate` needs a `PermissionChecker` and a posture declaration per command type; webphone has no permission model (ownership is the per-extension scope), so an audit-only gate over an allow-all checker logs nothing true.
sk: `trimBackend` resolves the adapter through the decorator#
  - **T22 NOT STARTED**: `authztest.Suite` needs a posture per route; the mux declares none. It becomes cheap only after a route-posture registry exists.
sk: `trimBackend` resolves the adapter through the decorator#
  - **T23 DECLINED**: `JournalSSEStore` replays the shared journal with no owner filter; SSE here is refresh hints and every replay must stay owner-scoped.
sk: `trimBackend` resolves the adapter through the decorator#
  - **T16, T17 NOT STARTED**: each adds a test-only module (`systemscenario`, `systemcatalog`); T17 is owner-gated (question 2).
sk: `trimBackend` resolves the adapter through the decorator#
