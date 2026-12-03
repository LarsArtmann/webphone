<!-- STATUS: point-in-time snapshot. Claims verified as of 15:33 CET, 2026-12-03. -->

> ARCHIVED 2026-12-03 (samber/do + health train closeout): every §f row is
> carried by the 19:05 report (waves 4–5 landed, verification tail green); the
> owner questions live on in its § g.

# samber/do + health plan: wave 3 landed, wave 4 half-applied in scratch

> Supersedes

> [the 11:45 report](2026-12-03_11-45_samber-do-health-waves-1-2-landed-wave-3-scratch-status.md).
> Read that one for waves 1–2; this one covers the 11:45 → 15:33 run.

**Scope:** this session's run only: landing wave 3 of the samber/do + health plan,
the start of wave 4 in scratch, and what I noticed on the way. Nothing else was
researched.

**Tree at report time:** `main` at `c659478d` (another session's nix fix, 15:34),
working tree clean apart from this report and the regenerated status index.

**One-line state:** three of five waves are on `main` and green by local suites;
wave 4's CODE is written and builds in scratch, its TESTS are not written, and it
is 9 LOC over the `internal/app` depth pin. CI has been red since before wave 3
landed, for a reason that is not this train's.

## a) Fully done (verified)

1. **Wave 3 / T02 landed:** `newInjector` sets `HealthCheckTimeout` to a new
   `healthCheckTimeout` const (2 s) with the bounded-goroutine cost written at the
   site. Pin: `TestInjectorHealthIsBounded` (a hanging checker answers
   `errors.Is(err, do.ErrHealthCheckTimeout)` inside the bound).
2. **Wave 3 / T07 landed:** `crm.Client` remembers a SUCCESSFUL health probe for
   `healthMemoTTL` (10 s); failures are never remembered. A nil `*Client` (the
   disabled sentinel) answers `ErrDisabled` before the memo path.
3. **Wave 3 pins, mutation-proven:** with the memo read deleted,
   `TestClientHealthCheck` fails ("3 times for 3 probes, want 1") and
   `TestCRMSeamIsOneProbeRow` fails ("4 request(s) over 4 evaluations, want ONE");
   restored, both pass. `TestHealthzProbesTheCRMSeam` now pins 1 CRM hit for 3
   readiness reads and 2 hits for 2 reads with a revoked token.
4. **Wave 3 commit `ffe10c80`** "Bound health checks and stop re-asking a healthy
   CRM": 8 files, +203/−37, CHANGELOG Added + Changed lines, hooks ran clean.
   Real-tree build, vet and the `crm`, `app`, `server`, `arch` suites green inside
   the landing call.
5. **Depth after wave 3:** app 2007/2010, server 5380/5380 (exactly at the pin,
   `TestPackageDepthBudget` green), crm 1061/1500.
6. **Wave 4 code in scratch (`/tmp/wp-train`, builds, vets):** T09 (deferred
   container shutdown on a failed `New`, `built = true` before the success return;
   `newCqrs` `fail` closure closing the composed System + DLQ handle on the three
   post-`system.New` paths), T08 (`newInjector` also returns the audit plugin;
   `health.WithHealthRecorder(diAudit)` on the probe), plus three truth trims in
   `app.go` (the `App.Shutdown` order comment, the stale named-`asr`-row sentence,
   the A43 history paragraph, the `ShutdownError` doc).

## b) Partially done

1. **Wave 4 depth:** app measures 2019 in scratch, pin 2010. I was reading long
   comment blocks for honest trims when the report was requested. No pin may move.
2. **Wave 4 tests (T10, T08.3): not written.** No test yet proves the partial
   container shuts down, the fd count after a failed `newCqrs`, or the
   `event=health_check` journal line on/off. Print-first not done.
3. **T09 known gap:** the deferred cleanup releases the container only; a flight
   recorder built before a later failure in `New` is not closed by it (the process
   exits on a failed boot, so it is a hygiene gap, not a runtime leak).
4. **T13 upstream ask:** dispatched to a GLM-5.3-flash subagent; it died on the
   provider's 5-hour usage limit (resets 22:23 CET) and wrote no file. Not started
   in effect.
5. **CI verdict for `ffe10c80`: RED, foreign cause.** Every failing job fails on
   `templ-0.3.1118-go-modules` hash mismatch; the same red exists on `1cda9405`
   and `4561a305`, before this train's commit. `c659478d` (15:34, another
   session) restores that hash; its CI run is pending. My wave-3 Go code is
   therefore locally green and CI-unproven.

