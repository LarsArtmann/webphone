# Status — the CI deduplication train landed, reddened `fast-checks` with its own statix regression, and the GitHub side is still unverified

> ARCHIVED 2026-12-09 (docs-health v10 sweep): pre-drain verified (check-rows --strict + bare-rows green), drained for cadence.

> **Scope.** VERIFIED HERE: `actionlint .github/workflows/*.yml` = rc 0; `dprint check` on every file this session touched = rc 0 (repo-wide rc 20 comes from another session's untracked report); `nix build .#checks.x86_64-linux.format` = 535 files, 0 changed; the CI `fast-checks` derivation list rebuilt locally = rc 0 after the statix fix; `nix run .#workflow-e2e -- --self-test` = 11 passed; the full browser suite through the same app = `workflow e2e: 43 passed, 0 failed`; `nix develop .#ci -c python3 scripts/webphone-smoke.py` = `smoke: 93 passed, 0 failed` plus 12 scenario lines all at 0 failed; job timings read back from the GitHub API for runs `47561416005` (green, 2026-12-05), `47331331243` and `47602607922` (this commit).
> **NOT VERIFIED HERE:** the GitHub-side behaviour of the new pipeline (run `47602607922` was still `in_progress` with `updated_at` frozen at `03:21:11Z` while three jobs had started at `03:19`–`03:21`, long past their 15/20-minute timeouts); the `actions/cache` restore path (first run was a key miss, save step never reached); whether the browser journeys pass on a GitHub runner (they pass locally through the same app); anything about the docs-health corpus beyond the reds named in (d), which belong to a concurrent session.
> **HEAD:** `9192efc9` at report time (`git rev-parse --short HEAD`), plus the uncommitted `nix/apps.nix` statix fix described in (a) and (d).

## a) Fully done

- **PR runs are cancelled when superseded, main runs are not** — `concurrency` with a per-PR group and a `run_id` group for every non-PR run (`ci.yml`); actionlint rc 0. The main-run arm is deliberate: `scripts/ci-verdict.sh` answers per SHA and the release gate reads one commit's conclusion, so cancelling main runs would leave commits unverifiable.
- **A broken build now reds one job instead of five** — `smoke` and `workflow-e2e` carry `needs: build`. LIVE PROOF from run `47602607922`: `build` started `03:18:56`, both dependants started `03:21:10` (the dependency gate fired), and the 2026-12-04 class (`47331331243`: five jobs red from one stale hash) can no longer fan out.
- **The duplicate package build is gone from `fast-checks`** — `.#checks.x86_64-linux.webphone` is `self'.packages.webphone`, i.e. the derivation the `build` job already proves (nix/checks.nix:17); removed from that job's `nix build` list only, the check itself still exists for `nix flake check`.
- **The browser lane is hermetic and reproducible** — new `apps.workflow-e2e` (nix/apps.nix) binds chromium + chromedriver + selenium to THIS flake's locked nixpkgs, replacing a dance that took selenium from the lock but the browser and driver from the floating registry nixpkgs. Local evidence: `nix run .#workflow-e2e -- --self-test` = 11 passed; `nix run .#workflow-e2e -- --bin /tmp/wp-ci-bin2` = `workflow e2e: 43 passed, 0 failed`.
- **The smoke's interpreter comes from the same pin** — `pkgs.python3` added to `devShells.ci` (3.14.10 verified), `nix run nixpkgs#python3` removed; the exact new CI command produced `smoke: 93 passed, 0 failed`.
- **`reproduce-first` is PR-only** — it could only ever answer SKIP on a main push (base and head are the same commit). Run `47602607922` shows it `skipped` on the push.
- **`dup-gate` no longer floats its Go** — `go-version: stable` became `go-version-file: go.mod`, matching every other Go job.
- **A Go build/module cache exists** — `actions/cache` v6.1.0 (commit-pinned) over `~/.cache/go-build` + `~/go/pkg/mod`, keyed on `go.sum`; the restore step ran green on the first run (a miss, as expected). `go test -race` had been 392 s of a 6.6-minute run with nothing cached.
- **Docs and changelog carry the change** — AGENTS.md's workflow-e2e command now names `nix run .#workflow-e2e`, CHANGELOG has an `[Unreleased]` entry; dprint clean, treefmt check 0 changed.
- **The statix regression this train caused is fixed and locally verified** — `nix/apps.nix` restructured into one `apps = { … }` set; `statix check` silent, `nix fmt` applied, the full `fast-checks` derivation list rebuilt locally = rc 0, and `apps.*` still resolve to the same store paths.

## b) Partially done

- **GitHub-side verification of the train.** `build`, `dup-gate`, `catalog-contract` and `tw-freshness` concluded success on `9192efc9`; `fast-checks` failed (my statix bug, fixed after the run started); `go-tests`, `smoke` and `e2e` never concluded. Remaining: a green run on a commit that contains the statix fix. Effort S (once the runner behaves).
- **The Go cache's actual payoff.** The step is wired and green, but a miss proves nothing about the 392 s figure; the saving is unmeasured until one restore hit. Effort S (read the next run's duration).
- **The docs-health cadence pin.** This report raises the unarchived count from 70 to 71 against a pin of 69, i.e. it widens a red it does not own. Remaining: the owning session's archive drain, or a re-measure — never a raise. Effort S for the drain, S for the re-measure.
- **The `AGENTS.md` consolidation.** The e2e command now points at the app, but the neighbouring `ui-capture` command still documents the PYSEL dance even though `apps.ui-track` exists as the prod lane; only the prod half is consolidated. Effort S.
- **CHANGELOG coverage of the statix fix.** The `[Unreleased]` line describes the CI train, not the follow-up regression + fix; convention says a code-path change carries a line, so the entry wants one more sentence or an amendment. Effort S.

