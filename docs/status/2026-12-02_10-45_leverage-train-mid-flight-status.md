# Status: the leverage-cqrs-htmx/go-cqrs-lite train, mid-flight (T01 to T08)

> Snapshot-rot header: claims verified as of 2026-12-02 10:45 (push and CI
> statements rot fastest; timestamp the claims, do not present them as timeless).
> Plan of record:
> [docs/planning/2026-12-02_06-25_SUPERB-leverage-cqrs-htmx-go-cqrs-lite-to-the-max.md](../planning/2026-12-02_06-25_SUPERB-leverage-cqrs-htmx-go-cqrs-lite-to-the-max.md).
> Execution was authorized 2026-12-02 ("get it all done"), then halted for
> this report at the owner's request. Session started at HEAD `1bd382d9`
> (pushed); local HEAD at report time `c31c7ae1` (0 unpushed commits).

## 0. Read this first (open risks on main)

1. **HEAD's CI verdict is UNVERIFIED.** The last read was for `e5b9ea16`
   and said `pending` (`scripts/ci-verdict.sh`, rc 2). `c31c7ae1` was pushed
   by the daemon and never read.
2. **The error-code registry is probably stale at HEAD.** The resilience
   chain added `cqrs.dispatch_middleware` (committed in `c31c7ae1`), and the
   uncommitted observability seam adds seven more
   (`cqrs.otel_setup`, `cqrs.prometheus_setup`, `cqrs.otel_bundle`,
   `cqrs.otel_bus`, `cqrs.metrics_gather`, `cqrs.metrics_encode`,
   `config.observability.otel.mode`). The registry regen
   (`go test ./internal/arch -run TestErrorCodeRegistryIsFresh -update`)
   was NOT run, so `TestErrorCodeRegistryIsFresh` is the red-main class
   (AGENTS.md: the 2026-10-24 incident, ~2.5 h red). Next action, first thing.
