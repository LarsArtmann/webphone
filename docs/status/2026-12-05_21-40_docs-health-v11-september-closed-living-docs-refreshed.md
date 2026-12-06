# Status — docs-health v11: the September corpus is closed and the living docs are refreshed; the October residue, the pin ratchet and the final health report remain

> **Scope.** VERIFIED HERE: the docs-gates battery, twice (on a clean clone of `d192ce4e` and over the landing tree): annotate 0 findings over 557 files, audit-all 73 unharvested against a pin of 82 after the landing, routing 0 unrouted, cadence 69 against a pin of 69, freshness green after the landing; `dprint check` repo-wide rc 0 with an explicit exit code; `scripts/strike-safety.py rows` on every report this landing touches; the manager's gate set over each annotated file (`check-rows --strict`, `bare-rows`, `repair-mangle --dry-run`, `tokcmp.py`, `verdictaudit.py`); `scripts/ci-verdict.sh` for `9192efc9` (failure) and `d192ce4e` (pending at 05:04 CET). NOT VERIFIED HERE: the truth of every single annotator verdict (the audit proves that each verdict resolves; the manager read the 28 verdicts written at this landing, not all 116 of the two swept files); the five living docs without a re-check (FEATURES, ROADMAP, CHANGELOG, AGENTS.md, docs/DOMAIN_LANGUAGE.md, whose fixes rest on the fix agents' reports); buildflow; the browser E2E; the CI verdict of the landing commit, which does not exist before its push.
> **HEAD:** `d192ce4e` at landing start (2026-12-06 05:04 CET, equal to `origin/main`); the landing commit that carries this report follows it.
> **Snapshot taken at 21:40 CET 2026-12-05**, the fourth of the session (2026-12-04 07:50, 11:55 and 21:11 precede it). **Landed and refreshed at 07:50 CET 2026-12-06**, because the session was cut before the report was gated. Between the two times another session's sweep commit `9192efc9` carried this ungated file and two annotator results into main, and that session landed a CI train and its own report. This landing verified the swept files after the fact, resolved and archived the 21:11 report and the 21:10 cqrs-lint report, gave 18 items of the 21:59 report their verdict, and harvested this report's open rows. From 12:32 on 2026-12-05 the session ran as a manager only: one file per subagent prompt, never more than four at once, every result gated and committed by explicit path.

**Created:** 2026-12-05 21:40 CET, landed 2026-12-06 07:50 CET · Crush session (docs-health v11 sweep) · backlog basis: the battery at `d192ce4e` and over the landing tree, the subagent reports of the session, the manager's own verdict audit over every new verdict, and the gate runs of this landing.

## a) Fully done