## c) Not started

- **One build, three consumers.** `smoke` and `e2e` still each run `nix build .#webphone` (~120 s apiece, three compiles per run). Sharing it needs `actions/upload-artifact` + `download-artifact` (both resolvable to real SHAs) and a `chmod +x` guard; not attempted because it is unverifiable before push. Not started by choice.
- **Nix store caching in CI.** Six jobs install Nix and rebuild overlapping store paths every run; no `magic-nix-cache`/`cache-nix-action`. Deferred because it is a new privileged dependency and Determinate's magic cache is deprecated in favour of a hosted cache needing credentials.
- **Folding the Go-only jobs.** `catalog-contract` (35 s) and `dup-gate` (20 s) each pay a runner + `setup-go` just to be separate. Not done: cheap, but couples unrelated gates.
- **A vendorHash-mismatch affordance.** On a stale `vendorHash` five jobs print the same `got:` line; a step that greps the expected hash out of the failure and writes it into the job summary would cut the fix to one copy-paste. Not started.
- **`paths-ignore` for docs-only pushes.** Deliberately not started: the docs gates live in `fast-checks`, so a docs-only commit must run at least that job.
- **Advisory-to-blocking decisions.** `tw-freshness` and `reproduce-first` have been `continue-on-error` for weeks. Neither flipped nor deleted; that is an owner call.
- **Ledger rows for this session's findings.** `docs/ci-flake-ledger.md` is the CI history home; the statix regression and the hung run are not recorded there yet.
- **HARVEST of section (f)** into `TODO_LIST.md`/`ROADMAP.md` (the docs-health rule for the items below).

## d) Totally fucked up

