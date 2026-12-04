# Status — docs-health v11 over the September corpus: all 155 `2026-0*` files viewed, evidence in, living docs verified, annotate fan-out PAUSED mid-flight

> ARCHIVED 2026-12-04 (docs-health v11 sweep): pre-drain verified (check-rows --strict + bare-rows green); its §f rows are superseded by the 11:55 and 21:11 reports of the same day.

> Claims verified as of **07:50 CET 2026-12-04** (push/CI statements rot fastest).
> Session: the owner's order "view ALL `**/2026-0*` files, execute the docs-health
> skill properly" — an AUDIT (BUILD + HARVEST + VERIFY + ANNOTATE) over every
> September-2026 artifact plus the seven living docs. Interrupted by the owner's
> status order at 07:41 with 39 write-subagents mid-annotate; nothing new was
> started after that order.

**Created:** 2026-12-04 07:50 CET · Crush session (docs-health v11 sweep) · backlog
basis: the docs-gates battery baseline at `c6fef44e`, 24 start-to-end reader digests
of the 155 September files, 10 evidence-research batches (194 gate lines + 8
unharvested rows), 9 living-doc verification reports (README + AGENTS pending).

## a) Fully done

- **Skill + tooling loaded.** docs-health SKILL.md and its references
  (health-report-format, harvest-guide, verify-checklist, doc-ownership,
  agents-quality-guide) read; the docs-health writer rebuilt from the skill source
  (`/tmp/annotool/annotate`, /tmp is wiped per session); the docs-gates rule source
  read to learn the exact marker vocabulary the gate accepts.
- **Baseline battery measured** at `c6fef44e` (`scripts/docs-gates.sh --check`):
  format PASS · status-f-section PASS · freshness PASS · audit-all PASS at the
  ratchet (79 unharvested, pin 82) · annotate PASS at the ratchet (259 findings,
  pin 260 — ONE finding of headroom) · routing PASS (0 unrouted) · **cadence FAIL
  (70 unarchived, pin 69; predrain: 3 READY, 68 BLOCKED)** · table-damage PASS with
  two repairable files (2026-12-03_20-42 self-review 13 rows; archived
  2026-10-28_01-00 nix-review 4 rows) · strike-safety PASS (567 files). Overall:
  FAIL on cadence only.
- **Every September file VIEWED.** 155 tracked files match `/2026-0*`: 126 markdown
  (116 archived, 10 live), 19 HTML, 5 `.d2`, 5 `.svg`. 24 read-only reader
  subagents read each one start to end (markdown in full; HTML via a text
  conversion read to the last line; `.d2` sources in full). All 5 SVG renders parse
  as XML and none is older than its `.d2`. Full digests: `/tmp/digest/full-*.md`.
- **The corpus classified** (per-file: type, verdict quoted verbatim, item
  inventory, governing decisions, stale paths, cited-by). Headline: the
  2026-09-18 → 09-22 archived cohort was archived BEFORE the row gates existed —
  39 archived status reports and 11 archived plans carry no closure banner of any
  kind, two status reports were never annotated at all (2026-09-19_07-43: 47 bare
  items; 2026-09-19_08-33: 13) although two sibling reports claim they were, and
  the readers counted ~457 bare items in archived status reports alone.
- **Mechanical truth measured with the repo's own gates** over the 126 September
  markdown files: `check-rows --strict` → 178 wholly-unstruck tables + 632
  PARTIAL marker-cell rows; `bare-rows` → 1507 bare table rows in 60 files (1357 of
  them in archived files); the annotate gate → 194 of the repo's 259 findings live
  in September files; audit-all → 8 of its 79 unharvested rows are September rows.
- **Evidence research finished for every gate-flagged line.** 10 read-only
  researcher subagents produced 202 records (194 gate lines + the 8 unharvested
  rows), each with a proposed verdict and self-verified evidence
  (`/tmp/resolve/out-{A..I,U}.txt`). Outcome: 1 UNKNOWN (a line that already
  carries a done verdict), 6 NO-HOME (ideas carried nowhere today), the rest done /
  routed / decided / won't-implement / mechanical fixes. One measurement worth
  keeping: the docs-gates binary this repo PINS does not know `routed` as a marker
  word — a routed verdict must also say `resolved` or `done`.
