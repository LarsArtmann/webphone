# SUPERB plan: samber/do + health — honest probes without a paging incident

> STATUS: EXECUTED 2026-12-03 (waves 1-4 on `main`: `c498e15e`, `7e188b83`, `ffe10c80`, `e6e04fae`; wave 5 = docs + the T13 draft; R6 and the public-probe owner call stay open in TODO_LIST; § 10 is the ledger). Created 2026-12-02 19:52 CET, landed 20:10 CET at HEAD `254277db` (CI green on `f68cf4c6` per the leverage session's 19:09 report; other sessions hold in-flight edits under `internal/config` and `internal/domain`, none in this plan's files).
> Inputs: the review
> [docs/architecture-understanding/2026-12-02_17-50_samber-do-health-architecture.md](../architecture-understanding/2026-12-02_17-50_samber-do-health-architecture.md)
> (findings R1–R10), this session's follow-up research (§0 below: three library
> fact sheets, a live boot, and one sandbox test), the cqrs composition
> contract § 6 (the `cqrs`-leg promotion gate), TODO_LIST section
> "2026-12-02 samber/do + health review harvest". Living backlog stays
> TODO_LIST.md; this file is the snapshot and the execution log (§10).
> Format: Markdown with a mermaid execution graph (§6), as requested.

## 0. What the follow-up research established (facts the plan rests on)

Every claim below was read in source or observed live on 2026-12-02.

1. **The existing journal health verdict is idle-blind.** `CqrsService.HealthCheck`
   (`internal/app/cqrs.go`) fails a worker whose `Lag` exceeds
   `cqrsWorkerLagBound` (30 s). In go-cqrs-lite projectionhost v4.7.2
   `worker.lagDuration` is `time.Since(lastProcessedAt)` — the time since the
   LAST processed event, not a backlog. PROVEN LIVE: boot, one inbound message
   through `/hooks/message`, wait; at event+32 s the dashboard's `readyz` read
   `cqrs warn [infrastructure:cqrs.worker_lag] projection worker "projections"
   lag 32.2s beyond the 30s bound` on a perfectly healthy, merely quiet, system.
   Consequence: the review's P0 ("promote the existing check to `/healthz`")
   would have made `telephony-health` page every phone that is quiet for 30 s.
2. **The journal worker is batch-mode.** A sandbox test (throwaway, in a
   /tmp copy, never in the repo) printed the worker status after boot:
   `running` during the initial drain, then `stopped`; after one event:
   `running` again for about one second, then `stopped`. It is never `live`
   between bursts. So a cqrs-htmx-style "draining = not ready" predicate
   would 503 for about one second after every journal event — also wrong for
   an endpoint polled every 60 s. The only durable verdict a 60 s alarm can
   carry is `WorkerFailed` plus the engine health.
3. **`telephony-health` never restarts; it pages.** The stack curls
   `/healthz` every 60 s (`OnFailure=` alert webhook). A false 503 is a page,
   not a restart — still an incident for the operator.
