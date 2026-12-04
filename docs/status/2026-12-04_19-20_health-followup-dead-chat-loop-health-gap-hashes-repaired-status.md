<!-- STATUS: point-in-time snapshot. Claims verified as of 19:20 CET, 2026-12-04. -->

# Health train follow-up: a green health leg over a dead chat loop found and fixed, hashes repaired, gates re-run

> Snapshot of `e2a558e7` (local `main`, 7 commits AHEAD of `origin/main`, tree clean
> at 19:20). CI on the pushed tip is RED on `TestPackageDepthBudget`; the fix
> (`1804ccee`) sits in the unpushed 7. Nothing was pushed this session.

Scope: the 2026-12-04 03:01 report's §f list (rows 1-31), executed after the
owner's go. That report was archived by a concurrent docs sweep at 15:32; its
rows are struck with evidence in `docs/status/archived/`.

## a) Fully done

| Item                       | What landed                                                                                                                                                                                                                                                                      | Evidence                                                                                                                                             |
| -------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| f1 mutation proof          | A COMPILING mutant of the recorder wire (the probe handed `noopRecorder{}` in a scratch worktree)                                                                                                                                                                                | `TestNewHandsTheProbeItsRecorder` red at `injector_health_test.go:86` (`journaled=false`); worktree removed                                          |
| Archive for cadence        | The 2026-12-03 20:42 self-review report archived gates-first, banner re-homes its owner rows                                                                                                                                                                                     | `7c0be107`; `check-rows --strict` + `bare-rows` passed before the `git mv`                                                                           |
| f11 criticality ruling     | `chat-loops` is NON-critical on the dashboard (WARN) and a NAMED `/healthz` check whenever a matrix/signal lane is configured (`server.Deps.ChatLoopsHealth`)                                                                                                                    | `/healthz` 503 `chat-loops` on a live boot                                                                                                           |
| f12 live check             | Found a real defect (see d1); fixed: `chatloop.Backoff` returns the stop cause, receivers return it, the supervisor records the dead lane                                                                                                                                        | `TestRejectedMatrixLaneFailsTheChatLoopsLeg` (app-level, real matrix receiver + `/healthz` 503); live boot: `readyz` `warn`, `/healthz` 503 degraded |
| f13 app headroom           | The push-device registry adapter moved home to `internal/readmodels` (`PushDeviceRegistry`, own test); app pin 1945 → 1925                                                                                                                                                       | Measured 1915 (pin-1 scratch measurement)                                                                                                            |
| f14 tests home             | `internal/authwiring/admin_test.go` (moved) + `TestAdaptersShareTheLineJoin`                                                                                                                                                                                                     | Package tests green                                                                                                                                  |
| f15 erraudit record        | `authwiring.wrapf` recorded beside the `generic_return` pattern sentence in AGENTS.md                                                                                                                                                                                            | `erraudit --max` shows the one accepted `fmt.Errorf`                                                                                                 |
| f16 samber baseline        | DECLINED per the plan's fact 9; standalone `samber-linter ./internal/...` rc 0                                                                                                                                                                                                   | log `/tmp/hc/samber.log` (scratch)                                                                                                                   |
| f18 smoke                  | `smoke: 93 passed, 0 failed`, every scenario green on a HEAD binary                                                                                                                                                                                                              |                                                                                                                                                      |
| f17 flake check            | `nix flake check --keep-going` exit 0, 44 checks, at `1804ccee`                                                                                                                                                                                                                  |                                                                                                                                                      |
| f19 vulnix                 | rc 0 at `1804ccee`, both findings triaged distro-patched                                                                                                                                                                                                                         |                                                                                                                                                      |
| f20/f21 stack docs         | Runbook: Monitoring bullet names the dead-lane 503 as a MESSAGING outage; error-contract section opens with the probe-failure meanings                                                                                                                                           | stack commit `4522a60` (daemon-committed)                                                                                                            |
| f23/f24 AGENTS             | "measure depth first" in the Depth budget bullet; pinned art-dupl as hygiene rule (d); `chat-loops` leg in the `/healthz` sentence                                                                                                                                               | 219 lines (cap 220)                                                                                                                                  |
| f28 review doc             | R6 LANDED block in the architecture review header (incl. the live-check gap)                                                                                                                                                                                                     |                                                                                                                                                      |
| f29 plan re-read           | § 2.3 already carries the per-service rulings; nothing else waited on R6                                                                                                                                                                                                         |                                                                                                                                                      |
| f30/f31                    | Package doc names the Supervisor; `criticalServices` is the one list the probe and its tests read                                                                                                                                                                                |                                                                                                                                                      |
| Side fix: lost doc comment | The `authwiring` carve had stripped `App.Start`'s doc comment into the wrong file; restored (and it now names the armed chat lanes)                                                                                                                                              |                                                                                                                                                      |
| Vendor hash repair         | Another session's commit `c8076eb5` blanked both hashes and `a904461e` appended the real value to the placeholder: `nix develop` failed on a hash mismatch. Re-pinned from forced rebuilds: templ `sha256-SI3Y7eqw…`, webphone `sha256-4yKw5Cgh…` (moved with the tidied go.sum) | `385a9362`; both goModules derivations rebuilt and verified                                                                                          |
| Server depth pin           | `5380 → 5390` for the `ChatLoopsHealth` field + named check; measured 5389                                                                                                                                                                                                       | `1804ccee`, reason in the exemption table                                                                                                            |
| Pinned clone check         | art-dupl v0.7.2 `check . -t 1 --baseline-path …`: 0 new clones                                                                                                                                                                                                                   |                                                                                                                                                      |
| Standalone linters         | `cqrs-lint --fail-on-stale-suppressions ./...` rc 0; `samber-linter` rc 0                                                                                                                                                                                                        |                                                                                                                                                      |

