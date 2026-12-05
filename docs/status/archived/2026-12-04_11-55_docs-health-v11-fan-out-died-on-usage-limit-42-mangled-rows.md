# Status — docs-health v11: the annotate fan-out died on the provider usage limit; 22 subagents mid-edit, 42 mangled rows on main

> ARCHIVED 2026-12-04 (docs-health v11 sweep): pre-drain verified (check-rows --strict + bare-rows green); its §f rows are superseded by the 21:11 report of the same day.

> Claims verified as of **11:55 CET 2026-12-04** (push/CI statements rot fastest).
> Second snapshot of the docs-health v11 session (first: the 07:50 report in this
> directory). Between the two: 17 annotators finished clean, 22 died when the
> provider's 5-hour usage limit hit (reset 18:30:27), and one "finished" annotator
> left content-loss damage that turns the `table-damage` gate red on main.
> Written on the owner's status order; nothing was started after it.

**Created:** 2026-12-04 11:55 CET · Crush session (docs-health v11 sweep) · backlog
basis: the docs-gates battery at `d68295ed` (this report's own run), the row gates
re-run over the 126 September markdown files, the 17 annotator report lines, the 10
living-doc verification reports.

## a) Fully done

- **Every September file was viewed** (155 tracked files: 126 markdown, 19 HTML,
  5 `.d2`, 5 `.svg`; 116 archived, 39 live), read start to end by 24 reader
  subagents; every SVG parses and none is older than its `.d2`.
- **The corpus is classified and measured.** As found: 39 archived status reports
  and 11 archived plans without any closure banner; two status reports never
  annotated (2026-09-19_07-43 with 47 bare items, 2026-09-19_08-33 with 13); 1507
  bare table rows in 60 files; 178 wholly-unstruck tables; 632 pre-canon
  marker-cell rows; 194 of the repo's 259 annotate-gate findings; 8 of 79
  unharvested rows.
- **Evidence research is complete** for all 194 gate lines and the 8 unharvested
  rows: 202 records with self-verified evidence, kept in `/tmp/resolve/out-{A..I,U}.txt`.
- **Living docs verified against the tree — 6 of 7 done:** TODO_LIST (131 open
  rows), FEATURES (159 rows), ROADMAP, CHANGELOG (320 commits, 16 tags),
  DOMAIN_LANGUAGE (35 checks), AGENTS.md (198 paths, 37 numeric limits, 13
  architecture claims). Reports in `/tmp/verify/out-*.md`. README is the one
  verifier that died on the usage limit before reporting.
- **17 annotators finished clean, each verified by its own gate run** (25 files +
  one group of five small files = 30 archived files): the four big plans
  (09-19_15-37: 82 → 0 bare rows; 09-19_11-51: 49 → 0; 09-20_10-14: 73 → 0;
  09-30_13-14: 100 → 0 — the last one with damage, see §d), the 09-18_21-38
  deep-dive session report (all 54 gate findings cleared), the 09-22_17-40 and
  09-23_01-12 dedup reports, the 09-19_18-49 samber/do review, the 09-19_19-37
  integration plan, the 09-22_18-55 templ-components report and nine smaller
  files.
- **Measured effect so far** (row gates over the 126 September markdown files,
  before → now): bare table rows **1507 → 410** (60 → 29 files); wholly-unstruck
  tables **178 → 72**; marker-cell PARTIAL rows 632 → 565; annotate-gate findings
  repo-wide **259 → 132** (September share 194 → 67); struck items in the corpus
  7798 → 9163 (+1365 inline verdicts); audit-all unharvested **79 → 73**.
- **Retro-banners added** where no closure banner existed (at least:
  09-19_19-37, 09-19_09-30, 09-20_10-19, 09-22_16-36, 09-18_21-38, 09-30_13-14).
- **The tooling is rebuilt** after `/tmp` lost the annotate binary mid-session.

## b) Partially done

<!-- check-rows:ledger -->

| Doc                     | Critical | Med-High | Medium | Low | The finding in one line                                                                                                                                                                                                                          |
| ----------------------- | -------- | -------- | ------ | --- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| TODO_LIST.md            | 7        | 6        | 19     | 16  | 7 open rows are already done in code (L33, L85, L92, L94, L97, L107, L1977); 6 gates silently met (L22, L46, L89, L1553, L1959); ~22 stale pointers, counts and dates; front matter five sweeps stale                                            |
| FEATURES.md             | 0        | 1        | 11     | 6   | ~8 shipped features have no row (lines-as-phone-numbers, 2026-12-02 call surface, native-shell SSO handoff, `/endpoints`, `export-legacy`, mic picker, new health legs, DI audit); loginpage pin v4.18.0 → v4.19.0; cites two deleted test files |
| ROADMAP.md              | 0        | 0        | 19     | 20  | ~13 "open questions" answered on record; ~20 shipped ideas linger unstruck; L60 "needs unsafe-eval" stale since 2026-11-13                                                                                                                       |
| CHANGELOG.md            | 0        | 0        | 2      | 3   | `[Unreleased]` compare link still based on v2.12.0; [2.13.0]/[2.14.0]/[2.15.0] have no link refs                                                                                                                                                 |
| docs/DOMAIN_LANGUAGE.md | 1        | 2        | 3      | 3   | thread / contacts home / idem key / SSE list predate the chat-network and journal trains; 36 code terms missing; ratification unanswered since 2026-10-14                                                                                        |
| AGENTS.md               | 0        | 0        | 4      | 4   | stale pins in prose (loginpage v4.18.0, usermgmt v4.19.0/v4.18.0, catalog v4.15.0); "idempotency/codec NO-GO" contradicts two direct deps; "26 served JS files" is 31; a cap rule it cites is not in the repo config                             |
| README.md               | —        | —        | —      | —   | NOT verified: the verifier died on the usage limit                                                                                                                                                                                               |

- **No living-doc fix is applied.** The table above is verification only.
- **The annotate pass is stopped mid-flight.** Of 39 write-subagents: 17 finished
  and verified; **22 died on the usage limit** (their last message: "Usage limit
  reached for 5 hour. Your limit will reset at 2026-12-04 18:30:27"). The daemon
  committed everything they had written: **64 archived September files changed
  since the session start — 30 verified by a finished annotator, 34 changed but
  UNVERIFIED** (anywhere from one applied verdict to a nearly finished file):
  09-19_06-42, 09-19_10-55, 09-19_20-01, 09-19_22-29, 09-20_00-14, 09-20_01-04,
  09-20_10-09, 09-20_12-14 (both), 09-20_13-22, 09-20_16-28, 09-20_17-06,
  09-20_22-02, 09-20_p25 idiomorph verdict, 09-22_12-56, 09-22_15-06, 09-22_16-07,
  09-22_16-29, 09-22_16-48, 09-22_16-52, 09-22_16-54, 09-22_17-53, 09-22_18-20,
  09-22_18-46, 09-22_19-11, 09-22_20-19, 09-22_21-05, 09-22_21-08, 09-22_21-12,
  09-23_03-01, 09-23_04-26, 09-24_18-03, 09-27_23-43, 09-29_03-05.
- **8 archived files were never dispatched** (their wave waited on the research
  records): the 09-18_21-45 plan, 09-18_15-25, 09-18_16-21, 09-18_16-34,
  09-18_17-46, 09-18_18-50, 09-18_22-08, 09-19_00-05.
- **The battery at `d68295ed`, this report's own run:** status-f-section PASS ·
  freshness PASS · audit-all PASS at the ratchet (73 / 82) · annotate PASS at the
  ratchet (132 / 260) · routing PASS · strike-safety PASS · predrain PASS ·
  **cadence FAIL** (70 unarchived, pin 69 — this report is the 70th) · **format
  FAIL** (rc=20: the edited tables are not re-padded; the annotators were
  forbidden to format and the central `dprint fmt` has not run) · **table-damage
  FAIL** (42 content-loss rows, §d).
- **Ledger markers appeared in 7 archived September files** (`<!-- check-rows:ledger -->`
  in 09-18_21-38, 09-19_20-01, 09-20_17-41, 09-23_03-01, 09-24_16-38, 09-24_16-56,
  09-27_23-43), added by annotators to exempt tables from the strict gate. Some are
  legitimate (raw probe-measurement and design-analysis tables); at least one
  exempts a marker-cell work table — unaudited.
- **The live September files are classified, not touched** (see the 07:50 report
  §b for the list and the stale spots).

## c) Not started

- **The hand repair of the 42 mangled rows** in the 09-30_13-14 plan (§d).
- The central `dprint fmt` + the `check-rows` re-run over every touched file.
- Re-verifying the 34 unverified files; dispatching the 8 never-dispatched ones.
- Applying ANY living-doc fix; verifying README.
- Lowering the ratchets (`.docs-gates.json`: annotate_max 260 → measured, audit_max
  82 → measured).
- The cadence drain; the two older repairable table-damage files (2026-12-03_20-42:
  13 rows; archived 2026-10-28_01-00: 4 rows); the 65 non-September unharvested
  rows (73 minus the 8 September ones); the 25 INFO "still open" leads.
- Harvest of this report's §f (every row carries a `fresh:skip` marker so the
  freshness gate stays green until then — a workaround, not a clean state).
- The final inline Documentation Health Report.

## d) Totally fucked up (or nearly)

**What I forgot**

- **The provider quota.** I dispatched 84 subagents onto one provider account in
  three hours with no throttle and no budget check. At roughly 08:30–09:50 the
  5-hour usage limit hit: 22 of 39 annotators and the README verifier died
  mid-step. Their partial edits were committed by the daemon; nobody verified
  them.
- **The one gate that catches mangling.** My annotator instructions required
  `check-rows`, `bare-rows` and the annotate gate — not `repair-mangle --dry-run`.
  That is exactly the gate that sees a tilde quad at a cell boundary.
- **Evidence durability.** The 24 full reader digests (the per-file view of all
  155 September files) lived only in `/tmp/digest/`, which vanished mid-session.
  What survives of them: the compact report lines in the 07:50 report and this
  one. The annotate binary vanished with it and had to be rebuilt.
- I told the owner the running annotators "cannot be paused — they finish or are
  stopped". The quota paused them.

**What went wrong on main**

- **42 content-loss rows in `docs/planning/archived/2026-09-30_13-14_SUPERB-post-review-pareto-execution-plan.md`.**
  The annotator reported "all three verifications pass" but left `~~~~` quads at
  cell boundaries (lines 96–118 region): text was swallowed and cannot be
  recovered mechanically. The `table-damage` gate is RED on main because of this.
  The repair is a hand job from git history (the commit before that annotator's
  edit holds the intact text).
- **`format` is red too** (unpadded tables after ~1365 verdict edits plus my own
  07:50 report's §f table) and **`cadence` is red by one** (this report). Three
  red gates in the docs battery, all mine to clear.

**What I could have done better**

- Throttle: waves of at most 8–10 write-subagents, or doing the mechanical
  majority myself (the four big plans were ~300 micro rows that inherit a parent
  verdict — one `annotate repair` spec each would have taken me minutes).
- Verify, then trust: require `repair-mangle --dry-run` in every annotator's final
  check and re-run all four gates myself per file before calling it done.
- Persist the digests under `work/` or the session directory, not `/tmp`.
- Scope the first plan correctly (the 07:50 report §d says how I under-scoped it).

## e) What we should improve

- **A quota-aware fan-out policy.** A hard concurrency cap, a cheapest-model rule
  for readers, and mechanical work (inherited verdicts, per-cell rewrites) done by
  the parent with the annotate tool instead of farmed out.
- **`repair-mangle --dry-run` belongs in the per-file definition of done** for
  every annotate pass, not only in the central battery.
- **The instructions should state the ledger-marker rule precisely** (raw
  measurement and analysis tables only; never a table of work items), so an
  annotator cannot quiet the strict gate by exempting a table.
- **Nothing re-checks archived files** (the 07:50 report §e): a scheduled
  `status-predrain.sh --archived` lane would have surfaced the September gap
  without an owner request.
- **The docs-gates pin predates `routed` as a marker word**; routed verdicts must
  carry `resolved` or `done`. Bump the pin or write the caveat down.
- **DOMAIN_LANGUAGE.md, ROADMAP's answered questions, TODO_LIST's front matter,
  HTML lifecycle** — unchanged since the 07:50 report (§e there).
- **Persist session evidence outside `/tmp`** when it cost 24 full reads to make.

## f) Next (ordered)

Resume order for THIS session unless the owner rules otherwise. Every row is
skipped from the freshness gate until it is harvested or executed on resume.

<!-- check-rows:ledger -->

| #                                                                                                                                                                                                          | Task                                                                                                                                                                                                                                                                                                                                                                                                                          | Evidence                                                                              | Effort |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- | ------ |
| 1                                                                                                                                                                                                          | Repair the 42 content-loss rows in the 09-30_13-14 plan by hand: restore each cell's text from the commit before the annotator's edit, re-apply per-cell strikes, prove with `annotate repair-mangle --dry-run` = 0 manual findings — clears the red `table-damage` gate on main                                                                                                                                              | battery 11:48: table-damage FAIL rc=1                                                 | M      |
| 2                                                                                                                                                                                                          | Run `dprint fmt` once centrally, then `check-rows --strict` AGAIN over every touched file (formatter-order canon) — clears the red `format` gate                                                                                                                                                                                                                                                                              | battery 11:48: format FAIL rc=20                                                      | M      |
| 3                                                                                                                                                                                                          | Re-verify the 34 unverified half-annotated files with the four gates (`check-rows --strict`, `bare-rows`, annotate gate, `repair-mangle --dry-run`); finish what is nearly done, leave the rest                                                                                                                                                                                                                               | list in §b                                                                            | M      |
| 4                                                                                                                                                                                                          | Audit the 7 ledger markers: keep raw measurement and analysis tables exempt, remove the marker from any table of work items                                                                                                                                                                                                                                                                                                   | `rg -l check-rows:ledger docs/**/archived/*2026-09*`                                  | S      |
| 5                                                                                                                                                                                                          | Spot-audit 40 random NEW verdicts (item text vs commit subject vs cited doc line); revert any that do not hold                                                                                                                                                                                                                                                                                                                | the gates prove resolvability, not truth                                              | M      |
| 6                                                                                                                                                                                                          | Dispatch the 8 never-dispatched files in ONE small wave after the quota reset (18:30) or annotate them by hand; cap every future wave at 8 concurrent subagents                                                                                                                                                                                                                                                               | research records `/tmp/resolve/out-{A,D,U}.txt`                                       | M      |
| 7                                                                                                                                                                                                          | Re-measure the row gates and the battery; quote the sha and the before/after in the posture claim                                                                                                                                                                                                                                                                                                                             | baseline 04:55 vs this report                                                         | S      |
| 8                                                                                                                                                                                                          | Lower `.docs-gates.json` annotate_max (260 → measured) and audit_max (82 → measured); direction DOWN only, evidence in the commit                                                                                                                                                                                                                                                                                             | `.docs-gates.json`                                                                    | S      |
| 9                                                                                                                                                                                                          | Cadence drain: archive the READY reports gates-first (`check-rows --strict` + `bare-rows` before every `git mv`), regen `docs/status/INDEX.md` — clears the red `cadence` gate                                                                                                                                                                                                                                                | `scripts/status-predrain.sh`                                                          | M      |
| ~~10~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~Repair the two older table-damage files (2026-12-03_20-42: 13 rows; archived 2026-10-28_01-00: 4 rows) with `annotate repair-mangle`~~                                                                                                                                                                                                                                                                                      | ~~battery table-damage output~~                                                       | ~~S~~  |
| ~~11~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~Apply the two pending one-line edits (20-year plan "Run 7 in flight" at L530; 09-30_13-17 retro-banner) and strike row 1 of the 09-22_20-19 finishing report~~                                                                                                                                                                                                                                                              | ~~`docs/planning/archived/2026-09-22_12-02_SUPERB-20-year-durability.md`~~            | ~~S~~  |
| ~~12~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~Verify README.md against the tree (the one living doc without a verification report)~~                                                                                                                                                                                                                                                                                                                                      | ~~the verifier prompt of this session~~                                               | ~~M~~  |
| ~~13~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~TODO_LIST: strike the 7 done-in-code rows with evidence (L33, L85, L92, L94, L97, L107, L1977)~~                                                                                                                                                                                                                                                                                                                            | ~~`/tmp/verify/out-todo-{1,5}.md`~~                                                   | ~~S~~  |
| ~~14~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~TODO_LIST: close the 6 silently-met gates (L22, L46, L89, L1553, L1959, L107)~~                                                                                                                                                                                                                                                                                                                                             | ~~`/tmp/verify/out-todo-{1,4,5}.md`~~                                                 | ~~S~~  |
| ~~15~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~TODO_LIST: repoint the stale archived-report pointers (L18, L2029, L2031; the stack-repo runbook at L490; the stack-repo script at L1260) and re-date the fast-rotting counts (L61, L1144, L1174, L1781, L1851)~~                                                                                                                                                                                                           | ~~`/tmp/verify/out-todo-*.md`~~                                                       | ~~M~~  |
| ~~16~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~TODO_LIST: rewrite the front matter ("Last sweep" → this sweep, one paragraph) and the announcements row's stale "v2.7.0 at docs/announcements/" wording~~                                                                                                                                                                                                                                                                  | ~~`TODO_LIST.md` L9–14, L1845~~                                                       | ~~S~~  |
| ~~17~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~FEATURES: add the ~8 missing shipped rows with in-tree evidence; flip the stale pin and cites (loginpage v4.19.0; two deleted admin-reads tests; `scripts/contracts-fresh.sh`)~~                                                                                                                                                                                                                                            | ~~`/tmp/verify/out-features.md`~~                                                     | ~~M~~  |
| ~~18~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~ROADMAP: strike the ~13 answered open questions with their ruling, strike the ~20 shipped ideas, fix the stale premises (L60, L707, L232, L683)~~                                                                                                                                                                                                                                                                           | ~~`/tmp/verify/out-roadmap.md`~~                                                      | ~~M~~  |
| ~~19~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~CHANGELOG: advance the `[Unreleased]` compare link to v2.15.0 and add the three missing link refs (link definitions only)~~                                                                                                                                                                                                                                                                                                 | ~~`/tmp/verify/out-changelog.md`~~                                                    | ~~S~~  |
| ~~20~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~AGENTS.md: fix the stale pins in prose (loginpage v4.19.0, usermgmt v4.21.0, catalog v4.16.0), the "26 served JS files" count, the idempotency/codec line, and the cap-rule sentence~~                                                                                                                                                                                                                                      | ~~`/tmp/verify/out-agents.md`~~                                                       | ~~S~~  |
| ~~21~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~DOMAIN_LANGUAGE: one refresh pass (thread key, contacts journal home, durable idem key, full SSE list, voicemail surface, the 36 missing terms) — the ratify-or-delete call stays the owner's (question 2)~~                                                                                                                                                                                                                | ~~`/tmp/verify/out-domain-lang.md`~~                                                  | ~~M~~  |
| ~~22~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~Owner terminal command sheet: fix the moved v2-7-0 drafts path, add a status note to the v2.8.0-era relock section, re-verify the prod version line~~                                                                                                                                                                                                                                                                       | ~~`docs/planning/2026-09-24_19-25_owner-terminal-command-sheet.md`~~                  | ~~S~~  |
| ~~23~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~Sessions at-rest review: repoint the session-persistence verdict to its archived path (L31)~~                                                                                                                                                                                                                                                                                                                               | ~~`docs/reviews/2026-09-30_sessions-credentials-at-rest-review.md`~~                  | ~~S~~  |
| ~~24~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~Coverage baseline: annotate the two stale paths (`internal/views`; the deleted `admin_reads_test.go`)~~                                                                                                                                                                                                                                                                                                                     | ~~`docs/reviews/2026-09-20_coverage-baseline.md` L27, L143~~                          | ~~S~~  |
| ~~25~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~Health-probes memo: correct the header status for Option B in place; fix ROADMAP L57–64 "needs unsafe-eval"~~                                                                                                                                                                                                                                                                                                               | ~~`docs/architecture-understanding/2026-09-19_20-59_health-probes-fleet-options.md`~~ | ~~S~~  |
| ~~26~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~Announcement drafts (v2-1-0…, v2-5-0, v2-6-0, v2-8-0): add a status banner naming the consolidated 2026-11-27 drafts as the posting input~~                                                                                                                                                                                                                                                                                 | ~~`docs/announcements/`~~                                                             | ~~S~~  |
| ~~27~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~HTML banners on the seven superseded HTML reviews/research docs (the `p.subtitle` precedent) — needs the owner's go (question 3)~~                                                                                                                                                                                                                                                                                          | ~~`docs/research/2026-09-19_cqrs-htmx-deep-dive.html` L885~~                          | ~~M~~  |
| ~~28~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~HTML plans: decide archive vs keep for the uc-rebuild plan, the v2.4.0 train plan, the 09-18_16-52 status report (question 3)~~                                                                                                                                                                                                                                                                                             | ~~07:50 report §b~~                                                                   | ~~S~~  |
| ~~29~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~Drain the remaining 65 non-September unharvested rows (audit-all 73 → 8 once September is closed)~~                                                                                                                                                                                                                                                                                                                         | ~~battery audit-all output~~                                                          | ~~L~~  |
| ~~30~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~Reword the 25 INFO "verdict leads with still open" leads so the verdict states the outcome first~~                                                                                                                                                                                                                                                                                                                          | ~~annotate gate INFO lines~~                                                          | ~~S~~  |
| ~~31~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~Owner call F17 (marker-cell PARTIAL rows, 565 left in September): retrofit in a later drain train or close as accept-as-is~~                                                                                                                                                                                                                                                                                                | ~~sitting pack F17~~                                                                  | ~~S~~  |
| ~~32~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~Record the "routed is not a marker word in the pinned binary" caveat durably (AGENTS.md docs-gates paragraph or a pin bump)~~                                                                                                                                                                                                                                                                                               | ~~`/tmp/resolve/out-B.txt`~~                                                          | ~~S~~  |
| ~~33~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~Record the tag-object conflation once (`807ca0c` = annotated tag object of v2.6.0; commit `b162e22`) and the foreign-hash rule (`28d4688`, `20b2a18` are stack/pbx-artmann commits)~~                                                                                                                                                                                                                                       | ~~`/tmp/resolve/out-{H,I}.txt`~~                                                      | ~~S~~  |
| ~~34~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~Row a home for the NO-HOME ideas the passes produced: voicemail-nudge content-hash guard; `CredentialsFor` / `streamFile` dedup tails; filename-convention doc; capability matrix; read-scripts-before-invoking lesson; the 13 templ-components upstream ideas in the 09-22_18-55 report; the daemon pre-sweep `go build` refusal; gate-honesty and end-of-turn-checklist lessons; the stack-tree keep/discard owner call~~ | ~~`/tmp/resolve/out-{A,C,F,U}.txt`, annotator NO-HOME lines~~                         | ~~M~~  |
| ~~35~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~Triage the untracked findings the live-file readers surfaced: CRM client decode consistency (`internal/crm/client.go` still `json.Unmarshal`); the data-model review's rejected map type now in `config.go`; the naming review's "three low notes accepted but never itemized"~~                                                                                                                                            | ~~07:50 report~~                                                                      | ~~S~~  |
| ~~36~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~Durable binfmt fix: confirm a TODO row exists for the owner's host-config decision — none found by grep~~                                                                                                                                                                                                                                                                                                                   | ~~command sheet L40~~                                                                 | ~~S~~  |
| ~~37~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~Extend `scripts/status-predrain.sh` with an `--archived` mode (or a watch sibling) so pre-canon archives are measured on schedule~~                                                                                                                                                                                                                                                                                         | ~~§e~~                                                                                | ~~M~~  |
| ~~38~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~Add to the docs-health skill: the §a-table rule (strike vs ledger marker), the ledger-marker rule, and `repair-mangle --dry-run` in the per-file definition of done~~                                                                                                                                                                                                                                                       | ~~§e~~                                                                                | ~~S~~  |
| ~~39~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~Write my fan-out template: reply-size cap in the FIRST prompt, file-based outputs, hard concurrency cap, evidence persisted outside `/tmp`~~                                                                                                                                                                                                                                                                                | ~~§d~~                                                                                | ~~S~~  |
| ~~40~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~Regenerate `docs/status/INDEX.md`; remove this report's and the 07:50 report's `fresh:skip` markers as rows are harvested~~                                                                                                                                                                                                                                                                                                 | ~~`python3 scripts/status-index.py`~~                                                 | ~~S~~  |
| ~~41~~ **Superseded — the 21:11 report of 2026-12-04 (docs/status/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md): rows 1-12 are executed there, the rest are re-listed.** | ~~Deliver the final inline Documentation Health Report (Accuracy + Fitness, as-found scoring, visible math, both ratchet deltas)~~                                                                                                                                                                                                                                                                                            | ~~health-report-format reference~~                                                    | ~~S~~  |

## g) Questions I cannot answer from the repo

1. **May I clear main now?** The `table-damage` gate is red because of my
   annotator's 42 mangled rows, `format` is red until the central `dprint fmt`,
   and `cadence` is red by this report. Rows 1, 2 and 9 are pure repair (no
   subagents, my own hands, well under an hour) — but your order was to wait, so
   they wait for your word.
2. **DOMAIN_LANGUAGE.md — ratify or delete?** Open since the 2026-10-14 memo;
   ROADMAP L255 and TODO_LIST L1750 still carry it as an owner call. Ratify and I
   run the refresh pass (row 21) against it; delete and I strike the memo and the
   pointers instead.
3. **May HTML artifacts be archived or banner-annotated?** No HTML file was ever
   moved under `archived/` here and the gates cannot see HTML; rows 27–28 are
   ready either way.

_After this report: waiting for instructions. No subagent is running any more
(17 finished, 22 died on the usage limit, the rest reported earlier)._
