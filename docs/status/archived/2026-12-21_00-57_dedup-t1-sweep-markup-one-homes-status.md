# 2026-12-21 — Dedup `-t 1` sweep: 107 shown groups ruled, 12 one-homes, baseline 109 → 101

> ARCHIVED 2026-12-21 (docs-health sweep): pre-drain verified (check-rows --strict + bare-rows green), harvested (the open forward rows live in TODO_LIST.md and ROADMAP.md), drained for cadence (82 unarchived vs the 76 pin)

> **Claims verified as of 00:57 CET 2026-12-21; repo re-read at 00:57 CET (working tree clean,
> HEAD `47452719`).** The pinned clone gate is green at 101 entries; full `go test ./...` is green.
> Heavy verification (stack browser E2E, workflow-e2e, `nix flake check`, full buildflow,
> pre-push battery) was NOT run for this train. `docs-gates.sh --check` is red on pre-existing
> cadence/audit debt (81 unarchived vs pin 76, 5 READY; 7 unharvested items in the concurrent
> `2026-12-21_00-18` report), not on this sweep's files.
>
> Scope: ONE session's work — ~00:30 to 00:57 CET 2026-12-21 — on the owner-pasted LOCAL art-dupl
> `-t 1 --suggest-generics --type-aware --sort total-tokens --timing --html` report (107 shown of
> 2152 detected; 2045 suppressed; host dev binary). Context: the prior session's `-t 2` sweep
> report is `docs/status/2026-12-20_23-50_dedup-sweep-markup-one-homes-status.md`. Other sessions'
> work is mentioned only where it intersected (daemon auto-commits, the 00:18 status report, the
> `/mnt/buildcache` mount loss).

## TL;DR

The paste's 107 shown groups (parsed from the full HTML log into
`~/.cache/dedup-2026-12-21/report-t1.json`/`.txt`: 47 expression, 25 unknown, 11 assignment, 10
conditional, 6 call, 4 return, 4 function; 103 production / 4 test) were all already in the
109-entry baseline: the CI-pinned v0.7.2 `-t 1` check at HEAD was **0 new vs 109** before any
edit. Attribution found the usual standing-ruling mass (the 1-token 59-occurrence detector
artifact, `newTestServer+signIn` ×15, timer-drain and nil-logger idioms, fcm↔sso single-flight
fragments, `wp-nav-badge`/`data-dial`/delete-button/`wp-attach` markup rows, the VoicemailSummary
two-vocabulary twin, etc.) and **12 clean one-homes**, which landed with 8 new tests, pinned
templ v0.3.1118 regeneration, an overlay render-diff against pre-edit `6f63b886` (14 surfaces: 6
byte-identical, 8 whitespace-only, zero content changes), a cqrs depth-pin raise (6010 → 6032,
measured 6022), and a pinned baseline re-record **109 → 101** (set-diff +3 adjudicated extraction
shadows / −11 dissolved; post-write check = **0 new**). Full `go test -count=1 ./...` (47
packages) is green.

## Self-review: forgot / better / still improve

**What I forgot**

1. Re-run the owner's exact pasted dev command after the extraction to record the shown-count
   delta (only the pinned v0.7.2 gate was re-run; it shows 101 baseline entries).
2. A per-group attribution appendix for the 107 pasted rows (the sweep log carries classes and
   counts, not one line per group).
3. Heavy verification for served-markup changes: `scripts/pre-push-gates.sh`, `nix run
   .#workflow-e2e`, the stack browser E2E, `nix flake check`, full `buildflow` — none run.
4. Pre-flighting the new CHANGELOG/registry/status prose with `docs-gates freshness . --pre-flight`
   before writing (ran `docs-gates --check` only afterwards).
5. `scripts/changelog-guard.sh` and `scripts/build-tw-css.sh --check` were not run (no new
   Tailwind classes were added, but the check was not executed).
6. Dedicated micro-tests for the two new Go helpers (`cqrs.listByArchived`,
   `cqrs.decodeThreadFact`); existing cqrs tests pin the behavior, but no new named test was added.
7. Draining the docs-gates debt (5 READY reports + 7 unharvested items in the 00:18 report) so
   `docs-gates --check` would go green.
