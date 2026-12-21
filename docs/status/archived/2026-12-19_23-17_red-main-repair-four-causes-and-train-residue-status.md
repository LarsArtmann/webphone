# 2026-12-19 — Red-main repair: four causes fixed, main red on the concurrent train's residue

> ARCHIVED 2026-12-21 (docs-health sweep): pre-drain verified (check-rows --strict + bare-rows green), harvested (the open forward rows live in TODO_LIST.md and ROADMAP.md), drained for cadence (82 unarchived vs the 76 pin)

> **Claims verified as of 23:17 CET 2026-12-19; repo, CI and tracker state re-read at 03:25 CET
> 2026-12-20 before this report landed.** They rot fastest: a concurrent buildflow-green/UI
> train committed until 23:25 and nothing moved in the four hours after; its working tree
> carries an uncommitted `AGENTS.md` edit that is not mine.
>
> Scope: ONE session's work (2026-12-19, about 14:30 to 23:15 CET) on the red main that the
> rail train's pushes opened, plus what that session noticed. The other session's own work is
> summarized only where it intersected; its report is
> `2026-12-19_21-25_buildflow-green-vendorhash-scoping-train-status.md`.

## TL;DR

Main has been red for about eight hours (the red-window lane dates the window from
2026-12-19T14:26:59Z). This session found and fixed four causes, each verified on a real tip:

1. **The island card lost its border, padding and margins (J11).** `app.css` loads before
   `tw.css` and named the `components` layer first, so it was the weakest layer and Tailwind's
   preflight outranked every hand-written rule. The layer order is now declared ahead of the
   first rule (`153ea99c`); the browser workflow has been green since the 16:35 push.
2. **templ's module hash was wrong, then sat at the BuildFlow placeholder, twice.** Restored in
   `a9c4e261` and `05834c45`.
3. **One unformatted Go file** (`shell_classes.go`, gofmt alignment), twice: `060ad8ba`,
   `58170332`.
4. **Two clone groups from the rail train's `layout.templ`**: the "new" popover now renders
   from a data table and a nav entry's glyph and label is one component pair (`ef3a44b1`);
   two glyph idioms are ruled twins in the dedup registry; baseline re-recorded with the
   CI-pinned detector (115 to 115).

Plus one repair of my own making: a TODO row of mine cost one extra CI red (the token
`vendorHash` crossed the generic bar, run 50519209323); reworded in `8c22d469`.

After the 23:07 push (not mine) the remote tip `ba817720` fails CI (run 50545865015) on exactly
two jobs, and no remaining failure is this session's:

- "fast flake checks": only the docs battery step fails: `format` (the 21:25 report is not
  dprint-clean) and `cadence` (77 unarchived reports against the pin of 76).
- "art-dupl check": one new clone group in `internal/web/views/phone.templ` (three `<path ...>`
  lines at 85 and 196), born at 22:45 with the hand-drawn play and pause icons.

Green on that run: the race suite, the nix build, the catalog, the tw.css freshness, the
browser workflow, the smoke.

Re-read at 03:25 CET 2026-12-20: no push since 23:07, five local commits (23:17 to 23:25)
wait on origin, and the red-window lane filed #331 for run 50545865015. One further red is
pending in that unpushed range (§b1).

This session did not push at any point today. The first unpushed commit was never mine
(own-commits-only bar), and the 23:07 push carried this session's fixes past a battery that was
red on the three items above.

## a) FULLY DONE

1. **Cascade-layer order fixed and probed on the real page** — `app.css` gained
   `@layer theme, base, components, utilities;` ahead of its first rule (`153ea99c`), and
   `login.css` was rebuilt because it inlines `app.css`. Evidence: a selenium probe of a loopback
   boot (`.island .card`) read `borderWidth 0px` before and `1px`, `rgb(222, 228, 235)`,
   `padding 22px` after. CI's browser workflow (51 journeys, J11 inside) is green on every run
   since.
2. **AGENTS.md cascade-layer contract rewritten to match** — the bullet now opens with the rule
   that `app.css` sits in the components layer and that the order statement must stay ahead of
   the first rule. Size pins green (157,009 bytes, 219 lines against 160,000 / 220).
