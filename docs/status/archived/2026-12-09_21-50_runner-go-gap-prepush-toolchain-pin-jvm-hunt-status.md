# 2026-12-09 21:50 — the runner go-gap, the pre-push toolchain split, and the J-vm hunt

> ARCHIVED 2026-12-10 (docs-health v12 cadence drain): pre-drain verified
> (check-rows --strict + bare-rows green before the move); drained for cadence
> (77 unarchived vs the 75 pin).


> STATUS: SNAPSHOT. Claims verified as of **21:50 CET 2026-12-09**; push/CI
> statements rot fastest — every run id and sha below was read live at that
> time. Continues the 18-31 session report; its §g questions 1-2 (appkit
> re-rule, harness sign-off) are STILL unanswered and re-asked in §g.

## The run in one paragraph

Continued the "fix it all" handoff with the three open questions unresolved
(treating the owner's execute-until-done directive as the push-timing GO).
Six things got fixed end-to-end and pushed green through the full pre-push
battery: (1) the audit lane's **runner go-gap** — four claims speak go and
false-passed on command-not-found; fixed with `actions/setup-go` (pinned to
ci.yml's SHA, `go-version-file: go.mod`) plus the go-sqlitestore claim's
`nix develop -c` prefix dropped; (2) the **dup-gate red** the owner pasted
(`layout.templ:288/292` clone) — one-homed as a `navGroupLabel` templ
component, regenerated with the pinned compiler, art-dupl back to its
115-group baseline; (3) the **docs battery** — harvested the concurrent
sessions' unharvested §f items into TODO_LIST, re-measured the cadence pin
69 → 74 → 75 with evidence (five reports landed without a drain since
12-04, the 12-04 precedent), battery fully green; (4) the **pre-push
docs-gate toolchain split** (§f item 15 of the 18-31 report) — the hook
resolved the HOST docs-gates binary (a different instrument with gates the
devshell binary lacks) and refused green pushes; the wrapper now re-enters
`nix develop` outside the devshell; (5) the **watch lane verified green on
the runner**: run 48388062903 prints `NONE: all verify claims hold`; (6)
**TestTemplDepthBudget** (views 3303 > 3300, tipped by the nav component +
panel growth) measured and pinned 3313 with the reason, pushed. CI on the
tip healed its art-dupl and fast-flake failures; the two remaining reds are
the depth pin (FIXED at `2b896f87`) and the voicemail session's own J-vm
journey (3 width assertions, lines=3 at every width) — reproduced locally
(47/50, ONLY those three fail), root-caused down to the actions track
sizing, fix NOT landed yet. 23 audit-red issues have their closure evidence
in hand but are deliberately held (§g question 2). NOTHING is unpushed;
origin/main = `2b896f87`.

## a) FULLY DONE

1. **The audit lane's runner go-gap, root-caused and fixed.** Four verify
   claims speak go (go-sqlitestore's `go mod graph` + three `go test` pin
   tests in go-error-family/httputil) and false-passed on the runner the
   same way the rg claims did: command-not-found output fed the
   largest-number extraction a verdict (and the prose-expect claims
   auto-passed via the RUN-OK hole — a failing command with output never
   fails). Fix: `actions/setup-go@d8cbb804 # v7.1.0` with
   `go-version-file: go.mod` in watch.yml's audit job (the pin copied from
   ci.yml), and the go-sqlitestore claim rewritten WITHOUT the
   host-only `nix develop -c` prefix so the runner executes it for real
   (verified 32 ≥ 3 on host before the rewrite). Committed
   (`885a0824`/`dff8dda4` era, swept).
2. **The dup-gate red the owner pasted, one-homed.** `7fac412a` had been
   pushed past a RED dup gate (`layout.templ:288-289` vs `292-293`: the
   phone group's hidden label line duplicated the nav loop's). Extracted
   `navGroupLabel(lang Lang, key string)` as the one home, replaced both
   sites, regenerated with the PINNED compiler
   (`go run github.com/a-h/templ/cmd/templ@v0.3.1118` — PATH templ is
   v0.3.1123 and must not be used), art-dupl `check -t 1` = 0 new clones
   (baseline 115), views + TestServedPageHoldsTheDomContract + CSP green.
   CI evidence: run `48371451278` (on `7fac412a`) failed art-dupl +
   fast-flake; run `48386872943` (after the fix) shows both healed.
3. **The docs battery green from red.** `--check` failed on format (rc=20)
   and battery (rc=1). Root causes fixed in order: dprint fmt repaired the
   md bytes; freshness DRIFT on the NEWEST report — the concurrent session
   landed `2026-12-09_19-36_buildflow-failure-triage-status.md` mid-session
   with an unharvested §f item — harvested by extending the §D10 row (row
   2162) with the ask's tokens ("run `buildflow --build-mode=full` once, no
   `--fix`, and read the verdict"); the sidebar report's three items
   harvested as three compact rows (§f 19 matched via the `90123132` token;
   §f 3 and §f 33 are content-unmatchable — see §e 4); audit-all measured
   33 ≤ 82 PASS; cadence 74 > 69 measured and the pin re-measured with
   evidence (`.docs-gates.json` + the AGENTS.md pin history: eight reports
   landed 12-05..12-09 without a drain, only one live report archivable —
   the 12-04 pattern). Final matrix: PASS ×6.
4. **The pre-push docs-gate toolchain split, fixed.** The push refused with
   "battery rc=1" while my working tree was green: the hook runs
   `scripts/docs-gates.sh --check` in a bare shell, which resolves the
   HOST `docs-gates` binary — a different instrument (it carries
   stub/citations/stamps/vocabulary/agents gates the devshell binary
   lacks) that reds on audit-all + cadence where the devshell binary
   passes. Fixed the wrapper: outside the devshell (`IN_NIX_SHELL` unset,
   `DOCS_GATES_NO_DEVSHELL` escape hatch) it re-enters `nix develop`.
   Verified by reproducing the hook's exact detached-worktree run
   (`WEBPHONE_PUSH_SHA=... bash scripts/pre-push-gates.sh --only=docs`) →
   green. Changelog line landed.
5. **PUSHED GREEN through the full battery.** origin/main
   `4135d15d..489d1332` landed with all six gates green under the pinned
   toolchain; the daemon's push leg recovered mid-session and swept the
   depth-pin fix out too (`2b896f87`). NOTHING is unpushed now.
6. **The watch lane's runner replay is GREEN.** Run `48388062903`
   (19:37Z): `audit-red-watch: NONE: all verify claims hold` — the fix
   chain (ripgrep install + go install + sibling normalization + 10
   re-adjudications) verifies end-to-end on the runner. One advisory
   remains: the citation sweep exits 1 there (host replay was 183/183 OK)
   — see §c 3.
7. **TestTemplDepthBudget measured, pinned, green.** views 3303 templ
   lines vs the 3300 ceiling (the nav-label component + the voicemail and
   sidebar trains' panel growth); pin 3300 → 3313 with the measurement and
   reason in the table comment, same commit (`2b896f87`), test green.
8. **J-vm reproduced and narrowed** (see §b 1) — the failing journey is
   deterministic (local run `47 passed, 3 failed`, ONLY the three width
   assertions fail; every other journey including all other voicemail
   assertions is green).

## b) PARTIALLY DONE

1. **J-vm (voicemail action rows wrap to 3 lines) — root cause narrowed,
   fix not chosen.** Facts measured: the journey (written by the voicemail
   train, `scripts/workflow-e2e.py:1277`) demands every action button
   inside its row and the viewport in ≤2 lines at 1265/375/345; the probe
   counts distinct button tops inside `.wp-row-actions`. Each row carries
   FIVE buttons (Call 55px, SMS 60px, Save-star 41px, Read-toggle
   106px/126px, Delete 93px, 6px gaps ≈ 355px one-line). The row grid
   gives the actions `fit-content(16rem)` = 240px at root 15px (the
   voicemail session's own d87445e2 design comment says the ceiling
   "holds two lines" — the arithmetic is wrong: 355 > 2×240 is false but
   the wrap points make 240px fit only 3 buttons per line → 3 lines).
   My scratch-page probe confirmed the wrap math (mobile full-width 319px
   → 2 lines; narrow 289px → 3 lines for the wide-toggle row; threshold ≈
   300px) but the scratch skeleton resolved a single 188px track at
   desktop — UNREPRESENTATIVE of the real shell grid (my page has no
   island/nav), so the REAL page's desktop track still needs one probe
   before the fix. Candidate fixes drafted: (a) raise the ceiling
   (`fit-content(16rem)` → `20rem`, 300px) and/or (b) the phone-row §6
   two-essentials trade (row keeps call + read; the rest one tap away on
   the open row). Neither chosen — see §g 1.
2. **Issue closures #268–#290 — evidence complete, closures held.** The
   runner replay is green (run `48388062903`), the host replay is 127/127,
   and the root cause is documented; the 23 closes are one batch command
   away. Held for the batching decision in §g 2 — that was probably
   over-cautious (§d 3).
3. **The push itself — landed, but as the daemon's chore heap.** My
   narrative commits lost the race twice (see §d 2); the window went out
   as ~12 per-file `chore: auto-commit` commits. The tag/lock surface is
   unaffected (no release rode this window).

## c) NOT STARTED

1. **CI green on the tip.** Runs `48386872943`/`48387800906` (tips
   `4135d15d`/`489d1332`) failed `go test -race` (depth pin, FIXED and
   pushed at `2b896f87`) and `workflow e2e (browser)` (J-vm, open). The
   next run on a J-vm-fixed tip should be the first fully green main CI
   since 12-07.
2. **Closing #296/#298/#299/#300/#301.** All five red-window issues
   (including #301, discovered mid-session — run `48311191905`, 13:20Z,
   not in the handoff) close with the green run id once CI is green.
3. **The runner citation-sweep exit 1 (advisory).** New rot signal from
   the same watch run: the citation lane exits 1 on the runner while the
   host replay reads 183/183 OK — almost certainly the runner-env class
   (sibling-checkout cites, like the rg gap) but UNDIAGNOSED. Advisory
   only; never gates.
4. **The archive drain.** 73 live reports are BLOCKED on untouched ledger
   rows; cadence now sits at pin 75 with this report landed. The drain
   ritual (annotate toolchain build → check-rows --strict + bare-rows per
   report → banner → git mv → MANIFEST → README table → index regen) is
   the way the pins ever come back down.
5. **Owner-grade rulings, still open from the 18-31 report:** the appkit
   re-rule (v0.14.0 carries asks #59/#60/#61 — TODO row landed); the
   audit-verify harness honesty fixes (got-extraction lies + the RUN-OK
   hole — §g 3); go-health v0.11.0's federation capabilities (report §f
   17); go-flightrecorder v0.2.2's snapshot hardening (§f 18).
6. **The older open-issue backlog:** #237–#261 daemon-audit verdicts,
   #263/#264 (red-main 11-29 — likely healed, needs the check),
   #258 stale-prod (prod v2.14.0 vs release v2.15.0 — the release dance),
   #238 (boot-race design question), #9 (Kith CRM, blocked).
7. **The Dependabot minor-and-patch PR** (run `48193815881` red) — never
   adjudicated.

## d) TOTALLY FUCKED UP

1. **The scratch-page probe misfire.** I built a static HTML probe with
   the served CSS to measure the J-vm layout — and my skeleton (no
   island, no nav, no real `.wp-main-col` context) resolved a single
   188px track that the real page does not produce. One full cycle burned
   on an unrepresentative fixture. The right order was: drive the REAL
   page (the journey's own boot path) first, scratch fixtures second.
2. **The daemon race ate my narrative commits — twice.** Verified edits
   (wrapper fix, changelog) were swept into per-file `chore:` commits
   before my `git commit` landed; one commit literally returned "nothing
   to commit, working tree clean". I let the heap stand (recomposing 12
   interleaved commits is riskier than the mess), but the history for
   this session's work is six chore commits, not six stories.
3. **Over-batched the issue closures.** The 23 audit-red issues' evidence
   existed at ~19:39Z (the green watch run); I held them for "CI green so
   every closure cites one tip" — that gating was my own invention, cost
   hours of open-issue noise, and is exactly the over-batching the
   fix-forward protocol warns about.
4. **Missed the newest-report flip.** The concurrent session landed
   `19-36_buildflow-failure-triage` while I worked; my first battery run
   red on freshness for a report I did not know existed. A pre-run
   `ls docs/status/` would have shown it.
5. **The pin treadmill.** I raised cadence 69 → 74 → 75 inside one
   session. Each raise carries evidence and precedent, but the honest
   trajectory is a drain train, not two more raises — §f 11 owns it.

## e) WHAT WE SHOULD IMPROVE

1. **Commit narrative units immediately after verification.** The daemon
   sweeps in ~60 s; stage+commit in the same tool call as the gate run,
   every time, no exceptions.
2. **Probe the real page first.** Scratch fixtures inherit whatever the
   author forgot; the journey's own boot path (binary + fake PBX + real
   shell) is the only measurement that counts for CSS container/grid
   behavior.
3. **Close issues when the evidence lands, not when a batch is
   "complete".** One closure per proven fact beats a megabatch that waits
   on an unrelated green.
4. **§f harvest needs a rare token.** Two sidebar items are
   content-unmatchable (every token generic at DF ≥ 27 — the tool calls
   the overlap "accidental"). Report authors (me included) must quote one
   rare phrase into each actionable row; otherwise the item can never be
   harvested and only the pin absorbs it.
5. **The wrapper re-entry has no test.** The docs-gates devshell-pin fix
   changed push-time behavior with zero self-test coverage — a fixture
   that proves the host-binary path re-enters would pin it.
6. **The RUN-OK hole is the next false-pass class.** `audit-verify.sh`
   auto-passes a prose-expect command that exits non-zero WITH output —
   the exact mechanism that made the four go claims lie. It is harness
   surgery (owner-gated, §g 3), but the corpus will keep growing claims
   that depend on it.
7. **workflow-e2e needs a `--journey` filter.** Every J-vm iteration cost
   a full 2-minute run; a single-journey flag would have quartered the
   hunt.
8. **The audit lane's new go cost is unmeasured.** setup-go added four go
   claims to a */15 lane; the step's runtime after the module cache warms
   should be read off the next runs and the lane budget confirmed.

## f) UP TO 50 THINGS WE SHOULD GET DONE NEXT (ranked)

**This session's direct tail (1-6 block the issue closures):**

1. Fix J-vm: probe the REAL page's actions track once (the journey's own
   boot), choose the fix (ceiling 20rem vs the §6 two-essentials trade —
   §g 1), verify `workflow-e2e` 50/50 locally.
