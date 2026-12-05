# Status report: composer UX train, mid-flight freeze (2026-09-22 16:48)

> CLOSED 2026-09-23 (docs-health): the frozen 20% landed at close-out
> (`5cce98d` — gates, docs, narrative commit); per-thread drafts shipped
> as T21d; the next-train ideas below all shipped in v2.6.0 (typeahead,
> jump chip + the rest of the ux-raw-ideas train, tag `807ca0c`). Still
> open, routed: trains C/E/F + fax guard (TODO send-failure row), de
> native review + screenshot QA (TODO theme-knob row), contacts in-flight
> guard decision (owner-calls).

Scope: THIS session's second train (composer UX batch) as frozen by
the owner's report request. The train is ~80% implemented and gated on
its fast paths; the remaining 20% is enumerated below so resuming is a
checklist, not archaeology. First-train state (send-failure UX,
`56caf37`, pushed+verified) is unchanged. A concurrent session (CRM
names → contacts/crm, backup retention) collided twice; both
collisions are documented.

## Self-review (the three questions)

**What did you forget?**

~~1. shell.js is inside the island-lint scope (`oxlint … shell.js`,~~ resolved — env.browser already covered DataTransfer; no oxlint.json change; island-lint green on resume
flake.nix) — the AGENTS rule "new browser globals go in the config's
globals block" existed and I applied it only at the LAST recon step:
`DataTransfer` is referenced by my new chip code and is NOT in
`island/oxlint.json` globals. `nix flake check` would fail closed.
Caught, not yet fixed.
~~2. Same verification-class gap I flagged in the 16:29 report: the~~ resolved — Enter-to-send + field-sizing verified in the ×2 green stack browser E2E (19:55; f/7-8)
Enter-to-send path (requestSubmit → htmx submit binding) is verified
through stubs and reasoning only, not at a browser or the served
htmx.min.js — I criticized exactly this yesterday-evening for
hx-disabled-elt and repeated the pattern.
~~3. `field-sizing: content` degradation claimed, not proven in the E2E~~ resolved — field-sizing posture covered by the ×2 green stack browser E2E runs (19:55)
chromium.

**What could you have done better?**

- My first time-format test fixture used `time.UTC` while the helpers
  render `.Local()` — failed on this host's TZ; fixed by riding
  `time.Local` (the failure was mine, caught by my own test — the pin
  worked as intended).
- Drafted a server test against a client helper (`doRaw`) that doesn't
  exist; caught at edit time and replaced with the established
  jar-merge idiom (should have read the harness for the pattern first —
  I DID have it in context from line 107 and missed it).
- Two genuine stub bugs surfaced via failing specs (helpers.mjs `append`
  not variadic; className vs ".class"-selector mismatch in closest) —
  fixed in the STUB toward real-DOM semantics, not by weakening the
  tests. That was the right call; the repro-then-fix loop cost ~4 min.

**What could you still improve?** → (e)/(f). Nothing shipped broken;
the risk is entirely in the not-yet-run gates.

**Did you lie?** No. 49/49 island node tests, views+server go suites
green — all re-runnable. Everything else is honestly labeled unrun.

## a) FULLY DONE

| Item                                                                                                                                                                                | Evidence                                                   |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------- |
| ~~Plan doc (pareto 20/4/1, coarse+fine tables, mermaid, constraints)~~ done — evidence as recorded in the row                                                                       | ~~`docs/planning/2026-09-22_16-36_SUPERB-composer-ux.md`~~ |
| ~~T3 time helpers `formatClock`/`formatStamp` + unit tests (en byte-stable, de 24h)~~ done — evidence as recorded in the row                                                        | ~~helpers.go/helpers_test.go green~~                       |
| ~~T3 call sites: Bubble, relativeTime(+lang), FaxRow, vmWhen(+lang)~~ done — evidence as recorded in the row                                                                        | ~~messages/fax/voicemail .templ, regenerated~~             |
| ~~T1 textarea composers (both message forms, `wp-compose-body`) + segcount spans + attach containers (reply + fax)~~ done — evidence as recorded in the row                         | ~~`TestComposerCarriesSegmentCounterAndTextarea` green~~   |
| ~~T1/T2/T4 shell.js §4: GSM-7/UCS-2 segmentation, Enter/Shift+Enter (+IME guard), counter DOM update, chips render/remove via DataTransfer~~ done — evidence as recorded in the row | ~~`composer.test.mjs` — 5 specs~~                          |
| ~~helpers.mjs upgrades: variadic append, selector matcher (class selectors), DataTransfer stub~~ done — evidence as recorded in the row                                             | ~~49/49 node tests green~~                                 |
| ~~CSS: field-sizing textarea, segcount, chips (+`[hidden]` guard vs author display)~~ done — evidence as recorded in the row                                                        | ~~app.css~~                                                |
| ~~Server lang test: en meridiem vs de 24h bubble clock (wp-lang cookie)~~ done — evidence as recorded in the row                                                                    | ~~`TestBubbleClockFollowsLanguage` green~~                 |
| ~~Concurrent-collision handling: multiedit conflict re-read+reapplied; their store generics breakage waited out, not touched~~ done — evidence as recorded in the row               | ~~git history~~                                            |

