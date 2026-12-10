# Audit-verify lane heal, templ vendorHash chaos, and the red-main triage — session status

> ARCHIVED 2026-12-10 (docs-health v12 cadence drain): pre-drain verified
> (check-rows --strict + bare-rows green before the move); drained for cadence
> (77 unarchived vs the 75 pin).


> Claims verified as of **2026-12-09 18:31 CET**. Tip `3192a6ed`; **22 commits unpushed** (daemon
> push leg stalled again since 14:08). Push/CI statements rot fastest — timestamped, not timeless.
> Scope: this session only (audit-red wave #268–#290, the templ hash break, daemon-audit
> adjudications #292–#294). No other research done.

## The run in one paragraph

The session opened on 30 open issues. Three threads got worked: (1) the **templ vendorHash
break** — a daemon sweep pasted the templ _source_ hash into the _vendorHash_ field, killing
every nix build (devshell, CI nix jobs) since 13:39; fixed and verified (devshell green).
(2) The **audit-verify red wave** (#268–#290, 23 fleet reports, red since 2026-12-03 16:44) —
diagnosed to its root: ubuntu-latest dropped ripgrep, so all 111 rg claims died as
`bash: line 70: rg: command not found` whose line number the harness's largest-number
extraction reported as the got-value (`got 70` for every claim), and five reports carried
host-absolute fleet paths the runner can never run. Fixed on the environment (watch.yml now
installs ripgrep) and the report side (8 commands normalized to the `../<lib>` sibling form the
harness already skips when absent) — which unmasked **10 genuinely rotted claims**, all
re-adjudicated with provenance. Full replay: **127/127 green, citations 183/183 OK**.
(3) The **daemon-audit flags** #292–#294 — adjudicated human-verdicts with evidence and closed.
Runner-side proof of the lane fix is still owed (nothing pushed).

## a) FULLY DONE

1. **templ vendorHash fixed** (`0454c79b`): `nix/packages.nix` vendorHash restored to
   `SI3Y7eqw…` — the value nix itself reported as `got:` and the pre-blanking value from
   `0d4e3b33^`. Verified: `nix develop -c true` builds the full devshell (go1.27.4 banner).
2. **Wave root cause proven, not guessed**: every `got 70` decoded — line 70 of
   audit-verify.sh is the eval line; a missing `rg` produces exactly that error string into the
   captured output. Verified host-side that all claims pass (cmdguard 6/6) before touching
   anything, then re-verified post-fix.
3. **watch.yml heal**: a named install step (apt ripgrep) before the pinned audit step; the
   audit step name untouched (the tip-unchanged skip reads it back). Failed install reds the
   workflow = the lane's own broken-watcher signal, per the workflow header.
4. **8 fleet-checkout verify commands normalized** to `../<lib>` sibling form
   (cmdguard ×2, go-branded-id, go-etag, go-sse, go-codec, go-cqrs-lite, go-credentials-store,
   go-datastar) — SKIP on the runner, still run on the host. Report-side, per the doctrine.
5. **10 rotted claims re-adjudicated in place, with provenance** (the drift the noise was
   drowning): go-appkit ×7 — flightrecorder v0.2.2 pin (atomic-snapshot fix, 2026-11-28),
   go-health v0.11.0, root tag v0.14.0, flightrecorderhealth v0.1.8, 14 satellite families
   (`appshell` the newcomer), `go 1.27` bare directive (the 1.27.3 hold over, `ab00e34f`),
   and **the sharpened re-rule trigger FIRED** — root `v0.14.0` (2026-12-07) contains `7adc8f3`,
   so the three asks #59/#60/#61 are TAGGED; go-datastar — the riding lane moved
   (dashboard #41 adopted go-datastar v0.7.0, 2026-12-06); go-health — pin v0.11.0 recorded as
   the additive federation release (upstream 2026-12-04, bumped 2026-12-08); go-retry — the
   attempt threading moved into `chatloop.Ladder` (2026-12-03 supervisor train; claim re-pointed
   at `chatloop.NewLadder`, both receivers verified).
6. **Stale cite fixed**: go-health.md `app.go:700,755` → `598,654` (app.go shrank in the
   authwiring carve) — citation-sweep now 183/183 OK, corpus back to zero bad cites.
7. **Daemon-audit issues #292/#293/#294 CLOSED with verdicts**: 64d0ada and a22eef8 carried real
   session trains (supervisor waiter; samber-do health review) swept mid-flight — not the
   forbidden class; the go.sum delta in 1d9bae9 is tidy fallout with NO go.mod delta (not a
   dependency bump). The flagged whitespace drifts are healed — `TREEFMT_NO_CACHE=1 treefmt
   --fail-on-change` over the four flagged Go files reports 0 changed today.
8. **Full replay green**: `audit-verify: 127 passed, 0 failed, 0 skipped of 127` on the host.
9. **TODO row pre-flighted SAFE and landed**: the appkit re-rule (owner-grade) in
   `docs-gates freshness . --pre-flight` — no historical item flips to DRIFT; preflight json
   trashed (daemon-poisoner class).
10. **CHANGELOG entry** for the lane heal (3192a6ed, detailed commit message).

## b) PARTIALLY DONE

1. **The wave fix is not runner-proven**: nothing is pushed (22 commits parked on local main;
   the daemon push leg stalled again at 14:08). The next watch run after a push must show
   `NONE: all verify claims hold` — until then the heal is host-verified only.
2. **Issues #268–#290 (23) still OPEN**: fix landed, closures withheld until the runner replays
   green — closing before that proof would be claiming an unverified verdict.
3. **Red windows #296/#298/#299 and #300 still open**: my vendorHash fix removes ONE of main's
   red causes; the voicemail session's CSS/templ train is the other and is IN FLIGHT (their
   app.css/i18n.go/layout.templ edits swept mid-session, more landing). Closures wait for a
   green `ci-verdict.sh` on the pushed tip.
4. **The harness honesty gap is diagnosed, not fixed**: the `>=` comparator turns a missing tool
   into a false PASS (the go-sqlitestore `nix develop -c go mod graph | grep -c … ≥ 3` claim
   passes on the runner because `got 70 ≥ 3`). Left standing deliberately — it predates this
   session and fixing it means a harness capability change (doctrine: never edit the script to
   make a claim pass; this is the same principle wearing a different hat). Needs an owner call
   or a report-side rewrite.

## c) NOT STARTED

1. The **appkit re-rule adjudication itself** (TODO row landed; the owner-grade question —
   per-surface grading vs `WithStrictReadiness`, `AggregatesOnly` vs the /metrics doctrine,
   `httpx.WithStatus` vs the 202 lane — is untouched).
2. The **Python→Go conversion plan** (Train 0) — awaiting owner GO, untouched this session.
3. The **pre-push hook toolchain split defect** (host docs-gates binary vs devshell binary;
   rowed 2026-12-09 ~01:00) — unfixed.
4. **go-sqlitestore.md nix-claim rewrite** to plain `go mod graph` (kills the false-pass) — not
   done, not rowed.

## d) TOTALLY FUCKED UP (by the systems this session triaged — and by me where true)

1. **The audit-red lane sat noisy for 6 days** (2026-12-03 → 12-09): the 12-03 "fix" cleared one
   failure class (sibling checkouts) while the bigger one (rg missing) kept reding 23 reports;
   23 issues × 6 days of recurrence comments is noise the tracker did not need, and the noise
   MASKED the 10 real rotted claims it exists to catch. The Dec 3 session fixed what it saw and
   stopped; nobody ran the replay on the runner again until the next tip change. Lesson: an
   observer lane needs its first GREEN after every fix, not just a red→"fixed" claim.
2. **The harness's got-value extraction is a lie machine**: largest number in the combined
   output means a bash error's line number becomes a verdict (`got 70`). Every number the lane
   has ever reported in a `command not found` scenario is garbage. This is the systemic defect
   under today's whole wave.
3. **The templ blank-hash window happened AGAIN** (2026-11-20 class, recurrence): someone ran
   the vendorHash recipe in two steps, the daemon swept the placeholder, and main sat red ~45
   min (13:39→14:39) with every nix build broken. The "one command" rule is written down and
   still gets violated.
4. **My own misses this session**: (a) I nearly pushed markdown without `docs-gates --check` —
   dprint owns CHANGELOG/reports in CI and my long prose lines are unverified; caught while
   writing this report, NOT yet run (still owed before push). (b) I spent two long-log detours
   (the 01:20 run's full log, the issues' repeated bodies) before the "got 70 = line 70" decode —
   the mechanism was decodable from the issue bodies alone in one step. (c) I did not notice the
   cadence consequence of dropping this report until writing it (see the banner below).

## e) WHAT WE SHOULD IMPROVE

1. **Observer-lane closure discipline**: a lane fix earns "fixed" only at the first green run of
   that lane; a fix verified on the host is not a fix verified in the lane's environment.
2. **Harness verdict honesty** (owner decision needed): either (a) reports stop using bare `>=`
   with tools the runner may lack, or (b) audit-verify grows a missing-tool SKIP beside the
   sibling SKIP, or (c) the got-extraction stops scanning error text for numbers. Any of the
   three is a deliberate harness change — the doctrine's "never edit the script" guards against
   weakening CLAIMS, not against fixing a lie machine, but the call is the owner's.
3. **The recipe one-command rule needs a mechanical guard**: a blank hash committed by the daemon
   should trip a dedicated watcher (the commit-msg hook can't see the daemon; a watch step
   grepping `sha256-AAAA` in `nix/packages.nix` would have paged in minutes, not 45).
4. **Daemon push leg**: stalled again (14:08 → 18:31+). The 60-min bar keeps getting invoked
   fleet-wide; the underlying leg needs its own fix (this is the third stall in four days).
5. **Run `docs-gates --check` before ANY markdown push** — make it part of the md-edit ritual,
   not an afterthought (dprint's reflow rules are not inferable from the eye).
6. **The fleet reports should state their runner portability contract** — one line per report
   ("all verify commands run in a bare checkout; fleet commands use the `../<lib>` sibling
   form") so the next absolute-path regression is visible in review.

## f) UP TO 50 THINGS TO GET DONE NEXT (prioritized, session-scoped first)

**Push/verify chain (blocks everything):**

1. Run `nix develop -c bash scripts/docs-gates.sh --check` on the md edits (OWED before push).
2. Push the 22-commit window (vendorHash fix + lane heal + the voicemail session's swept
   commits) — manual-push bar clause 1 applies (main red, verified fix in hand); the daemon's
   leg is stalled so the anchor is `b39a80f9`/14:08-class commits.
3. Poll CI to green on the pushed tip (vendorHash heal); re-blame any remaining red via
   `gh run view --log-failed`.
4. Verify the next watch run replays green (rg installed, 8 sibling SKIPs) — the lane proof.
5. Close #268–#290 with the green-replay evidence (23 issues).
6. Close #296/#298/#299 once `ci-verdict.sh` reads 0 on main.
7. Close #300 when the voicemail session's train lands green (their work, their closure —
   or mine with their evidence).
8. Cadence: this report makes the live corpus 73 files — either drain one archived-eligible
   report through the gate-first ritual (strike-safety → check-rows --strict → bare-rows →
   git mv → MANIFEST + README rows) or accept one red freshness run until the next drain train.

**Lane honesty (small, high value):**
9. Owner call: harness change for the `got`-extraction lie (option b/c above).
10. go-sqlitestore.md: rewrite the `nix develop -c go mod graph` claim to plain `go mod graph`.
11. Sweep every report fence for tools the runner lacks (nix is the only known one today).
12. Add the blank-hash watcher (grep `sha256-AAAA` in nix/packages.nix in a watch step).
13. Add a one-line runner-portability contract to each report's verify header.
14. Consider setup-go in watch.yml so the 3 `go test` claims verify for real (cost: ~90 s/run).
15. Row + fix the pre-push hook docs-gate toolchain split (host binary reds on corpus debt the
devshell binary passes).

**Adjudications owed:**
16. The appkit re-rule (TODO row; owner-grade; v0.14.0 carries all three asks).
17. go-health v0.11.0: decide whether any federation capability (ReadView, injector-registered
federations, latched StartupHandler) is wanted — the report records it as unconsumed.
18. go-flightrecorder v0.2.2: confirm the snapshot-write hardening rides the flight-recorder
seam's next touch (traces ride the backup tar — the durability fix is relevant there).

**Pre-existing debts surfaced but untouched (rows/known items):**
19. Python→Go scripts conversion Train 0 (plan awaits GO; chromedp pin via goModules recipe).
20. Harvest the voicemail report §f 11 (owner eye check) — already rowed as the tail of TODO_LIST's "**Pre-push docs gate runs the HOST toolchain when host go is on PATH**" row; no second row needed.
21. Daemon-audit verdicts for future flags stay human — keep the evidence-first ritual.
22. The `work/lint/webphone/eventcatalog/package.json` churn keeps riding daemon sweeps (three
commits this week) — either gitignore the work tree or make the catalog writer stable.
23. `seam_toggles_test.go` loop-var cleanup (`919c1f9c`) — verify the removed `field := field` /
`method := method` copies are genuinely dead on the go1.27 floor (linter said so; confirm
one test run).
24. CHANGELOG `[Unreleased]` grows long — cut it at the next release train.
25. The docs-gates cadence pin's way-back-down is the archive drain — schedule a drain train
(the corpus is at its cap with three 45-day-old candidates by the oldest_days rule).

**Anything after 25 waits for the push chain to land; nothing below is this session's debt:**
26–30. The standing watch calendar's due rows (erraudit monthly re-measure was due 2026-12-08 —
overdue; buildflow quarterly 2026-12-20; credentials 2026-12-30).
31–40. The TODO_LIST harvest sections' open rows (CI single-job-family trigger, formatter guard
for daemon commits, MMS attachment DOM ids, stack browser E2E re-run, buildflow timing
rebaseline, island spec gaps, TestEveryComposerCanTrim, disk-floor test stability,
chatloop.Ladder naming in AGENTS.md, release-runbook hash-diff line).
41–50. The Python→Go plan's later trains (smoke, e2e, utilities, capture/decommission) once
Train 0 is GO'd — each with its parity gate per the plan's §9.

## g) QUESTIONS I CANNOT FIGURE OUT MYSELF

1. **Appkit re-rule**: v0.14.0 now TAGS the three asks (#59/#60/#61). Does that reopen the
   preset/framework migration question NOW (the fleet frame said "webphone migrates LAST once
   the walls exist upstream" — they exist), or does the demand gate stay closed until a wedge
   incident? My read: the per-surface grading wall is still real (appkit grades per CHECK,
   webphone per SURFACE — `WithStrictReadiness` is strict-everything, not per-surface), so the
   ask #59 is only HALF shipped for us. Is that the ruling?
2. **Harness verdict honesty**: may I change audit-verify.sh's got-extraction (stop letting bash
   error text supply verdict numbers; SKIP when a command's binary is absent)? It is a doctrine
   exception (never edit the script) — but the current behavior manufactures false verdicts in
   both directions (false FAIL today, false PASS under `>=`). If yes, it carries its own
   self-test cases.
3. **Push authorization**: 22 commits sit unpushed (daemon leg stalled 4h23m), including the
   concurrent voicemail session's swept mid-train files (app.css, login.css, templ regen) and my
   vendorHash fix + lane heal. Push now under clause 1 (main red, fix in hand), or hold for the
   voicemail session to finish its train so their bytes land complete? Note: their train is
   INCOMPLETE on main either way — main red includes their CSS state.
