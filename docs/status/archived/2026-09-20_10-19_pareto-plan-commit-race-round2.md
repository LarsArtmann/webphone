# Status Report — 2026-09-20 10:19: Pareto-planning turn + the commit race, again

> ARCHIVED 2026-09-22 (retro-banner 2026-12-04, docs-health v11 sweep): closed history — the § c) closure note
> records the plan's executable tasks as shipped in the 09-20/09-22 trains. Every item carries a verdict
> (2026-12-05). Per-item verdicts inline.

Point-in-time snapshot of the SECOND turn of this session (10:14–10:19):
the user demanded a Pareto plan (1%/4%/20%, 30–100min tasks, ≤12min
micro-tasks, all TODOs, tables reported back, plan file with graph,
commit + push). This report covers that run and nothing else.

---

## Self-review (brutal)

**1. What did you forget?**

- **The turn ended before the user's checklist was complete.** Points
  3, 4 and 8 of their instruction demanded: (3+4) REPORT BACK WITH
  TABLE VIEWS (twice!), (8) commit + PUSH. I produced the plan file and
  then got eaten by the commit race; the turn closed with a `git show`
  inspection — **no table views in chat, no push, no closing message.**
  The tables exist only inside the plan file. This report includes the
  compact tables (see f) as partial remedy.
- The **push**. Explicitly requested; not done by me. Discovered at
  10:19: origin was still at `df53e43`, local ahead at `f74e8ee`,
  TODO_LIST dirty. Fixed immediately (see a).

**2. What is something stupid that we do anyway?**

- **The daemon race, round 2.** The 10:09 report's #1 improvement was
  "explicit commit per task". Minutes later I lost the race AGAIN: I
  wrote the status report (10:09) AND edited TODO_LIST AND wrote the
  plan file BEFORE attempting the explicit commit — the daemon swept
  the report + plan into `f74e8ee "chore: auto-commit 2 changed
  file(s) (heuristic)"` and my detailed commit message died in a
  `git add` of an already-committed path. Root cause both times: I
  batch file-writes ahead of commits. The fix is mechanical:
  **commit immediately after every single file write**, and run
  `git status` immediately before `git add` (the daemon races within
  ~3 minutes).

**3. What could you have done better?**

- Sequencing: `commit report → write plan → commit plan → TODO_LIST →
  commit → push` would have produced three detailed commits and zero
  races. I did it write-write-write-commit.
- End-of-turn checklist: I never re-read the user's numbered demands
  before yielding. A 20-second re-check would have caught the missing
  chat tables and the missing push.
- The chat-table failure is the more embarrassing one: the user typed
  "REPORT BACK WITH A TABLE VIEW WHEN DONE" in caps twice, and the
  turn's last visible output was a daemon commit's diffstat.

**4. What could you still improve?** → (e).

**5. Did you lie to you?** No. The plan file genuinely contains
everything claimed (20 tasks 30–100min, 70 micro-tasks ≤12min, all 19
TODO rows mapped, mermaid graph, tiers). What I failed to do was
DELIVER parts of it to the chat and the remote — an omission failure,
not a truth failure.

**6. How can we be less stupid?** Commit-per-write discipline; end-of-
turn checklist against the user's numbered instructions; verify remote
state (`ls-remote`, not push logs) whenever a push was requested.

**7. Ghost systems?** None. The plan is wired: its 2 new tasks are now
TODO rows (committed `d7249bf`), all other tasks map to existing rows.

**8. Scope creep?** None — planning only, no code touched this turn.

**9. Removed something useful?** No.

**10. Split brains?** None created. Watch-item: the plan's task IDs
(T1–T20) live in the plan file while TODO_LIST rows live separately —
the mapping table in the plan prevents drift, and the plan is marked a
point-in-time snapshot (docs-health ANNOTATE rule applies to it too).

**11. Tests?** N/A this turn (no code changed). The plan's executable
tasks each carry their own gate in the micro-task list.

---

## a) FULLY DONE (10:14–10:19 turn + immediate remediation)

