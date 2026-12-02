# Status — samber/do v2 + health-check architecture review, mid-flight (snapshot 2026-12-02 16:53)

> Claims verified as of 16:53 local (CET). HEAD `5cbb004e` ("Wire the CQRS
> tracing and metrics seam into /metrics"). The tree is DIRTY with FOREIGN
> in-flight edits from two other sessions (`go.mod`, `go.sum`,
> `internal/server/server.go`, untracked `internal/server/routetable.go` +
> `internal/server/endpoints_test.go` + `internal/server/platform/endpoints.go`,
> `package/nixos-module.nix`, `package/observability.nix`,
> `nix/module-check.nix`, `nix/module-check-observability.nix`, island
> JS/CSS/spec files). This session touched NONE of them. The only files this
> session wrote are this report and the regenerated `docs/status/INDEX.md`.
> Related concurrent snapshots: `2026-12-02_05-37_leverage-libraries-to-the-max-opening.md`
> (the library-leverage train) and `2026-12-02_09-24_call-surface-heal-status.md`
> (the call-surface train).
> Task under way: the owner asked whether webphone uses samber/do v2 together
> with health checks superbly, and whether the architecture is properly service
> oriented, composable, resilient and self-health aware. Deliverable owed:
> `docs/architecture-understanding/<ts>_samber-do-health-architecture.md`.
> That review report DOES NOT EXIST YET; this file is its mid-flight status.

## Scope line (what was and was not verified)

**VERIFIED in this session (command or file + lines, all re-run/re-read today):**

- `gh run view 46895887058` — the failing run is the scheduled `watch` lane
  (step `audit-red-watch` red), not the CI workflow.
- `bash scripts/ci-verdict.sh HEAD` at 16:53 -> `NO-RUNS: no workflow runs
  recorded for this sha` (tip `5cbb004e` too fresh to judge).
- `nix develop -c go vet ./internal/app/` at ~16:55 -> exit 0 (the foreign
  `observability_test.go` compile break from earlier in the session is gone;
  it landed with `5cbb004e`).
- `nix develop -c samber-linter ./internal/... ./cmd/... --no-color`
  (standalone binary `devel+2c638fb`, repo `v0.4.1-17-g2c638fb`) ->
  "no health-washing found", "health-coverage: 7/19 = 37% (no baseline)",
  12 uncovered services listed, plus ONE load error caused by the foreign
  in-flight `internal/server/routetable.go` ("could not import
  github.com/larsartmann/httputil/endpoints") -> "results may be incomplete".
- `rg` call-site inventory of every `github.com/samber/do` import and every
  `do.*` call in non-test Go (8 importing files: 5 production, 3 test).
- READ in full: `internal/app/{app,cqrs,observability,chat,dashboard,dedup,dispatchresilience,dlq}.go`,
  `cmd/webphone/main.go`.
- READ in part: `internal/server/server.go` 268-346 (Deps) and 728-968
  (probe triple, dashboard mount, middleware chain, checkTimeout).
- READ from the module cache (pinned versions): samber/do v2.1.0
  `injector.go`, `di_lifecycle.go`, `dag.go`, `scope.go` 232-531 + 730-832,
  `root_scope.go` 30-345, `invoke.go` 20-140, `service_lazy.go` 66-244,
  `utils.go` 165-280, plus the exported-function lists of `di.go`.
  go-health v0.10.0: `probe.go`, `evaluation.go`, `handlers.go`,
  `classifier.go`, `options.go` in full, `lifecycle.go` 1-200.
- READ: `docs/review/libs/go-health.md`, `docs/review/libs/go-health-dashboard.md`,
  `docs/architecture-understanding/INDEX.md`,
  `docs/architecture-understanding/2026-09-19_20-59_health-probes-fleet-options.md`,
  the samber-linter README rule table (HW-1..HW-8).

**NOT verified here (gap, each with its reason):**

- No binary was built, booted or probed. Every product finding in section d2
  is READ-DERIVED from source, none is runtime-proven.
- The pinned `go-health-dashboard` v0.13.3 source was not read (only the
  prior audit report).
- `cqrs-htmx` `ReadinessHandler` / `ProjectionReadinessCheck` source not read.
- Bodies of the `HealthCheck`/`Shutdown` implementations not read
  (`store/db.go`, `blob/store.go`, `userauth.go`, `crm/resolver.go`,
  `crm/client.go`, `asr/outcomes.go`, `server/sse.go`).
- The health test files were not read (`health_crm_test.go`,
  `readiness_test.go`, `probes_test.go`, `healthz_test.go`,
  `boot_cycle_test.go`, `app_test.go`), nor `cmd/webphone/bootreport.go`.
- Prior rulings not read yet: the archived 09-19 samber/do review, the
  honest-self-health plan, `docs/status/2026-11-19_07-13_samber-do-audit.md`,
  `docs/planning/2026-11-08_cqrs-composition-contract.md`.
- BuildFlow's embedded `samber-linter` oracle was not run (ORACLE RULE: diff
  both before trusting a count). The DO-1..DO-6 analyzer was not run.
- Upstream version currency of samber/do was not checked.

## Verdict in one paragraph

The reading phase is roughly two thirds done and nothing is written down
except this file. The picture so far: the samber/do usage is disciplined on
the anti-pattern axes (DO-1, DO-3, DO-4, DO-5 clean by inventory; every
`MustInvoke` sits in the composition root and an arch test pins it) and the
lifecycle plumbing is genuinely good (one probe instance for both consumers,
eager critical pair, compile-time lifecycle guards, dependency-aware cascade).
It is not "superb" yet. Thirteen candidate findings are recorded below; the
heaviest is a self-health blind spot: since every domain aggregate moved
onto the `system.db` journal, that journal's health leg is still classified
as optional/non-critical and is absent from `/healthz`, so a wedged
projection worker or a broken journal leaves every tab broken behind a green
readiness probe. Second: `app.New` leaks the already-built services when it
fails after the first eager invoke, which contradicts the package's own
DO-2 claim. Both need runtime proof before they go into the review as facts.

## Self-review: what I forgot, what could be better

- **Forgot to persist.** About 45 tool calls of reading produced zero durable
  bytes until this report. All findings lived only in the session context; a
  session death would have lost every one of them. Fix from here on: append
  findings to the report file as they are confirmed.
- **Wrong order.** I mapped the code before reading the prior rulings
  (library-deep-dive Phase 0 demands the opposite). The cqrs composition
  contract may carry an explicit promotion trigger for the journal leg; a
  finding I call a defect today may already be a recorded decision.
- **No empirical step.** I reasoned about the probe check list from samber/do
  source instead of booting a binary and reading `/startupz` (one curl).
- **One oracle only.** samber-linter ran standalone; the BuildFlow-embedded
  analyzer was not diffed against it.
- **No fan-out.** Nothing was delegated to subagents although the reads were
  parallelisable; the todo list lagged behind the real state for most of the
  session.
- **Line-number drift.** HEAD moved twice while I read (ee35677d -> 661be962
  -> 5cbb004e). The app.go/cqrs.go lines cited below match `5cbb004e`;
  server.go still carries foreign uncommitted edits, so its lines can move.

## a) Fully done (this session)

| Item                                                                                                                                                                                                                                                                                                                                                             | Evidence                                                                             |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------ |
| Skills + references loaded: architecture-review (+ methodology, rubric), samber-do-best-practices (+ full report), library-deep-dive (+ fleet runbook), buildflow, status-report                                                                                                                                                                                 | viewed in session                                                                    |
| samber/do call-site inventory complete: 1 `do.New()` (app.go:195), 13 `do.Provide`, 7 `do.ProvideNamed`, 1 `do.ProvideNamedValue`, 42 `do.MustInvoke*` sites, 11 error-checked `do.Invoke*`; zero `Override*`, zero `ProvideValue`, zero transients, aliases, packages, scopes, `NewWithOpts`                                                                    | `rg` over non-test `.go`; 8 importing files (5 production, 3 test)                   |
| DO-1 verdict: every `MustInvoke` is inside `internal/app` (38 in provider closures, 1 in `New`'s return, 1 in `wireChatNetworks`, 1 in `systemDedup`, 1 in the named crm alias)                                                                                                                                                                                  | arch pin `TestMustInvokeStaysInTheCompositionRoot`, `internal/arch/arch_test.go:138` |
| samber/do v2.1.0 mechanics established from source: sweep checks EVERY registered name (scope.go:328-348), unbuilt lazy = nil (service_lazy.go:128-134), shutdown = dependents-first waves over all services (scope.go:428-467), per-check goroutines have no recover (root_scope.go:219-234, utils.go:226-228)                                                  | module cache `/mnt/buildcache/go-mod/github.com/samber/do/v2@v2.1.0`                 |
| go-health v0.10.0 mechanics established: liveness is dependency-free and always 200 (handlers.go:46-64); startup latches on critical services only (handlers.go:108-142, classifier.go:82-100); probe holds a method value, so later registrations ARE discovered (probe.go:224-237); batch panic recovered on the caller goroutine only (evaluation.go:126-149) | module cache                                                                         |
| samber-linter health-washing scan executed (standalone oracle)                                                                                                                                                                                                                                                                                                   | output quoted in the scope line                                                      |
| Composition root + process layer read end to end and its shutdown order traced (hubs -> HTTP drain -> probe -> cascade -> trace)                                                                                                                                                                                                                                 | `cmd/webphone/main.go:227-238`, `internal/app/app.go:691-774`                        |

## b) Partially done

- **Health-surface map.** Done: `/healthz` assembly (server.go:754-794), the
  nil-probe fallback (server.go:806-842), dashboard mount, the probe
  construction and critical set (app.go:403-406). Missing: the dashboard
  library source, the cqrs-htmx readiness source, and a live capture of the
  served bodies. Effort S.
- **Analyzer pass.** Done: samber-linter standalone. Missing: the BuildFlow
  oracle, the DO-1..DO-6 analyzer (or the 8-rule walk), a clean re-run once
  the foreign `routetable.go` import error is gone. Effort S.
- **Findings list.** Thirteen candidates drafted (section d2), all read-derived.
  Missing: runtime proof for the two heavy ones, adjudication against prior
  rulings for all. Effort M.
- **Concurrency handling.** Done: no foreign file was edited; the tree state
  was re-read at 16:53. Open: `internal/server/server.go` and `go.mod` are
  still foreign-owned, which blocks landing any fix in those files.

## c) Not started

- The review report itself: `docs/architecture-understanding/2026-12-02_<HH-MM>_samber-do-health-architecture.md`
  (the owner asked for Markdown explicitly; the architecture-review and
  library-deep-dive skills default to HTML, the explicit request wins).
- Capability inventory + derived scores (M of A rows) for samber/do, go-health
  and the dashboard; the 7-dimension architecture score; the action roadmap.
- Empirical probe matrix and failure injection (listed as tasks 3-5 in f).
- Prior-rulings read (task 1 in f).
- Verify-block replay, citation sweep, QC subagent pass, `docs/architecture-understanding/INDEX.md` row.
- Harvest of the roadmap into `TODO_LIST.md` (with the TODO-addition pre-flight).
- AGENTS.md memory line for the verdict and its refresh triggers.
- `docs/review/libs/` has NO samber/do report (9 direct families are scored
  there; samber/do is absent) -> new report + index row when the review lands.

## d) TOTALLY FUCKED UP

### d1) Session and process

1. **Nothing was durable for the first ~90 minutes.** Severity: high for this
   session (one crash = total loss), zero for the product. Root cause: no
   incremental write discipline. Mitigation: this report now carries every
   finding; the review file gets written incrementally from here.
2. **Head moved twice mid-read** (ee35677d -> 661be962 -> 5cbb004e). The
   observability train landed; citations were re-based mentally, not
   mechanically. A citation sweep is owed before the review ships.
3. **Foreign in-flight `go.mod`/`go.sum`** (another session's train). Per
   AGENTS.md a dependency bump outside its vendorHash re-pin is a main-red
   window. Not mine to touch; flagged for whoever owns that train.
4. **`watch` lane red 5/5 runs** (run 46895887058, step `audit-red-watch`):
   a fleet-audit verify claim has rotted in some `docs/review/libs/*.md`.
   Not a CI verdict, but it re-fails every 15 minutes and nobody has looked.
   Not investigated (out of scope for this status).
5. **CI verdict for the current tip unknown** (`NO-RUNS` twice). Not a defect
   yet; it simply has not been observed green.

### d2) Product and architecture defects found so far (PROVISIONAL: read-derived, not runtime-proven, not yet adjudicated against prior rulings)

| #   | Finding                                                                                                                                                                                                                                                                                                                                                                                                                                                  | Severity      | Evidence                                                                              |
| --- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------- | ------------------------------------------------------------------------------------- |
| D1  | **The journal gates nothing.** Every domain aggregate answers from `system.db` since the ONE journal world, but `/healthz` has no journal leg and the go-health probe classifies only `sqlite` (webphone.db) + `blob-dir` critical. A failed or lagging projection worker, or a broken journal, leaves every tab broken behind a green `/healthz`. The comment calling the leg "optional non-critical ... while only advisory features ride it" is stale | High          | server.go:754-794, server.go:840-841, app.go:211-215, app.go:403-406, cqrs.go:294-316 |
| D2  | **DO-2 gap in `New`.** `do.New()` at app.go:195; seven error returns AFTER the first eager invoke (app.go:527-559) return without `injector.Shutdown()`; `main.go:191-194` cannot shut down (application is nil). `newCqrs` likewise closes `dlqDB` but never `sys` on its post-`system.New` failure paths (cqrs.go:225-240). The package doc claims "reachable ... on every exit path (DO-2)" (app.go:11-12)                                            | Medium        | read; not runtime-proven                                                              |
| D3  | **Drain order contradicts the comment.** `App.Shutdown`'s doc says readiness flips "while the HTTP drain may still be serving" (app.go:750-754), but main.go:234-238 drains HTTP FIRST. go-health's two-phase primitive `Probe.MarkShuttingDown` is never called; `/healthz` has no shutdown awareness at all                                                                                                                                            | Low-Med       | main.go:227-238, lifecycle.go:168-169                                                 |
| D4  | **Health-washing surface.** The sweep lists every registered service; non-implementers and never-built lazies render unconditional pass. 7 of 19 implement a check. Alias double-listing: `*crm.Resolver` is registered unconditionally (even with CRM off) and again as named `crm`; `asr.Provider` and named `asr` are one instance under two names                                                                                                    | Medium        | samber-linter output; scope.go:328-348; app.go:225-273                                |
| D5  | **A panicking `HealthCheck` crashes the process.** samber/do runs each check in a bare goroutine (no recover); go-health recovers only on the caller goroutine. With the dashboard on, the 1 s refresh loop makes it "within a second". Current implementations look safe by name only (bodies unread): latent, not active                                                                                                                               | Medium        | root_scope.go:219-234, utils.go:226-228, evaluation.go:126-149                        |
| D6  | **No per-check budget or parallelism bound.** `do.New()` = empty `InjectorOpts` (`HealthCheckTimeout` 0, `HealthCheckParallelism` 0); go-health's 5 s batch deadline is shared. Mitigated by unlimited parallelism and by per-implementation I/O timeouts                                                                                                                                                                                                | Low           | app.go:195, probe.go:39-48, options.go:143-156                                        |
| D7  | **Background loops are outside the container.** Retention sweep, dedup sweeper and the matrix/signal receiver loops are bare goroutines bound to ctx: no stop-and-wait at shutdown, no health leg. A chat lane that stopped on a REJECTION is one `Error` log line (app.go:743) and every health surface stays green                                                                                                                                     | Medium        | app.go:729-746, dedup.go:50-63, chat.go                                               |
| D8  | **Test fallback is not "identical wire behavior".** The nil-probe fallback (server.go:806-842) has no `cqrs` and no `dashboard` leg; tests composing `Deps` by hand probe a different set than production                                                                                                                                                                                                                                                | Low-Med       | server.go:800-842                                                                     |
| D9  | **Dead registration.** `*push.Fanout` is registered (app.go:303) but never resolved from the container; the handler takes the closure-captured value (app.go:513). It is a never-built lazy service that renders a green row for free                                                                                                                                                                                                                    | Low           | `rg` shows no `Invoke[*push.Fanout]`; linter lists it uncovered                       |
| D10 | **The PBX phone API has no leg anywhere.** `*pbx.Client` backs login verification, voicemail, history/CDR and the `/phone-api` proxy; no probe surface reports it                                                                                                                                                                                                                                                                                        | To adjudicate | linter "uncovered" list; server.go:754-792                                            |
| D11 | **Coverage ratchet not armed.** samber-linter HW-6 reports "no baseline"; whether the BuildFlow step gates is unverified                                                                                                                                                                                                                                                                                                                                 | Medium        | linter output                                                                         |
| D12 | **Three wiring styles for optional seams** (named service + probe leg: asr/crm/userauth; closure-captured local: archiver, textagent, pushFanout, adminService, trace; named without leg: sso) and pre-built values hidden behind lazy `do.Provide` closures, which is why nine `//samber-linter:allow hw-4` directives exist                                                                                                                            | Low-Med       | app.go:203-353, app.go:498-518                                                        |
| D13 | **`CqrsService` is a god-adapter.** Eleven `sync.Once` sub-service accessors are reached from the handler provider 17 times; the container cannot see those edges, so neither the shutdown DAG nor health discovery knows which consumer needs which journal store                                                                                                                                                                                       | Medium        | cqrs.go:47-175, app.go:465-517                                                        |
| D14 | **`/healthz` is unthrottled and writes on every scrape.** Each anonymous GET pings SQLite and writes+deletes a probe file in the blob dir; fenced only at the proxy. The same write probe repeats every second while the dashboard is on                                                                                                                                                                                                                 | Low           | server.go:754-756, blob/store.go:131                                                  |

Not defects (checked and fine): DO-3 (zero `Override*`), DO-4 (no package-level
injector; `do.New` appears once, inside `New`), DO-5 (no `Invoke` inside a
loop), DO-6 by name (every `Shutdown` method closes only its own resources;
bodies unread), liveness cannot cause a restart cascade, one probe instance
serves both consumers, compile-time lifecycle guards exist (app.go:68-79),
and the 09-19 "bound each check" finding went upstream (`NamedCheck.Timeout`,
server.go:743-747).

## e) What we should improve

- **Write as you go.** A review that lives in context is not a review. The
  report file should exist from minute five and grow.
- **Rulings before code.** Read the archived review, the plan and the
  contract first; cite them; only then call something a defect.
- **Prove, then claim.** One boot + four curls would have turned D4 from a
  source inference into a fact before the status report.
- **Two oracles, always.** Standalone linter vs BuildFlow-embedded analyzer
  (the cqrs-lint lesson from 2026-12-01 applies to samber-linter verbatim).
- **Collision check at every write.** `git status` before each edit; the
  two foreign trains currently own server.go and go.mod.
- **Fan out reads.** Library-source reading and test-file reading were
  parallelisable across subagents; the session ran single-threaded.
- **Process improvement for the repo (from d1.4):** the `watch` lane's
  `audit-red-watch` should be looked at the day it first fails, not after
  five runs.

## f) Up to 50 things to get done next (ranked by impact; A = finish the review, B = code, C = upstream, D = hygiene)

| #  | Group | Task                                                                                                                                                                                                                                            | Impact   | Effort | Category      |
| -- | ----- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------- | ------ | ------------- |
| 1  | A     | Read the prior rulings before judging: archived `2026-09-19_18-49_samber-do-di-health-service-orientation.md`, the honest-self-health plan, `docs/status/2026-11-19_07-13_samber-do-audit.md`, the cqrs composition contract (sections 2, 3, 6) | High     | S      | Documentation |
| 2  | A     | Read the health test files and the `HealthCheck`/`Shutdown` bodies (`store/db.go`, `blob/store.go`, `userauth.go`, `crm/*`, `asr/outcomes.go`, `server/sse.go`) plus `bootreport.go`'s handling of a shutdown error                             | High     | S      | Quality       |
| 3  | A     | Boot the binary in four configs (default, dashboard on, all seams on, passkey on) and capture `/livez`, `/startupz`, `/healthz`, `/health/readyz` bodies: prove the check list, the alias double-listing and the unconditional-pass rows        | High     | S      | Quality       |
| 4  | A     | Failure injection: make the blob dir read-only after boot (expect 503 naming `blob-dir`); break or wedge the journal and confirm `/healthz` stays 200 (the D1 proof)                                                                            | High     | M      | Quality       |
| 5  | A     | Runtime-prove the `New` failure leak (D2) with a test that fails after `sqlite` is open (an admin mapping that cannot mint logins)                                                                                                              | Medium   | S      | Quality       |
| 6  | A     | Read the pinned go-health-dashboard v0.13.3 source (health check of the pusher, `WithMiddleware`, unreleased `WithOIDC`)                                                                                                                        | Medium   | S      | Documentation |
| 7  | A     | Run both samber-linter oracles (`BUILDFLOW_NO_RESULT_CACHE=1 buildflow -s samber-linter` vs the standalone binary) and diff the counts                                                                                                          | Medium   | S      | Quality       |
| 8  | A     | Run the DO-1..DO-6 analyzer (`branching-flow/pkg/doanalyzerv2`) or record the per-rule walk with citations                                                                                                                                      | Medium   | S      | Quality       |
| 9  | A     | Version currency: samber/do latest vs v2.1.0, go-health v0.10.0, dashboard v0.13.3, samber-linter                                                                                                                                               | Low      | S      | Documentation |
| 10 | A     | Write the review: capability inventories, derived scores (M of A), 7-dimension architecture score, roadmap with P0-P3, verify block -> `docs/architecture-understanding/2026-12-02_<HH-MM>_samber-do-health-architecture.md`                    | Critical | L      | Documentation |
| 11 | A     | Replay the verify block, run `scripts/citation-sweep.py`, dispatch a read-only QC subagent, add the `docs/architecture-understanding/INDEX.md` row                                                                                              | High     | S      | Quality       |
| 12 | A     | Harvest the roadmap into `TODO_LIST.md` with the pre-flight (`docs-gates freshness . --pre-flight`), then the docs battery                                                                                                                      | High     | S      | Documentation |
| 13 | B     | Promote the journal leg: add a `cqrs` `NamedCheck` (engine health + worker triage, 2 s budget) to `/healthz` and make `cqrs` critical on the go-health probe; retire the stale "advisory only" comment (after task 1)                           | Critical | S      | Bug           |
| 14 | B     | Close the DO-2 gap: `New` shuts the injector down on every error return after the first invoke; `newCqrs` closes `sys` on its own failure paths; pin both with tests                                                                            | High     | S      | Bug           |
| 15 | B     | Two-phase drain: `Probe.MarkShuttingDown()` before the HTTP drain, a drain flag on `/healthz`, and fix the `App.Shutdown` comment                                                                                                               | Medium   | S      | Bug           |
| 16 | B     | Give the background loops a lifecycle: retention, dedup and chat loops become container services with `ShutdownerWithContext` (stop + wait) and a `HealthcheckerWithContext` (alive, last sync age); a dead chat lane becomes a WARN leg        | High     | M      | Feature       |
| 17 | B     | Remove the dead `*push.Fanout` registration or resolve it from the container (one home)                                                                                                                                                         | Low      | S      | Cleanup       |
| 18 | B     | Use `do.ProvideValue`/`ProvideNamedValue` for pre-built values (asr provider, push fanout, the asr/crm aliases); delete the `hw-4` suppressions that become moot                                                                                | Medium   | S      | Quality       |
| 19 | B     | `do.NewWithOpts`: `HealthCheckTimeout` 2 s (matching `/healthz`), a bounded `HealthCheckParallelism`, and `Logf`/hooks to slog under a debug env                                                                                                | Medium   | S      | Quality       |
| 20 | B     | Make the test fallback equal production: one check-assembly home (or pass the container probe in tests) so the `cqrs` leg is covered by tests                                                                                                   | Medium   | M      | Quality       |
| 21 | B     | Register the `*crm.Resolver` type-named service only when the seam is on (or suppress its row), so a CRM-less deployment carries no CRM check row                                                                                               | Low      | S      | Cleanup       |
| 22 | B     | Decide and wire the PBX API leg for `*pbx.Client` (dashboard-only non-critical at minimum; `/healthz` leg per the owner answer, question 2)                                                                                                     | High     | S      | Feature       |
| 23 | B     | Put `HealthCheck` on the `asr.Provider` interface (the fallback already type-asserts for it; samber-linter then counts the coverage)                                                                                                            | Low      | S      | Quality       |
| 24 | B     | Unify the optional-seam doctrine in one AGENTS.md table (which wiring style, when) and give `sso.Client` a leg or a written no-leg reason                                                                                                       | Medium   | S      | Documentation |
| 25 | B     | Break the `CqrsService` god-adapter: register the journal stores as real named services (or one `Journal` facade) so the DAG and health discovery see the edges                                                                                 | Medium   | L      | Quality       |
| 26 | B     | Split `app.New` (387 lines) into `do.Package`-style registration groups (infra, seams, services, HTTP)                                                                                                                                          | Medium   | M      | Quality       |
| 27 | B     | Arm the samber-linter HW-6 coverage ratchet (`--set-baseline` after the fixes) and make the step gate in `.buildflow.yml`                                                                                                                       | Medium   | S      | Quality       |
| 28 | B     | Boot-time DI observability: under a debug env, log the invoked services with build times (`do.ExplainInjector`) to explain slow boots                                                                                                           | Low      | S      | Feature       |
| 29 | B     | Verify that a shutdown failure rendered by `reportBootFailure` is not mislabelled as a boot failure; split copy/exit code if it is                                                                                                              | Medium   | S      | Bug           |
| 30 | B     | `App.Shutdown` twice calls `Trace.Close()` twice: verify the recorder tolerates it, else guard with `sync.Once` and pin                                                                                                                         | Low      | S      | Bug           |
| 31 | B     | Throttle `/healthz` (or rate-limit it app-side) so a scrape flood cannot turn into a file-write flood; reuse go-health's `WithLiveThrottle` idea or the existing limiter                                                                        | Low      | S      | Quality       |
| 32 | C     | samber/do (third-party): per-check panic recovery in the health sweep; verify at upstream HEAD, then file with the v2.1.0 line pins                                                                                                             | Medium   | S      | Upstream      |
| 33 | C     | samber/do issue 318 (explicit checked / not-built / unsupported sweep states): check status; comment with the webphone dashboard evidence if still open                                                                                         | Medium   | S      | Upstream      |
| 34 | C     | go-health: offer a recorder/filter that drops non-implementer rows so dashboards stop rendering unconditional passes (or document the filtering consumer side)                                                                                  | Medium   | S      | Upstream      |
| 35 | C     | samber-linter: an interface-typed provider variable (`asrProvider asr.Provider`) reports "uncovered" although the concrete type checks; file with a minimal repro if confirmed                                                                  | Low      | S      | Upstream      |
| 36 | C     | samber-linter load error on the `httputil/endpoints` import: re-run after the foreign route-table train lands; file if it persists                                                                                                              | Low      | S      | Upstream      |
| 37 | D     | `watch` lane: find the rotted verify claim behind `audit-red-watch` (`scripts/audit-verify.sh`) and fix the report or the tree                                                                                                                  | Medium   | S      | Cleanup       |
| 38 | D     | Poll `scripts/ci-verdict.sh <sha>` until the tip has a real verdict                                                                                                                                                                             | Medium   | S      | Cleanup       |
| 39 | D     | The foreign `go.mod`/`go.sum` train must land its vendorHash re-pin in the same train (the blank-hash-window rule)                                                                                                                              | High     | S      | Cleanup       |
| 40 | D     | README troubleshooting: one "reading the health surfaces" table (`/healthz`, `/livez`, `/startupz`, `/health`) naming which leg gates where                                                                                                     | Medium   | S      | Documentation |

Harvest note: section f is the input for a docs-health HARVEST pass. It has
NOT been harvested (the owner asked for a status report and then a wait).

## g) Questions I can not answer myself

1. **Execution scope under collision.** Every fix for D1, D2, D3, D7 lands in
   `internal/app/app.go` and `internal/server/server.go`, and two other
   sessions hold uncommitted edits in `server.go` and `go.mod` right now. Do
   you want (a) report plus harvest only, (b) me implementing after those
   trains land, or (c) me implementing now in a clean `git worktree` off HEAD
   for you to merge? I can follow the fix-forward protocol, but I cannot know
   whether "execute the steps" in your brief includes landing code.
2. **Alarm policy for readiness.** Should `/healthz` go 503 when the journal
   (`system.db` plus projection workers) is unhealthy, and should the PBX
   phone API get a leg at all (critical on `/healthz`, dashboard-only, or
   stay off)? Today nothing routes traffic on `/healthz`, so this is purely
   an alarm-policy trade: redder and truer versus keeping green while the
   SIP island still works.
3. **Fleet frame.** Is adopting `samber-do-auditlog` (it satisfies
   go-health's `WithHealthRecorder`) and `appkit/flightrecorderhealth`
   (auto trace snapshot on a failed health batch, already a demand-gated
   TODO row) an allowed outcome of this review, or is the review
   report-only on the fleet frame with upstream asks instead of new private
   dependencies?

## Addendum (written 17:05, after measuring the docs battery)

- **HEAD moved again** while this report was being written: `788ea6f7`
  ("Add typed NixOS switches for CQRS tracing and metrics", a foreign train).
  Still foreign-owned and uncommitted at 17:05: `go.mod` and `go.sum`
  (modified AGAIN after that commit, so a second dependency bump is in
  flight), `AGENTS.md` (another session is editing the memory file; any
  AGENTS.md update from this review must re-read it first),
  `internal/server/endpoints_test.go`, untracked
  `internal/app/dispatchresilience_idemtest_test.go`. My two files (this
  report, the regenerated `docs/status/INDEX.md`) were still uncommitted at
  17:05.
- **Docs battery measured, A/B.** `nix develop -c bash scripts/docs-gates.sh
  --check` on the working tree answered FAIL (rc=1). To attribute, the
  working tree was copied twice with `rsync` to `/tmp` (once without this
  report) and `docs-gates run .` was run in each copy:

  | Gate      | Without this report                       | With this report                   |
  | --------- | ----------------------------------------- | ---------------------------------- |
  | freshness | FAIL                                      | PASS (0 unharvested open §f items) |
  | audit-all | FAIL, 83 unharvested vs pin 72            | FAIL, 83 (identical count)         |
  | cadence   | FAIL, 67 unarchived reports vs maximum 66 | FAIL, 68                           |
  | annotate  | PASS                                      | PASS (255 findings vs pin 260)     |
  | routing   | PASS                                      | PASS                               |

  Conclusion: both red gates PREDATE this report. This report heals
  `freshness`, adds nothing to `audit-all`, and worsens `cadence` by exactly
  one. The CI docs-gates battery is red on the tree as the other sessions
  left it, independent of this session. Remedies (not executed, owner asked
  for a wait): for cadence, the archive ritual for at least two of the 11
  READY reports the pre-drain lane names (gates first: `check-rows --strict`
  plus `bare-rows`); for audit-all, harvest or annotate the 83 unharvested
  archived §f items, then re-pin.
- **Doc drift noticed:** `.docs-gates.json` carries `audit_max: 72` while
  AGENTS.md states it was raised to 74 on 2026-11-22.
- **Baseline attempt that failed** (recorded so nobody repeats it): a
  detached `git worktree` cannot run the wrapper (`docs-gates: FATAL: no .git
  under <dir>`, a worktree's `.git` is a file). The scratch-copy A/B above is
  the working method.

Three more next tasks (continuing the numbering of section f):

| #  | Group | Task                                                                                                                                                      | Impact | Effort | Category      |
| -- | ----- | --------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ | ------ | ------------- |
| 41 | D     | Drain the cadence gate: archive at least two of the 11 READY reports through the docs-health ritual (gates first), then `status-index.py` and the battery | High   | S      | Cleanup       |
| 42 | D     | Bring `audit-all` back under its pin: harvest or annotate the 83 unharvested archived §f items, then lower the pin                                        | Medium | M      | Documentation |
| 43 | D     | Reconcile the `audit_max` drift between `.docs-gates.json` (72) and AGENTS.md (74)                                                                        | Low    | S      | Documentation |

### Addendum 2 (17:06): the subject under review is being changed by a sibling train

- **Observed at 17:06 (uncommitted, foreign):** `internal/app/app.go` replaces
  `injector := do.New()` with `injector, err := newInjector(log)`, and a new
  `internal/app/auditlog.go` adopts `github.com/larsartmann/samber-do-auditlog`
  (plugin OFF unless `DO_AUDITLOG_ENABLED`, in-memory event cap 4096, events
  logged through slog). In one move the library-leverage train closes the
  "no `InjectorOpts`, no hooks" gap this review had on its list, and it makes
  `app.go` foreign-owned again: every code fix in section B is now blocked on
  that train, not only the `server.go` ones.
- **Consequence for this review:** the natural merge point for two of my
  findings is that same seam. `newInjector` is where
  `do.InjectorOpts{HealthCheckTimeout: ..., HealthCheckParallelism: ...}`
  belongs (findings D5/D6, next task 19), and the plugin's `HealthRecorder`
  shape is where go-health's `WithHealthRecorder` would plug in. The review
  must re-read `app.go` + `auditlog.go` after that train lands before it
  scores the container; line numbers cited above for app.go will shift by
  three from line 195 on.
- **Correction to question 3:** the samber-do-auditlog half is being answered
  by the sibling train in practice. What remains for the owner is only
  whether `appkit/flightrecorderhealth` (go-health `WithHealthRecorder`, auto
  trace snapshot on a failed health batch) should ride the same train.
- **Index note:** the daemon committed the first 291 lines of this report and
  the regenerated `docs/status/INDEX.md` (`70bd8aaa`); both addenda were still
  uncommitted at 17:06.
