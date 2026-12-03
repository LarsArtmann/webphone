<!-- STATUS: point-in-time snapshot. Claims verified as of 05:35 CET, 2026-12-03. -->

# Leverage train: cheap-wins pass status (2026-12-03 05:35)

Scope: the follow-up pass over the 19:09 report's "next" list (items
3, 4, 8, 25, 27, 33, 35, 37, 40–43, 50), run on the instruction to
execute and verify step by step. Covers ONLY this session's work
(≈19:15 on 2026-12-02 to 05:35) and what it noticed on the way.

**Verified at 05:35 CET 2026-12-03**: local `main` at `6c2d216e`
(the daemon pushes within minutes; `origin/main` was at `716ec2bf` at
05:30). CI workflow `CI` is **RED on every tip since `6ad835ae`** (last
green `f68cf4c6`): the one failing job is `fast flake checks`, and the
one failing gate inside it is docs-gates **cadence** (unarchived status
reports past the pin of 69). `go test -race`, smoke, workflow e2e, the
nix build, art-dupl and the catalog job are green on the same tips. The
working tree carries files of the OTHER session only
(`internal/config/config.go`, `numbers.go`, `domain/numberindex*.go`,
its 20:10 status report); none of mine.

## a) Fully done

| Item (19:09 list)               | What landed                                                                                                                                                                                                                                                   | Pin / evidence                                                    |
| ------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------- |
| 3 T07 trap at the dispatch seam | `TestHardenedSystemAnswersDuplicateForKeyedReplay`: a keyed command dispatched twice through the BOOTED system's hardened dispatcher answers `ErrDuplicate` on replay                                                                                         | `d81f5138` + `a305b0b3`; passes plain and `-race`                 |
| 4 / T12 S4 scorecard row        | `docs/review/libs/index.html` go-cqrs-lite cell: direct ×16, current pins, note on the 2026-12-02 adoption; mirror paragraph in `go-cqrs-lite.md` § Index-cell adjudications. Score 96 carried unchanged (re-measure owed)                                    | `54c0b9b9`; no JSON scorecard file exists in the corpus (checked) |
| 8 FEATURES rows                 | "Hardened command dispatch" + "CQRS observability (opt-in)" under Ops & API surface                                                                                                                                                                           | `136c845f`                                                        |
| 33 README ops subsection        | "CQRS tracing and metrics (optional, off)" under Quick start; the troubleshooting grep example corrected: the exporter pretty-prints (`"Name": "command.handle"`, the old text had no space and would never match)                                            | `136c845f`                                                        |
| 27 AGENTS.md `audit_max`        | One current number (83 / cadence 69) with the history demoted to provenance                                                                                                                                                                                   | `136c845f`                                                        |
| 37 T18 decline row              | One row in `docs/dedup-registry.md` with the source-verified facts and a reopen trigger                                                                                                                                                                       | `136c845f`                                                        |
| 35 span assertion               | `TestObservabilityTracingBoots` now redirects `os.Stderr` around the boot and asserts BOTH `"Name": "command.handle"` and `"Name": "event.publish"` spans                                                                                                     | `6ad835ae`; race-clean                                            |
| 41 audit-verify                 | `scripts/audit-verify.sh go-cqrs-lite.md`: 11 passed / 0 failed after the T15 moves                                                                                                                                                                           | run output                                                        |
| 42 citation sweep               | Found a real harness defect: a linked worktree sibling (`~/projects/go-cqrs-lite-issues`, another session's) turned 2 cites AMBIGUOUS. Fix: the fleet-suffix scan skips dirs whose `.git` is a file; self-test extended (9 cases). Corpus back to 0 bad cites | `ef17f156`                                                        |
| 40 TODO pre-flight (retro)      | Ran it properly in a clean clone. My F9 strike WAS unsafe: token "merge" (from `TestDomainMerge*`) pushed one old item to DRIFT. Reworded → SAFE                                                                                                              | `46d78ec5`                                                        |
| freshness of my 19:09 report    | Its 3 unharvested §f items (T17, OTLP, T22) harvested into TODO_LIST as three compact rows, pre-flighted SAFE, all three bind                                                                                                                                 | `5422382d`                                                        |
| 50 `-race` full suite           | GREEN on a clean clone at `a5c5cb50`: 38 packages ok, rc 0 (`app` 22 s, `cqrs` 268 s, `server` 376 s)                                                                                                                                                         | run output                                                        |
| 25 D7 budget (root cause found) | See d) item 2: measured, TODO row added                                                                                                                                                                                                                       | `6c2d216e`                                                        |

## b) Partially done

| Item                         | State                                                       | What is missing                                                                                                     |
| ---------------------------- | ----------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- |
| 5 archive drain              | Not started; it is now the ONLY red gate in CI              | 11 READY reports need the gates-first ritual (`annotate check-rows --strict` + `bare-rows`, then `git mv` + banner) |
| 6 `audit_max` back toward 74 | Not started; the count is 86 on the committed tree (pin 83) | Harvesting or inline verdicts for old §a/§b rows                                                                    |
| 43 status index              | `status-index.py` ran clean at ~04:50 (71 reports, no diff) | Re-run after every new report (the other session keeps landing them)                                                |
| 11 stack E2E obligation      | Mine: no served-markup change this pass                     | The other session's island edits: unverified by me                                                                  |