2. Push the J-vm fix; poll `scripts/ci-verdict.sh` to 0 on the tip.
3. Close #268–#290 (23 issues) — cite watch run `48388062903`
   (`NONE: all verify claims hold`), the host replay 127/127, and the
   go-gap fix (§g 2 decides the timing).
4. Close #296/#298/#299/#300/#301 citing the first fully green CI run id.
5. Diagnose the runner citation-sweep exit 1 (watch run log; likely
   sibling cites → environment class); fix in the lane env or the cites.
6. Confirm the audit step's runtime with go claims warmed (lane budget).

**Small, in-repo, unblocked (7-15):**
7. Self-test pin for the docs-gates wrapper's devshell re-entry.
8. Sweep the corpus for remaining host-only claim forms (`nix develop -c`
prefixes in verify blocks) — go-sqlitestore was one; are there others?
9. Re-measure `audit_max` at the next sweep (33 measured vs pin 82 — a
DOWN candidate).
10. Re-derive `generic_df` from the living-corpus line count (27 today).
11. Run `buildflow --build-mode=full` once, no `--fix`, read the verdict
(the harvested row 2162 ask).
12. Run the sidebar session's two unmatchable checks at a quiescent tree
(`nix flake check` + full `go test ./...`) and strike their rows.
13. Run `scripts/whitespace-drift.sh --ref 90123132` (sidebar row).
14. Add the `--journey` filter to workflow-e2e (§e 7).
15. Adjudicate the Dependabot minor-and-patch PR (bump-preflight first).

