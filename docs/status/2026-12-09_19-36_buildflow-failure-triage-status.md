# Buildflow failure triage — status

> claims verified as of 19:36 CET, 2026-12-09 (HEAD `dff8dda4`)

Scope: one `buildflow --fix --build-mode=full` run (12:35, exit 69) and its
14:00 rerun (exit 69) in this repo. Only that work is reported here.

## The run's three failures

| Step                                                            | Cause                                                                       | State                                                                                                                                                                                                                |
| --------------------------------------------------------------- | --------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `nix-build` + `prettier-format` (+ cascaded `nix-build-verify`) | `login.css` and `tw.css` committed non-prettier bytes in `e705ea98` (15:29) | GREEN at HEAD: another session rebuilt them at 15:38; `scripts/format-check.sh` exit 0 on the derivation `ffdirgi3d…`                                                                                                |
| `nix-hash-fix` (error)                                          | stale FOD hash for the pinned templ module (`nix/packages.nix` line 39/41)  | GREEN: `buildflow -s nix-hash-fix` exit 0 at HEAD                                                                                                                                                                    |
| `go-structure-linter` (error)                                   | `AGENTS.md` over the 220-line cap                                           | DONE: header line "Capped at 377 lines" and the H1 removed; 218 lines; linter green with `BUILDFLOW_NO_RESULT_CACHE=1`, `dprint check` and `TestAgentsMdStaysReadable` green; daemon-committed in `bea49851` (16:11) |

## a) Fully done

- All three failing steps verified green individually at HEAD (16:19).
- The false 377-line claim is gone from `AGENTS.md`. BuildFlow lowered the
  cap to 220 on 2026-10-06 (`discovery/doctor/checks/agents_md.go:15-19`),
  so commit `b385ddc1` (2026-12-08) wrote a wrong number into the header.

## b) Partially done

- **Findings classification.** The remaining-finding tools (`art-dupl`,
  `branching-flow`, `erraudit`, `go-auto-upgrade`, `jscpd`, `cqrs-lint`,
  `nix-checker`, `io-surface`, `vulture`, `mypy-check`, `bandit-check`,
  `todo-check`) were matched against the rulings in `AGENTS.md` by count
  and memory only. I did not open `--format finding` for any of them.
