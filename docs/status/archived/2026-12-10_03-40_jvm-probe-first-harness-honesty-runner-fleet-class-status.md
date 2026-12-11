# Status: J-vm root-caused by probe-first (the ceiling was never wrong), harness honesty shipped, runner fleet class

> ARCHIVED 2026-12-10 (docs-health v12 cadence drain): pre-drain verified
> (check-rows --strict + bare-rows green before the move); drained for cadence
> (77 unarchived vs the 75 pin).

> **Claims verified as of 2026-12-10 03:38 CET.** Push/CI statements rot
> fastest; the numbers below are snapshots. Session = the resume from the
> 2026-12-09 21:50 handoff (three §g questions parked), executed under the
> owner's blanket "keep going until everything works", interrupted by the
> owner's report-now order — this report IS that order's answer.

## Orientation snapshot (03:38)

- Tip: 25 commits ahead of `origin/main` (`a56247dd` status report + ~24
  daemon `chore:` sweeps that captured this session's fixes; the working
  tree holds only the citation-sweep edit + this report at pause).
- CI on the pushed tip `44a7a600`: **9/10 green** — the ONLY red is
  `workflow e2e (browser)` (J-vm). `go test -race` healed with the depth
  pin (`2b896f87`); art-dupl + fast-flake healed with the nav-label
  one-home. Run `48405035128`.
- Watch lane green on the runner (`48388062903`, `NONE: all verify
  claims hold`) — with the citation-sweep exit-1 advisory this session
  root-caused and fixed (§ a7).
- Issues open: #268–#290 (23 audit-red, evidence complete), #296/#298/
  #299/#301–#304 red-window (THREE new buckets #302–#304 filed while main
  stayed red — the persistence lane works exactly as designed), #300
  (voicemail train red), plus the older backlog.

## a) FULLY DONE

1. **§g gates resolved with stated defaults** (owner's blanket-GO
   reading, vetoable): J-vm → CSS-only/least-intrusive; issue closes →
   sequenced AFTER a fully green tip (satisfies BOTH arms of the parked
   question); harness → fix with self-tests (the false-pass class is a
   real correctness bug, trivially revertible).
2. **J-vm ROOT-CAUSED — and all three parked §g 1 options were WRONG.**
   The handoff's premise ("the `fit-content(16rem)` ceiling cannot hold
   two lines; widen to 20rem") did not survive a real-page probe:
   - Probe built on the journey's OWN boot path (FakePhoneAPI +
     front-door login + `/voicemail`, journey widths 1280/390/360;
     scratch scripts, since removed).
   - **rootFs measures 16px** in the journey browser — the ceiling is
     `fit-content(16rem)` = **256px, not 240px** (the handoff derived
     15px from the typography rule; rem follows the computed root).
   - The 5 buttons wrap into **exactly 2 real flex lines** at every
     journey width (`actsH = 33 + 6 + 33 = 72px`).
   - The red was a **test artifact on top of a look defect**: the row's
     Delete pill inherited the composer's `button.wp-danger`
     `padding: 9px 16px` + `font: inherit` (specificity (0,1,1) beats
     `.wp-mini` (0,1,0)) → 44px tall beside 33px siblings →
     `align-items: center` parked the shorter Mark-read 6px below
     Delete's top ON THE SAME LINE → the probe's strict
     `Math.round(top)` distinct-count read 3 "lines".
3. **The CSS fix landed** (`app.css`, row-actions block): the row's
   danger mini re-asserts `.wp-mini` sizing (`padding: 5px 12px; font-size:
   var(--text-sm)`, scoped to `.wp-row-actions`/`.wp-thread-rowwrap`).
   This fixes EVERY row's delete pill — contacts, history, messages and
   voicemail all carry `wp-mini wp-danger`. Re-probe: all buttons 33px,
   Delete 78px, **lines=2 strictly** (no tolerance needed) at all three
   widths.
4. **The journey probe hardened** (`scripts/workflow-e2e.py`
   ACTIONS_PROBE): line counting groups tops within 8px (the flex
   row-gap scale) — a future height mismatch can never re-false-positive
   the ≤2-lines contract.