## c) Not started

- Wave 5 in full: T11 (README probe block, error-contract lag sentence,
  `health_crm_test.go` fence sentence, runbook sync row), T12 (AGENTS.md, plan
  STATUS header + §10, review errata, TODO_LIST strike, lessons, cross-repo row),
  T13, T14 (fmt, full suites, smoke, live idle proof, buildflow, CI verdicts).
- Live proof T07.5 (dashboard on + counting fake CRM).
- Trashing the `/tmp` leftovers.

## d) Totally fucked up (or nearly)

1. **A subagent died silently for hours of wall-clock value.** I dispatched T13
   and never checked that its file appeared; the failure report arrived only at
   the end. Next time: verify the artifact exists right after the report, and
   treat "usage limit" as "do it solo".
2. **The scratch went stale twice under daemon commits.** A json/v2 sweep
   (`25b74476`, 25 files) landed under it, and the nix pin flux hit mid-run. The
   first landing attempt aborted correctly on a stale base; the landing script
   then carried the OLD base sha in two more places (abort message, second
   literal), costing three runs. Fix that stuck: `/tmp/wave3_replay.sh` rebuilds
   the scratch on the CURRENT HEAD and replays every edit.
3. **Two sloppy first drafts, both caught by the compiler or a re-read:** the
   wave-3 test edits omitted the `time` import; my first nil guard invented a
   nonexistent error code (`ErrDisabledCode`).
4. **`nix develop` was unusable for roughly twenty minutes** (blank and then
   mismatched FOD hashes from another session's in-flight bump). I lost one
   mutation run to it before switching to the store Go toolchain.
5. **The plan's depth ledger under-priced T02** (+5 projected, +11 measured) and
   never priced the injector test's signature change; wave 3 alone moved app from
   1996 to 2007. The plan is 3 waves behind its own STATUS header.

## e) What we should improve

1. **Record each wave in the plan's §10 as it lands**, not at the end (three
   waves unrecorded, including the D1 ordering deviation).