8. Staging/committing the train atomically before the daemon split it across heuristic commits
   (the 12-20 lesson repeated).

**What I could have done better**

1. Design extraction shapes with clone-shadow analysis on pass one. The first pass created 4 new
   pinned groups (unread-badge re-key, `contactIdentity` strong tag, three History selects, fax
   link vs export link); a second pass turned the History selects into a data-driven loop
   (`filterSelect` + `historyFilterSelects`) and unified the download anchor (`downloadLink`),
   shrinking the new groups to 3 (2 markup shadows + 1 re-keyed cqrs guard pair).
2. Capture the true "before" snapshots before edits (or pin the pre-edit sha) instead of after the
   daemon had already committed the edits — the first worktree-at-HEAD attempt overwrote the
   before set with identical output and had to be redone at `6f63b886`.
3. Attribute all 107 rows into a structured table first, then extract; I re-read the report while
   designing instead.
4. Consider the cqrs depth cost before touching `threadsstate.go`/`threadsreads.go` in a markup
   sweep; the helpers are real dedup but forced a pin raise (6010 → 6032) in the same train.
5. Run a baseline test pass at session start to separate pre-existing reds (docs-gates) from own
   changes cleanly.

**What could still improve**

1. Run the heavy verification battery and record results in this report's successor.
2. Green `docs-gates --check`: archive the 5 READY reports gates-first, harvest/annotate the 7
   unharvested items in `2026-12-21_00-18`, regen `status-index.py`, re-run the battery.
3. Decide whether the remaining accepted candidates deserve a deeper pass (reports headings ×4,
   ntfy marshal twins, fcm/sso single-flight, crm deal loops, textagent optional fields,
   `ErrNoteListFull` arm, admin CDR failure blocks, Document-icon pair, `summary` tag trio).
4. Add the new one-home names to AGENTS.md's one-home helpers list (if the list is kept complete)
   and keep the registry sweep log linked to status evidence.
5. Save the render-diff harness recipe (now copied to `~/.cache/dedup-2026-12-21/snapshot_test.go`)
   as a repo script so it survives cache cleanup and `/tmp` wipes.

## a) FULLY DONE

- **Report parsed and saved.** `.crush/shell-output/output-774137321.log` (306 KB HTML) parsed
  into `~/.cache/dedup-2026-12-21/report-t1.json` and `report-t1.txt` (107 groups sorted by the
  report's total-tokens order; 2-token ×33, 4-token ×38, 6-token ×18, etc.).
- **Protocol step 1 honored.** CI-pinned detector
  `go run github.com/LarsArtmann/art-dupl/cmd/art-dupl@v0.7.2 check . -t 1 --baseline-path
  .art-dupl-baseline.json` at HEAD before edits: **0 new vs 109**. The 107 shown groups are all in
  the 109-entry baseline; the 2 baseline-only entries (`9eddfa7d` hooks idempotency ×2,
  `d773c476` asr client/google) were filtered out of the dev view.
- **12 one-homes extracted (all in the registry table):**
  - `views.sectionHead` completed for the three remaining settings heads (account, push,
    snippets) — Settings is now fully on the component.
  - `views.filterSearch` (filters.templ) for the Admin and History search inputs.
  - `views.filterSelect` + `views.filterOptions` builders `dirFilterOptions`/`outcomeFilterOptions`
    - `historyFilterSelects` data loop (helpers.go): History's three selects (dir, outcome,
      disposition) render from one loop and one component.
  - `views.archivedBackLink` (layout.templ) shared by the Messages archived view and the admin
    thread back link.
  - `views.transcribeButton` (layout.templ) shared by the attachment and voicemail transcribe
    buttons, preserving the `data-transcribe-src`/`data-transcribe-target` shell.js contract.
  - `views.downloadLink` (layout.templ) shared by `exportLink` and `faxDocumentLink`.
  - `views.faxStatusMeta` + `views.faxDocumentLink` (fax.templ) shared by the Fax tab row and the
    admin fax row.
  - `views.threadAvatar`, `views.threadWhen` (messages.templ) and `views.threadRemoteName`
    (helpers.go) shared by the thread list row and the conversation rail.
  - `views.contactIdentity` (contacts.templ) shared by personal and shared contact rows.
  - `cqrs.listByArchived` (threadsreads.go) — the shared scan/filter body of `ListThreads` /
    `ListArchivedThreads`.
  - `cqrs.decodeThreadFact` (threadsstate.go) — one home for the five `applyThreadState`
    decode+`cqrs.thread_fold` wrap arms.
