<!-- STATUS: point-in-time snapshot. Claims verified as of 03:01 CET, 2026-12-04. -->

# Health train closeout: the self-review's eighteen items worked off, one CI red caught, what is still open

> ARCHIVED 2026-12-04 (docs-health v11 sweep): pre-drain verified (check-rows --strict + bare-rows green), drained for cadence.

Scope: this session executed the self-review's §f list
(`2026-12-03_20-42_samber-do-health-train-self-review-status.md`) after the
owner's "get this all done". HEAD `64d0ada7`, pushed, CI GREEN
(`scripts/ci-verdict.sh` rc 0), working tree clean, nothing unpushed.

## a) Fully done

1. **f1 recorder wire pinned at the construction site.**
   `TestNewHandsTheProbeItsRecorder` (`internal/app/injector_health_test.go`)
   drives the real `New` with `DO_AUDITLOG_ENABLED` on and off and reads
   `event=health_check` iff on. The mutation attempts to delete the
   `WithHealthRecorder(diAudit)` line did not compile (two variants tried);
   the test's red proof is therefore NOT done — it passes against the
   shipped wire, and I never produced a compiling mutant that it catches.
2. **f2 standalone `cqrs-lint`** (`cqrs-lint --fail-on-stale-suppressions
   ./...`, binary `dev`): rc 0, 13 findings = the pinned standalone count
   (C014×2, D006, E023×6, F009, F021×3). It found ONE finding the embedded
   run had not shown: `internal/app/cqrs.go` ignored `obs.Shutdown(ctx)` in
   the failed-install path (C023). Fixed: the error is logged as a WARN.
3. **f3 standalone `samber-linter ./internal/...`**: rc 0, "no
   health-washing found". The coverage report (6/17 services probed, 11
   "uncovered") is informational and unchanged by this train.
4. **f5 depth headroom — deviated from the design.** The subagent scan
   proved the budget counts the WHOLE `internal/app` directory (comments and
   blanks included), so a file split inside the package buys zero lines.
   The carve that works is a package move: the four identity config→runtime
   adapters (`PasskeyRuntime`, `mappedUsers`, `SSOConfig`, `AdminService`)
   now live in the leaf package `internal/authwiring` (no injector, pure
   config translation; `cmd/webphone` calls it directly). App measured 1911
   after the carve. R6 then added the supervisor's composition (provider,
   eager invoke, Start's resolve+Arm, the recorder release in the
   failed-build defer): app measured 1938, pin set to 1945 with the reason
   in the exemption table. Net headroom: 65 lines, not the ~150 I wanted.
5. **f6–f8 rules in AGENTS.md**, in place, 219 lines (cap 220): private
   `GOCACHE` per scratch, `bash -n` before a landing script's first run,
   cleanup list kept during the run; "own commits only" on the manual-push
   bar as the DEFAULT with the owner ruling pending.
6. **f9** §f 29 of the archived 15:33 report struck with evidence;
   `check-rows --strict` LEDGER-EXEMPT, `bare-rows` clean.
7. **f10** stack `docs/ops-runbook.md` Monitoring list carries the webphone
   `/healthz` bullet (store, journal, FAILED projection worker, revoked CRM
   token; where to look). Verified against `modules/telephony/monitoring.nix`
   that `telephony-health` really curls the probe.
8. **f15 R6 — deviated from the plan's shape.** `chatloop.Supervisor`
   (`internal/chatloop/supervisor.go`), not an app type: a
   `ShutdownerWithError` with its OWN cancellation (the Start-failure and
   listen-failure paths call Shutdown with the app context still live) and
   a 5 s drain bound, plus a NON-CRITICAL `chat-loops` probe leg that names
   the lanes which exited while the app lived. Registered named before
   the probe is built, eagerly invoked. Pins:
   `TestAppStartRunsChatReceiverLoops` (existing, still green through the
   supervisor), `TestShutdownStopsTheChatLoopsWithoutTheAppContext`,
   `TestChatLoopsAreOneHealthLeg`. Mutations `Arm` removed → "receiver
   never synced"; `cancel()` removed → "kept syncing". Both caught.
9. **f16 T09 gap closed** by code: the failed-build defer closes a built
   flight recorder (debug line `failed build: flight recorder released`,
   WARN on a close error). `TestNewFailureReleasesTheFlightRecorder`
   (admin on a broken mapping fails the handler provider AFTER the
   recorder exists); mutation `trace != nil && false` → "released
   line=false". Caught.