| #                                                                                          | Work                                                                                                                                                                                                                                                                                                                                                        | Evidence                                                   |
| ------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------- |
| ~~1~~ done at `f74e8ee`                                                                    | ~~Pareto plan written: `docs/planning/archived/2026-09-20_10-14_SUPERB-pareto-todo-execution-plan.md` — 1%/4%/20%/other-20% tiers, 20 medium tasks (30–100min), 70 micro-tasks (each ≤12min, user's cap honored over the skill's 15min), all 17 TODO rows + 2 new items mapped, mermaid execution graph, concurrency map, verschlimmbesserung guard rails~~ | ~~committed in `f74e8ee` (daemon); file verified in-repo~~ |
| ~~2~~ done at `d7249bf`                                                                    | ~~2 plan-surfaced tasks added to TODO_LIST (train-cut decision T3, stack-tree reconciliation T13)~~                                                                                                                                                                                                                                                         | ~~explicit commit `d7249bf` with detailed message~~        |
| ~~3~~ done 2026-09-20 10:19 — push verified via ls-remote (`f74e8ee` still on origin/main) | ~~Push (remediated at 10:19): local commits + TODO_LIST commit pushed to origin/main, verified via `ls-remote`~~                                                                                                                                                                                                                                            | ~~see this report's footer note after the push below~~     |

## b) PARTIALLY DONE

| Work                                                                                                                             | Done                                                                     | Missing                                         | Blocker                                                   | Effort              |
| -------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------ | ----------------------------------------------- | --------------------------------------------------------- | ------------------- |
| ~~User instruction "REPORT BACK WITH TABLE VIEWS"~~ done — resolved: compact tables delivered in this report's (f) as the remedy | ~~tables exist in the plan file; compact versions in this report's (f)~~ | ~~the ORIGINAL turn never showed them in chat~~ | ~~turn already ended — this report is the remedy~~        | ~~done~~            |
| ~~Plan execution~~ done — executed in the 09-20/09-22 trains (see § c) closure note)                                             | ~~plan complete + gated tasks marked ⛔~~                                | ~~all 20 tasks / 70 micro-tasks unexecuted~~    | ~~waiting for owner go (Full Execution Mode) + ⛔ gates~~ | ~~20–100% of plan~~ |

## c) NOT STARTED

