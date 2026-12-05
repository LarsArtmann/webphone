# SUPERB: Send-failure UX hardening (2026-09-22)

> ARCHIVED 2026-10-01 (retro-banner 2026-12-04, docs-health v11 sweep): closed history — archived snapshot of "SUPERB: Send-failure UX hardening (2026-09-22)"; per-item verdicts inline where evidence was found. Every gated item carries a verdict.

Train owner: agent session, 2026-09-22 16:07. Trigger: live
self-send test on pbx.artmann.tech (Telnyx HTTP 400, error 40310,
"Source and destination cannot be the same number: +17287289311")
followed by a UX review of the failure flow.

**2026-09-24 update — train C SHIPPED** (`gateway.SelfSendRejection`,
both lanes). The owner dichotomy ("instant refusal vs
evidence-preserving failed row") resolved with BOTH properties: the
services refuse a send to the extension's own DID (config identities)
BEFORE the gateway call — zero provider roundtrip — but after the row
is persisted, so the failed message/fax job survives as evidence and
the SSE nudge fires. The refusal is a locally synthesized
`gateway.ErrProviderRejected` (Status 400), which classifies Rejection
and therefore rides the EXISTING train-E 422 arm unchanged: banner +
toast with the reason, no retry affordance. Guard off = no identities
map/entry (loopback dev and unconfigured installs unaffected). Pinned
by `selfsend_test.go` in both service packages (provider never
consulted, row failed, family Rejection) and the server tests
(`TestThreadViewWarnsOnSelfSend`, `TestFaxToOwnNumberIsRefusedLocally`).
F stays deferred per its own rule (no self-send recurrence observed).

## Context and evidence

Three findings from the live transcript plus the code, each with its
evidence:

~~1. **The reason renders where the user is not looking.** On a failed
send, htmx's `responseHandling` retargets the server's `.wp-error`
banner into `#wp-tab-error`, which sits ABOVE the tab region
(layout.templ), while the reply composer swaps with
`show:window:bottom` — the viewport is pinned to the bottom. The
error toast fades after seconds; the only durable artifact inside
the viewport is a failed bubble whose entire story is the word
"failed" (`OutboundStatusBadge`).~~ resolved — standing record: `docs/error-contract.md` § Send-failure UX layering; mitigations shipped this train, in-bubble story followed (train D)
~~2. **Double submits are not guarded.** The transcript holds TWO
identical "Can I text myself?" failures at 1:31PM: the webhook
round-trip takes seconds, the Send button stays live, both clicks
fired, both were refused. Duplicate outbound sends are a real
hazard for every recipient, not just self-sends.~~ resolved — shipped this train (`56caf373`): hx-disabled-elt on all three send forms; pinned by TestSendFormsDisableWhileInFlight
~~3. **Self-send is discoverable only by failing.** The panel already
renders "sending as +1…" (`identity.from`) and the thread header
shows the same number, but nothing connects them for the user at
intent time. The server knows the identity
(`identityFor`, config `identities`) yet only displays it.~~ resolved — self-send notice shipped this train; local refusal shipped 2026-09-24 (`37ffc53d`, gateway.SelfSendRejection) before the provider roundtrip

## Pareto breakdown

| Layer                                                                                                                                          | Items                                                                                    | Rationale                                                                 |
| ---------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ------------------------------------------------------------------------- |
| ~~20% → 80%~~ done — A and B shipped this train; C followed 2026-09-24 (update above)                                                          | ~~A. Double-submit guard · B. Self-send notice · C. Pre-flight self-send rejection~~     | ~~All three kill doomed round-trips or duplicate sends at ~zero risk~~    |
| ~~4% → 64%~~ done — commit `56caf373` (2026-09-22, the A+B train)                                                                              | ~~A + B (THIS TRAIN)~~                                                                   | ~~Pure view-layer work, no store/model change, no contract change~~       |
| ~~1% → 51%~~ done — included in the A+B train (`56caf373`)                                                                                     | ~~A alone~~                                                                              | ~~One htmx attribute × 3 forms; eliminates an evidence-backed bug class~~ |
| ~~other 20%~~ done — resolved — train E shipped (`6ac8962a`); D's failure-kind persistence shipped; F deferred by its own rule (no recurrence) | ~~D. Bubble failure story · E. Honest 422 semantics · F. Own-DID live composer warning~~ | ~~The remaining durability/retry/operator-clarity work~~                  |

Deferred items and why:

- **C (pre-flight self-send rejection, 422 fast path)**: small, but it
  changes thread behavior (instant refusal without a saved failed row
  vs today's evidence-preserving failed row with the provider reason).
  Owner call; tracked in TODO_LIST.
- **D (bubble failure story)**: needs a persisted failure detail +
  kind on the message row (store migration, SSE payload, retry
  affordance). Its own train.
- **E (provider refusal → 422, honest log family)**: cross-repo
  contract change (pinned tests, failure→feedback table, stack runbook
  § error contract must move together). Its own train, best bundled
  with D.
- **F (own-DID on the session payload, live composer warning)**: only
  if self-sends keep recurring after B (+C) ship.

## Coarse plan (tasks 30–100 min), sorted by impact/effort

| #                                                                                                                                              | Task                                                                                   | Impact                                                                                  | Effort   | Status        |
| ---------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------- | -------- | ------------- |
| ~~ ~~ done at `56caf373` — pinned by TestSendFormsDisableWhileInFlight                                                                         | ~~1~~                                                                                  | ~~Double-submit guard: `hx-disabled-elt` on the three send forms~~                      | ~~High~~ | ~~XS~~        |
| ~~ ~~ done at `56caf373` — pinned by TestIsSelfThread + TestThreadViewWarnsOnSelfSend                                                          | ~~2~~                                                                                  | ~~Self-send notice in ThreadView (helper + i18n + CSS + tests)~~                        | ~~High~~ | ~~S~~         |
| ~~ ~~ done — CHANGELOG entries + AGENTS.md Gateway-seam insight live; TODO_LIST follow-ups committed (session report §a)                       | ~~3~~                                                                                  | ~~Plan doc, CHANGELOG, TODO_LIST, AGENTS.md durable knowledge~~                         | ~~Med~~  | ~~S~~         |
| ~~ ~~ done — 13/13 go packages, smoke 38/0, fmt clean, push verified (`56caf373`); buildflow re-greened after the CRM train folded (`4320c7d`) | ~~4~~                                                                                  | ~~Gates: templ generate, go test -count=1 ./…, nix fmt, buildflow, smoke, commit+push~~ | ~~Med~~  | ~~S~~         |
| ~~5~~ done at `37ffc53d`                                                                                                                       | ~~C: pre-flight self-send 422 fast path (owner decision: keep failed-row evidence?)~~  | ~~Med-High~~                                                                            | ~~S~~    | ~~next~~      |
| ~~6~~ done at `6ac8962a`                                                                                                                       | ~~E: provider refusal → 422 + family vocabulary; contract + runbook sync~~             | ~~Med~~                                                                                 | ~~S-M~~  | ~~next~~      |
| ~~7~~ done — FailureKind persistence shipped (internal/cqrs/threads*); the retry-affordance question lives in ROADMAP § Open questions         | ~~D: persist failure detail+kind; wp-failed bubble, disclosure, retry-when-retryable~~ | ~~High~~                                                                                | ~~M-L~~  | ~~next~~      |
| ~~8~~ done — moot per its own rule — no self-send recurrence observed (09-24 update)                                                           | ~~F: own-DID on session payload + live composer warning~~                              | ~~Low-Med~~                                                                             | ~~M~~    | ~~on demand~~ |

## Fine plan (tasks ≤ 12 min each) — this train

| #                                                       | Task                                                                                                            | Verifies via                       |
| ------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------- | ---------------------------------- |
| ~~1.1~~ done — ran with parent 2 (parent verdict above) | ~~Add `thread.selfNotice` to en+de dictionaries (i18n.go)~~                                                     | ~~i18n parity test~~               |
| ~~2.1~~ done — ran with parent 2 (parent verdict above) | ~~Add `isSelfThread(identity, remote)` to views/helpers.go (ParsePhone both sides; "" and undialable → false)~~ | ~~helpers unit test~~              |
| ~~2.2~~ done — ran with parent 2 (parent verdict above) | ~~Unit-test isSelfThread: empty, mismatch, match-with-spaces, undialable~~                                      | ~~`go test ./internal/web/views`~~ |
| ~~2.3~~ done — ran with parent 2 (parent verdict above) | ~~ThreadView: render `.wp-notice` (role="note") after the error banner when isSelfThread~~                      | ~~server test~~                    |
| ~~2.4~~ done — ran with parent 2 (parent verdict above) | ~~app.css: `.wp-notice` quiet warn line (token vars only, class not style)~~                                    | ~~served-asset test unchanged~~    |
| ~~1.1~~ done — ran with parent 1 (parent verdict above) | ~~`hx-disabled-elt="find button[type=submit]"` on NewMessageForm~~                                              | ~~server test pin~~                |
| ~~1.2~~ done — ran with parent 1 (parent verdict above) | ~~Same on the ThreadView reply composer~~                                                                       | ~~server test pin~~                |
| ~~1.3~~ done — ran with parent 1 (parent verdict above) | ~~Same on the fax compose form (fax.templ)~~                                                                    | ~~server test pin~~                |
| ~~4.1~~ done — ran with parent 4 (parent verdict above) | ~~`templ generate ./internal/web/views/` and inspect the diff~~                                                 | ~~build~~                          |
| ~~4.2~~ done — ran with parent 4 (parent verdict above) | ~~Server test: notice shown when thread remote == identities[ext]; hidden otherwise (newTestServerWithConfig)~~ | ~~go test~~                        |
| ~~4.3~~ done — ran with parent 4 (parent verdict above) | ~~Server test: all three send forms carry the disable directive~~                                               | ~~go test~~                        |
| ~~4.4~~ done — ran with parent 4 (parent verdict above) | ~~`nix fmt` (prettier owns app.css) and re-check diff~~                                                         | ~~treefmt clean~~                  |
| ~~3.1~~ done — ran with parent 3 (parent verdict above) | ~~CHANGELOG Unreleased entries~~                                                                                | ~~review~~                         |
| ~~3.2~~ done — ran with parent 3 (parent verdict above) | ~~TODO_LIST: add trains C/D/E/F with the deferral rationale~~                                                   | ~~review~~                         |
| ~~3.3~~ done — ran with parent 3 (parent verdict above) | ~~AGENTS.md: durable insight (focal mismatch + double-submit evidence + notice contract)~~                      | ~~review~~                         |
| ~~4.5~~ done — ran with parent 4 (parent verdict above) | ~~`nix develop -c go test -count=1 ./...`~~                                                                     | ~~green~~                          |
| ~~4.6~~ done — ran with parent 4 (parent verdict above) | ~~`BUILDFLOW_NO_RESULT_CACHE=1 buildflow` (via scripts/buildflow.sh)~~                                          | ~~green~~                          |
| ~~4.7~~ done — ran with parent 4 (parent verdict above) | ~~`python3 scripts/webphone-smoke.py`~~                                                                         | ~~32 checks~~                      |
| ~~4.8~~ done — ran with parent 4 (parent verdict above) | ~~Explicit detailed commit + push + `git ls-remote` verification~~                                              | ~~ls-remote == HEAD~~              |

## Execution graph

```mermaid
flowchart TD
    P[Plan doc + pareto] --> I[i18n keys en+de]
    P --> H[isSelfThread helper]
    H --> HU[helper unit tests]
    I --> T[ThreadView notice + hx-disabled-elt x2 forms]
    H --> T
    T --> F[fax form hx-disabled-elt]
    T --> C[app.css .wp-notice]
    F --> G[templ generate]
    C --> G
    G --> S[server tests: notice shown/hidden, disable pins]
    S --> V[nix fmt + go test -count=1 ./...]
    V --> B[buildflow + smoke]
    V --> D[CHANGELOG / TODO_LIST / AGENTS.md]
    B --> CM[explicit commit + push + ls-remote]
    D --> CM
    CM -.-> N1[next train C: pre-flight 422]
    CM -.-> N2[next train E: honest 422 semantics]
    CM -.-> N3[next train D: bubble failure story]
```

## Constraints (do not break)

- CSP: styling rides classes only, never inline `style` attributes.
- The `.templ` files never import `github.com/a-h/templ`.
- SSE payloads keep greppable row classes (`wp-bubble` untouched);
  new stateful nodes in morph surfaces need stable ids (none added
  here — the notice is static server-rendered).
- i18n: new keys in BOTH en and de (parity test enforces); shell copy
  stays English (D3) — but the notice is panel copy, so it localizes.
- The DOM contract test (35 island ids) is untouched: changes live in
  tab partials only.
- `hx-disabled-elt` with the extended `find` selector is core htmx
  (2.x) — no extension, no JS, request-scoped re-enable.

## Verification gates (this train)

~~1. `templ generate` diff reviewed (only the two templ files regenerate).~~ done — reviewed this train; only the two templ files regenerated (Verdict section; shipped in `56caf373`)
~~2. `nix develop -c go test -count=1 ./...` green.~~ done — full go test green, 13/13 packages (Verdict section)
~~3. `nix fmt` clean; `BUILDFLOW_NO_RESULT_CACHE=1 buildflow` green.~~ done — nix fmt clean; buildflow red was attributed external, re-greened 2026-09-22 after the CRM train folded (`4320c7d`)
~~4. `python3 scripts/webphone-smoke.py` 32/32.~~ done — smoke self-booted 38/0 (Verdict section; canonical run)
~~5. `git ls-remote origin main` == local HEAD after push.~~ done — ls-remote == HEAD after push (fine-plan 4.8 above; `56caf373` pushed)

## Verdict

~~EXECUTED 2026-09-22 (A + B shipped; C/D/E/F planned in TODO_LIST).~~ done at v2.6.0 (2026-09-22)

- A: all three send forms carry `hx-disabled-elt` (pinned by
  `TestSendFormsDisableWhileInFlight`).
- B: `wp-notice` renders on self-threads (both sides parsed; pinned by
  `TestIsSelfThread` + `TestThreadViewWarnsOnSelfSend`); en/de.
- Gates: templ generate; `nix fmt` clean; `go test -count=1 ./...`
  13/13 green; smoke 38/0 (self-booted); erraudit scoped to the
  touched package: 0 violations.
- ATTRIBUTED EXTERNAL RED: full buildflow fails on 7 erraudit
  findings, ALL in the concurrent session's contacts/crm files
  (contactID context loss in internal/crm/*, contacts_api.go, the
  contacts paths of actions.go) — not this train's files; the train is
  not gated on their in-flight work. Re-run buildflow after their
  train folds.
- The auto-commit daemon swept most edits into chore commits
  mid-train; the explicit narrative commit lands at this phase
  boundary.
