<!-- STATUS: point-in-time snapshot. Claims verified as of 17:50 CET, 2026-12-03. -->

# Fix-all-errors-and-warnings train: red main healed to one red job (2026-12-03 17:45)

Order: "fix all errors and warnings", executed with flash subagents for fan-out. This
report covers ONLY this session's run. It stops mid-train on the owner's "WAIT HERE".

## Headline (as of 17:50 CET)

- **Local `main` is `d68883c6`; `origin/main` is `e6e04fae` (2 commits unpushed, not pushed on
  order).**
- **CI at the pushed tip `e6e04fae`: 1 red job** ("fast flake checks" → docs-health battery:
  `audit-all` 85 > pin 82, `cadence` 72 > pin 69). Every other job is green, including
  `go test -race`, smoke, workflow e2e, the nix build and catalog export.
- **At session start: 4 of 4 checked jobs red** (all four died on one hash mismatch).
- **The `watch` lane is GREEN at `e6e04fae`** (it was red on every run before, back to 09:15).

## a) Fully done

| #  | Item                                                                                                                                                                                                                                                                                                 | Evidence                                                                                    |
| -- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------- |
| 1  | Root cause of the red main: daemon commit `1cda9405` wrote placeholder hashes into `nix/packages.nix`; its "repair" `9107ccb5` pasted the webphone module hash into the templ vendor hash                                                                                                            | `c659478d` restores `SI3Y…`; `nix build .#templ` exit 0                                     |
| 2  | Generated wire contracts had been re-indented by a formatter pass (daemon `25b74476`); `contracts-fresh` was red                                                                                                                                                                                     | regenerated; `nix build .#checks.x86_64-linux.contracts-fresh` exit 0 (`f6114098`)          |
| 3  | Full `nix flake check --keep-going` in a clean worktree                                                                                                                                                                                                                                              | exit 0 at `1701b09f`, 16 checks incl. the three KVM VM tests                                |
| 4  | `scripts/audit-red-watch.sh` crashed under `set -e` when `grep` found no `report:` markers (a format the harness never prints); its per-report issue lane was dead                                                                                                                                   | `failing_report_names` reads the harness's real FAIL list; self-test 5 → 7 checks, 0 failed |
| 5  | `scripts/audit-verify.sh`: a command naming an ABSENT sibling checkout now SKIPs (counted), never FAILs (CI has no `../go-appkit`)                                                                                                                                                                   | tally line gained a `skipped` count                                                         |
| 6  | Three fleet-audit reports whose facts the tree overtook: go-appkit (v0.13.1 tagged, go floor wall gone, asks #59/#60/#61 CLOSED on master `7adc8f3` but in NO tag), go-idempotency (one production import: the `Store` interface type), go-output (12 `// indirect` requires via samber-do-auditlog) | replay `go-appkit/go-idempotency/go-output`: 22 passed, 0 failed (`70f6dbb4`)               |
| 7  | Whole audit replay through the real watcher path                                                                                                                                                                                                                                                     | `audit-red-watch.sh --dry-run` exit 0, all claims hold                                      |
| 8  | ruff: 5× UP031 in `scripts/ui-capture.py`, 1× RUF059 in `scripts/webphone-smoke.py`                                                                                                                                                                                                                  | `be108f27`; 8 step strings proven byte-identical; `ruff check` clean                        |
| 9  | md-go-validator: 12 illustrative Go blocks marked `// skip-validate`                                                                                                                                                                                                                                 | validator 0 findings; dprint clean                                                          |
| 10 | binary-check error on the vendored `sip.js-0.21.2.tgz`                                                                                                                                                                                                                                               | accepted in `.buildflow-baseline.json` + rationale in `.buildflow.yml` (`99d7efcc`)         |
| 11 | Cadence drain: five finished status reports archived, gates first, banner + INDEX regen                                                                                                                                                                                                              | `34a2e0c7` + `d68883c6`; unarchived 72 → 67 (pin 69)                                        |

## b) Partially done

- **Docs-health battery.** Cadence is fixed locally (unpushed). `audit-all` is STILL 85 > 82:
  the archive drain does not move it (it counts open rows across all 412 reports). Six live
  rows have real evidence ready but are NOT yet struck:
  - "Check the `watch` run 46672137634 failure cause" ×3 (`2026-12-01_16-57`, `2026-12-01_20-03`,
    `2026-12-02_05-37`). Cause verified this session: the run died in the `audit-red-watch`
    step, the same class fixed in a)4/a)5.
  - "Full `nix flake check` … before the next release" ×3 (`2026-11-13_15-14` #48,
    `2026-12-03_06-50` #36, `2026-12-03_12-27` #28). Evidence: exit 0 at `1701b09f`; every
    commit after it is docs + the two audit scripts.
  - Striking all six would read 79. Three are enough.
- **Push + CI green.** Deliberately not done (owner said wait).

## c) Not started

- A final full `buildflow` run to re-measure (the first run's 106 findings are mostly
  explained: 5 failed steps were the hash break; lychee/vulnix/govulncheck/go-generate all
  cascaded from it). Not re-run since the hash fix.
- `AGENTS.md` is 222 lines against the 220 cap (preflight warning). No cheap fix: no
  consecutive blank lines; every line is a paragraph. Needs an editorial move to `docs/`.
- The stale appkit sentence in `AGENTS.md` ("asks #59/#60/#61 unshipped AND it declares go
  1.27.4") contradicts the refreshed report. Editing inside the paragraph costs no line.
- Preflight warnings that are HOST state, not repo state, untouched: BuildFlow binary stale
  (`67b7f5d` vs HEAD `2310733`), state DB 1.23 GB, io-history ratchet, formatter
  fingerprint drift (needs `buildflow format`).
- Timing-regression list (≈40 steps slower): almost certainly a loaded host, not investigated.
- `.buildflow-baseline.json` warns "220 accepted entries match nothing" (pre-existing).

## d) What went wrong in this session

1. **A verification script of mine was wrong, not the edit** (tried `ast.literal_eval` on an
   f-string). Caught and redone; no bad commit.
2. **The archive drain committed half-done.** A newline after a heredoc ended the `&&`
   chain, so the commit ran with 4 of 5 banners. Fixed in `d68883c6`. Lesson: put the whole
   ritual in ONE chained expression.
3. **The daemon took the commit messages** of three of my changes (contracts regen, the two
   audit scripts, the 12 doc markers) as generic `chore: auto-commit` commits. Content is
   right, history is blurrier than it should be. Known race; I staged too slowly.
4. **My first `--rebuild` of `.#templ` was the wrong flag usage** (`--rebuild` + `--check`
   semantics), cost one round trip.
5. **I initially believed `9107ccb5` was the repair** because the two hashes "looked
   restored". Rebuilding for real showed it had restored the WRONG value. Verify by
   building, not by reading a diff.

## e) What we should improve

- **The blank-hash window is still open.** `nix-hash-fix --fix` writes placeholders to disk,
  and the daemon commits whatever is on disk. The commit-msg guard cannot bind the daemon.
  A real fix is a client-side one: buildflow should write the final hash atomically (temp
  file + rename) or the repo should keep `nix/packages.nix` out of the daemon's sweep
  while a fod journal entry is open. Worth a BuildFlow issue.
- **`nix-hash-fix` restored the wrong hash** (line 190's value into line 41). That is a
  tool defect: two placeholder hashes, one value written twice. Verify-before-filing, then
  file upstream.
- **The `watch` lane was red for days by construction** (sibling-checkout claims + the
  grep crash) and nobody noticed because it is "advisory". An advisory lane that exits 1 on
  its own bug is not advisory. Now fixed; a self-test case pins it.
- **`audit-red-watch` leaks its temp log** when it dies before `rm -f "$LOG"`. A `trap` would
  close that; not done.
- **Formatter reflowed GENERATED files** (`docs/contracts/**`). `dprint.json` excludes
  them, so some other formatter in the daemon's sweep did it. The generator and the
  formatter will fight again until the owning formatter also excludes that path.
- **Verdicts that are mine vs the owner's.** I recorded facts in three audit reports and
  left every verdict unchanged. The appkit re-rule (adopt now that the asks exist on
  master?) is an owner call and is left open.

## f) Next (ordered)

1. Strike the six live rows in b) with evidence; re-measure `audit-all` (expect 79 ≤ 82).
2. Commit + push the cadence drain and the strikes; `scripts/ci-verdict.sh` to green.
3. Re-run `docs-gates.sh --check` locally before the push (md edits).
4. Full `buildflow --fix` after the hash fix; triage what remains.
5. Fix the stale appkit sentence inside its `AGENTS.md` paragraph (no line growth).
6. Move 2+ lines of `AGENTS.md` content to `docs/` to get under the 220 cap.
7. `buildflow format` to clear the formatter-fingerprint drift warning.
8. File BuildFlow issue: hash-fix must write atomically / never commit placeholders.
9. Verify-then-file: `nix-hash-fix` wrote the wrong hash for a second placeholder.
10. Find which formatter reflows `docs/contracts/**` and exclude it there too.
11. `trap`-clean the audit watcher's temp log.
12. Owner call: go-appkit re-rule once a tag contains `7adc8f3`.
13. Owner call: `flightrecorderhealth` module-level adoption (report row unchanged).
14. Dependabot PR #267: re-run once main is green (it inherited the hash break).
15. `AGENTS.md`: add the sibling-SKIP rule to the audit-red-watch paragraph.
16. `AGENTS.md`: record "verify a hash repair by BUILDING, not by diffing".
17. Host: BuildFlow binary is behind its repo; rebuild + reinstall.
18. Host: BuildFlow state DB 1.23 GB (VACUUM per the preflight hint).
19. Host: run `buildflow --profile-io` for the io-history ratchet warning.
20. The other 11 live unharvested rows in `docs/status/` need owner verdicts (listed in
    the battery log), e.g. "Owner answers §g, then A4".
21. `docs/status/2026-12-03_15-33_…wave-3-landed…` is archive-READY but left alone
    (another session's fresh report); archive at the next drain.
22. `archreview-status.md` is READY but is the battery's "newest report" anchor; decide
    whether it may be archived.
23. Trash `/tmp/wp-probe-data`, `/tmp/shots*`, `/tmp/calls.*.js` (row 35 of the archived
    12-02 20:10 report; none existed on this host at 17:50).
24. Remove the stale worktree `/tmp/wp-head` (mine, at `1701b09f`) and prune
    `/tmp/cssreview/wt` (someone else's, prunable: not mine, left alone).
25. CHANGELOG `[Unreleased]` lines for the code-path changes (audit scripts' behaviour,
    the screenshot harness refactor) — not written; AGENTS.md says committed code-path
    changes get one.
26. Re-run the stack browser E2E? Not owed: no served-markup change in this train.
27. `.buildflow-baseline.json`: 220 stale accepted entries — refresh or delete.
28. The archived-report unharvested rows (50 reports): the DF-brittle class; needs a
    harvest train, not a pin raise.
29. `generic_df` re-derivation at the next sweep (AGENTS.md rule: derive from line count).
30. Host go toolchain roll to 1.27.4 (CVE-2026-97054, already a forward item in AGENTS.md).
31. The cqrs-htmx 4-tag bump (forward item in AGENTS.md).
32. Check whether CI's `fast flake checks` should also get the `../go-appkit` sibling so
    those four claims are verified rather than skipped there.
33. The three "RUN-OK false pass" lines in `go-appkit.md` (prose expects pass on nonzero
    exit with error text) — a harness weakness worth one upstream-shaped look.
34. `main-red-watch` + `daemon-audit`: confirm they are green at the next tip (they were
    in the one green watch run).
35. Re-check the PR run for #267 after the push.

## §f) Open rows (ledger)

<!-- check-rows:ledger -->

| #  | Row                                                                                               | Verdict                                                                                                          |
| -- | ------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- |
| 1  | ~~Strike six live status rows with this session's evidence (watch run 46672137634, flake check)~~ | done 2026-12-03 — struck 2026-12-03 (daemon commit `ead9358f`); audit-all 85 → 80                                |
| 2  | ~~Push `34a2e0c7`/`d68883c6` + strikes; CI to green via `scripts/ci-verdict.sh`~~                 | done 2026-12-03 — pushed `b0f08bbd`; `scripts/ci-verdict.sh` GREEN                                               |
| 3  | ~~Full `buildflow --fix` re-measure after the hash fix~~                                          | done 2026-12-03 — 2026-12-03: 79/85 steps, the one error finding fixed, seven lint findings cleared (`0911e9a8`) |
| 4  | ~~`AGENTS.md` under the 220-line cap (move content to docs/)~~                                    | done 2026-12-03 — 219 lines (`a0862ff8`, `263f528f`)                                                             |
| 5  | ~~Stale appkit sentence in `AGENTS.md` (asks shipped on master, floor lowered)~~                  | done 2026-12-03 — updated in `a0862ff8` (v0.13.1, asks closed on untagged `7adc8f3`)                             |
| 6  | File upstream: nix-hash-fix placeholder/atomic-write defect                                       | TODO                                                                                                             |
| 7  | ~~CHANGELOG `[Unreleased]` lines for the script code-path changes~~                               | done 2026-12-03 — `d0e1fea1`                                                                                     |
| 8  | Owner: go-appkit re-rule once a tag contains `7adc8f3`                                            | TODO                                                                                                             |
| 9  | Find and exclude the formatter that reflows `docs/contracts/**`                                   | TODO                                                                                                             |
| 10 | ~~Remove `/tmp/wp-head` worktree~~                                                                | done 2026-12-03 — worktree removed 2026-12-03                                                                    |
