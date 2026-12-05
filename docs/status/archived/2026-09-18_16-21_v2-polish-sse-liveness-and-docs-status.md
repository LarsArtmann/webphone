# Status Report: WebPhone v2.0 — SSE Liveness, Proxy Hardening, Docs Overhaul

> ARCHIVED 2026-09-19 (retro-banner 2026-12-04, docs-health v11 sweep): closed history — archived snapshot of "Status Report: WebPhone v2.0 — SSE Liveness, Proxy Hardening, Docs Overhaul"; per-item verdicts inline where evidence was found. 33 numbered item(s) stay unstruck and none is open work: 24 are routed notes (an arrow to ROADMAP, TODO_LIST, FEATURES or PARKED), 4 carry an inline disposition and 5 are narrative observations (counted 2026-12-05; re-open only with new evidence).

**Date:** 2026-09-18 16:21
**Scope:** This session only (~16:00–16:21). It closed the named gaps
from `docs/status/2026-09-18_15-25_webphone-v2-rebuild-status.md`
(items 1, 2, 6, 9 + docs) and nothing else. All statements below are
based on work performed and observed in this session.

> Format note: the status-report skill's canonical format is HTML; the
> user explicitly requested Markdown — honored.

---

## Opening self-critique (the three questions)

**What did I forget?** Three things, all caught late: nav badges don't
live-update (noticed mid-session, only now documented); the `/events`
HTTP endpoint has no dedicated Go test (hub layer does); the 14-check
smoke suite lives in `/tmp` and evaporates on reboot.

**What could I have done better?** Start simpler. My first notifier
design was an over-clever generic type-switch; my first fax-status test
draft was literal placeholder junk that briefly sat in the file; my
smoke script failed three times on MY wrong expectations before it
tested anything real; and I asserted "34 contract ids" from the previous
session's summary instead of counting (it's 35).

**What can still be improved?** The liveness story is server-verified
only — no browser ever executed the SSE swaps this session. The nav
badges, transcript mark-read, and i18n for tabs remain open. Details in
(e)/(f).

---

## a) FULLY DONE ✅

### SSE liveness (the report's #2 gap)

- **Swap-safe fragments:** `ThreadsList`, `Transcript`, `FaxList`
  extracted in the views; `sse-swap` now targets inner list regions
  (`.wp-thread-list`, `.wp-fax-list`, `#thread-transcript`). Live
  pushes can no longer nest panels or wipe a half-typed composer draft
  — the old payloads (full panel incl. its own `sse-swap` wrapper)
  silently nested a section on every push.
- **`thread` events:** `Notifier.MessagesChanged` now publishes the
  affected thread's transcript — open conversations update live.
  Previously `sseEventThread` was defined but never sent.
- **Voicemail nudge:** the `voicemail` event is deliberately
  payload-less (the panel needs per-session PBX credentials the
  notifier must never hold); the panel re-fetches its partial on
  receipt. Wired into `deleteVoicemail` and into the `/phone-api`
  proxy (successful island voicemail polls — i.e. after registration
  and after each ended call — refresh an open voicemail tab). The dead
  `Notifier.VoicemailChanged` was deleted (ghost code removed).
- **SSE connects at island login:** `session.js` attaches
  `sse-connect="/events"` to `.wp-root` and calls `htmx.process` after
  the REGISTER-proven session POST — no reload, so the in-memory
  password and any call survive. Logout reloads the page (safe by
  construction; `keepalive` DELETE so the session dies even mid-nav).

### Proxy & client hardening (report's #6 gap)

- `/phone-api` proxy rides `pbx.Client.HTTPClient()` (15s timeout)
  instead of the timeout-less `http.DefaultClient`.
- Fixed a real latent bug in `pbx.Client.do()`: request bodies were
  JSON-encoded and then never sent (`req.Body = http.NoBody`); now the
  reader is passed to `NewRequestWithContext` with a Content-Type.