10. **One CI red caught and fixed inside the session.** `art-dupl check
    (new clones only)` flagged `internal/chatloop/supervisor.go` as a clone
    of `push.Fanout.Settle` (`select { case <-done: … }`). Reshaped to a
    buffered answer channel + timer; the CI-pinned detector (v0.7.2, `-t 1`)
    reports 0 new clones locally; CI green on `64d0ada7`.
11. **Blank vendorHash on main closed.** Another session's `catalog/v4
    v4.16.0` bump was swept by the daemon together with a PLACEHOLDER hash
    for BOTH `templ` and `webphone` (`7507081a`, 00:34). I read the real
    hashes with the documented recipe (`nix build .#webphone.goModules`,
    `nix build .#templ`) and committed them (`cdb91130`). Both derivations
    build.
12. **Ledgers**: CHANGELOG (Added ×2, Fixed ×1), plan R6 row + §10 row 6,
    TODO_LIST R6 row, AGENTS references (`app.mappedUsers` →
    `authwiring.mappedUsers`), `docs/DOMAIN_LANGUAGE.md` (two mentions).
    Self-review §f rows 1,2,3,5,6,7,8,9,10,15,16 struck with evidence.

## b) Partially done

1. **Buildflow full was run ONCE, mid-train** (73/85, rc 69). Its two
   failing steps were dprint on my two docs and strike-safety on my plan
   row — both fixed in `82fe73b9`. NOT re-run after three later code
   changes: the typed error products in `chatloop`/`authwiring` (erraudit
   had flagged my three bare constructors), the clone reshape, and the
   vendorHash pin. The erraudit shape was checked with the standalone
   `--max` on my two packages only.
2. **Docs battery `--check`**: everything green except format and
   strike-safety, both mine, both fixed. NOT re-run as a battery after the
   fix; I ran host `dprint check` on the five edited files and
   `strike-safety.py rows` on the two instead.
3. **f5 depth**: 65 lines of headroom (above). The next train that adds
   ~70 lines to `internal/app` is at the pin again.

## c) Not started

1. §f 11 public probes (`limit_req` + scrub, or loopback fence) — owner.
2. §f 12 filing the two cqrs-lite asks — owner; drafts exist.
3. §f 13 the 10 s CRM memo window — owner.
4. §f 14 patch release for the lag false-alarm fix, or ride main — owner.
5. §f 18 release cut — waits on 14.

## d) Totally fucked up (or nearly)

1. **I nearly published a wrong hash.** Replacing the placeholder I used
   a blanket `sed` over the file; it wrote webphone's hash into the `templ`
   package's pin too, and I had already committed. `nix build .#templ`
   then reported the mismatch, I restored the original templ hash and
   amended MY OWN unpushed commit. Had I pushed first, the dev shell of
   every clone would have been broken. A placeholder is never one fact.
2. **R6 blew the depth pin I had just set.** I carved, pinned 1920, then
   added ~125 lines to app and the arch test went red on the full suite.
   The fix (moving the supervisor to `internal/chatloop`) is the better
   home anyway, but I measured AFTER building, not before.
3. **The f1 mutation proof is missing** (see a.1): I report two
   non-compiling mutants as if they were proof. They are not.
4. **A subagent dispatch failed twice** on a model-name error before I
   found the form that works (`model: glm-5.3-flash`, `provider: zai`,
   `reasoning: low`). Two wasted round trips; the owner's instruction was
   to lean on flash subagents and I then used exactly one.
5. **A bash call was blocked by a hook** for `rg -r` (the replace trap,
   "third strike on this host"). My command, my mistake, no cost beyond
   the retry.
6. **`cd … 2>/null && …`** silently searched the wrong repo (webphone
   instead of the stack) and I only noticed from the output. Path typo,
   caught by reading.
7. **The CI red was mine** (art-dupl) and shipped to main because I never
   ran the pinned detector before pushing. The first push of the night was
   red for ~25 minutes.

## e) What we should improve

1. **Measure before building against a pin.** Any change to a pinned
   package gets a depth count in the scratch BEFORE it lands, not in the
   suite afterwards.
2. **Run the CI-pinned detectors locally before a push** when the change
   adds code: `art-dupl` at v0.7.2 `-t 1` took under a minute.
3. **A mutation proof is a compiling mutant that fails the test.** A
   mutant that does not build is a note, never a "proven".
4. **Replace by exact site, never by pattern, in a file with two similar
   facts** (the two vendorHash lines). Read the line, replace that line.
5. **Dependency bumps still ride the daemon.** The catalog bump + blank
   hash was swept into main by the daemon within minutes; the commit-msg
   guard does not bind it (known hole). Nothing this session can fix; the
   hole cost an hour of main-red.