- **Main was green for most of 2026-12-05.** The red cadence gate (70 unarchived reports against a pin of 69) was cleared at 01:44 by archiving the 11:55 report and one drained report, pushed under the red-main arm of the manual-push bar. CI concluded success at `3a9ba4d7`, `e99e1fa3`, `f0744e03` and `5c162222`; `054fed0d` has no run of its own. The second manual push (`f0744e03..5c162222` at 20:45) rode the 60-minute stall arm; its anchor was the first unpushed commit `b30fe277` at 19:17:31. Main is red again at landing time; §d items 8 and 9 say why.
- **The September archived corpus is closed.** Every file that carried a need now tells the truth per item: 16 were resolved before 12:32, 12 since (the send-failure plan and train, session send-failure, composer mid-flight, dedup-to-zero, todo-sweep self-review, commit-race round 2, dedup session, honest self-health plan, go-cqrs-lite question, 1001-anomaly, v2 polish), plus one leftover row in the docs-health v3 audit report. Each file passed the same gate set before its commit: `check-rows --strict` complete, `bare-rows` 0, `repair-mangle` 0, `dprint check` clean, the annotate gate silent, zero lost tokens against HEAD, and the verdict audit (commits, tags, paths, sections, tests) clean.
- **The annotate gate reads 0 findings** (63 at the 21:11 snapshot, 42 at resume, 0 from 19:54 on). The 16 archived October-to-December reports it flagged were resolved, one file per annotator.
- **Living docs refreshed.** FEATURES (pins and cites fixed, 8 shipped rows added, the status label put on vocabulary); ROADMAP (36 findings plus the harvest-flip repair); AGENTS.md (8 findings, among them the push.Transport landing); CHANGELOG (three overlapping Unreleased bullets cross-referenced); docs/DOMAIN_LANGUAGE.md (9 of 9 findings; the DRAFT memo became a LIVING header, which is an assumption, see g1); TODO_LIST (44 of 48 findings fixed, 2 partial, 1 not fixed, 1 moot, per the re-check that finished at 21:50); README (19 of 19 findings fixed, per its re-check at 21:50).
- **Harvest.** 41 home-less report items were routed (19 TODO_LIST rows, 5 ROADMAP lines, the rest closed with evidence; every added line pre-flighted against the harvest gate). A second round routed the dedup-t1 owner question to the ROADMAP open questions. Seven process lessons from September reports got a standing home in `docs/lessons.md`, next to the sweep's own lessons section.
- **The manager's verdict audit paid for itself twice.** It caught four verdicts that cited a lessons heading which does not exist (fixed before commit), and one annotator's "no home" claim that was false: the local tw-freshness check has been `scripts/pre-push-gates.sh` gate 5 since `17a08a3c`, so the TODO row drafted for it was removed before commit.
- **September HTML and live markdown.** 19 of 19 HTML snapshots carry a closure banner or are archived; the 6 live September markdown files are fixed (both landed before the 21:40 snapshot, re-confirmed unchanged that day).
- **October hidden-bare rows: 158 of 245 carry a verdict.** 41 in the v2.8.0 execution and docs-health v5 reports (2026-12-05), 50 in the visual-verification loop report and 67 in the island-honesty report. The last two files were committed by the foreign sweep `9192efc9` before the manager's check; the check ran at this landing and passed them: zero lost tokens against `054fed0d`, all 116 new verdict lines resolvable, every row gate green.
- **Landing, 2026-12-06.** The 21:11 report and the 21:10 cqrs-lint report are resolved and archived gates-first; their open work is harvested (TODO_LIST § 2026-12-04 cqrs-lint session residue, three new entries in ROADMAP § Open questions). The 21:59 health-followup report has 18 verdicts. This report's open rows and the one unharvested row of the CI train's report are harvested into TODO_LIST (three new sections, one pre-flight over the whole batch, safe). The battery is green over the landing tree: freshness, audit-all 73, annotate 0, routing 0 unrouted over 69 live reports, cadence 69.

## b) Partially done