- **The docs gate.** I saw `dprint check` fail on
  `docs/status/2026-12-09_16-16_sidebar-phone-area-status.md` (another
  session's file). I did not read the buildflow `docs-gates` errors
  (freshness, audit-all, cadence) in full, so I cannot say that file
  explains all three.

## c) Not started

- A full `buildflow --build-mode=full` rerun after the fixes. The whole-run
  verdict is inferred from three scoped runs, not measured.
- The run's repair-phase rewrites DID land through the daemon, against the
  repo's "dependency bumps do not ride the daemon" rule: `flake.lock` in
  `5a8c097e` (12:40) and `nix/packages.nix` in `0d4e3b33` (14:05),
  `9f1d9165` (14:08) and `0454c79b` (14:39). No `go.sum` commit in that
  window. The last one carries the current, green hash; the two before it
  were the blank/stale-hash window. Nobody checked CI for those commits.
- Reinstalling the stale `buildflow` binary (`6287ca2`, behind its repo).
- The same false 377 number in
  `docs/planning/2026-12-09_00-24_SUPERB-python-to-go-scripts.md` (F13).
  Left alone: another session's doc, written today.

## d) Went wrong

- **A wrong diagnosis was published, then corrected in the same session.**
  I first removed one line to reach 220 and reported it as a fix. The
  linter counts the trailing newline, so it still reported 221. Caught by
  the re-run, fixed by removing the H1 too.
- **A 12-minute foreground step.** `buildflow -s nix-hash-fix` plus
  `-s go-structure-linter` took 12m24s and was pushed to background by the
  timeout, not by me. The scoped hash step alone took ~25 s in the earlier
  run's numbers; the slowness was machine load, and I did not measure
  before waiting.
- **No whole-run proof.** I declared two failures "green" from scoped
  steps. The CSS verdict rests on `scripts/format-check.sh`, which is the
  documented authority for the format check, not for `nix build .#webphone`.

## e) What to improve

- **Ratchet `AGENTS.md` below the cap.** At 218/220 the next two-line rule
  addition reds main again. The right fix is a carve train (the
  `scripts/agents-md-carve-check.sh` no-loss proof), not another line
  removal. Line 12 alone is 9.6 KB.
- **Stop writing tool caps into `AGENTS.md`.** The cap lives in BuildFlow
  and drifted twice (220 → claimed 377 → 220). A pointer is enough, or
  nothing: the linter is self-describing.
- **The auto-fix run is not safe as a habit in this repo.** `--fix` in full
  mode rewrites `go.sum` and `flake.lock` under a daemon that commits and
  pushes every few minutes. That is the documented "dependency bumps do not
  ride the daemon" rule being broken by a tool invocation.
- **`nix-hash-fix` retry stats are misleading here.** "failed 29/33, 0/5
  recovered" was printed while the step's real state was a deterministic
  stale hash. Worth a look in BuildFlow (not verified as a bug).
- **The docs battery needs a dprint-clean report at birth.** Two sessions
  today (16:16, and mine) landed reports into a gate that formats markdown.
  Writing the report and running `dprint fmt` on it should be one step.

## f) Next (ranked)

1. Run `buildflow --build-mode=full` once, no `--fix`, and read the verdict.
2. Read the CI verdict for `5a8c097e`, `0d4e3b33`, `9f1d9165`
   (`scripts/ci-verdict.sh <sha>`): the hash was stale across three pushes.
3. Run the docs battery (`scripts/docs-gates.sh --check`) and read the
   three `docs-gates` errors in full.
4. Fix the 377 claim in the python-to-go plan (F13) once its session is idle.
5. Reinstall `buildflow` from its repo HEAD; re-run `-s go-structure-linter`.
6. Carve `AGENTS.md`: move the line-12 fleet-audit evidence to
   `docs/evidence/`, prove with `agents-md-carve-check.sh`, target ≤ 200.
7. `todo-check` critical finding at `internal/arch/agentsmd_size_test.go:13`
   (a comment that reads as a TODO): reword or annotate.
8. `internal/server/openapi_golden_test.go`: move the golden into `testdata/`.
9. `nix/packages.nix`: line 41 hash flagged as duplicating line 39 (issue
   #55 shape): confirm the templ `src.hash` / `vendorHash` pair is intended.
10. `erraudit` 34: re-read with `--format finding`; the AGENTS.md says
    `--max` is clean, so either the baseline moved or the binary did.
11. `cqrs-lint` 14: AGENTS.md pins 14 under the embedded v4.21.0 analyzer;
    confirm the count is the pinned one and nothing new joined.
12. `go-auto-upgrade` 89: triage the one warning-class item
    (`internal/config/numbers_test.go:125`, `omitempty` vs `omitempty`/`omitzero`).
13. Decide on `samber/lo`: add to `go.mod` or suppress the withheld-rewrite
    warnings (6 files).
14. `mypy-check` 5 in `scripts/workflow-e2e.py`: fix the two `dict()` arg
    types and the `str | None` return.
15. `vulture` 30: real dead code or `# noqa`-class annotations; `scripts/ui-capture.py:623` shadows the builtin `format`.
16. `jscpd` 15: the island `calls-*` test files share 20-44 line blocks;
    extract into `island-tests/helpers.mjs`.
17. `art-dupl` 249: confirm they are all in `.art-dupl-baseline.json` via the
    CI-pinned `v0.7.2 check . -t 1`.
18. `io-surface` 7: write site rulings (attachments are per-file by nature).
19. `bandit-check` 15: `assert` in `scripts/check-catalog-contract.py`; move
    to explicit raises or a file-level `nosec`.
20. `branching-flow` 87: unchanged corpus; nothing to do until the sweep
    date (next 2026-12-08 per AGENTS.md: overdue).
21. Re-measure erraudit tiers 1+2 (same overdue date).
22. Add `prettier` to `devShells.default` (the run warns it falls back to
    `nix run nixpkgs#prettier` without project deps).
23. VACUUM the 1.3 GB buildflow state DB once no buildflow process runs.
24. Check `ci-verdict.sh` for the current HEAD; the 12:35/14:00 runs do not
    say whether main is red in CI.
25. Confirm the concurrent session's status report (16:16) got dprint-formatted
    and indexed before its push.
26. `nix-checker`: decide whether `vendorHash` moves to its own file (info).
27. `gomod-freshness` timed out at 20 s in the first run: re-check with
    `buildflow doctor` when the machine is idle.
28. Consider a `red-window`/CI note: if the CSS bytes reded `format` in CI
    between 15:29 and 15:38, that is a documented red window, not a flake.
29. Record in `docs/lessons.md`: "the structure linter counts the trailing
    newline; `wc -l` must read cap−1".
30. Consider dropping `--fix` from routine full runs in this repo; reserve it
    for a deliberate deps train.

## g) Questions I cannot answer myself

1. Should `--fix --build-mode=full` be a routine command in this repo at all,
   given it rewrites `go.sum` and `flake.lock` under the auto-push daemon?
2. Is the `AGENTS.md` carve (item 6) wanted now, or is 218/220 acceptable
   until the next rule lands?
3. The 16:16 sidebar/phone-area session owns a red docs-format file: should I
   format it for them, or leave it under the fix-forward protocol?