- **Tests:** 8 new tests appended to `internal/web/views/extracted_controls_test.go`:
  `TestHistoryFilterBuildersRenderEveryOption` (also covers `filterSelect`),
  `TestDownloadLinkRendersTheSharedAnchor`, `TestFilterSearchRendersTheSharedQueryInput`,
  `TestArchivedBackLinkRendersHtmxContract`, `TestFaxStatusMetaAndDocumentLinkShareTheRowFacts`,
  `TestTranscribeButtonPinsTheDataAttributeContract`,
  `TestContactIdentityRendersSharedAndPersonal`, `TestThreadIdentityPiecesRenderForRowAndRail`.
  Existing cqrs `threads_test.go`/replay tests continue pinning the two Go helpers.
- **Templ + format:** `go run github.com/a-h/templ/cmd/templ@v0.3.1118 generate ./internal/web/views/`
  (pinned compiler, 9 updates); `gofmt -l` clean on all touched Go files; `dprint fmt` +
  `dprint check` clean on `docs/dedup-registry.md` and `CHANGELOG.md`.
- **Render-diff proven.** Extended overlay snapshot harness (`/tmp/dedupsnap/snapshot_test.go`,
  copied to `~/.cache/dedup-2026-12-21/snapshot_test.go`) renders 14 surfaces. BEFORE run from a
  detached worktree at pre-edit `6f63b886`; AFTER run on the working tree. Result:
  **6 byte-identical** (`admin-thread`, `phone`, `push-devices`, `settings`, `snippets`,
  `voicemail`) and **8 whitespace-only text-node deltas** (`admin`, `contacts`, `fax`, `history`,
  `rail`, `thread-row`, `thread-view`, `threads`) — normalized DOM comparison confirms zero
  content changes. Evidence under `~/.cache/dedup-2026-12-21/`.
- **Depth budget:** cqrs pin 6010 → 6032 with the reason in `internal/arch/depthbudget_test.go`
  (measured 6022; the two shared helpers and their comments). `TestPackageDepthBudget` green.
- **Baseline re-recorded exactly per protocol:** pinned v0.7.2 +
  `baseline . -t 1 --baseline-path .art-dupl-baseline.json`: **109 → 101** entries.
  Set-diff **+3** = `20223fff` (wp-nav-badge conditional trio re-keyed by `threadWhen`),
  `625acc6d` (`contactIdentity` strong vs history note-only strong), `cee0bd8a` (threadsstate
  fold-arm residual guard+adopt) — all adjudicated BEFORE the write. **−11** = the dissolved
  extraction groups (threadWhen pair, fax status meta pair, ownerSummaries call pair,
  threadsstate old wrap pair, messages unread-badge pair, archived back-link pair, fax document
  link pair, search-input pair, contact avatar pair, history select pair, transcribe-button pair).
  Post-write `check` = **0 new**; baseline recordedAt `2026-12-20T23:51:43Z`.
- **Registry updated** (`docs/dedup-registry.md`): new standing-rulings row for the 3 accepted
  extraction shadows; new extracted-on-the-record row for the 12 one-homes; sweep-log entry with
  attribution, render-diff results, evidence paths, and baseline set-diff.
- **CHANGELOG updated** under `## [Unreleased] / ### Changed` with the 2026-12-21 shared-markup
  bullet.
- **Verification:** `go test -count=1 ./internal/web/views/ ./internal/cqrs/ ./internal/arch/`
  green; full `go test -count=1 ./...` green (47 packages, `cmd/webphone` through
  `internal/web/views`); pinned clone check 0 new vs 101.

## b) PARTIALLY DONE

- **Attribution is summarized, not enumerated.** The sweep log records the ruling classes and
  extraction list, but there is no one-line-per-row mapping for all 107 pasted groups.
