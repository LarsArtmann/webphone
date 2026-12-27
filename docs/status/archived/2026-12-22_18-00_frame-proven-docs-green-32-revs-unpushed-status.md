# 2026-12-22 — Frame proven, docs battery green and back at the pin, 32 revs still unpushed

> ARCHIVED 2026-12-26 (docs-health sweep): cadence drain — the live count sits at the pin (76/76); this 2026-12-22 snapshot is superseded by the living docs (its open rows are struck with evidence). Archived gates-first: check-rows --strict and bare-rows both pass.

> **Claims verified as of 18:00 CET 2026-12-22; repo, origin and CI re-read at 17:58 CET (working
> tree clean, HEAD `334e2f07`, origin `f0206006`, 32 revs ahead).** This report describes HEAD
> `334e2f07` and supersedes the 06:35 report of the same day. Other sessions' work is mentioned
> only where it intersected this one.
>
> **Verified here, with fresh commands:**
>
> - `docs-gates run .` with the flake's pinned binary at 12:35 CET: freshness, audit-all (451
>   reports, 0 unharvested), annotate, routing and cadence all PASS, 76 unarchived against the pin
>   76 (log `~/.cache/wp-gv/dg-run8.log`).
> - `scripts/pre-push-gates.sh` at 11:30 CET: every gate green, rc 0; its pre-drain sweep then
>   listed `READY 1 / BLOCKED 75` (log `~/.cache/wp-gv/gates/pre-push-final2.log`).
> - `scripts/ui-capture.py --self-test` at 06:55 CET: all checks pass (the pixel-diff math is
>   skipped on the host python, pillow not installed).
> - The daemon journal, read 11:41 to 12:35 CET: `deletion guard: refusing to sweep deletions of
>   recently-written or keep-listed files; commit deferred` for this repo, then four heuristic
>   commits at 12:35 that landed the archive move.
> - The daemon source (`~/projects/projects-management-automation/pma-daemon/deletionguard.go`,
>   `config/config.go`): the guard window defaults to 30 minutes and counts only writes the daemon
>   observed; `/etc/projects-management-automation/service.yaml` carries no override.
>
> **NOT verified here:**
>
> - `git fetch` and `scripts/ci-verdict.sh f0206006` at 17:58 CET (the read took six minutes on a
>   failing ssh multiplex socket): origin `f0206006`, 0 behind, CI concluded `failure`; ten open
>   tracker issues match red-window or red-main (#326 to #331, #333 to #335, #340).
> - `nix flake check`, a full `buildflow` run and the stack browser E2E were not run in this
>   session (nix contended).
> - A full `go test ./...` is not proven at this tip: the drain subagent ran it twice under load
>   (three FAIL flags on the first run, none on the second) and cited only the 2026-11-11 record.
>   The last clean proof of the suite is CI's `go test -race` on `f0206006`; nothing under
>   `internal/` changed since.
> - The 75 reports the pre-drain sweep lists as BLOCKED were not read.

## TL;DR

The product work of this session is done and on origin: the Google Voice frame (icon rail,
workspace sheet, docked phone column, search-field top bar with the round plus popover), built as
templ-components plus Tailwind utilities. `main` on origin is red for a second day, and only
because of the docs battery. That battery is green locally since 2026-12-21 15:55 and again now,
after a second drain this morning; 32 revs hold the fix and wait for a push, which needs an
explicit order. The cost of the wait is visible: ten open red-window trackers, a cadence pin with
no headroom, and an age bar that arrives around 2026-12-25.

## Self-review: forgot / better / still improve

**Forgot (since the 06:35 report).**

- That an archive right after a fresh write gets deferred by the daemon: the auth-front-door move
  sat uncommitted from 11:28 to 12:35 while I told you the daemon "usually picks it up within
  minutes".
- To verify an explanation before writing it down: the first version of the deletion-guard lesson
  claimed yesterday's archives passed because their files were older, which I never checked. It is
  corrected to say the cause is not established.
- To leave headroom under the cadence pin: the 06:35 report itself landed at the pin again.
- That `AGENTS.md` now has 91 bytes of headroom; the next sentence will not fit.

**Better next time.**

- Read the daemon journal the minute a commit fails to land; the cause was in one log line.
- Write a new status report and archive the READY one it supersedes in the same step.

**Still improve.** The docs tooling taxes every sweep: substring token counting, an artifact in
the repo root, and a hand-run harvest after each fresh report. Section e) lists the fixes.

