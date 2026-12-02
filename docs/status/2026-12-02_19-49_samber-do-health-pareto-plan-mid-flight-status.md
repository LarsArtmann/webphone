<!-- STATUS: point-in-time snapshot. Claims verified as of 19:49 CET, 2026-12-02. -->

# samber/do + health: Pareto plan, mid-flight status (2026-12-02 19:49)

Scope: the planning turn that started 19:12 (the Pareto plan for the
samber/do + health review of 17:50) and what it noticed on the way. The
review itself and its harvest landed earlier today; they are context here,
not this report's work.

**Verified at 19:49**: local `main` at `2f9b8c82`, `origin/main` at `5422382d`
(one daemon commit unpushed); working tree clean; no process of mine
running (three probe binaries were stopped by pid, port verified free).

**The one-line state:** the plan is WRITTEN but NOT LANDED. It sits in
`/tmp/superb-plan.md` (498 lines, volatile), not in `docs/planning/`, not
formatted, not committed, not pushed. And the research for it overturned
three recommendations of my own 17:50 review, one of them dangerous.

> **DANGER still in the tree at 19:49.** TODO_LIST row "P0 journal gates no
> probe: add a `cqrs` readiness leg" is, as written, an incident: the existing
> `CqrsService.HealthCheck` fails any worker whose `Lag` exceeds 30 s, and
> `Lag` is the time since the LAST processed event. Promoted to `/healthz`
> unchanged, `telephony-health` (60 s cadence, alert webhook) would page every
> phone that is quiet for 30 s. Proven live below (§a). Do not execute that
> row before T01 of the plan lands. The corrected design: engine health +
> `WorkerFailed` only.

## a) Fully done

| What                               | Result                                                                                                                                                                                                                                                                                                                             | Evidence                                                                                                                                 |
| ---------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- |
| Skill + Step 0                     | pareto-planning skill loaded; TODO/backlog, the 19:09 leverage and library-policy reports, the 06-25 leverage plan read; every review finding re-verified OPEN at HEAD                                                                                                                                                             | `rg` counts at `5422382d`: lag clause 4 hits, no `HealthCheckTimeout`, critical list at both sites, dead `*push.Fanout` provider present |
| Consumer blast radius (stack repo) | `telephony-health` curls `/healthz` every 60 s, exits 1 on failure, `OnFailure=` alert webhook, NEVER restarts; stack VM tests + smoke assert substrings (additive-safe); probe paths fall under nginx `location /` (public), only `= /health`, `/health/`, `= /metrics` are loopback-fenced; no `limit_req` anywhere in the stack | stack `modules/telephony/monitoring.nix`, `web.nix` (locations + dashboard fence read by me)                                             |
| Linter mechanics                   | samber-linter HW-1..HW-8 semantics; coverage denominator counts every non-alias registration incl. interface-typed providers; allow directives do not change it; no baseline file exists; `.buildflow.yml` has no step config for it                                                                                               | README/driver/suppress quotes from the samber-linter checkout                                                                            |
| Library APIs                       | go-health `health.Off` sentinel (status `off`, pass tier); `WithHealthRecorder(plugin)` is the documented auditlog wiring; `InjectorOpts.HealthCheckTimeout` settable through `plugin.Opts()`; no `recover()` on samber/do's health path                                                                                           | read by me in the module cache (`types.go`, `options.go`, `probe.go`, `plugin.go`, `root_scope.go`)                                      |
| Live proof R11 (idle-blind lag)    | real binary at HEAD, dashboard on, ONE inbound message, then quiet: at event+32 s `readyz` read `cqrs warn [infrastructure:cqrs.worker_lag] projection worker "projections" lag 32.2s beyond the 30s bound` on a healthy system                                                                                                    | boot log `/tmp/wp-lag.log`, row printed 19:24:07                                                                                         |
| Sandbox worker-status probe        | throwaway test in a `/tmp` COPY of the tree (never in the repo): worker `running` at boot, `stopped` at +1.5 s; after one event `running` again, `stopped` at +1.2 s; never `live` between bursts                                                                                                                                  | `TestZZWorkerStatuses` output 19:30                                                                                                      |
| Depth budget                       | `internal/app` 2004 of 2010 LOC, `internal/server` 5370 of 5380, `internal/crm` 1024 of 1500                                                                                                                                                                                                                                       | same counting rule as `TestPackageDepthBudget`                                                                                           |
| Design + LOC ledger                | D1–D8 written; projected end state app ≈ 2006, server ≤ 5380, no pin raised                                                                                                                                                                                                                                                        | plan §3                                                                                                                                  |
| Draft plan                         | `/tmp/superb-plan.md`: 12 facts, 7 errata, value model, three Pareto tiers, 12 declined items with reopen triggers, 14 work packages (615 min), 76 steps ≤ 12 min, mermaid graph, guardrails, verification matrix, 4 owner questions, empty execution log                                                                          | 498 lines, written 19:48                                                                                                                 |