- **Verification is code/render-level only.** Not run: `scripts/pre-push-gates.sh`,
  `nix run .#workflow-e2e`, stack browser E2E
  (`~/projects/nix-international-telephony/tests/browser-e2e.py`), `nix flake check`, full
  `buildflow`, `python3 scripts/webphone-smoke.py`, `scripts/ui-capture.py`, `go test -race`,
  `scripts/changelog-guard.sh`, `scripts/build-tw-css.sh --check`, `tsc`/island lint (no JS/CSS
  changed, but not executed).
- **Docs gates:** `docs-gates.sh --check` matrix: `format PASS`, `status-f-section PASS`,
  `table-damage PASS`, `strike-safety PASS`, `predrain PASS`; `battery` FAIL (freshness,
  audit-all, annotate, cadence — 81 unarchived vs pin 76, 5 READY; 7 unharvested items in the
  concurrent `2026-12-21_00-18` report). Pre-existing debt; not drained.
- **Remaining accepted markup in the paste:** 4 literal `h3.wp-reports-head` headings stay
  accepted under the heading-idiom row; other ruled candidates (ntfy marshal twins, fcm↔sso
  single-flight fragments, crm deal loops, Document-icon pair, textagent optional fields,
  `ErrNoteListFull` 409 arm, admin CDR failure blocks, `data-dial`/delete buttons, `collapseToggle`
  call pair, `summary` tag trio, `wp-attach`, VoicemailSummary twin) were left under standing
  rulings. Note two groups were only partially touched: `contacts.templ` still has its data-dial
  and delete buttons shared with their standing rows.
- **Go helper micro-tests:** not added separately; existing tests cover behavior, but a named
  focused test for `listByArchived` ordering and `decodeThreadFact` corruption wrap does not exist.
- **Owner's exact dev-command re-run** not done (the pinned gate re-run does not show the dev
  report's "shown" number).

## c) NOT STARTED

- Re-running `~/go/bin/art-dupl --sort total-tokens -t 1 --suggest-generics --type-aware --timing`
  at the new tree to quantify the shown-count drop (expected from 107; 11 hashes left the baseline,
  net baseline −8).
- Inspecting the 2045 suppressed groups or running the deeper `--no-actionability
  --include-tests` lane (the standing 12-17/12-19 all-test class covers the 218 test-only groups;
  the 4 test groups in this report are `newTestServer+signIn` ×15, i++ continue ×3,
  dispatchresilience vs contract test, and responses vs voicemail_chain_test Content-Type).
- Heavy verification battery listed in §b.
- Draining the docs-gates READY/audit debt; regenerating `docs/status/INDEX.md` for this report.
- Dedicated test coverage for `cqrs.listByArchived`/`cqrs.decodeThreadFact`, and tests pinning the
  admin fax row's status meta/document link (snapshot only today).
- Any deeper extraction of the remaining accepted candidates.

## d) TOTALLY FUCKED UP

Nothing broke or regressed; every gate run by this train is green. Honest failures/misses:

- **I overwrote the first "before" snapshot set.** I created the detached worktree at `HEAD` after
  the daemon had already committed the in-flight edits (`6e7e7665`/`714b600d`), so the "before"
  render matched "after" byte-for-byte and wrote over the true before files. I detected it via
  `git log`/worktree grep, re-created the worktree at pre-edit `6f63b886` (`before-true`), and
  re-ran the comparison. Cost ~5 minutes; evidence set is now correct under `before-true` vs
  `after-final`.
- **A cleanup command was blocked by the recursive-deletion guard.** `rm -f` on cache files in a
  compound command hit `rm-recursive-guard` ("recursive or forced deletion is denied"); nothing was
  deleted; I switched to new output directories and left the worktrees to remove via `git worktree
  remove` (both removed cleanly afterwards). The `/tmp/wp-before`/`wp-before2` worktrees are gone.
- **The daemon split the train into heuristic commits again.** Working edits landed as
  `6e7e7665` (00:43, 14 files), `61b6021e` (00:52, 14 files), plus single-file commits `db410797`,
  `2df7ec81`, `47452719` for the baseline/docs tail. No narrative dedup commit exists; I did not
  stage+commit atomically (same scar as 12-20).
