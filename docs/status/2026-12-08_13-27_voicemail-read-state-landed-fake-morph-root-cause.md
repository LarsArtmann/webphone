# Voicemail read state landed, and the root cause under it: eleven weeks of fake morphs

> Claims verified as of 13:30 CET, 2026-12-08. HEAD at report time: `d9b6231b`
> (local `main`; the remote tip is still `53d96bf7`).

**Scope line.** This report covers ONE session's run: the manager-driven
completion of the voicemail improvement train that the mid-flight report
`2026-12-07_03-39_voicemail-improvement-train-mid-flight-status.md` left
half delivered, plus the root cause that run exposed. VERIFIED on the tree
at `d9b6231b`, each by the command named beside it: the browser workflow
E2E (twice, 47 passed 0 failed, real headless Chromium against a self-booted
binary), the island type gate, the island and shell node specs, the Go test
suites named in §0, `dprint check`, the CI-pinned clone detector. NOT
verified on the final tree, and why: the full `buildflow` battery, the
`docs-gates` battery and `nix flake check` (not run: the owner asked for
this report first), the consuming stack's browser E2E (needs the stack
repo; a served-markup change makes it owed), production (nothing of this
train has been pushed). Nothing in this report was researched beyond what
this session touched.

> **Post-report verification (14:42 CET, same tree content as `d9b6231b`
> plus this report):** the three gates that were still running when the
> first draft went down are green. `nix fmt` exit 0 (0 files changed),
> `scripts/format-check.sh` (the `.#checks.x86_64-linux.format` authority)
> exit 0, and `env -u GOEXPERIMENT go test -count=1 ./...` exit 0 with all
> 39 packages ok, both depth budgets included. Still unrun on this tree:
> `buildflow`, the docs-gates battery, `nix flake check`.

## 0. Read this first (open risks at HEAD `d9b6231b`)

1. **Nothing of the repair has met CI.** `origin/main` is still `53d96bf7`,
   CI red there on four jobs (run 47811908778: `workflow e2e (browser)`,
   `fast flake checks`, `art-dupl check`, `tw.css/login.css freshness`).
   61 commits sit unpushed behind a daemon whose push leg has stalled since
   2026-12-07 17:15. The first unpushed commit (`8a32f96f`) is another
   session's sweep, so under the own-commits-only rule the manual-push bar
   is not this session's to invoke. Every fix below is local until someone
   pushes.
2. **A root cause older than this train is now fixed, app-wide.** The
   idiomorph `morph` extension was served and registered since 2026-09-18
   but never enabled: `hx-ext` named only `sse`, so every
   `hx-swap="morph:innerHTML"` silently fell back to a plain `innerHTML`
   replacement. With the fix, live updates REALLY morph for the first time
   (thread list, transcript, fax, contacts, voicemail, nav). The browser
   E2E passes 47/0 with it; no production eye has seen it.
3. **The mobile Voicemail row clips its action column.** The first real
   screenshot at 390px (`/tmp/webphone-vm-shots/voicemail-mobile-unread.png`)
   shows the row's buttons cut off at the right edge ("Anruf", "Nach",
   "Als ge", "Lösch"). Mobile is a first-class surface by owner ruling;
   this predates the train and the train did not fix it.
4. **The status-report ratchet was already over before this report**: 70
   unarchived reports against `max_unarchived` 69. This report makes 71.
   The docs-gates cadence gate needs a gates-first archive drain.
5. **Three gates were never run on the final tree**: `buildflow` (full),
   the docs-gates battery, `nix flake check`. The server package sits at
   5497 of 5500 hand-written lines (three lines of headroom).

## a) FULLY DONE (landed on local `main`, daemon commits)

