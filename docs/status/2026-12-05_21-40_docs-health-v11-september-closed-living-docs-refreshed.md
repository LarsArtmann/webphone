# Status — docs-health v11: the September corpus is closed and the living docs are refreshed; the October residue, the pin ratchet and the final health report remain

> Claims verified as of **21:40 CET 2026-12-05** (push/CI statements rot fastest).
> Fourth snapshot of the docs-health v11 session (07:50, 11:55 and 21:11 on 2026-12-04
> precede it). Between 21:11 and now: the provider's five-hour limit reset at 09:52:49,
> the owner's "resume" came at 12:32, and from then the session ran as a manager only:
> one file per subagent prompt, never more than four at once, every result gated and
> committed by explicit path.

**Created:** 2026-12-05 21:40 CET · Crush session (docs-health v11 sweep) · backlog
basis: the gates measured at `054fed0d` (annotate 0 findings, audit-all 73
unharvested, cadence 69), the subagent reports of this turn, and the manager's own
verdict audit over every new verdict.

## a) Fully done

- **Main is green.** The red cadence gate (70 unarchived reports against a pin of 69)
  was cleared at 01:44 by archiving the 11:55 report and one drained report, pushed
  under the red-main arm of the manual-push bar. CI concluded success at `3a9ba4d7`,
  `e99e1fa3`, `f0744e03` and `5c162222`. The second manual push (`f0744e03..5c162222`
  at 20:45) rode the 60-minute stall arm; its anchor was the first unpushed commit
  `b30fe277` at 19:17:31.
- **The September archived corpus is closed.** Every file that carried a need now
  tells the truth per item: 16 were resolved before 12:32, 12 since (the send-failure
  plan and train, session send-failure, composer mid-flight, dedup-to-zero, todo-sweep
  self-review, commit-race round 2, dedup session, honest self-health plan,
  go-cqrs-lite question, 1001-anomaly, v2 polish), plus one leftover row in the
  docs-health v3 audit report. Each file passed the same gate set before its commit:
  `check-rows --strict` complete, `bare-rows` 0, `repair-mangle` 0, `dprint check`
  clean, the annotate gate silent, zero lost tokens against HEAD, and the verdict
  audit (commits, tags, paths, sections, tests) clean.
- **The annotate gate reads 0 findings** (63 at the 21:11 snapshot, 42 at resume). The
  16 archived October-to-December reports it flagged were resolved, one file per
  annotator.
- **Living docs refreshed.** FEATURES (pins and cites fixed, 8 shipped rows added, the
  status label put on vocabulary); ROADMAP (36 findings plus the harvest-flip
  repair); AGENTS.md (8 findings, among them the push.Transport landing); CHANGELOG
  (three overlapping Unreleased bullets cross-referenced); docs/DOMAIN_LANGUAGE.md (9
  of 9 findings; the DRAFT memo became a LIVING header, which is an assumption, see
  g1); TODO_LIST (44 of 48 findings fixed, 2 partial, 1 not fixed, 1 moot, per the
  re-check that finished at 21:50); README (19 of 19 findings fixed, per its re-check at 21:50).
- **Harvest.** 41 home-less report items were routed (19 TODO_LIST rows, 5 ROADMAP
  lines, the rest closed with evidence; every added line pre-flighted against the
  harvest gate). A second round routed the dedup-t1 owner question to the ROADMAP open
  questions. Seven process lessons from September reports got a standing home in
  `docs/lessons.md`, next to the sweep's own lessons section.
- **The manager's verdict audit paid for itself twice.** It caught four verdicts that
  cited a lessons heading which does not exist (fixed before commit), and one
  annotator's "no home" claim that was false: the local tw-freshness check has been
  `scripts/pre-push-gates.sh` gate 5 since `17a08a3c`, so the TODO row drafted for it
  was removed before commit.
- **September HTML and live markdown.** 19 of 19 HTML snapshots carry a closure banner
  or are archived; the 6 live September markdown files are fixed (both landed before
  this snapshot, re-confirmed unchanged today).
- **October hidden-bare rows, first two files committed:** the v2.8.0 execution report
  (21 rows) and the docs-health v5 report (20 rows).

## b) Partially done

- **October hidden-bare rows (246 found in 12 files).** 42 are committed (the two
  reports above plus the September leftover row). Two more files are edited by their
  annotators but not yet manager-verified or committed: the visual-verification loop
  (50 of 50 rows, annotator reports every gate green) and the island-honesty report
  (75 rows, 67 verdicts written, 8 left as NO-HOME at L94, L104, L105, L107, L108,
  L109, L114, L120). 79 rows in 7 files are untouched.
- **Living-doc residual re-checks.** Two of seven ran: README 19 of 19 fixed, TODO_LIST
  44 of 48 (3 exact edits owed). FEATURES, ROADMAP, CHANGELOG,
  AGENTS.md and docs/DOMAIN_LANGUAGE.md have no re-check yet, so "fixed" for those
  five rests on the fix agents' own reports.