- **First extraction pass created 4 new pinned groups.** Required a second pass: added
  `filterSelect` + the `historyFilterSelects` data loop to collapse the three identical History
  select calls, and extracted `downloadLink` to remove the fax-vs-export-link anchor body clone.
  Remaining 3 new hashes are accepted extraction shadows (see §a). The first pass did not
  pre-analyze call-site/single-line markup shadows.
- **`/mnt/buildcache` vanished mid-session** ("No such device") during the first snapshot/test
  runs, producing Go I/O errors (`read .../templ@v0.3.1118.ziphash: input/output error`). I
  switched to `GOCACHE=/tmp/dedupsnap/gocache GOMODCACHE=/home/lars/go/pkg/mod`; all final
  verification used the fallback caches. `go.sum` briefly showed modified during the mount loss
  and was clean again at the end (sha matches HEAD).
- **`docs-gates --check` remains red after this train** on pre-existing cadence/audit debt (and
  this report pushes the unarchived count from 81 to 82 unless the READY reports are drained).
- **No pre-flight on added prose** before landing it; the docs-freshness DF-brittle caveat was not
  measured for the new CHANGELOG/registry/status lines.

## e) WHAT WE SHOULD IMPROVE

- **Design before extracting:** run the pinned detector mentally on the proposed shape — a shared
  component call usually becomes a call-site clone pair at `-t 1`; a data loop or a shared body
  component avoids leaving a second group behind (`filterSelect`/`historyFilterSelects` and
  `downloadLink` were the corrected versions).
- **Make the pre-edit snapshot immutable:** record the pre-edit SHA in the harness output or render
  before capturing; never assume `HEAD` is pre-edit when the daemon is running.
- **Commit as you verify:** stage+commit the finished train in the same command as the final green
  test so the daemon's heuristic commits do not swallow the narrative.
- **Keep the gate battery in-loop:** `scripts/pre-push-gates.sh`, `workflow-e2e`, stack E2E,
  `nix flake check`, `buildflow`, `changelog-guard.sh`, `build-tw-css.sh --check` are the owed set
  for served-markup/templ trains.
- **Pre-flight docs edits** (`docs-gates freshness . --pre-flight`) before writing new rows; drain
  READY reports before adding another status report.
- **Use the allowed deletion path:** `trash` (or new paths + cleanup later), never `rm -f`.
- **Fallback-cache note:** keep the host-cache recipe (`GOCACHE=/tmp/... GOMODCACHE=/home/lars/go/pkg/mod`)
  handy when `/mnt/buildcache` is unavailable; verify `go.sum` stays identical at the end.
- **Focused micro-tests** for the two Go helpers and a panel-level test for the admin fax row.

## f) NEXT (up to 50, grouped, highest-impact first)

### Gates and verification

1. ~~Run `scripts/pre-push-gates.sh` on the clean tree.~~ done — pre-push battery run 2026-12-21, every gate PASS and the docs gate green after the sweep
2. ~~Run `nix run .#workflow-e2e -- --bin <built>` (self-booted binary).~~ done — format gate rc 0 and workflow e2e 51 passed 0 failed on the 2026-12-21 tree, CI run 50703591281 both success
3. Run the stack browser E2E in `~/projects/nix-international-telephony` (keypad/HIstory/composer **→ TODO_LIST, the "Stack browser E2E for the frame" row**
   DOM changed only by whitespace, but the obligation stands).
