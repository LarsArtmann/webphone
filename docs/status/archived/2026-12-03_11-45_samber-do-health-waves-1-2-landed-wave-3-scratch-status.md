<!-- STATUS: point-in-time snapshot. Claims verified as of 11:45 CET, 2026-12-03. -->

> ARCHIVED 2026-12-04 (health follow-up cadence drain): superseded by the 15:33 and
> 19:05 reports of the same plan; all nine progress rows are struck with evidence.

# samber/do + health plan: waves 1–2 landed, wave 3 half-applied in scratch

> STATUS header of the plan
> ([docs/planning/2026-12-02_20-10_SUPERB-samber-do-health-honest-probes-pareto-plan.md](../planning/2026-12-02_20-10_SUPERB-samber-do-health-honest-probes-pareto-plan.md))
> still reads "PLAN, not started" — it is stale by two landed waves (T12 territory,
> not yet written).

**Scope:** this session's run only: the execution of the samber/do + health plan
waves 1–3, the 06:48 status report's landing hygiene, and what I noticed on the
way. Tree at report time: `main` at `908cea52`, working tree CLEAN, wave 3 exists
only in the `/tmp/wp-train` scratch copy.

**Verified line:** HEAD is clean (`git status` empty at 11:45); CI for the push
that carried wave 1 concluded GREEN (`scripts/ci-verdict.sh 2cccc643` rc 0);
wave 2 (`7e188b83`) and everything after it are unverified by CI at report time
(unpushed when last fetched; re-check before claiming).

**One-line state:** two of five waves are on `main` and green by local suites;
wave 3's CODE is written and builds in scratch, its TEST updates are written but
NOT applied, so wave 3 is correctly red until the next step below.

## a) Fully done (verified)

| #     | Item                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Evidence                                                                                                               |
| ----- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------- |
| ~~1~~ | ~~06:48 status report landed gate-clean: dprint fmt, `status-index.py` regen (70 reports), freshness~~ → done 2026-12-04                                                                                                                                                                                                                                                                                                                                          | ~~my report contributes 0 unharvested; daemon commits `507dd419`, `8f9e8c90`~~                                         |
| ~~2~~ | ~~CI verdict for wave 1 (`c498e15e`)~~ → done 2026-12-04                                                                                                                                                                                                                                                                                                                                                                                                          | ~~CI runs on the push tip only → `2cccc643` GREEN rc 0~~                                                               |
| ~~3~~ | ~~Wave 1 (T01 journal verdict, T05 journal leg, T06 tests)~~ → done 2026-12-04                                                                                                                                                                                                                                                                                                                                                                                    | ~~commit `c498e15e`; live idle proof in the 06:48 report~~                                                             |
| ~~4~~ | ~~Wave-1 linters: samber-linter `no health-washing found`; cqrs-lint only the two pre-existing keep-visible findings (E023, F032)~~ → done 2026-12-04                                                                                                                                                                                                                                                                                                             | ~~`/tmp/lint-wave1.log`~~                                                                                              |
| ~~5~~ | ~~Wave 2 / T03: CRM pair closure-built, ONE probe row named `crm`, registered only when configured; dead `*push.Fanout` and unnamed `asr.Provider` providers deleted~~ → done 2026-12-04                                                                                                                                                                                                                                                                          | ~~commit `7e188b83`; `internal/app/app.go`~~                                                                           |
| ~~6~~ | ~~Wave 2 / T04: `TestZeroConfigProbeIsPassAndCarriesNoCrmLeg` + `TestCRMSeamIsOneProbeRow`~~ → done 2026-12-04                                                                                                                                                                                                                                                                                                                                                    | ~~`internal/app/probe_rows_test.go`; mutation-proven: on the old wiring both FAIL (roll-up warn, 3 crm rows, 8 hits)~~ |
| ~~7~~ | ~~Wave 2 verification: scratch + real-tree build, vet, `internal/app`, `internal/arch`, server probe suites green; samber-linter clean (coverage 6/17, no finding)~~ → done 2026-12-04                                                                                                                                                                                                                                                                            | ~~landing run of `7e188b83`~~                                                                                          |
| ~~8~~ | ~~Depth after wave 2: app 1996/2010, server 5379/5380, no pin raised~~ → done 2026-12-04                                                                                                                                                                                                                                                                                                                                                                          | ~~`/tmp/depth.sh`~~                                                                                                    |
| ~~9~~ | ~~Library facts read in source before wave 3: `do.ProvideNamedValue` exists (v2.1.0 `di.go:107`, eager service, binds `HealthCheck` from the instance); `InjectorOpts.HealthCheckTimeout` only races when > 0; `*auditlog.Plugin` implements `RecordHealthCheckWithContext` (pass-through when off); `health.WithHealthRecorder` exists; `Probe.Evaluate(ctx)` is the test door when the dashboard is off (`/health/*` is a styled 404 there)~~ → done 2026-12-04 | ~~module cache `/mnt/buildcache/go-mod`~~                                                                              |

