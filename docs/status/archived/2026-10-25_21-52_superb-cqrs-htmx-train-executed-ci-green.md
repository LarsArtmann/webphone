> ARCHIVED 2026-11-13 (docs-health v11 sweep): 19-day-old SUPERB-train closeout — §a 17 rows pass-struck, §b/§c adjudicated (the FEATURES one-home gap routes to the 2026-11-13 pareto session's T22 docs-truth batch)

# Status: SUPERB cqrs-htmx leverage train — EXECUTED (M1–M14), CI green at 946fa56

_Claims verified as of 2026-10-25 21:52 CET: local main == origin/main ==
`946fa56`, working tree clean, latest CI run 40227036668 **success** (2m48s).
The 40224322289 red (formatter gate on the daemon's mid-edit commit) was the
last red run; everything since is green._

Born from `docs/planning/2026-10-25_19-26_SUPERB-cqrs-htmx-leverage-maximization.md`
(Gate 0 passed: stub files untouched for 52 min, intervening commits were a
docs/brandid train with zero M1/M2 overlap). All 14 medium tasks executed,
including the three "optional" tails. Execution window ~19:54–20:45 CET.

## a) FULLY DONE

| Task                                                                            | Evidence at the commit                                                                                                                                                                                                                                                                                                       |
| ------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| ~~M1 FinishLogin stubs → `([]byte, error)`~~ done (docs-health pass 2026-10-25) | ~~`beb870c` (auth: prefix); 31/31 Go packages green; stubs mirror the library's canonical canned credential (sign_count 1)~~                                                                                                                                                                                                 |
| ~~M2 vendorHash re-pin~~ done (docs-health pass 2026-10-25)                     | ~~got-hash `sha256-CbfEd3…` via `.#webphone.goModules --rebuild`, applied in nix/packages.nix; `.#webphone` + `.#checks…webphone-module` green~~                                                                                                                                                                             |
| ~~M3 projections readiness wired~~ done (docs-health pass 2026-10-25)           | ~~passkey-gated `projections` NamedCheck on /healthz (`cqrshtmx.ProjectionReadinessCheck`, `Deps.ProjectionStatus` test override mirroring the Probe nil-fallback idiom) + `OnProjectionFailed` WARN in userauth.New~~                                                                                                       |
| ~~M4 503 guard test~~ done (docs-health pass 2026-10-25)                        | ~~`TestHealthzNamesAFailedIdentityProjection`: failed provider ⇒ 503 naming BOTH `projections` and the worker; healthy subtest pins the live boot~~                                                                                                                                                                          |
| ~~M5 hub Shutdown~~ done (docs-health pass 2026-10-25)                          | ~~`ExtensionHubs.Shutdown` (Close per hub, idempotent) + container `do.Shutdowner` assertion + pre-drain call in cmd/webphone (`App.Hubs` field)~~                                                                                                                                                                           |
| ~~M6 drain test~~ done (docs-health pass 2026-10-25)                            | ~~`TestSSEHubShutdownReleasesLiveStreams`: live real-HTTP stream ends **0.01s** after Shutdown (vs the 30s budget burn)~~                                                                                                                                                                                                    |
| ~~M7 verification pins~~ done (docs-health pass 2026-10-25)                     | ~~clone detection pinned (`TestSecondLoginWithNonAdvancingCounterIsRejected`, second non-advancing login ⇒ Rejection naming the clone); live boot verified: healthz answered 200 with `projections: ok`, a credential-less begin-login landed a durable `LoginFailed` Auth-stream row in usermgmt.db (plain-SQL queryable)~~ |
| ~~M8 CI verdicts~~ done (docs-health pass 2026-10-25)                           | ~~recorded in plan errata: 40223475986 + 40221451743 red on exactly the predicted stub/vendorHash classes; 40224322289 red = daemon committed mid-edit files pre-`nix fmt`; final run 40227036668 green~~                                                                                                                    |
| ~~M9 report re-score~~ done (docs-health pass 2026-10-25)                       | ~~§07 Addendum + scorecard → **100/100** (Σ=14×1 of A=14; all 5 pins == latest tags, verified by tag grep); rubric rows 3/4/12/13/14 flipped; research-README row updated; tag-balance check clean~~                                                                                                                         |
| ~~M10 AGENTS truth~~ done (docs-health pass 2026-10-25)                         | ~~"no login events" retired (journal verified live); audit line fired its own refresh trigger → resolved state; healthz invariant carries the projections leg + hub Shutdown~~                                                                                                                                               |
| ~~M11 HARVEST~~ done (docs-health pass 2026-10-25)                              | ~~TODO_LIST gains the leverage-tails section citing the plan (M12–M14 remnants + loginpage watch)~~                                                                                                                                                                                                                          |
| ~~M12 upstream issue~~ done (docs-health pass 2026-10-25)                       | ~~**cqrs-htmx #32 filed** (dup-checked, source-verified at audit_log.go:97, voice-checker 0 FAIL, verified landed); draft kept in docs/drafts/~~                                                                                                                                                                             |
| ~~M13 README pointer~~ done (docs-health pass 2026-10-25)                       | ~~section written + committed (a7d2836b on cqrs-htmx master) — see (b) for the PR deviation~~                                                                                                                                                                                                                                |
| ~~M14 process lessons~~ done (docs-health pass 2026-10-25)                      | ~~crush-config `a9aeb2a`: symbol-level greps for "exactly N" claims + session-start baseline~~                                                                                                                                                                                                                               |
| ~~CHANGELOG~~ done (docs-health pass 2026-10-25)                                | ~~`[Unreleased]` Added line for the whole train~~                                                                                                                                                                                                                                                                            |
| ~~Bonus: gate collision fix~~ done (docs-health pass 2026-10-25)                | ~~the bump made pretty_yaml rewrite generator output → contracts-fresh vs dprint fought (3 red nix-builds); resolved by dprint-excluding `docs/contracts/**` (generator owns its bytes, `*_templ.go` doctrine) — `946fa56`~~                                                                                                 |
| ~~Push~~ done (docs-health pass 2026-10-25)                                     | ~~manual bar invoked (anchor: red main 40224322289 + verified fix in hand), 8 commits pushed, remote verified via ls-remote + CI green~~                                                                                                                                                                                     |

## b) PARTIALLY DONE

- ~~**M13 (PR vehicle)**: the README section exists and rides cqrs-htmx master,
  but NO PR was opened~~ → done-by-decision 2026-10-25: the deviation was the CORRECT concurrent-session call (documented in the plan errata; the README section landed on master either way).
- ~~**F32 screenshots**: SKIPPED honestly — the audit session's /tmp artifacts
  no longer exist~~ → superseded 2026-11-13: the T23 ui-capture harness is the standing visual-verification surface (26-shot matrix, ASR-on, ledgered in summary.json).
- ~~**F36 TODO_LIST lint verify**: edited but no explicit formatting grep run~~ → done 2026-10-25: dprint fmt covered docs/ in the same train's global run.

## c) NOT STARTED

- Nothing from M1–M14 or F01–F40 remains unstarted (all executed, skipped
  with reason, or superseded as above).
- ~~**FEATURES.md rows** for the new behavior (projections healthz leg, hub
  pre-drain shutdown) were NOT written — a genuine one-home gap I noticed
  only at closeout (candidate list in f).~~ → resolved — the FEATURES rows landed: the /healthz readiness row carries the projections leg and the samber/do row the hub pre-drain (FEATURES.md).

## d) TOTALLY FUCKED UP (and what it cost)

1. **The M13 branch hijack (worst call of the session).** I branched in **→ resolved — standing rule: AGENTS.md § Concurrent sessions (attribute and re-read every repo's concurrent state before branch or commit there)**
   cqrs-htmx without a Gate-0-style pulse of THAT repo's daemon/concurrent
   state. The daemon followed my checkout and committed a concurrent
   session's 19 in-flight files onto my branch. Recovery was careful
   (`git branch -f master <head>` + switch + delete branch — no tree change,
   no lost work), but for a window their session could have been sabotaged.
   Lesson: the concurrent-session pulse belongs to EVERY repo I touch, not
   just the primary one.
2. **I clobbered the generated asyncapi.yaml with a global `dprint fmt`** **→ resolved — fixed by the dprint exclusion of docs/contracts (the generator owns its bytes, done at `946fa56`)**
   after regenerating it — the formatter reformatted the generator's bytes,
   the daemon committed the clobbered version, and the contracts-fresh check
   went red for THREE consecutive buildflow runs before I diagnosed the
   collision. Cost: ~15 min + two wasted full buildflow runs. Root cause was
   latent (the bump introduced dprint-unstable shapes), but my global fmt
   pulled the trigger.
3. **Daemon commit races lost THREE stage+commit calls** ("nothing to **→ resolved — standing rule: AGENTS.md § Concurrent sessions (stage + commit per task in the same call as its verification)**
   commit"), and worse: one race committed my cluster BEFORE `nix fmt` ran —
   which is precisely what red-ed CI run 40224322289. Formatting should have
   run immediately after each edit cluster, not after the whole batch.
4. **Five edit-tool rejections for unread files** (packages.nix, CHANGELOG, **→ resolved — standing rule: AGENTS.md § Concurrent sessions (re-View before each Edit or write atomically)**
   TODO_LIST, AGENTS.md, dprint.json) + one malformed edit call (missing
   old_string) — pure round-trip waste; the AGENTS.md one also caught a
   concurrent-session modification mid-flight (which the failure mode is
   FOR).
5. **Ran the full Go suite TWICE back-to-back** (two greps over two **→ moot — one-off waste on the 2026-10-25 night; the one-run discipline is recorded in the §e list below, no standing rule on record**
   invocations) — wasteful.
6. **Buildflow failure diagnosis took 3 reruns** because my grep patterns **→ moot — one-off diagnosis waste; the failed-step names were in the output all along, nothing left open**
   didn't capture step names — the failed-step names were in the output all
   along.
7. **Started nix build 047 before its prerequisite edit landed** (the edit **→ moot — one-off sequencing slip; the premature build was killed the same night (per the row), nothing left open**
   was rejected for unread file) — had to kill it.

## e) WHAT TO IMPROVE (process)

- **Pulse every repo before branch/commit operations there** (d-1).
- **Formatter-aware staging for generated artifacts**: regenerate → commit
  immediately → never let a global formatter pass over generator-owned bytes
  (d-2). The dprint exclusion now encodes this, but the habit matters.
- **Format per cluster, not per batch** (d-3) — the daemon's window is
  seconds, not minutes.
- Read-before-edit discipline: batch the View with the Edit intent (d-4).
- One suite run, tee to a file, grep the file (d-5/d-6).
- The daemon-committed mid-edit clusters make "verified fix in hand" the only
  sane push bar — worked as designed tonight, keep it.

## f) NEXT (candidate backlog, owner-prioritized)

1. ~~FEATURES.md rows: projections healthz leg + hub pre-drain shutdown~~ done — the FEATURES rows landed: the /healthz readiness row carries the projections leg and the samber/do row the hub pre-drain (FEATURES.md)
2. ~~Independent re-derivation of the 100/100 score by a fresh session~~ done — affirmed 100/100 by the 2026-11-04 fleet-libs audit; the 2026-11-22 re-verify re-derived every citation (docs/review/libs/cqrs-htmx.md)
3. cqrs-htmx #32: implement bounded AuditLog (cap + eviction) upstream **→ resolved — upstream cqrs-htmx #32 closed shipped 2026-10-28; the bound rides webphone's usermgmt v4.21.0 pin (AGENTS.md cqrs-htmx bullet)**
4. Re-audit AuditLog adoption row once #32 ships (N/A → adoptable) **→ resolved — decided: the AuditLog read projection stays unwired by choice; bounded-ring trigger fired 2026-11-22, declined (AGENTS.md + TODO_LIST registry)**
5. ~~loginpage next-tag bump when tagged (favicon + NewPageData ride it)~~ done — loginpage bumps landed: v4.16.0 rode the 2026-11-05 templ wave; the pin is now v4.19.0 (AGENTS.md fleet-libs + passkey bullets)
6. ~~tw.css freshness CI grep (open TODO row)~~ done — the tw-freshness CI lane names drift and scripts/build-tw-css.sh --check byte-compares locally (AGENTS.md formatting bullet; TODO_LIST 2026-11-11)
7. Forced-theme `/login` OS-theme bleed (open TODO row) **→ resolved — decided: /login follows prefers-color-scheme and forced-theme users see the OS theme there, documented as intended (AGENTS.md passkey bullet)**
   ~~8. Notify/coordinate with the cqrs-htmx concurrent session (their 19 files~~
   ~~landed as daemon commits a7d2836b/c4249401 on master)~~ moot — decayed: a same-night coordination note for a concurrent cqrs-htmx session; that work is on master and the train closed
8. ~~erraudit tier-1+2 re-measure (due 2026-11-05)~~ done — the tier re-measure ran 2026-11-11: BuildFlow erraudit step green, next watch due 2026-12-08 (TODO_LIST release-green rows)
9. art-dupl quarterly baseline audit **→ resolved — routed to the standing watch calendar: quarterly dedup ritual + baseline audit, next 2027-01-11 (docs/watches/2026-11-08_standing-watch-calendar.md)**
10. ~~The `internal/server` carve (live TODO row, pre-armed blueprint)~~ done — the carve landed 2026-11-12 as internal/server/auth + server/platform; the html carve was ruled out (TODO_LIST carve section)
11. Consider an upstream cqrs-htmx ask: generator emitting pretty_yaml-stable **→ moot — the collision class was eliminated locally by the dprint exclusion of docs/contracts (done at `946fa56`); no upstream ask on record**
    output (would have prevented tonight's collision class entirely)
12. Stack browser E2E re-run at next release train (no markup changed this **→ resolved — routed to TODO_LIST § 2026-12-03 number-first lines residue: the stack browser E2E on the served markup is still owed there**
    train — not owed now)
13. Push end-to-end ring verification (webphone-android P1 + stack dialplan) **→ resolved — routed to ROADMAP § WORTH_CONSIDERING: the push seam shipped (/hooks/ring); the P1 shell + dialplan POST are consuming-stack work tracked there**
14. Consider `scripts/build-tw-css.sh` diff-gate (same doctrine as **→ resolved — delivered as the advisory tw-freshness CI lane + scripts/build-tw-css.sh --check local byte-compare (AGENTS.md formatting bullet)**
    contracts-fresh — CI-diff committed artifacts)
15. ~~voicemail transcribe-button test #37, 429-combined-load #5 (older open~~ done — both closed 2026-10-18: the transcribe-button test was verified pre-shipped and the 429 combined load is pinned by the flood spec (TODO_LIST test-debt row)
    ~~rows)~~
16. ~~ASR retry/backoff + toast #43/#44 (older open rows)~~ done — retry/backoff + toast were verified already-shipped, closed 2026-10-25 (TODO_LIST provider-hardening row)
17. webphone-android P1 shell next milestone (separate repo) **→ resolved — routed to ROADMAP § WORTH_CONSIDERING: the P1 Android shell lives in ~/projects/webphone-android, v0.1 buildable; device-train testing is the open work**
18. `.buildflow-baseline.json` staleness refresh (47 entries matched nothing, **→ resolved — routed to the standing watch calendar: quarterly buildflow re-check incl. the .buildflow-baseline.json audit, next 2026-12-20**
    3 stale runs — warned tonight)
19. ~~Review whether Deps.ProjectionStatus override should graduate to a~~ done — AGENTS.md now documents the Deps.ProjectionStatus test override (the /healthz readiness bullet and the wiring-parity pin)
    ~~documented testing idiom in AGENTS (it mirrors Deps.Probe)~~

## g) QUESTIONS (cannot figure out myself)

~~1. **The cqrs-htmx concurrent session**: its 19 in-flight files (docs-truth-~~
~~quartet, e2e refactor) landed on master tonight as daemon commits via my~~
~~branch fold-back. Is that session still active, and do you want a note in~~
~~that repo (or a ping) so it learns where its work landed?~~ moot — decayed owner question about a same-night concurrent cqrs-htmx session (§e 8 carries the same verdict)
2. **The 100/100 re-score is self-derived.** Want an independent fresh-session **→ resolved — answered: the 2026-11-04 fleet-libs audit affirmed 100/100 independently; the 2026-11-22 re-verify re-derived every citation (docs/review/libs/cqrs-htmx.md)**
re-derivation from the rubric before the report row is treated as
authoritative, or do you accept it as-is?
~~3. **M13 follow-up**: the README pointer landed via daemon-push, unreviewed by~~
~~PR. Leave it, or do you want it re-landed through a review flow once the~~
~~concurrent session's noise settles?~~ decided — the daemon push IS the landing flow here (AGENTS.md § Conventions: the auto-commit daemon commits AND pushes); no review re-landing is owed

— Executed by Crush (GLM-5.3), 2026-10-25.
