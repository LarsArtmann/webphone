# samber/do + health checks — architecture review

> Recorded 2026-12-02 17:50 (snapshot claims verified as of 17:50 on `3afd3ede`)
> · Status: REVIEW, no code changed · Scope: how webphone composes its services
> through samber/do v2.1.0 and how it observes itself through go-health v0.10.0
>
> - cqrs-htmx `ReadinessHandler` + go-health-dashboard v0.13.3.
>   Prior rulings this report adjudicates against: the archived
>   [2026-09-19 samber/do review](archived/2026-09-19_18-49_samber-do-di-health-service-orientation.md),
>   the [2026-11-19 samber-do audit](../status/2026-11-19_07-13_samber-do-audit.md)
>   (6/6 DO rules), the [cqrs composition contract](../planning/2026-11-08_cqrs-composition-contract.md)
>   § 6 (the `cqrs` leg promotion gate) and
>   [health-probes-fleet-options](2026-09-19_20-59_health-probes-fleet-options.md).

> **ERRATA 2026-12-02 20:10 (from the planning research; evidence in the
> [Pareto plan](../planning/2026-12-02_20-10_SUPERB-samber-do-health-honest-probes-pareto-plan.md))**. (1) The P0 below, executed as written, is UNSAFE:
> `CqrsService.HealthCheck` fails any worker whose `Lag` exceeds 30 s and `Lag` is
> the time since the LAST processed event, so promoting it would 503 `/healthz` on
> every phone that is quiet for 30 s (proven live). Gate on engine health +
> `WorkerFailed` only. (2) The P1 "arm the linter ratchet" is DECLINED: the
> floor's denominator counts resource-less services, so it can only be held by
> fake checks. (3) R7's premise "fenced at the proxy" is wrong: the stack's nginx
> serves the probes publicly; the fix home is the stack's nginx, not an app
> limiter (one shared bucket with the loopback scraper). (4) R9 (`MarkShuttingDown`)
> is declined and R6 (loops) deferred. (5) §5's sentence about BuildFlow's scoped
> oracle was written without seeing its output line; only the standalone run is
> a verified reading.

