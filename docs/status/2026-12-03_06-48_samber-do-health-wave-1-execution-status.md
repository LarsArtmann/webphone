<!-- STATUS: point-in-time snapshot. Claims verified as of 06:48 CET, 2026-12-03. -->

# samber/do + health plan: wave 1 executed, full status (2026-12-03 06:48)

Scope: the execution turn that started 05:55 — wave 1 of the plan
[docs/planning/2026-12-02_20-10_SUPERB-samber-do-health-honest-probes-pareto-plan.md](../planning/2026-12-02_20-10_SUPERB-samber-do-health-honest-probes-pareto-plan.md)
(T01, T05, T06) — and what it noticed on the way. Waves 2–5 are untouched.
Execution was stopped by the owner's instruction at 06:38; this report is
the hand-off.

**Verified at 06:48**: local `main` at `db4bc211`, `origin/main` equal
(nothing unpushed — the daemon's push leg woke up around 06:37 and my
commit is on origin); working tree clean except this report and its index
row; no process of mine running (the proof binary, pid 1228823 on
127.0.0.1:18102, was killed by pid and the port verified free); depth
`internal/app` 2001 of 2010, `internal/server` 5379 of 5380.

**The one-line state:** wave 1 is LANDED and green locally — commit
`c498e15e` "Make the journal an honest readiness leg" (9 files, +174/−74):
the journal's health verdict no longer fails on an idle system, and the
journal is a critical leg on `/healthz` and the startup latch. CI has NOT
been read for that commit (GitHub's API answered "error connecting" at
06:38). The documentation layer is now BEHIND the code.

> **STALE DOCS ON MAIN at 06:48.** The code says: the journal is a
> CRITICAL `/healthz` leg and the lag clause is gone. AGENTS.md, README,
> TODO_LIST and the plan's header still describe the old world (no `cqrs`
> leg; "critical pair"; "STATUS: PLAN, not started"; the journal-leg TODO
> rows open). A session that reads AGENTS.md and skips `git log` will not
> know that a broken journal now 503s `/healthz`. The fix is four small
> edits (§f items 4–6) and was NOT done because the owner said wait.
> Operationally: once the stack rides this main, `telephony-health` pages
> on a broken journal (no restart); the stack runbook does not say so yet.

## a) Fully done