- Missing data dir is created at startup (0700) — previously the
  server died with SQLite's cryptic "unable to open database file
  (14)". Found by the smoke suite, not by code review.

### Tests (all green, `-count=1`)

- `TestSSEPushesSwapSafeFragments` — threads/thread/fax events carry
  fragments; asserts the forbidden strings (`<section`, `wp-compose`,
  `wp-back`, `wp-panel-head`) stay out of payloads.
- `TestPhoneAPIProxyInjectsCredentialsAndNudgesVoicemail` — Basic-auth
  injection (exact header), JSON/content-type passthrough, voicemail
  nudge fires on voicemail paths, does NOT fire on history (negative),
  unknown upstream paths → 404.
- `TestPhoneAPIProxyDisabledReturns503`, `TestFaxStatusWebhookUpdatesJob`
  (202 + panel shows failure; unknown ref → 404; invalid status → 400).
- Harness: `testServer` exposes hubs/faxes/phoneAPI;
  `newTestServerWithPhoneAPI`, `clientFor` helpers.

### Verification

- Live smoke over real HTTP (fresh binary, fresh data dir): **14/14
  PASS** — CSRF, session, signed-in SSE connect, voicemail trigger,
  thread list + transcript swap regions, unknown hook 404, inbound
  webhook → live `threads` + `thread` events with bubble fragments and
  no nested sections, open-thread view, proxy 503.
- `go build/vet/test ./...` ✅ · `nix fmt` ✅ · `nix build .#webphone` ✅
  · `nix flake check` + `--all-systems` ✅ · **aarch64-linux cross-build
  ✅** (build verified; no aarch64 runtime host) ·
  `BUILDFLOW_NO_RESULT_CACHE=1 buildflow` **exit 0** ✅.
- `update.sh` shfmt findings (pre-existing, uncommitted at session
  start) fixed via `buildflow -s shfmt --fix`; shellcheck + `bash -n`
  clean.

### Docs overhaul (the report's #1 gap) — docs-health BUILD+HARVEST+VERIFY

- **README** rewritten for v2: quick start (loopback = whole product,
  zero PBX), full config reference incl. the `__` env convention,
  integration contracts (PBX_CONFIG, phone API, outbound gateway,
  inbound hooks), FreeSWITCH bridge example, nginx deployment shape,
  dev commands.
- **FEATURES** v2 inventory with honest statuses (incl. i18n
  PARTIALLY_FUNCTIONAL: island en/de, tabs en-only; upstream browser
  E2E PARTIALLY_FUNCTIONAL pending switchover).
- **TODO_LIST** harvested: report f-list items done this session routed
  to CHANGELOG, the rest kept with evidence citations; stale v1 items
  merged/dropped.
- **CHANGELOG** 2.0.0 entry (Added/Changed/Fixed).
- **AGENTS.md** rewritten for v2: commands (GOEXPERIMENT, templ path),
  DOM/bundle contract (35 ids + E2E hooks), architecture invariants
  (island never unloads, acyclic graphs, session model, SSE fragment
  rule, gateway seam, owner scoping, CSP), hard-won knowledge.
- CONTRIBUTING templ command aligned; stale `config.Load()` comment
  (old env convention) fixed; cross-file consistency checked (one
  status conflict fixed: session persistence now PLANNED in both
  FEATURES and TODO_LIST).

## b) PARTIALLY DONE ⚠️