- **Living docs verified against the tree** for 5 of 7 (full reports in
  `/tmp/verify/out-*.md`): TODO_LIST (131 open rows), FEATURES (159 rows), ROADMAP,
  CHANGELOG (17 headings, 16 tags, 320 commits), DOMAIN_LANGUAGE (35 checks). See
  the findings table in §b.
- **The annotate fan-out prepared and dispatched**: per-file to-do lists
  (`/tmp/annot/<basename>.txt` for 116 archived files) merging the gate findings,
  the pre-resolved proposals and the bare rows; one instruction file
  (`/tmp/annot/INSTRUCTIONS.md`) with the hard rules (edit only the assigned file,
  never commit/format, never invent evidence, leave unresolved rows bare).
- **Two truths of the corpus worth keeping** (found by the readers, not yet
  recorded anywhere durable): `807ca0c` is the annotated tag OBJECT of v2.6.0, not
  a tag name (four gate flags across three files stem from that one conflation);
  `28d4688` is a consuming-stack commit that three webphone verdicts cite as
  `done at`.

## b) Partially done

- **ANNOTATE pass over the archived September cohort — IN FLIGHT.** 39
  write-subagents are running (35 wave-1 groups covering 83 files, 4 wave-2 groups
  covering 12 files); 8 files wait for their wave-2 dispatch (the 09-18_21-45 plan,
  09-18_15-25, 09-18_16-21, 09-18_16-34, 09-18_17-46, 09-18_18-50, 09-18_22-08,
  09-19_00-05). At 07:45 exactly one file showed annotator edits in the working
  tree (the 09-20_10-14 pareto plan); no annotator has reported back yet. They
  cannot be paused — they finish or are stopped (`agent_stop`), and a stop leaves
  a file half-annotated (harmless: every edit is an inline verdict, nothing is
  deleted). The auto-commit daemon commits their edits as they land.
- **Living docs: verified, NOT yet fixed.** Findings as found (scored in the final
  health report, which is still owed):

<!-- check-rows:ledger -->

| Doc                     | Critical | Med-High | Medium | Low | The finding in one line                                                                                                                                                                                                                          |
| ----------------------- | -------- | -------- | ------ | --- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| TODO_LIST.md            | 7        | 6        | 19     | 16  | 7 open rows are already done in code (L33, L85, L92, L94, L97, L107, L1977); 6 gates silently met (L22, L46, L89, L1553, L1959, …); ~22 stale pointers, counts and dates                                                                         |
| FEATURES.md             | 0        | 1        | 11     | 6   | ~8 shipped features have no row (lines-as-phone-numbers, 2026-12-02 call surface, native-shell SSO handoff, `/endpoints`, `export-legacy`, mic picker, new health legs, DI audit); loginpage pin v4.18.0 → v4.19.0; cites two deleted test files |
| ROADMAP.md              | 0        | 0        | 19     | 20  | ~13 "open questions" are answered on record; ~20 shipped ideas linger unstruck; L60 "needs unsafe-eval" premise stale since 2026-11-13                                                                                                           |
| CHANGELOG.md            | 0        | 0        | 2      | 3   | `[Unreleased]` compare link still based on v2.12.0; [2.13.0]/[2.14.0]/[2.15.0] have no link refs                                                                                                                                                 |
| docs/DOMAIN_LANGUAGE.md | 1        | 2        | 3      | 3   | thread / contacts home / idem key / SSE list predate the chat-network and journal trains; 36 code terms missing; ratification unanswered since 2026-10-14                                                                                        |
| README.md               | —        | —        | —      | —   | verifier still running                                                                                                                                                                                                                           |
| AGENTS.md               | —        | —        | —      | —   | verifier still running                                                                                                                                                                                                                           |