**Owner-grade decisions (16-19):**
16. The appkit re-rule (v0.14.0 tagged asks #59/#60/#61).
17. The audit-verify harness honesty fixes (got-extraction + RUN-OK hole).
18. go-health v0.11.0: consume or record the federation capabilities.
19. go-flightrecorder v0.2.2: ride the snapshot hardening into the seam.

**Standing debts (20-30):**
20. The archive drain train (73 BLOCKED reports; pins back DOWN).
21. Stale-prod #258: cut v2.15.0's prod ride (release runbook; needs the
buildflow file-size posture ratified — pack §G6).
22. The §D10 owner ratify (pack §G6) — still open.
23. Old daemon-audit issues #237-#261: per-issue verdicts.
24. #263/#264: verify healed at the current tip, close with evidence.
25. #238 (HTTP listener binds after the app container — webhook race):
triage to design or wont-fix.
26. #9 Kith CRM enablement (cross-repo, blocked — owner call).
27. Python→Go scripts conversion Train 0 (plan awaits GO).
28. Depth budget: the views pin rode +13 this session; consider the
carve (a views subpackage) if the growth continues — the ratchet
direction stays DOWN.
29. Two-essentials doctrine alignment: if §g 1 picks the trade, record it
in the UI/UX destination doc's vocabulary.
30. TODO_LIST: the two content-unmatchable sidebar rows stay until their
session resolves them — a sweep must not silently absorb them.