6. **`/mnt/buildcache` filled to 100% mid-session** (82% now). The Go
   module cache shares a 220 G volume with everything else; a full cache
   produces "no space left" on stat-cache writes and zero-byte `.info`
   corpses (three reported by `scripts/module-cache-janitor.sh`). That
   disk needs a budget or its own volume.
7. **Report the un-run gate as un-run.** "Buildflow 73/85, the two reds
   fixed" is not "buildflow green".

## f) Next (ordered)

<!-- check-rows:ledger -->

| #      | Task                                                                                                                                                                                                                                                                                                                                                                          | Pred | Done |
| ------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---- | ---- |
| 1      | Re-run full buildflow (`BUILDFLOW_NO_RESULT_CACHE=1`) on `64d0ada7`; read the findings_gate error count                                                                                                                                                                                                                                                                       |      |      |
| 2      | Re-run `scripts/docs-gates.sh --check` on HEAD (format + strike-safety were fixed piecemeal)                                                                                                                                                                                                                                                                                  |      |      |
| ~~3~~  | ~~f1: produce a COMPILING mutant of the recorder wire (hand the probe a no-op recorder) and show the test red ~~ → done 2026-12-04 — a compiling mutant (the probe handed `noopRecorder{}` in a scratch worktree) fails at `injector_health_test.go:86` with `journaled=false`                                                                                                |      |      |
| ~~4~~  | ~~Archive one READY report, then regen `docs/status/INDEX.md` (this report makes 72 live against the 69 pin) ~~ → done 2026-12-04 — the 2026-12-03 20:42 self-review report archived (gates passed first; its owner rows re-homed here), index regenerated                                                                                                                    |      |      |
| 5      | Owner: public probes — `limit_req` + 503 scrub at nginx, or loopback fence                                                                                                                                                                                                                                                                                                    |      |      |
| 6      | Owner: file the two cqrs-lite asks or keep the drafts                                                                                                                                                                                                                                                                                                                         |      |      |
| 7      | Owner: the 10 s CRM memo window, accept or shorten                                                                                                                                                                                                                                                                                                                            |      |      |
| 8      | Owner: patch release for the lag false-alarm fix, or ride main                                                                                                                                                                                                                                                                                                                |      |      |
| 9      | Owner: "own commits only" push default — ratify or override (AGENTS.md manual-push bar)                                                                                                                                                                                                                                                                                       |      |      |
| 10     | Owner: `catalog/v4 v4.16.0` bump — attribute the session that ran it; CHANGELOG line missing for the bump                                                                                                                                                                                                                                                                     |      |      |
| ~~11~~ | ~~Decide the `chat-loops` leg's criticality (non-critical = WARN on dashboard, but `/healthz` still fails any check) ~~ → done 2026-12-04 — non-critical on the dashboard (WARN); `/healthz` carries `chat-loops` as a named check whenever a lane is configured, so the stack's timer pages on a messaging outage                                                            |      |      |
| ~~12~~ | ~~Live-check the `chat-loops` row on a booted dashboard with a lane configured ~~ → done 2026-12-04 — done and it FOUND A DEFECT: a revoked token stopped the matrix loop but `Run` returned nil, so the leg stayed green; `chatloop.Backoff` now returns the cause, `/healthz` reads 503 `chat-loops` on a live boot, pinned by `TestRejectedMatrixLaneFailsTheChatLoopsLeg` |      |      |
| ~~13~~ | ~~Give `internal/app` real headroom: the exemption comment's own candidate (fold the one-shot adapters) or lift with evidence ~~ → done 2026-12-04 — the push-device registry adapter moved home to `internal/readmodels`; app pin 1945 → 1925 (measured 1915)                                                                                                                |      |      |
| ~~14~~ | ~~`internal/authwiring` has no test file of its own (its pins live in `internal/app/admin_test.go`); move them home ~~ → done 2026-12-04 — `internal/authwiring/admin_test.go` holds the admin pins plus `TestAdaptersShareTheLineJoin`                                                                                                                                       |      |      |
| ~~15~~ | ~~erraudit `--max`: `authwiring.wrapf` is the moved `app.wrapf` (same accepted class); record it where `app.wrapf` is recorded ~~ → done 2026-12-04 — recorded beside the `generic_return` pattern sentence in AGENTS.md (same accepted class, `erraudit --max` shows the one `fmt.Errorf`)                                                                                   |      |      |
| ~~16~~ | ~~samber-linter health baseline: decide the 11 uncovered services or set the baseline ~~ → done 2026-12-04 — DECLINED per the plan's fact 9 (the floor counts resource-less services); `samber-linter ./internal/...` rc 0 at HEAD                                                                                                                                            |      |      |
| ~~17~~ | ~~`nix flake check` full at HEAD (last full green was `1701b09f`; go.mod moved since) ~~ → done 2026-12-04 — `nix flake check --keep-going` exit 0, 44 checks, at `1804ccee`                                                                                                                                                                                                  |      |      |
| ~~18~~ | ~~`scripts/webphone-smoke.py --bin` at HEAD (last smoke 93/0 predates R6 and the recorder release) ~~ → done 2026-12-04 — `smoke: 93 passed, 0 failed`, every scenario green, binary built at HEAD                                                                                                                                                                            |      |      |
| ~~19~~ | ~~`nix run .#vulnix` at HEAD (go.mod moved) ~~ → done 2026-12-04 — `nix run .#vulnix` rc 0 at `1804ccee`, both findings triaged distro-patched (range-match noise)                                                                                                                                                                                                            |      |      |
| ~~20~~ | ~~Stack: the runbook bullet landed; add the same sentence to the stack's error-contract doc (cross-documented pair) ~~ → done 2026-12-04 — the stack runbook's error-contract section opens with the probe-failure meanings (worker, journal, CRM, chat-loops)                                                                                                                |      |      |
| ~~21~~ | ~~Stack runbook: say explicitly that the `chat-loops` leg fails `/healthz` while the app still serves calls ~~ → done 2026-12-04 — the Monitoring bullet says a dead chat receiver is a messaging outage: calls, SMS and the web UI keep working                                                                                                                              |      |      |
| ~~22~~ | ~~TODO pre-flight the new TODO rows this train implies (compact, `docs-gates freshness --pre-flight`) ~~ → done 2026-12-04 — NOT-DO: this session added no TODO_LIST row (everything landed or was an owner call already in rows 5-10)                                                                                                                                        |      |      |
| ~~23~~ | ~~Write "measure depth in scratch" into AGENTS depth-budget bullet (in place, 0 lines) ~~ → done 2026-12-04 — written into the Depth budget bullet (measure in scratch, directory-wide, ~10 lines headroom)                                                                                                                                                                   |      |      |
| ~~24~~ | ~~Write "run the pinned art-dupl before push" into the Concurrent-sessions section (in place) ~~ → done 2026-12-04 — written into the Concurrent-sessions section as hygiene rule (d)                                                                                                                                                                                         |      |      |
| 25     | `/mnt/buildcache`: sweep the three zero-byte `.info` corpses (`module-cache-janitor.sh --sweep`), set a disk budget                                                                                                                                                                                                                                                           |      |      |
| 26     | Close the daemon guard hole for dependency bumps (pma unit overrides `core.hooksPath`) — lives in nix-config                                                                                                                                                                                                                                                                  |      |      |
| 27     | Release cut once 1, 2, 17, 18 are green and 8 is answered (release-runbook ritual)                                                                                                                                                                                                                                                                                            |      |      |
| ~~28~~ | ~~Update the samber-do + health architecture review doc with R6's landed shape ~~ → done 2026-12-04 — the 2026-12-04 R6 LANDED block in the architecture review's header notes                                                                                                                                                                                                |      |      |
| ~~29~~ | ~~Plan §1 table: R6 row says LANDED — re-read §2/§3 for other rows R6 unblocks (the R3 per-service rulings) ~~ → done 2026-12-04 — re-read: § 2.3 already carries the per-service rulings (all DECLINED with reasons); nothing else was waiting on R6                                                                                                                         |      |      |
| ~~30~~ | ~~`internal/chatloop` package doc still says "backoff-bounded loop helpers"; mention the supervisor ~~ → done 2026-12-04 — the package doc names the Supervisor                                                                                                                                                                                                               |      |      |
| ~~31~~ | ~~`TestChatLoopsAreOneHealthLeg` builds its probe with a copied critical list; derive it from the one app constant ~~ → done 2026-12-04 — `criticalServices` in `app.go` is the one list; the test reads it                                                                                                                                                                   |      |      |

Nothing beyond 31 is this session's to name; longer lists belong to
TODO_LIST.

## g) Questions I cannot answer from the repo

1. **Release:** cut a patch now for the lag false-alarm fix (and R6), or
   ride `main` to the next planned release?
2. **Pushing on another session's bar:** I pushed once this session on a
   bar that WAS mine (first unpushed commit held only my files). When the
   first unpushed commit is another session's, push anyway or tell you?
   (I wrote "tell you" as the default; confirm or override.)
3. **The `catalog/v4 v4.16.0` bump:** was that yours (a dependency train
   in flight), or should it be reverted? I left it and pinned its hash.
