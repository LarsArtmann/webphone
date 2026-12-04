<!-- STATUS: point-in-time snapshot. Claims verified as of 19:05 CET, 2026-12-03. -->

> ARCHIVED 2026-12-04 (health follow-up cadence drain): all six f) rows are struck with
> evidence; the owner calls (probe fence, cqrs-lite asks, release cut) live on in
> TODO_LIST.md and the 2026-12-04 19-20 report f).

# samber/do + health plan: all five waves landed, verification tail green

> Supersedes
> [the 15:33 report](2026-12-03_15-33_samber-do-health-wave-3-landed-wave-4-scratch-status.md).
> That one and its predecessor hold the wave 1–3 story; this one covers the
> 15:33 → 19:05 run: wave 4, wave 5 and the verification tail.

**Scope:** this session's run only: landing waves 4 and 5 of the samber/do +
health plan and running its T14 verification tail. Nothing else was researched.

**Tree at report time:** `main` at `3c3a8d0a`, the daemon had not yet pushed
`a224728b` and `3c3a8d0a` (six commits ahead of `origin/main` at 17:29), so
those two carry no CI verdict yet.

**One-line state:** every code task of the plan is on `main` and green by local
gates; what stays open are two owner calls (public probes, upstream filing)
and one deferred finding (R6, app depth pin).

## a) Fully done (verified)

1. **Wave 4 / T09 landed (`e6e04fae`):** `App.New` keeps a `built` latch and a
   deferred `injector.Shutdown()` that WARNs on cascade errors;
   `newCqrs` routes every post-`system.New` failure through one `fail` closure
   (`GracefulClose` + `dlqDB.Close`).
2. **Wave 4 / T08 landed:** `newInjector` returns the audit plugin and the
   probe takes it as `health.WithHealthRecorder`; on, a batch journals
   `event=health_check`, off, nothing.