- **Gates.** The docs-pinning Go tests under `internal/arch` pass, the status index
  check passes, `dprint check` is clean, and the battery passed at its last full run
  (annotate 0, audit-all 73 of a pin of 82, cadence 69). Not done: the scoped
  buildflow run over the doc steps and the re-pin of the ratchets.
- **Unharvested residue.** audit-all still lists 73 open items in about 45 archived
  October-to-December reports; none was touched. The pin (82) covers them, so nothing
  is red.

## c) Not started

- The final inline Documentation Health Report (Accuracy and Fitness, as-found
  scoring, visible math, both ratchet deltas).
- The ratchet itself: `annotate_max` 260 to the measured 0, `audit_max` 82 to the
  measured 73, with the AGENTS.md sentence that documents the pins.
- The five missing living-doc re-checks, and applying the exact edits they will owe.
- The 7 queued October files (webtransport and latency diagnosis 20 rows, nix review
  fixes 17, mic pre-warm 16, performance inventory 11, post-v2.8.0 self-review 6,
  paperless harvest 5, nix review train of 10-28 4).
- The 73 unharvested archived items.
- Unstruck narrative prose inside the 16 non-September reports (for example 100 items
  in the sidebar-rail report, 72 in the completion-train report, 66 in the OIDC-lane
  report): outside the annotate gate's scope, left exactly as recorded.

## d) Totally fucked up (or nearly)

1. **A false "no home" nearly became a duplicate TODO row.** I drafted and pre-flighted
   a row for a local tw-freshness check that has existed since 2026-11-11. My own
   evidence check caught it one command before commit. Rule for every annotator brief:
   a NO-HOME claim names the searches it ran.
2. **Four verdicts cited a lessons heading that does not exist** ("release
   chronology"; the real home is the provenance section). An annotator wrote them into
   a file I was about to commit; the audit's lessons check caught them. Rule: the
   annotator runs the verdict audit, not only the manager.
3. **A banner count was raised into a misleading truth.** One annotator lifted "24
   items carry no verdict" to 33 by counting routed notes as verdict-less; I rewrote
   the banner to a truthful breakdown (24 routed notes, 4 inline dispositions, 5
   narrative observations, none open work).
4. **Two October briefs were wrong about the banner.** My brief generator reported no
   closure banner for two files that carry one; both annotators kept the real banner.
   The generator's banner detection is a known defect now.
5. **Wall-clock cost.** The resumed turn ran about nine hours for 13 commits: each tool
   call takes minutes on the loaded box, so this order found two annotator results
   unverified and one re-check still running.
6. **Off-vocabulary verdicts left in place.** Three November reports carry the earlier
   sweep's shorthand prefixes (`r:`, `v:`, `w:`) on gate-clean verdicts; I left them
   rather than rewrite more archived text.
7. **Not mine, but load-bearing:** the commit daemon's build gate has failed since
   2026-12-04 22:58 (the Go build cache sits on an automount that is read-only in its
   namespace), so every commit of this turn was made by hand. A foreign `go.mod` and
   `go.sum` sit in `/tmp/verify/` (another session); untouched.

## e) What we should improve

- Annotators run `verdictaudit.py` on their own file before reporting; the manager
  re-runs it. Two of this turn's three real defects were verdict-text errors a tool
  can see.
- A NO-HOME line in a report names the living docs and symbols it searched. The
  tw-freshness save came from the manager repeating the search, not from the brief.
- The brief generator's banner detection and its "no banner exists" sentence must be
  derived from the file, not from a stale flag.
- The annotate writer cannot target indented sub-bullets or lines that carry literal
  tildes; four annotators hand-wrote the canonical form. The writer should accept a
  line number.
- Banner counts need one definition: numbered items with neither a strike nor a route.
- The manager batches its verification into one command per finished file; the box
  load makes every extra call expensive.
- The daemon's build gate must not depend on a writable automounted cache (host-side,
  owner action).

## f) Up to 50 things we should get done next

Ordered. Rows 1 to 4 and 14 to 17 are harvested into TODO_LIST § 2026-12-05
residue.