- **The live September files are classified, not yet touched** (39 files):
  KEEP-AS-REFERENCE (both architecture reviews, the four architecture `.d2`/`.svg`
  pairs, coverage baseline, hub-fanout baseline, the sessions at-rest review, the
  v2-8-0 drafts, the larsartmann-stack deep-dive, the data-model review);
  SUPERSEDED-BY-NEWER but bannerless (the 09-18 cqrs-htmx deep-dive, the
  templ-components deep-dive, the five 09-19 19:18 reviews, the 09-23 full-code
  review); ARCHIVE-CANDIDATE (the uc-rebuild plan, the v2.4.0 train plan, the
  09-18_16-52 status HTML — all HTML, and no HTML file was ever archived here);
  ANNOTATE (three announcement-draft files, the setup-shell plan's unmarked rows);
  NEEDS-OWNER (the owner terminal command sheet's durable binfmt fix; the
  health-probes memo's Option A).
- **Stale spots in live September files found, not yet fixed:** the command sheet
  cites `docs/announcements/2026-09-24_v2-7-0_drafts.md` at its live path (it moved
  to `archived/`) and still presents the v2.8.0-era relock ritual without a status
  note; the sessions at-rest review cites the session-persistence verdict at its
  live path (archived since); the coverage baseline cites `internal/views` and a
  deleted `admin_reads_test.go`; the health-probes memo's header says "RECORDED, NOT
  EXECUTED" although Option B shipped twice over; the 2026-09-19 "improved"
  architecture diagram lists a systemd watchdog as an adopted delta (never
  adopted — `Type=simple` is deliberate); the data-model review's decision log
  rejects `map[domain.Extension]string` while `internal/config/config.go` uses it.
- **Two one-line edits were read and staged in my head, not applied** (the write
  tool refused them for a missing prior view; the re-read happened afterwards):
  the 20-year-durability plan log still says "Run 7 (the ×2-green) in flight" (run
  7 went ×2 green at 19:55 that day), and the archived 09-30_13-17 dedup report has
  no closure banner.

## c) Not started

- Applying ANY living-doc fix (the table in §b is verification only).
- Lowering the ratchets (`.docs-gates.json`: annotate_max 260, audit_max 82) to the
  values measured after the drain.
- The cadence drain (the battery's only red gate). Another session archived one
  READY report during this session; THIS report adds one unarchived file again, so
  the count must be re-measured and drained gates-first (`scripts/status-predrain.sh`).
- The final formatting + re-verification cycle the canon requires after any
  annotate sweep: `dprint fmt`, then `check-rows` AGAIN over every touched file,
  then the full battery.
- The two repairable table-damage files, the 71 non-September unharvested rows,
  the 25 INFO "verdict leads with still open" lines.
- The final inline Documentation Health Report (Accuracy + Fitness with visible
  math, as-found scoring).
- Harvest of this report's §f into TODO_LIST / ROADMAP (pre-flighted). Every §f
  row below carries a `fresh:skip` marker so the freshness gate stays green until
  that harvest — a deliberate workaround for the interruption, not a clean state.

## d) Totally fucked up (or nearly)

- **I under-scoped the first plan.** I framed the September work as "194 flagged
  lines + 8 unharvested rows". The readers showed the real state: ~457 bare items
  in archived status reports, 1507 bare table rows, 39 bannerless archived status
  reports, two never-annotated reports. The plan was re-shaped mid-session (per-file
  annotators) — correct in the end, but an hour of fan-out went out before the
  scale was known.
- **I let the first reports flood my context.** Eleven reader/researcher reports
  arrived long-form (~60 KB) before I sent every still-running subagent a
  reply-size cap and a file-based output rule; two had already finished and re-sent
  their full digests when asked to shorten. From then on all 51 later reports were
  10–60 lines with the detail on disk. The cap belongs in the FIRST prompt.
- **Duplicated reading.** The 10 researchers and the 39 annotators read the same 32
  files twice. Cheaper order: classify first, then let per-file annotators do the
  research inline, keeping the researchers only as an independent audit sample.
- **A foreign in-flight change sits in the tree** (not mine, untouched): `go.mod`,
  `go.sum`, `internal/app/app.go`, `internal/readmodels/pushgate.go` modified and
  `internal/readmodels/pushgate_test.go` untracked — another session's work. Noted
  because AGENTS.md calls a bare `go.mod` delta in a daemon commit a defect class
  (vendorHash re-pin); not my call.
- **Nothing was committed, pushed or formatted by me** — by design (the daemon
  commits; formatting is a central step). The cost: the tree currently mixes that
  foreign change with annotator edits, so any gate run now measures both.

## e) What we should improve

- **Nothing re-checks archived files.** `bare-rows` and `check-rows --strict` run
  only as the archive PRE-gate; a file archived before 2026-11-04 is never looked
  at again. The whole September gap was invisible to every gate until an owner
  asked to "view all 2026-0* files". A scheduled `status-predrain.sh --archived`
  (or an `audit-red-watch` sibling) would surface the class the day it is measured.
- **Bump or document the docs-gates pin.** The pinned binary predates `routed` as a
  marker word; every routed verdict must carry `resolved`/`done` or it re-flags.
  That caveat now lives only in this report and a /tmp instruction file.
- **HTML reports have no lifecycle.** 19 HTML artifacts, no archive precedent, no
  gate coverage (the annotate rules scan markdown only). Seven superseded HTML
  reviews/research docs carry no banner; three executed HTML plans sit among live
  planning docs.
- **State the §a rule once.** `check-rows --strict` flags every "Fully done"
  evidence table as UNTOUCHED; each sweep re-derives whether those rows need
  strikes or a ledger marker. One sentence in the docs-health skill ends that.
- **DOMAIN_LANGUAGE.md is the weakest living doc** and the one every other doc
  leans on for vocabulary: its three highest-traffic entries (thread, contacts
  home, idem key) describe the pre-2026-10-23 world, 36 code terms are absent, and
  AGENTS.md does not even link to it. The ratify-or-delete question is open since
  2026-10-14.
- **TODO_LIST.md front matter lies by five sweeps** ("Last sweep: 2026-11-06") and
  rows cite fast-rotting in-code numbers (limiter pins, counts) that
  `internal/arch` tests and AGENTS.md own; rows should point at the owner, not copy
  the number.
- **ROADMAP "Open questions (owner calls)" is a answered-questions graveyard**: 13
  of ~40 have a recorded ruling (ride-main, 60-minute push bar, fix-forward
  protocol, mobile first-class, …) and still read as open.
- **Subagent reply caps and file-based outputs** should be the default in my
  fan-out prompts (see §d).

## f) Next (ordered)

Resume order for THIS session unless the owner rules otherwise; every row is
skipped from the freshness gate until it is harvested or executed on resume.

<!-- check-rows:ledger -->

| #                                                                                                                                                                                               | Task                                                                                                                                                                                                                                                                                                   | Evidence                                                                                   | Effort |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ | ------ |
| 1                                                                                                                                                                                               | Let the 39 in-flight annotators finish (or stop them on the owner's word) and collect their per-file report lines                                                                                                                                                                                      | `/tmp/annot/INSTRUCTIONS.md` report format                                                 | S      |
| 2                                                                                                                                                                                               | Dispatch the 8 remaining wave-2 files (their researcher records exist in `/tmp/resolve/out-{A,D,U}.txt`)                                                                                                                                                                                               | `/tmp/annot/<basename>.txt` section B                                                      | S      |
| 3                                                                                                                                                                                               | Re-run `check-rows --strict`, `bare-rows` and the annotate gate over all 126 September markdown files; record before/after                                                                                                                                                                             | baseline: 194 findings, 1507 bare rows, 178 untouched tables                               | S      |
| 4                                                                                                                                                                                               | Spot-audit 40 random NEW verdicts (item text vs commit subject vs cited doc line); revert any that do not hold                                                                                                                                                                                         | the gates prove resolvability, not truth                                                   | M      |
| 5                                                                                                                                                                                               | Apply the two pending one-line edits (20-year plan "Run 7 in flight"; 09-30_13-17 retro-banner) and strike row 1 of the 09-22_20-19 finishing report once its annotator is done                                                                                                                        | `docs/planning/archived/2026-09-22_12-02_SUPERB-20-year-durability.md` L530                | S      |
| 6                                                                                                                                                                                               | `dprint fmt`, then `check-rows` AGAIN over every touched file (formatter-order canon), then `scripts/docs-gates.sh --check`                                                                                                                                                                            | AGENTS.md § Docs-health ritual                                                             | M      |
| 7                                                                                                                                                                                               | Lower `.docs-gates.json` annotate_max and audit_max to the measured values (direction DOWN only, evidence in the commit)                                                                                                                                                                               | `.docs-gates.json`                                                                         | S      |
| 8                                                                                                                                                                                               | TODO_LIST: strike the 7 done-in-code rows with evidence (L33, L85, L92, L94, L97, L107, L1977)                                                                                                                                                                                                         | `/tmp/verify/out-todo-{1,5}.md`                                                            | S      |
| 9                                                                                                                                                                                               | TODO_LIST: close the 6 silently-met gates (L22 go-appkit tag contains 7adc8f3; L46 authztest prerequisites landed; L89 Go 1.27.4 nixpkgs gate; L1553 pma#348 landed; L1959 18-08 report archived; L107 android v0.2.3 tagged)                                                                          | `/tmp/verify/out-todo-{1,4,5}.md`                                                          | S      |
| ~~10~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~TODO_LIST: repoint the stale archived-report pointers (L18, L2029, L2031, L490's stack-repo runbook, L1260's stack-repo script) and re-date the fast-rotting counts (L61, L1144, L1174, L1781, L1851)~~                                                                                              | ~~`/tmp/verify/out-todo-*.md`~~                                                            | ~~M~~  |
| ~~11~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~TODO_LIST: rewrite the front matter ("Last sweep" → this sweep, one paragraph)~~                                                                                                                                                                                                                     | ~~`TODO_LIST.md` L9–14~~                                                                   | ~~S~~  |
| ~~12~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~FEATURES: add the ~8 missing shipped rows with in-tree evidence and flip the stale pin/cites (loginpage v4.19.0; the two deleted admin-reads tests; `scripts/contracts-fresh.sh`)~~                                                                                                                  | ~~`/tmp/verify/out-features.md`~~                                                          | ~~M~~  |
| ~~13~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~ROADMAP: strike the ~13 answered open questions with their ruling, strike the ~20 shipped ideas, fix the stale premises (L60 unsafe-eval, L707 store coverage, L232 ParseTransport, L683 transcription)~~                                                                                            | ~~`/tmp/verify/out-roadmap.md`~~                                                           | ~~M~~  |
| ~~14~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~CHANGELOG: advance the `[Unreleased]` compare link to v2.15.0 and add the [2.13.0]/[2.14.0]/[2.15.0] link refs (link definitions only — released entries stay untouched)~~                                                                                                                           | ~~`/tmp/verify/out-changelog.md`~~                                                         | ~~S~~  |
| ~~15~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~Apply the README and AGENTS.md findings once their two verifiers report~~                                                                                                                                                                                                                            | ~~`/tmp/verify/out-{readme,agents}.md`~~                                                   | ~~M~~  |
| ~~16~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~DOMAIN_LANGUAGE: one refresh pass (thread key, contacts journal home, durable idem key, the full SSE list, the missing `notes`/`review` events, voicemail surface, the 36 missing terms) — the ratify-or-delete call stays the owner's (question 1)~~                                                | ~~`/tmp/verify/out-domain-lang.md`~~                                                       | ~~M~~  |
| ~~17~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~Owner terminal command sheet: fix the moved v2-7-0 drafts path, add a status note to the v2.8.0-era relock section, re-verify the prod version line~~                                                                                                                                                | ~~`docs/planning/2026-09-24_19-25_owner-terminal-command-sheet.md` L49, L68, L155~~        | ~~S~~  |
| ~~18~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~Sessions at-rest review: repoint the session-persistence verdict to its archived path (L31)~~                                                                                                                                                                                                        | ~~`docs/reviews/2026-09-30_sessions-credentials-at-rest-review.md`~~                       | ~~S~~  |
| ~~19~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~Coverage baseline: annotate the two stale paths (`internal/views`; the deleted `admin_reads_test.go`)~~                                                                                                                                                                                              | ~~`docs/reviews/2026-09-20_coverage-baseline.md` L27, L143~~                               | ~~S~~  |
| ~~20~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~Health-probes memo: correct the header status for Option B in place; fix ROADMAP L57–64 "needs unsafe-eval"~~                                                                                                                                                                                        | ~~`docs/architecture-understanding/2026-09-19_20-59_health-probes-fleet-options.md` L3–4~~ | ~~S~~  |
| ~~21~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~Announcement drafts (v2-1-0…, v2-5-0, v2-6-0, v2-8-0): add a status banner naming the consolidated 2026-11-27 drafts as the posting input; fix the TODO row's "AND v2.7.0 at docs/announcements/" wording~~                                                                                          | ~~`TODO_LIST.md` L1845~~                                                                   | ~~S~~  |
| ~~22~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~HTML banners: add a SUPERSEDED note to the 09-18 cqrs-htmx deep-dive, the templ-components deep-dive, the five 09-19 reviews and the 09-23 full-code review (the `p.subtitle` precedent) — needs the owner's go (question 2)~~                                                                       | ~~`docs/research/2026-09-19_cqrs-htmx-deep-dive.html` L885~~                               | ~~M~~  |
| ~~23~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~HTML plans: decide archive vs keep for the uc-rebuild plan, the v2.4.0 train plan and the 09-18_16-52 status report (question 2)~~                                                                                                                                                                   | ~~reader digests `/tmp/digest/full-sept-live-{2,9}.md`~~                                   | ~~S~~  |
| ~~24~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~Cadence drain: re-measure, then archive the READY reports gates-first (`check-rows --strict` + `bare-rows` before every `git mv`) and regen `docs/status/INDEX.md`~~                                                                                                                                 | ~~`scripts/status-predrain.sh`~~                                                           | ~~M~~  |
| ~~25~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~Repair the two table-damage files (2026-12-03_20-42: 13 rows; archived 2026-10-28_01-00: 4 rows) with `annotate repair-mangle`~~                                                                                                                                                                     | ~~baseline table-damage gate output~~                                                      | ~~S~~  |
| ~~26~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~Drain the remaining 71 non-September unharvested rows (audit-all 79 → 8 once September is closed), then ratchet~~                                                                                                                                                                                    | ~~baseline audit-all output~~                                                              | ~~L~~  |
| ~~27~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~Reword the 25 INFO "verdict leads with still open" leads so the verdict states the outcome first~~                                                                                                                                                                                                   | ~~annotate gate INFO lines~~                                                               | ~~S~~  |
| ~~28~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~Owner call F17 (marker-cell PARTIAL rows: 632 in September): retrofit in a later drain train or close as accept-as-is (question 3)~~                                                                                                                                                                 | ~~sitting pack F17~~                                                                       | ~~S~~  |
| ~~29~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~Record the "routed is not a marker word in the pinned binary" caveat durably (AGENTS.md docs-gates paragraph or a docs-gates pin bump)~~                                                                                                                                                             | ~~`/tmp/resolve/out-B.txt` summary~~                                                       | ~~S~~  |
| ~~30~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~Record the tag-object conflation once (`807ca0c` = tag object of v2.6.0; commit `b162e22`) where future sessions grep for it~~                                                                                                                                                                       | ~~`/tmp/resolve/out-H.txt`~~                                                               | ~~S~~  |
| ~~31~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~Row a home for the 6 NO-HOME ideas the researchers found (voicemail-nudge content-hash guard; `CredentialsFor` / `streamFile` dedup tails; filename-convention doc; capability matrix; read-scripts-before-invoking lesson) — ROADMAP raw ideas or Won't implement~~                                 | ~~`/tmp/resolve/out-{A,C,F,U}.txt`~~                                                       | ~~S~~  |
| ~~32~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~Triage the untracked findings the live-file readers surfaced: CRM client decode consistency (`internal/crm/client.go` still `json.Unmarshal`); the data-model review's rejected map type now in `config.go`; the "three low-severity notes accepted but never itemized" in the 09-19 naming review~~ | ~~`/tmp/digest/full-sept-live-{7,8}.md`~~                                                  | ~~S~~  |
| ~~33~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~Durable binfmt fix (the command sheet §0): confirm a TODO row exists for the owner's host-config decision — none found by grep~~                                                                                                                                                                     | ~~`docs/planning/2026-09-24_19-25_owner-terminal-command-sheet.md` L40~~                   | ~~S~~  |
| ~~34~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~Re-run the battery end-to-end; quote the sha in the posture claim~~                                                                                                                                                                                                                                  | ~~`scripts/docs-gates.sh --check`~~                                                        | ~~S~~  |
| ~~35~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~Regenerate `docs/status/INDEX.md`; remove this report's `fresh:skip` markers as rows are harvested~~                                                                                                                                                                                                 | ~~`python3 scripts/status-index.py`~~                                                      | ~~S~~  |
| ~~36~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~Deliver the final inline Documentation Health Report (Accuracy + Fitness, as-found scoring, visible math, both ratchet deltas)~~                                                                                                                                                                     | ~~health-report-format reference~~                                                         | ~~S~~  |
| ~~37~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~Extend `scripts/status-predrain.sh` with an `--archived` mode (or a watch sibling) so pre-canon archives are measured on schedule, not on request~~                                                                                                                                                  | ~~§e bullet 1~~                                                                            | ~~M~~  |
| ~~38~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~Add the §a-table rule (strike vs ledger marker) to the docs-health skill text~~                                                                                                                                                                                                                      | ~~§e bullet 4~~                                                                            | ~~S~~  |
| ~~39~~ **Superseded — the 11:55 and 21:11 reports of 2026-12-04 re-plan and execute these rows (docs/status/2026-12-04_11-55_docs-health-v11-fan-out-died-on-usage-limit-42-mangled-rows.md).** | ~~Write the reply-size cap + file-based-output rule into my fan-out prompt template~~                                                                                                                                                                                                                  | ~~§d bullet 2~~                                                                            | ~~S~~  |

## g) Questions I cannot answer from the repo

1. **DOMAIN_LANGUAGE.md — ratify or delete?** Open since the 2026-10-14 memo;
   ROADMAP L255 and TODO_LIST L1750 still carry it as an owner call; the 2026-11-19
   naming review uses "RATIFIED" informally but no ruling is recorded. Ratify and I
   run the refresh pass (row 16) against it as the vocabulary home; delete and I
   strike the memo, the ROADMAP row and the AGENTS pointers instead.
2. **May HTML artifacts be archived or banner-annotated?** No HTML file was ever
   moved under `archived/` here, and the annotate gates cannot see HTML. Rows 22–23
   are ready either way: seven superseded HTML reviews/research docs without a
   banner, three executed HTML plans among the live planning docs.
3. **Owner call F17 — the pre-canon marker-cell rows** (`| ~~ ~~ | … |`, 632 in
   September): retrofit them to fully-struck rows in a later drain train, or close
   F17 as "accept as-is (closed history)" as the sitting pack recommends? The
   answer decides whether `check-rows --strict` can ever pass on those 60 files.

_After this report: waiting for instructions. The 39 annotators keep running until
they finish or are stopped; nothing else was started._