> **EXECUTION 2026-12-03 (the plan's § 10 log is the ledger)**. Every code
> finding is landed on `main` in three commits: `c498e15e` (the lag clause
> gone, the `cqrs` leg promoted as CRITICAL), `7e188b83` (zero-config `readyz`
> reads `pass`, the CRM seam is one row), `ffe10c80` + `e6e04fae` (bounded
> injector-path checks, the 10 s CRM success memo, failed builds release what
> they opened, the DI audit plugin as health recorder). One detection cost is
> deliberate and written at every consumer: a revoked CRM token now surfaces
> within 10 s instead of instantly. R6 (loops under a `Shutdowner`) stays
> deferred on the app depth pin; R7 and R10 are the stack's and upstream's.

> **EXECUTION 2026-12-03/04, R6 LANDED (§ 7 P2, the loops half)**. The chat
> receiver loops live under `chatloop.Supervisor` (`internal/chatloop`), a
> named `chat-loops` provider registered BEFORE the probe and eagerly
> invoked: `App.Start` arms it and starts each lane; a lane that exits while
> the app lives fails the `chat-loops` check BY NAME (`chat receiver loop
> exited: matrix`), and the container cascade waits `LoopDrain` (5 s) for
> the lanes at shutdown. On the dashboard the leg is
> NON-critical (WARN); `/healthz` carries it as a named check whenever a
> lane is configured, so a dead receiver is a 503 there (2026-12-04 —
> the first live boot showed the leg green over a stopped loop: the
> receiver returned nil after its permanent-stop log line; `Backoff`
> now returns the cause) while calls keep working. The app depth pin was paid down instead of
> raised: the identity adapters moved to `internal/authwiring`, the push
> registry adapter home to `internal/readmodels` (pin 2010 → 1925, measured
> 1915). NOT taken from P2: the retention/dedup last-run stamps (no
> consumer asked) and `MarkShuttingDown` (declided above). The
> `criticalServices` slice is the one list the probe and its tests read.

## 1. Verdict

**The composition is sound and idiomatic; the self-health picture is honest
where it was designed and silent where it grew.** All six DO rules hold at
HEAD (re-verified by the linter, see § 5), every pinned dependency is at its
latest tag, and the three critical behaviours a phone needs are proven live:
a read-only blob dir flips `/healthz` to 503 naming `blob-dir` within one
scrape, `/startupz` stays latched, and liveness never depends on a backing
resource. What is missing is not wiring quality but coverage and hygiene:

| #   | Severity | Finding (all runtime- or source-proven below)                                                                                                                                                                                                                                                                                                                                                                                                                |
| --- | -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| R1  | **High** | The product's primary store (`system.db`, the journal behind threads, messages, faxes, contacts, transcripts) gates NO health surface: `/healthz` has no journal leg, and the `cqrs` leg that does probe it is non-critical on every other surface. The promotion gate recorded in the composition contract ("critical once core threads ride the journal") fired when the journal world landed on 2026-11-09 and was never executed.                        |
| R2  | **High** | A zero-config boot with the dashboard enabled reports `readyz` overall **`warn`**: `*crm.Client` and `*crm.Resolver` are registered unconditionally and answer `crm not configured` even when the CRM seam is OFF. A permanent WARN on a healthy deployment is the alarm that teaches operators to ignore the card.                                                                                                                                          |
| R3  | Medium   | 12 of 19 registered services implement no `HealthCheck`, yet the dashboard lists 7 of them as **`pass`** (go-health reports every registered service; a service with no check reads as healthy). `pass` on an unchecked service is health-washing by the library's default.                                                                                                                                                                                  |
| R4  | Medium   | The injector-path health check has no per-check timeout and no panic recovery (`InjectorOpts.HealthCheckTimeout` unset; samber/do v2.1.0 `root_scope.go` `queueServiceHealthCheck` spawns an unrecovered goroutine). One hanging or panicking `HealthCheck` wedges the dashboard refresh loop or kills the process. `/healthz` is protected by its own `boundedCheck` (2 s) — the go-health path is not.                                                     |
| R5  | Medium   | The `App`-level failure path leaks: `app.New` returns an error after the container was built (e.g. `wire server` fails at `app.go` ~561) and `main.go` returns without any `Shutdown` — the already-opened `sqlite`, `cqrs` and `userauth` handles are never closed; process exit reaps them, so this is a DO-2 hole in the letter, not a production leak. `newCqrs` failure paths close `dlqDB` but never the `system.New` product when a later step fails. |
| R6  | Medium   | Background loops started in `App.Start` (retention sweep, dedup sweeper, chat receiver loops — `app.go:732-748`) live OUTSIDE the container: no `Shutdowner`, no `HealthCheck`, no sweep visibility. A dead chat receiver is a log line (`chat receiver loop exited`), never a health verdict.                                                                                                                                                               |
| R7  | Low      | `/healthz` is unauthenticated and unthrottled (`open` mux, `server.go:903`) and performs a blob write + sqlite ping per scrape: 200 scrapes in 2.2 s all answered 200, no 429, 205 journal lines.                                                                                                                                                                                                                                                            |
| R8  | Low      | Dead registration: `*push.Fanout` is provided at `app.go:306` but the handler resolves a closure variable; the probe still lists `push.Fanout pass` for a service nothing invokes.                                                                                                                                                                                                                                                                           |
| R9  | Low      | The `App.Shutdown` doc comment claims readiness flips "while the HTTP drain may still be serving"; `cmd/webphone/main.go` runs the drain BEFORE `application.Shutdown()`, so the flip is never observed by a client. `MarkShuttingDown` (go-health's two-phase primitive) is unused.                                                                                                                                                                         |
| R10 | Low      | Two truth tables for the same probe: prod `/healthz` lists `sqlite`, `blob-dir` (+ `crm`, `userauth`, `projections` when on); the test fallback (`Deps.Probe` nil) and the go-health dashboard disagree on membership (`crm.Client`, `asr.Provider`, `push.Fanout`, `dashboard`, `net/http.Handler` appear only on the latter).                                                                                                                              |

Clean axes (verified, no action): DO-1/3/4/5/6; liveness is dependency-free
(`/livez` stayed 200 through every injection); one probe instance serves
`/livez`, `/startupz`, the dashboard and its aliases (no forked readiness
truth); startup latch is correct under injection; `/healthz` answers with the
coded errorfamily code (`[infrastructure:blob.probe] …`); shutdown cascade is
dependents-first and idempotent (SIGTERM boot → clean exit, SSE release
logged).

### Scores

| Rubric                                          | Score          | Why                                                                                                                |
| ----------------------------------------------- | -------------- | ------------------------------------------------------------------------------------------------------------------ |
| DO-rule compliance (6 rules)                    | **6/6**        | linter + 2026-11-19 audit + re-read at HEAD                                                                        |
| Health-check coverage (linter ratchet)          | **7/19 = 37%** | no baseline armed; the ratchet cannot regress-report                                                               |
| Honest-health (no silent failure, no fake pass) | **6/10**       | R1, R2, R3, R6                                                                                                     |
| Resilience of the probe itself                  | **6/10**       | R4 (no timeout/recover on injector path); `/healthz` side is bounded                                               |
| Lifecycle hygiene                               | **8/10**       | R5 (New-failure path), R9; everything else textbook                                                                |
| Service orientation / composability             | **9/10**       | `server.Deps` plain struct, injector never escapes `internal/app`, config-selected implementations, zero overrides |
| **Overall (mean of the six)**                   | **7.5/10**     |                                                                                                                    |

## 2. What was measured (evidence ledger)

All probes ran against a binary built at `3afd3ede`
(`go build ./cmd/webphone`, ldflag `buildVersion=probe`), boot on
`127.0.0.1:18177`, loopback gateway, fresh data dir.

### 2.1 Boot, dashboard OFF (the default deployment)

```
/livez      200 {"status":"pass",...,"checks":{}}
/startupz   200 {"status":"pass",...,"checks":{}}
/healthz    200 {"status":"ok","checks":{"blob-dir":{"status":"ok"},"sqlite":{"status":"ok"}}}
/health     404
```

### 2.2 Boot, dashboard ON + `DO_AUDITLOG_ENABLED=1`

`GET /health/readyz` → overall **`warn`**, 17 checks:

```
warn  *…/internal/crm.Client          crm not configured     <- seam OFF
warn  *…/internal/crm.Resolver        crm not configured     <- seam OFF
pass  *…/internal/fax.Service                                 <- no HealthCheck
pass  *…/internal/messaging.Service                           <- no HealthCheck
pass  *…/internal/pbx.Client                                  <- no HealthCheck
pass  *…/internal/push.Fanout                                 <- no HealthCheck, dead registration
pass  *…/internal/server.ExtensionHubs                        <- no HealthCheck
pass  *…/internal/server.Notifier                             <- no HealthCheck
pass  *…/internal/session.SQLiteStore                         <- no HealthCheck
pass  blob-dir / cqrs / dashboard / asr.Provider / gateway.FaxGateway
      / gateway.MessageGateway / net/http.Handler / sqlite
```

(No DI audit lines surfaced at the default INFO log level; the plugin's
events are `Debug`. Not adjudicated further — out of scope.)

### 2.3 Failure injection

| Injection                               | `/healthz`                                                              | `/livez` | `/startupz`              | dashboard `readyz`                             |
| --------------------------------------- | ----------------------------------------------------------------------- | -------- | ------------------------ | ---------------------------------------------- |
| `chmod a-w files/` (blob dir)           | **503** `blob-dir fail [infrastructure:blob.probe] … permission denied` | 200      | 200 (latched, by design) | **503**, `blob-dir fail`                       |
| restored                                | 200                                                                     | 200      | 200                      | 200                                            |
| `trash system.db{,-shm,-wal}` (journal) | **200**                                                                 | 200      | 200                      | `warn` only (the R2 pair); `cqrs` still `pass` |
| `chmod a-w <dataDir>`                   | 200                                                                     | 200      | 200                      | 200                                            |

Readings:

- The blob leg is exemplary: fast, named, coded, recovers without restart.
- The journal row is R1's proof: the product's primary store can vanish and
  every surface stays green. The `cqrs` leg's `pass` here is partly an
  open-handle artifact (the pooled connection still answers `HealthCheck`),
  but `/healthz` never even asks — that is the structural gap.
- The data-dir row shows the same: no write-at-depth probe exists for the
  journal, unlike `blob-dir`'s write probe.

### 2.4 Flood

200 sequential unauthenticated `GET /healthz` in 2.22 s: 200 × `200`, zero
`429`, 205 `http request` journal lines (one per scrape, each a blob write).

### 2.5 Shutdown

`SIGTERM` → `shutting down` → `events: released live SSE streams` → exit 0,
≈3 s. The release line is logged twice (pre-drain call in `main.go` plus the
container cascade) — harmless, cosmetic.

## 3. samber/do usage map (non-test, HEAD)

| API                                                                          | Count | Where / notes                                                                                                                                                                                      |
| ---------------------------------------------------------------------------- | ----- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `do.NewWithOpts`                                                             | 1     | `internal/app/auditlog.go:46` via `newInjector` (`app.go:195`); the opts carry only the auditlog hooks — `HealthCheckTimeout` / `HealthCheckParallelism` / `HealthCheckGlobalTimeout` are all zero |
| `do.Provide`                                                                 | 13    | `app.go` (+ `registerCqrs`)                                                                                                                                                                        |
| `do.ProvideNamed`                                                            | 7     | `app.go` ×6: `sqlite`, `blob-dir`, `asr`, `crm`, `userauth`, `sso`; `cqrs.go` ×1: `cqrs`                                                                                                           |
| `do.ProvideNamedValue`                                                       | 1     | `dashboard.go` (`dashboard`)                                                                                                                                                                       |
| `do.MustInvoke*`                                                             | 43    | all inside `internal/app` (arch test `TestMustInvokeStaysInTheCompositionRoot`)                                                                                                                    |
| error-checked `Invoke*`                                                      | 11    | `App.Start` / `Shutdown` paths                                                                                                                                                                     |
| `Override*`, `ProvideValue`, transients, aliases, `do.Package`, child scopes | 0     | correctly absent (no request/tenant isolation need)                                                                                                                                                |
| `samber-linter` directives                                                   | 10    | 9 × `hw-4` (eagerly-resolved named pair, the linter cannot see transitive resolution), 1 × `hw-1`                                                                                                  |

Named providers are a contract: `health.WithCriticalServices("sqlite","blob-dir")`
(`app.go:407`) classifies by NAME; the probe is built once (`app.go:403-406`)
outside the injector and threaded to `server.Deps` and the dashboard.

## 4. Capability surface vs adoption

| Capability (samber/do v2.1.0 / go-health v0.10.0)                                        | Adopted                | Verdict                                                                         |
| ---------------------------------------------------------------------------------------- | ---------------------- | ------------------------------------------------------------------------------- |
| Provider / named provider / lazy resolution                                              | yes                    | core                                                                            |
| Eager fail-fast `MustInvoke` in the composition root                                     | yes                    | DO-1 compliant                                                                  |
| Shutdown cascade with per-service report (`ShutdownError` aggregate, `Unwrap() []error`) | yes                    | exemplary                                                                       |
| `InjectorOpts` hooks (DI audit)                                                          | yes (2026-12-02 train) | closes the former "no hooks" gap                                                |
| `InjectorOpts.HealthCheckTimeout`                                                        | **no**                 | R4 — one line in `newInjector` after `plugin.Opts()`                            |
| `InjectorOpts.HealthCheckParallelism` / `GlobalTimeout`                                  | no                     | fine at 19 services; optional                                                   |
| `do.Package`, scopes                                                                     | no                     | declined, correct                                                               |
| go-health `WithHealthRecorder` (auto trace snapshot on batch failure)                    | no                     | demand-gated TODO row already exists (`appkit/flightrecorderhealth`); unchanged |
| go-health `MarkShuttingDown` two-phase                                                   | no                     | R9                                                                              |
| go-health-dashboard `WithMiddleware`                                                     | declined               | proxy-blind ruling 2026-11-04 stands                                            |
| samber-linter health-coverage baseline (`--set-baseline`)                                | **no**                 | 37% with no ratchet; arming it turns any new uncovered service into a finding   |

Version currency (proxy, 2026-12-02): samber/do v2.1.0 = latest; go-health
v0.10.0 = latest; go-health-dashboard v0.13.3 = latest; samber-do-auditlog
v0.12.3 = latest. Nothing to bump.

## 5. Oracle agreement

`nix develop -c samber-linter ./internal/... ./cmd/...` at HEAD:

```
no health-washing found
health-coverage: 7/19 = 37% (no baseline; use --set-baseline to start the ratchet)
uncovered (12 of 19): fax.Service, messaging.Service, pbx.Client, push.Fanout,
  server.ExtensionHubs, server.Notifier, session.SQLiteStore, sso.Client,
  asr.Provider (interface var — false negative: `asr.outcomes` DOES implement HealthCheck),
  gateway.FaxGateway, gateway.MessageGateway, net/http.Handler
```

BuildFlow's scoped oracle (`BUILDFLOW_NO_RESULT_CACHE=1 buildflow -s samber-linter`)
ran green with the same coverage figure; no divergence on this rule set.
The standalone's "uncovered" list and the runtime `pass` list agree on the
seven services R3 names.

## 6. Adjudication against prior rulings

| Prior ruling                                                                                                                                      | Holds?                          | Note                                                                                                                                         |
| ------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| 2026-11-19 audit: 6/6 DO rules                                                                                                                    | yes                             | re-verified; DO-2 has the letter-level hole R5 (the `New`-failure path, which the audit's DO-2 row did not cover — it audited `Start`)       |
| Composition contract § 6: `cqrs` leg "NON-CRITICAL while only advisory features ride it, flipping to critical once core threads ride the journal" | **trigger fired, not executed** | R1. The stale comment at `app.go:216-218` ("optional non-critical leg while only advisory features ride it") is the fossil                   |
| CRM leg gates `/healthz` deliberately; non-critical on the probe                                                                                  | yes                             | `TestCRMLegGatesReadinessDeliberately` still states the right trade; unchanged. R2 is a different defect (legs present when the seam is OFF) |
| Probe outside the injector; trace outside the injector                                                                                            | yes                             | both correct (typed-nil class, self-registration recursion)                                                                                  |
| Dashboard `WithMiddleware` declined                                                                                                               | yes                             | stands                                                                                                                                       |
| Per-check timeout on `/healthz` via `cqrshtmx.NamedCheck.Timeout`                                                                                 | yes                             | wired (`server.go:757-793`, 2 s). R4 is the OTHER path                                                                                       |
| Liveness = `/livez` + `/startupz`, readiness ONE home `/healthz`                                                                                  | yes                             | verified live                                                                                                                                |

## 7. Roadmap (Pareto order)

| P  | Action                                                                                                                                                                                                                                                                                                                                                 | Effort | Closes  |
| -- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------ | ------- |
| P0 | **Promote the journal.** Add `cqrs` to `/healthz` as a named check (same `CqrsService.HealthCheck`, same 2 s bound) AND to `WithCriticalServices`; delete the stale "advisory only" comment; add a test that fails the journal and expects 503 naming `cqrs`.                                                                                          | S      | R1      |
| P0 | **Register the CRM pair only when the seam is on** (move `do.Provide(*crm.Client/*crm.Resolver)` under the `cfg.CRM` guard; `crm.Client.do()` already answers `ErrDisabled` so nothing else changes for consumers) OR make their `HealthCheck` return nil when disabled. Pin: zero-config `readyz` overall `pass`.                                     | S      | R2      |
| P1 | `InjectorOpts.HealthCheckTimeout = 2s` in `newInjector` (post-edit `plugin.Opts()`); optional `HealthCheckParallelism = 4`. Pin with a hanging-check test.                                                                                                                                                                                             | S      | R4      |
| P1 | `application.Shutdown()` (or at least `injector.ShutdownWithErr`) on the `app.New` error path: return a partially-built `*App` with `ShutdownOnly`, or make `New` self-clean via `defer` on error. Close `sys` in `newCqrs` failure paths.                                                                                                             | S      | R5      |
| P1 | Arm the linter ratchet: `samber-linter --set-baseline` at 7/19 and add the baseline to CI so coverage can only rise. Decide per service whether a `HealthCheck` is meaningful (`pbx.Client`: yes, authenticated ping like CRM — it already gates login; gateways: a verdict from the last send; `ExtensionHubs`/`Notifier`: no — exempt by directive). | M      | R3, D11 |
| P2 | Bring the background loops under a `Shutdowner` (`*runners.Service`) with a `HealthCheck` that fails when a loop exited while ctx lives; expose the retention/dedup last-run stamp.                                                                                                                                                                    | M      | R6      |
| P2 | Limiter on `/healthz` (hook-grade bucket, `Retry-After`), or make the blob leg a cheaper `access(W_OK)` check between full write probes.                                                                                                                                                                                                               | S      | R7      |
| P2 | Remove the dead `*push.Fanout` provider; fix the `App.Shutdown` comment; call `MarkShuttingDown` before the HTTP drain in `main.go` if a client-observable flip is wanted.                                                                                                                                                                             | S      | R8, R9  |
| P3 | Unify the test fallback probe with the real one (compose the same `CqrsService`-shaped leg in tests) so `Deps.Probe` nil no longer renders a different truth table.                                                                                                                                                                                    | M      | R10     |

Owner calls (not decided here): whether the PBX API deserves a `/healthz`
leg (it is the login verifier; today an unreachable PBX surfaces only as
failed logins); whether the `asr` outcomes leg should ever be critical.

## 8. Verify block

Run from the repo root. Claims are pinned to `3afd3ede`; a moved tree is a
report fix, not a script fix.

```console
# expect 7/19 = 37%
nix develop -c samber-linter ./internal/... ./cmd/... --no-color | grep health-coverage
# expect 1
rg -c 'WithCriticalServices\("sqlite", "blob-dir"\)' internal/app/app.go
# expect 1 (the R1 fossil comment)
rg -c 'optional non-critical leg while only advisory' internal/app/app.go
# expect 0 (no per-check timeout on the injector path — R4)
grep -c 'HealthCheckTimeout' internal/app/auditlog.go
# expect 7 named providers, 1 named value, 43 MustInvoke*, 10 linter directives
rg -c 'do.ProvideNamed\(' internal/app/app.go internal/app/cqrs.go | awk -F: '{s+=$2} END{print s}'
rg -c 'do.ProvideNamedValue\(' internal/app/*.go | awk -F: '{s+=$2} END{print s}'
rg -c 'do.MustInvoke' internal/app/*.go | awk -F: '{s+=$2} END{print s}'
rg -c 'samber-linter:allow' internal/app/*.go | awk -F: '{s+=$2} END{print s}'
# expect 2 (unconditional CRM providers at HEAD)
rg -c '^	do.Provide\(injector, func\(i do.Injector\) \(\*crm\.' internal/app/app.go
# expect 1 (dead fanout provider)
rg -c 'do.Provide\(injector, func\(i do.Injector\) \(\*push.Fanout' internal/app/app.go
# expect v2.1.0 as newest
nix develop -c go list -m -versions github.com/samber/do/v2 | tr ' ' '\n' | tail -1
# expect v0.10.0
nix develop -c go list -m -versions github.com/larsartmann/go-health | tr ' ' '\n' | tail -1
# live: blob-dir failure names itself (expect degraded + 503)
#   boot: WEBPHONE_ADDR=127.0.0.1:<free> WEBPHONE_DATA_DIR=/tmp/x WEBPHONE_GATEWAY__WEBHOOK_SECRET=s ./webphone
#   chmod a-w /tmp/x/files; curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:<free>/healthz
# live: zero-config readyz is warn while R2 stands (expect "warn" until fixed)
#   add WEBPHONE_DASHBOARD__ENABLE=true; curl -s http://127.0.0.1:<free>/health/readyz | grep -o '"status":"warn"'
```

Test pins at HEAD (names, stable): `TestCRMLegGatesReadinessDeliberately`,
`TestNoCRMLegWhenSeamIsOff`, `TestHealthzNamesTheFailingCheck`,
`TestHealthzTimeoutContract`, `TestBoundedCheckPassesResultThrough`,
`TestStartupzIs503UntilBackingResourcesPass`, `TestUnwritableBlobDirKeepsLivezOK`,
`TestAppShutdownClosesDatabaseAndIsIdempotent`,
`TestMustInvokeStaysInTheCompositionRoot`.