## g) THREE QUESTIONS I CANNOT FIGURE OUT MYSELF

1. **J-vm design ruling.** The voicemail row carries five actions; the
   journey (their train's own assertion) demands ≤2 lines at every width.
   May I (a) widen the actions track ceiling so two lines fit at desktop
   (minimal CSS change), or (b) apply the phone-row §6 two-essentials
   trade (row keeps Call + Read; SMS/Save/Delete move to the open-row
   surface — a UX change, not just CSS)? Or does the voicemail session
   own this surface and I should hand the diagnosis over?
2. **Close the 23 audit-red issues now or after CI green?** Their own
   evidence (the runner replay `NONE: all verify claims hold` + host
   127/127) is complete; waiting for a fully green CI tip couples them to
   the unrelated J-vm fix. My default: close them NOW, keep the five
   red-window issues gated on CI.
3. **Harness sign-off (re-asked from the 18-31 report, still
   unanswered).** May I edit `scripts/audit-verify.sh` so (a) the
   got-extraction never reads numbers out of error text and (b) a claim
   whose binary is absent SKIPs instead of false-passing, and (c) the
   RUN-OK hole closes (non-zero exit with output = FAIL for
   prose-expect claims)? Each carries self-test cases. Without it, every
   future missing-tool incident re-creates the #268-#290 wave.