| #  | Task                                                                                                                                                               | Evidence / home                                                 |
| -- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------- |
| 1  | Manager-verify and commit the visual-verification loop report (50 rows resolved by its annotator)                                                                  | working tree, `check-rows --strict` + `bare-rows` + dprint      |
| 2  | Manager-verify the island-honesty report and route its 8 NO-HOME rows (L94, L104, L105, L107, L108, L109, L114, L120)                                              | working tree, one research pass per row                         |
| 3  | Finish the TODO_LIST residue: the 3 exact edits the re-check lists (the "ZERO triggers fired" sweep log, the dead lens T12 path, the five unstruck SHIPPED rows)   | `~/.cache/webphone-docs-health-v11/verify/recheck-TODO_LIST.md` |
| 4  | Re-check FEATURES, ROADMAP, CHANGELOG, AGENTS.md and docs/DOMAIN_LANGUAGE.md against their verifier reports, one doc per subagent, then apply the exact edits owed | `~/.cache/webphone-docs-health-v11/verify/out-*.md`             |
| 5  | Deliver the final inline Documentation Health Report after rows 1 to 4                                                                                             | health-report-format reference                                  |
| 6  | October file: webtransport and island-latency diagnosis (20 hidden-bare rows)                                                                                      | `docs/status/archived/2026-10-01_02-54_*`                       |
| 7  | October file: nix review fixes train (17 rows)                                                                                                                     | `docs/status/archived/2026-10-01_05-56_*`                       |
| 8  | October file: mic pre-warm accept-latency train (16 rows)                                                                                                          | `docs/status/archived/2026-10-01_04-07_*`                       |
| 9  | October file: performance inventory train (11 rows)                                                                                                                | `docs/status/archived/2026-10-01_05-27_*`                       |
| 10 | October file: post-v2.8.0 execution self-review (6 rows, 1 bare)                                                                                                   | `docs/status/archived/2026-10-01_02-14_*`                       |
| 11 | October file: post-v2.8.0 harvest and paperless train (5 rows)                                                                                                     | `docs/status/archived/2026-10-01_03-52_*`                       |
| 12 | October file: nix review train of 10-28 (4 rows)                                                                                                                   | `docs/status/archived/2026-10-28_01-00_*`                       |
| 13 | Re-measure the hidden-bare inventory over the whole tree and confirm it reads 0                                                                                    | `rg -c '^\| ~~ ~~\s*\|' docs`                                   |
| 14 | Drain the 73 unharvested archived items: harvest each into TODO_LIST or ROADMAP, or annotate it resolved with evidence, one file per subagent                      | audit-all output, about 45 reports                              |
| 15 | Ratchet `annotate_max` 260 to 0 and `audit_max` 82 to the measured count; direction down only                                                                      | `.docs-gates.json`                                              |
| 16 | Update the AGENTS.md sentence that documents the two pins and the ratchet history                                                                                  | AGENTS.md Commands, the docs-gates line                         |
| 17 | Run a scoped buildflow over the doc steps, or record why it was skipped                                                                                            | `nix develop -c buildflow -s …`                                 |
| 18 | Run the full battery on a clean clone of the tip after every landing batch                                                                                         | `scripts/docs-gates.sh --check`                                 |
| 19 | Watch CI to its verdict after each push, by workflow name                                                                                                          | `scripts/ci-verdict.sh <sha>`                                   |
| 20 | Fix the brief generator's banner detection                                                                                                                         | `~/.cache/webphone-docs-health-v11/tools/briefs.py`             |
| 21 | Add "run the verdict audit yourself" and "name your searches" to the annotator instructions                                                                        | `~/.cache/webphone-docs-health-v11/INSTRUCTIONS.md`             |
| 22 | Teach the annotate writer to take a line number for sub-bullets and tilde-bearing lines                                                                            | the docs-health skill's `assets/annotate.go`                    |
| 23 | Decide the unstruck narrative prose in the 16 non-September reports: leave as recorded, or annotate in a later sweep                                               | owner taste                                                     |
| 24 | Start the `projects-management-automation` unit again once the automount is up, so the daemon's build gate writes its cache again                                  | host-side, owner                                                |
| 25 | Normalize the `r:` / `v:` / `w:` verdict prefixes in the three November reports, if the vocabulary rule is meant to bind retroactively                             | owner call                                                      |
| 26 | Trash the foreign `go.mod` and `go.sum` under `/tmp/verify/` once their session is done                                                                            | not this session's files                                        |
| 27 | Record the September-corpus closure in the lessons section's record line (it still says "record: the 2026-12-04 21:11 status report")                              | `docs/lessons.md`                                               |

## g) Questions I cannot answer from the repo

1. **docs/DOMAIN_LANGUAGE.md: ratified or deleted?** The 21:11 report asked; the
   owner's order then listed it among the docs that must be superb, so I ran the
   refresh pass and replaced the DRAFT memo with a LIVING header that says "ratified
   by owner order 2026-12-04". That is my reading, not a recorded ruling. Keep it, or
   delete the glossary and record the absence?
2. **How far does this sweep go beyond the `2026-0*` scope?** The literal scope (every
   September file plus the seven living docs) is done except the re-checks. The same
   defect class lives on in 79 hidden-bare rows across 7 archived October files and 73
   unharvested items across about 45 archived October-to-December reports. Drain them
   in this session (roughly 52 one-file subagent runs), or stop here and leave them
   with this honest count?
3. **F17, the marker-cell rows: does accept-as-is stand?** Rows whose content cells are
   struck with the verdict in the last cell are resolved but read as PARTIAL to the
   strict gate. I accepted them all and never struck a verdict cell; the alternative
   is a token-identical `repair-partial` retrofit per file.

_After this report: waiting for instructions. No subagent is running; two
annotator results are verified-pending in the working tree._