- **I reddened main with my own commit.** `9192efc9` fails `fast-checks` at "Build the fast check derivations": `statix` raises `repeated_keys` because `nix/apps.nix` assigned `apps.vulnix`, `apps.ui-track` and `apps.workflow-e2e` as three separate attribute-set expressions (two was tolerated, three was not). Severity: one red job on main for roughly an hour, no user impact. Root cause: I verified `.#checks.format`, the app's eval and both runtime suites, but not the CI job's own derivation list — the exact step that gates statix and deadnix. Mitigation landed: one `apps` set, nixfmt applied, the whole list rebuilt locally rc 0.
- **The commit swept another session's in-flight work into my SHA.** `9192efc9` contains the concurrent docs-health session's new status report, two struck archived reports and a 35-line `go.sum` deletion. That report is itself red on two gates (`strike-safety`: escaped pipe at its line 159; `dprint format`: rc 20) and now the redness is attributed to my commit. Not mine to fix (concurrent-session rule), but it makes my SHA the wrong place to read CI history from.
- **Three jobs of run `47602607922` are stuck past their timeouts.** `go test -race` started `03:19:07`, `smoke` and `e2e` `03:21:10`; at report time (~04:26) they were still `in_progress` against 20/15/15-minute job timeouts, and the run's `updated_at` had not moved since `03:21:11`. Mechanism unknown (runner-side stall, queue starvation, or a stale API view); logs are unavailable while a run is in progress, so I could not diagnose it. It does mean the train's GitHub verdict is missing, not green.
- **CI is red half the time overall.** Measured over the last 100 CI runs: 50 failure / 50 success. Across the 42 most recent failing runs the failing jobs were `fast-checks` 40, `workflow e2e` 18, `art-dupl` 17, `smoke` 16, `build` 16, `tw-freshness` 13, `go-tests` 12, `CHANGELOG coverage` 9, `reproduce-first` 5, `catalog-contract` 2. Three recurring root causes dominate (stale `vendorHash` after a dependency landing, the docs cadence/strike gates, the art-dupl baseline) and this session added a fourth class (a flake lint the CI job catches and no local gate did).

## e) What we should improve

- **Run the CI job's exact derivation list before touching the workflow.** The ledger already carries this lesson from 2026-10-12 ("run the CI job's EXACT command locally before committing the job"); I repeated it in a new shape. `nix flake check` (or the job's `nix build` list) is the honest pre-push gate for anything under `nix/` — `.#checks.format` alone is not.
- **A flake edit is not verified by eval.** `nix eval` proved the app existed; statix only failed when the check ran. Eval checks shape, lints check style, and only the lint derivations catch the third occurrence of a repeated key.
- **A hung run must not be silent.** Job timeouts of 15–20 minutes did not terminate three jobs past 60. Either the timeout is not enforced the way we assume or the runner is starved; a watcher that flags a CI run whose `updated_at` is older than the longest job timeout would turn "pending" into an alarm.
- **Advisory lanes rot.** Two `continue-on-error` jobs have been advisory for weeks; a permanently yellow lane trains readers to ignore CI, which is the same failure mode the workflow comments warn about for the watch lane.
- **The daemon merges sessions into one commit.** Keep md/nix/yml edits lashed to their verification in one breath, and expect a foreign file in your SHA; attribute gate reds by file, never by commit.
- **The status-report ritual adds to a red it documents.** A status report raises the cadence count that the same battery measures. Either the pin counts only reports older than N days, or a report lands with its archive step.
- **Time the jobs, not the wall clock.** A green run spends ~1 517 s of runner time to deliver a 6.6-minute verdict; the sum, not the wall time, is what a cache or an artifact saves.

## f) Up to 50 things to get done next

<!-- check-rows:ledger -->