| Area                    | What landed                                                                                                                                                                                                                                                                                                                                                    | Evidence                                                                                                             |
| ----------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------- |
| Server half (yesterday) | Summary decoder reads `saved`; `pbx.Client.SetVoicemailRead`; routes `POST /voicemail/read?uuid=&read=1\|0` and `POST /voicemail/read-all`; row toggle, "New" chip, "Mark all read"; proxy nudge narrowed                                                                                                                                                      | `81d35263`, `ff3b7465`; `TestPhoneAPIVoicemailWireContract`, `voicemail_chain_test.go`                               |
| shell.js mark-read      | Replaced the optimistic `vmClearUnread` with a CONFIRMED write on the first `playing` event (WeakSet dedupe per play intent, CSRF header, row styling and nav only on a 2xx answer, one warn toast per page on failure); nav badge follows every successful `/voicemail/` write and the `wp:voicemail-changed` event; speed label self-heal in `vmPaint`       | `2fcb12af`; `shell.test.mjs` six new specs, 82/82 (`6345a0f9`); `tsc` exit 0                                         |
| island list             | Play marks read through the same server route, then `refreshVoicemail()`; delete and mark-read dispatch `wp:voicemail-changed`; `vmReadFailed` en/de; durations read `m:ss` from a minute up                                                                                                                                                                   | `panels.js` at `c2426a8b`; `voicemail-read.test.mjs` (6 specs), `voicemail-duration.test.mjs`; island folder 398/398 |
| Tab durations           | `vmDuration` (under a minute "45s", else `m:ss`) in `views/helpers.go`, used on the row's metadata line; unit pin with the negative clamp                                                                                                                                                                                                                      | `ff85a207`; `TestVmDurationShapesAndNegativeClamp`; templ depth back under 3300                                      |
| CSS                     | The count line becomes a wrapping flex row when it carries an action; the "Mark all read" pill sits at the line's end (`.wp-panel-sub:has(> .wp-mini)`); `tw.css` and `login.css` rebuilt with the locked toolchain                                                                                                                                            | `scripts/build-tw-css.sh` exit 0; `dprint`/prettier clean                                                            |
| Browser E2E             | `FakePhoneAPI` answers the stack's read and unread routes; the journey asserts chip and bulk action before any click, play marks read on the PBX AND the DOM, the toggle flips back, mark-all holds every message read; a latch probe (played, ended in place, replaced) turns a dead player into a one-second verdict; optional `--shots DIR` screenshot mode | `scripts/workflow-e2e.py` at `d9b6231b`; `workflow e2e: 47 passed, 0 failed`                                         |
| ROOT CAUSE              | `hx-ext="sse, morph"` on `.wp-root` in `layout.templ` AND in the island's `connectLiveUpdates` (it replaces the attribute at runtime); `TestEveryPrefixedSwapStyleHasItsExtensionEnabled` pins every prefixed swap style in the served page and JavaScript to an enabled extension at both sites                                                               | `4ffe2dd4`, `337882f1`; `session.js` line 132                                                                        |
| Depth budgets           | templ: the duration helper moved out of the templ file; server: four comment lines condensed in the train's own handlers                                                                                                                                                                                                                                       | `TestTemplDepthBudget` and `TestPackageDepthBudget` green; server measures 5497                                      |
| Docs                    | CHANGELOG (seven bullets), FEATURES (rows re-stamped 2026-12-07), README (feature row, two phone-API rows, the SSE sentence), AGENTS (four in-place folds, 220 lines), DOMAIN_LANGUAGE, dom-contract Notes, error-contract (one row and one paragraph), lessons (two new lessons)                                                                              | each file `dprint check` exit 0 (CHANGELOG is dprint-excluded by config)                                             |

Gates this session ran itself on the final tree: browser E2E 47/0 (twice),
`tsc -p . --noEmit` exit 0, `nix build .#checks.x86_64-linux.island-lint`
exit 0 (before the last one-line JS edit), the CI-pinned `art-dupl` (0 new
clones against the re-recorded baseline), `dprint check` exit 0, E2E
self-test 11/0, `ruff format --check` clean. The full Go suite, `nix fmt` and
`scripts/format-check.sh` finished after the first draft: all three exit 0
(the post-report note under the scope line carries the numbers).

## b) PARTIALLY DONE

- **CI**: every red job of `53d96bf7` has a local fix, none is pushed.
- **Eye check**: three real screenshots exist
  (`/tmp/webphone-vm-shots/voicemail-desktop-unread.png`,
  `voicemail-mobile-unread.png`, `voicemail-desktop-read.png`). Desktop
  looks right: the count line "1 neu · 1 gespeichert" with the pill at its
  end, the chip on the unread row, the toggle naming the state it sets.
  Two things the owner should judge: each row grew by one line of controls
  (Anrufen and Nachricht, the toggle, Löschen, the player), and on the
  phone the action column is clipped (§0-3).
- **The previous mid-flight report**: its 35 ledger rows are all resolved
  by this run but carry no verdicts yet; it is the natural first archive
  candidate.
- **TODO_LIST**: the residue rows of this report are not harvested yet.
- **Capability probe**: decided, not built. A stack older than 2026-09-24
  answers 404 on the read routes and the user sees the generic "Could not
  update the message" copy.
- **README and AGENTS**: neither mentions the new `--shots` flag yet.

## c) NOT STARTED

- The consuming stack's browser E2E after the `hx-ext` change.
- A voicemail lane in `scripts/webphone-smoke.py` (it has none).
- "Download recording" and an unread-first filter (decided: TODO rows).
- The voicemail nudge content-hash guard (ROADMAP idea, still valid).
- Carving the voicemail write lanes out of `internal/server`.
- A production visual check of the Voicemail surfaces.
- Harvesting this report's §f and the archive drain.

## d) TOTALLY FUCKED UP (my own, with the repair)

