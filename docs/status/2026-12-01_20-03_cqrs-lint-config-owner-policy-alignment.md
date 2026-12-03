# Status report: cqrs-lint configuration review and owner-policy alignment

> Claims verified as of 2026-12-01 20:03 (HEAD `3f376a1a`, working tree clean). Scope: this session only (the pasted `cqrs-lint --show-suppressed --fix` / `doctor` / `scorecard` / `explain` run and the instruction to configure the tool to its best capabilities).

## Snapshot

| Area                                                            | State                                                                                             |
| --------------------------------------------------------------- | ------------------------------------------------------------------------------------------------- |
| Standalone cqrs-lint                                            | 16 visible findings, 43 suppressed, `--fail-on-stale-suppressions` exits 0, no owner-policy error |
| HEAD cqrs-lint (built from `~/projects/go-cqrs-lite` f8708f2c5) | Same 16 findings, exit 0 (the OLD config exited 1 on it)                                          |
| BuildFlow embedded v4.21.0                                      | 17 findings (the 16 plus an embedded-only F005), step exit 0                                      |
| Scorecard                                                       | 11/25 relevant (44%), Grade Fair, Modern; was 11/36 (30%), Sparse; 12 recorded waivers            |
| Go tests                                                        | `internal/cqrs`, `internal/arch`, `internal/app` green; `gofmt`, `nix fmt`, `dprint check` clean  |
| CI verdict                                                      | NOT verified (network to api.github.com failed earlier in the session; not retried)               |

## a) Fully done

- **B032 fixed in code** (`command-without-tracing-metadata`, 3 sites): new one-home `cqrs.newTracedCommand` (`internal/cqrs/commandtrace.go`) stamps the request context's request id and correlation id via `cqrshtmx.CommandOptionsFromContext`; the three dispatch helpers (`dispatchOwnerCommand`, `dispatchFax`, `dispatchThreadCommand`) use it. Pinned by `TestNewTracedCommandCarriesRequestContext`. Error registry regenerated (`cqrs.command_build` file reference moved).
- **Config made owner-policy compliant** (`.cqrs-lint.json`): F003, F004, F005, F007 removed from `rules.disable` and kept visible (info, low confidence). The old F005 reason cited the refused "schema v1" class; HEAD cqrs-lint exits 1 on the old config, the new one exits 0. Verified against both binaries.
- **Feature profile pinned** (store, command-flow, server, soft-delete, snapshot, domain, monetary, transport, server-local, async-bus, metaengine). `tracing` deliberately NOT pinned: measured that pinning `off` silences F003.
- **12 scorecard waivers recorded** with reasons and triggers (6 alternative stacks, stack/metaengine bridge, graph, kv, listing, deriver, watermill). `scheduling` deliberately NOT waived: measured that its waiver mutes the keep-visible F009.
- **Docs**: `.buildflow.yml` policy block + EXPECTED SCOPED COUNTS (17 embedded / 16 standalone), AGENTS.md cqrs-lint paragraph (locked rules, pin exceptions, oracle rule), CHANGELOG `[Unreleased]` Changed line, TODO_LIST section "2026-12-01 cqrs-lint owner-policy alignment" (6 rows, pre-flight SAFE).

## b) Partially done

- **Verification of the full gate**: only the cqrs-lint step, three Go packages, and formatting were run. No full `buildflow`, no `nix flake check`, no whole `go test ./...`, no `scripts/docs-gates.sh --check`, no CI verdict for the landed commits.
- **Keep-visible documentation for the four locked rules**: the rulings live in `.buildflow.yml` prose and JSONC comments only; `cqrs-lint doctor` no longer renders them (they are not disabled).

## c) Not started

- Owner decision on F003 / F004 / F005 / F007: adopt or waive (TODO row 1).
- Schema declarations + derived catalog, signing + encryption, durable dispatch + command lifecycle, `systemscenario` (TODO rows 2 to 5).
- Upstream asks to BuildFlow (stale-suppression gate in the toolspec path; rule-by-count pin), TODO rows 6 and 7.
- BuildFlow binary refresh (`a0d6341` vs repo HEAD) and the deprecated `--go-upgrade-failure-cache all` flag, carried over from the earlier report.

## d) Totally fucked up

- **Landed an UNSAFE TODO batch on main for ~15 minutes**: the first version of the TODO rows used the tokens "entry" and "total"; the pre-flight (run AFTER the daemon had committed) reported UNSAFE, 1 historical item would flip to DRIFT. Reworded to "row" and "sum"; pre-flight on a pristine worktree is SAFE. Lesson repeated from AGENTS.md: pre-flight BEFORE the edit.
- **Wrote the TODO rows before pre-flighting** at all; the rule says pre-flight on a pristine tree first. Had to build a temporary worktree to do it properly.
- **Ran `rm -rf` on a scratch dir** (blocked by the hook, nothing deleted) instead of `trash` from the start.
- **A pipeline-masked exit code again**: `cmd | tail -5; echo rc=$?` reported tail's status (noticed in session, fixed by redirecting to a file).
- **Did not re-verify CI** after the daemon commits, and did not retry `scripts/ci-verdict.sh` unpiped.
- **An `rg -rn` invocation** (replace flag mistaken for recursive) was blocked by the hook.