3. **Uncommitted go.mod/go.sum in the tree** (prometheus client_golang +
   common promoted to direct by the seam's imports). The vendorHash was NOT
   re-pinned for that delta. Committing it without the re-pin is the
   hash-mismatch red-main class; do not let the daemon carry it bare.
4. **The daemon swept in-flight work into `chore:` commits** (`c31c7ae1`,
   22 files; `92321b84`, 13 files). The narrative commit messages for T03,
   T05 to T07, T08-config and T15 are lost; CHANGELOG/AGENTS carry only the
   T01 to T03 entry.

## a) Fully done (committed, tests green, pushed)

| Task | What landed                                                                                                                                                                                                                                                                                                                                                                                                             | Verification                                                                                                                                                                                                   |
| ---- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| T02  | `cqrs.Domain` merges every `DomainConfig` field: `Commands`/`Queries`/`Timers` chain in order, the seven slice fields concatenate, the two flags OR, and a single-owner field (`ProjectionDecoder`, `ProjectionTypeDecoder`, `ProjectionEventDecoder`, `CheckpointStore`) set twice panics at composition                                                                                                               | `TestDomainMergeCarriesEveryField` (reflection over the struct: an unset field fails, so a new library field is caught), `TestDomainMergeRejectsDoubleSetSingles`                                              |
| T03  | All 30 journal event types in the 11 aggregates declare their payload contract (`internal/cqrs/schemas.go`, `journalSchemaVersion` = 1, wire name derived from the Go type via `schemaType[T]`); `Domain()` validates every declaration with the library's own `schema.Declare`                                                                                                                                         | `TestJournalSchemasDeclareEveryStreamEventType` (vocabulary to declaration, 1:1), `TestJournalSchemaUpcastsOlderPayloads` (a stored v1 payload reads back renamed), `TestDomainValidatesSchemasBeforeClearing` |
| T01  | Dependency train: `prometheus/v4 v4.3.5` + `systemscenario/v4 v4.3.1` direct; the 2026-11-24 pin batch (system v4.19.1, otel v4.5.5, commandlifecycle v4.3.2, schema v4.7.2, metaengine v4.26.1, sqliteengine v4.9.2, event v4.15.3, command v4.14.2, id v4.7.6, projectionhost v4.7.2, projectionadapter v4.6.3); vendorHash re-pinned at `nix/packages.nix` webphone block (`sha256-fPtbZz64…`); pushed as `e5b9ea16` | Full `go test ./...` green on that tree; `nix build .#webphone.goModules` and `.#templ` rc 0. CI verdict not read                                                                                              |
| T15  | `cqrs.SQLiteDeployment(dsn)` is the ONE boot recipe (13 literals replaced: app composer, five cqrs helpers, the fax teststore, the cqrs test composers); `cqrs.FullDomain()` is the production 11-decl list `app.NewCqrs` reads                                                                                                                                                                                         | `internal/app`, `internal/cqrs`, `internal/fax`, `internal/retention` green after the swap                                                                                                                     |

### Deviation from the plan, with the reason (T03)

The plan armed `DomainConfig.Schema` on `system.New` and stamped
fingerprints in production. **That broke journal trimming**: at system
v4.19 a declared Schema wraps the event store in `event.decoratedStore`,
and `System.trimBackend` accepts only the raw `*EventAdapter`, so
`TrimStream` answered `ErrTrimUnavailable` and four tests went red
(`TestFaxSweepDeletesJournalViewsAndPaths`,
`TestThreadDeleteRemovesRowsAndJournal`, `TestThreadSweepDeletesJournalViewsAndBlobs`,
`TestSweepOnceExpiresOldTenantsAndUnlinksTheirBlobs`). The GDPR erasure arm
wins. Resolved state: declarations are the truth and are VALIDATED at every
composition; they are deliberately NOT armed (upcasting and fingerprint
stamping wait on the upstream trim fix; upstream HEAD `d39bb38e5` still has
the gap in `system/v4/trim.go:28`). Rule E021 is therefore only half served
at this repo until that lands: this belongs in T26 as the first upstream ask.

## b) Partially done

| Task         | State                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | Missing                                                                                                                                                                                                                                                                                                                   |
| ------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| T05 to T07   | `internal/app/dispatchresilience.go` + tests are committed (in the daemon commit): the engine CAS window adapted to the middleware `Store` contract (collection `command_idem`), keyed command idempotency over a client-key metadata field (`WithClientIdempotencyKey`, pass-through without a key), recovery, Transient-only retry with a dead-letter WARN; chain order recovery, retry, idempotency; `hardenDispatch` installed in `newCqrs`; `sweepOnce` reclaims both dedup collections. Five tests green (panic recovered, transient retried, rejection not retried, replay answers `ErrDuplicate`, survives restart) | Registry regen (risk 0.2); CHANGELOG line; AGENTS paragraph; a PRODUCER of the key (no handler sets one yet, so the lane is armed and invisible); `ErrDuplicate` to the `duplicate:true` verdict mapping in the three dispatch helpers                                                                                    |
| T08 (config) | `observability.otel.mode` (`off`/`stdout`, anything else refuses the boot as `config.observability.otel.mode`) and `observability.prometheus.enable`; README Configuration rows (dprint-clean); `internal/config/observability_test.go` green; committed by the daemon                                                                                                                                                                                                                                                                                                                                                      | Registry regen; NixOS typed fronts (that is T11)                                                                                                                                                                                                                                                                          |
| T08 to T10   | `internal/app/observability.go` drafted: `WithoutGlobalRegistration` provider, stdout exporter when tracing is on, a private `prometheus.Registry` fed by `cqrsprom.Setup(WithRegistry, WithViews(NewCQRSViews()))`, `middleware.NewOTelBundle`, `install(sys)` (command middleware outermost, bus `Use` + `UsePublish`), `WritePrometheus` through `expfmt` (kind/type/status labels only), shutdown metrics then traces. **UNCOMMITTED, UNWIRED, compile result unconfirmed** (the build moved to background and its tail showed only module downloads)                                                                   | Wire into `newCqrs` + `CqrsService.Shutdown`; a `server.Deps` exposition field + `platform.Hub.Metrics` append + the `app.go` literal (wiring-parity test); tests (span + histogram observation, label leak pin, off-mode byte parity); registry regen; go.mod tidy + vendorHash re-pin in one command; T11 config fronts |

## c) Not started

T04 (type decoder evaluation), T09 wiring proper (see b), T12 (cqrs-lint
re-pin; the keep-visible counts have NOT been re-measured after F003/F004/F007
work), T13/T14 (command lifecycle), T16 (`systemscenario` pilot; the module is
direct already), T17 (derived catalog memo), T18 (`httperr`), T19 (projection
status route), T20 (`DispatchGate`), T22 (`authztest`), T23 (SSE replay
spike), T24 (snapshots), T25 (docs and memory), T26 (upstream asks; now with
the schema-vs-trim ask added), T27 (full verification battery). The TODO_LIST
F9 row is not struck; `docs/status/INDEX.md` not regenerated for this report.

## d) What went wrong

1. **I shipped the trim regression to a daemon commit.** After arming
   `Schema` I ran four hand-picked tests, not the suite; the daemon committed
   `92321b84` minutes later. The full suite (run for T01) caught it ~40 min
   later. It never reached `origin` (the daemon's push leg was stalled and my
   first push was the fixed tree), but main was red locally and the lesson is
   the AGENTS one: full suite before the daemon can sweep. Rule for the rest
   of the train: the suite runs in the SAME call as the last edit of a task.
2. **I edited the wrong vendorHash line twice.** `nix/packages.nix:41` is
   the templ compiler's pin, `:190` is webphone's. I assumed "first
   vendorHash = webphone" and overwrote templ's pin; restored by hand. Locate
   a pin by its derivation name, never by line number.
3. **The documented re-pin recipe fails in the blank state.** With
   `vendorHash = ""` the store substitutes `sha256-AAAA…` and
   `nix build .#webphone.goModules --rebuild` refuses ("not previously
   built"); the plain `nix build .#webphone.goModules` is what prints
   `got:`. AGENTS.md's recipe should say so (T25).
4. **A 4-minute blank-hash window existed** while I read the error. Nothing
   swept it; luck, not process.
5. **`nix fmt` reformatted four files I did not own** (the other session's
   call-surface rebuild: `app.css`, `callui.js`, `mic.js`, `phone_templ.go`).
   I tried to `git restore` them believing they were my formatter output; the
   destructive-command hook blocked it and they were the other session's
   in-flight edits. Correct posture would have been `git diff` before any
   restore; do not run repo-wide `nix fmt` while another session is mid-edit
   (format only my paths).
6. **Wrote then deleted code in the same minute** (`WithSchema`), and fixed
   a test one compiler error at a time (four round trips on `domain_test.go`
   where reading the function once would have shown all of them).
7. **Narrative commits lost to the daemon twice** because I staged after a
   test wait instead of in the same call as the last edit.
8. Subagent research (two `zai/glm-5.3-flash` read-only agents: middleware
   API, observability API) worked well and was cheap; the middleware facts
   matched the source when I used them.

## e) What we should improve (the system, not just this train)

- **Upstream**: `system.trimBackend` must resolve through the schema
  decorator (keep the raw adapter reference on `System`). One small change
  upstream unblocks arming 30 declarations + fingerprint stamping here.
- **A boot-level contract test that trims through every composer shape**:
  the regression was only visible because retention tests exist; a direct
  `TestEveryComposerCanTrim` (boot via `Domain`, call `TrimStream`) would
  name the cause in the failure.
- **`cqrs-lint`/gate**: run `TestErrorCodeRegistryIsFresh` as part of the
  per-task verification, not at train end; it is the single most frequent
  red-main class in AGENTS and I walked into it again.
- **A one-command `scripts/repin-vendorhash.sh`** that finds the webphone
  block by derivation name, blanks, builds plain, reads `got:`, applies, all
  in one process (the blank-hash window rule deserves a script, not a
  recipe).
- **Daemon sweeps of in-flight work**: consider staging my files with
  `git add` + a WIP commit at each step boundary, or accepting that narrative
  messages must be re-created via `git commit --amend`-free notes.
- **The idempotency lane needs its first producer** (the `POST /api/calls`
  summary/review lane already has `CallsIdem`; threading the client key from
  the `Idempotency-Key` request header through `newTracedCommand` would make
  the lane real and retire one in-memory dedup).

## f) Next items (ranked)

1. Registry regen + full suite + commit (risk 0.2).
2. Read `scripts/ci-verdict.sh c31c7ae1`; if red, fix forward.
3. Finish T08 to T10: wire the seam (`newCqrs`, `Shutdown`, `Deps`, hub,
   `app.go`), tests, tidy, vendorHash re-pin in one command, CHANGELOG.
4. T11: NixOS typed fronts for `observability.otel.mode` and
   `observability.prometheus.enable` with eval-time assertions; module-check
   stand-ins.
5. T12: re-measure cqrs-lint (standalone + HEAD + embedded), drop satisfied
   rules from keep-visible, re-pin both counts.
6. CHANGELOG + AGENTS paragraphs for T05 to T07 and T15 (one home each:
   resilience chain, boot recipe).
7. Strike TODO F9 first half (pre-flight on a pristine worktree first).
8. T26: file upstream (source-verified): schema-vs-trim, durable dispatch
   facade, at-rest signing/encryption option, BuildFlow toolspec
   stale-suppression flag, D005 token attachment.
9. ErrDuplicate to the existing `duplicate:true` verdict in the three
   dispatch helpers; first key producer on the calls lane.
10. T04: `decls.TypeDecoder()` in one test composition; adopt or written
    decline (now cheap: declarations exist).
11. T13 lifecycle spike with numbers (journal growth, retention, backup).
12. T16 `systemscenario` pilot on the dial-windows suite.
13. T17 derived catalog decision memo (owner ruling needed).
14. T18 `httperr` mapping at the three hand writers, `.wp-error`
    byte-identical.
15. T19 `ProjectionStatusHandler` under `/internal/` + fence test.
16. T20 `DispatchGate` audit-only on system's dispatcher.
17. T22 `authztest` suite for the four 401 writers.
18. T23 SSE replay spike (owner-scoped `JournalSSEStore`).
19. T24 measure max stream length (smoke + prod backup, read-only).
20. T25 docs: AGENTS, lessons (the four mistakes in d), README ops
    paragraph for `/metrics` CQRS families.
21. T27 full battery: buildflow no-cache, `go test -race ./...`,
    `nix flake check`, smoke, `docs-gates.sh --check`, ci-verdict.
22. Regenerate `docs/status/INDEX.md` (`python3 scripts/status-index.py`).
23. Record the recipe erratum for the vendorHash blank state in AGENTS.
24. Add `TestEveryComposerCanTrim`. → resolved — routed to TODO_LIST § 2026-12-05 docs-health v11 residue
25. Write `scripts/repin-vendorhash.sh` with a self-test.
26. Re-run `scripts/audit-verify.sh` after the pin batch moved (report
    claims cite versions).

## g) Questions I cannot answer myself

1. **Schema versus trimming (T03/T26):** may I draft the upstream
   `system.trimBackend` fix myself in `go-cqrs-lite` (the repo currently
   carries another session's in-flight edits), or do you want it filed as an
   issue only and arming stays off until you ship it?
2. **Idempotency producer (T06):** the keyed lane is armed with no producer.
   Is the `Idempotency-Key` request header on the `POST /api/calls/*` lanes
   (replacing the in-memory `CallsIdem` there) the producer you want, or
   should the lane stay armed-but-unused until a client sends keys?
3. The plan's three standing owner questions remain open and gate T08 (OTLP
   endpoint or stdout for now), T17 (derived catalog: second internal catalog
   or "never journal events" stands) and the App pipeline migration
   (T18 to T23 only, or the full 11-surface migration).

Claims verified as of 10:45: tree state, test greens and the module versions
above. CI state for `c31c7ae1`: not read.