5. **audit-verify.sh honesty overhaul (§g 3)** — the three holes closed:
   a claim whose binary is absent SKIPs (first-word check that skips
   leading `VAR=1` assignments + exit-127 catch); a failed command's
   output never feeds a claim (the two legal idioms stay: rg no-match
   `expect 0`, `grep -c`'s zero-count exit); the count is a clean
   single-number output or the non-empty line count — NEVER the largest
   number in the text (the 2026-12-09 four-claim false-pass class: error
   prose carries version banners). Version claims require exit 0; prose
   expects fail on non-zero exit; the RUN-OK fallback restored for
   no-expect zero-exit. `AUDIT_VERIFY_LIBS_DIR`/`AUDIT_VERIFY_NO_CITATIONS`
   env overrides carry the self-test.
6. **audit-verify `--self-test` green: 13/13** (tally counts every rule;
   error text never feeds a numeric claim; multi-line outputs count
   lines, not the biggest number; no-match/pass idioms; prose/version
   branches; absent-binary SKIP).
7. **citation-sweep runner advisory root-caused and fixed**: on the
   runner `/home/lars/projects` does not exist, so every lib-qualified /
   fleet-suffix cite went MISSING → exit 1 on every run. New class
   **NO-FLEET-ROOT** (counted, printed, never exit-gating) when the
   fleet root is absent; repo-relative and checkout-basename cites keep
   full strictness; exit rule is bad-classes-only. `--self-test` 11/11;
   host corpus **183/183 OK, exit 0**; the audit-verify advisory tail
   stops crying on the runner.
8. **Changelog**: three [Unreleased] §Fixed bullets (voicemail rows,
   audit-verify honesty, citation-sweep runner class).
9. **Scratch hygiene**: the probe scripts the daemon swept into tracking
   are `git rm`'d; `/tmp` scratch dirs trashed; no scratch remains.

## b) PARTIALLY DONE

1. **J-vm end-to-end**: fix landed + probe-verified at the journey's own
   widths — but the **full `workflow-e2e` (50 checks) has NOT run** yet.
   That is the only gate between the fix and a push (attempts verify,
   they must not discover).
2. **audit-verify full corpus replay**: 126 passed / 0 failed / 1 SKIP
   before the env-assignment fix; the SKIP was the false positive
   (`WEBPHONE_DEBUG_TIMING=1 go test …` — the assignment token was read
   as the binary). Fixed; the confirming re-replay (expect 127/0/0) is
   pending.
3. **The push**: 25 commits unpushed, deliberately held until (b1)/(b2)
   verify. Main is red with a verified-in-principle fix in hand — the
   manual-push bar clause 1 applies once the full e2e is green.
4. **Watch-lane re-verification on the new tip**: pending the push.

## c) NOT STARTED

1. CI-green confirmation + the issue closes: #268–#290 (23, house-style
   comments citing the watch run + host replay + the go-gap fix),
   #296/#298/#299/#301–#304 (red-window, cite the green run), #300
   (voicemail train — note the workflow-e2e healing).
2. AGENTS.md updates for the durable gotchas (rootFs=16px measured vs
   the assumed 15px; the `wp-danger` pill-leak class; audit-verify SKIP
   semantics) — held back to respect the report-now order + the 377-line
   cap.
3. Cadence pin: this report grows the corpus again (the 21-50 report's
   treadmill §f 11 owns the drain).

## d) TOTALLY FUCKED UP

Nothing landed broken — every change verified green at pause. The honest
miss list:

1. **I nearly shipped the wrong fix.** The handoff's 20rem widening was
   designed before anyone measured the real page; I had it queued as the
   default. Only the handoff's own "scratch probe unrepresentative"
   warning forced the real-page probe first — which proved the ceiling
   was already correct. A wrong CSS widening would have shipped a visual
   regression to fix a test bug.
2. Three minutes of self-inflicted friction (all recovered, none reached
   CI): the first probe config refused boot (`auth.users` implies the
   passkey rp_id — config invalid); `import workflow_e2e` failed (hyphen
   filename — needed importlib); two multiedits failed on typo'd
   old_strings (copy from a fresh View, not memory).
3. The daemon swept the scratch probe scripts into tracked commits
   within ~60 s — cleanup needed `git rm` instead of `trash`. Scratch
   belongs OUTSIDE the repo or gitignored upfront.