- **The provider channel died twice under me.** GLM-5.4 hit its five-hour
  quota at 08:2x on 12-07 and again at ~21:00; six agent runs died
  mid-flight, one of them (shell.js) after 42 tool calls without an edit,
  and for some minutes the local provider proxy refused every connection.
  The session lost most of a day of wall-clock. Repair: every failed agent
  was resumed on `zai/glm-5.3-flash`, which finished the work. Lesson:
  flash by default, 5.4 for diagnosis only.
- **I designed a panel re-fetch on a documented behaviour nobody had ever
  seen in a browser.** My prompt told the shell to fire
  `htmx.trigger("#voicemail-panel", "voicemail")`: wrong event name (an
  agent caught it), and once corrected it made playback WORSE, because the
  real defect was that morphs never ran. I reasoned from the docs
  ("idiomorph keeps the audio alive") instead of running the journey
  first.
- **My E2E prompt shipped an inverted assertion.** The first browser run
  showed four reds; three were a toggle expectation written backwards in
  the helper I specified, one was real. A test written against a contract
  before the implementation had ever run.
- **Two depth budgets went red from my own train within hours.** The
  server package hit 5501 (another session's `crm.go` growth on top of my
  re-pin to 5500) and the templ package hit 3304 (a seven-line helper).
  Yesterday's report said "measure every budget at plan time"; I measured
  one package and not the other.
- **My train's two new clone groups were absorbed by someone else's
  baseline regen** before I looked. The ruling is on the record in
  `docs/dedup-registry.md` (the two-vocabulary `VoicemailSummary` mirror),
  but I did not catch my own clones first.
- **I asked about the report ratchet yesterday and then made it worse.**
  Question 3 of the mid-flight report went unanswered; this report is the
  71st unarchived report against a pin of 69.

## e) WHAT WE SHOULD IMPROVE

The product:

- Judge the now-real morphing in production: focus, scroll position and
  listeners on the thread list, the transcript and the contacts panel are
  preserved for the first time; that deserves an owner look, not only the
  E2E's 47 green checks.
- The Voicemail row on a phone: unclipped actions, and one line fewer on
  desktop (the toggle could sit beside Löschen).
- Declare what the PBX can do: a capability probe or a 404-specific copy
  for read routes, so an old stack is declared, never discovered.
- Close the cheap candidates: download recording, unread-first filter, a
  smoke lane, the content-hash guard.