| What                        | Result                                                                                                                                                                                                                                                                                                                                                                            | Evidence                                                                                                                                       |
| --------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- |
| Skills loaded before acting | samber-do-best-practices, buildflow, how-to-golang, go-cqrs-lite (first 200 lines)                                                                                                                                                                                                                                                                                                | four `view` calls at 05:55                                                                                                                     |
| CI red attributed (pending  | run `46951981250` on `716ec2bf`: one failing job, "fast flake checks", step "Docs-health battery": cadence gate ARCHIVE-OVERDUE, 71 unarchived reports against 69; audit-all 83 = pin (tolerated); every other job green incl. `go test -race`                                                                                                                                    | `gh api .../jobs/143715579554`, `gh run view --log-failed`                                                                                     |
| hand-over item)             |                                                                                                                                                                                                                                                                                                                                                                                   |                                                                                                                                                |
| Repo state re-measured      | 10 commits were unpushed at 05:55 (oldest `43d6ffc5`, 2026-12-02 20:50:58 — the manual-push bar was met; not invoked, the daemon pushed by itself ~06:37); other sessions active in `internal/admin`, `internal/authmap`, `internal/server/admin.go`                                                                                                                              | `git rev-list --left-right --count`, `git status`                                                                                              |
| Library facts re-verified   | `WorkerFailed` is terminal ("exhausted its restart budget and gave up"); `lagDuration` = `time.Since(lastProcessedAt)`; **`system.System.HealthCheck` already fails on a failed worker** (new finding, changes D1); go-health `validateCriticalNames` runs at `Probe.Start` over the first batch                                                                                  | module cache: projectionhost v4.7.2 `dlq.go`, `worker.go`, `staleness.go`; system v4.19.1 `introspection.go`; go-health v0.10.0 `lifecycle.go` |
| T01 journal verdict         | `cqrsWorkerLagBound` + its comment deleted; `cqrsWorkerTriage` keeps only the `WorkerFailed` branch and now runs BEFORE the engine check (D1 deviation, §b); `cqrs.worker_lag` left the registry (regen, one row); error-context self-test 67/67                                                                                                                                  | `internal/app/cqrs.go`, `internal/app/cqrs_test.go`, `docs/error-contract.md` in `c498e15e`                                                    |
| T01.3 idle pin              | `TestCqrsWorkerTriageNamesTheWorker`: a failed worker is named with its last error; all six other statuses (idle, running, live, backoff, draining, stopped) pass with a five-minute `Lag`                                                                                                                                                                                        | test green                                                                                                                                     |
| T05 journal leg             | `Deps.CQRSHealth func(context.Context) error`; `/healthz` appends the `cqrs` NamedCheck when non-nil; nil-fallback probe: `cqrs` joins the map AND the critical list, both conditional; `app.go`: literal entry + `WithCriticalServices("sqlite", "blob-dir", cqrsProviderName)`; stale comments rewritten                                                                        | `internal/server/server.go`, `internal/app/app.go` in `c498e15e`; `TestAppWiresEveryServerDep` green                                           |
| T06 journal leg tests       | server `TestHealthzProbesTheJournal` (failing: `/healthz` 503 names `cqrs` + worker, `/startupz` 503; healthy: 200/200); app `TestAppJournalLegGatesReadinessAndStartup` (real boot, journal stopped: 503/503 naming `cqrs`, `/livez` 200); `TestAppServesProbeTriple` + the dashboard JSON test assert the `cqrs` row; `getProbe` helper replaces a duplicated closure           | all green                                                                                                                                      |
| T01.6 live idle proof       | binary from the wave-1 tree, dashboard on: one inbound message accepted 06:25:52; at 06:26:51 (59 s later) `/healthz` 200 `cqrs ok`, `readyz` `cqrs {"status":"pass","since":"06:25:37"}` — the `since` stamp is the BOOT time, i.e. the row never flipped; `/startupz` pass                                                                                                      | boot log `/tmp/wp-train-boot.log`, probe output in the session transcript                                                                      |
| Print before pin            | real bodies logged before any assertion was written (`/healthz`: `{"blob-dir":"ok","sqlite":"ok","cqrs":"ok"}`; zero-config `readyz` overall `warn` from the two crm rows — T03/T04 confirmed still needed)                                                                                                                                                                       | throwaway `zz_print_test.go` files in the scratch copy, trashed before landing                                                                 |
| Verification before landing | scratch copy (`git archive HEAD` → `/tmp/wp-train`): gofmt clean, `go build ./...`, `go vet`, full suites `internal/app` (7.0 s), `internal/server` (33.7 s), `internal/arch`, `internal/crm` green; then in the real tree: build, vet, `internal/app` + `internal/arch` + the server probe tests green; all 9 files byte-identical to the verified scratch copy before `git add` | `/tmp/land-wave1.sh` output 06:36                                                                                                              |
| Atomic landing              | apply + registry regen + byte-identity + build + tests + `git add` + `git commit` in ONE call; CHANGELOG lines in the same commit (Added: journal gates readiness; Fixed: verdict no longer fails on a quiet phone)                                                                                                                                                               | commit `c498e15e`, daemon pushed it                                                                                                            |
| Depth budget held           | app 2004 → 2001, server 5370 → 5378 (another session's `admin.go` +8 landed mid-session) → 5379 after my edits; no pin raised. To fit I trimmed two stale `/healthz` comments in `server.go` (one named the deleted `boundedCheck` and said the same thing twice)                                                                                                                 | `/tmp/depth.sh`, `TestPackageDepthBudget` green                                                                                                |
| Smoke assertion added       | `scripts/webphone-smoke.py`: new check "healthz carries the journal leg" (`"cqrs"` in the body); `ruff format --check` + `ruff check` clean — the script itself was NOT run (§b)                                                                                                                                                                                                  | file diff in `c498e15e`                                                                                                                        |

## b) Partially done

- **Wave 1's verification tail.** The smoke script edit is unexecuted;
  the full `go test ./...` ran only for the four touched packages; no
  linter ran on the new code (BuildFlow, samber-linter, cqrs-lint); the CI
  verdict for `c498e15e` is unread (API unreachable). The plan parks these
  in T14 — but "landed" currently means "green locally", nothing more.
- **The new `CQRSHealth:` literal line in `app.go`** carries no
  `//nolint:branching-flow` comment while its sibling `CQRSMetrics:` does.
  Unverified whether branching-flow flags it; checked at the next
  linter run (§f item 7).
- **D1 of the plan deviates, and the deviation is documented only in the
  code comment**, not yet in the plan's §10 log. The plan said "engine
  health, then triage keeps one branch". Reading `System.HealthCheck`
  showed the engine check ALREADY fails on a failed worker, so in the
  plan's order the triage's only branch was unreachable — dead code that
  looks like a safety net. The landed order is triage first (webphone's
  own code `cqrs.worker_failed` and message name the worker and its last
  error), engine check second as the backstop. Same observable outcomes
  otherwise.
- **The live idle proof binary** was built from the first scratch export
  (`cef6fba3` + wave 1 before the two comment trims). The verdict code
  paths are byte-identical to what landed; the trims were comments in
  `server.go`. Stated so nobody has to guess.

## c) Not started

- Waves 2–5: T03, T04 (wave 2); T02, T07 (wave 3); T09, T10, T08 (wave 4);
  T11, T12, T13, T14 (wave 5).
- The documentation layer for wave 1: AGENTS.md, README probe block,
  TODO_LIST strikes, plan §10 execution log and STATUS header, review
  errata for the D1 deviation, `docs/lessons.md` entry, the stack runbook
  sync row ("a failed journal now pages").
- `internal/app/health_crm_test.go` doc comment still says "the consuming
  stack fences the probes with `remote_ip` matchers" — a sentence I know
  to be false (noticed, deferred to T11).
- `app.go` still says "the named critical pair's sqlite leg / blob-dir leg"
  in two `nolint` reasons (true for the pair, silent about the third).
- Upstream ask draft (T13) and the public-probe hand-off to the stack.
- I did not query the `next-queue` dispatch queue at session start (judged
  it not to match a single-plan execution). Stated because the skill asks
  for every session start.

## d) Totally fucked up (honest list)

Nothing broken landed. The honest list of slips, all caught before the
commit:

1. **`rm -rf` in a tool call.** Blocked by the rm-recursive-guard hook;
   nothing deleted; redone with `mkdir -p`. I know the house rule.
2. **My edit script was not idempotent and a re-run duplicated a struct
   field in the scratch copy** (the replacement contained its own anchor).
   Caught by `rg -c 'CQRSHealth func'` before anything ran; repaired; the
   skip rule rewritten per edit style (deletion / insertion / replacement)
   and proven a full no-op on a second run. Never reached the repo.
3. **An anchor typed from memory instead of copied** (the `app.go`
   "critical pair" comment has a different line wrap than I transcribed).
   The `count == 1` assert caught it; fixed by reading the bytes with
   `cat -A`. Exactly the documented "never retry with a guessed match".
4. **Two output filters ate the evidence I was looking for**: `grep -v '^  '`
   removed `t.Logf` lines (the first print-first run looked result-less),
   and `scripts/ci-verdict.sh … | tail` masked an unreachable-API failure
   as rc 0. Both noticed on read-back; neither produced a wrong claim.
5. **The plan's own D1 was wrong** (unreachable branch) and I wrote that
   plan. Caught only because the execution re-read
   `System.HealthCheck` instead of trusting the plan.
6. **I let the docs lag the code.** The plan schedules memory + ledger for
   wave 5 (T12) while the repo's own protocol says "update at the moment
   of discovery". Wave 1 is live on main; AGENTS.md does not know. The
   owner's "wait" arrived before I could close that gap — but the gap was
   designed in, not caused by the wait.
7. **The depth headroom race.** I measured server at 5370/5380, another
   session landed +8 mid-flight, and my +8 would have breached the pin.
   Caught only because I re-measured right before landing; fixed by
   trimming stale comments. The plan's D8 ledger was true for ten minutes.
8. **Stale LSP noise**: every tool call showed compile errors for
   `internal/app/observability_test.go:49-50` that do not exist at HEAD
   (`go vet` green twice). Not mine, not real, but it sits in every
   diagnostic block this session produced.
9. **`/tmp` leftovers**, nothing in the repo, nothing running: a full
   tree copy `/tmp/wp-train`, a 62 MB binary `/tmp/wp-train-bin`, the data
   dir `/tmp/wp-train-data-1`, `/tmp/wp-base/error-contract.md`,
   `/tmp/wp-train-boot.log`, two CI logs (`/tmp/ci-716ec2bf-*.log`),
   `/tmp/wave1-suites.log`, and five helper scripts (`/tmp/wave1.py`,
   `/tmp/wave1b.py`, `/tmp/land-wave1.sh`, `/tmp/depth.sh`, `/tmp/probe.py`).
   The scratch copy is still useful for waves 2–5; clean the rest at the end.

## e) What we should improve

- **Memory rides with the code.** Move the AGENTS.md sentence and the
  TODO strike for each wave INTO that wave's commit; T12 keeps only the
  cross-cutting pass. A landed truth without its memory line is a
  regression waiting for the next session.
- **Lint per wave, not only in T14.** A scoped `buildflow -s branching-flow`
  and the standalone `samber-linter`/`cqrs-lint` after each Go wave cost
  two minutes and would have answered the `CQRSHealth:` nolint question
  already.
- **A plan is a hypothesis; execution re-reads the library.** The D1
  correction came from ten lines of `introspection.go`. Keep that step
  explicit in every WP ("read the callee before trusting the design").
- **Edit scripts need an idempotency class per edit** (deletion, insertion,
  replacement) and a no-op proof before a second run; a re-run over a
  partially applied tree is the failure mode.
- **Re-measure depth at landing time, always** — two sessions share a 10-line
  headroom on `internal/server`. Consider one named pin per session or a
  short landing queue; today it is a race won by whoever measures last.
- **The smoke script deserves a run per wave that touches the probes**, not
  only in T14.4: an assertion that was never executed is a pin that may
  not hold.
- **Read the CI verdict through `scripts/ci-verdict.sh` WITHOUT a pipe**;
  `| tail` turns "API unreachable" into rc 0.
- **Put the idle-blind lesson in `docs/lessons.md` now** (plan T12.4): prove
  a health verdict against an IDLE system before it gates a paging
  endpoint, and read every check the callee already performs before adding
  your own.

## f) Next (ranked)

1. ~~T01 fix the journal verdict: drop the lag clause, triage = `WorkerFailed`, registry regen, live idle proof.~~ → done 2026-12-03 06:36 — commit `c498e15e`; live proof 59 s idle, `cqrs` row never left `pass`
2. ~~T05 journal leg: `Deps.CQRSHealth`, `/healthz` leg, fallback parity, critical at both sites.~~ → done 2026-12-03 06:36 — commit `c498e15e`, `TestAppWiresEveryServerDep` green
3. ~~T06 journal leg tests: server 503 names `cqrs`, fallback, real boot, smoke assertion.~~ → done 2026-12-03 06:36 — three tests + smoke assertion in `c498e15e`; the smoke script itself is unexecuted (item 15)
4. AGENTS.md truth for wave 1 (was T12.1, pulled forward): journal leg critical on `/healthz` + startup latch, lag clause gone, "critical pair" → trio, the stack pages on a broken journal; stay ≤ 377 lines.
5. Plan §10 execution log: rows for T01/T05/T06 with sha, verdict, the D1 deviation, depth 2001/5379; STATUS header "executing, wave 1 landed".
6. TODO_LIST: strike the P0 journal-leg row with evidence (pre-flight the edit first); re-point the zero-config row at T03+T04.
7. Linters on wave 1: `buildflow -s branching-flow` (the `CQRSHealth:` literal line), `samber-linter ./internal/... ./cmd/...`, standalone `cqrs-lint`; fix or directive.
8. CI verdict for `c498e15e`: `bash scripts/ci-verdict.sh c498e15e` (no pipe); attribute any red before acting.
9. T03 CRM seam closure-built, one probe row; dead `*push.Fanout` + unnamed `asr.Provider` gone (wave 2).
10. T04 zero-config probe tests: `readyz` pass, no crm row; seam on = one row, one hit (wave 2).
11. T02 `HealthCheckTimeout` 2 s on the injector path + hanging-check test (wave 3).
12. T07 CRM health success memo (10 s) + update the "very next request" pins (wave 3).
13. T09 failed-build cleanup: `New` defer + `newCqrs` fail closure (wave 4).
14. T10 cleanup tests: auditlog shutdown event, fd-count (wave 4).
15. T08 DI audit plugin as go-health recorder, print-first test (wave 4); run the smoke script with the new "healthz carries the journal leg" check.
16. T11 truth pass: `App.Shutdown` comment, README probe block, error-contract prose, CHANGELOG consolidation, the `health_crm_test.go` fence sentence, the two "critical pair" nolint reasons in `app.go`.
17. Runbook sync into the stack's webphone error-contract section: "a failed journal now pages" (owed before the next stack relock).
18. T12 memory + ledger: review errata for the D1 deviation, `docs/lessons.md` entry, TODO re-point, cross-repo row.
19. T13 upstream ask draft: backlog-aware projection staleness (cite `worker.lagDuration` and the live proof).
20. T14 verification tail: `nix fmt`, `go vet ./...`, full `go test -count=1 ./...`, smoke, live idle proof 60 s on a fresh binary, `BUILDFLOW_NO_RESULT_CACHE=1 buildflow`, CI verdict.
21. Cross-repo hand-off to the stack: public probes at the nginx vhost (`limit_req` + body scrub, or fence) — owner call (§g Q2).
22. Docs gates with this report in the tree: cadence 69 of 69 (the last slot; the next report by anyone tips it red), audit-all 82 of 82 — measure after landing, harvest before adding rows.
23. Release decision: patch release after wave 3, or ride main (owner, §g Q3).
24. Clean my `/tmp` leftovers once waves 2–5 no longer need the scratch copy.
25. Consider the simpler alternative for the verdict (delete `cqrsWorkerTriage`, rely on `System.HealthCheck` + `cqrs.engine`) — declined this session to keep the plan's webphone-owned code and test; re-litigate only if the triage's duplication bothers a reviewer.

## g) Questions I cannot answer myself

1. **Docs gates.** This report takes the last cadence slot (69 of 69) and
   audit-all sits at its pin (82 of 82). May I run the gates-first archive
   ritual (the oldest READY reports) so the next report by any session does
   not red main, or do you curate what gets archived?
2. **Public probes** (still open from the plan): `/healthz`, `/livez`,
   `/startupz` are internet-reachable through the stack's nginx. Keep them
   public with `limit_req` + scrubbed 503 bodies, or fence them
   loopback-only like `/metrics`?
3. **Release and the stack relock.** A broken journal now 503s `/healthz`,
   so the first stack relock onto this main turns `telephony-health` into
   a pager for the journal (no restart). Cut a patch release after wave 3
   and relock, or hold the relock until wave 5 lands — and do you want a
   sustained 503 to restart the unit, or stay page-only?