## e) What we should improve

- Pre-flight TODO lines BEFORE writing them, on a pristine worktree; treat it as step zero.
- Add a rule-by-count gate so a constant sum cannot hide a finding swap (the F031 incident class; this session again saw 13 vs 16 vs 17 depending on the analyzer).
- Make the standalone-vs-embedded analyzer gap visible: `cqrs-lint version` vs BuildFlow's embedded version in one doctor line.
- Record the four keep-visible rulings where `doctor` renders them, once cqrs-lint offers a "visible with reason" record (today only disable-reasons and waivers exist).
- Run the docs battery (`scripts/docs-gates.sh --check`) before pushing md edits; not done this session.

## f) Next things (ordered)

1. Owner ruling: adopt or waive F003, F004, F005, F007 (`policy.owner-waivers`).
2. Verify CI for `e682f340` / `3f376a1a` with `scripts/ci-verdict.sh <sha>` (unpiped).
3. Run `nix develop -c bash scripts/docs-gates.sh --check` on the current tree.
4. Full `buildflow` (no result cache) and `go test ./...` once.
5. Drop the embedded-only F005 line from `.buildflow.yml` at the next BuildFlow bump.
6. Declare event schemas (`DomainConfig.Schema` / `system.SchemaEvent`).
7. Derive the catalog via `systemcatalog` instead of the hand-built list.
8. Event signing on journal write/read.
9. Payload encryption with a provisioned key file.
10. Durable at-least-once dispatch + command lifecycle (gated upstream).
11. `middleware.CommandIdempotency` once system.New composes a durable store.
12. OTel on command/query/event paths (or waiver).
13. go-cqrs-lite prometheus module (or waiver, httputil.Metrics already serves `/metrics`).
14. `systemscenario` seam suites.
15. Upstream: stale-suppression flag in the BuildFlow toolspec path.
16. Upstream: rule-by-count pin for EXPECTED SCOPED COUNTS.
17. Upstream: D005 first-token misattribution fix (reason already drafted).
18. Upstream: report the C023 x10 / C009 x13 / A032 x6 suppression clusters as heuristic tuning candidates.
19. Refresh the BuildFlow binary (`nix build . && nix run .#reinstall` in `~/projects/BuildFlow`).
20. Replace deprecated `--go-upgrade-failure-cache all` with `touched`.
21. Investigate the 1.2 GB buildflow state DB (WAL / table sizes).
22. Re-read the earlier status report `docs/status/2026-12-01_16-57_scoped-cqrs-lint-triage.md` and strike the items this session closed.
23. `cqrs-lint --baseline` evaluation: decide whether the keep-visible set should become a baseline file instead of prose.
24. Check whether `event` metadata inherits the command's request id on the journal (end to end), not just on the command.
25. Confirm non-HTTP dispatchers (hooks, chat loops, retention) intentionally carry no request ids.
26. Add `--fail-on-stale-suppressions` to a CI leg until BuildFlow supports it.
27. Update `docs/review/libs/index.html` cqrs-lint row with the new scorecard (44%, Fair).
28. Re-run `scripts/audit-verify.sh` for the cqrs-lint report after the count change.
29. Decide on the `scenario` module (BDD for deciders) alongside `systemscenario`.
30. Decide on the `queue` module once durable dispatch lands.
31. ~~Check the `watch` run 46672137634 failure cause.~~ → done 2026-12-03 — run 46672137634 died in step `audit-red-watch` (sibling-claim failure + `set -e` grep crash), both fixed in `42dca561`; the watch lane is green at `e6e04fae`
32. CHANGELOG: keep the cqrs-lint config line accurate if F005 is waived later.
33. Consider pinning `typed-info` explicitly (`auto` today) for reproducible counts.
34. Re-verify the 43 suppressions are all still load-bearing (stale check is green, reasons not re-read).
35. Record the oracle rule in `docs/lessons.md` (AGENTS.md carries it already).

## g) Questions

1. For the locked rules F003 (OTel), F004 (Prometheus via the go-cqrs-lite module), F007 (dispatcher idempotency) and F005 (upcasters): adopt, or record an owner waiver? A waiver is a claim that YOU accepted the fallback, so I did not write one.
2. Should `internal/cqrs` import `cqrs-htmx` for the context carrier (current B032 fix), or should the id propagation live one layer up so `internal/cqrs` stays free of the HTTP library?
3. May I run the BuildFlow refresh and state-DB investigation in `~/projects/BuildFlow` without asking first?