4. Run `nix flake check` (templ, treefmt, island-lint, island-typecheck, module checks). **→ TODO_LIST, the "nix flake check" row**
5. Run full `buildflow` (or `scripts/buildflow.sh`) with `BUILDFLOW_NO_RESULT_CACHE=1` discipline. **→ TODO_LIST, the "Full `BUILDFLOW_NO_RESULT_CACHE=1 buildflow` run" row**
6. ~~Run `nix develop -c scripts/build-tw-css.sh --check`.~~ done — tw-freshness check in sync with the locked nixpkgs, 2026-12-21
7. ~~Run `scripts/changelog-guard.sh`.~~ done — changelog guard PASS in the 2026-12-21 pre-push battery
8. ~~Run `python3 scripts/webphone-smoke.py --bin <built>`.~~ done — smoke 93 passed 0 failed on the 2026-12-21 binary
9. ~~Run `go test -race ./internal/web/views/ ./internal/cqrs/ ./internal/arch/ ./internal/server/`.~~ done — CI run 50703591281 go test -race success on f0206006, which carries this sweep
10. Re-run the owner's exact pasted dev command and record the post-extraction shown count. **→ TODO_LIST, the "Owner detector command" row**
11. Re-run the pinned v0.7.2 `check . -t 1 --baseline-path .art-dupl-baseline.json` after any
    follow-up edit (expect 0 new vs 101).

### Docs / registry / status hygiene

12. ~~Run `python3 scripts/status-index.py` after this report lands.~~ done — index regenerated by the 2026-12-21 docs-health sweep
13. ~~Archive the 5 READY status reports gates-first (`2026-12-19_21-25`, `2026-12-19_23-17`,~~ done — six READY reports archived 2026-12-21 (docs-health sweep)
    ~~`2026-12-20_16-58`, `2026-12-20_23-50`, `2026-12-21_00-18`), regen the index, re-run~~
    ~~`scripts/docs-gates.sh --check`.~~
14. ~~Harvest/annotate the 7 unharvested items in the concurrent `2026-12-21_00-18` report.~~ done — the 00-18 report harvested and its rows annotated 2026-12-21
15. ~~Run `docs-gates freshness . --audit-all` after landing this report and confirm the audit pin~~ done — audit-all clean after the 2026-12-21 sweep (docs-gates run)
    ~~did not drift; reword new prose if the DF-brittle bar trips.~~
16. Add a compact per-group attribution appendix for the 107 `-t 1` pasted rows (class + ruling) **→ TODO_LIST, the "Attribution appendix" row**
    to the registry or link this report from the sweep log.
17. ~~Add `views.filterSelect`, `views.filterSearch`, `views.threadWhen`, `views.faxStatusMeta`,~~ done — the AGENTS.md one-home list carries the six names since 2026-12-21
    ~~`cqrs.listByArchived`, `cqrs.decodeThreadFact` etc. to AGENTS.md's one-home helpers list if~~
    ~~that list is kept complete.~~
18. ~~Update the registry's quarterly-audit note: baseline 101 groups as of 2026-12-21; next audit~~ done — the registry protocol header carries the 101 baseline since 2026-12-21
    ~~cadence 2027-01-11.~~
19. Record the overlay snapshot-harness recipe (and the `/mnt` fallback cache env) in **→ TODO_LIST, the "Record overlay + detector recipes" row**
    `docs/lessons.md` or a `scripts/` helper so it survives `/tmp`/cache cleanup.

### Test / coverage follow-ups

20. Add a focused cqrs test for `listByArchived` (active vs archived split, pinned vs activity
    ordering preserved).
21. Add a focused cqrs test for `decodeThreadFact` (corruption code `cqrs.thread_fold` and
    "decode <Name>" message preserved).
22. Add a panel-level assertion that `AdminPanel` renders the fax row's status meta and document
    link through the shared components (today only the snapshot covers it).
23. Add a `ThreadRow`/`ConversationRail` integration assertion that both render `@threadAvatar`/
    `@threadWhen`/`threadRemoteName` (today direct component tests only).
24. Extend `TestDownloads`/settings tests to pin the export link through `downloadLink` if not
    already covered by rendered settings output.
25. ~~Verify the `filters_templ.go` generated output has no dead imports / unused helpers (full tests~~ done — go vet over internal/web/views exit 0
    ~~passed, but a `go vet`/erraudit pass on the changed views package is cheap).~~
26. ~~Check `TestServedPageHoldsTheDomContract` and stack E2E selectors still pass after the~~ done — TestServedPageHoldsTheDomContract ok
    ~~whitespace-only history/admin/thread DOM deltas.~~

### Remaining accepted/possible extractions (owner re-litigation)