4. **The probes are PUBLIC through the stack's nginx.** `/healthz`, `/livez`,
   `/startupz` fall under `location /` in the stack's `web.nix`; only
   `= /health`, `/health/` and `= /metrics` are loopback-fenced
   (`allow 127.0.0.1; deny all`). No `limit_req` exists anywhere in the stack.
   The dashboard fence's own comment states the reason: "an unauthenticated
   health surface names the internal checks and the deployment version to any
   scanner". The 503 body of `/healthz` carries OS error text with the data
   dir path. (The review's "fenced at the proxy" premise was wrong.)
5. **An app-side limiter would page.** nginx proxies from `127.0.0.1`, the
   same peer key as the loopback health timer: one shared bucket. A public
   flood would 429 the scraper and page. The only correct home for public
   flood control is the stack's nginx.
6. **go-health has an `Off` verdict.** `health.Off(detail)` renders status
   `off` (pass tier, never warns the roll-up). Service packages in webphone
   import no go-health today (only `internal/app` and `internal/server` do),
   and that boundary is worth keeping.
7. **With the dashboard on, the CRM seam is probed three times per second.**
   The unnamed `*crm.Client`, the unnamed `*crm.Resolver` and the named `crm`
   alias all carry the same authenticated HTTP check, and the cached probe
   refreshes every second (`probeRefresh`). The code comment "Two local checks
   per second are noise" predates the CRM leg. A CRM-less boot lists the pair
   as `warn` (`crm not configured`) because both are registered
   unconditionally (`CRM: do.MustInvoke[*crm.Resolver](i)` needs the unnamed one).
8. **The injector-path health check has no timeout and no recover.**
   `InjectorOpts.HealthCheckTimeout` is unset in `newInjector`; samber/do
   races the check against the timeout only when it is > 0; nothing on that
   path recovers a panic (upstream fact, also documented in go-health's
   AGENTS). `/healthz` is bounded separately (`checkTimeout`, 2 s).
9. **samber-linter's coverage floor is a trap for this repo.** The
   denominator counts every non-alias registration, including services with
   no owned resource and interface-typed providers (a documented false
   negative: `asr.Provider`). An allow directive does not change the
   denominator. Arming the baseline would make every future resource-less
   service a CI failure unless someone writes a fake check or re-baselines —
   the exact health-washing the linter exists to prevent (its README opening
   says so). The finding rules already gate at zero ("no health-washing found"
   exits non-zero on any finding).
10. **The depth budget is the binding constraint.** `internal/app` measures
    2004 of 2010 LOC, `internal/server` 5370 of 5380 (the test counts every
    non-test line, comments included). Every task below carries a LOC ledger
    and the pair ends NET ZERO OR BELOW in both packages.
11. **The recorder seam is one option away.** `health.WithHealthRecorder(plugin)`
    is the documented wiring for samber-do-auditlog; the plugin implements the
    plain recorder (pass-through when disabled). The library-policy session
    listed "health-check recording not wired" as its open item.
12. **Everything is still open at HEAD.** The lag clause, the unconditional CRM
    pair, the dead `*push.Fanout` provider, the two-site critical list and the
    shutdown-less `app.New` failure path are all present; CHANGELOG
    `[Unreleased]` carries no health line.

## 1. Errata to the 2026-12-02 review (read before executing anything there)

| Review said                                                  | Correction                                                                                                                  | Why                                                                                                                                                                                                                                                                                                             |
| ------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| P0: add `cqrs` to `/healthz` with the existing `HealthCheck` | Do it, but FIRST delete the lag clause (T01); gate on engine health + `WorkerFailed` only                                   | Fact 1–2: the lag clause pages every quiet phone                                                                                                                                                                                                                                                                |
| P1: arm the samber-linter health-coverage baseline           | DECLINED                                                                                                                    | Fact 9: the floor can only be held by fake checks                                                                                                                                                                                                                                                               |
| R7 `/healthz` unthrottled: Low, "fenced at the proxy"        | Upgraded to Medium, cross-repo: the probes are public; fix is nginx `limit_req` (+ optional body scrub), not an app limiter | Facts 4–5                                                                                                                                                                                                                                                                                                       |
| R9: consider `MarkShuttingDown` before the drain             | DECLINED                                                                                                                    | The flag only affects go-health's readiness handler, mounted solely under the loopback-fenced dashboard; `/healthz` is a different handler and the listener closes at drain anyway. Fix the lying comment only                                                                                                  |
| R6: bring background loops under a `Shutdowner` + health leg | LANDED 2026-12-03                                                                                                           | `chatloop.Supervisor` in `internal/chatloop`: the receivers run under ONE `ShutdownerWithError` the cascade waits on (own cancel, 5 s bound) and the probe carries a non-critical `chat-loops` leg that names a lane which exited while the app lived. Reopened by the `authwiring` carve (app pin 2010 → 1920) |
| R3: 7 unchecked services render `pass`                       | Partly fixed by construction (T03 removes three rows); the rest is DECLINED per service (§2.3)                              | Facts 6, 9                                                                                                                                                                                                                                                                                                      |
| R10: test fallback probe differs from prod                   | Closed for the journal by T05 (the fallback gains the same `cqrs` leg)                                                      | —                                                                                                                                                                                                                                                                                                               |

New findings this research added: **R11** idle-blind lag false alarm (fact 1),
**R12** CRM probed 3×/s with the dashboard on (fact 7), **R13** probe bodies
public (fact 4).

## 2. What we should really do (the Pareto cut)

### 2.1 Value model

100 points across the deliverables, weighted by what the operator and the
phone's users actually feel: an alarm that only fires when something is
broken, a dashboard that is green when the system is, no self-inflicted load
on a neighbour, and future sessions that do not re-derive or re-break this.

| WP        | Delivers                                                         | Value   | Effort                  | Impact / effort |
| --------- | ---------------------------------------------------------------- | ------- | ----------------------- | --------------- |
| T01       | Journal verdict stops false-alarming (lag clause gone)           | 14      | 40 min                  | 0.35            |
| T05       | Journal gates `/healthz` + startup latch, done right             | 16      | 50 min                  | 0.32            |
| T03       | CRM seam: one honest probe row; three dead rows gone             | 13      | 45 min                  | 0.29            |
| T02       | Injector-path health check bounded to 2 s                        | 8       | 30 min                  | 0.27            |
| T11       | Truth pass: comments, README, CHANGELOG, error registry          | 9       | 45 min                  | 0.20            |
| T04       | Zero-config probe pinned: `pass`, no crm row                     | 6       | 35 min                  | 0.17            |
| T07       | CRM health memo: 1 req/s becomes ≤ 6 req/min                     | 8       | 55 min                  | 0.15            |
| T12       | Memory + ledger: AGENTS, review errata, TODO, lessons, hand-offs | 7       | 55 min                  | 0.13            |
| T06       | Journal leg tests (server, app, fallback, smoke)                 | 5       | 45 min                  | 0.11            |
| T08       | DI audit plugin records health batches                           | 4       | 35 min                  | 0.11            |
| T09       | Failed build releases its container and journal                  | 4       | 40 min                  | 0.10            |
| T13       | Upstream ask draft: backlog-aware staleness                      | 2       | 30 min                  | 0.07            |
| T10       | Cleanup tests                                                    | 2       | 35 min                  | 0.06            |
| T14       | Verification tail: suites, smoke, buildflow, CI                  | 2       | 75 min                  | 0.03            |
| **Total** |                                                                  | **100** | **615 min (10 h 15 m)** |                 |

### 2.2 The tiers (cut by value; effort shares are the real ones, not the textbook's)

| Tier                     | Work packages                | Cumulative value | Effort  | Share of effort |
| ------------------------ | ---------------------------- | ---------------- | ------- | --------------- |
| **The 1% → 51%**         | T01, T05, T03, T02           | 51               | 165 min | 27%             |
| **The 4% → 64%**         | + T11, T04                   | 66               | 245 min | 40%             |
| **The 20% → 80%**        | + T07, T12                   | 81               | 355 min | 58%             |
| **The other 80% → 100%** | T06, T08, T09, T13, T10, T14 | 100              | 615 min | 100%            |

The textbook 1/4/20 effort shares are not reachable here because the review
already did the funnel: of its 10 findings plus this session's 3, seven become
code (R1, R2, R4, R5, R8, R11, R12; R3 partly), three are declined or deferred
with written reasons (R3 per service, R6, R9), two become hand-offs (R7, R13)
and one closes by construction (R10). What IS
the textbook "1%": ten minutes of reading `lagDuration` (fact 1) turned the
top-recommended fix from a paging incident into a safe one. That single
check is worth more than every other hour in this plan.

Execution order is NOT the rank order: tests travel with their code, and
docs follow code. Waves in §6.

### 2.3 NOT doing (the other half of "smart")

| Item                                                          | Verdict           | Reason                                                                                                                                                                                                                | Reopen trigger                                                                                                                               |
| ------------------------------------------------------------- | ----------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| Arm the samber-linter coverage baseline                       | DECLINED          | Fact 9                                                                                                                                                                                                                | samber-linter ships a way to exempt resource-less services from the denominator (an exclusion directive); then the floor is honest and cheap |
| App-side `/healthz` limiter                                   | DECLINED          | Fact 5                                                                                                                                                                                                                | The stack proves XFF sanitization (then `KeyExtractorFromClientIP`), or the app binds public directly                                        |
| `MarkShuttingDown` wiring                                     | DECLINED          | §1 R9                                                                                                                                                                                                                 | A health-routed load balancer in front of webphone                                                                                           |
| Loops under a `Shutdowner` + health leg                       | LANDED 2026-12-03 | §1 R6                                                                                                                                                                                                                 | `internal/app` gets its downward step (leverage session item 7)                                                                              |
| Journal write probe (like blob-dir's)                         | DECLINED          | The blob-dir write probe is the data dir's disk canary: both live under one `dataDir` on one filesystem in every deployment shape (NixOS `StateDirectory`); a read-only journal with a writable blob dir is contrived | A deployment mounts `files/` on a different filesystem                                                                                       |
| PBX API health leg                                            | DECLINED          | Outbound only; FreeSWITCH liveness is the stack's `telephony-health` job (one home); an unreachable PBX already surfaces as failed logins with a journal line                                                         | `telephony-health` stops covering FreeSWITCH                                                                                                 |
| `sso.Client` health leg                                       | DECLINED          | A 1 Hz probe against a third-party IdP is a self-inflicted DoS; the failure is user-visible at `/login?sso_error=`                                                                                                    | Never, unless the refresh cadence becomes per-check configurable                                                                             |
| `session.SQLiteStore` health leg                              | DECLINED          | Its table lives in `webphone.db`; the `sqlite` leg already pings that file (one home)                                                                                                                                 | Sessions move to another file                                                                                                                |
| `fax.Service`, `messaging.Service`, gateways                  | DECLINED          | No owned resource; their resources (journal, blob dir) carry the legs                                                                                                                                                 | A gateway gains an outcome tracker like `asr.outcomes` (then a P3 outcome leg)                                                               |
| `server.Notifier`, `server.ExtensionHubs`, `net/http.Handler` | DECLINED          | In-process plumbing; the standing hw-1 ruling ("the hub's liveness is the /events surface")                                                                                                                           | —                                                                                                                                            |
| go-health "unchecked should not render pass" ask              | NOT FILED         | Design choice upstream, not a defect; T03 removes the rows that mattered                                                                                                                                              | A dashboard consumer is misled by a `pass` row                                                                                               |
| samber/do recover on the health path                          | OWNER CALL        | External repo (`samber/do` on GitHub); needs verify-before-filing + github-voice; every current `HealthCheck` body is a ping, an HTTP call or a snapshot read (no realistic panic)                                    | A `HealthCheck` body that can panic lands                                                                                                    |

## 3. Design decisions (the spec each task implements)

### D1 — the journal verdict (T01)

```go
// HealthCheck is the journal's verdict: engine health plus the DURABLE
// worker failure. Deliberately not "lag": WorkerState.Lag is the time since
// the last processed event, so a quiet system would read as stale, and the
// worker sits in "running" for about a second after every event.
func (s *CqrsService) HealthCheck(ctx context.Context) error {
	if err := s.Sys.HealthCheck(ctx); err != nil {
		return errorfamily.WrapInfrastructuref(err, "cqrs.engine", "system engine health")
	}
	return cqrsWorkerTriage(s.Sys.WorkerStatus())
}
```

`cqrsWorkerTriage` keeps exactly one branch (`WorkerFailed`, code
`cqrs.worker_failed`, naming the worker and its last error); the
`cqrsWorkerLagBound` const, its comment and the `cqrs.worker_lag` code go.
The test `TestCqrsWorkerTriageNamesTheWorker` flips its lag case: a worker
in `live`, `stopped` or `running` with a five-minute `Lag` passes.

### D2 — the journal leg (T05)

- `server.Deps` gains `CQRSHealth func(context.Context) error` (nil only in
  test compositions that never built the journal). One-line doc.
- `/healthz`: when non-nil, append `NamedCheck{Name: "cqrs", Timeout: checkTimeout}`.
- Nil-probe fallback: `cqrs` joins the map AND the critical list, both only
  when present (a critical name missing from the batch fails `Probe.Start`
  with `ErrUnknownCriticalService`).
- `app.go`: `CQRSHealth: do.MustInvokeNamed[*CqrsService](i, cqrsProviderName).HealthCheck`
  in the `server.Deps` literal (the wiring-parity test demands it);
  `health.WithCriticalServices("sqlite", "blob-dir", "cqrs")` at the probe site.
- Why critical: the composition contract § 6 named the gate ("critical once
  core threads ride the journal"); the journal world landed 2026-11-09; this
  plan is that promotion, minus the clause that would have made it page.
- Blast radius, verified: the stack's VM tests grep substrings (`"status":"ok"`,
  `"sqlite"`, `"blob-dir"`) and the smoke asserts `"ok"` in the body — additive-safe;
  `telephony-health` is the only acting consumer and it pages, never restarts.

### D3 — the CRM seam as one honest row (T03)

```go
crmClient, err := crm.NewClient(cfg.CRM.URL, cfg.CRM.Token, cfg.CRM.CAFile)
if err != nil {
	return nil, wrapf("open crm client: %w", err)
}
crmResolver := crm.NewResolver(crmClient, cfg.CRM.ContactURL, log)
if cfg.CRM.URL != "" {
	do.ProvideNamedValue(injector, "crm", crmResolver)
}
```

`CRM: crmResolver` in the `server.Deps` literal and in the Notifier provider.
Off: zero crm rows anywhere (the comment at the old site already promised
"off = no crm leg anywhere"; it was false). On: one row, one upstream call
per batch. No go-health import in `internal/crm` (fact 6). Same WP removes the
dead `*push.Fanout` provider (never invoked; `App.Push` is a closure value)
and the unnamed `asr.Provider` provider (the named `asr` row stays; the
literal takes `asrProvider` directly).

### D4 — bounded injector-path health (T02)

In `newInjector`: `opts := plugin.Opts(); opts.HealthCheckTimeout = healthCheckTimeout`
(2 s, a sibling of the server's `checkTimeout`), then `do.NewWithOpts(opts)`.
No parallelism option (unneeded at 19 services). Known cost, written at the
site: a check that ignores its context leaves one goroutine until it returns.

### D5 — CRM health memo (T07)

Success-only memo in `crm.Client` (`healthTTL = 10s`, mutex-guarded stamp).
Failures are never cached, so a revoked token still fails the very next probe
after the memo expires; `/healthz` (1/min from the timer) is unaffected in
practice. Updates the "very next request" wording wherever it is pinned.

### D6 — failed builds release what they opened (T09)

- `app.New`: `built := false` right after the injector exists, a deferred
  `injector.Shutdown()` that WARNs when the cascade reports errors, and
  `built = true` before the success return. A failed build never leaks the
  services it already opened (DO-2 for construction, the letter the
  2026-11-19 audit left open).
- `newCqrs`: a `fail` closure after `system.New` that closes the composed
  System and the DLQ handle; the three post-`system.New` failure paths route
  through it (the container cannot do it: a provider that errors never
  registers, so the cascade never sees the System).

### D7 — the DI audit plugin as health recorder (T08)

`newInjector` also returns the plugin; `health.WithHealthRecorder(diAudit)`
joins the probe options. Off: pass-through, zero cost. On: each health batch
lands in the DI audit journal as `event=health_check` (debug level). No
duration regression: the default path is plain `map[string]error` too.

### D8 — depth ledger (the constraint that keeps this honest)

| WP            | `internal/app`    | `internal/server` | Note                                                                          |
| ------------- | ----------------- | ----------------- | ----------------------------------------------------------------------------- |
| start         | 2004 / 2010       | 5370 / 5380       | measured 2026-12-02                                                           |
| T01           | −9                | 0                 | lag const + branch                                                            |
| T02           | +5                | 0                 | const + 2 lines + comment                                                     |
| T03           | −9                | 0                 | crm −6, push −1, asr −2                                                       |
| T05           | 0                 | +9..+11           | field + leg + fallback; trim the "exactly the two resources" sentence if over |
| T08           | +2                | 0                 | recorder option + return                                                      |
| T09           | +13               | 0                 | defer 11, fail closure +2                                                     |
| **projected** | **≈ 2006 / 2010** | **≤ 5380 / 5380** | `TestPackageDepthBudget` green, no pin raised                                 |

`internal/crm` (T07, +≈14) sits at 1024 of 1500. No pin in this plan moves.

## 4. Comprehensive plan (30–100 min per task), sorted by importance / impact / effort / customer value

Customer = the operator reading the dashboard or the page; the caller who
needs the phone up; the next session that must not re-break this.

| Rank | ID  | Task                                                                                                                       | Wave | Value | Effort | Customer value                           | LOC                | Depends on    |
| ---- | --- | -------------------------------------------------------------------------------------------------------------------------- | ---- | ----- | ------ | ---------------------------------------- | ------------------ | ------------- |
| 1    | T01 | Fix the journal verdict: drop the idle-blind lag clause; triage = `WorkerFailed`; registry regen                           | 1    | 14    | 40 min | no false page on a quiet phone           | app −9             | —             |
| 2    | T05 | Journal leg: `Deps.CQRSHealth`, `/healthz` leg, fallback parity, critical at both sites                                    | 1    | 16    | 50 min | a broken journal is now an alarm         | app 0, server +≤11 | T01           |
| 3    | T03 | CRM seam closure-built, one probe row; dead `*push.Fanout` + unnamed `asr.Provider` gone                                   | 2    | 13    | 45 min | dashboard green when the system is       | app −9             | —             |
| 4    | T02 | `HealthCheckTimeout` 2 s on the injector path                                                                              | 3    | 8     | 30 min | one hung ping cannot wedge the dashboard | app +5             | —             |
| 5    | T11 | Truth pass: `App.Shutdown` comment, README probe block, CHANGELOG, error registry, runbook sync row                        | 5    | 9     | 45 min | docs match the product                   | 0                  | T01, T05, T03 |
| 6    | T04 | Zero-config probe tests: `readyz` pass, no crm row; seam on = one row, one hit                                             | 2    | 6     | 35 min | pinned, cannot regress                   | 0                  | T03           |
| 7    | T07 | CRM health success memo (10 s); update "very next request" pins                                                            | 3    | 8     | 55 min | no 1 Hz load on the CRM                  | crm +≈14           | T03           |
| 8    | T12 | Memory + ledger: AGENTS health bullets (+2 stale fence sentences), review errata, TODO rows, lessons entry, cross-repo row | 5    | 7     | 55 min | future sessions inherit the truth        | 0                  | T01–T09       |
| 9    | T06 | Journal leg tests: server 503 names `cqrs`, fallback carries it, real-boot body, smoke assertion                           | 1    | 5     | 45 min | the alarm is tested                      | 0                  | T05           |
| 10   | T08 | DI audit plugin as go-health recorder; print-first test                                                                    | 4    | 4     | 35 min | audit journal sees health batches        | app +2             | T02           |
| 11   | T09 | Failed-build cleanup: `New` defer + `newCqrs` fail closure                                                                 | 4    | 4     | 40 min | no leaked handles from failed boots      | app +13            | —             |
| 12   | T13 | Upstream ask draft: backlog-aware projection staleness (`docs/drafts/cqrs-lite-asks/`)                                     | 5    | 2     | 30 min | unblocks an honest "stuck worker" leg    | 0                  | —             |
| 13   | T10 | Cleanup tests: auditlog shutdown event; fd-count around a failed `newCqrs`                                                 | 4    | 2     | 35 min | pinned                                   | 0                  | T09           |
| 14   | T14 | Verification tail: fmt, vet, arch tests, suites, smoke, live idle proof, buildflow, CI verdict                             | 5    | 2     | 75 min | shipped green                            | 0                  | all           |

## 5. Detailed breakdown (each step at most 12 minutes), same sort order

| ID    | Step                                                                                                                                                                                          | Min |
| ----- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- |
| T01.1 | Read `cqrsWorkerTriage`, `cqrsWorkerLagBound`, `TestCqrsWorkerTriageNamesTheWorker`; grep every reader of `cqrsWorkerLagBound` and `cqrs.worker_lag` (code, docs, scripts)                    | 5   |
| T01.2 | Delete the lag const + comment; triage keeps only the `WorkerFailed` branch; rewrite the `HealthCheck` doc comment (D1 wording)                                                               | 7   |
| T01.3 | Rewrite the test: `live`, `stopped`, `running` with a 5-minute `Lag` all pass; a `WorkerFailed` worker is named with its last error                                                           | 8   |
| T01.4 | `go test ./internal/app/ -run TestCqrs` + `TestPackageDepthBudget`                                                                                                                            | 5   |
| T01.5 | Registry regen (`go test ./internal/arch -run TestErrorCodeRegistryIsFresh -update`); confirm `cqrs.worker_lag` left `docs/error-contract.md`; `python3 scripts/error-context.py --self-test` | 8   |
| T01.6 | Live proof: scratch boot, one inbound hook, wait 40 s, dashboard `readyz` keeps `cqrs pass`                                                                                                   | 7   |
| T05.1 | Add `Deps.CQRSHealth func(context.Context) error` with a one-line doc                                                                                                                         | 6   |
| T05.2 | Readiness handler: append the `cqrs` NamedCheck when non-nil, `Timeout: checkTimeout`                                                                                                         | 8   |
| T05.3 | Fallback probe: `cqrs` joins the map and the critical list, both conditional on presence                                                                                                      | 8   |
| T05.4 | `app.go`: `CQRSHealth` in the `server.Deps` literal; `WithCriticalServices("sqlite", "blob-dir", "cqrs")`                                                                                     | 8   |
| T05.5 | Replace the stale "optional non-critical leg" comment with the true statement                                                                                                                 | 5   |
| T05.6 | Build; `TestAppWiresEveryServerDep` and every existing `/healthz` test green                                                                                                                  | 8   |
| T05.7 | Depth check: server ≤ 5380, app ≤ 2010; trim the now-false "exactly the two resources" sentence only if over                                                                                  | 7   |
| T03.1 | Re-read the registration region; confirm no other injector resolve of the four types                                                                                                          | 5   |
| T03.2 | Build the CRM pair as closure values; `ProvideNamedValue("crm", …)` only when on; delete both unnamed providers and their `hw-4` directives                                                   | 12  |
| T03.3 | `CRM: crmResolver` in the literal and in the Notifier provider                                                                                                                                | 5   |
| T03.4 | Delete the dead `*push.Fanout` provider line                                                                                                                                                  | 3   |
| T03.5 | Delete the unnamed `asr.Provider` provider + its directive; `ASR: asrProvider` in the literal                                                                                                 | 6   |
| T03.6 | `nix fmt`; build; `go test ./internal/app/`                                                                                                                                                   | 8   |
| T03.7 | `samber-linter`: no new finding; record the new coverage line (it drops: fewer rows, honest)                                                                                                  | 6   |
| T02.1 | Read `newInjector`; add `const healthCheckTimeout = 2 * time.Second`                                                                                                                          | 5   |
| T02.2 | `opts := plugin.Opts(); opts.HealthCheckTimeout = healthCheckTimeout; return do.NewWithOpts(opts), nil` + one-line why                                                                        | 5   |
| T02.3 | Test: a hanging `HealthCheck` on a `newInjector` container answers `errors.Is(err, do.ErrHealthCheckTimeout)` within 3 s                                                                      | 12  |
| T02.4 | Run the test + depth check                                                                                                                                                                    | 5   |
| T02.5 | Write the bounded-goroutine cost at the site (one hung check = one goroutine until it returns)                                                                                                | 3   |
| T11.1 | Rewrite the `App.Shutdown` doc comment to the real order (drain → probe flag → cascade → trace)                                                                                               | 5   |
| T11.2 | README probe block: `/healthz` names `sqlite`, `blob-dir`, `cqrs` (+ the conditional legs); dashboard rows note                                                                               | 10  |
| T11.3 | CHANGELOG `[Unreleased]`: Fixed (idle-blind lag, zero-config warn), Added (journal leg, health timeout), Changed (CRM probe row)                                                              | 12  |
| T11.4 | Error-contract prose: drop the lag sentence; add the stack-runbook sync row (a failed worker now pages)                                                                                       | 8   |
| T11.5 | `dprint fmt` on the touched Markdown; `scripts/docs-gates.sh --check`                                                                                                                         | 10  |
| T04.1 | Print first: boot `startApp(t, true)`; log the `/health/readyz` body; confirm overall `pass` and no `crm` key                                                                                 | 8   |
| T04.2 | Pin it: `TestZeroConfigProbeIsPassAndCarriesNoCrmlLeg`                                                                                                                                        | 10  |
| T04.3 | `TestCRMSeamIsOneProbeRow`: counting fake CRM; seam on = exactly one `crm` row, one hit per readiness evaluation                                                                              | 12  |
| T04.4 | Run both                                                                                                                                                                                      | 5   |
| T07.1 | Read `crm.Client.HealthCheck` and `do()`; settle TTL = 10 s, success only                                                                                                                     | 5   |
| T07.2 | Add the memo (mutex + `healthOK time.Time`); failures never cached                                                                                                                            | 12  |
| T07.3 | Unit test: three calls within the TTL = one upstream hit; an upstream failure is re-probed on the next call                                                                                   | 12  |
| T07.4 | Update every "very next request" comment and test to "within the TTL"                                                                                                                         | 5   |
| T07.5 | Live: dashboard on + counting fake CRM; about 2 hits over 12 s                                                                                                                                | 10  |
| T07.6 | Run crm + server health suites                                                                                                                                                                | 8   |
| T07.7 | `internal/crm` depth check (≤ 1500)                                                                                                                                                           | 3   |
| T12.1 | AGENTS.md health bullets: journal leg critical, lag clause gone, CRM one row, probes public; fix the two stale fence sentences; stay ≤ 377 lines                                              | 12  |
| T12.2 | Review report: errata block at the top (annotate, never rewrite the body)                                                                                                                     | 8   |
| T12.3 | TODO_LIST: re-point the four harvested rows to this plan; strike the baseline row as DECLINED with reason; `--pre-flight` first                                                               | 12  |
| T12.4 | `docs/lessons.md`: "lag is idle time — prove a health verdict against an IDLE system before promoting it"                                                                                     | 8   |
| T12.5 | Cross-repo TODO row: public probes at the nginx vhost (`limit_req` + body scrub or fence) + runbook sync                                                                                      | 5   |
| T12.6 | `python3 scripts/status-index.py` if status docs changed; docs battery `--check`                                                                                                              | 10  |
| T06.1 | Server test: `Deps.CQRSHealth` failing → `/healthz` 503, body names `cqrs`                                                                                                                    | 12  |
| T06.2 | Server test: fallback probe carries `cqrs` when present; `/startupz` stays 200 on a healthy journal                                                                                           | 10  |
| T06.3 | App test: real `New` → `/healthz` contains `"cqrs":{"status":"ok"}`; `/health/readyz` lists `cqrs`                                                                                            | 12  |
| T06.4 | Run server + app health suites                                                                                                                                                                | 6   |
| T06.5 | Smoke: assert `"cqrs"` in the existing `/healthz` readiness check                                                                                                                             | 5   |
| T08.1 | `newInjector` returns the plugin too; thread it; add `health.WithHealthRecorder(diAudit)`                                                                                                     | 10  |
| T08.2 | Print first: `DO_AUDITLOG_ENABLED=1` + debug log capture; `GET /startupz`; log the captured lines                                                                                             | 10  |
| T08.3 | Pin: an `event=health_check` line exists when on, none when off                                                                                                                               | 10  |
| T08.4 | Run + depth check                                                                                                                                                                             | 5   |
| T09.1 | `New`: `built := false` + deferred container cleanup that WARNs on cascade errors                                                                                                             | 12  |
| T09.2 | `built = true` before the success return; build + vet                                                                                                                                         | 5   |
| T09.3 | `newCqrs`: `fail` closure closing `sys` + `dlqDB`; route the three post-`system.New` failure paths through it                                                                                 | 12  |
| T09.4 | Run cqrs + app suites; depth check                                                                                                                                                            | 8   |
| T09.5 | Standalone `cqrs-lint` on the new `_ =` lines (directive form: one physical line)                                                                                                             | 3   |
| T13.1 | Read the T26 draft's shape in `docs/drafts/cqrs-lite-asks/`                                                                                                                                   | 6   |
| T13.2 | Write the ask: backlog-aware staleness signal; cite `worker.lagDuration` + the live proof                                                                                                     | 12  |
| T13.3 | Add the verify-before-filing checklist; leave filing to the owner                                                                                                                             | 12  |
| T10.1 | `TestNewFailureShutsThePartialContainer`: a directory named `system.db` in the data dir makes `New` fail after `webphone.db` opened; audit log shows `event=shutdown` for `sqlite`            | 12  |
| T10.2 | fd-count assertion (linux) around a failed `newCqrs` with an invalid observability mode                                                                                                       | 12  |
| T10.3 | Run                                                                                                                                                                                           | 5   |
| T10.4 | Print first: confirm the trigger really fails AFTER `system.New`; adjust the trigger if not                                                                                                   | 6   |
| T14.1 | `nix fmt`; `go vet ./...`; arch tests (depth, wiring parity, DO-1)                                                                                                                            | 10  |
| T14.2 | `go test -count=1 ./internal/app/ ./internal/server/ ./internal/crm/ ./internal/arch/`                                                                                                        | 10  |
| T14.3 | Full `go test -count=1 ./...`                                                                                                                                                                 | 12  |
| T14.4 | Build + `scripts/webphone-smoke.py --bin <fresh binary>` (every scenario)                                                                                                                     | 12  |
| T14.5 | Live idle proof: zero-config + dashboard on; one inbound; wait 60 s; `/healthz` 200, `readyz` overall `pass`                                                                                  | 8   |
| T14.6 | `BUILDFLOW_NO_RESULT_CACHE=1 nix develop -c buildflow`                                                                                                                                        | 12  |
| T14.7 | `scripts/ci-verdict.sh <sha>` after the daemon pushes (treat rc 1 as pending inside a poll loop)                                                                                              | 6   |
| T14.8 | Record every verdict in §10                                                                                                                                                                   | 5   |

76 steps, 615 minutes, none longer than 12 minutes.

## 6. Execution graph

```mermaid
flowchart TD
    S([Start: quiet tree, main green]) --> W1
    subgraph W1["Wave 1 — the journal verdict, value 35 of 100"]
        T01["T01 drop the idle-blind lag clause"]
        T05["T05 journal leg on /healthz + critical"]
        T06["T06 journal leg tests"]
        T01 --> T05 --> T06
    end
    W1 --> G1{"/healthz 200 on an IDLE boot that had traffic? depth test green?"}
    G1 -- "no" --> T01
    G1 -- "yes" --> W2
    subgraph W2["Wave 2 — CRM probe truth, value +19"]
        T03["T03 CRM pair closure-built, one row; dead rows gone"]
        T04["T04 zero-config readyz pass, one row when on"]
        T03 --> T04
    end
    W2 --> W3
    subgraph W3["Wave 3 — resilience, value +16"]
        T02["T02 injector-path health timeout 2 s"]
        T07["T07 CRM health success memo"]
    end
    W3 --> W4
    subgraph W4["Wave 4 — hygiene, value +10"]
        T09["T09 failed-build cleanup"]
        T10["T10 cleanup tests"]
        T08["T08 DI audit plugin as health recorder"]
        T09 --> T10
    end
    W4 --> W5
    subgraph W5["Wave 5 — truth, memory, hand-offs, value +20"]
        T11["T11 truth pass: comments, README, CHANGELOG, registry"]
        T12["T12 AGENTS memory, review errata, TODO ledger, lessons"]
        T13["T13 upstream ask draft"]
        T14["T14 verification tail: suites, smoke, buildflow, CI"]
        T11 --> T12 --> T14
        T13 --> T14
    end
    W5 --> E([Done: honest probes, no page on a quiet phone])
    O1[/"Owner call: public /healthz at the nginx vhost — limit_req + body scrub, or fence"/] -.-> T12
    O2[/"Owner call: file the go-cqrs-lite ask"/] -.-> T13
```

## 7. Guardrails (how this does not get verschlimmbessert)

1. **Concurrent sessions.** `git status` before every edit; never touch a file
   another session holds (at plan time: island JS, `scripts/ui-capture.py`).
   If `app.go` or `server.go` is in flight, wait and re-read; the depth numbers
   in §3 D8 are re-measured, never trusted.
2. **The daemon commits within minutes.** Multi-file edits go in ONE call
   together with build and commit; a broken intermediate must never sit in the
   tree (the leverage session's T04 lesson).
3. **Depth budget is a gate, not a target.** After every WP that touches Go:
   `go test ./internal/arch -run TestPackageDepthBudget`. No pin moves.
4. **Print before pin.** Log the real body, label or event line before writing
   an assertion on it (T04.1, T08.2, T10.4).
5. **Prove against an IDLE system.** Any verdict that gates `/healthz` is
   exercised after 40 s of quiet (T01.6, T14.5). This is the lesson of fact 1.
6. **Service packages stay framework-free.** No go-health or samber/do import
   outside `internal/app` (the arch test pins samber/do; keep go-health the
   same way by review).
7. **One commit unit per wave**, CHANGELOG line in the same commit as its code
   path, error-registry regen in the same commit as any code change.
8. **Markdown:** `dprint fmt` on every touched file; TODO lines pre-flighted
   (`docs-gates freshness . --pre-flight`); AGENTS.md stays ≤ 377 lines.
9. **Stop conditions.** A red suite that is not yours: attribute before acting
   (fix-forward protocol). A design assumption that a print disproves: stop and
   re-plan the WP here (§10), do not improvise.
10. **Release is not in this plan.** These changes ride main through the
    daemon; cutting a release and relocking the stack stay the owner's ritual
    (docs/release-runbook.md). The stack's VM tests are additive-safe, but the
    runbook sync row (T11.4) is owed before the next release.

## 8. Verification matrix

| What                         | Command                                                           | Expected                                              |
| ---------------------------- | ----------------------------------------------------------------- | ----------------------------------------------------- |
| Journal verdict ignores idle | `go test ./internal/app/ -run TestCqrs`                           | green; the lag case now asserts pass                  |
| Idle system stays ready      | scratch boot: one inbound, sleep 40, `curl /health/readyz`        | overall `pass` (with T03: zero-config) or `cqrs pass` |
| Journal leg wired            | `go test ./internal/arch -run TestAppWiresEveryServerDep`         | green                                                 |
| Journal leg fails loudly     | `go test ./internal/server/ -run TestHealthz`                     | new `cqrs` 503 test green                             |
| Zero-config probe            | `go test ./internal/app/ -run TestZeroConfigProbe`                | `pass`, no `crm` key                                  |
| Bounded injector health      | `go test ./internal/app/ -run TestInjectorHealth`                 | timeout within 3 s                                    |
| Depth                        | `go test ./internal/arch -run TestPackageDepthBudget`             | app ≤ 2010, server ≤ 5380, no pin edit                |
| Error registry               | `go test ./internal/arch -run TestErrorCodeRegistryIsFresh`       | green after regen                                     |
| Suites                       | `env -u GOEXPERIMENT nix develop -c go test -count=1 ./...`       | green                                                 |
| Smoke                        | `python3 scripts/webphone-smoke.py --bin <fresh binary>`          | every scenario at its printed count                   |
| Lint/format                  | `nix fmt`; `BUILDFLOW_NO_RESULT_CACHE=1 nix develop -c buildflow` | green                                                 |
| Docs                         | `nix develop -c bash scripts/docs-gates.sh --check`               | matrix all PASS                                       |
| CI                           | `scripts/ci-verdict.sh <sha>`                                     | rc 0                                                  |

## 9. Owner questions (cannot be answered from the repo)

1. **Public probes.** `/healthz`, `/livez`, `/startupz` are reachable from the
   internet through the stack's nginx `location /` (fact 4). Options: (a) keep
   public, add `limit_req` and scrub 503 bodies for non-loopback clients
   (keeps `verify-live.sh`'s off-host switchover proof); (b) fence them
   loopback-only like `/metrics` and `/health` (the off-host proof moves to
   the status code of `/`). The plan assumes (a) in the hand-off row.
2. **CRM memo TTL.** 10 s proposed (D5). Lower = fresher revoked-token
   detection, higher = less load. The timer's cadence is 60 s either way.
3. **Upstream filings.** GO to file the go-cqrs-lite ask (T13) and the
   samber/do recover issue (§2.3), or keep them as drafts?
4. **Release.** Ride main via the daemon only, or cut a patch release after
   wave 3 (the false-alarm fix T01 is worth shipping on its own)?

## 10. Execution log

Filled by the executor: one row per WP (sha, verdict, deviation, depth
numbers measured). A WP that deviates from its design is re-planned here
before the next one starts.

| WP                                              | sha                    | verdict | deviation / note                                                                                                                                                                                                                                                                                                                                                                                                                    | app LOC | server LOC |
| ----------------------------------------------- | ---------------------- | ------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------- | ---------- |
| 1: T01 T05 T06 (journal leg)                    | `c498e15e`             | landed  | D1 as designed; lag clause and `cqrs.worker_lag` gone; `cqrs` CRITICAL                                                                                                                                                                                                                                                                                                                                                              | 2007    | 5380       |
| 2: T03 T04 (CRM one row, zero-config pass)      | `7e188b83`             | landed  | dead `push.Fanout` + unnamed asr providers gone with it                                                                                                                                                                                                                                                                                                                                                                             | 2007    | 5380       |
| 3: T02 T07 (bounded checks, CRM memo)           | `ffe10c80`             | landed  | T07 detection cost: a revoked token surfaces within 10 s, written at every consumer; D8 under-priced T02 (+3, not 0)                                                                                                                                                                                                                                                                                                                | 2007    | 5380       |
| 4: T08 T09 T10 (recorder, failed-build release) | `e6e04fae`             | landed  | T10.2 deviated: no config fails deterministically after `system.New`, so a one-hook seam (`afterSystemComposed`) triggers it; mutation-proven both ways (no defer: no `event=shutdown`; no closure: 80 descriptors leaked over 20 builds). Four comment blocks condensed to hold the 2010 pin (2009 measured). T09 gap ruled at the site: a recorder built before a later failure is not closed, the process exits on a failed boot | 2009    | 5380       |
| 5: T11 T12 T13 T14                              | `a224728b`, `3c3a8d0a` | landed  | T14: vet clean, full suite 38 ok / 0 fail, smoke 93/0, format-check green, T07.5 live 1 CRM hit over 12 s, T14.5 live idle 45 s `pass`; buildflow 73/85 rc 69 with two FOREIGN error findings (docs-gates audit-all over pin, AGENTS.md 222 lines over the 220 cap, no line from this train); T13 is a DRAFT, filing is the owner's                                                                                                 | 2009    | 5380       |
| 6: R6 + T09 gap + depth carve                   | `cbccf3ec`, this train | landed  | identity adapters → `internal/authwiring` (pin 2010 → 1945); `chatloop.Supervisor` + `chat-loops` leg; failed-build defer closes a built flight recorder; standalone `cqrs-lint` found the ignored `obs.Shutdown` (fixed)                                                                                                                                                                                                           |         |            |
