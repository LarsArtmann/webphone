# Status: TODO sweep completion, browser-E2E bug hunt, and the version cut — 2026-09-19 06:42

> ARCHIVED 2026-09-19 (retro-banner 2026-12-04, docs-health v11 sweep): closed history — every gate finding
> carries an inline verdict (the v2.1.0 cut resolved as the v2.0.0 tag; E2E re-runs done; island-lint and
> runtime-closure vulnix shipped). <N> item(s) still carry no verdict (pre-canon archive; NOT open work —
> re-open only with new evidence). Per-item verdicts inline.

Scope of this report: the overnight run in `webphone` (continuing the
2026-09-18 TODO_LIST sweep through its final items), the upstream browser
E2E failure hunt and fix in both `webphone` and
`nix-international-telephony`, and the (interrupted) v2.1.0 version cut.
Parallel-session activity observed in the same repo is noted where it
changed the ground under this session.

Baseline when this run started: 16 of 23 TODO items already done and
verified; all local gates green; the upstream switchover wired by a
parallel session; browser E2E never run against v2.

---

## a) FULLY DONE

1. **go.mod hygiene verified** — `golang.org/x/time` already direct at
   go.mod:18; the gopls "should be direct" warning was stale. No change
   needed; verified by build.
2. **`.buildflow.yml` policy completion** — added documented
   `cqrs-lint` skip (all 3 findings contradict repo design: rejected
   setup bundle, transitive root-library-only imports, cqrs-htmx-owned
   version pins) and `nix-hash-fix` skip (buildflow itself warns it can
   never write the hash here; 10/10 chronic failures).
   `buildflow verify-config` passes.
3. **`-coverpkg` TODO resolved as upstream-blocked** — BuildFlow's
   canonical `.buildflow.yml` key list has no per-step-args mechanism;
   a repo-local coverage script would duplicate an orchestrated step.
   Routed to ROADMAP.md as a BuildFlow feature idea.
4. **Docs overhaul** — TODO_LIST pruned to open work only; FEATURES.md
   upserted (fax page parsing, transcript pagination, history filter,
   vCard, login rate limiting, keyboard shortcuts, NixOS module, arch
   tests, i18n → FULLY_FUNCTIONAL; session persistence →
   WORTH_CONSIDERING); CHANGELOG Unreleased extended (i18n, NixOS
   module, rate limiting, vCard, pagination, history filter,
   shortcuts, theme toggle, fax pages, arch tests, test coverage,
   unread cache, pbx query fix); README gained the NixOS module
   section, vCard in the capability table, i18n/deployment rows
   updated; AGENTS.md records the deployment decision, arch-test
   enforcement, `wp-lang`/SSE-language contract, pbx JoinPath gotcha,
   i18n dictionary rule, vulnix build-vs-runtime closure scope, and
   the extended skip list; ROADMAP.md created.
5. **server_test.go split by concern + twin dedupe** — split into
   session_test.go, messages_test.go, fax_test.go, sse_test.go,
   proxy_test.go; the three webhook tests joined webhooks_test.go;
   the duplicated 14-line sign-in/subscribe blocks (jscpd finding)
   collapsed into the existing `signIn` helper plus a new
   `subscribeEvents` helper (t.Cleanup-based). Full suite green after.
6. **sip.js "0.22" evaluation** — verified via npm registry + GitHub
   tags: **no 0.22 exists**; npm latest is 0.21.2 (2022-10-27); an
   unreleased 0.21.3 tag adds a 7-line SimpleUser option irrelevant to
   the island (raw UserAgent). Verdict: stay on 0.21.2; the reconnect
   watchdog remains load-bearing. Report:
   `docs/reviews/2026-09-18_sip-js-0.22-evaluation.md`. TODO row
   deleted; FEATURES row → WORTH_CONSIDERING.
7. **Nixpkgs channel bump** — flake.lock nixpkgs → 2026-09-17
   (e554fab); `nix build .#webphone` rebuilt clean on the new channel.
8. **Honest CVE scoping** — vulnix over the whole build closure (20
   derivations, mostly bootstrap toolchains that never deploy) vs the
   **runtime closure** (`nix-store -qR`, 8 derivations): only
   glibc-2.42-84 carries advisories, headlined by CVE-2026-5450 (9.8),
   still unfixed in the freshest nixos-unstable. TODO re-scoped to
   "track until nixpkgs fixes it". AGENTS.md documents the
   build-vs-runtime scan distinction.