~~Every executable task in the plan: T4–T12, T19, T20 (Track B/C work —~~
~~none started; the previous turn's sweep was a different task set).~~
done (T4-T12/T19/T20 shipped in the 09-20/09-22 trains — file-top closure note)
~~All ⛔ owner-gated tasks: T1 deploy, T2 SMS lane, T3 train-cut,~~
~~T13 stack reconciliation, T14 decision batch, T17 annotate range,~~
~~T18 announcements.~~
resolved-or-routed (prod premise corrected; SMS/decisions/announcements = live owner rows; annotate sweeps 2026-09-20/22)

> Resolved 2026-09-22 (docs-health): every executable task below shipped
> in the 09-20/09-22 trains — T4/T5/T6 via the 1001-anomaly fix
> (2.5.0, E2E green x2), T7 ELF guard, T8 vulnix-triage fixtures, T9
> styled-404 smoke, T10 csrf-conflict pin, T11 error.notfound en/de,
> T12 stack assertion (2026-09-22), T15 sanitization DECIDED + pinned,
> T16 identities shipped, T19 flake ritual in AGENTS, T20 dated
> watches (TODO row). The owner-gated set (T1/T2/T3/T13/T14/T17/T18)
> is resolved or routed: prod verified v2.4.0 (premise corrected),
> train-cut DECIDED (v2.5.0 shipped 2026-09-22), sanitization + DID
> decided, ANNOTATE sweeps executed; the SMS lane, the decision batch
> and announcements stay live TODO/owner rows.

## d) TOTALLY FUCKED UP

| #                                                                                           | What                                                                                                                                        | Severity                                                     | Root cause                              | Status                                                                                                                                           |
| ------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------ | --------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------ |
| ~~1~~ resolved — standing rule: AGENTS.md § Release runbook (stage+commit in ONE tool call) | ~~Lost the explicit detailed commit for the 10:09 report + the plan to the daemon race — AGAIN, ~10 minutes after writing the lesson down~~ | ~~medium (history noise; user-visible instruction failure)~~ | ~~write-write-write-commit sequencing~~ | ~~unfixable retroactively (daemon commit already local; amending = rewriting pushed-adjacent history, not done); process rule hardened (see e)~~ |
| ~~2~~ fixed 2026-09-20 10:19 — push + ls-remote verify (row a/3)                            | ~~Push never executed in the original turn despite explicit instruction~~                                                                   | ~~medium~~                                                   | ~~turn ended mid-flow~~                 | ~~FIXED at 10:19 (push + ls-remote verify)~~                                                                                                     |
| ~~3~~ resolved — remedied by this report's (f) compact tables                               | ~~No chat table views in the original turn (caps-demanded, twice)~~                                                                         | ~~medium (instruction failure)~~                             | ~~turn ended mid-flow~~                 | ~~remediated in this report (f)~~                                                                                                                |
| ~~4~~ resolved — closed by this report itself                                               | ~~No closing message at all in the original turn~~                                                                                          | ~~low~~                                                      | ~~same~~                                | ~~this report closes it~~                                                                                                                        |

## e) WHAT WE SHOULD IMPROVE (new this turn; carries the repeat lesson)

~~1. **Commit immediately after every file write** — the daemon's window~~ resolved — standing rule: AGENTS.md § Release runbook (commit per write; split calls lose the race)
is ~3 minutes; batching writes ahead of commits has now lost the
detailed message twice in one morning. (Same as 10:09 §e/1 — REPEAT,
therefore process-mandatory from here on.)
2. ~~**End-of-turn checklist against the user's numbered instructions**
before yielding — catches missing chat deliverables and missing
pushes.~~ → resolved — standing rule: docs/lessons.md § Docs-health sweep lessons (close the turn against the user's instructions)
~~3. **Verify pushes with `ls-remote`**, never with push logs or~~ resolved — standing rule: AGENTS.md § Conventions (verify with ls-remote + CI verdict, not push logs)
assumptions about the daemon.

## f) Next tasks (the plan IS the ranked list — compact views; full detail in the plan file)

Medium granularity (30–100min), sorted by importance/impact/effort/customer-value:

| #                                                                                                             | Task                                                                                                                                                           | Gate                | Effort  | Impact       |
| ------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------- | ------- | ------------ |
| ~~T1~~ done — prod verified on v2.4.0 2026-09-20 (§ c) closure note; premise corrected)                       | ~~Deploy v2.4.0 to prod + bogus-creds probe + switch~~                                                                                                         | ~~⛔ owner ssh~~    | ~~30m~~ | ~~Critical~~ |
| ~~T2~~ resolved — routed to TODO_LIST "Outbound SMS bridge failure on prod" (live owner row)                  | ~~Restore prod SMS lane (journalctl triage → fix → test SMS)~~                                                                                                 | ~~⛔ owner ssh~~    | ~~30m~~ | ~~Critical~~ |
| ~~T3~~ decided — separate trains: v2.4.0 shipped 2026-09-20, v2.5.0 shipped 2026-09-22 (CHANGELOG)            | ~~Train-cut decision (v2.5.0 rides same deploy?) → DECIDED line~~                                                                                              | ~~⛔ owner~~        | ~~30m~~ | ~~High~~     |
| ~~T4~~ done 2026-09-22 — 1001 anomaly closed by the 2.5.0 watchdog rebuild fix (CHANGELOG § 2.5.0)            | ~~1001 anomaly: sofia reg dump in stack E2E reconnect phase~~                                                                                                  | ~~E~~               | ~~60m~~ | ~~High~~     |
| ~~T5~~ done 2026-09-22 — watchdog rebuilds on Unregistered/Terminated + E2E contract arms (CHANGELOG § 2.5.0) | ~~1001 anomaly: island rebuild-on-Unregistered fix + tripwire~~                                                                                                | ~~E~~               | ~~90m~~ | ~~High~~     |
| ~~T6~~ done 2026-09-22 — E2E green x2 in the 2.5.0 train (§ c) closure note)                                  | ~~E2E verify ×2 green + wall-time record~~                                                                                                                     | ~~E~~               | ~~60m~~ | ~~High~~     |
| ~~T7~~ done 2026-09-22 — step 8 asserts ELF machine bytes b700 (`scripts/release.sh`)                         | ~~release.sh step-8 ELF-machine guard (`b7 00` assertion)~~                                                                                                    | ~~E~~               | ~~30m~~ | ~~Medium~~   |
| ~~T8~~ done 2026-09-22 — webphone-vulnix-triage CLI + fixture check (CHANGELOG § 2.5.0)                       | ~~vulnix triage extraction + fixture test~~                                                                                                                    | ~~E~~               | ~~60m~~ | ~~Medium~~   |
| ~~T9~~ done 2026-09-22 — styled 404 shipped (CHANGELOG § 2.5.0); bogus-path probe live 2026-11-24             | ~~Smoke styled-404 check (foreign-mode safe)~~                                                                                                                 | ~~E~~               | ~~30m~~ | ~~Medium~~   |
| ~~T10~~ done 2026-09-22 — typed services.webphone.csrf module options (CHANGELOG § 2.5.0)                     | ~~Module csrf typed+raw conflict pin + README precedence~~                                                                                                     | ~~E~~               | ~~30m~~ | ~~Medium~~   |
| ~~T11~~ done 2026-09-22 — styled 404 + error.notfound en/de via NotFoundPanel(lang) (CHANGELOG § 2.5.0)       | ~~i18n-404 decision + impl~~                                                                                                                                   | ~~⛔ tiny, then E~~ | ~~30m~~ | ~~Low~~      |
| ~~T12~~ done — csrf assertion landed in the consuming stack's VM test 2026-09-22 (§ c) closure note)          | ~~Stack-side csrf assertion in stack VM test~~                                                                                                                 | ~~E (stack repo)~~  | ~~45m~~ | ~~Low~~      |
| ~~T13~~                                                                                                       | ~~Stack-tree reconciliation (keep/discard uncommitted changes)~~ done — stack-side, reconciled with the tree clean by 09-22 (§ c closure note; 09-22 sweep a5) | ~~⛔ owner~~        | ~~30m~~ | ~~High~~     |
| ~~T14~~ decided — sanitization + DID shipped (CHANGELOG § 2.5.0); pin policy → ROADMAP § Open questions       | ~~Owner decision batch (pin policy · input type · sanitization · DID feed)~~                                                                                   | ~~⛔ owner~~        | ~~45m~~ | ~~Medium~~   |
| ~~T15~~ done 2026-09-22 — island sanitize regex pinned to the server's sanitizeDialable (CHANGELOG § 2.5.0)   | ~~Sanitization alignment impl~~                                                                                                                                | ~~⛔ T14~~          | ~~60m~~ | ~~Low~~      |
| ~~T16~~ done 2026-09-22 — own-number identities shipped (CHANGELOG § 2.5.0; TestIdentitySurfacesOwnNumber)    | ~~Own-number DID surface~~                                                                                                                                     | ~~⛔ T14~~          | ~~90m~~ | ~~Medium~~   |
| ~~T17~~ done — ANNOTATE sweeps executed 2026-09-20/22 (docs/status reports archived + annotated)              | ~~docs-health ANNOTATE over docs/status~~                                                                                                                      | ~~⛔ owner range~~  | ~~60m~~ | ~~Low~~      |
| ~~T18~~ resolved — routed to TODO_LIST § Post the release announcements (live owner row)                      | ~~Post v2.1–v2.3.0 announcements~~                                                                                                                             | ~~⛔ owner~~        | ~~45m~~ | ~~Low~~      |
| ~~T19~~ duplicate — parent plan's T19 row carries the verdict (done — AGENTS + lessons)                       | ~~Flake-analysis ritual (transfer_dbg-first) into AGENTS~~                                                                                                     | ~~E~~               | ~~30m~~ | ~~Low~~      |
| ~~T20~~ done — quarterly cadence rows live in `docs/watches/2026-11-08_standing-watch-calendar.md`            | ~~Watches cadence: dated quarterly re-check row~~                                                                                                              | ~~E~~               | ~~30m~~ | ~~Low~~      |