## b) PARTIALLY DONE (the frozen 20%)

| Item                                                                                                                 | What's missing                                                                                                                    |
| -------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------- |
| ~~Island-lint gate~~ done — env.browser already covered DataTransfer; island-lint green on resume (no config change) | ~~`DataTransfer` must be added to `internal/web/assets/island/oxlint.json` globals; then run the oxlint command locally~~         |
| ~~Full gates~~ done at `5cce98d` — full gates green at the close-out                                                 | ~~`go test -count=1 ./...` (only views+server run), `nix fmt`, buildflow (check concurrent train's erraudit state first), smoke~~ |
| ~~Paper trail~~ done at `5cce98d` — CHANGELOG entries + plan verdict landed with the close-out                       | ~~CHANGELOG Unreleased entries, plan-doc verdict section~~                                                                        |
| ~~Narrative commit + push + ls-remote~~ done at `5cce98d` — narrative commit pushed + ls-remote verified             | ~~Not yet (daemon chore-sweeps hold the code so far)~~                                                                            |
| ~~Browser-truth verification~~ done — requestSubmit↔htmx + field-sizing covered by the ×2 green stack E2E (19:55)    | ~~requestSubmit↔htmx interplay + field-sizing posture (E2E or served-artifact level)~~                                            |

> Resolved 2026-09-22 (docs-health): island-lint ran green on resume
> (env.browser already covered DataTransfer — no config change needed);
> full gates + CHANGELOG + narrative commit landed (5cce98d); per-thread
> drafts shipped (T21d). The browser-truth E2E stays with the release
> TODO row; train C/E owner calls stay in the send-failure TODO row.

## c) NOT STARTED

| Item                                                                                                                                                                                              | Note                               |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------- |
| ~~Next-train ideas from the plan: dial typeahead (PBX_CONFIG contacts), jump-to-latest chip, per-thread drafts~~ done (all shipped in v2.6.0 — ux-raw-ideas train + T21d)                         | ~~planned, coarse table rows 6-8~~ |
| ~~Carried from train 1: C (pre-flight self-send, owner call open), D (bubble failure story), E (422 semantics), F (live own-DID warning)~~ done — D only (`1bec154`); C/E/F still open (TODO row) | ~~TODO_LIST row~~                  |
| ~~Stack browser E2E re-run — now covers TWO trains of markup changes~~ done — E2E ×2 green 19:55; the v2.6.0 chain's owed ×2 ran green at release (2026-09-23)                                    | ~~declared gate, still skipped~~   |

## d) TOTALLY FUCKED UP

Nothing shipped broken (nothing final shipped yet at all). Stumbles:

~~1. The `DataTransfer` globals omission — found by my own last recon~~ resolved — env.browser already covered DataTransfer; island-lint green on resume, no config change
step, unfixed at freeze. If the daemon's flake check runs before I
resume, it fails on MY code.
~~2. The UTC/Local test fixture error (mine, self-caught).~~ fixed — rode time.Local in-session (self-caught); suite green at the 5cce98d close-out
~~3. The phantom `doRaw` harness call (mine, caught at edit time).~~ fixed — caught at edit time; replaced with the jar-merge idiom (no doRaw in the tree today)
~~4. Repeated the verify-through-stubs-only pattern after criticizing it~~ resolved — requestSubmit↔htmx + field-sizing verified by the ×2 green stack E2E (19:55)
in the morning report — the honest headline of this freeze.

## e) WHAT WE SHOULD IMPROVE

~~1. A "new browser global → oxlint.json" reflex step in the plan's~~ resolved — standing rule: AGENTS.md § Hard-won rules (island lint gate: new browser globals go in the globals block)
fine-table for ANY shell.js/island work (the rule is in AGENTS; the
process step wasn't in my table).
~~2. Behavior added via JS needs one browser-truth gate per train (E2E~~ resolved — standing rule: AGENTS.md § The DOM + bundle contract (browser E2E re-run after any markup change)
or served-artifact grep) — stubs prove logic, not integration.
~~3. Read the test harness for an existing idiom BEFORE drafting new
test code against imagined helpers.~~ duplicate — §d 3 carries the verdict (doRaw fixed in-session; no standing harness-first rule in AGENTS/lessons)

## f) Next tasks (resume order, impact-sorted)

| #                                                                                                                                           | Task                                                                                                                                                       | Impact              | Effort  |
| ------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------- | ------- |
| ~~1~~                                                                                                                                       | ~~Add DataTransfer to island/oxlint.json globals; run island-lint command locally~~ done — env.browser already covered DataTransfer — gate green on resume | ~~High (gate red)~~ | ~~XS~~  |
| ~~2~~                                                                                                                                       | ~~`nix fmt` (prettier owns shell.js/app.css/island-tests)~~ done — nix fmt clean at close                                                                  | ~~High~~            | ~~XS~~  |
| ~~3~~                                                                                                                                       | ~~Full `go test -count=1 ./...`~~ done — full suite green, 5cce98d close-out                                                                               | ~~High~~            | ~~S~~   |
| ~~4~~                                                                                                                                       | ~~Buildflow (attribute any concurrent-train findings first) + smoke 38/0~~ done — buildflow green post-convergence + smoke 38/0                            | ~~High~~            | ~~S~~   |
| ~~5~~                                                                                                                                       | ~~CHANGELOG Unreleased entries + plan verdict~~ done — CHANGELOG entries + plan verdict landed with the close-out                                          | ~~Med~~             | ~~S~~   |
| ~~6~~                                                                                                                                       | ~~Narrative commit + push + `git ls-remote` verify~~ done — narrative commit 5cce98d pushed + verified                                                     | ~~High~~            | ~~XS~~  |
| ~~7~~                                                                                                                                       | ~~Stack browser E2E re-run (covers train 1 + 2 markup; ~6-7 min)~~ done — E2E ×2 green 19:55                                                               | ~~High~~            | ~~S~~   |
| ~~8~~                                                                                                                                       | ~~Verify requestSubmit↔htmx at served htmx.min.js / E2E; field-sizing in E2E chromium~~ done — covered by the ×2 green E2E runs (forms driven end-to-end)  | ~~Med~~             | ~~S~~   |
| ~~9~~                                                                                                                                       | ~~Dial typeahead train (PBX_CONFIG contacts, zero round-trips)~~ done — typeahead shipped, ux-raw-ideas D in v2.6.0                                        | ~~High~~            | ~~M~~   |
| ~~10~~                                                                                                                                      | ~~Jump-to-latest chip on live pushes while scrolled up~~ done — jump chip shipped, ux-raw-ideas B in v2.6.0                                                | ~~Med~~             | ~~S~~   |
| ~~11~~                                                                                                                                      | ~~Per-thread draft persistence (localStorage)~~ done — drafts shipped, T21d in v2.6.0                                                                      | ~~Med~~             | ~~S~~   |
| ~~12~~ done at `37ffc53d` — self-send refusal shipped (train C: failed row persists, then the 422 refusal)                                  | ~~Train C decision + implementation (owner call, see g/1)~~                                                                                                | ~~High~~            | ~~S~~   |
| ~~13~~                                                                                                                                      | ~~Train D bubble failure story (persist reason+kind, retry-where-retryable)~~ done — train D shipped 1bec154                                               | ~~High~~            | ~~M-L~~ |
| ~~14~~ done at `6ac8962` — provider refusals answer 422 with their reason (send-failure train E)                                            | ~~Train E: provider refusal → 422 + family vocabulary + runbook sync~~                                                                                     | ~~Med~~             | ~~S-M~~ |
| ~~15~~ done — the train-C guard covers both lanes (message or fax to the own DID; commit 37ffc53d)                                          | ~~Fax-lane self-send guard (with C)~~                                                                                                                      | ~~Med~~             | ~~S~~   |
| ~~16~~ done at `70ce6421` — contacts add/import forms carry hx-disabled-elt (`internal/web/views/contacts.templ`; duplicate — 17-53 row 12) | ~~Contacts add/import in-flight guard decision (idempotent upsert — decide deliberately)~~                                                                 | ~~Low~~             | ~~XS~~  |
| ~~17~~ done — German-native review of the new copy ran 2026-09-30 (04-29 pareto plan F70)                                                   | ~~Native de review of new copy (none added this train — `thread.selfNotice` from train 1 still unreviewed)~~                                               | ~~Low~~             | ~~XS~~  |
| ~~18~~ done — ui-capture screenshot QA, 8 shots across both themes (04-29 pareto plan F71)                                                  | ~~Screenshot QA both themes (notice + chips + counter)~~                                                                                                   | ~~Low~~             | ~~XS~~  |

## g) Questions I cannot figure out myself

~~1. **Train C (still open from 16:29):** pre-flight self-send = instant~~ decided — failed row persists first, then the fast 422 refusal; shipped as train C (commit 37ffc53d, CHANGELOG Added)
422 with NO thread row, or today's evidence-preserving FAILED row?
~~2. **Resume:** finish tasks 1-6 (gates → docs → commit → push) now, or~~ decided — resumed as frozen; gates + docs + narrative commit landed at close-out (5cce98d)
change anything about the frozen implementation first?
~~3. **E2E:** one stack browser-E2E run now to cover both trains' markup~~ decided — ran now: stack E2E ×2 green 19:55; the v2.6.0 chain repeated ×2 green at release (2026-09-23)
changes, or fold into the next stack bump? (asked at 16:29, still
unanswered)

---

_`.md` per explicit owner instruction (skill default is HTML; override
flagged). Not manually committed — the auto-commit daemon owns sweeps
under the harness no-commit-without-request contract. The tree at
freeze mixes my files with the concurrent session's (CHANGELOG.md,
README.md, crm_test.go, store/messages.go are THEIRS — do not sweep
into a narrative commit blindly; `git add` by explicit path on resume._