- **October hidden-bare rows (245 found in 12 files).** 87 are open: 79 in 7 untouched files (webtransport and latency diagnosis 20, nix review fixes 17, mic pre-warm 16, performance inventory 11, post-v2.8.0 self-review 6, paperless harvest 5, nix review train of 10-28 4) and 8 research-open rows in the island-honesty report (rows 17, 27, 28, 30, 31, 32, 37, 43).
- **Living-doc residual re-checks.** Two of seven ran: README 19 of 19 fixed, TODO_LIST 44 of 48 (3 exact edits owed). FEATURES, ROADMAP, CHANGELOG, AGENTS.md and docs/DOMAIN_LANGUAGE.md have no re-check yet, so "fixed" for those five rests on the fix agents' own reports.
- **The 21:59 health-followup report.** 18 of its 34 items carry a verdict (annotated by one subagent, manager-verified); 16 stay open (2 table rows, 11 §f rows, 3 owner questions). It remains live until they are harvested.
- **Gates.** The docs-pinning Go tests under `internal/arch` pass, the status index check passes, `dprint check` is clean, and the battery is green over the landing tree (measured before this report's final text). Not done: the scoped buildflow run over the doc steps and the re-pin of the ratchets.
- **Unharvested residue.** audit-all lists 73 open items in about 45 archived October-to-December reports (75 at `d192ce4e`; the two extra were rows of live reports, both harvested by this landing). None of the 73 was touched. The pin (82) covers them, so nothing is red.

## c) Not started

- The final inline Documentation Health Report (Accuracy and Fitness, as-found scoring, visible math, both ratchet deltas).
- The ratchet itself: `annotate_max` 260 to the measured 0, `audit_max` 82 to the measured 73, with the AGENTS.md sentence that documents the pins.
- The five missing living-doc re-checks, and applying the exact edits they will owe.
- The 7 queued October files (79 hidden-bare rows) and the 8 research-open rows of the island-honesty report.
- The 73 unharvested archived items.
- The 16 open items of the 21:59 report (harvest, route, archive).
- Unstruck narrative prose inside the 16 non-September reports (for example 100 items in the sidebar-rail report, 72 in the completion-train report, 66 in the OIDC-lane report): outside the annotate gate's scope, left exactly as recorded.

## d) Totally fucked up (or nearly)

1. **A false "no home" nearly became a duplicate TODO row.** I drafted and pre-flighted a row for a local tw-freshness check that has existed since 2026-11-11. My own evidence check caught it one command before commit. Rule for every annotator brief: a NO-HOME claim names the searches it ran.
2. **Four verdicts cited a lessons heading that does not exist** ("release chronology"; the real home is the provenance section). An annotator wrote them into a file I was about to commit; the audit's lessons check caught them. Rule: the annotator runs the verdict audit, not only the manager.
3. **A banner count was raised into a misleading truth.** One annotator lifted "24 items carry no verdict" to 33 by counting routed notes as verdict-less; I rewrote the banner to a truthful breakdown (24 routed notes, 4 inline dispositions, 5 narrative observations, none open work).
4. **Two October briefs were wrong about the banner.** My brief generator reported no closure banner for two files that carry one; both annotators kept the real banner. The generator's banner detection is a known defect now.
5. **Wall-clock cost.** The resumed turn ran about nine hours for 13 commits: each tool call takes minutes on the loaded box, so the status order found two annotator results unverified and one re-check still running.
6. **Off-vocabulary verdicts left in place.** Three November reports carry the earlier sweep's shorthand prefixes (`r:`, `v:`, `w:`) on gate-clean verdicts; I left them rather than rewrite more archived text.
7. **Not mine, but load-bearing:** the commit daemon's build gate has failed since 2026-12-04 22:58 (the Go build cache sits on an automount that is read-only in its namespace), so every commit of this session was made by hand. A foreign `go.mod` and `go.sum` sit in `/tmp/verify/` (another session); untouched.
8. **This report sat ungated in the working tree for seven hours and reddened main.** The session was cut right after writing it. Another session's sweep commit `9192efc9` carried it into main with an escaped pipe that the strike-safety gate refuses and with unformatted bytes, while the cadence count stood at 71 against the pin of 69. That session's next commit formatted it; this landing repaired the rest. Rule: a status report is written, gated and committed in one breath.
9. **A dead formatter gave a false green for ten minutes.** The scratch `dprint` copy had lost its nix store path to a garbage collection (every run exited 255 with no output), and the first format check of this landing read the exit code of `tail`. An explicit exit code caught it; the binary was replaced with a copy of the host profile's 0.64.3, and every format claim in this report comes after that.
10. **The annotate `repair` writer rendered two empty cells as four tildes** (rows 2 and 20 of the 21:10 report). The `repair-mangle` dry run in the gate set caught it, and the repair was mechanical.
11. **The status order took ten hours to answer.** It was given at 21:40 on 2026-12-05; this update is delivered at about 07:50 on 2026-12-06.

## e) What we should improve

- Annotators run `verdictaudit.py` on their own file before reporting; the manager re-runs it. Two of the session's real defects were verdict-text errors a tool can see.
- A NO-HOME line in a report names the living docs and symbols it searched. The tw-freshness save came from the manager repeating the search, not from the brief.
- The brief generator's banner detection and its "no banner exists" sentence must be derived from the file, not from a stale flag.
- The annotate writer cannot target indented sub-bullets or lines that carry literal tildes; four annotators hand-wrote the canonical form. The writer should accept a line number, and its `repair` should render an empty cell in the canonical struck form.
- Banner counts need one definition: numbered items with neither a strike nor a route.
- The manager batches its verification into one command per finished file; the box load makes every extra call expensive.
- The daemon's build gate must not depend on a writable automounted cache (host-side, owner action).
- A status report is written, gated and committed in one breath; an ungated report left in the tree is a red main waiting for the next sweep.
- A binary copied out of the nix store dies with the next garbage collection: copy it from a live store path at session start and prove `--version` before trusting a silent exit code.
- The harvest pre-flight runs over the whole batch, TODO_LIST and ROADMAP lines together, before any line is written. Three lines of this landing would have flipped old items to drift (the words "beside", "vendorHash" and "push" sat at the generic bar) and were reworded first.
- The manager's verdict audit compares line indexes; a banner added at the top of a file shifts them. Add the banner last and audit a copy without it, or teach the audit to align on content.
- The battery runs over the landing tree before its commit and over a clean clone of the commit after it; neither replaces the other.

## f) Up to 50 things we should get done next

Ordered. Every open row has its home in TODO_LIST § 2026-12-05 docs-health v11 residue; the Home column names the row. Rows 1, 18 and 19 are done.

| # | Task | Home |
| --- | --- | --- |
| ~~1~~ → done 2026-12-06 — verified after the fact at the landing (zero lost tokens against `054fed0d`, every row gate green); the foreign sweep `9192efc9` had committed it | ~~Manager-verify and commit the visual-verification loop report (50 rows resolved by its annotator)~~ | ~~working tree, `check-rows --strict` + `bare-rows` + dprint~~ |
| 2 | Route the 8 research-open rows of the island-honesty report (17, 27, 28, 30, 31, 32, 37, 43); its gate verification is done | TODO_LIST § 2026-12-05 docs-health v11 residue, row 1 |
| 3 | Finish the TODO_LIST residue: the 3 exact edits the re-check lists (the "ZERO triggers fired" sweep log, the dead lens T12 path, the five unstruck SHIPPED rows) | TODO_LIST § 2026-12-05 docs-health v11 residue, row 3 |
| 4 | Re-check FEATURES, ROADMAP, CHANGELOG, AGENTS.md and docs/DOMAIN_LANGUAGE.md against their verifier reports, one doc per subagent, then apply the exact edits owed | TODO_LIST § 2026-12-05 docs-health v11 residue, row 3 |
| 5 | Deliver the final inline Documentation Health Report after rows 2 to 4 | TODO_LIST § 2026-12-05 docs-health v11 residue, row 3 |
| 6 | October file: webtransport and island-latency diagnosis (20 hidden-bare rows) | TODO_LIST § 2026-12-05 docs-health v11 residue, row 1 |
| 7 | October file: nix review fixes train (17 rows) | TODO_LIST § 2026-12-05 docs-health v11 residue, row 1 |
| 8 | October file: mic pre-warm accept-latency train (16 rows) | TODO_LIST § 2026-12-05 docs-health v11 residue, row 1 |
| 9 | October file: performance inventory train (11 rows) | TODO_LIST § 2026-12-05 docs-health v11 residue, row 1 |
| 10 | October file: post-v2.8.0 execution self-review (6 rows, 1 bare) | TODO_LIST § 2026-12-05 docs-health v11 residue, row 1 |
| 11 | October file: post-v2.8.0 harvest and paperless train (5 rows) | TODO_LIST § 2026-12-05 docs-health v11 residue, row 1 |
| 12 | October file: nix review train of 10-28 (4 rows) | TODO_LIST § 2026-12-05 docs-health v11 residue, row 1 |
| 13 | Re-measure the hidden-bare inventory over `docs` with the sweep's `hiddenrepair.py` and confirm it reads 0 | TODO_LIST § 2026-12-05 docs-health v11 residue, row 1 |
| 14 | Drain the 73 unharvested archived items: harvest each into TODO_LIST or ROADMAP, or annotate it resolved with evidence, one file per subagent | TODO_LIST § 2026-12-05 docs-health v11 residue, row 2 |
| 15 | Ratchet `annotate_max` 260 to 0 and `audit_max` 82 to the measured count; direction down only | TODO_LIST § 2026-12-05 docs-health v11 residue, row 4 |
| 16 | Update the AGENTS.md sentence that documents the two pins and the ratchet history | TODO_LIST § 2026-12-05 docs-health v11 residue, row 4 |
| 17 | Run a scoped buildflow over the doc steps, or record why it was skipped | TODO_LIST § 2026-12-05 docs-health v11 residue, row 5 |
| ~~18~~ → done 2026-12-06 — the battery ran over the landing tree before its commit and over a clean clone of the commit after it; the habit is in §e | ~~Run the full battery on a clean clone of the tip after every landing batch~~ | ~~`scripts/docs-gates.sh --check`~~ |
| ~~19~~ → resolved — standing rule: AGENTS.md § Conventions (read the CI verdict after every push) | ~~Watch CI to its verdict after each push, by workflow name~~ | ~~`scripts/ci-verdict.sh <sha>`~~ |
| 20 | Fix the brief generator's banner detection | TODO_LIST § 2026-12-05 docs-health v11 residue, row 7 |
| 21 | Add "run the verdict audit yourself" and "name your searches" to the annotator instructions | TODO_LIST § 2026-12-05 docs-health v11 residue, row 7 |
| 22 | Teach the annotate writer to take a line number for sub-bullets and tilde-bearing lines, and to render an empty cell in the canonical struck form | TODO_LIST § 2026-12-05 docs-health v11 residue, row 7 |
| 23 | Decide the unstruck narrative prose in the 16 non-September reports: leave as recorded, or annotate in a later sweep | TODO_LIST § 2026-12-05 docs-health v11 residue, row 6 |
| 24 | Start the `projects-management-automation` unit again once the automount is up, so the daemon's build gate writes its cache again | TODO_LIST § 2026-12-05 docs-health v11 residue, row 6 |
| 25 | Normalize the `r:` / `v:` / `w:` verdict prefixes in the three November reports, if the vocabulary rule is meant to bind retroactively | TODO_LIST § 2026-12-05 docs-health v11 residue, row 6 |
| 26 | Trash the foreign `go.mod` and `go.sum` under `/tmp/verify/` once their session is done | TODO_LIST § 2026-12-05 docs-health v11 residue, row 7 |
| 27 | Record the September-corpus closure in the lessons section's record line (it still names the 2026-12-04 21:11 report as the record) | TODO_LIST § 2026-12-05 docs-health v11 residue, row 7 |
| 28 | Finish the 21:59 health-followup report: harvest its 11 open §f rows, route its 3 owner questions, then archive it gates-first | TODO_LIST § 2026-12-05 docs-health v11 residue, row 8 |

## g) Questions I cannot answer from the repo

1. **docs/DOMAIN_LANGUAGE.md: ratified or deleted?** The 21:11 report asked; the owner's order then listed it among the docs that must be superb, so I ran the refresh pass and replaced the DRAFT memo with a LIVING header that says "ratified by owner order 2026-12-04". That is my reading, not a recorded ruling. Keep it, or delete the glossary and record the absence?
2. **How far does this sweep go beyond the `2026-0*` scope?** The literal scope (every September file plus the seven living docs) is done except the re-checks. The same defect class lives on in 87 hidden-bare rows (79 across 7 archived October files, 8 in a ninth), 73 unharvested items across about 45 archived October-to-December reports, and 16 open items in the 21:59 report. Drain them in this session (roughly 55 one-file subagent runs), or stop here and leave them with this honest count?
3. **F17, the marker-cell rows: does accept-as-is stand?** Rows whose content cells are struck with the verdict in the last cell are resolved but read as PARTIAL to the strict gate. I accepted them all and never struck a verdict cell; the alternative is a token-identical `repair-partial` retrofit per file.

_After this report: waiting for instructions. No subagent is running._
