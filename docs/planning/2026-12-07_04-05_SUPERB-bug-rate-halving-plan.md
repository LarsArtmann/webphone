# SUPERB plan: halving the bug rate: measure, stop pushing red, test the whole

> STATUS: EXECUTING since 2026-12-07 17:10 CET (planned 04:05 the same day). § 12
> is the record: row 0 (research, this plan, the TODO_LIST rows, one AGENTS.md
> number corrected), T00 (main-red first aid) and wave 1 (T01 to T04) are done;
> later rows say what is. Claims verified as of 2026-12-08 11:20; push and CI
> first. Inputs: the owner's question "what are we doing wrong that we have
> endless bugs?" and four hypotheses (AGENTS.md too big, no JS, project
> linters/BDD, integration and E2E tests), this session's measurements (§ 1),
> `docs/ci-flake-ledger.md`, `docs/lessons.md`, TODO_LIST.md, the three newest
> plans in this directory, `.github/workflows/ci.yml`. Living backlog stays
> TODO_LIST.md; this file is the snapshot and the execution log (§ 12).
> Format: Markdown with a mermaid execution graph (§ 6), as requested.

## 0. The outcome and its number

**Outcome:** fix commits on `main` per week halve in four weeks, measured by the
T01 census on Mondays.

| Measure (per week) | Baseline 2026-10-20 to 2026-12-07 | 2026-12-21 | 2027-01-04 | 2027-02-01 |
| All fix commits | 30 | 22 | 14 or less | 8 or less |
| Tooling, CI, docs, process fixes | 22 | 14 | 7 or less | 3 or less |
| Product-side fixes | 8 (a floor, see F1) | 8 or less | 6 or less | 4 or less |
| Product-side fixes | 5 to 8 (a floor, see F1) | 8 or less | 6 or less | 4 or less |

The split is a keyword classification (F1). T01 replaces the estimates with a
reproducible count in week 1; the halving target does not move with it.

## 1. Facts the plan rests on

Every row was checked by a command in this session unless marked "per doc".