## b) Partially done

- **Full buildflow**: three runs, none a clean final verdict on the settled tip.
  Run 1 (11:48, tree mid-edit) died at 62/85 when `/mnt/buildcache` hit 100 %.
  Run 2 could not start (`nix develop` failed on the broken templ hash).
  Run 3 reached 71/85 with exactly ONE red step, the arch suite
  (`TestPackageDepthBudget`: server 5389 > 5380, MY nine lines). That was fixed
  by `1804ccee` but buildflow has NOT been re-run on a tree containing it; a
  final run is owed.
- **Docs battery** (`docs-gates.sh --check`): red twice, NOT on my bytes. The
  format gate fails on committed `FEATURES.md` (daemon commit `841c1394` swept
  another session's unformatted table in) and on another session's in-flight
  archived docs; the battery reports 70 unarchived against the pin 69 and
  UNHARVESTED items from other sessions' sweeps. My own report is dprint-clean
  and strike-safe (`5a709720`).
- **f25 buildcache**: `/mnt/buildcache` went 100 % → 80 % mid-session (freed by
  a process I do not own; I changed nothing). The janitor lists 3 zero-byte
  `.info` corpses (not swept: `--sweep` is age-floored and I did not verify
  the floor). No disk budget was set.

## c) Not started

- f5-f10 (owner calls: public probes, cqrs-lite asks, CRM memo window, patch
  release, push default, catalog bump attribution) — untouched, by design.
- f22 TODO pre-flight: NOT-DO, this session added no TODO_LIST row.
- f26 daemon guard hole (nix-config): not touched.
- f27 release cut: blocked on f8 and on a clean buildflow.
- Pushing the 7 unpushed commits: not done (owner said WAIT).

## d) Totally fucked up (or nearly)

1. **I shipped R6's health half green over a dead loop, and my own tests
   proved nothing.** `TestChatLoopsAreOneHealthLeg` used a hand-written lane
   that returns an error; the REAL receivers logged "permanent; receiver
   stops" and returned nil, so the supervisor never learned. It took a live
   boot (f12) to see it. Lesson: a supervisor test must drive the real
   loop's exit path, not a lambda shaped like it. Fixed and pinned end to end.
2. **I tipped the `server` depth pin by nine lines in the same session where I
   wrote "measure depth first" into AGENTS.md.** The rule I added covered
   `internal/app`; I never measured `server` before adding the check. Cost:
   one red arch suite inside buildflow run 3, a pin raise (5390), and a red
   arch suite on the PUSHED tip until `1804ccee` lands.
3. **My first live-check script was broken, not the app**: `self.rfile.read()`
   with no body blocked the fake homeserver so long that the app logged
   "homeserver unreachable"; and my first dead-phase wait (12 s) was shorter
   than the fake's 20 s sync poll, so the rejection was never reached. Two
   runs wasted on a harness bug before the real defect showed.
4. **Buildflow run 1 ran on a tree I kept editing underneath it** (and lost its
   tail to the full disk): 26 minutes of a verdict that could never be read.
   Run the gates on a settled tree, or in a worktree.
5. **A leftover `Start` doc comment sat in `authwiring.go`** since the
   2026-12-03 carve (moved with the wrong block); `App.Start` had none. Caught
   by accident while moving the admin tests.
6. **I wrote "`/healthz` fails on ANY failing check" into the architecture doc
   and the runbook before verifying it**: `/healthz` has an explicit named
   list and did NOT carry `chat-loops`. The live boot contradicted my own
   sentence; corrected in both docs, and the check was added.

## e) What we should improve

- A "health leg landed" claim is not done until a REAL boot shows the row
  flipping on a REAL failure; the lambda test is necessary, not sufficient.
- The depth rule must say "every pinned package you touch", and the check
  belongs BEFORE the build, not after the gates.
- Never run a 25-minute gate battery on a tree you are still editing.
- Verify a claim against the live surface before writing it into two docs.
- The vendor-hash window keeps biting: a blank hash landed on main and the
  "fix" concatenated the real hash onto the placeholder (another session).
  The daemon guard (f26) is the real close.
- The docs battery is red on main for reasons outside this train (FEATURES.md
  table formatting, 70 > 69 cadence, unharvested rows from other sweeps): it
  needs one owner, not three sessions each leaving it to the others.

## f) Next (ordered)

<!-- check-rows:ledger -->

| #  | Task                                                                                                                                                               | Pred  | Done |
| -- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----- | ---- |
| 1  | Decide the push: main is RED on the pushed tip (`TestPackageDepthBudget`), the fix `1804ccee` is verified and unpushed (7 commits)                                 | call  |      |
| 2  | Re-run full buildflow (`BUILDFLOW_NO_RESULT_CACHE=1`) on a settled tree containing `1804ccee`; read the step summary                                               | 1     |      |
| 3  | Docs battery: format the committed `FEATURES.md` table (dprint), re-run `docs-gates.sh --check`; attribute the 70 > 69 cadence and the unharvested rows            |       |      |
| 4  | Owner: public probes — `limit_req` + 503 scrub at nginx, or loopback fence (was f5)                                                                                | call  |      |
| 5  | Owner: file the two cqrs-lite asks or keep the drafts (was f6)                                                                                                     | call  |      |
| 6  | Owner: the 10 s CRM memo window, accept or shorten (was f7)                                                                                                        | call  |      |
| 7  | Owner: patch release now (lag false-alarm fix + R6 + the dead-lane `/healthz` check) or ride main (was f8)                                                         | call  |      |
| 8  | Owner: "own commits only" push default — ratify or override (was f9)                                                                                               | call  |      |
| 9  | Owner: `catalog/v4 v4.16.0` bump — attribute the session; CHANGELOG line missing (was f10)                                                                         | call  |      |
| 10 | Owner: `841c1394` committed an unformatted `FEATURES.md` table from another session — format it (row 3) or let that session land it                                | 3     |      |
| 11 | `/mnt/buildcache`: sweep the three zero-byte `.info` corpses, set a disk budget (was f25)                                                                          |       |      |
| 12 | Close the daemon guard hole for dependency bumps (pma unit overrides `core.hooksPath`) — nix-config (was f26)                                                      | call  |      |
| 13 | Release cut once 1-3 are green and 7 is answered (release-runbook ritual, was f27)                                                                                 | 2,3,7 |      |
| 14 | Re-run the stack's browser E2E after the `/healthz` shape change (a new named check appears when a chat lane is configured)                                        | 1     |      |
| 15 | `README.md` troubleshooting: add the `chat-loops` 503 row beside the dead-letter paragraph (the runbook names README as the mirrored home)                         |       |      |
| 16 | `docs/error-contract.md`: add the `chat-loops` readiness check to the probe table and regenerate if the registry test demands it                                   |       |      |
| 17 | Stack runbook: the health-timer bullet says "pages on a messaging outage" — confirm the stack's `telephony-health` reads `/healthz` body status `degraded`         |       |      |
| 18 | Fold "every pinned package you touch" into the AGENTS depth rule (in place, 0 lines)                                                                               |       |      |
| 19 | `TestChatLoopsAreOneHealthLeg` still uses a lambda lane; keep it (probe shape) but name the real-path pin in its comment                                           |       |      |
| 20 | The `Ladder` refactor (`a78a014d`, another session) changed `Backoff`'s signature after my pin: re-verify `TestRejectedMatrixLaneFailsTheChatLoopsLeg` on that tip |       |      |
| 21 | CI after the push: `bash scripts/ci-verdict.sh <sha>`; expect docs red until row 3 lands                                                                           | 1     |      |
| 22 | TODO pre-flight any TODO row this report implies (compact rows, `docs-gates freshness --pre-flight`)                                                               |       |      |
| 23 | The 3 lingering docs from the concurrent sweep (in-flight archived `.md` files) were left untouched: confirm they landed formatted                                 |       |      |
| 24 | `criticalServices` is a package `var`; consider making the probe read it once so tests and `New` cannot diverge                                                    |       |      |
| 25 | Record lesson d1 + d2 in `docs/lessons.md` (a lambda lane is not a receiver; measure EVERY pinned package)                                                         |       |      |
| 26 | CHANGELOG: confirm the supervised-loops entry reads correctly after the `/healthz` addition (it does at HEAD; re-read at release)                                  | 7     |      |
| 27 | Trash scratch `/tmp/hc` (gocache, binary, logs, `live.py`) once rows 2-3 are done                                                                                  | 2,3   |      |
| 28 | Owner: should the `chat-loops` `/healthz` leg be critical in the dashboard too (WARN → FAIL card) now that it pages `/healthz`?                                    | call  |      |
| 29 | Nix: `nix-checker` info rows suggest extracting the two vendor hashes into `vendorHash.nix` — cheap, would shrink the blank-hash window class                      |       |      |
| 30 | The first buildflow run showed `nix-build-verify` "has failed 28/32 times (88 %)" — a long-standing red step worth a named owner                                   |       |      |
| 31 | `proxy.golang.org` returned `INTERNAL_ERROR` on a FOD build once (retry succeeded) — note in lessons if it recurs                                                  |       |      |
| 32 | Re-measure the docs ratchets after the concurrent sweep lands (70 live vs pin 69; `audit_max` 82)                                                                  | 3     |      |

Nothing beyond 32 is this session's to name.

## g) Questions I cannot answer from the repo

1. **Push now?** The pushed tip is RED (`TestPackageDepthBudget`, server
   depth) and the verified fix is in the unpushed 7. The manual-push bar
   ("main is red with a verified fix in hand") is met; your WAIT says no. Push,
   or hold?
2. **`chat-loops` on `/healthz`:** I ruled that a dead chat receiver pages the
   stack's health timer as a 503 (a messaging outage; calls keep working).
   On a deployment that never configured matrix/signal nothing changes. Is a
   dead intake lane a paging event for you, or dashboard-only?
3. **`FEATURES.md` and the docs battery:** a daemon commit from another session
   left an unformatted `FEATURES.md` table on main (the docs format gate is
   red for everyone). May I format it, or is that session still on it?