| #  | Task                                                                                                                                 | Impact   | Effort | Category      |
| -- | ------------------------------------------------------------------------------------------------------------------------------------ | -------- | ------ | ------------- |
| 1  | Land the `nix/apps.nix` statix fix (one `apps = { … }` set) and confirm `fast-checks` goes green on the next push                    | Critical | S      | Bug           |
| 2  | Read back run `47602607922`'s three hung jobs; if they exceed their timeouts again, file it as a runner-side defect with the job ids | High     | S      | Bug           |
| 3  | Record the statix regression and the hung run in `docs/ci-flake-ledger.md`                                                           | Medium   | S      | Documentation |
| 4  | Add the statix fix to the CHANGELOG's existing `[Unreleased]` CI entry                                                               | Medium   | S      | Documentation |
| 5  | Measure the first cache HIT on `go test -race` and record the new duration beside the old 392 s                                      | High     | S      | Quality       |
| 6  | Share the built binary: `build` uploads an artifact, `smoke`/`e2e` download it and drop their own `nix build`                        | High     | M      | Cleanup       |
| 7  | Decide on Nix store caching for CI (FlakeHub Cache vs `cache-nix-action` vs nothing) and write the ruling                            | High     | M      | Cleanup       |
| 8  | Flip or delete `tw-freshness` — an advisory lane that has been yellow for weeks is noise                                             | Medium   | S      | Quality       |
| 9  | Flip or delete `reproduce-first`, same reasoning, with the clean-train count as the evidence                                         | Medium   | S      | Quality       |
| 10 | Replace the `ui-capture` PYSEL command in AGENTS.md with an `.#ui-capture`-style app (or point at `.#ui-track`)                      | Medium   | S      | Documentation |
| 11 | Add a CI step that extracts the expected `vendorHash` from a failed FOD and writes it to the job summary                             | High     | S      | Quality       |
| 12 | Fold `catalog-contract` and `dup-gate` into one Go-only job to stop paying two runner spin-ups                                       | Low      | S      | Cleanup       |
| 13 | Re-measure the docs cadence pin (never raise it) or archive enough reports to get back under 69                                      | High     | S      | Documentation |
| 14 | Re-run `scripts/docs-gates.sh --check` after the concurrent session lands, and confirm `strike-safety` + `format` are clean again    | High     | S      | Documentation |
| 15 | Regenerate `docs/status/INDEX.md` after this report (the script is `python3 scripts/status-index.py`)                                | Medium   | S      | Documentation |
| 16 | Harvest items 1–15 of this table into `TODO_LIST.md` per the docs-health HARVEST rule                                                | Medium   | M      | Documentation |
| 17 | Add a watcher assertion: a CI run whose `updated_at` is older than its longest job timeout files a tracker issue                     | High     | M      | Quality       |
| 18 | Audit every job's `timeout-minutes` against its observed p95 and fix the ones that are decorative                                    | Medium   | S      | Quality       |
| 19 | Run `nix flake check` (not a single check) as the documented pre-push gate for `nix/` edits in AGENTS.md                             | High     | S      | Documentation |
| 20 | Teach the pre-push script/hook to build the local equivalent of each CI job's derivation list                                        | Medium   | M      | Quality       |
| 21 | Add a CI job (or step) that asserts the workflow file itself passes `actionlint`                                                     | Medium   | S      | Quality       |
| 22 | Wire `dprint check` for `.github/workflows/*.yml` into a fast gate that does not depend on the docs corpus                           | Low      | S      | Quality       |
| 23 | Decide whether `pull_request` runs should also skip heavy jobs for docs-only diffs (and keep `fast-checks` mandatory)                | Medium   | M      | Cleanup       |
| 24 | Investigate why the same stale-`vendorHash` class recurs: add a `go mod tidy` + re-pin assertion to the dependency-bump path         | High     | M      | Bug           |
| 25 | Add a smoke assertion that the served binary's `/version` matches `flake.nix`'s `webphoneVersion`                                    | Low      | S      | Quality       |
| 26 | Measure each job's runner-minutes per run and publish the table in `docs/ci-flake-ledger.md`'s header                                | Low      | M      | Documentation |
| 27 | Give `apps.*` a home that statix cannot re-break: document the one-set rule at the top of `nix/apps.nix`                             | Low      | S      | Documentation |
| 28 | Extend `scripts/ci-verdict.sh` to say "STALLED" instead of "pending" when a run's `updated_at` is stale                              | High     | S      | Quality       |
| 29 | Check whether `reproduce-first`'s `--base origin/main` is correct for stacked PRs before flipping it to blocking                     | Medium   | S      | Quality       |
| 30 | Add a `workflow_dispatch` input to run only one job family (build/smoke/e2e/tests) for debugging without a full run                  | Low      | M      | Feature       |
| 31 | Re-read the CI job comments for staleness (the smoke's scenario list was already 6 vs 13)                                            | Low      | S      | Documentation |
| 32 | Decide whether the `build` job should also publish the binary as an artifact for downstream consumers                                | Low      | S      | Feature       |
| 33 | Add `retention-days` policy if artifacts are adopted, so a 60 MB binary per run does not accumulate                                  | Low      | S      | Cleanup       |
| 34 | Confirm the go build cache key covers `go.mod` (toolchain lines) as well as `go.sum`                                                 | Medium   | S      | Bug           |
| 35 | Add a canary job that fails loudly when `DeterminateSystems/nix-installer-action` starts emitting network warnings into the log      | Low      | S      | Quality       |
| 36 | Document in AGENTS.md that `nix run .#workflow-e2e` is the CI lane and the PYSEL dance is the ad-hoc lane                            | Medium   | S      | Documentation |
| 37 | Verify the browser app on a clean machine (no warm store) to time the first-run chromium substitution                                | Medium   | M      | Quality       |
| 38 | Add `--self-test` to the CI e2e job as a fast pre-step so a broken helper fails in seconds, not minutes                              | Low      | S      | Quality       |
| 39 | Investigate the 2026-12-04 vendorHash incident's landing shape (daemon sweep vs human) and pin the guard                             | High     | M      | Bug           |
| 40 | Decide whether the daemon should be prevented from committing `go.sum` deltas outside a bump train                                   | High     | M      | Bug           |
| 41 | Add a check that `docs/status/` new files are dprint-clean before the daemon sweeps them                                             | Medium   | S      | Quality       |
| 42 | Consider a "report-only" commit scope so a status report cannot ride inside a code train's sha                                       | Medium   | M      | Cleanup       |
| 43 | Verify that a cancelled PR run reports as `cancelled` (not failure) in `ci-verdict.sh`'s world                                       | Medium   | S      | Quality       |
| 44 | Add the new `workflow-e2e` app to the repo's README developer section if one exists                                                  | Low      | S      | Documentation |
| 45 | Re-check `tw-freshness`' rebuild determinism claim now that views changed in a later session                                         | Low      | S      | Quality       |
| 46 | Time `nix develop .#ci` entry with `python3` added (the shell grew) so the go-tests job is not silently slower                       | Low      | S      | Quality       |
| 47 | Decide whether `catalog-contract` should reuse one `go run` for both trees (two full compiles today)                                 | Low      | S      | Cleanup       |
| 48 | Add a "CI shape" section to `docs/ci-flake-ledger.md` documenting the job graph and why each `needs` exists                          | Medium   | S      | Documentation |
| 49 | Review whether `timeout-minutes: 5` on `changelog-guard` is generous enough once history fetch grows                                 | Low      | S      | Quality       |
| 50 | Re-run this session's full local verification battery on the next commit to prove the statix fix on a green run                      | High     | S      | Quality       |

## g) Questions I cannot answer myself

1. **Do you want main pushes cancelled when a newer commit lands?** Today's rule keeps every main SHA's verdict readable (`ci-verdict.sh` per SHA, release gate reads one commit) at the price of full runs for superseded commits. If you would rather have faster feedback on main and accept that some SHAs end with no CI verdict, I can cancel main runs too — that is a policy choice about the release gate, not a technical one.
2. **Should the two permanently advisory lanes (`tw-freshness`, `reproduce-first`) be switched to blocking or deleted?** Flipping makes them real gates and risks reds mid-train (the daemon pushes view edits before a train rebuilds artifacts); deleting loses the early signal. Both need your call on which risk you prefer.
3. **Is the GitHub Actions runner pool for this repo something you control?** Three jobs of run `47602607922` ran past 15/20-minute timeouts with no progress since `03:21:11Z`. If those are self-hosted or quota-constrained runners, the stall is your infrastructure and I should stop treating timeouts as enforced; if they are GitHub-hosted, it looks like a platform incident worth reporting.
