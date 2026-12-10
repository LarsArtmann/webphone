# cqrs-lint non-zero findings: triage and re-pin — status

> Claims verified as of 2026-12-10 00:40. Scope: THIS session only (the
> `buildflow -s cqrs-lint` run that reported 14 findings, its triage and
> the re-pin). HEAD `8a5737bb`, 13 commits unpushed on `main`
> (`origin/main` = `44a7a600`), no CI run yet for HEAD.

## Question asked

`buildflow -s cqrs-lint --format finding` printed 14 findings, exit 0.
"Why are cqrs-lint findings not Zero?"

## Answer

Zero was never the target. The 14 were EXACTLY the pinned keep-visible
set (`.buildflow.yml` EXPECTED SCOPED COUNTS: C014x2, D006, E023x6, F005,
F009, F021x3 = 14). Every row is a written ruling that must stay ARMED:
four of the rules behind them (F003/F004/F005/F007) are owner-locked by
ADR-0170 and can be waived or adopted only by owner decision.

The set was nonetheless STALE in three ways, all found only by running
the standalone `cqrs-lint` oracle beside the embedded analyzer:

| Finding                      | Count | Disposition                                                                                 | Evidence                                                                                         |
| ---------------------------- | ----- | ------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------ |
| C014 `time.Local`            | 2     | KEEP-VISIBLE: boot applies the validated `cfg.Timezone`; Reports windows ride that zone     | `internal/app/app.go` `time.Local = loc`; `internal/server/reports.go` `Location: time.Local`    |
| E023 `database/sql` mixing   | 6     | KEEP-VISIBLE: sessions stay SQL (D2 ruling); the rule text itself dismisses non-CQRS tables | `cmd/webphone/exportlegacy.go` x2, `internal/app/{chat,cqrs}.go` x3, `internal/server/server.go` |
| F005 upcasters               | 1     | KEEP-VISIBLE: embedded-only false positive (v4.21.0); HEAD does not fire it                 | fires at `internal/domain/agentaudit.go:1` (a package clause, not a site)                        |
| F009 timers                  | 1     | KEEP-VISIBLE: in-process poll, not a durable timer                                          | embedded: `internal/cqrs/visibility.go`; standalone: `internal/app/dedup.go` sweep ticker        |
| F021 fold count              | 3     | KEEP-VISIBLE: deliberate view decomposition                                                 | `internal/cqrs/threadsviews.go` x2, `internal/readmodels/faxesgate.go`                           |
| D006 `fmt.Errorf` sentinel   | 1     | **FIXED**                                                                                   | `errTraceRequestFailed` is now `errors.New`                                                      |
| F033 hand-registered catalog | 1     | **DIRECTIVE** (standalone-only, WARNING)                                                    | `internal/domain/catalog.go` `BuildCatalog`                                                      |
| C009 dead directives         | 2     | **REMOVED**                                                                                 | `internal/authwiring/authwiring.go`, `internal/server/platform/assets.go`                        |

Result: **13 under the embedded analyzer, 12 under the standalone**
(53 suppressed inline, 0 stale, `--fail-on-stale-suppressions` exits 0).

## a) Fully done

- **D006 fixed.** `var errTraceRequestFailed = errors.New("request answered 5xx")`;
  the unused `fmt` import dropped. Behavior-neutral; `errors.Is` identity
  is the same sentinel-variable shape.
- **F033 adjudicated at source level before directing.** Read
  `systemcatalog` `derive.go` in the module cache: `DeriveInto` registers
  the full declared event universe (`derivedMessages` / `eventUniverse`).
  The catalog's SEAM-ONLY RULING (hub = contract surface, never a journal
  mirror) declines exactly that, and `systemcatalog` is not a dependency.
  One-line directive above `catalog.NewBuilder`.
- **Two dead C009 directives removed.** Proven suppress-nothing under
  BOTH analyzers in a scratch worktree (`/tmp/wp-cqrs-probe`, removed):
  embedded stayed at 14 with no C009 reappearing; standalone went from
  2 stale to 0.