- ~~**README deployment section** is written under the current
  ASSUMPTION (the telephony stack owns TLS/WSS/nginx and reverse-proxies
  to the binary). It becomes wrong the day the user decides this repo
  ships the NixOS module — the decision is still open (see g).~~ — resolved: module shipped (18:50 #5); README documents both shapes; switchover DONE (ROADMAP).
- ~~**SSE verification depth:** hub-level Go tests + one live HTTP smoke
  pass. No browser executed the actual innerHTML swaps this session
  (reasoned against the vendored sse.js source: default swap spec is
  innerHTML, `hx-trigger="sse:…"` is supported by the extension's own
  listener path).~~ — done: the stack browser E2E ran green 2026-09-19 (06:42 report §a.14) after the accept/reject fix.
- ~~**Island JS behaviors** (`connectLiveUpdates` → `htmx.process`,
  logout reload): CSP-safe and simple, but reasoning-verified only.~~ — done: exercised by the green stack E2E (registration/reconnect flows).

## c) NOT STARTED ❌

Deliberately routed to TODO_LIST, untouched this session: German
translations for tabs; login rate limiting; session persistence; SMS
delivery-receipt webhook; NixOS module (blocked on g1); upstream
switchover in nix-international-telephony; message pagination; vCard
import/export; history search; manual theme toggle; keyboard/media
keys; `countUnread` caching; sip.js 0.22 evaluation; fax page-count
parsing; retention/cleanup; richer /healthz.

## d) TOTALLY FUCKED UP! 💥

Nothing shipped is broken (every gate green at close). The honest
mishap list:

1. **Placeholder junk in a test file:** my first draft of
   `TestFaxStatusWebhookUpdatesJob` contained `_ = statusPayload`-style
   filler scaffolding — literally garbage code briefly in the file.
   Caught on read-back and fully rewritten. Drafting in the editor
   instead of thinking first.
2. **Three smoke failures that were my fault:** I asserted the
   voicemail trigger and transcript swap region on `/`, which renders
   the default tab — I debugged a correct app twice. Then a partial
   multiedit ("1 of 2 applied") left stale lines I only caught via
   `rg`. Lesson re-earned: verify file state after every partial edit;
   derive smoke expectations from the routing table before writing
   assertions.
3. **"34 contract ids" was wrong:** I trusted the previous session's
   summary instead of counting. VERIFY counted: **35**. Fixed in
   FEATURES + AGENTS. (Compute counts from the repo, always.)
4. **Over-clever first design:** the initial notifier refactor used a
   generic `renderFragment[P]` with a type switch on props — discarded
   for the simple three-read version after LSP failed. One wasted
   design cycle; "simple first" is cheaper.
5. **Product gap found by smoke, not by review:** the missing-data-dir
   crash should have been caught reading `main.go` during research. It
   took a failed smoke run to see it.

## e) WHAT WE SHOULD IMPROVE! 🛠️

1. ~~Nav badges don't live-update (unread messages, new voicemail):
   they render with the shell only. SSE events never touch them. New
   finding this session — now documented, needs a decision (badge swap
   target vs badge-refresh endpoint).~~ → PARKED by verdict (decided — `docs/reviews/archived/2026-09-18_oob-badge-spike-verdict.md`; carried by ROADMAP § cqrs-htmx adoption long tail)
2. ~~Live transcripts don't mark threads read:~~ → done 2026-09-19 — explicit read endpoint marks the open thread read after an SSE swap (TestNavPartialAndLiveMarkRead, internal/server/messages_test.go:100)
3. ~~`connectLiveUpdates` assumes `window.htmx` exists~~ → done — fixed: the call is guarded, `if (window.htmx) window.htmx.process(root)` (internal/web/assets/island/app/session.js:131)
4. `/events` endpoint lacks a Go test — partially closed (stream-shape + rate-limit tests exist: `sse_test.go`, `ratelimit_test.go`); dedicated anonymous-401/heartbeat tests → ROADMAP
5. ~~The smoke suite is ephemeral (`/tmp/webphone-smoke.py`)~~ → done 2026-09-19 — recreated in-repo as `scripts/webphone-smoke.py` (added in d125ceb8); still tracked today
6. No browser-level test of tab SSE behavior anywhere → ROADMAP (browser-level gates)
7. ~~Voicemail nudge fires on every successful island poll~~ → resolved — routed to ROADMAP § Harvested raw ideas (2026-09-19 docs-health sweep) "Voicemail nudge content-hash guard"
8. ~~README `nix run github:LarsArtmann/webphone` is shape-verified
   (mainProgram set) but was never executed (no network fetch).~~ **Won't implement —** local `nix build .#webphone` + `nix flake check` cover the derivation; a registry fetch adds nothing.
9. vulnix noise (upstream churn) — observation; runtime-closure method now in AGENTS.md.
10. Trusting summaries over repos — standing risk; VERIFY-style counting applied in every later sweep.

## f) Up to 50 things to get done next (impact-sorted)

1. ~~Deployment decision + NixOS module (or stack-side guide) — blocked on g1.~~ done (18:50 #5)
2. ~~Upstream switchover in nix-international-telephony (input swap, WSS proxy, config migration, browser E2E re-run).~~ done (E2E green after `00f13fe`; stack consumes the v2.0.0 tag — ROADMAP)
3. Client-side mark-read on live transcript swap (`htmx:sseMessage`). → TODO_LIST
4. Nav badge live updates (unread + new voicemail). → PARKED (OOB verdict)
5. ~~German translations for the server-rendered tabs.~~ done (18:50 #14)
6. ~~Login rate limiting on `/api/session` (and hooks beyond the secret).~~ done (18:50 #4; now `httputil.KeyedRateLimiter`)
7. ~~SMS delivery-receipt webhook (`provider_ref` column already exists).~~ done (16:34 session)
8. `/events` Go tests: anonymous 401, heartbeat, cross-extension isolation. → ROADMAP (stream-shape + rate-limit tests exist)
9. ~~Promote the 14-check smoke suite into the repo (script or Go integration test).~~ → done 2026-09-19 — promoted into the repo as `scripts/webphone-smoke.py` (added d125ceb8), grown well past 14 checks since
10. ~~Session persistence decision (SQLite sessions vs documented in-memory + security note).~~ decided: in-memory by design (FEATURES WORTH_CONSIDERING)
11. Browser E2E for tab SSE behavior (chromium in CI). → ROADMAP (browser-level gates)
12. Harden `connectLiveUpdates` (retry until `htmx` is present). → ROADMAP
13. Voicemail nudge content-hash guard (skip no-op re-fetches). → ROADMAP
14. ~~Message pagination/virtualization beyond the 200 window.~~ done (18:50 #13)
15. ~~vCard contact import/export.~~ done (18:50 #12)
16. ~~History search/filter.~~ done (18:50 #10)
17. ~~Manual theme toggle (override `prefers-color-scheme`).~~ done (18:50 #9)
18. ~~Keyboard shortcuts (answer/hangup/mute/hold) + media keys.~~ done (18:50 #11)
19. ~~Cache `countUnread` (scans all threads per shell render).~~ done (18:50 #6)
20. ~~sip.js 0.22 evaluation (bundle-contract strings must survive).~~ done (docs/reviews/archived/2026-09-18_sip-js-0.22-evaluation.md — stay on 0.21.2)
21. ~~Fax page-count parsing from provider payloads.~~ done (18:50 #7)
22. Retention/cleanup job (blobs + old messages/faxes). — FEATURES WORTH_CONSIDERING
23. ~~Richer `/healthz` (store ping, gateway mode) for load balancers.~~ done (store side: `cqrshtmx.ReadinessHandler`; gateway-mode exposure → ROADMAP)
24. Voicemail transcript surfacing (if the PBX API ever provides it). — FEATURES WORTH_CONSIDERING
25. ~~Tag the v2.0.0 release (CHANGELOG entry exists; see g3).~~ done — tag v2.0.0 (commit `44db922`)
26. Short-lived TURN REST credentials rendered into `/config.js` (now trivial server-side; v1 design anticipated it). → ROADMAP
27. ~~Idempotency keys on `/hooks/message` (dedupe provider retries).~~ done at `232795e` (`hooksIdem`, replay → 202)
28. Attachment MIME sniffing server-side (don't trust declared type). → ROADMAP
29. ~~Structured request logging (slog middleware) for operators.~~ done at `fa3bafd` (`cqrshtmx.RequestLoggingSlog`)
    ~~30. Metrics endpoint (or JSON mode on /healthz). → ROADMAP~~ → done 2026-09-23 — `/metrics` shipped (plan T26a): CHANGELOG v2.6.0 entry, ROADMAP "metrics endpoint (SHIPPED — `/metrics`, T26a)", FEATURES row FULLY_FUNCTIONAL; code at `internal/server/platform/metrics.go`
30. ~~Shared i18n dictionary guard between island and tabs (prevent two drifting dictionaries).~~ done (18:50 #14: dictionary-sync test)
31. Accessibility pass on tabs (focus order after HTMX swap, aria-live on SSE regions). → ROADMAP
32. Draft persistence for composers (localStorage) — complements swap-safety. → ROADMAP
33. Image attachment thumbnails inline in bubbles (link-only today). → ROADMAP
34. Fax cover-page templating. → ROADMAP **→ ROADMAP § Composer/UX raw ideas — fax cover pages**
35. SQLite backup/restore runbook (`.backup` procedure documented or exposed). → ROADMAP
36. Per-extension data export (messages + faxes dump). → ROADMAP
37. Multiple-tab glare warning (two tabs registering one extension). → ROADMAP
38. ~~SSE connection-loss banner (the ext already retries with backoff).~~ done at `91d018c` (`#wp-sse-live` liveness pill)
39. Webhook payload versioning header (`X-Webphone-Event-Version`). → ROADMAP
40. Timezone-aware timestamp rendering (server-local today). → ROADMAP
41. Server-side PDF page counting when the provider omits pages. → ROADMAP
42. ~~Bridge the SSE voicemail nudge to the island's own badge refresh (one event, two consumers).~~ done (16:21 report: nudge wired into deletes + island polls)
43. CSP nonce mode option for stricter deployments. → ROADMAP
44. ~~Rate-limit response headers on hooks (transparency for providers).~~ done (computed `Retry-After`, `httputil.KeyedRateLimiter`)
45. ~~Dependabot/buildflow update cadence as new deps land over time.~~ done (dependabot config generated during the rebuild; buildflow owns updates)
46. ~~`docs/status` pruning policy (archive cadence for old reports).~~ done (2026-09-19 docs-health sweep: fully-resolved reports annotated inline and moved to `docs/status/archived/`)
47. CONTRIBUTING: document the dev smoke loop once (9) lands. — pending the smoke-suite row in TODO_LIST
48. Consider the `besteffort` helper if the 29 `//nolint:erraudit` sites ever feel noisy (deliberately untouched). — deliberate skip, unchanged
49. Reusable pattern doc: "HTMX tabs + island + session shell" (third LarsArtmann app with this shape). → ROADMAP

## g) Questions I cannot figure out myself

1. ~~**Deployment ownership:** should THIS repo ship the NixOS module
   (systemd + nginx vhost + WSS `/sip` proxy), or does
   nix-international-telephony keep owning TLS/proxying and merely
   reverse-proxies to the binary (my documented assumption in README +
   AGENTS)? This decides the shape of (f) 1–2.~~ Resolved: module shipped (18:50 #5); switchover DONE (ROADMAP).
2. **New-conversation UX:** after sending the FIRST message to a
   number (from the list composer), should the app open that thread
   view instead of returning to the list? (Carried from the 15:25
   report; replies already keep the thread open.) → ROADMAP open questions.
3. ~~**Release timing:** cut and tag **v2.0.0** now (CHANGELOG is ready),
   or only after the upstream switchover + browser E2E is green in
   nix-international-telephony?~~ Resolved: v2.0.0 cut AFTER the switchover E2E went green — tag v2.0.0 (commit `44db922`) (07:43 report).

---

**Bottom line:** the product's named gaps (SSE liveness, proxy
hardening, missing tests, stale docs) are closed and every gate is
green — build, vet, tests, nix (both systems), buildflow full, and a
14-check live smoke. What remains is a decision (deployment/release), a
switchover in the consuming repo, and the honest backlog above.

**WAITING FOR INSTRUCTIONS.**