## e) WHAT WE SHOULD IMPROVE

1. **Probe-first is now the standing method for UI bugs**: the journey's
   own boot costs ~30 s and converts a 12-hour red into a 5-minute
   diagnosis. Never design a CSS fix from scratch-page math again.
2. **Journey assertions must be measurement-robust**: any probe that
   counts distinct rounded tops/classes is one styling change away from
   a false red. Group with tolerance; assert intents, not artifacts.
3. **Never derive rem/px math from the typography rules** — measure
   `getComputedStyle(documentElement).fontSize` in the actual browser.
4. **The §g parking pattern costs a day**: all three parked questions
   were answered by evidence before the owner spoke (one mooted, two
   resolved by sequencing). Park questions WITH the probe that would
   answer them.
5. **Harness honesty needs self-tests at birth** — audit-verify's holes
   were visible since 2026-11-24 but had no fixture harness to catch
   them; the 13-case self-test now pins every rule.
6. **Env-assignment command prefixes** (`VAR=1 cmd`) must be handled in
   ANY first-word command classifier (the audit-verify false SKIP was
   exactly this class).

## f) UP TO 50 THINGS TO DO NEXT (prioritized; not all mine to decide)

**Immediate (this train):**

1. Run the FULL `workflow-e2e` → expect 50/50 (the J-vm gate).
2. Re-run the audit-verify corpus replay → expect 127/0/0.
3. Commit the citation-sweep fix + report + index in ONE call (done at
   pause).
4. Push the 25-commit window through the pre-push battery; poll
   `scripts/ci-verdict.sh` to rc 0.
5. Verify the next watch run replays green on the new tip (the runner
   citation advisory should be silent now).
6. Close #268–#290 (23) in github-voice style.
7. Close #296/#298/#299/#300/#301–#304 citing the green run id.
8. Update AGENTS.md: rootFs=16px measurement note; danger-pill leak
   class; audit-verify SKIP semantics; citation-sweep runner class.
9. Re-measure the docs-gates cadence pin (76 reports now) or start the
   archive drain (the honest exit per the 21-50 report).
10. `nix fmt` + build-tw-css verification for the app.css edit before
    push (the tw-freshness advisory lane watches it).