- **Oracle diff performed** per the ORACLE RULE. The standalone binary
  (dev, newer than the 2026-12-06 pin `4b01f3e`) had moved: +F033,
  +F009 at `dedup.go`, C014x2 present again, F009 site moved.
- **Verification run:** `gofmt` clean on the 4 Go files; `go build ./...`;
  `go test -count=1` over `internal/app`, `internal/domain`,
  `internal/authwiring`, `internal/server/platform`, `internal/server` —
  all ok.
- **erraudit compared before/after** in the probe worktree: 34 warnings
  both sides (the sentinel finding merely re-worded `fmt.Errorf without
  %w` to `errors.New`), so the swap is erraudit-neutral, as recorded.
- **Records updated:** `.buildflow.yml` (D006 left the keep-visible set;
  F009 standalone site; F033 ruling; EXPECTED SCOPED COUNTS re-pinned
  with provenance), `AGENTS.md` (the linter bullet's 14/10 to 13/12),
  `CHANGELOG.md` `[Unreleased]` Fixed line.
- **Committed:** `4ffec8a4` carries the three doc files. The four Go
  edits were swept into daemon commits `9476cd8c` + `e57186dc` before I
  could commit them (see d).

## b) Partially done

- **Push and CI verdict: NOT done.** 13 commits sit unpushed; the first
  unpushed commit is not mine, so the manual-push bar is not mine to
  invoke (owner ruling 2026-12-03). `scripts/ci-verdict.sh HEAD` =
  NO-RUNS. The re-pin is therefore unverified by CI.
- **The dedup.go F009 has no written ruling AT ITS SITE** — only in the
  `.buildflow.yml` keep-visible prose. Consistent with how the
  visibility.go one is handled, but a reader at the ticker finds nothing.
- **Full `buildflow` / `nix flake check` not run** after the change —
  only the scoped steps (`cqrs-lint`, `erraudit`), the build and five
  packages' tests.

## c) Not started

- Clearing C014 at `reports.go:47` by threading the configured
  `*time.Location` through `server.Deps` instead of reading the global
  (the `app.go` boot assignment would remain regardless).
- The `docs/status/INDEX.md` regen for this report (`python3
  scripts/status-index.py`) and the `--check` gate.

## d) What went wrong

- **My Go edits lost their narrative.** I edited four files and ran
  gates before committing; the auto-commit daemon landed them as two
  `chore: auto-commit` commits. AGENTS.md says stage + commit in the
  SAME call as the edit/verification; I did not. The changelog line
  still documents the change, but `git log` on those files shows no
  reason.
- **Three wasted tool rounds on my own tooling:** `nix develop -c go
  list` printed the devshell banner and swallowed the module dir; the
  tool shell mis-globs `!lars!artmann` paths; a `sed` expression with a
  stray quote aborted a pipeline. The fix each time was a script file
  with `bash -n`-safe quoting — hygiene rule (b), applied late.
- **A malformed first edit attempt** (edit before View) was refused by
  the tool; no damage.
- **erraudit invocation guessed twice** (`--max ./internal/app/`,
  `lint ./internal/app/`) before using the owning step
  (`buildflow -s erraudit`), which is what the buildflow skill says to
  do first.

## e) What we should improve

- **The standalone oracle drift is invisible to CI.** BuildFlow runs the
  embedded v4.21.0 analyzer; the standalone binary already carries F033
  and the moved F009. Nothing in the repo diffs the two, so the next
  BuildFlow bump changes the count silently. The pin note catches it
  only if someone reads it.
- **erraudit reports 34 `stdlib_constructor` warnings that AGENTS.md
  calls "CLEAN (2026-10-27)".** Pre-existing and not caused by this
  session, but the doc claim and the tool disagree — a docs-health VERIFY
  item, not re-litigated here.
- **BuildFlow preflight warned** during the run: state DB 1.29 GB (GC
  pending) and an io-history ratchet (13 files hashed vs median 2).
  Neither affects the verdict; both are BuildFlow-side housekeeping.
- **Keep-visible rulings live only in a YAML comment block.** There is no
  machine-checked link between a finding id and its ruling; the only
  guard is a human comparing a count.
- **Dead directives accumulate silently under the embedded analyzer**
  (it reports `suppressed: 0` and no staleness). Two survived since
  2026-10; only the standalone `--fail-on-stale-suppressions` sees them.

## f) Next (ranked)

1. Push the 13 commits when the bar is yours to invoke; read the CI
   verdict via `scripts/ci-verdict.sh`.
2. Regen `docs/status/INDEX.md`; confirm it passes `--check`.
3. Decide F033's long-term home: per-site directive (now) or a
   `rules.disable` entry in `.cqrs-lint.json` with a machine-readable
   reason.
4. Thread the configured location into `server.Deps` and clear the
   Reports C014.
5. Add a short intent comment at the `dedup.go` sweep ticker naming the
   F009 ruling.
6. Add a periodic oracle diff (standalone vs embedded cqrs-lint counts)
   to the watch lane.
7. Re-measure the erraudit claim in AGENTS.md against the live 34.
8. Triage the 30 `stdlib_constructor` erraudit warnings or baseline
   them with reasons.
9. Triage the 2 `deferred_close_ignored` erraudit warnings.
10. Triage the 2 `generic_return` erraudit warnings.
11. Run a FULL `buildflow` (no result cache) on this tree to confirm no
    other step moved.
12. Run `nix flake check` once the tree is pushed.
13. Check `.docs-gates.json` `max_unarchived` (pin 74; now 76 reports in
    `docs/status/` counting `r`?) — this report may cross the cadence
    ratchet; drain or re-measure.
14. Run `scripts/docs-gates.sh --check` after this report lands.
15. Run `scripts/audit-verify.sh` — several `docs/review/libs/*.md`
    reports cite the cqrs-lint counts.
16. Drop the embedded-only F005 keep-visible line at the next BuildFlow
    bump.
17. At that bump, re-measure both counts and re-pin.
18. Run `cqrs-lint policy` / `cqrs-lint doctor` after the bump to
    confirm no new locked-rule violation.
19. Give the keep-visible set a machine-readable home (a checked table
    of rule + site + ruling).
20. Run `cqrs-lint --fail-on-stale-suppressions` over the other C009 /
    C023 directives periodically.
21. Owner call: adopt the `scheduling` module for the dedup sweep, or
    waive it in writing (F009 stays armed until then).
22. Owner call: F021 — merge folds or record the decomposition ruling
    per query.
23. Owner call: E023 — keep visible or move to `rules.disable` with the
    D2 ruling as reason.
24. Owner call: retire the `time.Local` global for an injected
    location (C014 root cause).
25. Purge/VACUUM the BuildFlow state DB per the preflight warning.
26. Investigate the io-history ratchet warning with `--profile-io`.
27. Commit Go edits in the same call as their verification (process,
    no code).
28. Decide on `scripts/tmp-vm-probe-run.sh` (untracked, not mine).
29. Check whether the cqrs-lint section of
    `docs/status/2026-11-11_00-36_cqrs-lint-186-to-12-triage.md` needs
    a pointer to this re-pin.
30. Confirm the stack browser E2E needs nothing (no served markup
    changed — expected none).

## g) Questions I cannot answer myself

1. **F033:** keep the per-site directive at `BuildCatalog`, or make the
   seam-only ruling a project-wide `rules.disable` entry?
2. **F009:** is the in-process dedup/visibility poll a permanent
   declination of the `scheduling` module, or should adoption be planned?
3. **Push:** the 13 unpushed commits start with another session's — do
   you want me to push, or leave it to the daemon?

## Snapshot

- HEAD `8a5737bb`, `origin/main` `44a7a600`, 13 ahead, CI: no run.
- Working tree: clean except untracked `scripts/tmp-vm-probe-run.sh`
  (not this session's).
- Scratch worktree `/tmp/wp-cqrs-probe`: removed. Temp files under
  `/tmp` (`cqrs-standalone*.txt`, `embedded.json`, `err*.json`,
  `docedit.py`, `verify.sh`, `findcat.sh`): left, harmless.