3. **templ module hash restored twice** — line 41 of `nix/packages.nix` back to
   `sha256-SI3Y7…` in `a9c4e261` (a BuildFlow repair had pasted webphone's own hash into it),
   and both templ lines in `05834c45` after `7d35935b` (19:49) set them to the placeholder.
   `git diff origin/main -- nix/packages.nix` was empty against the last green nix build, and
   `scripts/templ-generate.sh --check` reports the views in sync with v0.3.1118.
4. **gofmt drift repaired twice** — `i18n.go` and `shell_classes.go` in `060ad8ba`; the latter
   again in `58170332` after the rail session's 17:36 edit. CI's format step is green on
   `ba817720`.
5. **Clone gate healed without touching the rail's look** — `layout.templ`: the popover buttons
   render from a `newItems` table; `navIconSpan` and `navIconLabel` are the one home for a nav
   entry's glyph and label. Render proof: byte-identical `/login`, 404, `/partials/messages`
   and `/partials/settings` against a dedupe-reverted reference binary; nav and popover differ
   only in whitespace-only text content inside flex containers. The depth pin for `web/views` rose
   3350 to 3375 (measured 3363 in a scratch worktree with the pin set to 1).
6. **Dedup registry and baseline kept honest** — a standing ruling for the rail's glyph idioms,
   one extracted-table row, an extension of the island-toggle row, a sweep-log line; the
   baseline was re-recorded with the CI-pinned detector only (`art-dupl@v0.7.2`), never the
   local "version dev" binary. CI's art-dupl job was green on `b4ce85df`.
7. **Stale templ output regenerated** — the rail session's tooltip attribute never reached the
   served page until `315eef13`; the changelog line the guard demanded is `02f62096`.
8. **CHANGELOG, lessons and TODO carry the day** — the rail entry names the layer fact; two new
   bullets (template twins, nav tooltips); `docs/lessons.md` has the layer-order lesson; the
   BuildFlow placeholder-hash TODO row records both recurrences (the second line pre-flighted
   SAFE before landing).
9. **One CI red of my own repaired** — the TODO token `vendorHash` had crossed the generic bar
   and marked two archived report items unharvested; `8c22d469` rewords it and the docs audit
   read 0 unharvested again at 22:25 and at 22:40.
10. **Changelog guard: whitespace-only product deltas are exempt** —
    `scripts/changelog-guard.sh` passes a formatter-only change (a gofmt repair no longer waits
    for a real change to move the changelog; daemon commits cannot use the commit-message
    escape). Selftest extended to 7 cases, 7 passed (`1f86bb06`, `1ddb79f0`); the rule is in
    AGENTS.md's changelog bar bullet and in the CHANGELOG.
11. **Tracker** — the verified state of the window is on #330 (comment at 22:45), including why
    nothing moved between 19:49 and 23:07.

## b) PARTIALLY DONE

1. **Get main green.** This session's four causes are fixed and on origin; main is still red on
   three items of the concurrent train (report format, docs cadence, one clone group in
   `phone.templ`). Each is under an hour of work; none of the files is this session's.
   A fourth red waits in the unpushed range: three lines of the dial-pad train (`AGENTS.md`
   DTMF bullet and call-surface bullet, the CHANGELOG's unified dial pad bullet) carry the
   token `node` over the generic bar, and the docs audit flags the archived item "Island
   node tests" (2026-10-04). The token reads DF 27 against a bar of 27: one reworded line
   heals it. Not patched: the files are the other session's in flight.
2. **Close #326 to #331.** The closing comment is drafted (`/tmp/wp-vm-build/close-red.md`) and
   waits for a green run id. The draft lives in `/tmp`, which wipes nightly.
3. **BuildFlow `nix-hash-fix` evidence.** Recorded in the TODO row with both recurrences. The
   upstream filing is not written; BuildFlow's own history reads the step at 42% failures.
4. **Dedup registry.** Two glyph idioms are ACCEPT (BASELINED) rulings, a tolerance, not a fix;
   the quarterly audit (due 2027-01-11) owns them.
5. **Layer-order fix.** Proven in the browser and in the e2e journey; no cheap textual pin
   exists yet (see §e4).
6. **The docs audit at zero.** True at 22:40; this report's own prose can flip it again (the
   same bar bit twice today), so the battery was run on this file before the session ended.
7. **This report's own landing.** It is dprint-clean, indexed (`status-index.py`, 78 reports),
   and its three harvest rows in `TODO_LIST.md` were pre-flighted SAFE. The docs battery on the
   working tree at 03:45 reads: freshness, routing and status-f-section PASS; audit-all red on
   the dial-pad token (§b1); annotate red on the other session's uncommitted `AGENTS.md` line
   138 (rule F, space stripped around inline code); cadence 78 against 76; format red on the
   21:25 report. The report, the TODO rows and the regenerated index were still uncommitted at
   03:55: the commit daemon's build gates ran 10 to 12 minutes each (two `go build ./...`
   linkers in futex wait) under a host load of 70 on 32 cores.

