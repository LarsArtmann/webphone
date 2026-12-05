# Status — Master TODO execution train (session 2026-10-01 20:12 CEST)

**Program:** execute the consolidated backlog —
`docs/planning/2026-10-01_17-32_SUPERB-master-todo-pareto-execution-plan.md`
(authorised by the owner's "NOW GET SHIT DONE — the WHOLE TODO LIST").
**Scope actually attempted:** the assistant-executable legs of T03, T05, T06,
T08, T07-partial, T20-partial. Owner-only legs (T01/T02/T04/T09/T24) untouched
by design.
**Repo:** `/home/lars/projects/webphone`, branch `main`. Tree left **clean**
(the auto-commit daemon committed every edit as it landed: `c14f88c`,
`8f68722`, `f18d925`).

> ARCHIVED 2026-10-03 (docs-health v6 sweep): the master-todo program executed
> to its close — this session's trains (T03/T05/T06/T08/T20-hygiene) plus the
> session-2 addendum pins; T10–T19 and T21–T23 landed in the follow-on
> sessions; the owner legs stay on their rows; T04 stays blocked cross-repo.
> Per-item verdicts inline.

---

## a) FULLY DONE (verified)

### T03 — Baseline gates on the UI/UX batch (the row marked 🔴 "ran NO gate")

The 2026-10-01 UI/UX markup had never been gated. It now has been:

- **`buildflow` (full)** via `./scripts/buildflow.sh`: **58 success / 0 failed**,
  `nix flake check` green **including the KVM `webphone-backup` VM test**
  ("all checks passed!"), `nix-build` green, all Go tests green.
  - Exit code **69** = the findings gate, tripped by **`gomod-check` (54) ALONE**
    — the **documented known false positive** in `AGENTS.md` ("verified FALSE
    POSITIVE 2026-10-01 … do NOT hand-edit vendor markers"). No other tool
    contributed gate-level findings.
- **Fresh-binary smoke**: `scripts/webphone-smoke.py --bin $(nix build .#webphone)`
  → **47 passed, 0 failed** + restart scenario **4 passed, 0 failed**.
- Verdict: the served surface is **green**; a deploy is not blocked by a red gate.

### T05 — Island boot language split-brain fix

`internal/web/assets/island/app/i18n.js`: boot order is now
**`wp-lang` cookie → `localStorage` → `navigator.language`** (was localStorage →
navigator, ignoring the cookie the server renders tabs/`<html lang>` from).
New island spec `island-tests/i18n-boot.test.mjs` pins: cookie boots German,
cookie beats localStorage, localStorage leads when no cookie, navigator last,
and `applyI18n()` writes the cookie-derived `<html lang>`.

### T06 — Ring-silence `AudioContext` fix

`audio.js` rewritten to **ONE shared `AudioContext`** created lazily (never at
import) with a new `resumeAudio()`; wired into the gesture handlers in `calls.js`
(`answerIncoming`, `rejectIncoming`, `placeCall`) plus a best-effort resume in
both tone starters. New spec `island-tests/audio.test.mjs` pins lazy creation,
single shared context, and resume-once semantics.
(Note: this row was marked "owner go needed" — see question 1.)

### T08 (partial) + T20 (partial) — hold copy split + pending-clear

- `holdFailed` vs **new `resumeFailed`** copy split per direction, **en + de**
  (both maps, parity test holds).
- `calls.js` clears `holdPending`/`holdQueued` in the `Terminated` branch so a
  pending chip cannot outlive the call (covers the watchdog-rebuild teardown).
- `island-tests/calls.test.mjs` extended: failed-resume names the resume
  direction, failed-hold names the hold direction (new test), and a
  Terminated-while-pending test asserts the state machine settles.

### T07 (partial) — mic pre-warm pins (3 owed)

- `mic.test.mjs`: **dial-after-missed consumes the stale stream** → the outgoing
  call acquires a fresh stream; the missed call's tracks stay released.
- `connection.test.mjs`: **warm survives a watchdog rebuild** (registration-lost
  rebuild leaves the warm mic live) and **second-`onInvite` guard** (second INVITE
  rejected, first banner/session/mic untouched).

---

## b) PARTIALLY DONE

- **Island suite verification is INCOMPLETE.** I ran the full island suite once;
  it surfaced a failure in **my own new test** (wrong assumption — after a failed
  resume the session is still _held_, so the injected click issued a _resume_, not
  a _hold_; the assertion expected `holding`). I fixed the test, but the
  confirming re-run had not returned when this report was requested (two
  `node --test` background shells were still running — see (d)). **The new green
  state is NOT yet witnessed.**
- **T08 owed pins still missing:** `aria-current="page"/"false"` nav-partial pin,
  skeleton reveal/hide on nav swaps, optimistic-bubble-morph-removed edge, the
  `#wp-live` over-promising comment fix, and the release-runbook obligation note.
- **T20 remainder:** the 3 errcheck findings, `nix run .#vulnix` verdict, aarch64
  ELF verify, VM-timeout root-cause, and the visual screenshot pass — all open.
- **T07 live verification:** owner-only (a real call); gates for it reuse T03
  (done) and T04 (blocked).

---

## c) NOT STARTED

~~T04 (stack E2E, XREPO), T09 (owner sitting), T01/T02 (owner terminal), T10~~ done — T10/T11–T19/T21–T23/T26 executed by the master-todo sessions; T25-partial shipped with T18; T04 stays blocked (cross-repo); owner legs untouched by design
(ETag+304 + scoped gzip), T11 (modulepreload + outgoing mic warm + ICE timing +
`iceServers` eval + curl baseline), **T12–T19 (the entire UI/UX M9–M26 train)**,
T21 (nix-review batch 2), T22 (samber/do follow-ups), T23 (visual harness),
T25 (server carve / schema_version — trigger-gated), T26 (AGENTS compaction,
markdownlint posture, announcements, watches), T27 (docs-health continuation).

---

## d) TOTALLY FUCKED UP!

~~1. **A test I authored failed on first run** (the hold-pending block in~~ process record — the fix landed and the suite went 120/120 green (session-2 addendum)
`calls.test.mjs`). Root cause: I asserted the post-failed-resume state was
_un-held_. Fixed in-place (assert `holdPending === "resuming"` instead of the
card's `data-state`), **but the fix is unverified**.
~~2. **Two background `node --test` runs never returned** (shell IDs `001` and~~ process record — host node is the documented iteration path (AGENTS)
`007`). Possibly the `nix run nixpkgs#nodejs` fetch is slow, or a test leaves
an open handle (`ringToneStart` / `ringbackStart` install `setInterval` timers;
`--test-force-exit` should reap them). **Verification latency is a real
process defect in this session** — I should have run host `node` (v24.20.0 is
on PATH) on the _changed files only_ first.
~~3. **I wrote one new test on a guessed state model** instead of reading the~~ process record
existing test's own sequence to the end (it had already driven the session to
`held`). Process failure, not just a code bug.

---

## e) WHAT WE SHOULD IMPROVE

~~- **Verification order:** run the _changed test files_ under host `node` after~~ process record
each edit, then the whole suite once at the end — never a full-suite run as the
first feedback.
~~- **Stop using `nix run nixpkgs#nodejs` for iteration** — host node v24 is~~ process record — host node is the documented iteration path (AGENTS)
present; the nix path adds fetch latency and ambiguity.
~~- **Read a test to its last line before extending it** (the state it leaves the~~ process record
subject in is part of its contract).
~~- **Governance:** `AGENTS.md` is now **705 lines** (buildflow warns~~ done — compacted same session (705→364) and re-balanced 2026-10-02 (404→377)
`max 377, excess 328`) — materially worse than the 498 the TODO row cites.
~~- **Stale duplicate doc:** `docs/status/dedup-registry.md` carries **4 broken~~ done — the stale copy was already gone (addendum)
file links** (lychee) — it is a stale copy of the live `docs/dedup-registry.md`.
~~- **Small real findings left un-dispatched:** 3 `errcheck` (`fax/service.go:215`,~~ done — all dispatched in the addendum (errcheck, oxlint, HW-4); mypy routed to the TODO tooling row
`paperless_test.go:77`, `version_test.go:75`), 8 `mypy` findings in
`scripts/webphone-smoke.py`, `ruff` EXE001 (`scripts/render-diff.py` shebang not
executable), 7 `oxlint` unused-var warnings in island tests, 2 `samber-linter`
HW-4 infos on `internal/app/app.go` (the named services ARE eagerly invoked in
`New` — the linter cannot see it; a reasoned suppression is the honest fix).

---

## f) Up to 50 things to get done next (priority-ordered)

| #                                                                                                                                               | Task   | Parent                                                                       |
| ----------------------------------------------------------------------------------------------------------------------------------------------- | ------ | ---------------------------------------------------------------------------- |
| ~~ ~~ done — island suite confirmed green: 120/120 node test + full go test (session-2 addendum)                                                | ~~1~~  | ~~Confirm island suite green (host node, changed files)~~                    |
| ~~ ~~ done — the aria-current nav mirror pinned (shell spec + DOM-contract server test, addendum)                                               | ~~2~~  | ~~T08: `aria-current` nav-partial pin~~                                      |
| ~~ ~~ done — the tab skeleton reveal/hide spec landed (addendum)                                                                                | ~~3~~  | ~~T08: skeleton reveal/hide island pin~~                                     |
| ~~ ~~ done — the settled-send morph edge pinned: a settled send is never rolled back (addendum)                                                 | ~~4~~  | ~~T08: optimistic-bubble-morph-removed edge pin~~                            |
| ~~ ~~ done — the over-promising #wp-live comment corrected (addendum)                                                                           | ~~5~~  | ~~T08: fix `#wp-live` over-promising comment (`layout.templ`)~~              |
| ~~ ~~ done — the release runbook gained the served-markup-owes-stack-E2E rule (addendum)                                                        | ~~6~~  | ~~T08: release-runbook stack-E2E obligation note~~                           |
| ~~ ~~ done — the 3 errcheck defer-Close findings fixed (fax, paperless, version tests; addendum)                                                | ~~7~~  | ~~T20: dispatch 3 errcheck findings~~                                        |
| ~~ ~~ done — vulnix ran in the T22 close-out, zero real advisories (session3 report row 31); rides the release.sh gates since 2026-09-20        | ~~8~~  | ~~T20: `nix run .#vulnix` verdict via `webphone-vulnix-triage`~~             |
| ~~ ~~ done — aarch64 ELF-verified in the T22 close-out (session3 report row 31); standing rule: verify by ELF machine bytes (`docs/lessons.md`) | ~~9~~  | ~~T20: aarch64 ELF `e_machine=183` verify~~                                  |
| ~~ ~~ → resolved — routed to TODO_LIST § OWNER-calls batch session (g2 KVM-timeout); the backup VM ran green same-day (T03 above)               | ~~10~~ | ~~T20: root-cause the KVM VM-test timeout~~                                  |
| ~~ ~~ done — strong content ETag + bodyless 304 on If-None-Match; TestAssetsCarryContentETag (addendum)                                         | ~~11~~ | ~~T10: ETag+304 for `/assets/*` (reconcile `server.go` comment)~~            |
| ~~ ~~ done — scoped gzip on the static handlers, never the events stream; TestAssetsGzipWhenAccepted (addendum)                                 | ~~12~~ | ~~T10: scoped gzip for static handlers (never `/events`)~~                   |
| ~~ ~~ done — the timing baseline landed as `scripts/perf-baseline.py` (T10.6): cold vs gzip vs 304 revalidation                                 | ~~13~~ | ~~T10: curls timing baseline before/after~~                                  |
| ~~ ~~ done — modulepreload for the island module graph (CHANGELOG v2.9.0, T11 bullet)                                                           | ~~14~~ | ~~T11: `modulepreload` for the island ESM graph~~                            |
| ~~ ~~ done — outgoing-call mic warm + the timing baseline (CHANGELOG v2.9.0, T11 bullet)                                                        | ~~15~~ | ~~T11: outgoing-call mic warm (mirror incoming)~~                            |
| ~~ ~~ done — the ICE gathering-time panel in the advanced area (CHANGELOG v2.9.0, T11 bullet)                                                   | ~~16~~ | ~~T11: ICE panel gathering-duration + time-to-first-media~~                  |
| ~~ ~~ done — evaluated in `docs/planning/2026-10-01_23-50_iceservers-trimming-evaluation.md` (T11.4); trimming not adopted                      | ~~17~~ | ~~T11: `iceServers` trimming evaluation~~                                    |
| ~~ ~~ done — M9 dial affordances shipped (CHANGELOG v2.9.0, T12 bullet)                                                                         | ~~18~~ | ~~T12: M9 dial affordances (A4/A5/A8/A9/K5)~~                                |
| ~~ ~~ done — M12 SMS segment countdown shipped (CHANGELOG v2.9.0, T12 bullet)                                                                   | ~~19~~ | ~~T12: M12 over-limit segment countdown~~                                    |
| ~~ ~~ done — M11 history filters shipped; the filter state is URL-addressable (CHANGELOG v2.9.0; 06-59 report)                                  | ~~20~~ | ~~T13: M11 history filters (D8–D10)~~                                        |
| ~~ ~~ duplicate — the 2026-10-01_06-59 ui-ux report rows 31-32 carry the verdicts (filter URL-addressable; breadcrumb not adopted)              | ~~21~~ | ~~T13: M16 URL state (E2/E3/E7/E8)~~                                         |
| ~~ ~~ done — M13 voicemail playback shipped (CHANGELOG v2.9.0, T14 bullet)                                                                      | ~~22~~ | ~~T14: M13 voicemail playback (C1–C3/C9/C10)~~                               |
| ~~ ~~ done — M14 fax depth shipped (CHANGELOG v2.9.0, T14 bullet)                                                                               | ~~23~~ | ~~T14: M14 fax depth (C4–C6)~~                                               |
| ~~ ~~ done — M17 feedback/trust shipped (CHANGELOG v2.9.0, T15 bullet)                                                                          | ~~24~~ | ~~T15: M17 feedback/trust (J2/J3/J4/J7/J8/J9)~~                              |
| ~~ ~~ done — M15/M20/M26 visual tokens, theming, shell sizing shipped (CHANGELOG v2.9.0, T16 bullet)                                            | ~~25~~ | ~~T16: M15 visual tokens + M20 theming + M26 sizing~~                        |
| ~~ ~~ done — M18/M19 onboarding + mobile shipped (CHANGELOG v2.9.0, T17 bullet)                                                                 | ~~26~~ | ~~T17: M18 onboarding + M19 mobile extras~~                                  |
| ~~ ~~ done — M21/M22 thread organization + reply snippets shipped (CHANGELOG v2.9.0, T18 bullet)                                                | ~~27~~ | ~~T18: M21 messaging richness + M22 pin/archive/mute (server design first)~~ |
| ~~ ~~ done — M24 RTL/logical properties + M25 A6/A10 focus and device self-test shipped 2026-10-02 (ROADMAP)                                    | ~~28~~ | ~~T19: M24 i18n/RTL/status dots + M25 call depth~~                           |
| ~~ ~~ duplicate — the 2026-10-02_11-43 T21-T22 report §a row 1 carries the verdict (module golden check)                                        | ~~29~~ | ~~T21: module-output golden fixture + check entry~~                          |
| ~~ ~~ duplicate — the 2026-10-02_11-43 T21-T22 report §a row 2 carries the verdict (release-time version guard)                                 | ~~30~~ | ~~T21: `release.sh` `webphoneVersion`↔`git describe` guard~~                 |
| ~~ ~~ done 2026-11-11 — the webphone-backup + webphone-backup-drill VM legs ran green on KVM (TODO_LIST KVM row)                                | ~~31~~ | ~~T21: run KVM backup VM + drill post-split~~                                |
| ~~ ~~ duplicate — the 2026-10-02_11-43 T21-T22 report §a row 4 carries the verdict (actionlint over ci.yml, exit 0)                             | ~~32~~ | ~~T21: `actionlint` over CI workflow~~                                       |
| ~~ ~~ duplicate — the 2026-10-02_11-43 T21-T22 report §a row 3 carries the verdict (shared goTools/goEnv devshells)                             | ~~33~~ | ~~T21: dedupe `devShells.ci`/`default` Go env~~                              |
| ~~ ~~ duplicate — the 2026-10-02_11-43 T21-T22 report §a row 5 carries the verdict (exceptions recorded in CHANGELOG)                           | ~~34~~ | ~~T21: record accepted exceptions + declined `go-standard`~~                 |
| ~~ ~~ done — the health.css build script + checks.health-css canary landed (CHANGELOG v2.9.0; session3 report row 28)                           | ~~35~~ | ~~T22: commit `health.css` build script + CI rebuild wiring~~                |
| ~~ ~~ duplicate — the 2026-10-02_08-26 session3 report row 29 carries the verdict (family pins: thread_flag, count_archived, snippets)          | ~~36~~ | ~~T22: `family_test.go` pins for new error codes~~                           |
| ~~ ~~ decided — daemon push lag breaks only after 1 h (sitting pack §F row 19); the divergence is documented live daemon behavior               | ~~37~~ | ~~T22: investigate local-main-ahead-of-remote divergence~~                   |
| ~~ ~~ done — `scripts/ui-capture.py` + the 14-shot light/dark matrix (CHANGELOG v2.9.0, T23 bullet)                                             | ~~38~~ | ~~T23: persist `scripts/ui-capture.py` + 12-shot matrix~~                    |
| ~~ ~~ done — the visual-harness posture recorded: local-only by budget decision (AGENTS § Commands)                                             | ~~39~~ | ~~T23: AGENTS "visual gate" note~~                                           |
| ~~ ~~ done — the stale copy was already gone by the addendum; the live registry is `docs/dedup-registry.md`                                     | ~~40~~ | ~~Fix `docs/status/dedup-registry.md` broken links (or remove duplicate)~~   |
| ~~ ~~ done — chmod +x applied in the session-2 addendum; `scripts/render-diff.py` is executable today                                           | ~~41~~ | ~~`chmod +x scripts/render-diff.py` (ruff EXE001)~~                          |
| ~~ ~~ done — the 8 mypy tuple shapes were lying annotations, fixed truthful; smoke is mypy-clean (CHANGELOG v2.9.0)                             | ~~42~~ | ~~Fix 8 `mypy` findings in `scripts/webphone-smoke.py`~~                     |
| ~~ ~~ done — the 8 oxlint unused-var warnings fixed across theme-preload.js + island tests (addendum)                                           | ~~43~~ | ~~Clear 7 `oxlint` unused-var warnings in island tests~~                     |
| ~~ ~~ done — the 2 HW-4 infos suppressed with a reason at the ProvideNamed sites (addendum)                                                     | ~~44~~ | ~~Suppress 2 `samber-linter` HW-4 infos with reasoned comment~~              |
| ~~ ~~ done — AGENTS.md compacted 705 → 364 in the addendum, under the 377 cap                                                                   | ~~45~~ | ~~T26: compact `AGENTS.md` 705 → ≤377 lines (war stories → lessons)~~        |
| ~~ ~~ → resolved — routed to TODO_LIST § Round-5 plan tail (markdownlint posture execution, post-sitting row-18 verdict)                        | ~~46~~ | ~~T26: markdownlint posture ratification~~                                   |
| ~~ ~~ done — schema_version v2 shipped with T18; migrations run as ordered steps, never ad-hoc ALTERs (CHANGELOG v2.9.0)                        | ~~47~~ | ~~T25: document `schema_version` trigger (gate on first ALTER)~~             |
| ~~ ~~ done — the internal/server auth-package carve executed 2026-11-12, extended to platform; html carve ruled out (TODO_LIST)                 | ~~48~~ | ~~T25: `internal/server` carve (trigger: next file added)~~                  |
| ~~ ~~ done — the docs-health sweeps continued (v6/v7/v8 named in TODO_LIST; this file re-annotated in the v11 sweep)                            | ~~49~~ | ~~T27: annotate/archive recent status reports~~                              |
| ~~ ~~ done — the addendum verification: fresh-binary smoke 47+4 green, full go test green, golangci-lint 0 issues, buildflow logged             | ~~50~~ | ~~Final gates: buildflow full + flake check + smoke after all edits~~        |

---

## g) Questions I cannot answer myself (3)

~~1. **Ring-silence authorisation (T06).** The row says implementation "awaits the~~ resolved by events — the owner ruled KEEP (session-2 addendum)
owner's go (tied to 'was your ring actually silent?')". Your blanket "do the
whole list" read to me as the go, so I shipped it. Confirm, or revert?
~~2. **AGENTS.md compaction (T26).** It needs "explicit owner permission + a quiet~~ done — the owner said go; compacted same session (705→364)
window" and is now **705 lines** vs the 377 cap. May I compact it this
session, or keep waiting for a declared quiet window?
~~3. **Stack E2E / T04.** The island-honesty row says the browser E2E is blocked by~~ routed — T04 stays blocked; the TODO cross-repo row owns the mod_enum repair-first chain
a **stack-side FreeSWITCH `mod_enum` build break**. Is that repaired yet — do
I defer T04 (and its dependents) or is a stack session taking it?

---

_Point-in-time snapshot. `TODO_LIST.md` remains the living source; (f) is
harvest material for `docs-health` HARVEST when the session continues._

---

## Session 2 addendum (2026-10-01 continued)

Answers received: (Q1) T06 ring fix **KEEP**; (Q2) AGENTS.md compaction **go**;
(Q3) stack E2E status **"i do not know"** → T04 stays BLOCKED (handover only).

Completed + verified this session:

- **Suite confirmation**: island `node:test` green (120/120) and full
  `go test -count=1 ./...` green. The earlier hang was an authoring bug in
  `calls.test.mjs` (a gated `invite()` that the initial `placeCall` awaited) —
  fixed; also corrected the "failed hold" toast assertion (the settled state
  re-announces "connected", so the failure toast is not last).
- **T08 pins**: shell spec for the swap-time `aria-current` mirror + the tab
  skeleton reveal/hide + the "settled send is never rolled back" morph edge;
  server `TestServedPageHoldsTheDomContract` now asserts `aria-current="page"`
  and `"false"`; the over-promising `#wp-live` comment was corrected; the
  release runbook gained the "served-markup changes owe the stack E2E" rule.
- **T05 owed pin**: `TestShellHtmlLangFollowsSessionLang` (4 cases: cookie wins,
  Accept-Language fallback, EN default).
- **T20 hygiene**: `chmod +x scripts/render-diff.py`; 3 errcheck `defer
  Close()` findings fixed (fax/service.go, paperless_test.go, version_test.go);
  8 oxlint warnings fixed across theme-preload.js + island tests; 2
  samber-linter HW-4 infos suppressed with a reason at the ProvideNamed sites.
  (The `docs/status/dedup-registry.md` link finding was already gone.)
- **T10 perf**: `/assets/*` now serves a strong content ETag (sha256) and
  answers `If-None-Match` with a bodyless 304, plus scoped gzip (never
  `/events`); the stale "caching buys nothing" comment rewritten. New tests
  `TestAssetsCarryContentETag` + `TestAssetsGzipWhenAccepted`.
- **T26**: AGENTS.md compacted 705 → 364 lines (≤377); the moved train
  chronology/evidence appended to `docs/lessons.md` under "Provenance moved out
  of AGENTS.md".

Verification: fresh-binary smoke 47+4 green with the new asset caching; full
`go test` green; golangci-lint 0 issues; full buildflow run logged separately.
**Not started (still on `TODO_LIST.md`)**: T11, T12–T19 (the UI/UX M9–M26
train), T20 remainder, T21–T23, T25. Owner legs T01/T02/T04/T09/T24/T27 remain
handover-only.