2. **Landing scripts must take the base sha ONCE** (a single variable, checked
   against the scratch's export) and abort loudly when HEAD moved.
3. **A foreign nix-hash red should be re-pinned by whoever sees it first**, per
   AGENTS ("a bare go.mod delta in a daemon commit is a defect: re-pin and
   report"); here both sessions watched it for about an hour.
4. **Depth budget needs a planned carve**, not per-wave comment trims: `app` and
   `server` both sit at their pins, so every honesty fix now costs a comment.
5. **The nil `*Client` sentinel deserves a constructor-level answer** (a
   `Disabled` value) rather than a nil-receiver guard inside one method.
6. **Server test file `healthz_test.go` still carries a pre-memo sentence** in one
   comment path if any survived; grep `very next request` once in wave 5.
7. **Subagent fan-out needs an artifact check** as part of the dispatch loop.

## f) Next (ordered)

<!-- check-rows:ledger -->

| #      | Item                                                                                                                                                                                                                               | Owner / note           |
| ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------- |
| 1      | CI verdict for `c659478d` (the foreign templ hash fix): confirm main is green again before claiming wave 3                                                                                                                         | first thing            |
| 2      | Trim ≥ 9 honest app LOC in scratch (candidates read: `app.go` header rules block, SSO nil-comment, AdminService doc)                                                                                                               | no pin move            |
| 3      | Wave 4 / T10.1 `TestNewFailureShutsThePartialContainer` (a directory named `system.db`; audit log shows `event=shutdown`)                                                                                                          | print-first            |
| 4      | Wave 4 / T10.2 fd-count assertion around a failed `newCqrs` (invalid observability mode), 20× for flakes                                                                                                                           | plan T10.2             |
| 5      | Wave 4 / T08.2–T08.3: print the `event=health_check` line with `DO_AUDITLOG_ENABLED=1`, then pin on/off                                                                                                                            | plan D7                |
| 6      | Land wave 4 (T09 + T10 + T08 + trims) atomically with CHANGELOG lines (Added: failed builds release; Added: DI audit records health batches)                                                                                       | this train             |
| 7      | T09.5: standalone `cqrs-lint` on the two new `_ =` cleanup lines (directive form, one physical line)                                                                                                                               | plan T09.5             |
| 8      | Close or write down the T09 flight-recorder gap (close the trace in the failed-build defer, or a written site ruling)                                                                                                              | decision, then code    |
| 9      | Live proof T07.5: dashboard on + counting fake CRM, ≈ 2 hits over 12 s                                                                                                                                                             | plan T07.5             |
| 10     | Wave 5 / T11.2 README probe block: `/healthz` names `sqlite`, `blob-dir`, `cqrs` + conditional legs; the ≤ 10 s revocation note                                                                                                    | plan T11.2             |
| 11     | Wave 5 / T11.4 error-contract prose: drop the lag sentence; stack-runbook sync row (a failed worker now pages)                                                                                                                     | plan T11.4             |
| 12     | `health_crm_test.go` fence sentence: the stack does NOT fence the probes with `remote_ip`                                                                                                                                          | plan T11               |
| 13     | Wave 5 / T12.1 AGENTS.md health bullets (journal leg critical, lag clause gone, CRM one row + memo, injector-path timeout); ≤ 377 lines                                                                                            | plan T12.1             |
| 14     | Plan: STATUS header + §10 rows for T01/T05/T06 (with the D1 deviation), T03/T04, T02/T07, and the T07 detection-delay note                                                                                                         | this train             |
| 15     | Review report errata block (annotate, never rewrite)                                                                                                                                                                               | plan T12.2             |
| 16     | TODO_LIST strike of the P0 journal-leg row + re-point the four harvested rows (`--pre-flight` first)                                                                                                                               | plan T12.3             |
| 17     | `docs/lessons.md`: "lag is idle time — prove a health verdict against an IDLE system" plus the stale-scratch landing lesson                                                                                                        | plan T12.4             |
| 18     | Cross-repo TODO row: public probes at the vhost (`limit_req` + body scrub, or fence) + runbook sync                                                                                                                                | plan T12.5             |
| 19     | Wave 5 / T13 upstream ask draft, solo or after the 22:23 usage reset, `docs/drafts/cqrs-lite-asks/`                                                                                                                                | owner files            |
| 20     | T14: `nix fmt` authority check, `go vet ./...`, arch tests (depth, wiring parity, DO-1)                                                                                                                                            | plan T14.1             |
| 21     | T14: full `go test -count=1 ./...` and the race suite (CI's red hid it; never ran on wave 3)                                                                                                                                       | plan T14.2–T14.3       |
| 22     | T14: smoke run on a fresh binary, every scenario                                                                                                                                                                                   | plan T14.4             |
| 23     | T14: live idle proof (zero-config + dashboard on, one inbound, wait 60 s, `/healthz` 200)                                                                                                                                          | plan T14.5             |
| 24     | T14: `BUILDFLOW_NO_RESULT_CACHE=1 nix develop -c buildflow` incl. branching-flow on the Deps literal lines                                                                                                                         | plan T14.6             |
| 25     | T14: `scripts/ci-verdict.sh` for every landed sha, recorded in plan §10                                                                                                                                                            | plan T14.7–T14.8       |
| 26     | Trash the `/tmp` leftovers (`wp-train`, `w3keep`, helper scripts, logs)                                                                                                                                                            | last step              |
| 27     | Owner: public-probe decision (limit_req + scrub vs loopback fence)                                                                                                                                                                 | §g question 1          |
| 28     | Owner: revocation blind window acceptance or memo-only-on-dashboard                                                                                                                                                                | §g question 2          |
| ~~29~~ | ~~Owner: file the upstream asks or keep drafts~~ → owner call, open — the two drafts live in `docs/drafts/cqrs-lite-asks/` (backlog-aware projection staleness, 2026-12-03) and are tracked by TODO_LIST; filing stays the owner's | §g question 3          |
| 30     | Foreign: the 06-50 number-first-lines report is dprint-unformatted with 1 unharvested §f item (audit-all 83 > 82)                                                                                                                  | fix-forward, untouched |

## g) Questions I cannot answer from the repo

1. **Public probes:** keep `/healthz`, `/livez`, `/startupz` reachable through the
   stack's vhost with `limit_req` + 503-body scrub for non-loopback clients, or
   fence them loopback-only like `/metrics` and `/health`?
2. **Revocation delay:** is the ≤ 10 s blind window for a REVOKED CRM token on
   `/healthz` (the price of the success memo) acceptable, or should the memo apply
   only to the dashboard's batch path?
3. **Upstream filings:** GO to file the go-cqrs-lite backlog-aware-staleness ask
   and the samber/do health-path issue, or keep both as drafts?