## c) Not started (from the 19:09 list)

7 (`internal/app` fold), 9 (smoke with observability on), 10 (`nix flake check` full), 12 (T24 stream lengths), 13–18 (the six remaining T26 upstream asks), 19 (T16 pilot), 20–22 (owner rulings), 23–24 (T20/T22), 26 (README dormancy line), 28 (go-cqrs-lite re-score), 30 (daemon vendorHash discipline), 31 (`ci-verdict.sh` pending wording), 32 (eyeball the six observability codes in the registry), 34 (`testBackoff()` helper), 36 (`NewCoreSystem` vs `FullDomain` decl list), 38 (cqrs-htmx 4-tag bump, go1.27.4 roll), 39 (appkit asks), 44–49.

## d) Totally fucked up (honest list)

1. **I committed a build break.** `43d6ffc5` left two unused imports in `callnotes_test.go`; the daemon pushed it; CI would have gone red on compile had docs-gates not been red already. Cause: my verification command piped `go test` into `tail`, so the chain's exit status was `tail`'s, and the commit ran anyway. Rule for next time: capture the test exit code explicitly (`> file; rc=$?`) before any `&& git commit`. Fixed two commits later (`a5c5cb50`).
2. **The `-race` suite was structurally red on one test.** `TestNoteDeleteFreesCapPressure` dispatched 2 000 real commands: 94.6 s plain, > 10 min under `-race` (package timeout). Root cause is NOT the test loop: the call-notes aggregate declares no snapshot, so every `note.save` reloads and JSON-decodes the WHOLE owner stream (`decider/v4 load.go:35` → `sqliteengine StreamRead` → `DecodeStreamValue`, seen in the hang dump). O(n) per save, O(n²) to fill. I first tried "fill through the dispatcher directly" — still > 10 min, a wasted 20 minutes because I assumed the await was the cost instead of reading the stack first. Landed fix: the test now pins the pressure contract at the DECISION (`decideSaveNote` / `decideDeleteNote` / `applyNotesState`), 554 s → 3 s under `-race`. The production cost is NOT fixed; it is a TODO row now.
3. **A false claim caught before it landed**: my first T18 registry row said the library's success lane "does not express 202". That is the go-appkit `httpx` wall, not cqrs-htmx `httperr`. Rewritten to the plan §7 facts only.
4. **Wrote the span assertion before printing the span shape** (again; the 19:09 report already named this lesson). Cost one cycle.
5. **Ran `nix fmt`-less on a Go test file and committed** (`d81f5138` was not gofmt-clean); a second commit repaired it.
6. **My 19:09 status report shipped three §f items with no TODO row** and my F9 strike was pre-flight-unsafe. Both healed this pass, but they were red-gate contributors on tips that carried my name.
7. **`rm -f` in a scratch clone was blocked by the house guard**; switched to `trash`. Not an error, just noting the right spelling for scratch cleanup.

## e) What we should improve

- **Exit codes through pipes.** Every verify-then-commit chain in this repo should be `cmd > /tmp/x 2>&1; rc=$?; [ $rc = 0 ] && git commit`. AGENTS.md already says `PIPESTATUS` is unavailable; my chain still trusted the pipeline.
- **Read the stack before optimizing the test.** The hang dump named the real cost in the first 20 frames.
- **The docs-gates cadence pin is a treadmill while status reports land faster than they are archived.** Three sessions added reports today; the pin went 66 → 69 and is exceeded again. Either every session archives one READY report per report it lands, or CI stays red on cadence regardless of code quality.
- **The citation sweep now tolerates worktree siblings.** Other harnesses with a `~/projects/*` scan (`fleet-tags.sh`, `bump-preflight.sh`, docs-health) may carry the same blind spot; not checked.
- **`scripts/ci-verdict.sh` answered NO-RUN for tips whose runs existed** three times this pass; `gh run list --workflow CI` was right each time. The script walks pages of `actions/runs?head_sha=` and that listing lags; the `--workflow` listing does not. Worth switching its primary query.
- **LSP diagnostics for this repo are stale/misleading** (`undefined: platform` while `go build ./...` is green). Do not trust them; `go vet` is the truth.

## f) Next (ranked)