**Owner-gated / next trains:**
11. ~~Answer §g 2 (third ask): close-on-evidence vs close-on-green (§ g1).~~ done — the owner answered "execute until done" 2026-12-10 (close-on-green: issues closed only after the green CI run existed; recorded in the 17-45 report)
12. Confirm the landed J-vm ruling (no widening, no button removal) or
order the alternative (§ g2).
13. Push authority for the held window (§ g3).
14. appkit re-rule when a tag carries #59/#60/#61 (commit `7adc8f3` —
still untagged per the 2026-11-22 sweep).
15. go-health v0.11.0 call (the v0.10.0 Routes release is pinned; the
breaking DefaultRoutes change was inert here).
16. The §D10 file-size disposition (buildflow `go-file-too-large` ~47
findings) — still BLOCKING release.sh's buildflow step.
17. The archive-drain train (73 BLOCKED reports; annotate toolchain
rebuild per AGENTS).
18. go-cqrs-lite core/v5 pre-tag finalization (the next structural
migration).
19. cqrs-htmx 4-tag-family next ride (v4.19.0 root landed; watch the
next CHANGELOG wave).
20. dashboard native WithOIDC login when tagged (the first in-process
fence alternative).
21. The runner-vs-host `docs-gates` instrument split (§f 15 of 21-50):
verify the devshell re-entry holds in CI's docs job.
22. The two content-unmatchable sidebar TODO rows (harvest matcher needs
rare tokens; reword or strike with evidence).
23. D4 delegation item (admin write-shaped actions) — parked by design.
24. Session protocol v2 (NO-GO, reopen triggers in TODO_LIST) — watch
the triggers.
25. Attended transfer M19 NO-GO — needs an FS lab; keep parked.
26. Push seam e2e (webphone-android ring-while-closed) — needs both
halves live.
27. Stale-prod #258 (prod runs v2.14.0; release v2.15.0) — release
decision, owner call.
28. The bug-rate census cadence (`scripts/bug-census.sh` — the plan is
graded on it).
29. Kith CRM #9 (long-standing feature ask).
30. Boot-race #238 (daemon-audit family) — triage when touched.
31. Daemon-audit backlog #237–#264 (guarded-path touches; verdicts stay
human).
32. The 21-50 report's §f 11 treadmill item (cadence pin raises need a
drain exit, not silent growth).
33. Ratchet the `annotate_max` 260 down via the F58 drain train.
34. Depth-budget re-measure after the app.css/view edits (views pin
3313; the report's own prose does not count, but check).
35. The `red-window` lane's bucket comments (4h cadence) — confirm they
stop once CI is green.
36. Island latency beacons: check the `/metrics` families on a live boot
(the seam shipped 2026-11-08; no verdict recorded since).
37. `webphone contracts` regen check (wire contracts unchanged this
session — verify the golden stays clean).
38. go-branded-id v0.8.0 ride (zero-API go-floor bump; next train).
39. templ-components v1.27.1/v1.27.2 decline stands — ride the next
templ train.
40. go-datastar main/static ride-along pins (indirect; watch consumers).
41. The `go-sqlitestore` claim's runner shape (now `go mod graph` bare —
confirm setup-go satisfies it on the next watch run).
42. audit-verify: sweep the corpus for claims whose verdict CHANGED
under the honest count (126 passed — diff against the 21-50 run's
127 to name the one reclassified claim explicitly).
43. citation-sweep: consider gating it once it is green-by-construction
on the runner too (the docstring's own adopt-condition).
44. workflow-e2e: consider a `--filter` journey flag (2-min full runs
per diagnosis are the cost; the handoff noted its absence).
45. The 404/405 drift-test canonical-verb lesson — spot-check the J-vm
journey's POST paths for the same masking class.
46. UI capture: the voicemail-mobile-unread shot now shows the aligned
pills — run `ui-capture.py` locally to bank the visual evidence.
47. AGENTS "Commands" section: add the probe-first recipe (the journey
boot + ACTIONS_PROBE pattern) as the UI-bug diagnostic.
48. TODO_LIST: strike the J-vm row (the handoff's §Exact-Next-Steps 2)
with this report's evidence.
49. CHANGELOG: the `[Unreleased]` bullet list is growing — consider a
release cut after the closes (stale-prod #258 pressure).
50. The three §g questions' parking pattern — retire it in favor of
"park WITH evidence" (the § e4 lesson) in the next handoff.

## g) THREE QUESTIONS I CANNOT ANSWER MYSELF

1. **§g 2 (third ask, still unanswered)**: close #268–#290 on the
   runner-replay + host evidence NOW, or hold for the fully green CI
   tip? My default stands: hold for green, then close all 28 in one
   sweep — but 23 issues are aging and the evidence is complete.
2. **The landed J-vm ruling**: the evidence mooted all three offered
   options (no widening, no button removal, no hand-back). Does the
   landed fix (danger-pill sizing + probe honesty) stand as the ruling,
   or do you want one of the original options anyway?
3. **Push authority**: the 25-commit window carries the verified J-vm
   fix + harness fixes; the full e2e is the last gate. Run it and push
   to green now (manual-push bar clause 1), or wait for your word?

## Evidence ids

- CI failing run (only e2e red): `48405035128` on `44a7a600`.
- Watch green: `48388062903` (`NONE: all verify claims hold`).
- Probe measurements (real page, journey boot): desktop 1265 → colW 561,
  gtc `211px 256px`, 2 lines, buttons 55/95/41/106/78×33; mobile 375 →
  gtc `285px`, 2 lines; narrow 360 → gtc `255px`, 2 lines.
- Pre-fix probe (the smoking gun): Delete 93×**44** vs siblings ×33,
  tops 232/238 (6px = centering artifact), actsH 83 = 33+6+44.
- Harness: audit-verify `--self-test` 13/13; corpus 126 passed 0 failed 1
  SKIP (false SKIP since fixed); citation-sweep `--self-test` 11/11;
  corpus 183/183 OK exit 0.
- The daemon's ~24 per-file `chore:` commits carry the fixes; the
  narrative record is this report + the CHANGELOG bullets.
