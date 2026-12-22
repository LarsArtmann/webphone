# ROADMAP

Long-term direction and raw ideas not yet refined into actionable tasks.
Actionable work lives in TODO_LIST.md; shipped work in FEATURES.md.

## Event-sourcing doctrine (SUPERB, landed 2026-11-09)

The product runs on ONE journal world: every domain aggregate (threads,
faxes, dials, enroll, contacts, snippets, transcripts, call notes and
reviews, agent audit, push devices) is command/event-sourced through
go-cqrs-lite's system composition root into `system.db`; projections
rebuild the read views and retention trims the journal bytes. The
storage ladder is FROZEN (the death map and D-rulings live in
[docs/planning/2026-11-09_storage-ladder-retirement.md](docs/planning/2026-11-09_storage-ladder-retirement.md)):
sessions stay SQL (D2 — an ephemeral substrate with no domain
invariants), the legacy tables stay as read-only import sources until
the operator-gated DROP migration. New state grows as aggregates plus
declarative projections, never as new SQL tables; releases cut at
ship-visible boundaries (D4-amendment — a core swap ships its importer
and retention or not at all).

## Open ideas

- Observability depth (recorded 2026-11-13): the pieces now exist — /metrics
  aggregate families, the opt-in flight recorder (slow/5xx trace windows with
  a disk floor), the go-health dashboard (live check cards), per-surface
  criticality grading — but nothing joins them. Raw direction: a
  metrics→dashboard alert lane (threshold or anomaly on the existing
  families), snapshot-trigger annotations on the dashboard's check trend, and
  a trace-pivot view (which endpoints fed a slow snapshot). No demand event
  yet; revisit when the operator opens /health unprompted or a production
  incident needs the join.

- ~~Union test coverage (`-coverpkg` union attribution) in the buildflow test-coverage
  step~~ resolved (mechanical half) 2026-11-15: the installed step cannot carry
  `-coverpkg`, so the
  FIRST recorded union run was hand-run — 75.8% (TODO_LIST row struck; dated
  section in the 2026-09-20 baseline review). What remains is the
  upstream knob ask, drafted (owner files) at
  `docs/drafts/2026-11-15_buildflow-test-coverage-coverpkg.md` — per-package
  attribution still hides cross-package coverage (tests in `internal/server`
  exercising `internal/store` count as 0% for the store). Fleet-wide value →
  belongs upstream.
- Backoff-synced SSE-pill countdown title (recorded 2026-10-27, from the
  error-surface plan's T20): the pill says "reconnecting…" statically today; a
  real "retrying in Ns" needs the htmx SSE extension to expose its internal
  backoff timer (500ms→64s, reset on open) as event detail or a config mirror —
  an upstream ask (cqrs-htmx/htmx ext), not island-guessable without drift.
  Rides the same upstream conversation as the `[object Event]` log fix draft.
- sip.js: no 0.22 exists; upstream is dormant at 0.21.2 (an
  unreleased 0.21.3 tag adds only a SimpleUser option). Evaluation:
  `docs/reviews/archived/2026-09-18_sip-js-0.22-evaluation.md`. Revisit only on
  a reconnect-hang fix, a security advisory, or a needed capability —
  any future bump re-runs the upstream browser E2E. SDK sweep
  2026-09-19 (SUPERB integration plan): **JsSIP 3.13.8 is the named
  fallback** — actively maintained (npm 2026-05), swap triggers and
  the full research table live in
  `docs/planning/archived/2026-09-19_19-37_SUPERB-island-server-integration.md`;
  never swapped speculatively.
- Health-surface long shots (recorded 2026-09-19, options memo:
  `docs/architecture-understanding/2026-09-19_20-59_health-probes-fleet-options.md`):
  (a) stack-side go-health federation scraping webphone's `/livez`//`/startupz`
  for a fleet health view — zero webphone change; (b) a webphone UI health
  panel (the old `unsafe-eval` blocker is gone — the dashboard is nonce-only
  since the v0.13.3 bump, 2026-11-13, AGENTS § Health dashboard seam); the
  JSON probes stay the adopted surface until product demand asks for more).
  Owner calls.
- Server-side telephony inside webphone (Go SIP UA via sipgo,
  pion/webrtc media or B2BUA, FreeSWITCH ESL for originate): researched
  and rejected 2026-09-19 — the browser terminates the media either
  way, so server-side signaling only adds stateful hops to the hottest
  path, and the Go ESL client landscape is thin (top clients are
  Java/Python/Node). If server-initiated calls (click-to-call from
  other systems) ever become a product need, build at the stack/PBX
  layer — it already records calls and bridges webhooks. Research
  table: `docs/planning/archived/2026-09-19_19-37_SUPERB-island-server-integration.md`.
- ~~Stack-side switchover of nix-international-telephony onto this
  service~~ SHIPPED 2026-09-18 (stack imports `nixosModules.default`,
  nginx vhost proxies the service, browser E2E green after the
  accept/reject wiring fix). Fully resolved 2026-09-19 with the v2.1.0
  release: the stack input rides the v2.1.0 tag commit `d815004`
  (stack commit `2289e89`), and the stack's FULL `nix flake check` is
  green with that lock (browser E2E, webphone VM test included).
- ASR provider long shots (SUPERB spikes M23–M25, notes live-verified
  2026-10-08 in
  `docs/planning/2026-10-08_14-05_SUPERB-asr-decisions-and-spikes.md`):
  (a) streaming SSE transcription via Speaches WS instead of 4 s chunks
  — feasible server-side, but the island would need a duplex client
  channel; revisit when live-call latency actually hurts; (b) native
  Speaches NixOS packaging to replace the oci-container — blocked on
  upstream packaging maturity (Python deps: faster-whisper/CTRANSLATE2,
  no nix expressions upstream); (c) diarization (speaker labels via
  pyannote) — Speaches exposes no diarization endpoint on the
  OpenAI-compatible wire; revisit only if the provider grows it.
- Transcript confidence markers: REJECTED 2026-10-08 (M22) on provider
  evidence — Google V2 returns a 0.0 confidence sentinel documented as
  "not guaranteed accurate", Speaches/whisper verbose JSON carries no
  calibrated confidence; an uncalibrated badge would violate the island
  honesty contract. Revisit triggers: a provider ships CALIBRATED
  per-word confidence, or word-level timestamps become a product need.
- **scheduling/v4 adoption through DomainConfig.Timers** — adopt the module via DomainConfig.Timers for the dedup sweep and the retention timers (2026-12-02_05-37_leverage-libraries-to-the-max-opening.md)

## WORTH_CONSIDERING cluster (one-line specs, SUPERB plan P26 2026-09-19)

- Summarize UX polish (routed 2026-11-14 from the 2026-10-27 multicall
  report §f17/§f40): deep-link the settled "Draft in Messages" state
  into the drafts panel (today toast + nav nudge only); cap stacked
  ended cards on a busy day (oldest auto-dismiss past N — NOTE: the shipped
  E2E contract says ended cards are NEVER auto-dismissed, FEATURES § Browser
  E2E; any cap is a deliberate contract change needing owner eyes + an E2E
  re-pin, not a polish item);
  `duplicate:true` summarize answers could carry the original draft id
  (same report §f44 — the island could link it; the wire drops it today).
- Session persistence: RESOLVED — SQLite-backed store shipped (2.5.0:
  sessions survive restarts) plus sliding TTL (7d idle / 30d absolute);
  the spike verdict lives at
  `docs/planning/archived/2026-09-20_17-41_session-persistence-spike-verdict.md`.
- Retention/cleanup job: SHIPPED — `retention_days` (T25) deletes
  messages+attachments, faxes+documents and emptied threads on a daily
  sweep; sessions were already covered by the store's own expiry sweep.
- PWA: manifest-LITE SHIPPED 2026-10-23 — the owner demand signal
  landed with the native Linux + Android 16 app decision
  (`docs/planning/2026-10-23_16-13_native-app-platform-decision.md`):
  manifest + maskable icons + head link, NO service worker. The service
  worker stays a NOT-DO (stale cached island = a bug class invisible to
  every gate; offline is impossible for a phone:
  `docs/planning/archived/2026-09-22_17-05_pwa-spike-verdict.md`).
  Ring-while-closed: the P2 push seam SHIPPED 2026-10-23 (owner go on
  P1+P2: `internal/push` ntfy+FCM senders, `/api/push-devices`
  registry, `/hooks/ring` dialplan lane — zero config = off). The P1
  Android native-call shell lives in `~/projects/webphone-android`
  (v0.1 scaffold: SIP UA + WebRTC + Telecom/CallStyle + both push
  receivers, buildable; device-train testing is the open work). The
  stack's FS dialplan must POST `/hooks/ring` on inbound calls —
  consuming-stack work, tracked there.