1. Archive drain: 11 READY reports, gates-first; restores cadence ≤ 69 and turns CI green (the only red gate).
2. Verify CI green on the resulting tip via `gh run list --workflow CI` + `scripts/ci-verdict.sh`.
3. Harvest or annotate the 86 → ≤ 83 unharvested §a/§b rows; then lower `audit_max` (ratchet down only).
4. Snapshots for the call-notes owner stream (T24): `snapshot.EveryNEvents` on `NotesDomainDecl`; measure a 2 000-slot owner's save latency before/after.
5. Check transcripts (5 000/owner) and dial windows (500/owner) for the same no-snapshot reload shape.
6. Re-score go-cqrs-lite after the 2026-12-02 adoption (scorecard says "re-measure owed").
7. `nix flake check` on a quiet tree (the other session's Go edits are still mid-flight at 05:35).
8. Smoke on a fresh binary with observability on (`cqrs_operation_count` on `/metrics`, spans in stderr).
9. T14 lifecycle GO/NO-GO (owner question 1).
10. Idempotency producer or README dormancy line (owner question 2).
11. Keep or drain the raised docs pins (owner question 3).
12. `internal/app` fold: cqrs.go + dispatchresilience.go + observability.go + dlq.go behind one composition file; lower the depth pin.
13. `NewCoreSystem` vs `FullDomain`: one shared decl list (F9 second half).
14. `testBackoff()` helper for the three ProjectionHostOptions appends; retire two clone groups.
15. T26 ask 2: `TypeDecoder` option yielding the bare payload (unblocks T04).
16. T26 ask 3: BuildFlow toolspec takes `--fail-on-stale-suppressions`.
17. T26 ask 4: store-transform option for at-rest signing/encryption.
18. T26 ask 5: durable dispatch facade. 19. T26 ask 6: rule-by-count pin. 20. T26 ask 7: D005 token attachment.
19. T16 `systemscenario` pilot on the dial suite.
20. T17 derived-catalog ruling; 23. OTLP exporter module; 24. App pipeline migration ruling.
21. T20 `DispatchGate` + 26. T22 `authztest.Suite` (need a route-posture registry first).
22. Eyeball the six `cqrs.*` observability codes in the generated registry block.
23. `scripts/ci-verdict.sh`: primary query on the `--workflow CI` listing; treat NO-RUN as pending in poll loops.
24. Daemon vendorHash discipline: a client-side refusal of go.mod deltas without a packages.nix delta.
25. Dependency train: cqrs-htmx 4-tag family bump + go1.27.4 toolchain roll.
26. go-appkit asks #59/#60/#61: check whether upstream shipped.
27. Check `fleet-tags.sh` / `bump-preflight.sh` for the worktree-sibling blind spot the citation sweep had.
28. `.buildflow.yml` F005 line: verify whether the embedded analyzer moved past v4.21.0.
29. Flush the stale `cqrs-lint` scoped result-cache note (next scoped run without `BUILDFLOW_NO_RESULT_CACHE=1`).
30. ProjectionStatusProvider adapter upstream ask (T19 reopen trigger) instead of declining forever.
31. Decide and write down whether a failed observability flush should surface on `/healthz` (current: WARN only).
32. Re-run `scripts/audit-verify.sh` over all reports after the next file move.
33. ~~CHANGELOG: confirm nothing in this pass needs a line (all test/docs/tooling; the sweep fix is a script, no product code path).~~ → done 2026-12-03 — confirmed: test/docs/tooling only, no product code path; the registry, FEATURES and README rows landed in their own commits
34. Stack browser E2E obligation: confirm the other session's island edits got theirs.
35. ~~Status index regen after this report lands.~~ → done 2026-12-03 — INDEX regenerated (`python3 scripts/status-index.py`, 67 reports after the 2026-12-03 archive drain)
36. README: the T18 decline is in the dedup registry; link it from the plan §7 so both homes agree.
37. `cqrs-lint` EXPECTED SCOPED COUNTS note: re-check after the decision-level test rewrite (no new directives, should be unchanged).
38. Add the "exit code through a pipe" rule to AGENTS.md § Concurrent sessions (one sentence).
39. Add "read the hang dump before changing the test" to docs/lessons.md with the 554 s → 3 s numbers.
40. D7 `awaitOwnWrite` 250 ms budget: with snapshots in place, re-measure whether the budget is still the dominant per-command cost.
41. Confirm `go-health-dashboard` still ignores the new `/metrics` families (it does not scrape `/metrics`; one grep to pin).
42. Metrics-fencing NixOS warning text: confirm it still names the endpoint only (no per-family enumeration needed).
43. The 2026-11-13 archived report rows flagged "struck item with no verdict marker" (A/evidence lines in the CI cadence output): annotate or leave, with a written ruling.
44. Next `-race` run: on a quiet tree in the real checkout, not a clone, once the other session's `slices` import lands.
45. Re-run `scripts/status-index.py --check` in the same command as any report commit so the index never lags a push.

## g) Questions I cannot answer myself

1. **Archive drain scope**: may I archive the 11 READY status reports that OTHER sessions authored this week (gates-first, banner + `git mv`), or does each author archive their own? It is the only red CI gate right now.
2. **Call-note snapshots (T24)**: adding a snapshot strategy to the notes aggregate changes journal behavior on upgraded deployments. GO now, or measure a real owner's stream first?
3. **Docs ratchets**: same question as 19:09, still open — do the raised pins (83 / 69) stand as the new baseline, or do you want the drain back toward 74 / 66 this week?
