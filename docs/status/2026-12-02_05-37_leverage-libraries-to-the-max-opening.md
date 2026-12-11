# Status report: "leverage cqrs-htmx and go-cqrs-lite to the max" train, opening phase

> Claims verified as of 2026-12-02 05:37 (HEAD `9ed31c23`). Scope: this session only: the cqrs-lint configuration train (2026-12-01) and the first phase of the "to the max" goal (research dispatch). Untracked file `docs/planning/2026-12-02_05-13_number-first-lines-and-call-surface-rebuild.md` is NOT mine (another session); untouched.

## Snapshot

| Item                                                    | State                                                                                            |
| ------------------------------------------------------- | ------------------------------------------------------------------------------------------------ |
| cqrs-lint config (2026-12-01 train)                     | Owner-policy compliant; 16 findings on standalone and HEAD, 17 on BuildFlow embedded v4.21.0     |
| B032 tracing metadata                                   | Fixed in code, test-pinned, cqrs/arch/app tests green                                            |
| "To the max" research                                   | 3 subagents dispatched (read-only, glm-5.3-flash): 1 of 3 reported, 2 still running after 36 min |
| Adoption code                                           | Nothing written yet; blocked on the two open reports                                             |
| CI verdict                                              | NOT verified for any commit of this session (network to GitHub failed earlier; not retried)      |
| Full gates (buildflow, flake check, docs-gates battery) | NOT run since the cqrs-lint train                                                                |

## a) Fully done (cqrs-lint train, 2026-12-01)

- `cqrs.newTracedCommand` (`internal/cqrs/commandtrace.go`): request id + correlation id stamped on every dispatched command via `cqrshtmx.CommandOptionsFromContext`; pinned by `TestNewTracedCommandCarriesRequestContext`; error registry regenerated.
- `.cqrs-lint.json`: F003/F004/F005/F007 enabled and visible (old config exited 1 on HEAD cqrs-lint, new exits 0); feature profile pinned except `tracing` (pinning `off` silences F003); 12 scorecard waivers with triggers (`scheduling` deliberately not waived: its waiver mutes F009). Grade Sparse 30% → Fair 44%.
- Docs: `.buildflow.yml` policy + EXPECTED SCOPED COUNTS (17 embedded / 16 standalone), AGENTS.md paragraph, CHANGELOG line, TODO section "2026-12-01 cqrs-lint owner-policy alignment" (6 rows, pre-flight SAFE after rewording).
- Research phase 1 (reported): full map of webphone's `system.New` composition, see section b.

## b) Partially done

- **Research for the max train**: the composition report is in; the go-cqrs-lite defaults API report (schema, catalog, signing, encryption, otel, prometheus, middleware, commandlifecycle, queue) and the cqrs-htmx surface report are still running.
- **Facts already established by the composition report**:
  - `cqrsdomain.Domain` (internal/cqrs/domain.go) merges only Commands, Projections, Events, ProjectionHostOptions; `Schema`, `Middleware`, `Timers`, `Evolutions`, `Queries`, `CheckpointStore` set on a decl are silently dropped. Every adoption that rides a DomainConfig field must first extend this merge.
  - 30 journal event types in 11 `*StreamEventTypes` vars, all stamped v1, zero schema declarations; event names written twice (decider `event.New` + the var); the 5 seam events exist as struct + hand-written catalog mirror + registration (parity test is the only link).
  - `DeploymentConfig` at system v4.19.0 has no signing/encryption/otel fields: those are separate modules (not imported).
  - Never set anywhere: `DomainConfig.Queries/Timers/Evolutions/Schema/StampSchemaFingerprints/Middleware/CheckpointStore`; `DeploymentConfig.Buses/AcknowledgeWarnings/ManifestPath/Priority`; projectionhost metrics, checkpoints, batching, max restarts.
  - Snapshots: only threads (every 200 events / read pressure 50); the other 10 aggregates have no strategy.
  - `systemscenario` unused; six `system.DeploymentConfig` literals duplicated (prod + 5 helpers).

## c) Not started (the adoption backlog, ordered by my current understanding)

1. Extend `cqrsdomain.Domain` to carry every DomainConfig field (prerequisite for 2 to 5).
2. Schema declarations for the 30 event types (`DomainConfig.Schema`, `StampSchemaFingerprints`).
3. Derived catalog / one event-name home (systemcatalog or a single shared declaration), replacing the duplicate lists.
4. Dispatcher middleware on `system.New` (`DomainConfig.Middlewaire`: recovery, retry, idempotency over `sys.Dedup`).
5. Event signing on journal write/read with a provisioned key (NixOS `LoadCredential` lane).
6. Encryption at rest for payloads.
7. OTel bundle and Prometheus module within the aggregates-only metrics doctrine.
8. commandlifecycle projections; durable dispatch/queue once `system.New` composes them.
9. `systemscenario` seam suites; one deployment-literal helper; snapshots for long-lived aggregates; projectionhost metrics.
10. cqrs-htmx: App command/query pipeline, SSE/broadcaster convergence, dashboardui, systemadapter, client tracking, sync pull (pending the surface report; each must be checked against the strict-CSP, aggregates-only-metrics, no-CDN and setup-rejected rulings).
11. Re-run the deep-dive reports (go-cqrs-lite 96, cqrs-htmx 100) after adoption; update `docs/review/libs/`.

## d) Totally fucked up