27. `reports.templ` four literal `h3.wp-reports-head` headings — decide whether to leave under the
    heading-idiom ruling or extend `sectionHead`/a data loop (note: call-site shadows follow).
28. `crm.templ:139-146` deal loops — a `crmDealList(deals, lang, won bool)` component or data
    table.
29. `messages.templ:150/733` Document icon pair — a `docIcon()` helper (call-site shadow class).
30. `textagent/client.go:204,227` optional `payload[...]` fields — a small `setIfNotEmpty` helper
    if re-litigated.
31. `push/ntfy.go:186/195` `mustMarshalRing`/`mustMarshalDraft` — generic event marshal helper
    (standing 10-27 ruling said accept; owner mandate could reopen).
32. `push/fcm.go` ↔ `sso/sso.go` four single-flight fragments — keep the 11-20 deliberate
    similarity ruling or extract a generic singleflight (different TTL doctrines).
33. `server/api/note_api.go` ↔ `disposition_api.go` `ErrNoteListFull` 409 arm — a `noteListFull`
    writer helper (one-home sentinel mapping already exists).
34. `server/admin.go:313/321` CDR failure blocks — a helper for the append+`adminSectionFailed`+
    `continue` tail.
35. `messages.templ:421/1032/1053` `<summary>` tags — a `disclosureSummary` component.
36. `layout.templ` `collapseToggle` call-site pair — leave accepted shadow (data table not worth
    it) or re-litigate.
37. ~~`contacts.templ` shared vs personal identity is now shared; keep the data-dial/delete button~~ done — data-dial rows present under the standing rulings (docs/dedup-registry.md)
    ~~rows under their standing rulings.~~
38. ~~`admin.templ` / `history.templ` strong/muted/chip shapes — keep under the 11-18/11-21 ruling.~~ done — the shapes stay under the 2026-11-18 and 2026-11-21 rulings (docs/dedup-registry.md)

### Detector / baseline hygiene

39. Inspect the 2045 suppressed groups with the dev detector's suppressed report or
    `--no-actionability --include-tests` at a deeper threshold (12-17/12-19 lanes) before the
    quarterly audit.
40. Add the 3 new baseline hashes (`20223fff`, `625acc6d`, `cee0bd8a`) to the next quarterly
    re-derivation list; confirm they still exist or are dissolved.
41. ~~Verify `/mnt/buildcache` is restored before the next session; if not, record the fallback~~ done — buildcache restored (agent-caches, cache, cargo present)
    ~~GOCACHE/GOMODCACHE in the project notes.~~
42. ~~Clean up the stale worktree entry `~/projects/.corpus-pins/webphone@10327ed8` / `/tmp/wp-gv/pre`~~ done — the corpus-pins worktree stays per the fix-forward protocol
    ~~only if it belongs to this session (it does not — leave it per fix-forward).~~
43. Confirm `go.sum` stays byte-identical to HEAD after any future `go run ...@version` with the
    host module cache.
44. Add a `scripts/dedup-snapshot.sh` wrapper that builds the overlay harness from cache and runs
    before/after against a named git ref, so the harness is one command.
45. Pre-flight future registry/CHANGELOG prose with `docs-gates freshness . --pre-flight` and
    `dprint check`.
46. Keep the status report's snapshot-rot header updated if any of the claims above are re-checked
    later (repo/CI/tracker strings rot fastest).

### Process improvements

47. Run a test pass at session start (baseline attribution) before making first edit.
48. Stage+commit per logical phase in the same tool call as its verification to beat the daemon.
49. Treat `before` capture as immutable: write to a sha-stamped directory
    (`before-<sha>`), never a generic `before/` overwritten by later runs.
50. Before any future "deduplicate!" sweep, diff the paste's group universe against the baseline
    FIRST (the 107-vs-109 comparison here showed zero new work before any edit; that framing
    should open the report, not close it).

## g) QUESTIONS (up to 3, unanswerable from the repo alone)

1. ~~**The 5 READY status reports and 7 unharvested items keep `docs-gates --check` red.** They are~~ done — answered by the 2026-12-21 docs-health sweep, five fresh reports harvested and six READY reports archived
   ~~other sessions' records (including the 00:18 report). Should I archive the READY reports~~
   ~~gates-first and harvest/annotate the 7 items, or leave them to their owning sessions?~~