The process (this session's):

- Check the mandated provider's health and quota before planning waves;
  keep the expensive model for diagnosis only.
- Any claim about htmx, idiomorph or the DOM is a hypothesis until the
  browser journey has run; run it before designing a re-render path.
- Tell every agent the headroom of the budget it can tip (a package three
  lines under its ceiling).
- Write the browser assertion together with the implementation, and let
  the same agent run the journey once before hand-off.
- Drain the status-report backlog before writing the next report.

## f) Up to 50 things to get done next (the open ledger)

<!-- check-rows:ledger -->

| #  | Item                                                                                                                                                                  | Why it matters                                                                  |
| -- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- |
| 1  | Push the 61 unpushed commits (owner, or restart the stalled daemon push leg) and read the verdict through `scripts/ci-verdict.sh`                                     | origin/main `53d96bf7` is red; every repair is local                            |
| 2  | Re-run the consuming stack's `tests/browser-e2e.py` after the `hx-ext="sse, morph"` change                                                                            | served-markup change owes the stack E2E                                         |
| 3  | Fix the clipped action column of the Voicemail row at 390px (screenshot `voicemail-mobile-unread.png`)                                                                | mobile is a first-class surface; buttons are unreachable on a phone             |
| 4  | Tighten the desktop Voicemail row: the read toggle beside Löschen instead of its own line                                                                             | every row grew by one line of controls                                          |
| 5  | Archive drain, gates-first: annotate and archive the mid-flight report `2026-12-07_03-39` (35 ledger rows, all resolved by this run)                                  | 71 unarchived reports against a pin of 69 reds the cadence gate                 |
| 6  | Annotate the mid-flight report's §0 and §f rows with the commit evidence from this report's §a                                                                        | a reader opening it today reads "HEAD is a half-delivered feature"              |
| 7  | Harvest this report's §f into TODO_LIST.md, each new line through `docs-gates freshness . --pre-flight`                                                               | TODO_LIST is the interactive ledger                                             |
| 8  | Run `buildflow` on the final tree                                                                                                                                     | never run on it; release.sh gates on it                                         |
| 9  | Run `nix develop -c bash scripts/docs-gates.sh --check` and re-measure the ratchets after the drain                                                                   | the docs battery is a CI job                                                    |
| 10 | Run `nix flake check` (island-js, island-typecheck, webphone-module, the VM tests)                                                                                    | the sandbox gate is the real format and type authority                          |
| 11 | Owner eye check on the three screenshots under `/tmp/webphone-vm-shots/`                                                                                              | the UI bar is the owner's eyes                                                  |
| 12 | Production visual check: `nix run .#ui-track -- --base-url https://pbx.artmann.tech --track` on the Voicemail surfaces                                                | no production eye has seen the chip, the pill or the real morph                 |
| 13 | Extend the extension pin: `hx-trigger="sse:..."` users must find `sse` enabled on an ancestor too                                                                     | the same silent-fallback class for triggers                                     |
| 14 | Add an E2E check that a voicemail keeps playing through a SECOND nudge mid-playback                                                                                   | pins real morphing beyond the playback start                                    |
| 15 | Dedupe the nav refresh: `wp:voicemail-changed` and the `htmx:afterRequest` listener both call `refreshNav()` for one write                                            | one nav fetch per write                                                         |
| 16 | `scripts/webphone-smoke.py` voicemail lane: read toggle, mark all, the terse fetch answer                                                                             | the smoke has no voicemail scenario at all                                      |
| 17 | Read-route capability probe, or a 404-specific copy for a stack older than 2026-09-24                                                                                 | declare, never discover                                                         |
| 18 | "Download recording" action on the row (same-origin WAV; judge the crowded row first)                                                                                 | cheap, wanted, not built                                                        |
| 19 | Unread-first filter for large mailboxes                                                                                                                               | the stack lists newest first only                                               |
| 20 | Voicemail nudge content-hash guard                                                                                                                                    | a re-render with no change still costs a swap                                   |
| 21 | Carve the voicemail write lanes out of `internal/server`                                                                                                              | 5497 of 5500 lines; the budget's direction is DOWN                              |
| 22 | Budget the CRM context session's `crm.go` growth (+14 lines) properly                                                                                                 | it only fits because four comment lines were condensed                          |
| 23 | Mention `--shots DIR` in the AGENTS.md command block and the README E2E paragraph                                                                                     | the flag is discoverable only in the script's docstring                         |
| 24 | Chip parity for the island's own voicemail list (it only styles `unread`, no "New" chip)                                                                              | two lists of one mailbox should read the same                                   |
| 25 | German toggle labels in the crowded row on a phone: shorten or icon-only                                                                                              | "Als gelesen markieren" is the widest label on the row                          |
| 26 | Re-run the CI-pinned clone detector on the final tree                                                                                                                 | last run predates the pin test, the helper move and the templ regen             |
| 27 | Verify the dedup baseline's `contacts.templ` ↔ `voicemail.templ` group `8fb71463` at the next quarterly audit                                                         | the registry row says the pair "left the tree" while the baseline holds a group |
| 28 | Root-cause the daemon's stalled push leg (pma)                                                                                                                        | 61 commits, about 20 hours, three sessions blocked                              |
| 29 | Record the provider lesson in lessons: `glm-5.4` and `glm-5.3-flash` draw on separate five-hour budgets; the local proxy can refuse connections after a system deploy | cost this session most of a day                                                 |
| 30 | Add the wire-contract fixture (`phone_api_voicemail.json`) to the fleet sweep's refresh list                                                                          | the phantom `old` key survived eleven weeks because nothing compared the wire   |
| 31 | FEATURES: note in the live-updates row that swaps morph for real since the `hx-ext` fix                                                                               | the inventory should say the morph claim became true                            |
| 32 | A second `m:ss` review of the History tab's durations (it still prints seconds)                                                                                       | the Voicemail lists changed; History did not                                    |
| 33 | Decide whether `ackVoicemailWrite` should nudge on FAILURE (it re-renders the panel after a refused write)                                                            | a refused play-mark still re-renders the row the user is listening to           |

## g) Questions I can not answer myself

1. **Who pushes?** `origin/main` is red at `53d96bf7` while every repair
   sits in 61 unpushed commits behind a daemon whose push leg has been
   stalled since 2026-12-07 17:15. The queue starts with another session's
   sweep, so the own-commits-only rule stops me. Do you push (or restart
   the daemon), or do you release the bar and let me push three sessions'
   commits in one go?
2. **Is the app-wide morph switch accepted inside this train?** The
   root-cause fix turns REAL morphing on for every live-update surface,
   which is what the docs claimed all along, and the browser E2E passes
   47/0 with it. It is still a behaviour change for Messages, Fax,
   Contacts and the nav that no production eye has seen. Ship it with the
   voicemail train, or split it into its own reviewed change first?
3. **May I archive other sessions' reports?** The cadence gate needs at
   least two reports drained (71 against 69). My own mid-flight report is
   one candidate; the second would be another session's. Drain only mine
   and re-pin, or archive READY foreign reports gates-first?