9. **treefmt-check unblocked** — the flake's prettier glob swept the 3
   historical docs HTML snapshots (one unparseable); removed `*.html`
   from prettier's includes (no app HTML exists; historical snapshots
   are immutable by docs-health policy). treefmt-check builds again.
10. **NixOS module eval check fixed** — the `webphone-module` flake
    check failed on missing `services.nginx`/`systemd`/`users` options
    in the minimal evalModules; added grouped stub options (statix-
    clean form). Check builds; also silenced the remaining erraudit
    warnings in the vCard import with reasoned `nolint` comments (on the
    `if err != nil` line — placement matters).
11. **All quality gates green at the sweep's end** — full
    `BUILDFLOW_NO_RESULT_CACHE=1 buildflow` passed (exit 0);
    `nix flake check` all checks passed; aarch64 cross-build ok; live
    loopback smoke (healthz 200, page renders DOM contract + theme
    toggle, config.js serves) ok.
12. **Upstream browser E2E run + root-cause hunt** — first-ever v2-era
    run failed (stall before CALL-ESTABLISHED). Diagnosis chain:
    FS siptrace showed the callee sent 100 Trying + 180 Ringing but no
    200 OK, then NO_ANSWER at exactly 60s; per-browser diagnostics
    (added to the stack's E2E on the stall path) showed the callee
    logged the click but `answerIncoming` never executed.
13. **ROOT CAUSE + FIX** — `internal/web/assets/island/app/main.js`
    imported `{ placeCall, renderCalls, sendDtmf, teardownAll }` from
    calls.js but **not** `answerIncoming`/`rejectIncoming`; every
    on-screen Accept/Reject click died with a silent ReferenceError
    (keyboard shortcuts worked because shortcuts.js imports them).
    Fixed, committed as `00f13fe` ("fix: wire accept/reject button
    handlers to the island's answer functions").
14. **Browser E2E fully green after the fix** —
    `.#telephony-browser` (two headless chromiums through nginx
    wss:// → FreeSWITCH): registration, wrong-password UX, reconnect
    watchdog, real 1000→1001 WebRTC call with media proof, and
    transfer all pass (exit 0).
15. **Stack-side server test green** — `telephony-webphone` NixOS VM
    test passes against the new stack wiring (isolates FS/nginx/
    service wiring from browser JS).
16. **Push happened** — the auto-commit daemon published `main`
    (28+ commits incl. the fix; `00f13fe` verified as ancestor of
    origin/main).
17. **Docs for the fix** — CHANGELOG Unreleased/Fixed gained the
    accept/reject entry; TODO_LIST/ROADMAP updated for the switchover
    outcome.

## b) PARTIALLY DONE

1. ~~**v2.1.0 version cut — made, then overwritten.**~~ resolved differently: the Unreleased content was folded into `## [2.0.0] - 2026-09-19` and tagged (no separate 2.1.0) — `186c878`, tag `v2.0.0` (07:43 report §a.5/§a.9)
2. ~~**Stack lock bump** — the telephony stack's `webphone` input was
   last seen pinned to `276c596` (pre-fix).~~ done (bumped to the v2.0.0 tag commit `44db9225`; stack commit `fc6bc81`, 07:43 §a.10)
3. ~~**TODO_LIST row drift** — my "push the fix + bump the lock" row is
   half-obsolete (push done by the daemon); needs re-scoping to just
   the lock bump.~~ done at `ee72831` (TODO_LIST refreshed 8 → 1 rows)
4. ~~**Stack E2E diagnostics instrumentation** (TEMP-DIAG block, commit `b96d4c2` there). — owner call~~ duplicate — §g 2 carries the verdict (routed to ROADMAP § Open questions)
5. ~~**glibc CVE-2026-5450** — everything doable locally is done
   (channel bump, rebuild, honest scoping); the actual fix is
   upstream-blocked. Stays as a tracking row.~~ resolved beyond that: the "still unfixed" premise was an NVD range-match false positive — nixpkgs patched it 2026-05; AGENTS.md corrected at `7ba25cc` (07:43 §a.3)
6. ~~**This status report itself** — Markdown, not the skill's canonical
   HTML dashboard, on your explicit instruction (override flagged per
   the status-report skill).~~ Won't implement — Markdown per your explicit instruction; the archived report stays as filed (.md is the standing status-report form)

## c) NOT STARTED

1. ~~Tags `v2.0.0` and `v2.1.0` (only `v0.1.0` exists) — and therefore
   the lychee 404s on the CHANGELOG release/compare links persist.~~ done at `d9d6d03` (v2.0.0; 2.1.0 never existed — folded into 2.0.0); lychee 6/6 OK post-push (07:43 §a.9)
2. ~~Post-cut verification: lychee green, compare links resolving.~~ done (07:43 §a.9)
3. ~~**Browser E2E re-run after tonight's post-green island changes** — still open~~ → done 2026-09-19 — stack browser E2E re-run green after the island changes (plan P7 struck done, 19-37 plan :117)
4. ~~The 5 new cqrs-htmx Pareto-plan TODO rows (parallel session's
   scope: SSE Broadcaster collapse, webhook hardening, hub limiter/
   reaper follow-ups).~~ done (executed by the 00:05 session, P0–P7)
5. ~~sip.js bump — deliberately parked by the evaluation (re-trigger
   conditions documented).~~ Won't implement — stay on sip.js 0.21.2: no 0.22 exists, upstream dormant; re-trigger conditions in ROADMAP § Open ideas sip.js bullet
6. ~~`-coverpkg` union coverage — parked upstream (BuildFlow feature).~~ **Won't implement —** upstream-blocked → ROADMAP

## d) TOTALLY FUCKED UP

Nothing in the product: at report time the build passes, all 10 test
packages pass, and the last full browser E2E is green. Process damage,
honestly:

1. **Concurrent-edit collision on CHANGELOG.md** — I built the v2.1.0
   cut on a file I had read 8 minutes earlier while another session
   was actively editing; my rename was silently overwritten. Cost: the
   cut has to be redone. Lesson (now obvious in hindsight): re-stat the
   file immediately before every edit in a multi-session repo, and do
   version cuts as one atomic edit→commit→tag→push motion.
2. **Wasted control experiment** — the "old webphone under new stack
   wiring" bisect control confounded two variables (old binary's
   config-shape drift vs new vhost), producing an earlier, unrelated
   failure. The per-browser island-state dump was the probe that
   actually cracked it; should have gone there first.
3. **Blocked 26 minutes on a stale `.git/index.lock`** (no git process
   alive) before removing it — recognized it as stale too late.
4. **The question tool failed 4 consecutive times** ("single_choice
   requires at least 2 choices", choices array arrived empty) — burned
   round trips before switching to plain-text questions.
5. **LSP phantom diagnostics cost repeated re-verification** — "bytes
   imported and not used" / "x/time should be direct" / unused-type
   warnings that contradicted green builds; per AGENTS.md the CLI run
   wins, but each false alarm still cost a verification cycle.

## e) WHAT WE SHOULD IMPROVE

1. ~~**Multi-session concurrency protocol**: re-read (or re-stat) every
   file immediately before editing; never trust an earlier read in a
   repo another session is actively committing to.~~ resolved — standing rule: docs/lessons.md:1428 (a concurrent session's in-flight files are read, never edited)
2. ~~**Version cuts as an atomic motion**: CHANGELOG edit, commit, tag,
   push, and the consuming lock bump in one uninterrupted sequence —
   never left half-applied across a report or pause.~~ resolved — standing rule: docs/release-runbook.md steps 1-9 + the exclusive release window (:172) codify the atomic cut
3. ~~**Make the browser E2E a pre-publish gate, not on-demand**: the
   accept/reject wiring bug shipped through heuristic commits and was
   only caught because tonight's mandate forced an E2E run. A GitHub
   Action (KVM runner) or a daemon hook that runs `.#telephony-browser`
   before webphone pushes would close the class.~~ → done 2026-09-22 — standing release gate: docs/release-runbook.md step 7 (THE island regression gate) + the relock re-run rule
4. ~~**Island import/export cross-check**: a tiny lint (node script or
   ESLint no-undef on module scope) that catches referenced-but-
   unimported identifiers — `node --check` is syntax-only and missed
   it; the Go DOM contract cannot see JS wiring.~~ → done 2026-09-29 — shipped as the island-lint oxlint no-undef gate (nix/checks.nix:181)
5. ~~**Keep the answer-phase diagnostics** in the stack E2E (with owner
   sign-off) — they turned a 180-second opaque stall into a
   one-look diagnosis.~~ → resolved — routed to ROADMAP § Open questions (owner calls): keep or revert the TEMP-DIAG dump
6. ~~**vulnix should scan the runtime closure by default** in gates;
   build-closure noise (bootstrap gcc/binutils/Go) trains people to
   ignore the scanner.~~ → done 2026-09-29 — nix run .#vulnix over the RUNTIME closure gates release.sh (scripts/release.sh:271; AGENTS.md:62)
7. **TODO_LIST needs a concierge**: with two sessions executing in one
   repo, rows went stale within hours (my push row was half-obsolete
   before I finished the run). A quick TODO_LIST re-triage at the end
   of every session.
8. ~~**LSP distrust discipline worked but cost time** — codify: when LSP
   contradicts a green CLI run, file it as noise immediately and move
   on (already an AGENTS.md rule; follow it faster).~~ decided — the CLI gate is the ONLY authority; editor language servers report phantom errors (AGENTS.md island TYPE gate)

## f) NEXT — up to 50 things (brainstorm; most are ROADMAP fuel, top ~10 are TODO_LIST material)

1. ~~Redo the v2.1.0 cut atomically (CHANGELOG rename + links, commit,
   tag v2.1.0 at HEAD, push).~~ done differently — folded into v2.0.0 (`186c878`, tag `v2.0.0`)
2. ~~Create tag `v2.0.0` at `b390c7a` (the v2-rebuild + sweep state) so
   both lychee 404s resolve.~~ done at `d9d6d03` (tagged the release commit instead)
3. ~~`nix flake update webphone` in the telephony stack onto the
   post-fix rev; commit; verify the stack's pins.~~ done (`fc6bc81`, pinned to `44db9225`)
4. ~~Re-run `.#telephony-browser` against the bumped pin (airtight chain:
   published tag → stack lock → E2E green).~~ → done 2026-09-19 — stack browser E2E green on the bumped pin (plan T10 struck done, 11-51 plan :73)
5. ~~Re-run `.#telephony-browser` again after tonight's island
   429/throttle commits (`718cbe7`) — island JS changed post-green.~~ → done 2026-09-19 — stack browser E2E re-run green after the island 429/throttle commits (plan P7 struck done, 19-37 plan :117)
6. ~~CI: wire the browser E2E (or at least an island import-lint smoke)
   into webphone's pre-push/publish path.~~ → done 2026-09-22 — standing release gate: docs/release-runbook.md step 7 (browser E2E) + the relock re-run rule (:102)
7. ~~Island identifier lint: no-undef cross-check over
   `internal/web/assets/island/app/*.js` (would have caught the bug).~~ → done 2026-09-29 — oxlint no-undef gate shipped as the island-lint check (nix/checks.nix:185), gated in scripts/release.sh:341
8. ~~Go test that greps the island for referenced-but-unimported
   bindings? (cheap stopgap for 7 if no JS toolchain lands).~~ superseded by the island-lint oxlint no-undef gate (nix/checks.nix:181, landed 2026-09-29) — the Go-test stopgap never needed to land
9. ~~Confirm the telephony stack lock rev post-bump and note it in the
   stack's TODO/report (avoid another silent drift).~~ done (07:43 §a.10: `44db9225` verified)
10. ~~Prune TODO_LIST: my push row → "lock bump" only; keep tag row
    until tags exist.~~ done at `ee72831`
11. ~~lychee re-run after tags — expect 0 404s.~~ done (6/6 OK, 07:43 §a.9)
12. ~~HARVEST this report into TODO_LIST/ROADMAP per docs-health (the
    (f) list below the top ~10 is ROADMAP fuel).~~ done (2026-09-19 sweep)
13. ~~Annotate yesterday's status reports that this run superseded
    (`2026-09-18_18-50_todo-list-sweep-status.md` §f items now done).~~ done (2026-09-19 sweep — this file's siblings annotated inline)
14. ~~Stack: decide keep-vs-revert of the TEMP-DIAG E2E block (owner).~~ duplicate — §g 2 carries the verdict
15. ~~Stack: `tests/webphone.nix` (server VM test) after the lock bump.~~ → done 2026-09-19 — telephony-webphone NixOS VM test green on the new stack wiring (this report §a.15); re-proven at the v2.15.0 relock 2026-11-21
16. ~~BuildFlow upstream feature request: per-step test args
    (`-coverpkg`), fleet-wide value (ROADMAP documents it).~~ → resolved — routed to ROADMAP § Open ideas (union test coverage bullet, blocked on a BuildFlow per-step-args feature)
17. ~~vulnix gate scoped to the runtime closure (script or BuildFlow
    step) so advisories that matter are visible.~~ → done 2026-09-29 — runtime-closure scoping shipped: nix run .#vulnix in scripts/release.sh:271; verdict logic = webphone-vulnix-triage (AGENTS.md:62)
18. ~~Track glibc CVE-2026-5450 until nixpkgs fixes it (existing row).~~ done — closed as NVD false positive (`7ba25cc`; nixpkgs patched 2026-05)
19. ~~glibc fix lands → bump + rebuild + re-scan + close the row.~~ done at `7ba25cc` (moot — already patched in the locked tree)
20. ~~sip.js: only on reconnect-hang fix/security/need (evaluation
    report's re-trigger conditions).~~ Won't implement — stay on 0.21.2: no 0.22 exists, upstream dormant; revisit only on reconnect-hang fix/security/need (ROADMAP § Open ideas sip.js bullet)
21. ~~Session persistence decision (FEATURES WORTH_CONSIDERING) — owner
    product call, security tradeoff documented.~~ decided: in-memory by design (FEATURES WORTH_CONSIDERING)
22. ~~Retention/cleanup job for blobs (FEATURES WORTH_CONSIDERING).~~ → done — ROADMAP:110 records it SHIPPED (retention_days, T25); FEATURES.md:211 FULLY_FUNCTIONAL
23. ~~Richer /healthz (store, gateway mode) for LBs.~~ → done — FEATURES.md:200: honest /healthz readiness FULLY_FUNCTIONAL (cqrshtmx.ReadinessHandler named legs); gateway-mode exposure never resurfaced
24. ~~Video calls (sip.js supports; UI surface needed).~~ → resolved — routed to ROADMAP § Open ideas (video calls bullet) + the FEATURES WORTH_CONSIDERING row
25. ~~PWA/offline shell under strict CSP.~~ → done — ROADMAP:113: manifest-LITE SHIPPED 2026-10-23; the offline shell ruled impossible (2026-09-22 PWA spike verdict)
26. ~~cqrs-htmx Pareto plan: SSE Broadcaster collapse row (parallel
    session's, appears in progress — `aacae89` did part).~~ done at `aacae89`
27. ~~cqrs-htmx plan: webhook hardening row.~~ done at `232795e`, `f35dbf3` (idempotency + fuzz)
28. ~~cqrs-htmx plan: hub limiter/reaper follow-ups (429/throttle landed
    tonight; E2E re-run missing — see 5).~~ done (limiter `d60c166`/`238af70`; E2E re-run → TODO_LIST)
29. ~~Docs: record the browser-E2E invocation recipe
    (`nix build -L .#telephony-browser`, override-input pattern for
    pre-publish testing) in webphone AGENTS.md.~~ → done 2026-09-22 — recipe recorded in docs/release-runbook.md step 7 (nix build -L .#telephony-browser, :68) plus the relock re-run rule (:102)
30. ~~Docs: record the bisect wrapper-flake trick (module-from-HEAD +
    package-from-rev) — it unblocked rev-level isolation.~~ → resolved — routed to ROADMAP § Harvested raw ideas (2026-09-19 docs-health sweep): wrapper-flake bisect trick write-up
31. ~~AGENTS.md: note that history is occasionally rewritten by the
    daemon (remote 404s on local revs; local refs may differ from
    pushed hashes) — affects anyone pinning revs.~~ done differently (AGENTS.md 2026-09-19: daemon commits AND pushes; verify via `git ls-remote`)
32. ~~Consider tagging discipline: annotated tags + release notes per
    version (the CHANGELOG entries already carry the material).~~ done (v2.0.0 was an annotated tag; release notes → ROADMAP open questions)
33. ~~Metrics: island keyboard-vs-button answer usage is unobservable —
    optional telemetry is out of scope under strict CSP; skip unless
    product demands (noted to prevent re-proposal).~~ NOT-DO — optional telemetry out of scope under strict CSP; skip recorded here to prevent re-proposal
34. ~~Fax: surface page count in the fax tab rows (parsing exists; UI
    may already show it — verify, then close or file).~~ → done — verified: fax tab rows already render page count (internal/web/views/fax_templ.go:372 " · N pages"; internal/fax/service.go:254)
35. History: date-range filter beyond `?q=`/`?dir=` (UI capacity
    exists server-side). → ROADMAP (raw ideas)
36. Messages: unread badge TTL cache metrics (hit/miss) for tuning. → ROADMAP
37. ~~Contacts: vCard export of shared directory (currently personal
    only) — product decision.~~ → resolved — routed to ROADMAP § Raw ideas (2026-10-01 harvest) M23: contacts depth incl. single-vCard export belongs to Ledger's ROADMAP, not this app
38. ~~NixOS module: add tests option / backup hooks (owner ops call).~~ → done — backup hooks shipped as module backup.* options (AGENTS.md:17; ROADMAP:133 SHIPPED T18a); the drill rides flake-check VM tests (2026-11-11)
39. NixOS module: document lmtp/webhook secret rotation runbook. → TODO_LIST (release runbook row covers the webhook secret note)
40. ~~README: deployment matrix (module vs reverse-proxy) already exists
    — add a concrete `imports` snippet for the stack's actual wiring.~~ done (README NixOS module section carries the `imports` + `services.webphone` snippet)
41. ~~Accessibility pass on the island (focus order in incoming-call
    panel; shortcuts cheat-sheet visible in UI, not just log).~~ → resolved — routed to ROADMAP § Harvested raw ideas (2026-09-19 docs-health sweep), Calls/UX a11y pass
42. ~~i18n: island dictionary and views dictionary key-sync test
    exists — extend to cover dynamic templates (missedCall etc.).~~ → done 2026-09-18 — dynamic-template key-sync shipped: referenced-keys guard internal/web/views/i18n_test.go (T27d) + island en/de sync test; ROADMAP:643 SHIPPED
43. ~~SSE: reconnect backoff tuning after tonight's Broadcaster
    collapse (verify heartbeat behavior under load).~~ → resolved — routed to ROADMAP § Harvested raw ideas (2026-09-19 docs-health sweep), Testing long tail (SSE wire-edge tests)
44. ~~Rate limiting: expose 429 Retry-After to the island UI (server
    sends 429s now; island shows generic failure).~~ done (`d60c166`: island surfaces Retry-After)
45. ~~Load test: two-browser E2E under CPU-constrained VM (TCG).~~ → resolved — routed to ROADMAP § Harvested raw ideas (2026-09-19 docs-health sweep): browser-level gates (two-browser TCG)
46. ~~Backup/restore drill: SQLite + blob store round trip.~~ → done — ROADMAP:634 marks the runbook + drill SHIPPED; webphone-backup-drill VM test green 2026-11-11 (TODO_LIST)
47. ~~Dependency sweep: templ-components / cqrs-htmx minor bumps through
    the buildflow update flow.~~ resolved — standing rule: AGENTS.md bump-preflight row (per-bump pre-read); the fleet-libs currency audit owns sweep cadence
48. ~~Docs-health sweep of `docs/planning/2026-09-18_21-45_*` (parallel
    session's plan) against tonight's actual outcomes.~~ done at `44db922` (plan annotated inline, 60/62 rows)
49. ~~Archive/annotate superseded 2026-09-18 status reports (docs-health
    ANNOTATE mode, inline markers).~~ done (2026-09-19 sweep — inline annotations + `docs/status/archived/`)
50. ~~Retrospective item: agree a hand-off convention between concurrent
    sessions (one-line "I'm editing X" note in a shared scratch file)
    to prevent the next CHANGELOG collision.~~ → done — convention codified: docs/lessons.md:1428 (in-flight files read, never edited, 2026-12-01); docs/release-runbook.md:172 (release window is exclusive)

## g) QUESTIONS I CANNOT FIGURE OUT MYSELF

1. ~~**Tag naming**: should `v2.0.0` point at `b390c7a` ... or do you want a single `v2.0.0` at HEAD and no 2.1.0?~~ Resolved: single `v2.0.0` at the release commit `d9d6d03`; no 2.1.0.
2. ~~**The stack's E2E diagnostics block** (commit b96d4c2 in
   nix-international-telephony, TEMP-DIAG marked): keep it as a
   permanent stall-diagnostic, or revert it now that the bug is fixed?~~ → resolved — routed to ROADMAP § Open questions (owner calls): keep or revert the stack's TEMP-DIAG answer-phase dump (commit b96d4c2 there)
3. ~~**Post-green island changes** (`718cbe7` 429/throttle prettier
   reflow + adjacent commits): did the parallel session already
   re-run `.#telephony-browser` after those, or should that E2E re-run
   be the next action before the stack lock bump?~~ Answered 2026-09-19: NO re-run happened after those island changes (verified against the reports); the re-run is now the top TODO_LIST row. The stack lock bump itself completed (`fc6bc81`).