## a) FULLY DONE

1. **The auth-front-door snapshot is drained and archived.** A z.ai subagent struck all 19 ledger
   rows with evidence verdicts (past-record artifacts present in the tree; CI run 43031922522
   success on `75ba79c5`); I spot-checked six commit ids, that CI run, the `loginpage` pin and the
   split fax test files. `check-rows --strict` complete, `bare-rows` clean; the file now sits under
   `docs/status/archived/`.
2. **The docs battery is green again at 76 of 76** (`~/.cache/wp-gv/dg-run8.log`, all five gates
   PASS, rc 0), and the pre-push battery was green at 11:30 (six gates, rc 0).
3. **The deletion guard is understood and recorded.** One sentence in `AGENTS.md` (now 159,917 of
   160,000 bytes) and an entry at the end of `docs/lessons.md` ("The daemon defers a rename of a
   freshly written file").
4. **The capture harness is proven after its last edit.** `scripts/ui-capture.py --self-test`:
   all checks pass.
5. **The 06:35 status report exists, is gated and is harvested.** Its §f rows landed as 7 TODO
   rows and 2 ROADMAP owner calls (pre-flight SAFE).
6. **Earlier in the session (unchanged, see the 06:35 report):** the frame on origin inside
   `f0206006` with CI's product jobs green; five status reports harvested (90 TODO rows, 57
   ROADMAP bullets); six reports archived; tracker issues #332 and #336 to #339 closed; #340
   commented.

## b) PARTIALLY DONE

1. **Main's red is fixed locally, not on CI.** Works: the battery is green on `334e2f07`. Open:
   the push, a CI run read back through `scripts/ci-verdict.sh`, ten trackers to close. Blocker:
   a push needs an explicit order. Effort S plus the CI wait.
2. **Cadence sits at the pin with no headroom.** Works: 76 of 76. Open: this report makes 77 until
   the 06:35 report (READY) is archived; that happens in the same step as this report. Blocker:
   none. Effort S, repeating.
3. **Harvested rows lost exact identifiers.** Works: 97 TODO rows and 59 ROADMAP bullets are in
   the living docs. Open: function names elided where a substring sat at the corpus bar. Blocker:
   the pre-flight's substring matching. Effort M once it counts whole tokens.
4. **The frame's proof is code-level only.** Open: the stack browser E2E, a full `buildflow` run,
   `nix flake check`. Blocker: nix contention and the PBX environment. Effort M to L.
5. **The report backlog is one of 76 done.** Open: 75 reports BLOCKED by untouched tables, the
   oldest 42 days old. Blocker: a truthful per-row drain each. Effort L.

## c) NOT STARTED

1. **Push and CI watch.** Not started: forbidden without an explicit order. Priority: highest.
2. **Stack browser E2E for the frame.** Owed by the release runbook. Priority: high.
3. **Full buildflow and `nix flake check`.** Rows exist. Priority: high.
4. **A German capture lane in CI.** Row exists. Priority: medium.
5. **Drain of the 75 BLOCKED reports.** Not this session's records; the age bar makes it urgent.
   Priority: critical by date.
6. **`AGENTS.md` carve pass.** Row exists; 91 bytes of headroom. Priority: high.
7. **Owner calls on the frame.** The phone navigation call, desktop pad visibility, a changelog
   line for the tw.css heal, a deeper dedup pass. No decision, no work.

## d) TOTALLY FUCKED UP

1. **Origin is red for over 40 hours.** CI concluded `failure` on `f0206006` since
   2026-12-21T00:51:22Z; the only red step is the docs battery; a verified fix has been local
   since 2026-12-21 15:55 CET. Severity: blocks releases and masks new reds. Root cause: the
   battery judged other sessions' unharvested reports and nobody pushes without an order.
   Mitigation: one push.