- Video calls: SIP.js video negotiation + a `<video>` call card —
  FreeSWITCH side needs a video-capable profile; large surface, only
  on demand.
- Recording UI (see raw ideas below): product-intent decision first
  (consent/jurisdiction), then the panel.
- Backup snapshot retention: SHIPPED — `backup.retentionDays` (T18a)
  writes dated `snapshots/<date>/` history (hardlink basis) and prunes
  older than N days; VM-test-proven.
- Startup probe wiring: RESOLVED as a documented NOT-DO (T18c) — the
  unit deliberately stays `Type=simple`; `/startupz` is the readiness
  truth (README "Readiness vs systemd").
- nginx gzip for text assets: SHIPPED — `nginx.gzip.enable` module
  option (T27a).

## Standing watches (SUPERB plan P27 2026-09-19)

Drift gets caught by routine, not luck — each row names the trigger to
re-check. The dated home for recurring re-checks is
`docs/watches/2026-11-08_standing-watch-calendar.md`; rows it also carries
say so here.

- sip.js: revisit on a 0.22 release, a reconnect-hang fix, or a
  security advisory (evaluation: `docs/reviews/archived/2026-09-18_sip-js-0.22-evaluation.md`;
  owned by the watch calendar's sip.js row).
- Attended-transfer GO day (M19 re-open trigger, routed 2026-11-14 from
  docs/status/archived/2026-10-27_13-56_multicall-agent-ux-train-final-status.md
  §f5/§f50): a stack FS lab with Replaces dialplan handling plus an
  attended-REFER-with-Replaces VM scenario; the island consult-flow
  sketch waits in
  `docs/research/2026-10-27_attended-transfer-spike.md`. Until that day
  attended transfer stays NO-GO.
- ~~templ-components ThemeScript knob~~ SHIPPED 2026-09-22 — shipped upstream
  as `PageProps.NoThemeScript` (v1.19.2); this repo consumes it and
  dropped the CSP hash pin plus the app.css `!important` color-scheme
  rules.
- oxlint globals watchlist: any new browser global in the island needs
  an entry in `internal/web/assets/island/oxlint.json` (the gate fails
  closed on undeclared identifiers by design; the calendar's oxlint row owns
  the re-check).
- E2E wall-time budget: RE-BASELINED 2026-09-22 on the v2.5.0 release
  chain — two forced-rebuild runs measured 384s/373s (the suite carries
  the restart-resume, transfer and FS-outage drills; the old ~150s
  baseline predates them). Budget: 445s (max + ~15%); a run above it is
  a perf regression signal, not noise — watch TWO consecutive
  over-budget runs before investigating (the calendar's E2E budget row owns
  the re-check).
- CSP re-audit trigger: assets are same-origin by policy (CDN banned);
  if that stance ever changes, re-audit CSP against every moved
  script (idiomorph included) before shipping — 01:04 report §f/46.
- Architecture review #8 (archreview-status §f 37): run it after the F6
  ruling lands or at the next release; forward rule from review #7 —
  scalability drops to 3.5 if the server pin rides a third time with
  no carve.

## cqrs-htmx adoption long tail (plan P5-P7, 2026-09-18)

**go-cqrs-lite (`system` + `metaengine`) revisit trigger** (wontfix
closure 2026-09-30, evidence in `docs/status/archived/2026-09-30_12-58_*`
appendix): revisit ONLY when webphone grows event-sourced state or a
second Go binary. ADR-0123 (v5 unification) is Proposed upstream and
touches none of the 5 pinned v4 modules (root, identity-model, loginpage,
the passkey identity pair, webauthn) until cqrs-htmx itself
migrates — a watched upstream event, not a webphone task.

Source: `docs/planning/archived/2026-09-18_21-45_cqrs-htmx-adoption-pareto-execution-plan.md`
§Phases 5-7. Status 2026-09-20: P5-P6 shipped in full — OOB spike
(verdict: PARKED), toasts, `/version`, Server-Timing, `/openapi.json`,
`cqrshtmx.Chain` parity, the fuzz/OR1/RA1/TT1/DR1/VL1 hardening set
(the plan table carries every commit hash) — and the MD1 root-tag bump
trigger fired and was executed: cqrs-htmx v4.11.0's one wire change
(the SSE `retry:` hint) is stream-test-pinned, `BenchmarkHubFanOut`
re-ran clean (`docs/reviews/2026-09-18_hub-fanout-baseline.md`), and
the stack browser E2E passed on the bumped tree. What remains:

- OOB badge push (OO1-OO3 → M54/UB1): PARKED by verdict
  `docs/reviews/archived/2026-09-18_oob-badge-spike-verdict.md` — weak demand
  (the badge already refreshes via TTL cache + drop-on-mutation
  invalidation), payload-contract risk, and the E2E-gate cost.
  Adoption only via that note's criteria: flag-gated prototype
  (`WEBPHONE_SSE_OOB=1`) behind a green stack browser E2E, with the
  `cqrshtmx.OOBHTML` signature re-checked against the then-current tag.
- Island JS test runner: LANDED 2026-09-20 (node:test + minimal DOM
  stubs under Nix — `internal/web/assets/island-tests/`, flake check
  `island-js`). Ports since: toasts, i18n parity, session.js feedback
  map, connection watchdog scenarios (incl. the live pill states),
  composer behaviors, calls state chip, shell error surfacing. The
  dtmf-relay INFO body shape has a DOM pin (`calls.test.mjs` "sent DTMF tones
  pulse the key and collect a transient trail", `Signal=` equals-form); only
  the application/dtmf-relay content-type half stays grep-only until touched.
- Conditional P7 decision records: `StructuredError` for
  `/api/session` (adopt only if the island branches on codes);
  ClientIP-trust note upstream in httputil (only if the stack proves
  XFF sanitized). The periodic vulnix rescan left the watchlist —
  `nix run .#vulnix` rides the release.sh gates every train since
  2026-09-20. DR1 (transitive-drift check as a buildflow step) is
  NOT-DO 2026-09-20: a drift check needs the network and is
  informational-only — informational checks do not belong in hard
  gates, the vulnix train gate covers the supply-side security angle,
  and version-drift only matters AT bump time when MD-style triggers
  fire. Revisit only if an unattended drift surprises a train.
- Data-model long shots (2026-10-14 review series 3, §f idea-grade;
  actionable siblings live in TODO_LIST's harvest row): ASR provider
  kind as a typed enum (`Google()` becomes a comparison) · a
  `Session.Password` wrapper with redacted `String()` (at-rest policy
  unchanged; the type only guards logs) · branded
  `pbx.Credentials.Extension` (leaf-package constraint documented) ·
  `store.BlobPaths []string` vs branded path — rule once
  `domain.RelPath` lands · a `config.Seam` helper for the four
  both-or-neither URL+secret pairs — revisit ONLY if a fifth pair
  appears (per-seam stays the owner ruling).
- Data-model long shots, 2026-10-25 review cohort (4th data-model
  review's open rows, ruled not baseline): `push.Transport` as a
  defined type + `ParseTransport` for the Fanout registry/API (SHIPPED —
  `TestParseTransportVocabulary`, `internal/push/family_test.go`) · the
  `sso.Finish` value object folded into Complete (carries the `auth:`
  commit convention) · `FaxJob.DocumentPath` as `domain.RelPath` ·
  asr/matrix wiring structs · `machineSurface` bool-last argument
  order (CLOSED in code — the `internal_directory.go` bool-last signature,
  rationale in its nolint comment).
- **cqrs-htmx dashboardui operator surface** — adopt cqrs-htmx dashboardui (PATH D over the own store) as an operator surface behind the SSO gate (2026-12-02_05-37_leverage-libraries-to-the-max-opening.md)

## Open questions (owner calls)

- **Red main or own commits when a stalled tip mixes sessions?** (routed
  2026-12-06 from the 2026-12-04 21:10 cqrs-lint session report, §g1 and
  §f row 9): the ratified bar says send a verified fix on a red main, the
  own-commits-only reading says send nothing when the first unsent commit is
  another session's; both were true on 2026-12-04 and that session sent.
  Which arm wins, and should AGENTS.md § Concurrent sessions name the case?
- **Where does a placeholder hash become uncommittable?** (routed
  2026-12-06 from the same report, §g2 and §f row 10): a placeholder reached
  `origin/main` twice on 2026-12-04 through auto-commit sweeps that run no
  hook. A guard in this repo that cannot see the pma unit, a refusal in that
  unit itself, or a `pma` policy change fleet-wide?
- **May a session reshape another session's landed-but-red code?** (routed
  2026-12-06 from the same report, §g3 and §f row 11): that session reworked a
  receiver design another session had committed (it failed the clone gate on
  main) instead of filing and waiting. Wanted conduct, or file and leave the
  author to fix it?
- **Log a failed delivery that carries no provider reason?** (routed
  2026-12-05 from the 2026-09-30 13:35 dedup-sweep report, row 16):
  `messaging.Service.DeliveryReceipt` warns only for a failed verdict
  WITH an error message, so a provider failure that names no reason
  passes silently; warn anyway, or keep the quiet path? Owner call.
- **Native Linux desktop app still wanted?** (routed 2026-11-14 from
  docs/status/archived/2026-10-27_16-35_typescript-plan-session-status-and-self-review.md
  §g2 — the question sat only in that report): the 2026-10-23 demand said
  "native Linux and Android", but the shipped P1 path delivers Android
  only and KMP was rejected partly because the Linux WebRTC leg is weak.
  If Linux desktop remains a requirement, the platform decision must be
  re-run with it in front (does a browser tab count as "the Linux app"?).
- **QMD indexing of webphone docs** (routed 2026-11-14 from owner briefing
  row 20, docs/planning/2026-09-22_13-50_owner-calls-briefing.md; the row
  was never homed and the sitting pack folds briefing rows without this
  one): index docs/status + docs/planning + docs/reviews into the
  knowledge base for prior-ruling recall — only `cv` is indexed today,
  and the go-cqrs-lite question cost a full session a search would have
  answered.
- Domain-language glossary: ~~ratify `docs/DOMAIN_LANGUAGE.md` or delete
  it and record accepted absence (memo with consequences appended to
  the file 2026-10-14, SUPERB train E2 — the declarative trains made
  its vocabulary load-bearing in code).~~ DECIDED 2026-12-04 — ratified
  by the owner's docs-health order (the living docs stay superb and up
  to date); the glossary carries a LIVING header record and was
  refreshed against the tree the same day.
- Should coverage have **teeth**? (routed 2026-11-06 from the
  `docs/status/archived/2026-09-18_16-52_tests-and-architecture-status.html` report,
  whose §f obligations were harvested in its own session and whose one open
  question was never homed.) The BuildFlow gate passes at ANY coverage level
  today. Options: enforce a floor (e.g. fail below 50% hand-written union
  coverage) or on any regression, versus staying informational. Fleet-wide
  by nature (the step lives upstream) and it interacts with per-package vs
  union attribution — see the `-coverpkg` idea above. Owner policy call.
- **CI-bar subset policy for docs/test-only changes** (§g-Q1, raised
  2026-10-06 in `docs/status/archived/2026-10-06_04-12_round3-assistant-legs-brutal-review.md`
  and re-surfaced in the 13:12 review; routed 2026-11-06 — it lived only in
  timestamped reports). Which CI legs may be skipped for a docs-only or
  test-only commit, and which must NEVER be (tonight's red argues the
  formatter gate must never be the dropped subset)? Pairs with the session-exit
  fmt-first checklist question in that same report.
- **`--border-strong` vs WCAG 1.4.11** (routed 2026-11-06 from the
  `docs/status/archived/2026-10-04_19-42_cascade-fix-verification-t4-t8-status.md` §g.3;
  it lived only in that timestamped report). The strong border token measures
  1.86:1 (light) / 1.53:1 (dark) against its surface, below 1.4.11's 3:1 for
  non-text UI. Decide: ACCEPT AND RECORD (the border is decorative separation,
  the surrounding affordances carry the contrast) or RETUNE the token — the
  retune touches every input/panel edge, so it is a visual-identity call, not a
  colour tweak. Owner decision.
- **Daemon-format coupling note home** (§g-Q3, same pair, routed 2026-11-06):
  where does the note live that says the auto-commit daemon's reflow and the
  gates' formatter are coupled — a test comment, the error-contract preamble,
  or AGENTS? Three candidate homes, no decision.
- Carrier-leg owner question (routed 2026-11-07 from the archived
  `docs/planning/archived/2026-09-22_01-20_SUPERB-error-excellence.md`
  T12, which this sweep's row pass found never confirmed anywhere): the
  inbound-MMS isolation test (carrier phone → DID) and its Google Voice
  verdict were never recorded, and the `+14084757593` ownership question
  rode along un-answered. MMS inbound/outbound ship and are
  webhook-tested today, so this is a verdict-recording call, not a
  build gap: run the isolation test on a real carrier line and record
  the GV verdict + number ownership in FEATURES/AGENTS, or close the
  question as moot. Owner call (carrier phone required).
- IO-storm source investigation (2026-10-14 go-modularize §f item 30,
  routed 2026-10-18): the box tripped the no-heavy-builds gate 6× in
  60 min (freeze #5/#25 class); a `/proc/pressure/io` watch during the
  next window would name the source. Owner-level — no assistant ssh.
- Push-stall early-warning threshold (§f item 31, routed 2026-10-18):
  the watchdog fires at the ratified 60-min bar; a warn-only 30-min
  line would make stalls visible sooner (the 10-14 stall recovered at
  ~40 min, invisible to the bar). Owner call — cheap config once
  decided.
- Provider-failure retryability (2026-10-14 data-model review g2):
  today only `transient` failures render a Retry affordance — provider
  verdicts are terminal (the user re-composes). Intended product rule,
  or should provider failures get a retry path like fax `Resend`
  reuses the stored document? The typed FailureKind machine encodes
  today's rule either way.
- Rate-limit keys: does the stack's proxy sanitize `X-Forwarded-For`?
  Gates the flip from port-stripped peer-host keys
  (`remoteHostKey`) to `KeyExtractorFromClientIP`; standing since the
  2026-09-18 adoption (safe default shipped, flip rule documented).
- ~~Stack `webphone` input policy: DECIDED 2026-09-20~~ — ride webphone
  `main` with a per-train lock bump STANDS (owner decision, rationale and
  revisit trigger in AGENTS "Owner decisions"): the consuming stack's
  `webphone` input carries no `ref`, each train bumps the locked rev (the
  v2.15.0 train locked the tag commit on 2026-11-21; TODO_LIST stack lock
  bump row), and pbx-artmann pins the stack by rev. No longer an owner call.
- GitHub Release objects per tag (notes/visibility) vs tags +
  CHANGELOG only (v2.0.0 has a tag, no Release object).
- Go module-path policy for v2+ tags: `/v2` suffix vs NOT-DO record
  (a flake-consumed app never runs `go get` on itself).
- Loopback gateway semantics: simulate `delivered` (like fax loopback
  resolves `transmitted`) or keep `sent` as the honest terminal state?
- Handler gating: keep the deliberate dual layer (`requireSession`
  helpers + `Sessions.Require` on `/events`, `/phone-api/`) or drop
  the middleware wiring?
- Recordings in the webphone UI (see raw ideas below) — product
  intent, consent/jurisdiction posture, per-extension vs operator
  access.
- Stack-side: keep or revert the TEMP-DIAG answer-phase dump in the
  stack's browser E2E (commit `b96d4c2` there).
- ~~SUPERB prod cutover (T13) timing + staging shape~~ SHIPPED 2026-11-22 —
  v2.15.0 relocked, staged and switched on pbx.artmann.tech by the owner
  (TODO_LIST pbx-artmann rows; live `/version` v2.15.0 @ `75913f1a`). The
  `staticFallbackExtensions` list question rode the 07-44 cluster in TODO_LIST.
  (10-52 report §g1)
- F49 scope: is the eval-level rollback proof (byte-identical static
  golden) acceptable, or the full in-VM static↔xml_curl flip drill
  (~10 min CI + a second toplevel)? (10-52 §g2.)
- ~~`.buildflow-baseline.json` +8604-line regrowth: audit/trim, or a
  deliberate SDK-side re-save?~~ RESOLVED — the file was RETIRED 2026-10-28
  (suppressed nothing and looked reviewed; AGENTS § erraudit) and deliberately
  re-recorded 2026-11-13 (220 branching-flow findings); the quarterly audit
  rides the watch calendar (next 2026-12-20). (10-52 §g3; grew during a
  concurrent session after a 19-stale-entries warning.)
- HSTS on prod (owner call): the `caddy.hsts` option ships opt-in —
  decide for `pbx.artmann.tech` once https-only is proven
  (01:04 report §f/21).
- Release cadence / pin policy (g2, owner call; recommendation
  recorded 2026-09-20): cut a train when `[Unreleased]` accumulates a
  user-visible theme (the v2.4.0 fold pattern: fix + feature + story),
  deploy once per train via the single owner command, and keep the
  stack riding webphone `main` until a hotfix cadence actually
  emerges — switching to tag pins buys reproducibility at the cost of
  a manual bump step on every fix (NOTE 2026-12-04: practice moved to tag
  pins on the v2.15.0 train, 2026-11-21 — see the pin-vs-tag row below).
  Revisit when a security fix ever
  needs to ship inside an hour.
- Release.sh load handling (from the v2.6.0 release night, two
  load-shaped E2E stalls): SHIPPED 2026-09-23 as the conservative
  default — `release.sh` `load_gate()` refuses at 1-min loadavg ≥8
  (`WEBPHONE_RELEASE_MAX_LOAD` override) plus `assert_clean_tree()`
  at tag time (`a24496a`). Remaining owner call: ratify, or switch to
  a single E2E auto-retry (+10 min per true failure, masks real
  regressions)? g3 CLOSED 2026-09-23 evening: with the FOUC scenario
  aboard the stack E2E ran green twice at 195s/184s against the 445s
  budget — no bump. (02:47 §g1, 15:41 §g)
- One-time force-push ratification (15:41 §g1): during the v2.6.0
  fold a `--force-with-lease` was used ONCE on a self-authored
  commit ~1 minute after pushing it (daemon raced `git add`). The
  runbook forbids force-push; ratify the exception shape (own commit,
  seconds old, lease-protected) or forbid outright.
- ~~Stack pin vs tag on release trains: the v2.6.0-era stack lock pins
  post-tag main (`7197f1c` — carrying the CRM wire-contract test and
  the pre-surgery state; the stack's own surgery is `be876ae`) while
  the tag pins `807ca0c`; matches the v2.5.0 precedent (lock ≠ tag).~~
  RESOLVED by practice — since the v2.15.0 train (2026-11-21) the input pins
  the TAG commit `75913f1a9a31` (TODO_LIST stack lock bump row); AGENTS'
  "ride main" line still wants the same correction. (02:47 §g2)
- ~~Art-dupl ritual baseline: ratify `art-dupl 0.7.0 --sort
  total-tokens -t 3 --type-aware` as THE dedup baseline (`-t 1` is
  forensic-only)~~ RESOLVED 2026-10-11/15 — `-t 1` is the RATIFIED CI
  baseline, pinned to detector v0.7.2 (AGENTS § one-home list); the
  `-t 3 --type-aware` sweep rides the quarterly dedup ritual (watch
  calendar, next 2027-01-11). (03:01 §g1, 01:12 §g3)
- Webhook 400 contract + idem key namespace (from the dedup trains):
  does any stack-side tooling/runbook grep the `/hooks/*/status` 400
  body texts or depend on the OLD validation precedence
  (provider_ref-before-status; both hooks now validate status first)?
  And is the in-memory idem key rename `msg/<ref>` → `message/<ref>`
  acceptable given no persistence? (01:12 §g1/g2, 03:01 §g2)
- Helper micro-test bar: must a one-home helper land ONLY with a
  micro-test pinning its contract (would have blocked
  `apiContactSaved`), or is suite-level coverage acceptable with
  micro-tests batched later? Decides whether the TODO row is a rule
  or a task. (03:01 §g3)
- Missed-call semantics: does a deliberately REJECTED incoming call
  count as missed (current: no — REJECT never dispatches
  `wp:call-missed`)? HALF-ANSWERED 2026-11-08 (pack A4b): the badge now
  clears when the _Recent calls_ panel itself lands, whatever the door
  (shell.js §2d afterSwap arm) — the REJECT-ratify half stays with the
  owner sitting pack. (21:43 §g2)
- Search `?q=` URL semantics: ANSWERED 2026-11-08 (pack A5, pushed):
  the debounced fetch pushes `/messages?q=…`, so a typed search is
  shareable and back unwinds the query stepwise (shell.js §3b-4; the
  server's panel route already rendered `q` on full pages, so the rail
  and the deep-link path agree). (21:43 §g1)
- Store `Must*` panic policy: store scans call
  `MustParsePhone`/`MustContactID`/`MustParseExtension` on raw DB
  strings — a corrupted/hand-edited row panics the server at query
  time. Panic-on-corrupt deliberate (data only ever written through
  validated paths) or degrade to an error? One decision covers all
  `Must` call sites in scans. (17:40 §g3)
- ~~Concurrent-session breakage policy: when another session's
  committed-but-broken code blocks the shared gate, fix-and-commit
  immediately, or keep the hands-off rule and report only?~~ RESOLVED
  2026-11-11 — the owner's fix-forward protocol (AGENTS § Concurrent
  sessions): hands off their files, file an issue, proceed past the break.
  (17:40 §g1 — HEAD went red twice on 2026-09-22 under this policy)
- Infra ask (upstream of this repo): teach the auto-commit daemon to
  EXCLUDE `docs/status/` and `docs/planning/` (or only sweep on
  quiescence) — its heuristic commits have twice swept half-written
  reports (2026-09-22 12:57: 11-file sweep) and reintroduced
  formatting drift in the stack (operator.js, fixed in `1a95a73`
  there). Grew two sharper variants from the v2.6.0 night: a
  PRE-SWEEP BUILD GATE (never commit a non-compiling tree — three
  sessions hit committed-broken main on 2026-09-22) and asserting a
  clean tree at each release.sh step boundary (the daemon swept
  mid-release between tag push and lychee). Until then: the runbook's
  narrative-commit-at-phase-boundary line is the mitigation.
- Cross-session gate protocol (from the v2.6.0 release night, load
  60-174 from parallel agent sessions): a flock convention
  (`/tmp/webphone-gates.lock` holding pid + scope) so concurrent
  sessions yield instead of colliding, staggered schedules, or
  "sustained quiet" as the accepted de-facto rule — owner call.
- `nix flake check --all-systems`: RESOLVED as a NOT-DO (runbook §8,
  verified 2026-09-19) — for other systems it is evaluation-only
  (zero derivations built, gates nothing); the aarch64 gate is the
  explicit cross-build of the package + the checks that matter, with
  the ELF machine-bytes assert. The 21:43 buildflow warning is the
  reminder, not an open question.
- ~~Release numbering + bridge version claims (2026-09-29): is the next
  webphone release 2.8.0 (making the stack/pbx bridge docs'
  "webphone >= 2.8" claims true), or reword them to commit/date form?~~
  RESOLVED 2026-09-30 — v2.8.0 was cut (CHANGELOG); the bridge docs'
  "webphone >= 2.8" claims are true. Webphone's own AGENTS line is already
  commit-pinned (`e6ea2c7`).
- `gateway.attachment_limit`: implement the local-cap knob, or ratify
  the bridge's honest-422-teaches design as final? (04:32 §g2)
- Sniff-fallback lifespan in the bridge: permanent seam robustness vs
  delete-after-deploy-confirmed (set a deadline)? (04:32 §g3)
- ~~Push-lag policy: after what silent daemon push lag (10 min? 1 h?) is
  the pusher treated as BROKEN rather than slow~~ — RESOLVED: >60 min =
  BROKEN, scripted by `scripts/push-stall-watch.sh` (AGENTS § Commands;
  watch calendar push-stall row); the 30-min WARN line is scripted but
  its formal ratification still rides the D7 ruling. Whether a release.sh
  remote-sync preflight + push watchdog are nice-to-have or load-bearing
  follows from that bar. (09-26 §g1; stalls observed 2026-09-24/25/26)
- Session phase-boundary pushes: three hand-pushes of daemon-swept
  content (one carrying a concurrent session's in-flight file)
  followed runbook precedent but overrode the hard never-push rule —
  ratify as standing session duty or forbid? (09-24 12:41 §g1)
- ~~Tier-2 family-adoption intent: `go-error-family` v0.11.0 landed in
  go.mod via daemon sweep with no narrative — is the migration project
  starting, or is the dep swept-but-unused until the owner calls the family
  shape?~~ RESOLVED — error-family adoption is the ENFORCED tier-2 bar
  (AGENTS § erraudit: both enforcers exit 0); the dep is load-bearing and
  go.mod now pins v0.12.0. (02:26 §g1)
- Report the erraudit `tree` same-name-dedupe display defect upstream
  (it hid 3 of 7 sentinels; pick site flips between runs)? Draft ready —
  `docs/drafts/2026-11-08_erraudit-tree-same-name-dedupe.md`; filing is the
  owner's. (02:26 §g2)
- ~~AGENTS.md restructure permission: 498 lines vs the 377 buildflow
  cap; compaction moves war-story prose to docs/lessons.md and
  rewrites sections every concurrent session depends on — explicit
  permission + quiet window requested.~~ superseded — the restructure
  happened; the cap is the 377-line `agents-md-size` preflight (AGENTS
  header) and the file sits at 219. No permission outstanding. (02:26 §g3)
- Existing prod data + the UMask tightening: one-time `chmod -R
  go-rwx` / re-backup so current files match `UMask=0077`, or
  new-files-only until the next backup cycle? Owner ops window.
  (03:05 §g1)
- `backup.destDir`/`dataDir` nesting legality + whitespace policy
  (systemd StateDirectory splits on spaces): HALF-ANSWERED — both are
  asserted under /var/lib and ≠ /var/lib (`package/nixos-module.nix`
  assertions); only the whitespace policy call remains (forbid by
  assertion, or document semantics?). (03:05 §g3)
- Stack verification timing for the hardened module: ride the per-train
  relock (default), or relock + browser-E2E nix-international-
  telephony NOW (unit environment changed, not just packaging)?
  (03:05 §g2)

- ~~UI/UX execution shape (2026-10-01): does the 120-idea catalogue and its
  Pareto plan graduate into ROADMAP/`TODO_LIST.md` clusters, and is mobile
  (theme I) first-class or graceful-degradation? Which `SEAM` workstreams
  (messaging richness M21, pin/archive/mute M22) need a server-side design
  before UI work starts?~~ RESOLVED 2026-11-11 — mobile is first-class by
  owner ruling (AGENTS § Owner decisions); M21/M22 SHIPPED 2026-10-02 (T18);
  the UI/UX destination in AGENTS is the one home for further shape calls.
  (plan `2026-10-01_03-53_SUPERB-ui-ux-pareto-plan.md`)
- ~~v2.9.0 fold timing: fold now (it would carry the setup salvage, the UI/UX
  batch, fax→Paperless, mic pre-warm + island honesty) or bundle with the
  next train?~~ RESOLVED 2026-10-15 — v2.9.0 was released (CHANGELOG).
  (02:12 §g3, 03:52 §g1)
- ~~Stack `/health` exposure policy for the dashboard subtree: `remote_ip`
  fencing, go-health `PublicMode`, or basic auth?~~ RESOLVED 2026-10-29 —
  loopback-fenced at the stack's proxy; the fence decision doc
  `docs/planning/2026-11-04_23-45_dashboard-fence-decision.md` and the boot
  WARN are the record (AGENTS § Health dashboard seam). (02:12 §g1)
- ~~Ring-silence autoplay fix authorization~~ RESOLVED 2026-10-01 — owner
  ruled KEEP; the gesture-scoped shared `AudioContext` shipped + pinned
  (session-1 T06, `audio.test.mjs`).
- Fax thumbnails (M14 C4): ratify the DECLINE (pdf.js +1.2 MB always-loaded
  violates lean serving; no honest pure-Go rasterizer; rationale + re-open
  trigger in `docs/planning/2026-10-02_09-05_fax-thumbnail-decline-note.md`)?
- ~~Token-hygiene parity: do the newer secrets (`paperless.token`,
  `crm.token`) need `*_file` variants like `gateway.webhook_secret_file`, or
  is `environmentFile`-only the standing answer?~~ RESOLVED — the `*_file`
  variants shipped: `paperless.token_file` (config_test.go), `crm.token_file`
  and `textagent.secret_file` (AGENTS module options); `environmentFile`
  stays the injection lane. (03:52 §g2)
- Contacts ownership: CONFIRMED 2026-10-01 — manager/search/edit depth is
  Ledger's domain (M23 reassigned; an in-train workstream reverted
  `6989b99`). Webphone keeps only its per-extension store + `/api/contacts`.
  No longer an owner call; recorded here as the boundary.
- **Durable host binfmt fix** (owner call, 09-26 self-review row 19): the emulation directory under /run vanished again on 2026-09-25 and was repaired by hand; the durable fix is a host-config change (docs/lessons.md records the outage and the candidates) — owner action on the host (docs-health v11 harvest: 2026-09-26_19-24_session-post-heal-gate-battery-self-review.md L238)
- **Multi-contact "+N more" display** (owner call, 09-26 self-review row 38): when a caller has several contact matches, show the extra matches behind a "+N more" affordance or keep the current single-match display? (docs-health v11 harvest: 2026-09-26_19-24_session-post-heal-gate-battery-self-review.md L257)
- **Probe retention / alerting** (09-19 item 45): who gets paged when `/startupz` 503s, and how long are probe states retained — owner call (docs-health v11 harvest: 2026-09-19_22-29_self-health-superb-execution-status.md L163)
- **Sweep or leave the three foreign zero-byte .info corpses under /mnt/buildcache?** — verified still in place 2026-12-06, all three from other projects (2026-12-04_21-59_health-followup-resumed-red-main-healed-ci-green-two-reports-archived-status.md)
- **Cut the next release train via scripts/release.sh, or keep riding main?** — [Unreleased] holds the whole health train since v2.15.0 (2026-12-04_21-59_health-followup-resumed-red-main-healed-ci-green-two-reports-archived-status.md)
- **Is a permanently dead chat receiver a paging event (/healthz 503, a MESSAGING outage) or dashboard-only?** — shipped as the former; one word reverts it (2026-12-04_21-59_health-followup-resumed-red-main-healed-ci-green-two-reports-archived-status.md)
- **Does a WAIT override the ratified manual-push bar until the owner says go, or may a session push under the bar without asking first?** (2026-12-04_21-59_health-followup-resumed-red-main-healed-ci-green-two-reports-archived-status.md)
- **Should the auto-commit daemon be allowed to reformat files other sessions own, or is refusing formatter-red daemon commits the f26 guard’s job?** (2026-12-04_21-59_health-followup-resumed-red-main-healed-ci-green-two-reports-archived-status.md)
- **Unknown-number login and the German line label: refuse a typed number no identity presents with an "unknown number" error or keep the extension-door fall-through, and should the line switcher say "Linie" or "Rufnummer"?** (2026-12-03_12-27_number-first-residue-closed-status.md)
- **Run one owner-approved live call to a mobile over the trunk (costs trunk money) to verify the originate-to-gateway demo variant? (2026-10-01_02-54_prod-call-demo-webtransport-qa-and-island-latency-diagnosis.md)

## Raw ideas (2026-10-12 harvest — SUPERB brokering train tails)

Product/deferred items from the 10-52 report's (f) product cluster plus
the 06-55 webphone-backlog residuals, routed here as ROADMAP fuel
(none has a code home yet):

- Operator-API session auth (shrinks the file-outage class; the plan's
  residual-risk item) — eventually kills `extension_password_files`.
- Extension-login lockout parity (password flood buckets vs passkey's).
- TOTP login mode (OAuth2/Pocket ID half SHIPPED — FEATURES § Single sign-on;
  only the TOTP lane remains: usermgmt supports TOTP; island + DOM
  contract work).
- Membership-remap: replace `auth.passkey.users` with a usermgmt
  relation. (The loginpage adoption ruling RESOLVED 2026-11-11: the
  standalone `/login` page won — it is the front door in every mode,
  shipped in 2.14.0.)
- `passwordFile` permission assertions in the webphone NixOS module
  (dataDir-style).
- `/internal/directory` listing cap (5000-segment-style bound; currently
  unbounded per extension) · expose derived-credential count in /metrics
  aggregates (both 06-55 backlog residuals).
- nixpkgs upstream: assert-or-warn on unknown auth-scheme values in
  mod_xml_curl (the silent-ignore trap, stack lessons/freeswitch.md) —
  and the `xml_int.curl` default-set proposal; both owner calls
  (10-52 items 37/14).
- Bridge allowlist of proxied extensions (defense-in-depth vs webphone
  compromise; needs a threat-model pass) · `webphone -check-config`
  preflight (validates the brokering pair: secret file readable +
  directory self-probe) · island registration-failure hint when
  `sipCredential` is on.
- **Stack vhost HTTP/3 check** — read the stack vhost in nix-international-telephony and record whether UDP 443/h3 is actually served before proposing any enablement; the encode half is already shipped in this module (2026-10-01_05-27_performance-inventory-train-status.md)

## Raw ideas (2026-10-01 harvest; shipped bits marked 2026-10-02)

From the UI/UX catalogue/plan and the verification+performance plan; nothing
unmarked here is committed work — refine into TODO_LIST on demand.

- M23 contacts depth → route to Ledger's ROADMAP (search-everywhere,
  sections, single-vCard export are its core, not this app's).
- ~~M21 snippets / M22 pin-archive-mute — SEAM design pass first~~ SHIPPED
  2026-10-02 (T18; M21.6 scheduled sends NO-GO on the gateway seam).
- ~~M24 RTL/logical properties + dead-key guard, M25 A6 focus mode + A10
  device self-test~~ SHIPPED 2026-10-02 (T19).
- WebTransport long-shot: revisit ONLY if sip.js ever ships a WebTransport
  transport (SIP-over-WebTransport is not standardized; the adopted rationale
  is chat-only and wants a short verdict doc — still owed, stack-side).
- ~~ETag+304, scoped gzip, modulepreload, perf baseline~~ SHIPPED
  2026-10-02 (T10/T11).

## Raw ideas (2026-10-02 harvest — stragglers of the closed T11–T19 trains)

- M9 remainder: A9 re-dial affordance — one-tap re-dial of the last-dialled
  number in the island dialer (row-level callback/redial already SHIPPED —
  FEATURES § Callback/redial from tabs).
- M19 descoped extras: I3 row action bar, I6 swipe, I7 pull-to-refresh,
  I9 header collapse (the T17 analysis reduced M19 to viewport + composer —
  revisit on a real mobile demand signal).
- Island feedback polish micro-train (batched): SR announcements for
  hold/resume transitions; banner subtitle distinguishing "calls down" vs
  "tabs stale"; reconnect-attempt count in the banner body (05:26 report
  items 22/26/29).
- Mic-prewarm extras: `devicechange` re-warm, warm-on-login option,
  permission-denied announce at ring, `pagehide` release, cross-browser
  gesture-less getUserMedia check (04:07 report items 10/23–26).
- Typography extras: `--font-sans`/`--font-mono` consolidation (the mirrored
  font stacks are still comment-enforced), `hyphens: auto` on bubbles,
  `#log` readability bump, `#wp-sse-live` light-mode visibility,
  `prefers-contrast` pass, focus-visible normalization (12:08 report
  f 4/8/11/12/14/30/35; the tabular-nums audit shipped with the T16
  sweep — 19 sites across both sheets).
- Guard ideas from the closed trains: caddy `validate`/`adapt` pass over the
  rendered module extraConfig; a caddy-equipped VM test (TLS + `/events`
  streaming + sip bridge); `scripts/binary-size-gate.sh` (nix build vs a
  committed baseline — makes the ≤+8 MB/≤+20% footprint gate mechanical);
  smoke timeout-budget assertion (SIGTERM drains within the 30 s budget);
  `go version -m` module-count tripwire in the smoke.
- `DeliveryReceipt` non-verdict unit pin (`messaging.verdict` Rejection
  branch is reachable only by direct callers — one table case; 13:35
  report f1); same pin class: `classifyForUser` × registered `ErrNotFound`
  status pin, a real 500-save `ErrListFull` cap drive, and a debug log for
  session `SQLiteStore.Get`'s swallowed scan error (family-adoption
  report b4/f2/f3/f19).

## Paperless archive follow-ups (from the executed 2026-09-30 plan)

The v1 seam landed 2026-10-01 (inbound faxes only — see FEATURES § Fax);
these named post-v1 follow-ups are unstarted fuel:

- Outbound-fax archiving on `transmitted` (direction-flavored title/tag;
  the `fax.Archiver` seam already supports the hook).
- Archive visibility: an `archive_status` column plus a boot-time sweep
  re-offering unarchived jobs — turns the accepted v1 limitation (an
  in-flight upload dropped at SIGTERM is never retried) into a
  self-healing queue.

Source: `docs/planning/archived/2026-09-30_12-53_fax-paperless-integration-plan.md`
§ Named follow-ups (routed here by the 2026-10-06 docs-health sweep).

- Deep-link "open in Paperless" affordance from the fax panel (plan row 27, Low, M): needs the document ID round-trip from the archive upload — unstarted (docs-health v11 harvest: 2026-09-30_13-09_fax-paperless-plan-session-status.md L171)

## Raw ideas (2026-09-29 harvest)

- `/metrics` scraper fencing helper: a module-level `allow`/`deny`
  snippet generator for the dedicated `/metrics` vhost location, so
  fleets don't hand-roll `extraConfig` fencing. Product decision, low
  urgency — the location + fencing-by-extraConfig works today.
- Stack `/phone-api` identity endpoint + webphone consumer: the
  sanctioned upgrade path for the static `identities` config map (the
  2026-09-20 owner decision recorded it as THE upgrade path; the
  2026-09-29 bridge analysis re-sanctioned it as the remaining
  cross-repo move). Needs stack-side work first.
- Micro-check (or upstream erraudit rule) failing when a package-level
  sentinel is built with anything but `errors.New` — protects the
  `b03327f` pbx fix's pattern fleet-wide.

## Harvested raw ideas (2026-09-19 docs-health sweep)

Grouped from the annotated 2026-09-18/19 status reports; nothing here
is committed work — refine into TODO_LIST only on demand.

- Recording integration (PBX records everything today; webphone has no
  surface): Recordings panel/in-island playback, live REC indicator,
  per-extension access via the phone-api proxy pattern, `*97` opt-out
  visibility, recorded-badge on CDR rows, retention surfacing,
  stereo-WAV compression job, consent/privacy README note.
- Browser-level gates: headless-browser console-cleanliness check on
  `/` (the gate hole that let three CSP violations ship), tab-SSE
  browser test, two-browser E2E under CPU-constrained TCG.
- Testing long tail: SSE handler edge tests (anonymous 401, heartbeat
  on the wire), store/domain edge-case round-out (contacts CRUD,
  branded-ID property round-trips), `-race` stress of SSE hubs,
  delivery-receipt SSE-event assertion, comment-vs-code contract
  sweep, provider error-text pinning, ~~periodic `art-dupl` ritual~~
  (SHIPPED — quarterly dedup ritual in the watch calendar +
  `docs/dedup-registry.md` sweep log).
- Messaging polish: ~~persist + display failure reasons for failed
  messages (parity with fax)~~, ~~distinct delivered badge style (see
  TODO_LIST)~~, random loopback provider refs (drop UnixNano), ~~image
  thumbnails~~, ~~draft persistence~~ (all four SHIPPED — FEATURES §
  Messaging), fax cover pages.
- Calls/UX: ~~shortcut help overlay~~ (SHIPPED — FEATURES § Command palette),
  new-conversation UX (open the thread after first send), ~~a11y pass (focus
  order post-swap, aria-live SSE regions)~~ (SHIPPED — FEATURES § Morph
  accessibility), multiple-tab glare warning, ~~SSE connection-loss banner
  beyond the live pill~~ (SHIPPED — `#offline-banner`).
- Platform: short-lived TURN REST credentials via `/config.js` (T26b,
  TODO row), metrics endpoint (SHIPPED — `/metrics`, T26a), SQLite
  backup/restore runbook + drill (SHIPPED),
  ~~per-extension data export (T26c zip: messages JSON, contacts vCard,
  fax list)~~ (SHIPPED — Settings export zip), webhook payload versioning header,
  timezone-aware timestamps (SHIPPED — `timezone` key, T26d),
  server-side PDF page counting, MIME
  sniffing on attachments (SHIPPED — T26e), rate-limit tuning knobs
  (only on operator demand), ~~CSP nonce mode (moot while zero inline
  scripts holds)~~ (SHIPPED — nonce lanes for `/health` and `/login` only), `/favicon.ico` route (SHIPPED — T27b), reusable
  "HTMX tabs + island + session" pattern doc
  (third LarsArtmann app with this shape), i18n dynamic-template
  key-sync (SHIPPED — referenced-keys guard, T27d), ~~island/app.css
  shared-token extraction~~ (SHIPPED 2026-12-01 — island stylesheet folded
  into `app.css`), signed tags (SHIPPED — `git tag -s` in
  release.sh, T27c), nixpkgs lock + vulnix rescan cadence (rides
  release.sh every train), daemon-config exclusion of `docs/status/`
  from heuristic commits (upstream infra decision), wrapper-flake
  bisect trick write-up (module-from-HEAD + package-from-rev),
  vendored-sip.js cache headers + build-time integrity pin (esbuild
  output hash checked so `./update.sh` breakage surfaces at build),
  CSP ~~report-only companion or report-uri endpoint~~ (SHIPPED —
  `report-uri /csp-report` + `report-to`, `POST /csp-report` intake), `/assets/*`
  unknown-path 404 parity with the styled 404, smoke `--expect-csp`
  assertion.
- Voicemail nudge content-hash guard: the SSE nudge fires on every successful island poll of the voicemail box; publish only when the box content hash changed (09-18 v2-polish item 7) (docs-health v11 harvest: 2026-09-18_16-21_v2-polish-sse-liveness-and-docs-status.md L189)

## Composer/UX raw ideas (2026-09-22 trains, unshipped)

From the send-failure and composer train brainstorms. The first six
ideas SHIPPED 2026-09-22/23 in v2.6.0 (dial typeahead, jump-to-
latest chip, missed-call badge, thread search, absolute-time-on-
hover, audio output picker — see FEATURES); what remains here is
unshipped fuel — refine into TODO_LIST only on demand.

- Peer hub: contact → thread + history + voicemail in one view.
- Tailwind v4 scoped-layer coexistence: RESOLVED 2026-09-24 — spike
  GREEN, wave 1 (EmptyState ×6 + `/assets/tw.css`) shipped, waves 2+3
  rejected on product grounds (verdict:
  `docs/planning/archived/2026-09-24_16-38_tailwind-coexistence-verdict.md`).
- Unicode-insensitive thread search: SQLite `LIKE` folds ASCII only
  ("MÜNCHEN" does not match "münchen") — needs `lower()` collation
  or an FTS5 column; a real design decision, not a patch (small ADR;
  21:43 report §e4).
- Search depth follow-ons: clear-button affordance, result count +
  active-filter chip, CRM display-name matching (today the query matches raw numbers
  only), debounce indicator (21:43 §e5/§f27-28); ~~deep-link return with the
  query preserved~~ shipped — see the ANSWERED `?q=` row above.
- Typeahead follow-ons: also search thread remotes (contacts only
  today), recent-calls recency boost in `rankContacts`.
- Jump-chip coalescing of rapid pushes; hover `title` tooltips on the
  nav badge and voicemail rows too.
- Missed-badge / jump-chip localization — only if the owner ever
  overturns the language-neutral-shell decision (D3).
- ~~Voicemail transcription (demand-gated; verify the phone API even
  exposes it first).~~ SHIPPED — voicemail and MMS audio self-transcribe
  under the ASR seam (FEATURES § Live transcription; CHANGELOG line
  "Live transcription of every audio stream").
- `ValidOutboundStatus` extraction: stays un-built UNLESS the
  webhook-valid set and the service-apply set ever diverge (two
  deliberate distinct contracts today).

## Local Playwright island E2E (consciously deferred, plan T27 2026-09-20)

A local (no-PBX) Playwright harness — login → tab click → force 401 →
toast assertion, plus golden screenshots of the four toast kinds — was
scoped in the 2026-09-20 testing plan and CONSCIOUSLY ROADMAP'd instead
of shipped: a chromium-in-devShell costs a 1-2 GB closure for what the
stack browser E2E already proves with a real PBX, and golden-image tests
flake on font/antialiasing drift. Trigger to revisit: the stack E2E
becomes too slow for inner-loop island work, or toast styling regressions
actually escape (they did not in the 2026-09-20 train — the island
node:test suite plus the E2E caught everything).

## Test-infra follow-ups (from the 2026-09-20 testing train)

- Long-tail coverage (re-read 2026-11-06 against the live baseline; store and
  messaging figures refreshed 2026-12-06 against the baseline's 2026-11-14
  re-run): the
  2026-09-20 note that `internal/blob` had "no direct tests" is SUPERSEDED —
  blob reads 73.7% since the 2026-11-04 atomic-write train, fax 64.2%,
  messaging 37.9% on 2026-11-06, 54.6% on 2026-11-14 (thin by design: the
  sender registry's behavior is asserted one level up). `internal/store` read
  64.8% until the P1-1 store test train lifted it to 82.4% (2026-11-07;
  `legacy_import_test.go`), then the ladder closeout deleted the boot
  importers that test exercised: 71.4% on 2026-11-14. The remaining
  honest gap is `internal/server/api` at 7.1% (deliberate:
  thin JSON writers, contract-pinned one level up), plus messaging's thin
  share above. `views` stays transitive
  BY DECISION (see `docs/reviews/2026-09-20_coverage-baseline.md` § 2026-11-06,
  § 2026-11-07 and § 2026-11-14).
- The fuzz target (`FuzzContactsAPISave`) runs its seed corpus in CI;
  a scheduled longer `-fuzztime` run (and more targets: message send
  bodies, vcard parser) is unstarted.
- Shell copy stays English (decision D3); if a per-extension UX demand
  emerges, the shell toast strings move to a wp-lang lookup with en/de
  tables.

## Session persistence (raw idea, owner call)

Sliding-session TTL refresh (extend expiry on activity) with CSRF token
rotation at each refresh point, riding the island's existing adoption path
(`GET /api/csrf`). RESOLVED 2026-09-22: sliding sessions SHIPPED (2.5.0,
7d idle + 30d absolute); CSRF-rotation-on-slide is a recorded NOT-DO —
verdict with the threat model at
`docs/planning/archived/2026-09-22_14-45_csrf-rotation-on-slide-verdict.md`
(double-submit makes token-only leaks inert; both-halves theft is bounded
by the absolute cap, not by rotation).

## BuildFlow host-tooling hygiene (owner infra, harvested 2026-11-12 from the five-scoped-run triage)

Owner-infrastructure actions — none executable from a webphone session while
concurrent sessions hold in-flight files; each is bounded, with its trigger
already firing:

- **Rebuild + reinstall the BuildFlow binary** (`8936ca0` → `39c4789`; the
  freshness advisory fires on every run; after reinstall check PATH precedence
  — a stale `~/go/bin/buildflow` shadowing the profile binary is BuildFlow#81).
- **BuildFlow state-DB purge decision** (0.90 GB state + 0.48 GB cache; the
  cache VACUUM ran 2026-11-12; the state DB wants the post-purge GC or an
  explicit call).
- **io-history-ratchet `--profile-io` pass** (scoped runs hash wide file sets
  by construction; confirm the memo layer is not regressed).
- **dprint remote plugins → nix-store pin** (`nix build .#dprint-plugins` +
  `BUILDFLOW_DPRINT_PLUGINS`; kills the cold-run fetch-hang class and the
  recurring advisory).

(repo: BuildFlow) — the fixes land in the BuildFlow repo/host, not here.

- **/mnt/buildcache disk budget + alert** — the Go module cache sat at 77 % during the 2026-12-04 health train and at 86 % on 2026-12-06, with no alert set (2026-12-04_21-59_health-followup-resumed-red-main-healed-ci-green-two-reports-archived-status.md)

## Raw ideas (2026-12-21 harvest — unified dial pad train; source: docs/status/2026-12-20_16-58_unified-dialpad-train-status.md)

- **Permanent pins** — every behavior worth live confirmation deserves a permanent pin in one of the three grep lanes; pad compose today lives only in the keypad spec file + a transcript (report §e 4).
- **A11y as design premise** — a11y of custom keypads is a design premise, not a follow-up: pad taps skip the OS keyboard, so the SR announcement (aria-live on the entry field) is designed in, not patched later (report §e 5).
- **Haptics on long-press** — consider haptics on long-press hits (`navigator.vibrate`, capability-gated) (report §f 18).
- **Pad-first mobile dialer** — in `wp-phone-focus` the pad is the primary surface and the field becomes a large read-only display (iOS idiom), Train 3 completion (report §f 33).
- **Large read-only number display** — large read-only number display above the pad on the phone surface (mirrors `#dest`) (report §f 34).
- **T9 letter matching** — T9-style letter matching while composing via pad: ABC/DEF sublabels become functional (2 finds contacts beginning "A...") (report §f 35).
- **Speed-dial keys** — Speed-dial keys (1-9 to favorites) as a pad mode (report §f 36).
- **Redial affordance** — redial affordance (long-press Call or a dedicated key reading the last CDR) (report §f 37).
- **Dial-gate cooldown inline** — dial-gate cooldown rendered ON the entry field itself (inline state, not only the hint entries) (report §f 38).
- **Tones trail in call header** — in-call, show the tones trail inside the call header (a stable element, morph safety) instead of under the pad (report §f 40).
- **Pad click sound** — short local click sound on keypress (toggleable, CSP-safe; the ring AudioContext graph already runs) (report §f 41).
- **Paste affordance** — paste affordance on the pad (long-press backspace = paste sanitized number) (report §f 42).
- **Physical-key parity** — keypad physical-key parity pre-call: digit keys with focus outside the field are inert today; consider routing them into compose (documented edge, decide either way) (report §f 43).
- **Pad zoom mode** — pad zoom (large-key mode) for motor accessibility (a `prefers-contrast`-class media or a Settings toggle) (report §f 44).
- **Long-press duration token** — long-press duration token (`--dur-long-press`) shared with the palette/other hold gestures (report §f 45).
- **Plus-key hint bubble** — `+` key discoverability: first-compose hint bubble ("hold 0 for +"), once (report §f 46).
- **enterkeyhint=call** — field `enterkeyhint="call"` on `#dest` (the enter button labeling on phones) (report §f 47).
- **autocomplete=tel evaluation** — `autocomplete="tel"` on `#dest` (currently `off`; keep `off` or allow browser autofill) (report §f 48).
- **Open question: desktop pad visibility** — the pad sits always-visible in the desktop island (pillar 4, the phone is an object) but desktop operators mostly type: collapse-by-default under the keypad toggle on DESKTOP only, or keep the always-visible identity (report §g 1; also §b 3, §f 39).
- **Open question: rail contract vs rework** — the rework styled nav labels off `[aria-current=page]` and once emitted `aria-current` on the Phone VIEW control (banned by the pin, now healed): if it resurfaces, is a route-like tab an intentional contract change to re-pin, or must it remain a pure view control (report §g 2).
- **Open question: mobile dialer end-state** — is the destination the pad-first dialer (large read-only surface, pad primary inside `wp-phone-focus`, Train 3 done) or does the form-first layout remain the mobile shape with the pad as a secondary affordance (report §g 3).

## Raw ideas (2026-12-21 harvest — dedup sweep of 2026-12-20 23-50; the status report under docs/status/)

- **Owner call: tw.css heal changelog line** — mention the `tw.css` heal in the changelog if the owner wants every landed artifact repair narrated, or keep folded as today (report §f 19).
- **tableHead adjacency** — the shared `tableHead` could also carry the FreeSWITCH subtitle/table-head adjacency if the `@sectionHead` call-site pair is ever extracted further (report §f 34).
- **Staged phase commits** — adopt staged phase commits for dedup trains; the daemon must not shred history into heuristic commits (report §f 39).
- **INDEX.md same-commit habit** — keep `docs/status/INDEX.md` in the same commit as any new status entry (pre-commit habit) (report §f 44).
- **Admin metadata table** — if `adminSectionHead` grows another dimension, convert the three Admin inventories to a small data table of section metadata instead of three calls (report §f 49).
- **Owner call: deeper pass toward zero** — re-litigate the remaining accepted candidates and inspect the detector's suppressed set (`--no-actionability`/`--include-tests`; 293 filtered + 279 non-actionable of 632), or hold at standing rulings (report §g 3).

## Raw ideas (2026-12-21 harvest — resume-gap train; source: docs/status/2026-12-21_00-18_resume-gap-templ-hash-jswitch-flake-and-current-reds-status.md)

- **Handoff premises are hypotheses** — confirm a handoff's "the fix is X" framing against git history (git log -L, git show --stat) before acting on it (report §e 2).
- **Trust outcomes, not timing** — grep PASS/FAIL explicitly in gate output; timing chatter is not an outcome (report §e 3).
- **CI-start gap glance** — the 12-12 CI-start gap (commit 08:18 local, CI run created 14:57Z): one glance if it recurs, a queue-latency class (report §f 22).
- **date before time judgments** — ground every time-based judgment in a fresh date (landing-bar anchors, staleness claims); the gap invalidated a whole chain of reasoning (report §f 36).
- **Queue authorship re-confirm** — re-confirm the landing queue's authorship before invoking the own-commits bar; the queue head changed hands across the gap (report §f 37).
- **Owner call: next release train** — choose the next release train: prod sits at v2.15.0 (2026-12-02) while 18 days of trains are unreleased; runbook preflight batch before any release.sh (report §f 20).
- **Owner call: the gap and a resume rule** — what happened in the 12-12 to 12-20 gap (suspend, container migration, other), and does the owner want a standing rule in the repo brief that a resumed session re-grounds the wall clock and re-runs the battery before any posture claim (report §g 1).

## Raw ideas (2026-12-21 harvest — dedup sweep T1 of 2026-12-21 00-57; the status report under docs/status/)

- **Design shapes before extracting** — simulate the pinned detector on the proposed shape: a shared component call becomes a call-site clone pair at `-t 1`; a data loop or shared body component avoids a residual second group (`filterSelect`/`historyFilterSelects`, `downloadLink`) (§ §e 1).
- **Immutable before-capture** — record the pre-edit SHA in the harness output or render before capturing; write `before` captures to a sha-stamped directory (`before-<sha>`), never a generic `before/` overwritten while the daemon runs (§ §e 2 + §f 49).
- **Commit as you verify** — land each logical phase in the same tool call as its green verification, so the daemon's heuristic commits do not swallow the narrative (§e 3 + §f 48).
- **Gate battery in-loop** — `scripts/pre-push-gates.sh`, the e2e flake app, browser E2E, `nix flake check`, `buildflow`, `changelog-guard.sh`, `build-tw-css.sh --check` are the owed set for served-templ trains (§ §e 4).
- **Pre-flight prose edits** — the DF pre-flight plus `dprint check` before writing new registry/CHANGELOG prose (§ §e 5 + §f 45).
- **Allowed deletion path** — `trash` (or new paths + cleanup later), never `rm -f` (§ §e 6).
- **go.sum immutability discipline** — confirm `go.sum` stays byte-identical to HEAD after any future `go run ...@version` with the host module cache (§ §f 43).
- **Snapshot-rot header upkeep** — the snapshot-rot header of a landed sweep must track later re-verifications (path/CI/tracker strings rot fastest) (§f 46).
- **Session-start pass** — do a pass at session start (baseline attribution) before making the first edit (§ §f 47).
- **Baseline diff opens the sweep** — before any future "deduplicate!" sweep, diff the paste's group universe against the baseline FIRST (the 107-vs-109 comparison showed zero new work before any edit; that framing should open the write-up, not close it) (§f 50).
- **Owner call:** `r…s.templ` four literal `h3.wp-…-head` headings — leave under the heading-idiom ruling or extend `sectionHead`/a data loop (call-site shadows follow) (§ §f 27).
- **Owner call:** `push/ntfy.go:186/195` `mustMarshalRing`/`mustMarshalDraft` — the standing 10-27 ruling said ACCEPT; an owner mandate could reopen a generic event-marshal helper (§ §f 31).
- **Owner call:** `push/fcm.go` ↔ `sso/sso.go` buffered-channel single-flight fragments — keep the 2026-11-20 deliberate-similarity ruling or extract a generic singleflight (different TTL doctrines) (§f 32).
- **Owner call:** `layout.templ` `collapseToggle` call-site pair — leave the accepted shadow (data table not worth it) or re-litigate (§ §f 36).
- **Owner call:** continue the dedup pass deeper or hold at standing rulings? Remaining accepted candidates + the 2045 suppressed groups are untouched; several carry explicit 2026-10-27/2026-11-20 ACCEPT rulings (§g 3).

## Raw ideas (2026-12-21 harvest — buildflow train of 2026-12-19 21-25; the status report under docs/status/)

- **Session-lock convention** - a lightweight "train in progress" convention (a nextd claim or a marker file) so concurrent buildflow runs on one repo stop wasting cycles and colliding on edits (report §e 3, §f 16).
- **Inspect-first discipline** - when a gate fails on a file another session recently touched, inspect that file's newest revisions BEFORE running own gates - never diagnose first and attribute afterwards (report §e 4).
- **Exact-bytes plant discipline** - a plant-then-revert control must restore the exact prior bytes from git, never re-derive approximations - the app.css trailing-byte slip showed the gap (report §e 8).
- **nvfetcher ergonomics ruling entry** - the hash-extraction suggestions are declined by repo convention; a single-sentence ruling entry would stop the findings recurring (report §f 25).
- **Stray result-symlink habit** - ensure no stray ./result symlinks exist after any nix run in this repo (the 2026-12-01 rule) - an ls result habit before buildflow runs (report §f 31).
- **Datastar / PWA / native-shell seams** - untouched seams, surfaced for visibility only because they were visible in the corpus this session touched (report §f 39).
- **Owner call:** docs-gates provider mismatch - fix durably BuildFlow-side (prefer a repo/workspace-pinned tool binary when the project pins one - you own both repos) or keep the per-invocation PATH= prefix as documented folklore? (report §g 3).
- **Owner call:** go-auto-upgrade's 89 findings (samber/lo adoption suggestions etc.) - fleet-policy decision, one ruling in the fleet-libs registry rather than per-site rewrites (report §f 23).

## Raw ideas (2026-12-22 harvest — status snapshot of 06:35; the file under docs/status/)

- **Owner call: subagent provider order** — a standing order for the next five-hour limit: wait for the reset, or name the provider to switch to (§f 25).
- **Owner call: narrative commits against the daemon** — sessions commit per phase on explicit order, or the daemon learns narrative messages (§f 26).