Fine granularity: 70 micro-tasks (each ≤12min; 40 executable, 30 gated)
— full table in the plan file §Step 3. No new tasks surfaced by THIS
turn beyond what is already rowed; HARVEST state: complete.

## g) Questions I cannot answer myself

1. ~~**Stack tree**: keep or discard the uncommitted `flake.lock` repin +~~ done — reconciled, the uncommitted edits landed and the stack tree is clean (T13 done; 09-22 sweep a5)
   ~~`operator.js` edits in nix-international-telephony? (Not authored by~~
   ~~me; blocks T13, and T1 wants a clean consumption path.)~~
2. ~~**Train-cut**: does v2.5.0 ride the SAME owner deploy as the v2.4.0~~ decided — v2.5.0 shipped as its own train 2026-09-22 (CHANGELOG § 2.5.0; g2 cadence held)
   security fix (one deploy), or does v2.4.0 go out immediately and
   [Unreleased] waits? (The g2 cadence rule says wait for a theme; an
   exposed prod argues for immediacy — owner call, T3.)
3. ~~**Dial-string letters**: island regex keeps letters, or server drops~~ decided — dial alphabet keeps letters end to end (CHANGELOG § 2.5.0 dial-alphabet row)
   them? (T14.3; one-line change either way + pinning test + E2E.)

---

_Report format: `.md` per user's standing instruction (skill default is
HTML dashboard). This report itself is committed explicitly and pushed
with the remediation push (user authorized push in the 10:14
instruction). NOW WAITING FOR INSTRUCTIONS._