2. ~~**Run the heavy served-markup verification battery before calling this pushable?**~~ done — answered by events, the train landed and the 2026-12-21 battery ran (format, e2e, smoke, race, tw-freshness green); the stack browser E2E and the full buildflow run stay open as TODO rows
   ~~`workflow-e2e`, stack browser E2E, `nix flake check`, full `buildflow` and~~
   ~~`scripts/pre-push-gates.sh` were not run; the code-level suites, pinned clone gate and~~
   ~~render diff are green. Can you confirm the stack/PBX environment is available and wanted now?~~
3. **Continue the dedup pass deeper, or hold at the standing rulings?** The remaining accepted
   candidates (reports headings, ntfy/fcm/sso twins, crm deals, textagent fields, note-list
   409 arm, admin CDR failure blocks, summary tags) and the 2045 suppressed groups are untouched;
   the owner mandate could justify a second pass, but several have explicit 10-27/11-20 ACCEPT
   rulings.

## Appendix — evidence

- Paste: host dev `~/go/bin/art-dupl`, `art-dupl --sort total-tokens -t 1 --suggest-generics
  --type-aware --timing --html`, 481 Go files type-aware, 498 discovered, 2152 detected, 107
  actionable shown, 2045 suppressed, 364 total clones, 540 total tokens.
- Parsed artifacts: `~/.cache/dedup-2026-12-21/report-t1.json`, `report-t1.txt`,
  `snapshot_test.go`, `overlay.json`, `before-true/` (14 HTML files from `6f63b886`),
  `after-final/` (14 files), `baseline.before.json`.
- Pinned detector: `go run github.com/LarsArtmann/art-dupl/cmd/art-dupl@v0.7.2`; pre-edit check
  0 new vs 109; after final baseline record: 101 entries, recordedAt
  `2026-12-20T23:51:43.455588176Z`; post-write check 0 new.
- Baseline set-diff: +`20223fff363bc601` (layout/messages, 3 tokens), +`625acc6da06d3c76`
  (contacts/history, 2 tokens), +`cee0bd8a6ae2842d` (cqrs/threadsstate.go ×2, 4 tokens); −11
  hashes (`0c6045e3`, `2bcc614c`, `3afa582b`, `6a8d1adf`, `82933255`, `8627c6c7`, `acdb80cd`,
  `b96984bc`, `bc0b8f2f`, `c63ffa0e`, `ce4d9c4f`).
- Edits: `internal/web/views/{filters,history,layout,settings,fax,messages,contacts,admin,voicemail}.templ`
  - generated `*_templ.go`; `internal/web/views/helpers.go`; `internal/web/views/extracted_controls_test.go`;
    `internal/cqrs/{threadsreads,threadsstate}.go`; `internal/arch/depthbudget_test.go`;
    `.art-dupl-baseline.json`; `docs/dedup-registry.md`; `CHANGELOG.md`.
- Tests/checks: `go test -count=1 ./...` green (47 packages); `go test ./internal/web/views/
  ./internal/cqrs/ ./internal/arch/` green; `gofmt -l` clean; `dprint check` clean; docs-gates
  matrix as in §b (format/status-f-section/table-damage/strike-safety/predrain PASS, battery FAIL
  pre-existing cadence/audit: 81 unarchived vs 76, 5 READY, 7 unharvested in
  `2026-12-21_00-18_resume-gap-templ-hash-jswitch-flake-and-current-reds-status.md`).
- Daemon commits this train: `6e7e7665` (00:43:46, 14 files), `61b6021e` (00:52:00, 14 files),
  `db410797` (00:52:00), `2df7ec81` (00:54:04), `47452719` (00:54:04); working tree clean at
  00:57 CET after `go.sum` briefly showed modified during the `/mnt/buildcache` outage (sha
  now equals HEAD).
- Environment incident: `/mnt/buildcache` returned `No such device` during the first snapshot
  runs; final commands used `GOCACHE=/tmp/dedupsnap/gocache GOMODCACHE=/home/lars/go/pkg/mod`.