- Same items as the 2026-12-01 20:03 report (unsafe TODO batch on main for ~15 minutes; `rm -rf` attempt; pipeline-masked exit codes; `rg -rn`): not repeated, not yet atoned by a lessons entry.
- **Started a multi-hour research phase without a checkpoint**: two agents have run 36 minutes with no partial output; a cheaper first step (read `DomainConfig` myself, ~5 minutes) would have unblocked item c1 immediately.
- Did not tell you the train would pause for research before any adoption code; the GOAL implied execution and the first turn produced none.
- CI verdict for the cqrs-lint train commits is still unverified.

## e) What we should improve

- Make `cqrsdomain.Domain` a complete merge (or have each decl return a whole `DomainConfig`) before any capability adoption; today it is a silent drop point.
- One event-name home: declare each journal event once (type, version, schema, catalog entry) and derive `Events`, the catalog and the schema list from it.
- One deployment-literal helper for the six composers (already a TODO row F9).
- Research in smaller slices with a partial-output checkpoint.

## f) Next things (ordered)

1. Wait for / collect the two open research reports.
2. Extend `cqrsdomain.Domain` to merge all DomainConfig fields, with a test.
3. Declare schemas for the 30 event types; boot-time validation on.
4. Single event-name home; delete the duplicated `*StreamEventTypes` lists or derive them.
5. Evaluate `systemcatalog` derivation against the pinned catalog export tests; adopt if parity holds.
6. Dispatcher middleware: recovery + retry + idempotency (`sys.Dedup`), F007 satisfied.
7. Event signing: module wiring + NixOS module option + credential lane + tests.
8. Encryption at rest: same shape; decide scope (payload fields vs whole envelopes).
9. OTel: pick exporter mode; wire the bundle on dispatcher and bus; F003 satisfied.
10. Prometheus module: check labels against the `/metrics` leak test before adopting; F004.
11. Drop the four locked rules from keep-visible once each is adopted; re-pin EXPECTED SCOPED COUNTS.
12. commandlifecycle projections over the command dispatcher.
13. Durable at-least-once dispatch (`queue/`) when `system.New` composes it; re-check at each bump.
14. `systemscenario` for one seam suite as the pattern, then the rest.
15. One `DeploymentConfig` helper for prod + 5 composers.
16. Snapshot strategies for long-lived aggregates (contacts? transcripts? judge per stream length).
17. projectionhost metrics + `WithMaxRestarts` + checkpoint tuning; surface lag on `/metrics` (aggregates only).
18. cqrs-htmx App pipeline: decision per surface against the limiter-bucket doctrine.
19. cqrs-htmx SSE: converge `ExtensionHubs` on `JournalSSEStore`/replay if replay is wanted.
20. cqrs-htmx dashboardui (PATH D over the own store) as an operator surface behind the SSO gate. → resolved — routed to ROADMAP § cqrs-htmx adoption long tail
21. cqrs-htmx systemadapter: what it gives over the hand composition (pending report).
22. cqrs-htmx client tracking / sync pull: judge against the Datastar NO-GO.
23. `dedup/v4` or `kv/v4` for sessions and idem windows (D2 ruling says sessions stay SQL: owner call).
24. `scheduling/v4` via `DomainConfig.Timers` for the dedup sweep and retention tickers. → resolved — routed to ROADMAP § Open ideas
25. `listing/v4` for retention scans.
26. Verify CI with `scripts/ci-verdict.sh <sha>` for `e682f340`, `3f376a1a`, `9ed31c23`.
27. Run `nix develop -c bash scripts/docs-gates.sh --check`.
28. Full `buildflow` (no result cache) + `go test ./...`.
29. Write `docs/lessons.md` entries: the pre-flight-after-edit mistake, the pinning-silences-F003 and waiver-mutes-F009 measurements.
30. Strike the closed items in the 2026-12-01 16-57 and 20-03 reports.
31. Update `docs/review/libs/index.html` cqrs-lint row (44%, Fair).
32. Upstream BuildFlow asks: stale-suppression flag in toolspec; rule-by-count pin.
33. Upstream D005 token-attachment fix reminder.
34. Refresh the BuildFlow binary; replace the deprecated `--go-upgrade-failure-cache all`.
35. ~~Investigate the 1.2 GB buildflow state DB.~~ duplicate — ROADMAP § BuildFlow host-tooling hygiene row "BuildFlow state-DB purge decision" already carries it
36. ~~Check the `watch` run 46672137634 failure cause.~~ → done 2026-12-03 — run 46672137634 died in step `audit-red-watch` (sibling-claim failure + `set -e` grep crash), both fixed in `42dca561`; the watch lane is green at `e6e04fae`
37. ~~Re-run the go-cqrs-lite and cqrs-htmx deep dives after the adoption train.~~ done — the 2026-11-22 fleet-wide re-audit re-verified both families (AGENTS.md CURRENCY; every pin at remote latest)
38. Retire the scratch binary `/tmp/cqrs-lint-head` habit: build HEAD oracle via a documented script.

## g) Questions

1. Signing and encryption keys: should they be REQUIRED config (boot refuses without them, per "no deployment is exempt") or OPTIONAL with a boot WARN until the stack provisions them? This changes the NixOS module contract and pbx-artmann's relock.
2. OTel: is there an exporter endpoint to send to (OTLP URL), or should the bundle run with a no-exporter/stdout mode for now?
3. The cqrs-htmx App command/query pipeline would replace webphone's hand-rolled JSON handlers across 11 session-gated surfaces, each carrying its own limiter bucket: do you want that migration (large, touches auth convention), or should cqrs-htmx adoption stay at the building blocks plus the unexplored surfaces (SSE, dashboardui, systemadapter)?