2. **Ten open trackers describe one continuous red** (#326 to #331, #333 to #335, #340). Severity:
   noise that hides a new failure. Root cause: the red-window lane files per run id. Mitigation:
   none until the push.
3. **Cadence has an age bomb.** The pin is met exactly; the oldest BLOCKED report
   (`2026-11-10_16-03_trunk-screened-reports-fix-pending-release`) is 42 days old against 45, so
   the gate reds around 2026-12-25 even with nothing new landed. Root cause: months of reports
   archived without a drain.
4. **The pre-flight degrades every harvested row.** It counts token SUBSTRINGS per living line, so
   the word report bars `repo` and `thread` bars `read`; three agents dropped real names in four
   rounds each, and the word report is now unusable in new lines. Severity: permanent readability
   loss in `TODO_LIST.md`. Root cause: `tokenDFOver` in `~/projects/docs-gates`.
5. **`AGENTS.md` has 91 bytes of headroom** (159,917 of 160,000). The next lesson cannot land where
   sessions look first. Root cause: carve rows sit behind other work.
6. **The subagent provider hit its five-hour limit three times in two days** (2026-12-21 07:25 and
   10:06, 2026-12-22 about 11:10). The error named a reset at 17:01 today, yet the resumed agent
   answered at 11:20: the timestamp is not a clock to plan on. Severity: hours of idle.
7. **The daemon's deletion guard deferred a finished archive for 67 minutes** with no signal in
   the repository; the cause was one journal line. Severity: low, but it reads as a lost commit.
   Root cause: a guard for restore-kills catching deliberate renames.
8. **CI skipped `CHANGELOG coverage` on the red run**, so the changelog guard has not run in CI on
   `f0206006`. Severity: low (covered locally). Root cause: job ordering.
9. **One train is 32 heuristic daemon commits** with no narrative message. Severity: history
   readability. Root cause: the harness forbids session commits while the repo asks for them.

## e) WHAT WE SHOULD IMPROVE

1. **Count whole tokens in the docs pre-flight.** Impact: exact names usable, no reword loops.
   Fix: word-boundary matching in `~/projects/docs-gates`, then restore the elided identifiers.
2. **Print the near-bar tokens before rows are written.** Impact: culprits avoided up front. Fix:
   a flag on the pre-flight listing tokens at 24 lines or more.
3. **Make the own-report loop one command**: write, pre-flight, land the §f rows, archive the
   superseded READY report. Impact: a fresh report no longer reds the gate in between.
4. **Drain to five under the cadence pin, oldest first.** Impact: removes the age bomb. Fix: one
   subagent per report under the drain protocol, as done twice today.
5. **Show the daemon's deferred commits.** Impact: a 67-minute silence that looks like loss. Fix:
   a visible marker or a shorter window for renames (the owner's daemon repo).
6. **A standing provider order for subagents.** Impact: no idle at the next limit. Fix: one owner
   decision in `AGENTS.md` (83 bytes would not fit; `docs/lessons.md` first).
7. **Decide the commit question.** Impact: readable history. Fix: sessions commit per phase on
   explicit order, or the daemon writes narrative messages.
8. **Write only observed facts into lessons.** Impact: the first guard lesson carried an unproven
   explanation for six hours. Fix: name the open cause instead of filling it.
9. **Make the buildflow docs-gates provider prefer the pinned binary.** TODO row exists.
10. **Self-test the capture harness after every edit to it.** Fix: a commit-time habit.

## f) NEXT (up to 50, highest-impact first)

### Close the red and finish the proof

1. **Push main, then poll CI** until the run on the pushed tip concludes. (Critical; S; Release)
2. **Close the ten red-window trackers** after the first green run. (High; S; Cleanup)
3. **Drain and archive BLOCKED status snapshots oldest first**, before the 45-day bar around
   2026-12-25. (Critical; L; Documentation)
4. **Run the stack browser E2E for the frame.** (High; M; Quality)
5. **Run a full `BUILDFLOW_NO_RESULT_CACHE=1 buildflow`.** (High; L; Quality)
6. **Run `nix flake check` on an idle box.** (High; M; Quality)
7. **Prove the full Go suite at the current tip** on an idle box, after the inconclusive pair of
   runs under load. (High; M; Quality)
8. **Give the CI smoke a German capture lane.** (Medium; M; Quality)

### Docs tooling

9. **Switch the docs pre-flight to whole-token counting.** (High; M; Tooling)
10. **Emit a near-bar token list from the pre-flight.** (Medium; S; Tooling)
11. **Script the own-snapshot loop**, archive of the superseded READY file included. (Medium; S;
    Tooling)
12. **Move the pre-flight artifact out of the repo root.** (Medium; S; Tooling)
13. **Settle the citation suffix form** across the five harvest sections. (Low; S; Documentation)
14. **Repair the one mangled row** in the 2026-12-04 health followup snapshot. (Low; S;
    Documentation)
15. **Make buildflow's docs-gates provider prefer the pinned binary.** (Medium; M; Tooling)

### Memory, daemon and registry

16. **Run the `AGENTS.md` carve pass**: 91 bytes of headroom left. (High; M; Documentation)
17. **Make the daemon's deferred commits visible**, or shorten the guard window for renames.
    (Medium; M; Tooling)
18. **Establish why a bannered rename inside one event window passes the guard.** (Low; S;
    Tooling)
19. **Amend the stale RETIRED ruling** for the branching-flow baseline. (Medium; S; Documentation)
20. **Write the module-adding go.mod lesson** into `docs/lessons.md`. (Medium; S; Documentation)
21. **Deeper dedup pass** over the remaining candidates and the suppressed set. (Low; L; Quality)

### Product calls and release

22. **Decide the phone navigation call**: nine bottom-bar entries on phones. (Medium; S; Feature)
23. **Decide the desktop pad visibility**: collapse by default behind the keypad toggle, or keep.
    (Medium; S; Feature)
24. **Decide the changelog line for the tw.css heal.** (Low; S; Documentation)
25. **Pick the next release train**: prod sits at v2.15.0. (High; M; Release)

### Watchers and process

26. **One tracker per continuous red window**: audit the red-window lane's bucket design. (Medium;
    S; Tooling)
27. **Carry failing-test blame into the watcher's issue body.** (Medium; S; Tooling)
28. **Record a standing provider order for subagents.** (Medium; S; Process)
29. **Settle narrative commits against the daemon.** (Medium; S; Process)
30. **Confirm the J-switch fix with a clean browser E2E pass** (row exists). (Medium; M; Quality)
31. **Make session-resume discipline a standing rule** (row exists). (Medium; S; Process)
32. **Re-run the owner's exact dedup dev command** at HEAD (row exists). (Low; S; Quality)

## g) QUESTIONS (up to 3, unanswerable from the repo alone)

1. **Do I push now?** `main` is 32 revs ahead with the docs battery green on `334e2f07`; the first
   unpushed commit (`60e91d9a`) is this session's, so the manual-push bar is invocable. I did not
   push because the harness forbids it without an explicit order. Origin stays red for a third day
   otherwise.
2. **How do you want the report backlog handled?** 75 reports are BLOCKED by untouched tables and
   the oldest reaches the 45-day bar around 2026-12-25. Options: I batch-drain them oldest first
   with one subagent per report, or you raise the pin, or cadence stays red for a while.
3. **Two UI calls on the frame.** (a) The bottom bar carries nine entries on phones, and both
   "Dial pad" and "Phone" lead to the island: hide "Phone" there, or keep nine entries with short
   captions under the icons? (b) The dial pad is always visible in the desktop island: collapse it
   by default behind the keypad toggle on desktop only, or keep it always visible?

## Appendix — evidence

- Battery, pinned binary, 12:35 CET 2026-12-22, `~/.cache/wp-gv/dg-run8.log`: `PASS freshness`,
  `PASS audit-all (451 report(s) replayed, 0 unharvested)`, `PASS annotate (10040 struck items, 0
  findings)`, `PASS routing (0 unrouted open rows)`, `PASS cadence (76 unarchived, threshold 76)`,
  rc 0.
- Pre-push battery, 11:30 CET: `~/.cache/wp-gv/gates/pre-push-final2.log`, `all requested gates
  green`, rc 0; predrain `READY 1 / BLOCKED 75`, the READY file being the 06:35 report.
- Daemon journal 11:31 to 12:35 CET: three `deletion guard … commit deferred` lines, then
  `committed via heuristic fallback … hash=334e2f07`; commits `927fd693` (index, archived copy),
  `65154d4e` (lessons), `1eb9b565` (AGENTS.md), `334e2f07` (the old path removed).
- Drain of the auth-front-door snapshot: 19 verdicts, diff read line by line; spot-checked
  `825a0fde`, `b29e753b`, `f386c218`, `35c7a295`, `75ba79c5`, `75913f1a` (all commits), CI run
  43031922522 `success`, `loginpage/v4 v4.19.1` in `go.mod`, `faxesgate_test.go` 101 lines.
- Capture harness: `scripts/ui-capture.py --self-test`, `self-test: all checks pass`, 06:55 CET.