3. **Wave 4 pins, mutation-proven:** without the defer,
   `TestNewFailureShutsThePartialContainer` fails ("no shutdown event
   journaled"); without the closure's two closes,
   `TestCqrsFailureReleasesItsHandles` fails (descriptors 13 → 93 over 20
   failed builds). Restored, all four new tests pass.
4. **Depth held:** app 2009/2010 after the wave (a 9-LOC test seam plus four
   condensed comment blocks), server 5380/5380, crm 1061/1500.
5. **T07.5 live:** binary built from `main`, dashboard on, counting fake CRM:
   one CRM health hit over 12 s, `/healthz`, `/livez`, `/startupz` all 200.
6. **T14.5 live idle:** loopback boot with the dashboard on, one inbound
   (`/hooks/message` 202), 45 s idle: `/healthz` 200, `/health/readyz` 200
   `pass`, zero lag or failed-worker lines in the log.
7. **Wave 5 / T11 + T12 + T13 landed (`a224728b`):** README probe blocks,
   error-contract CRM row, the `health_crm_test.go` fence sentence, the AGENTS.md
   health sentences, the review's execution note, a `docs/lessons.md` section,
   four TODO rows struck with evidence, the plan's STATUS line and § 10 log,
   and the T13 ask as a DRAFT
   (`docs/drafts/cqrs-lite-asks/2026-12-03_backlog-aware-projection-staleness.md`).
8. **Verification tail:** `go vet ./...` clean; full `go test -count=1 ./...`
   38 packages ok, 0 fail; smoke 93/0 with every scenario green;
   `scripts/format-check.sh` green; buildflow full (no result cache) 73/85,
   20 min, rc 69 with two error findings, neither from this train (below).

## b) Partially done

1. **CI:** `e6e04fae` is RED on one job, the docs-health battery (audit-all
   over its pin, cadence, one report's dprint drift). The red predates this
   train's wave 4 and another session's fix-all-errors train holds the five
   status reports it names. `a224728b` and `3c3a8d0a`: no run yet.
2. **Buildflow's two error findings:** `docs-gates` audit-all (same battery)
   and `AGENTS.md` 222 lines over the 220 cap. This train added no line to
   AGENTS.md; the cap is two lines over on other sessions' rows.

## c) Not started

1. R6 (chat loops under a `Shutdowner` + probe leg): DEFERRED on the app depth
   pin, as ruled in the plan.
2. Filing the two upstream asks (trim through the schema decorator, backlog-aware
   staleness): owner's, both drafts sit in `docs/drafts/cqrs-lite-asks/`.

## d) Totally fucked up (or nearly)

1. **A hidden build-cache race.** The shared `GOCACHE` answered a scratch
   build with "could not import time" on stdlib packages: another session's nix
   activity was evicting entries mid-build. A private `GOCACHE=/tmp/wp-gocache`
   made every scratch and landing run deterministic. Had the first red been
   trusted, an hour would have gone into a phantom compile error.
2. **The T10.2 trigger in the plan does not exist.** "An invalid observability
   mode fails after `system.New`" is false: an unknown mode is simply off, and
   no config makes `buildObservability` or `install` fail deterministically.
   The test uses a one-hook seam (`afterSystemComposed`) instead, written into
   the plan's § 10 as a deviation.
3. **A landing script with a typo reached the commit line.** `if` without the
   closing `;` aborted the last three lines of `land-wave4.sh`; the commit
   itself had already succeeded. Checked by hand before moving on.

## e) What we should improve

1. **Depth pins price tests too.** Holding 2010 cost four comment condensations
   to buy a 9-LOC test seam. A pin that forces prose cuts to buy a pin is a pin
   one carve away from right; the `internal/server` carve row already says so.
2. **"Print first" would have caught the T10.2 trigger in two minutes.** The
   plan priced it as a step (T10.4) and it still cost a detour.

## f) Next (ordered)

| #     | Task                                                                                                                                                                                                                                                              | Pred     | Done  |
| ----- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------- | ----- |
| ~~1~~ | ~~Read the CI verdict for `a224728b` and `3c3a8d0a` once the daemon pushes (`scripts/ci-verdict.sh`)~~ → done 2026-12-04 — both shas were superseded before any CI run recorded them (NO-RUNS); the train's later tips verified green via `scripts/ci-verdict.sh` | ~~5~~    | ~~ ~~ |
| ~~2~~ | ~~Owner: public probes at the stack's nginx, `limit_req` + scrub or a loopback fence~~ → done 2026-12-04 — harvested into TODO_LIST.md (P2 cross-repo row, plan T12); the fence choice stays an owner call                                                        | ~~call~~ | ~~ ~~ |
| ~~3~~ | ~~Owner: file the two cqrs-lite asks or keep the drafts~~ → done 2026-12-04 — harvested into TODO_LIST.md (P2 cross-repo row, plan T13); owner call                                                                                                               | ~~call~~ | ~~ ~~ |
| ~~4~~ | ~~Stack runbook: a FAILED projection worker now holds `/healthz` at 503, so `telephony-health` pages~~ → done 2026-12-04 — stack `docs/ops-runbook.md` Probe failures names the FAILED-worker 503 and the dead chat-lane 503                                      | ~~10~~   | ~~ ~~ |
| ~~5~~ | ~~R6 loops under a `Shutdowner`, after the `internal/server` carve frees app depth~~ → done 2026-12-04 — `chatloop.Supervisor` Shutdowner registered, `chat-loops` health leg (architecture review EXECUTION block)                                               | ~~40~~   | ~~ ~~ |
| ~~6~~ | ~~Release: the lag false-alarm fix is worth a patch cut (plan § 9, question 4)~~ → done 2026-12-04 — carried as an owner call by the 2026-12-04 19-20 report f) (release cut)                                                                                     | ~~call~~ | ~~ ~~ |

## g) Questions I cannot answer from the repo

1. **Public probes:** `limit_req` + 503-body scrub, or a loopback fence? The
   stack's nginx serves `/healthz`, `/livez`, `/startupz` to the internet today.
2. **The 10 s blind window** on a revoked CRM token: accepted, or should the
   memo shorten on a failed page read?
3. **Release:** ride `main` via the daemon, or cut a patch release now?