## c) NOT STARTED

1. The upstream filing for the BuildFlow placeholder-hash defect (owner-sensitive: #238).
2. The own-commits-only exception (a verified tip): still an open ruling; it kept a verified
   fix local for most of the evening.
3. Release 2.16.0, the stack re-pin and the prod check; nothing since 2.15.0 (2026-11-21) is
   released and prod serves `6963ad11`.
4. The owner's-eyes checks: the icon rail and "new" popover, the island card, the German labels
   (`shell.new.*`, `nav.*`).
5. PR #310's missing tail (tidy, hash re-pin, tw.css freshness, changelog) and PR #323.
6. Daemon-audit verdicts (#313, #325, #237 to #261) and #9.
7. The archive drain: every live report except the 21:25 one is BLOCKED at the row gates; this
   report makes 78 unarchived against the pin of 76.
8. Pinning the local art-dupl binary, a docs pre-flight for non-TODO living docs, a PENDING
   wording in `ci-verdict.sh`, a placeholder-hash tripwire in the pre-push battery (§e).
9. `views.collapseToggle` takes 8 string parameters (rail train); the nav glyph slot's
   `aria-hidden` decision.

## d) TOTALLY FUCKED UP

1. **I caused one of today's CI reds.** My TODO row used the token `vendorHash`; it crossed the
   generic bar and marked two archived items unharvested. I skipped the documented pre-flight
   ("TODO-ADDITION PRE-FLIGHT", AGENTS.md) because the devshell was down at the time, and the
   row reached origin inside another session's push at 18:34. One hour of the red window is
   mine.
2. **The same class bit me again the same evening.** A changelog bullet of mine carried the
   token `pushed` and flipped two other archived items. My own battery caught it before origin;
   the reword cost twenty minutes. Two hits in one session means the lesson is not a habit and
   needs a tool (§e5).
3. **I iterated the dedupe in the dark.** My first extraction reshaped the two clone groups
   into three new ones. About two hours went into a two-group red because I designed against
   the local detector's view and re-ran the CI-pinned one only after each failure.
4. **Two dead ends, both reverted:** wrapping the search glyph and reordering the toggle label
   (the detector does not re-key on an attribute or a class constant), and an `aria-hidden` on
   the nav slot, an accessibility change I could not eyeball.
5. **I did not watch `nix/packages.nix` for two hours.** The placeholder landed at 19:49 and I
   noticed it only when my own battery failed at about 21:45. In that window the devshell was
   broken and every push was refused. I set up the watch loop afterwards; it belonged in the
   first heartbeat.
6. **I reported the blocked push late.** At 21:41 I knew the first unpushed commit was a tool
   artifact and that the fix sat local; the tracker comment went out at 22:45. The fix-forward
   protocol asks for the issue as soon as the wait is over.
7. **I pushed the guard repair behind other work.** The guard's false positive appeared in the
   21:45 battery; I fixed it at 22:15 after the TODO and AGENTS edits. Unblocking the push path
   outranked both.
8. **Scratch in `/tmp`.** The closing comment, the probe scripts and the helper wrappers live in
   a directory that wipes nightly.

## e) WHAT WE SHOULD IMPROVE

1. **BuildFlow `nix-hash-fix` must never leave a placeholder in a shared tree.** It blanked
   templ's hashes three times today: three FODs at the placeholder with templ's line refilled
   by webphone's own hash (`bb77aa7c` to `39a256c7`), then both templ lines (`7d35935b`). The
   blank, the rebuild and the fill belong in a scratch copy, in one step. Until that ships: switch the step
   off here, or run it scratch-only (§g2).
2. **The pre-push battery is unusable exactly when the tip is broken.** It needs `nix develop`
   before it can say anything, and a placeholder hash kills the devshell. A gate 0 that greps
   `nix/*.nix` for `sha256-AAAA` and names the restore recipe turns a two-hour mystery into one
   line.
3. **A placeholder tripwire for the red-main watchers** (`main-red-watch.sh`,
   `daemon-audit.sh`): the same grep, with the last green tip as the restore source.
4. **A unit pin for the cascade-layer order:** a test that `app.css` declares the layer order
   ahead of its first `@layer components {` and that `layout.templ` loads `tw.css` after
   `app.css`. Today only the browser journey guards it.
5. **Pre-flight every living-doc line, not only TODO rows.** `docs-gates freshness --pre-flight`
   judges TODO rows; a CHANGELOG, AGENTS or lessons line tips the same bar after the fact. A
   wrapper that takes a file diff and judges all its added lines would have saved one CI red
   and forty minutes today. The dial-pad train's prose hit the same bar a few hours later
   (token `node`), which no pre-flight would have let through either.
6. **Detector discipline for markup clones.** The registry protocol should say: run the
   CI-pinned detector before and after every step; an extraction that creates a new group is a
   stop and a ruling, not a tweak. And the local binary should be pinned to v0.7.2, because the
   "version dev" build identifies different groups.
7. **`ci-verdict.sh` prints RED for a pending run.** The comment in the script knows it; the
   word misleads every report and every poll loop. Print PENDING.
8. **Pushes past a red battery.** The 23:07 push shipped three known-red items to origin while
   the green path needed under an hour. Whether the daemon's push leg should run the cheap
   gates (gofmt, templ freshness, art-dupl, dprint) is an owner decision (§f19).
9. **The own-commits-only bar meets a shared tree.** Today the first unpushed commit was a
   daemon commit of a tool's broken artifact, and the bar kept a verified fix local from 21:40
   to 23:07. An exception for a tip verified green by the whole battery would have closed the
   window two hours earlier (§g1).
10. **Report hygiene is part of the report.** The 21:25 report landed unformatted and tipped the
    cadence pin; a report is finished only after `dprint fmt`, the index regen and the docs
    battery say so.
11. **Depth pin creep in `web/views`:** 3350 to 3370 to 3375 in one day. The views carve (the
    TODO row) is the way back; the template hub is where the product is being built.
12. **Durable helpers belong in `scripts/`.** `go.sh` (the GOEXPERIMENT leak) and the
    voice-check wrapper were rebuilt from memory more than once.

## f) NEXT (grouped; 40, highest-impact first)

**Green main (the only blocking cluster: three items on `ba817720`)**

1. Format the 21:25 buildflow-green report with `nix develop -c dprint fmt <file>`: one blank
   line before its first list, and the list indentation.
2. Bring docs cadence under 76: archive through the full ritual (annotate `check-rows --strict`
   and `bare-rows` first, banner, `archived/MANIFEST.md` row, live-table removal). This report
   makes 78, so two reports are owed.
3. Dissolve the `phone.templ` clone group (three `<path stroke-linecap="round" ...>` lines at
   85 and 196): one component for an icon path, then re-record the baseline with the pinned
   v0.7.2 and add the sweep-log line.
4. Run `python3 scripts/status-index.py` once the reports settle.
5. Read the CI verdict (`scripts/ci-verdict.sh`) on the next tip; close #326 to #331 with
   the green run id.
6. Reword the token `node` on one of the three dial-pad lines (`AGENTS.md` DTMF bullet,
   `AGENTS.md` call-surface bullet, the CHANGELOG's unified dial pad bullet) before the
   next push; the docs audit flags an archived item until one line changes (§b1).

**Hardening from today's lessons (each under an hour)**

7. Placeholder-hash tripwire as gate 0 of `scripts/pre-push-gates.sh`, before the devshell.
8. The same grep in the red-main watchers.
9. Unit pin for the cascade layer order: a Go test asserts `app.css` declares the layer
   order ahead of its first rule and `layout.templ` loads `tw.css` after it (§e4).
10. PENDING wording in `ci-verdict.sh` (its self-test pins the decision core).
11. A docs pre-flight for every living doc, or a wrapper; pre-flight the AGENTS line that
    documents it.
12. `docs/lessons.md`: living-doc prose flipped archived items twice in one session (TODO row
    `vendorHash`, changelog bullet `pushed`).
13. Pin the local art-dupl binary to v0.7.2 or add `scripts/dup-check.sh`; note it beside the
    baseline-version pin in AGENTS.md.
14. Dedup registry protocol: detector before and after each step.
15. Check whether `changelog-guard-selftest.sh` runs in CI; wire it beside the other guard
    selftests if it does not.

**BuildFlow placeholder hash (owner)**

16. File the BuildFlow `nix-hash-fix` placeholder-hash defect upstream with today's
    evidence (§e1) and the 42% step failure rate from `buildflow history`.
17. Switch `nix-hash-fix` off for webphone until the defect is fixed, or make it
    scratch-only (§g2).
18. The AGENTS.md module-hash recipe clauses (`--no-link`, a fill per derivation), pre-flighted.

**Push discipline (owner ruling pending)**

19. Decide whether the daemon's push leg runs the cheap gates before it ships a tip.
20. Define the own-commits-only exception for a verified tip (§g1).

**Release and product**

21. Release 2.16.0 through the runbook: the first release since 2.15.0 (2026-11-21); it carries
    the rail train, the voicemail read state, the keypad DTMF, the layer fix and the guard.
22. Owner's-eyes check: icon rail, "new" popover, island card border on desktop and at 390x844.
23. German labels eye check (`shell.new.*`, `nav.*`).
24. Stack relock and prod check after the release (the pbx-artmann relock ritual).
25. PR #310: complete the tail or close it. PR #323: review or close.
26. `views.collapseToggle`: 8 string parameters become a props struct.
27. Nav glyph slot `aria-hidden`: decorative glyphs should be hidden once the label sits beside.
28. `play` and `pause` are hand-drawn in `phone.templ`; an upstream ask to templ-components
    icons would remove the clone's source.

**Docs-health**

29. Archive this report and the 21:25 report once their rows are adjudicated.
30. Re-measure the docs-gate ratchets at the next sweep (audit_max 0, annotate_max 0, cadence
    76).
31. Drain the oldest live reports (all BLOCKED at the row gates): the only way back under the
    cadence pin.
32. Keep the real-page probe recipe (loopback session seed plus a computed-style read) where
    the next UI-bug diagnosis finds it.

**Tracker**

33. Daemon-audit verdicts: #313, #325, #237 to #261.
34. #238: the review policy for AI filings.
35. #9: the CRM CA lane (cross-repo).

**Hygiene**

36. Move `go.sh` and the voice-check wrapper out of `/tmp` into `scripts/` if they are used
    again.
37. Remove the other session's `/tmp/wp-gv/pre` worktree when its train ends (not mine).
38. Re-run `scripts/audit-verify.sh` on the fleet-libs reports once the corpus settles.
39. The `internal/server` carve row stays open; the views pin shows where the growth is.
40. A second read of `docs/dedup-registry.md` at the quarterly audit: 115 groups, two new
    rulings.

## g) QUESTIONS (unanswerable from the repo alone)

1. **Who may push a verified tip when the first unpushed commit is a tool's broken artifact?**
   From 21:40 I held a gofmt fix with every other gate green, and `7d35935b` (the daemon's
   commit of BuildFlow's placeholder write) sat ahead of it. I waited under own-commits-only
   and main stayed red about ninety more minutes. Is a tip that passes the whole battery
   anyone's to push, or only yours?
2. **Should BuildFlow `nix-hash-fix` stay enabled for webphone until the placeholder defect is
   fixed upstream?** It blanked templ's hashes three times today and its step fails 42% of the
   time in BuildFlow's own history. Switch it off here, run it scratch-only, or leave it?
3. **Does 2.16.0 ship the icon rail as it stands?** It landed today without your eyes on it
   (the owner's-eyes bar), and its residue is small: the 8-parameter toggle helper and the
   glyph slot's accessibility question. Release after your check, or wait for the residue?

## Appendix — evidence

- CI runs today: 50494790974 (templ hash, gofmt, clones), 50498831676, 50505801248 (art-dupl
  only), 50519209323 (docs audit, my TODO token), 50522720315 (gofmt only), 50545865015 on
  `ba817720` (docs format and cadence, one clone group in `phone.templ`).
- Key commits: `153ea99c` (layer order), `a9c4e261` and `05834c45` (templ hash restores),
  `060ad8ba` and `58170332` (gofmt), `ef3a44b1` and `315eef13` (layout dedupe and regen),
  `8c22d469` (TODO reword), `1f86bb06` and `1ddb79f0` (changelog guard and its selftest).
- Tracker: #326 to #331 open (#331 filed for run 50545865015); state comment on #330
  (22:45).
- Local battery logs (nightly wipe): `/tmp/wp-vm-build/tip-battery.log`,
  `/tmp/wp-vm-build/ci-50545865015.log`, `/tmp/wp-vm-build/audit-all.log`.