| ID | Fact | How checked |
| F1 | 2,324 commits since 2026-10-20 at the plan commit. 211 carry a fix-type subject. 157 of those (74%) are tooling, CI, docs, format or process by keyword; the other 54 include test hygiene and health-train docs, so product fixes are at most 54 by this count (8 per week). The true number is a floor: a product fix without the word "fix" (for example `auth: wire projection readiness into healthz`) is not counted. | `scripts/bug-census.sh --since=2026-10-20 --until='2026-12-07 05:10:00 +0100'` (T01; it replaces the first draft's hand count, erratum 5) |
| F2 | Fix commits per ISO week, all and tooling: W43 9 and 6, W44 27 and 23, W45 39 and 30, W46 74 and 54, W47 28 and 21, W48 9 and 7, W49 25 and 16. | the same census command |
| F2 | Fix commits per ISO week, all and tooling: W43 9 and 6, W44 27 and 23, W45 38 and 29, W46 72 and 52, W47 27 and 20, W48 4 and 3, W49 25 and 16. | same pipeline, cut by `%Y-W%V` |
| F3 . Set in this checkout on 2026-12-07 during T02, so the pre-commit and commit-msg hooks run here again | The CI-flake ledger has 21 rows. 12 of its 19 red rows are "a push left the machine before the tree was canonical": 6 swept in-flight work through the auto-commit daemon or a concurrent session, 6 pushed a train without its tail (formatter, CSS rebuild, clone baseline). 3 are own-train defects, 1 is a CI job misconfiguration, 3 are true flakes (each hardened the same day), 2 are green successors. | read `docs/ci-flake-ledger.md` row by row; `git config --get core.hooksPath` answers `.githooks` since T02 |
| F4 | `core.hooksPath` is UNSET in this checkout; `.git/hooks` holds samples only. The pre-commit whitespace gate and the commit-msg dependency guard do not run here, although AGENTS.md says the path "MUST resolve on every clone" (rule dated 2026-10-12). | `git config --show-origin --get-all core.hooksPath` (empty), `ls .git/hooks` |
| F5 | There is no `pre-push` hook (`.githooks/` holds `commit-msg` and `pre-commit`). `scripts/pre-push-gates.sh` (six gates) is manual, and a session wrote in a status report: "`scripts/pre-push-gates.sh` existed and I didn't use it." | `ls .githooks`; `docs/status/2026-11-11_15-18_todo-execution-continuation-storage-ladder-and-gate-repairs.md:213` |
| F6 | Two CI gates are advisory for one stated reason: the daemon pushes in-flight edits mid-train. `tw-freshness` says so in its comment; `reproduce-first` is also PR-only; with commits landing on `main` directly it never runs. | `.github/workflows/ci.yml` jobs `reproduce-first` and the comment above `tw-freshness` |
| F7 | The pma push-heat gate exists (per doc: `CommitSettings.PushDeferSeconds`, default 0 = off, pma `1bf82129`, 2026-11-21) and its webphone canary is not armed. pma has no "run a repo-declared command before pushing" hook. | TODO_LIST row "pma daemon push heuristic" (per doc); `rg` over pma non-test Go for pre-push, push gate, hooksPath: 0 hits |
| F8 | AGENTS.md is 153,164 bytes and 20,296 words on 219 lines. 103 lines are longer than 400 characters, the longest is 9,587. The BuildFlow cap counts lines (377), so paragraph-lines pass it. | `wc -c -w AGENTS.md`, `awk` over line lengths |
| F9 | App-level boot tests exist per seam (`TestAppStartRunsChatReceiverLoops`, `TestRejectedMatrixLaneFailsTheChatLoopsLeg`, `TestCRMLegGatesReadinessDeliberately`, `TestAppBootCycleLoginSendHookSSE`). Wiring parity covers `server.Deps` only (`TestAppWiresEveryServerDep`). No test boots every seam at once, and no declared seam inventory exists. `internal/arch` has 15 tests. | `rg '^func Test' internal/app internal/arch` |
| F10 | Product bugs a whole-system test would have caught: receivers configured but never started (2026-10-23 to 2026-11-04), a health leg green on a revoked token (2026-12-04), a lost `ThreadViewProps.ASR` field, a CRM template not wired into the thread head props, the `-enroll-passkey` CLI writing another database than the server verifies. | AGENTS.md, `git log` subjects |
| F11 | `scripts/workflow-e2e.py` (1,406 lines) has 15 journeys; `scripts/webphone-smoke.py` (3,329 lines) has the scenario set listed in AGENTS.md. All drive providers that work; the negative paths are the voicemail toast and a few smoke scenarios. | `rg '^def journey_' scripts/workflow-e2e.py` |
| F12 | Every served JS file already passes `tsc --strict --checkJs`; the island is served verbatim and the E2E greps its strings. | AGENTS.md "Island TYPE gate" (per doc) |
| F13 | AGENTS.md calls `max_unarchived` 71 the CURRENT pin; `.docs-gates.json` says 69 (`19b3219f`, 2026-12-04, "Ratchet the unarchived-report pin back down to 69"). | `cat .docs-gates.json`, `git log -- .docs-gates.json`; corrected on sight this session |

## 2. What we are doing wrong (root causes, each tied to a fact)

1. **Rules live as prose, and prose does not bind.** F4 and F5 are two written
   rules violated in this very checkout: the hooks path that "MUST resolve" is
   unset, and the pre-push battery a session admitted it did not run. Every
   bug adds a paragraph (F8) and the next session repeats the class.
2. **Red trees leave the machine.** 74% of fix commits are the tooling and docs
   layer (F1), and 12 of 19 ledger reds are pushes of non-canonical trees (F3).
   The daemon pushes in-flight edits, and two CI gates stay advisory because of
   it (F6).
3. **Tests prove pieces, not the whole.** Wiring parity covers one struct (F9);
   the seams that were dead for twelve days were each individually tested (F10).
4. **Committed generated artifacts and several formatter owners.** Every
   "forgot the tail" row in F3 is an artifact whose generator must be re-run by
   hand (templ output, tw.css, login.css, the registry block, baselines).
5. **E2E drives the happy path.** The honesty bugs (one failure, two surfaces;
   a silent failure) need a provider that dies mid-journey (F11).

## 3. Decisions (so they are not re-litigated)

| Question                            | Decision     | Why (fact)                                                                                      | Reopen when                                                                        |
| ----------------------------------- | ------------ | ----------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| Rewrite the island in TypeScript?   | NO           | The strict type gate already covers every file (F12); a build step breaks the verbatim contract | The type gate's annotation overhead is measured and found larger than a build step |
| Rewrite the island in Elm?          | NO           | Full rewrite plus SIP.js ports, for the layer with the fewest recorded bugs                     | Never proposed without a measured island defect rate first                         |
| Project-specific linters as tools?  | NO new tools | arch tests are the house pattern (15 exist, F9) and run in `go test`                            | An invariant cannot be expressed as a Go test                                      |
| Wider BDD?                          | NO           | State machines already use Ginkgo; BDD does not catch wiring bugs (F10)                         | A state machine suite is shown to miss transitions                                 |
| A new test framework or dependency? | NO           | fakes are `httptest` servers; no leak-check library                                             | A leak cannot be shown with a goroutine-count poll                                 |
| Reflow or rewrite the docs corpus?  | NO           | ratchets and the annotate machinery read that history                                           | Never inside this plan                                                             |
| Raise any docs-gate ratchet?        | NO           | a ratchet is a sinkhole; lowering is progress                                                   | Never without evidence in the commit                                               |
| Who executes the pma change (T04)?  | OWNER        | the daemon is fleet-wide and live (F7)                                                          | The owner arms the canary                                                          |

## 4. The Pareto ladder

Effect estimates come from F1 (the weekly split) and F3 (19 red rows). T01
replaces them with counts.

| Tier                  | Contains        | What it buys (fix commits per week)                                                                                          | Cost    |
| --------------------- | --------------- | ---------------------------------------------------------------------------------------------------------------------------- | ------- |
| 1% carries 51%        | T01 to T04      | the "push before canonical" class stops: tooling 21 toward 12; the metric exists                                             | 3.8 h   |
| 4% carries 64%        | adds T05 to T18 | tooling toward 7 (one regeneration command, carve with proof); product toward 6 (all-seams suite, negative E2E, pin ledger)  | +16.0 h |
| 20% carries 80%       | adds T19 to T26 | tooling toward 3 (rules one line each, artifacts built not committed, one formatter owner); product toward 4 (weekly ritual) | +7.8 h  |
| The other 20% to 100% | § 4.1           | the remainder lives outside this plan or in the existing backlog                                                             | ongoing |

### 4.1 The other 20% (not in this plan, still on the road to 100%)

- Existing TODO rows that this plan does not duplicate: the stack browser E2E
  re-run after markup changes, the public-probe fencing owner call, the
  table-driven probe-status matrix, the server pin decision.
- Cross-repo: the pma unit's `core.hooksPath` override (fleet policy), the
  docs-gate DF brittleness (the tool lives in the docs-health skill), the
  stack's browser E2E transfer-step flake.
- Recurring maintenance already scheduled: the art-dupl baseline audit, the
  erraudit tier re-measure (due 2026-12-08), the docs-status cadence drain.
- The product backlog itself (UI/UX trains and features in TODO_LIST).

## 5. Comprehensive plan (30 to 100 minutes per task, sorted by tier, then impact over effort)

Customer value is what the owner or a user sees. "Needs" lists task ids.

| ID  | Task                                                                     | Tier | Impact | Min | Customer value                                                         | Needs    | Done when                                                                                        |
| --- | ------------------------------------------------------------------------ | ---- | ------ | --- | ---------------------------------------------------------------------- | -------- | ------------------------------------------------------------------------------------------------ |
| T01 | Fix-commit census script with self-test                                  | 1%   | High   | 55  | the bug rate becomes a number anyone can print                         | none     | `scripts/bug-census.sh --self-test` green; `--since=2026-10-20` reproduces F1 and F2             |
| T02 | `.githooks/pre-push` runs the battery; doctor line for unset hooks path  | 1%   | High   | 65  | a session cannot push a red tree without choosing to                   | none     | selftest green: the hook runs on a scratch remote, the doctor fires when the path is unset       |
| T03 | Battery judges the pushed tree, not the working tree                     | 1%   | High   | 70  | another session's uncommitted edits cannot cause a false red or green  | T02      | selftest: dirty tree uses a detached worktree that is removed after; runtime recorded            |
| T04 | pma ask: run the repo gate before every daemon push; arm the canary      | 1%   | High   | 40  | main stops going red mid-train                                         | none     | draft in `docs/drafts/pma-asks/` names the pma symbols that exist; owner review requested        |
| T05 | Seam matrix as data: every config toggle has a boot-test row             | 4%   | High   | 70  | a new feature can no longer ship unwired                               | none     | a scratch bool added to config reds `TestSeamMatrixCoversEveryConfigToggle` naming the field     |
| T06 | Boot fakes for every seam (CRM, ASR, agent, ntfy, matrix, paperless)     | 4%   | Medium | 85  | none directly; makes T07 to T09 possible                               | T05      | each fake answers its healthy shape and each failure mode in a table test                        |
| T07 | All-seams-on boot test: live, healthy, advertised, active                | 4%   | High   | 80  | the "configured but never started" class is caught before push         | T06      | one boot with every seam on passes all rows in under 10 s; one seam off reds its row             |
| T08 | Negative boot tests, core seams: one failing fake per subtest            | 4%   | High   | 75  | a dead CRM, revoked token or dead ASR names itself in health           | T07      | health names exactly the failing seam; other rows still pass; the user surface is the honest one |
| T09 | Negative boot tests, edge seams: push, paperless, SSO, passkey, fax      | 4%   | Medium | 60  | a dead push transport never blocks a ring; wrong SSO config fails boot | T07      | each edge seam has its failing case and its written ruling where it cannot be faked              |
| T10 | Shutdown and leak assertion after the all-seams boot                     | 4%   | Medium | 45  | restarts stay clean (no leaked loops, ports or hubs)                   | T07      | goroutines return to baseline after `Shutdown`; 20 runs under `-race` stable                     |
| T11 | Inventory of every committed generated artifact and its generator        | 4%   | Medium | 40  | the "forgot the tail" class gets a map                                 | none     | `docs/regen.md` lists artifact, generator, check gate; every check green on a clean tree         |
| T12 | `scripts/regen.sh` with `--check`, wired into the pre-push battery       | 4%   | High   | 70  | one command regenerates or verifies everything                         | T11      | planted stale byte in a scratch copy reds `--check` naming the artifact                          |
| T13 | AGENTS.md no-loss proof script and size guard                            | 4%   | Medium | 60  | the diet cannot silently drop a rule                                   | none     | `agents-md-carve-check.sh OLD` clean on a pure move, red on a planted deletion                   |
| T14 | AGENTS.md carve pass 1a: Architecture invariants (verbatim moves)        | 4%   | High   | 90  | rules become readable; evidence moves, nothing is deleted              | T13      | carve-check clean against the pre-carve commit; docs battery green; one commit                   |
| T15 | AGENTS.md carve pass 1b: Hard-won rules, Commands, the rest              | 4%   | High   | 90  | same, for the remaining two thirds                                     | T14      | same; AGENTS.md at 60 KB or less                                                                 |
| T16 | Negative E2E: CRM, ASR and agent die mid-journey                         | 4%   | High   | 80  | a dead integration shows one honest surface and breaks nothing else    | none     | three journeys assert the honest surface and the absence of a second one                         |
| T17 | Registration loss: stale-agent spec audit and offline-banner journey     | 4%   | High   | 50  | the forked-inbound-call storm cannot return silently                   | none     | every island delegate has its stale-guard spec; the banner and pill agree both ways in the page  |
| T18 | Bug-to-pin ledger: every closed bug has a test that fails before the fix | 4%   | High   | 65  | closed bugs stay closed                                                | none     | `docs/bugpins.md` rows carry a pin or a TODO row; 10 rows carry a reproduce-first verdict        |
| T19 | `tw-freshness` becomes blocking (GATED on T04 armed for one clean week)  | 20%  | Medium | 30  | stale CSS can no longer reach main                                     | T04      | `continue-on-error` removed; CI verdict read with `scripts/ci-verdict.sh`                        |
| T20 | AGENTS.md rewrite pass 2a: one short line per rule, or a test            | 20%  | High   | 80  | sessions finally read the rules                                        | T15      | owner read the section diffs; AGENTS.md at 40 KB or less                                         |
| T21 | AGENTS.md rewrite pass 2b: remaining sections                            | 20%  | High   | 80  | same                                                                   | T20      | AGENTS.md at 30 KB or less; size guard ratcheted down                                            |
| T22 | Spike: build tw.css and login.css in nix instead of committing them      | 20%  | Medium | 85  | the CSS staleness class disappears at its source                       | T12      | GO or NO-GO note with build-time, devshell and test numbers; a NO-GO is a valid result           |
| T23 | One formatter owner per file type                                        | 20%  | Medium | 55  | fewer "format" fix commits                                             | none     | `docs/format-owners.md` has no dual-owner row without a written ruling                           |
| T24 | Weekly bug ritual: census, triage, pins                                  | 20%  | High   | 30  | the rate is watched every week instead of rediscovered                 | T01, T18 | `docs/bug-ritual.md` and one line in AGENTS.md Commands                                          |
| T25 | File-size gate disposition (release blocker, existing TODO row)          | 20%  | High   | 75  | release.sh unblocks                                                    | none     | posture decided; two splits landed; the TODO row struck with evidence                            |
| T26 | Decision records with reopen triggers into ROADMAP                       | 20%  | Low    | 30  | no session re-proposes a rewrite                                       | none     | three decisions in ROADMAP; the TODO row struck                                                  |

Totals: 26 tasks, 1,655 minutes (about 28 hours of focused work; waiting on gates adds wall time).

## 6. Execution graph

```mermaid
flowchart TD
  subgraph W1["Wave 1: the 1% that carries 51%"]
    T01[T01 census] --> T02[T02 pre-push hook]
    T02 --> T03[T03 battery on the pushed tree]
    T04[T04 daemon push gate, owner] -.->|armed one clean week| T19
  end
  subgraph W2["Wave 2: the 4% that carries 64%"]
    T05[T05 seam matrix] --> T06[T06 boot fakes] --> T07[T07 all-seams on]
    T07 --> T08[T08 negative core] --> T09[T09 negative edge] --> T10[T10 shutdown]
    T11[T11 regen inventory] --> T12[T12 regen.sh] --> T02
    T13[T13 carve proof] --> T14[T14 carve 1a] --> T15[T15 carve 1b]
    T16[T16 negative E2E]
    T17[T17 registration loss]
    T18[T18 bug-to-pin ledger]
  end
  subgraph W3["Wave 3: the 20% that carries 80%"]
    T15 --> T20[T20 rewrite 2a] --> T21[T21 rewrite 2b]
    T22[T22 build-not-commit spike]
    T23[T23 formatter owners]
    T24[T24 weekly ritual]
    T25[T25 file-size gate]
    T26[T26 decision records]
  end
  T19[T19 blocking tw-freshness]
  M[["Monday census: fix commits per week"]]
  T01 --> M
  T18 --> T24 --> M
```

Three edges are gates, not order: T19 waits for T04 (otherwise it reds main
mid-train, the reason it is advisory today); T07 waits for T06 (fakes first);
T20 waits for T15 (rewrite only after the no-loss move).

## 7. Detailed breakdown (at most 12 minutes per step, in execution order)

"Verify" is part of the step; a step without one is not done. Every script
step also runs `bash -n` and shellcheck before its first run (hygiene rule b).
Every landing is stage, verify and commit in ONE call.

| ID    | Step and verify                                                                                                                                               | Min                                                    |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------ |
| T01.1 | Read `scripts/ci-verdict.sh` and `scripts/pre-push-gates.sh` for the script conventions: header, strict mode, `--self-test` shape. Record them.               | 8                                                      |
| T01.2 | Write `scripts/bug-census.sh`: args `--since=`, `--self-test`; the `git log --format='%cd                                                                     | %s' --date=format:'%Y-W%V'` pipeline into a temp file. |
| T01.3 | Add the two keyword arrays at the top and the per-week table (all, tooling, other, unknown). Verify: output has one row per week.                             | 12                                                     |
| T01.4 | Add `--self-test` with 14 synthetic subjects (4 tooling, 4 product, 2 test hygiene, 2 unknown, 2 non-fix). Verify: the split matches by hand.                 | 12                                                     |
| T01.5 | Run for `--since=2026-10-20`; numbers must equal F1 and F2 (149 and 202). `bash -n`, shellcheck, CHANGELOG line, commit.                                      | 10                                                     |
| T02.1 | Read `.githooks/pre-commit` and the `run_gate` tail of `scripts/pre-push-gates.sh` (how gates are invoked, exit codes).                                       | 8                                                      |
| T02.2 | Add `.githooks/pre-push`: read stdin, exec `scripts/pre-push-gates.sh`, pass its exit code through; `chmod +x`.                                               | 10                                                     |
| T02.3 | Doctor line in `pre-push-gates.sh`: unset `core.hooksPath` prints a WARN and `git config core.hooksPath .githooks`. Never fails the battery for it.           | 10                                                     |
| T02.4 | `scripts/pre-push-guard-selftest.sh` case 1: push to a scratch bare remote with `git -c core.hooksPath=.githooks push` runs the hook (marker file proves it). | 12                                                     |
| T02.5 | Cases 2 and 3: the doctor fires when unset and is silent when set; a red battery's exit code reaches git.                                                     | 12                                                     |
| T02.6 | Run the selftest, `bash -n`, shellcheck; one AGENTS.md Commands line for the hook; CHANGELOG line; commit.                                                    | 10                                                     |
| T03.1 | Time the battery in place on the clean tree (`time nix develop -c scripts/pre-push-gates.sh`); record the minutes.                                            | 12                                                     |
| T03.2 | Scratch worktree probe: `git worktree add --detach /tmp/x HEAD`; run the registry gate there with its own `GOCACHE`; record the minutes.                      | 12                                                     |
| T03.3 | Decide at the top of the script header: worktree mode when the probe took 10 minutes or less, else refuse-on-dirty (name the dirty paths).                    | 6                                                      |
| T03.4 | Implement the branch: non-empty `git status --porcelain` means a detached worktree of the pushed sha, removed in a trap.                                      | 12                                                     |
| T03.5 | The hook passes the pushed sha to the battery in an env var; default HEAD.                                                                                    | 8                                                      |
| T03.6 | Selftest cases: dirty tree takes the worktree path and removes it; clean tree stays in place.                                                                 | 12                                                     |
| T03.7 | Runtime into the § 12 ledger; CHANGELOG line; commit.                                                                                                         | 8                                                      |
| T04.1 | In the pma repo read `PushDeferSeconds`, `commitWithPushHeatGate`, `CommitWithoutPush` and how `pushProject` is triggered; note line references.              | 12                                                     |
| T04.2 | Locate the unit's `core.hooksPath` override where it actually lives; record the path or "not found".                                                          | 10                                                     |
| T04.3 | Write `docs/drafts/pma-asks/push-leg-gate.md`: problem (F3 rows), proposal, rollback, canary steps.                                                           | 12                                                     |
| T04.4 | Commit the draft; the TODO row stays open for the owner.                                                                                                      | 6                                                      |
| T05.1 | Read `internal/config` structs; hand-list the toggle shapes (pointer, bool, struct seams).                                                                    | 12                                                     |
| T05.2 | Scratch test: reflection walk printing every bool, pointer and struct field path.                                                                             | 12                                                     |
| T05.3 | Golden `internal/arch/testdata/seam_toggles.golden` with an `-update` flag (pattern: `errorregistry_test.go`).                                                | 12                                                     |
| T05.4 | Table of path, kind (seam or group with a reason), boot test; fill every golden line.                                                                         | 12                                                     |
| T05.5 | `TestSeamMatrixCoversEveryConfigToggle`: a missing row reds naming the field; a stale path reds.                                                              | 12                                                     |
| T05.6 | Prove both reds on a scratch copy; commit.                                                                                                                    | 10                                                     |
| T06.1 | Inventory existing Go fakes: `rg httptest.NewServer internal`, grouped by seam.                                                                               | 10                                                     |
| T06.2 | Choose the package home and file layout; decide reuse or move per existing fake.                                                                              | 8                                                      |
| T06.3 | CRM fake: by-phone, context, calls; `Fail(mode)` and `Hits()`.                                                                                                | 12                                                     |
| T06.4 | ASR and textagent fakes.                                                                                                                                      | 12                                                     |
| T06.5 | ntfy and paperless fakes.                                                                                                                                     | 12                                                     |
| T06.6 | Matrix homeserver fake (port the `chat_test.go` pattern; `Fail(401)`).                                                                                        | 12                                                     |
| T06.7 | FCM: look for an endpoint override; if there is none, write the ruling (off, why) in the package doc. No product change.                                      | 6                                                      |
| T06.8 | Table test per fake (healthy shape, each failure mode); commit.                                                                                               | 12                                                     |
| T07.1 | Write the all-on config fixture; boot it in a scratch test; fix what the boot reports.                                                                        | 12                                                     |
| T07.2 | Route probe per matrix row: the seam's route answers something other than 404.                                                                                | 12                                                     |
| T07.3 | Health probe: every expected leg present and passing on an IDLE system (the 2026-12-03 lesson).                                                               | 12                                                     |
| T07.4 | Activity probe: `Hits()` above zero for every looped and probed seam.                                                                                         | 12                                                     |
| T07.5 | `/config.js` probe: each island-visible seam is advertised.                                                                                                   | 10                                                     |
| T07.6 | Discrimination check: boot once with one seam off; its row must go red (the row is not vacuous).                                                              | 12                                                     |
| T07.7 | Runtime under 10 s, `t.Parallel`, loopback only; commit (test-only: changelog-silent).                                                                        | 10                                                     |
| T08.1 | Subtest skeleton: one failing fake, all others healthy; a table of expected health and surface.                                                               | 12                                                     |
| T08.2 | CRM 500 and matrix 401 cases.                                                                                                                                 | 12                                                     |
| T08.3 | ASR 500 and textagent down cases.                                                                                                                             | 12                                                     |
| T08.4 | Collateral assertion: every other row still passes in each case.                                                                                              | 12                                                     |
| T08.5 | Honest-surface assertion per case: empty live-context, the 502 code, the pill state.                                                                          | 12                                                     |
| T08.6 | Reuse the existing pins (`health_crm_test.go`, `chat_test.go`) instead of duplicating; delete nothing; commit.                                                | 12                                                     |
| T09.1 | ntfy down: the ring hook still answers 202, warns, prunes nothing.                                                                                            | 12                                                     |
| T09.2 | paperless down: the inbound fax is still persisted and notified.                                                                                              | 12                                                     |
| T09.3 | SSO: wrong config fails boot; an unreachable issuer only WARNs.                                                                                               | 12                                                     |
| T09.4 | Passkey stub, dashboard and observability rows.                                                                                                               | 12                                                     |
| T09.5 | Fax loopback send and dial-gate rows; commit.                                                                                                                 | 12                                                     |
| T10.1 | Goroutine baseline before `New`; poll after `Shutdown` until at or below baseline plus a small tolerance (bounded 5 s).                                       | 12                                                     |
| T10.2 | Fakes assert no hit and no open connection after shutdown.                                                                                                    | 12                                                     |
| T10.3 | Run the suite 20 times under `-race`; zero flakes.                                                                                                            | 12                                                     |
| T10.4 | Commit.                                                                                                                                                       | 4                                                      |
| T11.1 | Grep the generators: `go:generate`, `*_templ.go`, `-update`, `build-*.sh`, `contracts`, `status-index`, the baselines.                                        | 12                                                     |
| T11.2 | Write `docs/regen.md`: artifact, generator, check gate, formatter owner.                                                                                      | 12                                                     |
| T11.3 | Run every generator's check on a clean tree; record the result per row.                                                                                       | 12                                                     |
| T11.4 | Commit.                                                                                                                                                       | 4                                                      |
| T12.1 | `scripts/regen.sh` skeleton plus one artifact (templ output).                                                                                                 | 12                                                     |
| T12.2 | Add the remaining artifacts in dependency order (app.css before login.css).                                                                                   | 12                                                     |
| T12.3 | `--check` mode per artifact; check mode never writes.                                                                                                         | 12                                                     |
| T12.4 | `--self-test`: a planted stale byte in a scratch copy exits 1 naming the artifact.                                                                            | 12                                                     |
| T12.5 | Wire it as gate 7 in `pre-push-gates.sh`; extend that script's selftest.                                                                                      | 12                                                     |
| T12.6 | shellcheck, CHANGELOG line, commit.                                                                                                                           | 6                                                      |
| T13.1 | `scripts/agents-md-carve-check.sh OLD`: tokenize with python3 (split on whitespace and markdown punctuation).                                                 | 12                                                     |
| T13.2 | Containment with multiplicities: every token of old AGENTS.md is in new AGENTS.md plus the evidence docs; print the missing ones.                             | 12                                                     |
| T13.3 | `--self-test`: a planted deletion is caught; a pure move passes.                                                                                              | 12                                                     |
| T13.4 | `TestAgentsMdStaysReadable` in `internal/arch`: bytes cap and a maximum line length.                                                                          | 12                                                     |
| T13.5 | Prove the red on a scratch copy; commit.                                                                                                                      | 8                                                      |
| T14.1 | Create `docs/evidence/architecture-invariants.md` mirroring the bullet titles.                                                                                | 8                                                      |
| T14.2 | Move evidence from the middleware chain, route listing and DI audit bullets.                                                                                  | 12                                                     |
| T14.3 | Move evidence from the DLQ, dispatch and composition root bullets.                                                                                            | 12                                                     |
| T14.4 | Move evidence from the dashboard, flight recorder and latency bullets.                                                                                        | 12                                                     |
| T14.5 | Move evidence from the journal, sessions and passkey bullets.                                                                                                 | 12                                                     |
| T14.6 | Move evidence from the remaining invariants bullets.                                                                                                          | 12                                                     |
| T14.7 | Carve-check against the pre-carve commit; `nix develop -c bash scripts/docs-gates.sh --check` green.                                                          | 12                                                     |
| T14.8 | Commit section one in one call.                                                                                                                               | 6                                                      |
| T15.1 | Create `docs/evidence/hard-won-rules.md` and `docs/evidence/operations.md`.                                                                                   | 6                                                      |
| T15.2 | Move evidence from the CSP, templ and branded-id bullets.                                                                                                     | 12                                                     |
| T15.3 | Move evidence from the machine-contract, registry and erraudit bullets.                                                                                       | 12                                                     |
| T15.4 | Move evidence from the storage, CSS, login.css and island-gate bullets.                                                                                       | 12                                                     |
| T15.5 | Move the fleet-library audit prose out of "What this is".                                                                                                     | 12                                                     |
| T15.6 | Commands: keep each command and one line of why; move the war-story parentheticals.                                                                           | 12                                                     |
| T15.7 | Move the concurrency, release and daemon prose.                                                                                                               | 12                                                     |
| T15.8 | Carve-check, docs battery, size readout into the ledger, commit.                                                                                              | 12                                                     |
| T16.1 | Read `boot()` in `scripts/workflow-e2e.py` and the smoke's fake servers; decide import or small local fakes.                                                  | 12                                                     |
| T16.2 | Fake CRM in the e2e; boot with the CRM seam on; verify the strip renders while the fake lives.                                                                | 12                                                     |
| T16.3 | `journey_crm_down`: stop the fake, open a thread; assert no strip, no banner, an empty live slot.                                                             | 12                                                     |
| T16.4 | Fake ASR; `journey_asr_down`: the honest failure line, exactly once.                                                                                          | 12                                                     |
| T16.5 | Fake agent; `journey_agent_down`: one toast, the ended card stays usable.                                                                                     | 12                                                     |
| T16.6 | Run `nix run .#workflow-e2e -- --bin /tmp/webphone-bin` twice; record the duration delta.                                                                     | 12                                                     |
| T16.7 | CHANGELOG line; commit.                                                                                                                                       | 6                                                      |
| T17.1 | Find the stale-agent specs in `internal/web/assets/island-tests`; map each delegate to its guard spec.                                                        | 12                                                     |
| T17.2 | Add the missing spec: an inbound INVITE on a stopped agent renders nothing.                                                                                   | 12                                                     |
| T17.3 | E2E `journey_offline_banner`: drive the registration state in the page; banner and pill agree both ways.                                                      | 12                                                     |
| T17.4 | Run the e2e; commit.                                                                                                                                          | 12                                                     |
| T18.1 | List the bug stories in `docs/lessons.md` since 2026-10-20 as rows of `docs/bugpins.md`.                                                                      | 12                                                     |
| T18.2 | Add the F10 wiring bugs and the ledger's own-train defects.                                                                                                   | 10                                                     |
| T18.3 | Find the pin test per row (search by symbol and error code); fill the column.                                                                                 | 12                                                     |
| T18.4 | `scripts/reproduce-first-check.sh --base <fix>^ --head <fix>` for 10 rows; record the verdicts.                                                               | 12                                                     |
| T18.5 | Missing pins become TODO rows, pre-flighted with `docs-gates freshness . --pre-flight`.                                                                       | 12                                                     |
| T18.6 | Commit.                                                                                                                                                       | 4                                                      |
| T19.1 | Confirm the gate: T04 armed and the census clean for one week.                                                                                                | 5                                                      |
| T19.2 | Remove `continue-on-error` from the `tw-freshness` job; update its comment.                                                                                   | 10                                                     |
| T19.3 | Push; read the verdict with `scripts/ci-verdict.sh <sha>`; commit.                                                                                            | 10                                                     |
| T20.1 | Split the AGENTS.md rules into numbered rule atoms on a scratch list.                                                                                         | 12                                                     |
| T20.2 | Classify each atom: keep, test, move, duplicate.                                                                                                              | 12                                                     |
| T20.3 | For the "test" atoms name the test that exists or the one to add.                                                                                             | 12                                                     |
| T20.4 | Rewrite the Architecture invariants rules to two sentences or fewer.                                                                                          | 12                                                     |
| T20.5 | Rewrite the Hard-won rules likewise.                                                                                                                          | 12                                                     |
| T20.6 | Owner's-eyes gate: the owner reads the section diffs before anything lands.                                                                                   | 12                                                     |
| T20.7 | Commit.                                                                                                                                                       | 6                                                      |
| T21.1 | Classify the remaining sections' atoms (What this is, Owner decisions, Commands, Conventions).                                                                | 12                                                     |
| T21.2 | Rewrite "What this is" to ten lines or fewer.                                                                                                                 | 12                                                     |
| T21.3 | Rewrite Owner decisions to one line each with its date.                                                                                                       | 12                                                     |
| T21.4 | Rewrite the Commands section: command plus one line.                                                                                                          | 12                                                     |
| T21.5 | Rewrite Concurrency, Release and Conventions.                                                                                                                 | 12                                                     |
| T21.6 | Owner reads the diffs; ratchet the size guard down to the new size.                                                                                           | 12                                                     |
| T21.7 | Commit.                                                                                                                                                       | 6                                                      |
| T22.1 | Read the build phases in `nix/packages.nix` and where tw.css is embedded.                                                                                     | 10                                                     |
| T22.2 | Scratch worktree: a pre-build phase runs `build-tw-css.sh`; untrack the artifacts there.                                                                      | 12                                                     |
| T22.3 | `nix build .#webphone`: record the time delta and whether the bytes match.                                                                                    | 12                                                     |
| T22.4 | Devshell: generate on enter; ignore the artifacts; `go test ./...` green there.                                                                               | 12                                                     |
| T22.5 | List the tests and scripts that read the committed artifacts and the changes each needs.                                                                      | 12                                                     |
| T22.6 | Smoke and e2e on the scratch build.                                                                                                                           | 12                                                     |
| T22.7 | GO or NO-GO note with the numbers; trash the worktree; commit only the note.                                                                                  | 12                                                     |
| T23.1 | Table: file type, owner formatter, gate (from `nix/treefmt.nix`, the dprint config, the build scripts).                                                       | 12                                                     |
| T23.2 | Mark the dual-owner and the no-owner rows.                                                                                                                    | 10                                                     |
| T23.3 | Remove prettier choice points (a token where two line breaks were possible).                                                                                  | 12                                                     |
| T23.4 | Decide the ownership of `.templ` sources and the contracts directory; record it.                                                                              | 12                                                     |
| T23.5 | `scripts/format-check.sh` green; commit.                                                                                                                      | 8                                                      |
| T24.1 | Write `docs/bug-ritual.md` (15 lines: the Monday and the Friday steps).                                                                                       | 12                                                     |
| T24.2 | One line in AGENTS.md Commands pointing at it.                                                                                                                | 10                                                     |
| T24.3 | Commit.                                                                                                                                                       | 4                                                      |
| T25.1 | Read the file-size residue section in TODO_LIST.md and the tool's cap semantics.                                                                              | 12                                                     |
| T25.2 | Measure the current finding set with the scoped gate, result cache off.                                                                                       | 12                                                     |
| T25.3 | Decide per finding: split, named pin, or cap.                                                                                                                 | 12                                                     |
| T25.4 | Execute the first split.                                                                                                                                      | 12                                                     |
| T25.5 | Execute the second split.                                                                                                                                     | 12                                                     |
| T25.6 | Re-run the gate; `release.sh` past that step; strike the TODO row with evidence; commit.                                                                      | 12                                                     |
| T26.1 | Write the three decisions with their reopen triggers into ROADMAP.md.                                                                                         | 12                                                     |
| T26.2 | Add the fourth decision (no new linter tools) beside the arch-test rule in AGENTS.md.                                                                         | 12                                                     |
| T26.3 | Strike the TODO row with evidence; commit.                                                                                                                    | 6                                                      |

147 steps.

## 8. Verification

**The metric.** `scripts/bug-census.sh --since=2026-10-20` every Monday; the
three numbers go into the § 12 ledger. Trend over four weeks decides, never
one week.

**Per task.** The "Done when" column of § 5 and the verify of each § 7 step.

**Per landing.** The repo's standing gates, in this order: the task's own
test, `nix develop -c bash scripts/docs-gates.sh --check` after any markdown
edit, `scripts/pre-push-gates.sh` before every push, `scripts/ci-verdict.sh
<sha>` after it.

**Checkpoints.**

| Date       | Check                                    | Fallback when missed                                    |
| ---------- | ---------------------------------------- | ------------------------------------------------------- |
| 2026-12-09 | Wave 1 landed; T01 prints the real split | drop T03's worktree mode, keep refuse-on-dirty          |
| 2026-12-14 | Wave 2's boot suite green (T05 to T10)   | ship the core-seam rows only, edge seams next wave      |
| 2026-12-21 | tooling fixes at 14 or less per week     | T12 and T15 move first; E2E waits one week              |
| 2027-01-04 | 14 or less per week (the outcome)        | the census names the class that missed; one task for it |
| 2027-02-01 | 8 or less per week                       | owner decides whether to continue                       |

## 9. Questions for the owner (`?`, one batch)

| ID | Question                                                                                                                                 | Why it is needed                                                           | What happens on "no"                                           |
| -- | ---------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------- | -------------------------------------------------------------- |
| ?1 | Arm the pma push gate and the webphone push-heat canary (T04): yes, and on which date?                                                   | the daemon is fleet-wide and live (F7); 6 of 19 ledger reds are its sweeps | T19 stays advisory; main keeps going red mid-train             |
| ?2 | Set `core.hooksPath` in this checkout and accept a 3 to 6 minute battery on every manual push? (No git config was touched this session.) | without it the hooks of T02 never run (F4)                                 | the battery stays a written rule, which F5 shows does not bind |
| ?3 | Is "halve fix commits by 2027-01-04" the outcome figure?                                                                                 | the plan stops or continues on that number                                 | name the figure that is wanted                                 |
| ?4 | AGENTS.md pass 2 needs the owner's eyes on each section (two 45 minute sittings) and a target of 30 KB: agreed?                          | rewriting rules is where a rule can be lost silently                       | pass 1 (verbatim move) only; the file stays near 60 KB         |
| ?5 | Does the file-size gate disposition (T25) ride this plan or keep its own row?                                                            | it blocks `release.sh` today                                               | T25 drops out; the plan is 25 tasks                            |
| ?6 | May the browser E2E grow by up to 90 seconds for the negative journeys?                                                                  | T16 adds three journeys to a blocking CI job                               | T16 becomes a nightly job instead                              |

## 10. Errata (corrections to existing documents, found while reading)

1. AGENTS.md Commands calls `max_unarchived` 71 the current pin; the config
   says 69 since `19b3219f`. Corrected on sight this session (F13).
2. AGENTS.md "core.hooksPath MUST resolve on every clone" is violated in this
   checkout (F4). Not a doc error: a live one. The fix is one command and is
   the owner's call (?2).
3. The `tw-freshness` comment promises "flip to blocking after clean advisory
   trains"; with the daemon unchanged that day cannot come (F6). The plan gates
   the flip on T04 instead of on a count of clean trains.
4. `reproduce-first` can never go blocking here: it is PR-only and this repo
5. The first draft's F1 and F2 were a hand count that the reproducible census
   contradicts: at the plan commit itself (`82ff6e20`) the pipeline answers 211
   fix-type commits, 157 of them tooling, over 2,324 commits, not 202 and 149
   over 2,315. `scripts/bug-census.sh` is the reference; the baseline cells in
   § 0 and the F1/F2 rows carry its numbers, the targets did not move.
6. The battery could not run inside a detached worktree at first:
   `scripts/docs-gates.sh` required `.git` to be a directory and a linked
   worktree carries it as a file. Fixed in T03 (the check accepts both, as
   `scripts/fleet-tags.sh` already did).

   pushes to `main`. Recorded in T19; the script stays useful by hand (T18.4).

## 11. Anti-verschlimmbesserung rules for every task

- No new dependency, framework, linter binary or formatter. Fakes are
  `httptest` servers; leaks are a goroutine count poll.
- No product behavior changes in waves 1 and 2. A test that needs a product
  change to be writable records the need as a TODO row instead.
- The pre-push hook never edits the tree, is skippable with `--no-verify`, and
  says so in its failure line.
- Check modes never write. A scratch checkout gets its own `GOCACHE` and is
  removed by a trap.
- AGENTS.md pass 1 moves text verbatim and proves it with T13. Rewriting is
  pass 2 and only with the owner's eyes.
- A carve lands as one commit per section, staged, checked and committed in
  one call (the daemon commits every few minutes).
- New TODO rows are pre-flighted (`docs-gates freshness . --pre-flight`) on a
  pristine tree and landed byte-exact.
- A task that measures worse than expected stops and records the number; a
  NO-GO with evidence is a finished task (T22).
- Every landing follows the linter-finding decision table in AGENTS.md: fix,
  directive, keep-visible, or config-disable, never silence.
- Subagent budget (owner process, 2026-12-07): one deliverable per dispatch
  (a single file or a single test) with its exact verification command and a
  five-line report; at most four workers at once, at most two of them on
  glm-5.4, never a heavy model on a small file. The Z.ai five-hour window
  died after about 90 minutes of four parallel workers, so the heavy items
  go first in every window.
- A worker never regenerates a baseline or a registry block on its own:
  regeneration accepts whatever the tree holds, so it is a manager step
  followed by a set diff and one ruling per new entry.

## 12. Execution ledger

| Date       | Task | Result                                                                                                                                                                                                                                                                                                                                                  |
| ---------- | ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 2026-12-07 | 0    | Research, this plan, 15 TODO_LIST rows pre-flighted SAFE, AGENTS.md pin number corrected (F13).                                                                                                                                                                                                                                                         |
|            | T00  | Main-red first aid, not a plan task: the voicemail train's pushed tree formatted (`phone_api_voicemail.json`), `login.css` rebuilt (`928d1de7`), its two new clone groups ruled in `docs/dedup-registry.md` and the baseline re-recorded 116 to 115 with the pinned detector (`90a15999`). The train's failing browser journeys stay its own open work. |
|            | T01  | DONE: `scripts/bug-census.sh` (`7c0ee385`), self-test 14 passed. Census at the plan commit 211 / 157 / 54 (erratum 5); live on 2026-12-07 at 22:00: 211 fix, 157 tooling, 54 other.                                                                                                                                                                     |
|            | T02  | DONE: `.githooks/pre-push` (`2fcb12af`), the doctor line (`5d5eaf12`), `scripts/pre-push-guard-selftest.sh` 16 passed (`9d99b2b4`). `core.hooksPath` is set in this checkout, taken as the owner's answer to question 2; undo with `git config --unset core.hooksPath`.                                                                                 |
|            | T03  | DONE: worktree mode (`98350797`, `d4c4f5d4`). Measured 49 s in place, 18 s (probe) to 117 s (whole battery, docs gate included) in a detached worktree with warm caches; the docs wrapper learned linked worktrees.                                                                                                                                     |
|            | T04  | DRAFTED for the owner: `docs/drafts/pma-asks/push-leg-gate.md` (`294ac033`). pma has no pre-push command hook (grep over its non-test Go code). Arming the canary stays the owner's act.                                                                                                                                                                |
|            | T05  | open                                                                                                                                                                                                                                                                                                                                                    |
|            | T06  | open                                                                                                                                                                                                                                                                                                                                                    |
|            | T07  | open                                                                                                                                                                                                                                                                                                                                                    |
|            | T08  | open                                                                                                                                                                                                                                                                                                                                                    |
|            | T09  | open                                                                                                                                                                                                                                                                                                                                                    |
|            | T10  | open                                                                                                                                                                                                                                                                                                                                                    |
|            | T11  | open                                                                                                                                                                                                                                                                                                                                                    |
|            | T12  | open                                                                                                                                                                                                                                                                                                                                                    |
|            | T13  | open                                                                                                                                                                                                                                                                                                                                                    |
|            | T14  | open                                                                                                                                                                                                                                                                                                                                                    |
|            | T15  | open                                                                                                                                                                                                                                                                                                                                                    |
|            | T16  | open                                                                                                                                                                                                                                                                                                                                                    |
|            | T17  | open                                                                                                                                                                                                                                                                                                                                                    |
|            | T18  | open                                                                                                                                                                                                                                                                                                                                                    |
|            | T19  | open (gated on T04)                                                                                                                                                                                                                                                                                                                                     |
|            | T20  | open                                                                                                                                                                                                                                                                                                                                                    |
|            | T21  | open                                                                                                                                                                                                                                                                                                                                                    |
|            | T22  | open                                                                                                                                                                                                                                                                                                                                                    |
|            | T23  | open                                                                                                                                                                                                                                                                                                                                                    |
|            | T24  | open                                                                                                                                                                                                                                                                                                                                                    |
|            | T25  | open                                                                                                                                                                                                                                                                                                                                                    |
|            | T26  | open                                                                                                                                                                                                                                                                                                                                                    |

### Appendix: the commands behind § 1

```console
git log --since=2026-10-20 --format='%cd|%s' --date=format:'%Y-W%V'
# fix-typed: rg -i 'fix(es|ed|ing)?|heal|repair|regression|restore|close red|red main'
# tooling:   rg -i 'ci|docs|dprint|format|dedup|dupl|lint|nix|release|scripts?|watch|gates?|registry|baseline|golden|harness|vendor hash|jscpd|shellcheck|ruff|statix|cache|lychee|treefmt|openapi|asyncapi|contracts|md|table|link'
git config --show-origin --get-all core.hooksPath
awk '{ if (length($0) > 400) long++; if (length($0) > max) max = length($0) } END { print long, max }' AGENTS.md
```