## b) Partially done

- **The plan deliverable.** Content drafted; NOT landed: not in `docs/planning/`,
  not `dprint`-formatted, not pre-flighted against the docs gates, not
  committed (no detailed commit message exists), not pushed. The request's
  steps 6 and 8 are open.
- **Known defects inside the draft** (found by self-review after writing it,
  not yet fixed):
  - graph labels: "Wave 1 — value 30 of 100" should be 35 (T06 counts); "Wave 5 — value +25" should be +20.
  - §2.2 funnel sentence "six become code, four are declined, two become hand-offs" is imprecise; correct: seven code findings (R1, R2, R4, R5, R8, R11, R12; R3 partly), three declined or deferred (R3 per service, R6, R9), two hand-offs (R7, R13), one closed by construction (R10).
  - the mermaid block was never rendered: syntax unverified.
- **Errata to my own review.** Established and written into the draft only. The
  review report, the four TODO rows and my AGENTS.md sentence still carry the
  old wording (R1 P0 as written, "arm the linter baseline", R7 "fenced at the
  proxy").

## c) Not started

- Landing the plan: copy into `docs/planning/`, `dprint fmt`, `--pre-flight`, commit with a detailed message, push.
- TODO_LIST corrections: safety amendment on the P0 row, DECLINED strike on the baseline row, the cross-repo row for the public probes.
- Review report errata block (annotate, never rewrite); AGENTS.md amendment; `docs/lessons.md` entry.
- All fourteen work packages (T01–T14). No product code was changed in this session, by design: plan first.
- Upstream ask draft (backlog-aware projection staleness) and the public-probe hand-off to the stack.

## d) Totally fucked up (honest list)

1. **My 17:50 review recommended a P0 that would have paged every quiet phone.** I promoted "the existing `HealthCheck`" without reading what `Lag` measures. Caught only because the planning skill's Step 0 made me verify the task against the code. The harmful TODO row is STILL in the tree.
2. **An unverified sentence in a committed report.** Review §5 says BuildFlow's scoped oracle "ran green with the same coverage figure". I only saw BuildFlow's timing-regression table; I never saw its samber-linter line. I wrote the sentence from inference.
3. **The review's R7 premise was wrong.** "/healthz is fenced at the proxy" — the stack's nginx exposes `/healthz`, `/livez`, `/startupz` publicly. AGENTS.md's two stale fence sentences ("probes fence via `remote_ip` matchers"; the forwardAuth SSO gate) fed that error.
4. **The review's P1 "arm the linter baseline" was reversed** once I read the linter's denominator rules. Recommended before understanding.
5. **The plan was not landed when it was finished.** I staged it in `/tmp` to keep the daemon from committing an unformatted intermediate, then got interrupted: a finished deliverable on a volatile disk.
6. Two subagent dispatches failed on the model-id format before the first successful one.
7. `/tmp` leftovers: two 62 MB binaries (`wp-probe-bin`, `wp-lag-bin`), two data dirs, a full repo copy (`/tmp/wp-exp`), three helper scripts. Nothing in the repo, nothing running.
8. Self-review found the graph-label inconsistency and the imprecise funnel sentence only after I had written "76 steps, 615 minutes" with confidence.
9. The double "events: released live SSE streams" log line on shutdown was noted in the review and routed nowhere (cosmetic, still true).
10. I did not query the `next-queue` dispatch queue at the start of the planning turn (judged it not to match a single-review plan). Stating it because the skill asks for every session start.

## e) What we should improve

- **Prove a health verdict against an IDLE system before it gates a paging endpoint.** "Lag" that means "time since the last event" is an idle detector. This belongs in `docs/lessons.md`.
- **A review verifies the blast radius of its top recommendation before it writes the TODO row**: every consumer, and the semantics of every field the recommendation gates on.
- **Never describe a tool's output without having seen that line.** Print, then write.
- **Read the mechanics before recommending "arm the ratchet"**: a floor over a denominator you cannot honestly raise is a fake-check machine.
- **Land finished artifacts immediately** (write + format + commit in one call) instead of staging them next to the commit you are preparing.
- **Validate diagrams and pre-flight prose before calling a plan done.**
- Fix AGENTS.md's two stale fence sentences so the next session does not inherit my R7 error (plan T12).

## f) Next (ranked)

1. ~~SAFETY: amend the TODO row "P0 journal gates no probe" to "status-based ONLY (engine + `WorkerFailed`); never gate on the lag clause" — or land the plan, which carries the corrected design.~~ → done 2026-12-02 20:10 — the TODO row carries the status-only constraint and plan T01 + T05 hold the design
2. ~~Fix the draft's three known defects (two graph labels, the funnel sentence).~~ → done 2026-12-02 20:10 — graph labels 35 / +20 and the funnel sentence corrected in the landed plan
3. ~~Render or lint the mermaid block.~~ → done 2026-12-02 20:10 — `mmdc` render rc 0
4. ~~Land the plan: `docs/planning/2026-12-02_<HH-MM>_SUPERB-samber-do-health-honest-probes-pareto-plan.md`, `dprint fmt`, `docs-gates freshness . --pre-flight`, commit with a detailed message, push.~~ → done 2026-12-02 20:10 — docs/planning/2026-12-02_20-10_SUPERB-samber-do-health-honest-probes-pareto-plan.md
5. ~~Strike the TODO row "P1 arm the samber-linter health baseline" as DECLINED with the reason (pre-flight the line first).~~ → done 2026-12-02 20:10 — TODO_LIST row struck DECLINED with its reason
6. ~~Review report: errata block at the top (R1, R3, R7, R9, R10 + the §5 oracle sentence).~~ → done 2026-12-02 20:10 — errata block above the review's verdict
7. ~~AGENTS.md: add the idle-blind warning to my sentence; correct the two stale fence sentences; stay ≤ 377 lines.~~ → done 2026-12-02 20:10 — AGENTS.md: idle-blind warning added, both stale fence sentences corrected
8. T01 fix the journal verdict: drop the lag clause, triage = `WorkerFailed`, registry regen, live idle proof (40 min).
9. T05 journal leg: `Deps.CQRSHealth`, `/healthz` leg, fallback parity, critical at both sites (50 min).
10. T06 journal leg tests: server 503 names `cqrs`, fallback, real boot, smoke assertion (45 min).
11. T03 CRM seam closure-built, one probe row; dead `*push.Fanout` + unnamed `asr.Provider` gone (45 min).
12. T04 zero-config probe tests: `readyz` pass, no crm row; seam on = one row, one hit (35 min).
13. T02 `HealthCheckTimeout` 2 s on the injector path + hanging-check test (30 min).
14. T07 CRM health success memo (10 s) + update the "very next request" pins (55 min).
15. T09 failed-build cleanup: `New` defer + `newCqrs` fail closure (40 min).
16. T10 cleanup tests: auditlog shutdown event, fd-count (35 min).
17. T08 DI audit plugin as go-health recorder, print-first test (35 min).
18. T11 truth pass: `App.Shutdown` comment, README probe block, CHANGELOG, error-contract prose, runbook sync row (45 min).
19. T12 memory + ledger: AGENTS, review errata, TODO rows, lessons entry, cross-repo row (55 min).
20. T13 upstream ask draft: backlog-aware projection staleness (30 min).
21. T14 verification tail: fmt, vet, arch tests, suites, smoke, live idle proof, buildflow, CI verdict (75 min).
22. Cross-repo hand-off to the stack: public probes at the nginx vhost (`limit_req` + body scrub, or fence) — owner call (§g Q2).
23. Runbook sync: "a failed projection worker now pages" into the stack's webphone error-contract section.
24. Clean my `/tmp` leftovers once the plan is in the repo.
25. Docs gates, MEASURED with this report in the tree (19:52): cadence 72 unarchived against a pin of 69 (71 before this report), audit-all 84 against 83, freshness red on exactly ONE unharvested item of mine (§f 3, "Render or lint the mermaid block"). Harvest that item into TODO_LIST or fold it into item 4; the cadence excess predates this report.
26. If the cadence pin trips: archive READY reports through the ritual (gates-first), never raise the pin silently.
27. Owner decision on a patch release after wave 1 or 3 (T01 alone is worth shipping).

## g) Questions I cannot answer myself

1. **Land the plan now?** As drafted (after the three fixes in §f 2–3), with commit and push — or do you want the Pareto cut changed first (e.g. drop T07 CRM memo or T08 recorder, add the loops health leg despite the depth pin)?
2. **Public probes.** `/healthz`, `/livez`, `/startupz` are internet-reachable through the stack's nginx. (a) keep public, add `limit_req` and scrub 503 bodies for non-loopback clients (keeps `verify-live.sh`'s off-host switchover proof), or (b) fence them loopback-only like `/metrics` and `/health`?
3. **Docs gates.** This report adds one unarchived report (72 against a pin of 69; it was 71 before) and one unharvested item (audit-all 84 against 83). May I run the archive ritual and harvest the plan's rows into TODO_LIST to bring both back under their pins, or do the pins stand as they are for you to decide?

## Addendum (20:10)

Plan landed as `docs/planning/2026-12-02_20-10_SUPERB-samber-do-health-honest-probes-pareto-plan.md` (commit `8aeefd08`): twelve verified
facts, seven errata to the 17:50 review, fourteen work packages (615 minutes),
76 steps of at most 12 minutes, the mermaid graph rendered with `mmdc` (rc 0).
The task list points at it; the review and AGENTS.md carry the corrections.
Everything after §f item 7 is still open. The `/tmp` leftovers are cleaned.