## b) Partially done

1. ~~**Wave 3 / T02 (injector-path timeout)**: code in scratch (`auditlog.go`:~~ done at `ffe10c80`
   ~~`healthCheckTimeout = 2s`, `opts.HealthCheckTimeout`) + `TestInjectorHealthIsBounded`~~
   ~~PASSES in scratch (2.00 s). Not landed.~~
2. ~~**Wave 3 / T07 (CRM health memo)**: code in scratch (`crm/client.go`: `healthMemoTTL`~~ done at `ffe10c80`
   ~~10 s, `healthTTL` field, `rememberHealthy`/`noteHealthy`, success-only memo;~~
   ~~server.go comment reworded). The three tests that must move with it are WRITTEN~~
   ~~in `/tmp/wave3_tests.py` but NOT applied — the scratch run is red for exactly~~
   ~~that reason: `crm_test.go:205` (old "3 probes = 3 hits" pin),~~
   ~~`TestCRMSeamIsOneProbeRow` (expects 1 hit per evaluation; the memo answers~~
   ~~1 over 4), `TestHealthzProbesTheCRMSeam/revoked…` (old "reddens within one~~
   ~~request" subtest). Each failure is the old contract meeting the new one, not~~
   ~~a code defect.~~
3. ~~**Wave-2 wave test** `TestCRMSeamIsOneProbeRow` needs a T07 adjustment: with~~ done at `ffe10c80`
   ~~the memo the honest pin is "one row, at most one upstream hit per TTL", not~~
   ~~one hit per evaluation.~~

## c) Not started

T08, T09, T10 (wave 4); T11, T12, T13, T14 (wave 5); the smoke run of the
wave-1 `healthz carries the journal leg` assertion; the docs debt (AGENTS.md,
plan §10 + STATUS header, TODO_LIST strike, README probe block, review errata,
lessons entry, upstream ask draft).

## d) Totally fucked up

Nothing on `main`. Scratch-only mistakes, all caught before landing:

- Ran the non-idempotent first version of the wave-3 edit script twice →
  duplicated `healthMemoTTL` + two methods in the scratch `client.go`. Cause: the
  skip rule tested "old anchor absent", but insertion anchors are a PREFIX of the
  inserted text. Fixed: skip when the NEW text is already present once.
- Then invoked the fixed script with the wrong root (`/tmp/wave3` instead of
  `/tmp/wp-train`), and the helper patch for `wave3_tests.py` aborted on a
  shape mismatch (its pairs are `(old, new)`, not `(style, old, new)`). Net: the
  code edits applied once (build + vet green), the test edits did not. This is
  the exact state to resume from.
- Wasted two runs on print-first plumbing (`getProbe` returns two values; a log
  line containing `WARN " was eaten by my own noise filter;`/health/*` 404s
  with the dashboard off).
- `/tmp/depth.sh` disappeared mid-session (recreated); `/tmp/wp-train` was
  exported at `8f9e8c90` and is 4 daemon commits behind HEAD — re-export or rely
  on the idempotent scripts at landing (the landing pattern does the latter).

## e) What we should improve

1. ~~**Resume cleanly:** apply `/tmp/wave3_tests.py` to the scratch (after fixing its~~ done at `ffe10c80`
   ~~skip rule), adjust `TestCRMSeamIsOneProbeRow` to the memo contract, re-run~~
   ~~crm + app + server probe suites, then land wave 3 with the atomic landing script.~~
2. ~~**Depth budget is the next wall:** app is 1996/2010; T02 adds ~12, T08 +2,~~ moot — wave 3 landed at app 2007/2010 and wave 4 held 2009/2010 (plan § 10 rows 3–4); the pin later fell to 1945 (CHANGELOG)
   ~~T09 +13 → ≈ 2023 unless ≈ 13 lines are trimmed in `app.go`/`auditlog.go`~~
   ~~(candidates: the 4-line "engine is GONE (A43)" history comment, the long asr~~
   ~~comment block, the `ShutdownError` doc). No pin may move.~~
3. ~~**T07 design note to record in plan §10:** a revoked token is now detected on~~ done — recorded in plan § 10 row 3: a revoked token surfaces within 10 s
   ~~`/healthz` at the first read after the memo expires (≤ 10 s; the timer polls~~
   ~~once a minute), not on the very next request. Accepted by plan D5; the server~~
   ~~and crm tests are being rewritten to pin exactly that.~~
   ~~4. **Edit-script discipline:** one script per wave, idempotency by "new text~~
   ~~present", and NEVER chain a script fix and a script run in one shell line.~~ → resolved — standing rule: docs/lessons.md § One-off rewrite scripts owe a dry run and a pure-deletion check (one script per wave, idempotent by its new text)
4. ~~**Foreign red in the docs battery (not mine, flagged):** report~~ resolved — the flagged report is dprint-clean today; its §f item 36 carries done 2026-12-03 at 1701b09f
   ~~`2026-12-03_06-50_number-first-lines-landed-ci-green-status.md` is unformatted~~
   ~~for dprint and carries 1 unharvested §f item (`nix flake check full (KVM backup~~
   ~~test)`), which puts audit-all at 83 > pin 82. Cadence sits at 69/69 with both~~
   ~~reports in. Fix-forward protocol: left untouched.~~
5. ~~**Plan hygiene:** the plan's STATUS header and §10 execution log should be~~ done — plan STATUS header reads EXECUTED 2026-12-03 with the wave commits; § 10 is the ledger
   ~~written per wave, not at the end; two waves are currently unrecorded.~~

## f) Next (ordered)

<!-- check-rows:ledger -->

| #                                                                                                                                                              | Item                                                                                                                                                                                               | Owner / note          |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------- |
| 1                                                                                                                                                              | ~~Apply wave-3 test edits + fix `TestCRMSeamIsOneProbeRow` to the memo contract; green in scratch~~ → done at `ffe10c80` — test edits landed with wave 3; pins mutation-proven (15:33 report §a 3) | this train, next step |
| 2                                                                                                                                                              | ~~Land wave 3 (T02 + T07) with CHANGELOG line, atomic commit~~ → done at `ffe10c80` — atomic wave-3 commit, 8 files +203/−37, CHANGELOG lines recorded (15:33 report §a 4)                         | this train            |
| 3                                                                                                                                                              | Live proof T07.5: dashboard on + counting fake CRM, ≈ 2 hits over 12 s                                                                                                                             | this train            |
| 4                                                                                                                                                              | Trim ≈ 13 app LOC without touching pins before wave 4                                                                                                                                              | this train            |
| 5                                                                                                                                                              | Wave 4 / T09 failed-build cleanup (`New` defer + `newCqrs` fail closure)                                                                                                                           | plan §3 D6            |
| 6                                                                                                                                                              | Wave 4 / T10 cleanup tests (partial-container shutdown, fd count around failed `newCqrs`)                                                                                                          | plan T10.1–T10.4      |
| 7                                                                                                                                                              | Wave 4 / T08 DI audit plugin as health recorder (`WithHealthRecorder`), print-first                                                                                                                | plan §3 D7            |
| 8                                                                                                                                                              | Wave 5 / T11 truth pass: `App.Shutdown` comment, README probe block, error-contract lag sentence, `health_crm_test.go` fence sentence (the stack does NOT fence the probes)                        | plan T11.1–T11.5      |
| 9                                                                                                                                                              | Wave 5 / T12 AGENTS.md: journal leg critical, lag clause gone, CRM one row, injector-path timeout, probes public via `location /`; ≤ 377 lines                                                     | plan T12.1            |
| 10                                                                                                                                                             | Plan: STATUS header + §10 rows for T01/T05/T06 (incl. the D1 ordering deviation), T03/T04, T02/T07                                                                                                 | this train            |
| 11                                                                                                                                                             | TODO_LIST: strike the P0 journal-leg row with evidence; re-point the four harvested rows to this plan (`--pre-flight` first)                                                                       | plan T12.3            |
| 12                                                                                                                                                             | `docs/lessons.md`: "lag is idle time — prove a health verdict against an IDLE system before promoting it"                                                                                          | plan T12.4            |
| 13                                                                                                                                                             | Review report errata block (annotate, never rewrite)                                                                                                                                               | plan T12.2            |
| 14                                                                                                                                                             | Cross-repo TODO row: public probes at the nginx vhost (`limit_req` + body scrub, or fence) + runbook sync row (a failed worker now pages)                                                          | plan T12.5, T11.4     |
| 15                                                                                                                                                             | Wave 5 / T13 upstream ask draft: backlog-aware projection staleness, `docs/drafts/cqrs-lite-asks/`                                                                                                 | owner files           |
| ~~16~~ done 2026-12-03 — the journal leg landed (`c498e15e`) and `TestHealthzProbesTheJournal` (`internal/server/healthz_test.go`) pins `/healthz` carrying it | ~~Smoke run on a fresh binary incl. the new `healthz carries the journal leg` check~~                                                                                                              | ~~plan T14.4~~        |
| 17                                                                                                                                                             | `BUILDFLOW_NO_RESULT_CACHE=1 buildflow` incl. branching-flow on the `CQRSHealth:` / `CRM:` / `ASR:` literal lines                                                                                  | plan T14.6            |
| 18                                                                                                                                                             | CI verdict for `7e188b83` and every later landed sha                                                                                                                                               | plan T14.7            |
| 19                                                                                                                                                             | Record the T07 revocation-detection delay (≤ 10 s) in README's probe block                                                                                                                         | with item 8           |
| 20                                                                                                                                                             | Owner: public-probe decision (limit_req + scrub vs loopback fence)                                                                                                                                 | plan §9.1             |
| 21                                                                                                                                                             | Owner: file the go-cqrs-lite ask and the samber/do recover issue, or keep drafts                                                                                                                   | plan §9.3             |
| 22                                                                                                                                                             | Owner: release timing / stack relock now that a broken journal pages                                                                                                                               | plan §9.4             |
| 23                                                                                                                                                             | Owner: docs-gate archive ritual (cadence at the 69 pin)                                                                                                                                            | 06:48 report §g       |
| 24                                                                                                                                                             | Trash `/tmp` leftovers at the end (`wp-train`, `wp-train-bin`, `wp-train-data-*`, helper scripts, logs)                                                                                            | this train            |

## g) Questions I cannot answer from the repo

1. **Public probes:** keep `/healthz`, `/livez`, `/startupz` reachable through the **→ resolved — routed to TODO_LIST "2026-12-02 samber/do + health review harvest" P2 cross-repo + upstream row (owner call)**
   stack's nginx `location /` with `limit_req` + 503-body scrub for non-loopback
   clients (keeps the off-host switchover proof), or fence them loopback-only like
   `/metrics` and `/health`?
2. ~~**Revocation delay:** is a ≤ 10 s blind window for a REVOKED CRM token on~~ decided — implemented as designed: the 10 s memo ships on every consumer path; a revoked token surfaces ≤ 10 s (commit `ffe10c80`; plan § 10 row 3)
   ~~`/healthz` (the price of the success memo) acceptable, or should the memo apply~~
   ~~only to the dashboard's batch path?~~
   ~~3. **Upstream filings:** GO to file the go-cqrs-lite backlog-aware-staleness ask~~
   ~~(T13) and the samber/do health-path recover issue, or keep both as drafts?~~ decided — the go-cqrs-lite ask stays a draft until the owner files it (TODO_LIST row "P2 cross-repo + upstream"); the samber/do recover call is parked with a trigger in the plan's owner-call table
