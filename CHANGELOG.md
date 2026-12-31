# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- **Unified dial pad (2026-12-19)**: the island's `#keypad` is one served element
  with two modes — at home (always visible in the island) its keys
  compose the destination field, with a long-press `0` inserting `+`,
  the dial row gaining a backspace and contact suggestions staying open
  across pad taps; moved into a call's sheet the same keys send DTMF as
  before. The mode is read from the DOM position (`island/app/keypad.js`
  `keypadMode()`), so the pre-call phone stops being a bare text field
  and the in-call pad stops being a different idiom.
- **Phone call-log ingest** (2026-12-18): the Android call-log sync app
  on the owner's phone posts its unsynced call rows to
  `POST /hooks/calllog` (a JSON array of CallLog.Calls columns, numbers
  bare or quoted) under its own `Device-Token`. Every row that names a
  CRM contact journals one sourced call on that contact (ref
  `<device>:<row id>:<date>`), and every settled row is remembered for
  good, so the app's resends never journal twice. A call dated ahead of
  the server's clock is held for a later request, never refused. Config
  `calllog.device` + `calllog.token` or `calllog.token_file`
  (all-or-nothing with a configured CRM; NixOS
  `services.webphone.calllog.{enable,device,tokenFile}`). Answers: 404
  unconfigured, 401 wrong token, 400 another device's name or a
  malformed batch, 200 only for a fully settled batch, 503 +
  Retry-After past one request's work bound, 200 for a dry run too
  (`Test-Run`, `dry_run` in the body), 502 on a CRM outage, 500 on a
  claims-store outage. The history before the app's install needs no
  fork of the app and no paging: the CRM repo's
  `scripts/calllog-backfill.py` reads the phone's call log over ADB and
  posts it through this hook as the app would send it (checked against
  the real hook, ingest and claims on 2026-12-19 with a stub CRM).
- **Routing tab for a deployment-rendered call-routing page**
  (2026-12-17): `routing.page_dir` (env `WEBPHONE_ROUTING__PAGE_DIR`)
  names a read-only directory holding `routing.html` (an HTML fragment)
  and `routing.css`; the webphone loads both once at boot and serves
  them behind the session at `/routing` (deep link, `/partials/routing`
  and `/routing.css`). The tab rides the Calls group and renders ONLY
  with a page: unset, the product is byte-identical. A configured
  directory that cannot be read logs an ERROR and keeps the tab off, so
  a reference page never takes the phone down. The page itself is
  rendered by the deployment from its dial plan, where the numbers and
  the names live.

### Changed

- **A call that is not answered says so, and offers the call back**
  (2026-12-28): the ended card no longer ends every unanswered call
  with "Ended" and a system phrase. It names the outcome in the
  person's words — "No answer · rang 0:58", "Busy", "Declined", "Missed
  call", "Cancelled", "Call failed" — with one reason line that says what
  happened and what
  to do ("No answer — nobody picked up.", "You hung up before the call
  connected.", "Number not found — check it and try again."), a plain
  **Call again** (or **Call back** for a missed caller) that rides the
  dial form like every click-to-dial button, and a quieter announcement:
  no answer, a busy line, a declined call and a missed call are outcomes,
  not faults. One mapping
  (`island/app/postcall.js` `callOutcome`) decides the state line, the
  reason and the tone, so they cannot disagree; the Reason header's
  Q.850 causes 18/19/20 and a 480 that follows a ring all read as no
  answer. The Calling and Ringing lines show the time since the dial
  ("Ringing · 0:23"), the tab title ticks the same line while an
  outbound call waits in a background tab ("● Ringing · 0:23"), the
  settled rows stack (call back and Close, then the note), and a call
  that never connected records no talk time in
  Recent calls or the CRM journal. The capture matrix gains the
  `call-no-answer` surface and shoots `call-ringing` as a real ring.
- **The ended card shows the wire's verdict beside its sentence**
  (2026-12-28): a mapped verdict used to hide the SIP status code and
  the Q.850 cause behind its canned sentence, and the SIP reason
  phrase was never read. The rejection now keeps what actually
  arrived (`island/app/calls.js` `onReject` captures the code, the
  reason phrase and the Q.850 cause) and the reason line appends it as
  quiet plain text — " · SIP 403 Rejected, Q.850 cause 21" after the
  sentence (`island/app/postcall.js` `rawVerdict` inside
  `showEndedReason`) — so "Call failed" can be told from a carrier's
  refusal without reading logs. The screen reader announces the
  sentence only, and the island's own 408 deadline sets no raw detail
  (no SIP line ever carried it).
- **Shared row and filter markup render from one home each** (2026-12-21):
  the dedup sweep completed the settings-group headings (`sectionHead`
  now also renders the account, push and snippets heads), moved the
  History filter selects onto `filterSelect`/`filterOptions` builders and
  both panels' search input onto `filterSearch`, and shared the thread
  row/rail avatar, timestamp and remote-name pieces, the contact
  identity block, the archived back link, the transcribe button, the fax
  status line and PDF download anchor (with the export link), and the
  select/options/input components in `filters.templ`. On the Go side
  `cqrs.listByArchived` and `cqrs.decodeThreadFact` became the one homes
  for the thread-list scan and the fold's decode-and-wrap. Rendered
  output is unchanged apart from whitespace-only text; the dedup
  baseline dropped from 109 to 101 accepted groups.
- **The keypad, section headings, table heads and composer controls
  render from one home each** (2026-12-20): the dedup sweep replaced the
  dial pad's twelve literal buttons with a data table and one loop, the
  settings-group headings with one `sectionHead` component (Admin ×7,
  Settings ×3, the rows-or-seam scaffold and the three error-degradable
  Admin inventories), the History and FreeSWITCH table header rows with
  a data-driven `tableHead`, and both composers' segment counter +
  AI-draft gate + submit tail with `composerFooter`. Rendered output is
  unchanged apart from whitespace-only text nodes inside flex
  containers; the remaining clone groups are ruled twins in the dedup
  registry.
- **The Google-Voice frame, built on Tailwind** (2026-12-19, owner
  ruling: "leverage templ-components and Tailwind to the max, write less
  of our own CSS"): the desktop shell is now an icon-over-caption rail
  that runs from the viewport's top, a top bar that carries search as a
  field and a round "+" (new call / new message, a native popover), and
  the phone column docked at the bottom of its track like a call panel.
  The icon rail is the default; the rail toggle widens it to labels from
  1200px up. Method: `tw.css.input` gained semantic `@theme` tokens
  (aliases of the app.css runtime tokens), the `desk` (901px) and `wide`
  (1200px) breakpoints and the shell-state variants `island-collapsed`,
  `rail-icon`, `rail-wide`; webphone's own markup rides Tailwind
  utilities now (class constants in `internal/web/views/shell_classes.go`),
  and every hand-written `app.css` rule moved into the CSS components
  layer, with the layer order declared at the top of the file (app.css
  loads before tw.css), so a utility always wins over legacy CSS and
  Tailwind's preflight never outranks it. The shell's legacy
  header, rail and navigation rules are gone (about 700 lines); what
  stays in `app.css` is the root-state-keyed column template. The
  palette's coarse-pointer icon button became the search field on every
  pointer. Visual proof: `scripts/ui-capture.py` desktop + mobile runs.
  Every restyle of an adopted component (the settings definition
  list, the empty states, the form controls, the focus ring, the skip
  link) moved with it into a component-overrides block at the end of
  `app.css`: the first cascade audit found the settings page 68px too
  wide on a phone and the empty states centered, because a library
  class outranks the components layer. The audit is now a permanent
  geometry pin of the capture harness (`JS_LOST_LEGACY_DECLARATIONS`,
  every surface), beside the overflow probe.
- **One home for a drawn call icon** (2026-12-19): the call icon
  store and the dial row's backspace button render their glyphs from
  one template component (`drawnGlyph` in `phone.templ`); the clone
  detector had flagged the two inline SVG snippets as a clone group.
- **Two phone-width fixes for the frame** (2026-12-20, found by the
  capture matrix with the new probe): the top bar overflowed by 20px as
  soon as two calls put the "on call · 2" badge beside the "+" button
  and the theme pill, so the theme control now shows only its mode word
  below 901px; and nine bottom-bar captions cannot fit a 375px phone, so
  only the ACTIVE entry shows its caption in a wider slot and the others
  are icons (the name stays in the accessible name). Both hold in German
  too ("Einstellungen", 81px).
- **The layout template's twins have one home each** (2026-12-19): the
  top bar's "new" popover renders from a two-entry data table, and a
  navigation entry's glyph and label are one component pair
  (`navIconSpan`, `navIconLabel`). The two glyph idioms that remain are
  ruled twins in the dedup registry.
- **Every navigation entry carries its name as a tooltip**
  (2026-12-19): the icon rail hides its labels, so each tab link's
  `title` names it for a pointer hover. The template change had been
  committed without regenerating the views, so the served page gained
  the tooltip only with the regeneration.
- **The changelog guard passes a whitespace-only change** (2026-12-19): a
  formatter's alignment in a product file changes no code path and owes
  no line. Before, a gofmt repair waited behind the guard until some real
  change moved the changelog, and main sat red on one unformatted file
  while the push that carried the fix was refused. A real change beside an
  alignment still fails, and only the real change is named.
- **The pre-push battery refuses a tree that outgrew a ceiling**
  (2026-12-19): its first gate runs the three `internal/arch` pins (the
  error-code registry, the package depth budget, the AGENTS.md size
  ceiling) instead of the registry test alone. A train that adds codes,
  grows a pinned package or adds rules had gone green through the battery
  and red on CI. Its docs gate judges through `nix develop` whenever nix
  is on PATH, because the host binary on PATH can disagree with the
  flake's pin.
- **`scripts/bump-preflight.sh` reads a bare version and names a 404**
  (2026-12-19): a version with or without the leading `v` both resolve
  now, and a version the proxy does not carry is reported as that instead
  of "proxy unreachable". Before, a bump pre-read called with go.mod-style
  short versions answered the offline warning and no train got a verdict.
- **Island call reports carry their provenance to the CRM**
  (2026-12-18): `POST /api/calls` sends `source: webphone` and
  `source_ref` (the island's key; a disposition correction uses
  `<call id>:<verdict>`), so a retry that outlives the local dedupe
  window journals nothing at the CRM. A failed CRM lookup now answers
  502 instead of passing for "no contact": before, every call during a
  CRM outage was dropped silently as an unknown number and its key
  recorded as delivered.
- **Voicemail row actions fit two lines at every width** (2026-12-08):
  the row grid gives the caller the flexible track and the actions a
  content-sized track capped at 16rem, and drops the actions under the
  caller below a 34rem tab column. Before, five actions around an
  unbounded caller name left the actions four or five wrapped lines on a
  desktop panel and, on a phone, a column narrower than one button: the
  actions left the panel and the page scrolled sideways. The German
  toggle labels are shortened to "Als gelesen" / "Als ungelesen" so the
  pair fits two lines.

- **Nine duplicated handler prologues and two templ widgets collapsed
  into their one-homes** (2026-12-17): the dedup-extraction train
  extracted the notes, post-call-agent, transcripts, dial-gate, fax
  and admin-thread scope prologues, the FCM sender pair, and the
  toast mutation tail into shared helpers (each with its contract
  test), retired the hand-written multi-error joins into
  `errwrap.Join`, and rebuilt the settings shortcuts list and the
  agent-audit/passkeys sections from a data table and one scaffold
  component. The 218 all-test clone groups were adjudicated as the
  standing test-fake/deliberate-parity classes and the detector's
  baseline re-recorded 113 → 110 (post-write check: 0 new). No
  behavior change — every extraction is proven by the suites or a
  byte-identical render diff.

### Fixed

- History and post-call notes now send pending edits when you leave the
  page before autosave runs.
- **A blind transfer no longer ends in a silent "Transferring…"**
  (2026-12-29): after the network's 2xx NOTIFY the call card stayed at
  "transferring" and nothing watched the transferred leg. The island now
  watches it through the call-history read (polls at 8 s and 30 s, the
  newest row to the transfer target): a non-normal hangup cause warns
  "The transferred call to <target> ended early: <cause sentence>
  (<TOKEN>)", a normal end clears quietly, and a refused NOTIFY returns
  the card to the live call. The attended transfer's "no second call"
  refusal now names the next step (dial the consult partner, wait for
  them to pick up, press Attended on either call to merge). 8 island
  tests (`transfer-followup.test.mjs`).
- **A ringing call is no longer cut off after 32 seconds** (2026-12-28):
  the island's own dial deadline treated "no answer yet" like a dead
  network and cancelled the INVITE at 32 s even while the far end's
  phone was ringing, so a call that was still being rung ended with
  "No answer in time." (the owner's call to Poland on 2026-12-28 was
  cut at exactly 32.0 s while it rang). The deadline now guards only a
  call that got no 180/183 at all (`calls.js` `NO_PROGRESS_MS`, 32 s);
  a ringing call is the user's to end, and a five-minute ring cap
  (`RING_CAP_MS`) only makes sure "Ringing" can never last forever.
- **An incoming external call names its caller, not the carrier's
  connection username** (2026-12-28): the banner read the From user
  part, so an outside caller was announced as "incoming call from
  artmannpbxtrial01". The island now derives the caller from the
  INVITE's `Remote-Party-ID`, then `P-Asserted-Identity`, then the
  From display name, then the user part (`island/app/connection.js`
  `callerIdentityOf`), and `callerDisplay` renders "Name (number)" for
  an unknown caller and the contact's name for a known one — in the
  banner, the assertive announce, the missed-call toast and the system
  notification's title. The number stays the E.164 the carrier header
  carries, so contacts, callbacks and history key on it exactly as
  before; internal extension-to-extension calls are unchanged.
- **Nix checks evaluate again after the nixpkgs lock bump**
  (2026-12-26): the lock's sphinx 9.2.0 is broken upstream and its
  derivation refuses evaluation, which dragged every NixOS test VM
  (they now set `documentation.enable = false`) and killed `nix develop`
  (the devshell's `bandit` moved to the top-level package whose closure
  evaluates), so `nix flake check` and the VM tests run again.

- **Long voicemail caller names wrap instead of truncating**
  (2026-12-18): the caller label's wrap rule was written with a child
  combinator and matched nothing, because the label sits inside the row's
  text column, so a long caller was cut to an ellipsis on desktop and the
  tail of the number, the part needed to call back, was hidden. The
  rule is a descendant selector now.

- **Error handling is fully classified without losing causes**
  (2026-12-17): family-neutral context and aggregation moved to
  `internal/errwrap`, the seam sentinels are coded errorfamily values
  (error registry updated), and the erraudit backlog is 0. The
  new-nixpkgs `go-licenses` devshell override and the always-reexec
  buildflow wrapper fix lychee/vulnix and the docs-gates toolchain split.
- **The ring tones no longer click, and a suspended page queues one
  ring burst instead of one per interval** (2026-12-16): Web Audio de-clicks
  nothing on `OscillatorNode.start`/`stop`, so every ringback and ring
  burst switched on and off at full amplitude. Each burst now rides a
  15 ms gain envelope and the oscillators stop after it reaches
  silence (a gain stage without automation keeps the plain level). The
  suspended-context case was worse than a click: the clock stands
  still, so every timer firing scheduled its burst onto the SAME
  instant and the first interaction fired them all at once — stacked
  oscillators made a blast out of a ring. While the context is
  suspended only the first burst is queued; the intervals that follow
  are dropped until the clock runs.
- **The quality panel names the negotiated codec and warns about the
  present, not the past** (2026-12-16): it printed the first audio
  codec in the stats report — every codec the far end OFFERED — instead
  of the one the stream runs, and its loss hint fired at a cumulative
  50 lost packets: a false alarm in every long call, silence in a short
  bad one. The codec is now read through the stream's `codecId`, and
  the hints are rate-based (the panel entry under Added).

- **The AI-drafts mode pill works again, and a refused change says why**
  (2026-12-11): the header pill, its reset chip and the `D` shortcut post
  `body` as the `URLSearchParams` OBJECT. The old code sent the object's
  `.toString()` — a string, which the browser labels `text/plain` — and a
  handler reading `FormValue` sees no form in a text body, so every click
  forwarded an EMPTY mode to the agent and died on its opaque
  `unknown mode ''` 400 (production journal, 2026-12-10 21:42Z: the only
  `/mode` POST in the retained journal, `agent mode … outcome=failed`).
  A sighted user saw nothing: the failure only touched the screen-reader
  live region. Now a refused change toasts the server's own sentence (the
  panel-error contract's `HX-Trigger`), a network failure toasts a
  generic line. Belt and braces behind it: the seam client refuses an
  empty mode before any wire call (`textagent.mode_empty`), the handler
  answers 422 with a translated sentence, and the test stub refuses
  unknown modes exactly like the real agent. The JS specs had pinned the
  body as a string — the bug itself; they now pin the object.
- **The island lint gate stays green under the newer oxlint** (2026-12-11):
  the tool now flags a variable that is only ever assigned, and live
  transcription kept one — a lag-streak counter nothing read (the
  once-per-streak toast rides its own flag). Removed; behaviour unchanged.
- **Voicemail recordings play in the browser again** (2026-12-10): the
  phone API mints a fresh signed streaming token on every message-list
  read, so each panel re-render carried a different recording URL; the
  panel morph synced it onto the audio element's `src`, which re-runs
  the media load and silences the clip. The player's own read receipt
  triggers exactly that swap, so every clip died at its first
  millisecond (prod journal: eight play attempts in fifteen seconds,
  each followed by the panel re-fetch). The URL now rides
  `data-vm-src` and the player is the only writer of `src`; a load
  failure re-sources only from a URL it has not tried. The workflow E2E
  fake now mints the token per response like the real API.
- **Voicemail row actions render in two honest lines at every width**
  (J-vm, 2026-12-10): the row's delete pill inherited the composer's
  `button.wp-danger` padding and font reset, rendering 44px beside 33px
  siblings; flex centering then parked the shorter buttons a few px
  lower, and the workflow-e2e actions probe counted that offset as an
  extra wrapped line — a fully-fitting 2-line layout read as 3. The
  row's danger mini now re-asserts `.wp-mini` sizing (scoped to row
  actions and thread rows), and the probe groups tops past the row gap
  so a height mismatch can never re-false-positive.
- **`scripts/audit-verify.sh` can no longer pass a claim off error
  text** (2026-12-10): a claim whose binary is absent SKIPs (env
  assignments before the command word are skipped when finding the
  binary), a failed command's output never feeds a claim, and the
  count is a clean single-number output or the non-empty line count —
  never the largest number in the text (line numbers and version
  banners lie; four go-speaking claims false-passed off "command not
  found" prose). `--self-test` pins all of it on fixture reports.
- **`scripts/citation-sweep.py` no longer fails the advisory lane on
  the CI runner** (2026-12-10): cites resolvable only through the
  fleet checkout root are NO-FLEET-ROOT (counted, printed, never
  exit-gating) when that root is absent, while checkout-resolvable
  cites keep full strictness; self-tested.

- **Two dead `cqrs-lint` suppressions removed and the flight-recorder
  5xx sentinel rebuilt as `errors.New`** (2026-12-09): the `C009`
  directives in the auth-mapping and asset-embed boot panics suppressed
  nothing under either analyzer (proven in a scratch worktree), and the
  sentinel swap is behavior-neutral while clearing `D006`; the
  standalone analyzer's new `F033` (derive the catalog) is declined by
  a per-site directive because the catalog is seam-only by ruling.
- **`cqrs.Domain` carries `DomainConfig.QueryAudit`** (the go-cqrs-lite
  system v4.19 field the 2026-11-27 deps train brought in): the merge
  treats it as a single-owner field (two decls naming different audit
  levels panic at composition, DO-1), and `TestDomainMergeCarriesEveryField`
  now sets `query.AuditMetadata` in one decl so the carriage is pinned —
  the field-scan test had been failing on the never-run backlog CI only saw
  after the 2026-12-09 push.
- **The fleet-audit rot lane verifies again** (2026-12-09): the watch
  lane now installs ripgrep (ubuntu-latest stopped shipping it — every
  rg claim died as `command not found`, which the harness's
  largest-number extraction reported as `got 70`, reding all 23 reports
  at once, issues #268–#290), and the fleet-checkout verify commands in
  five reports moved to the `../<lib>` sibling form the harness skips
  when absent. Ten genuinely rotted claims were re-adjudicated in place
  (go-appkit ×7 — including the sharpened re-rule trigger FIRING on
  v0.14.0; go-datastar; go-health; go-retry) and the full replay is
  127/127 green. The same lane now also installs Go (`actions/setup-go`,
  `go-version-file: go.mod`) because four further claims speak go
  (`go mod graph` plus three `go test` pin tests) and were false-passing
  on command-not-found the same way; the go-sqlitestore graph claim
  dropped its host-only `nix develop -c` prefix so the runner executes it
  for real.
- **The docs battery judges with the pinned toolchain** (2026-12-09): a
  bare-shell run of `scripts/docs-gates.sh` (as the pre-push battery
  does) resolved the HOST `docs-gates` binary — a different instrument
  that reds where the devshell's pinned binary passes; the wrapper now
  re-enters `nix develop` outside the devshell so push-time and CI-time
  verdicts agree.
- **The nav group label has one home** (2026-12-09): the phone group's
  hidden label line duplicated the nav loop's in `layout.templ` (the
  clone that redded the dup gate on `7fac412a`); a `navGroupLabel`
  templ component now owns the markup, rendered bytes unchanged.

### Added

- **The phone API is served natively: no upstream, no proxy**
  (2026-12-19). The webphone read voicemail, call history and reports
  through the telephony stack's Python phone API (`phone_api_url`),
  latterly through the `/phone-api/*` reverse proxy with the session's
  Basic credentials. It now reads FreeSWITCH directly: the event socket
  answers the login password proof and the voicemail writes
  (`user_data`, `vm_read`, `vm_delete`), `voicemail_default.db` (bound
  read-only) answers the mailbox lists and counts, and `Master.csv`
  answers the history and report rows. Routes, status codes and JSON
  bodies are unchanged, so the island's panels work as before. The new
  `phone_api` block is all-or-nothing (`esl_host` `127.0.0.1`,
  `esl_port` `8021`, `esl_password_file`, `domain`, `voicemail_db`,
  `cdr_file`, `fs_root`, optional `recordings_dir` and
  `recording_url_prefix`); `phone_api_url` is retired and fails the
  boot with a verdict naming the block instead of being ignored. The
  event-socket client speaks the wire of captured FreeSWITCH 1.11.1
  exchanges (`internal/pbx/pbxtest` replays them for the tests, and the
  browser E2E runs a stand-in of the same wire), and every
  refusal is a classified error code (`pbx.esl.*`, `pbx.voicemail_db.*`,
  `pbx.cdr.*`). The recording URL carries no streaming token any more
  (the session is the door), so a panel re-fetch can no longer change a
  playing element's URL.

- **HD voice: the Opus uplink runs on a 64 kbps budget instead of
  30–32** (2026-12-16): Chrome caps an audio-only call's Opus send at
  32 kbps, and FreeSWITCH's own offers ask for 30 (a compiled
  `mod_opus` default), so the browser leg was the narrowest link of an
  otherwise wideband call. The new `hdvoice.js` is a sip.js description
  modifier that pins `maxaveragebitrate=64000` on the Opus line of
  every offer and answer of a dialog — the browser's own and the PBX's
  — through one media-ask home (`sessionMediaOptions`) shared by the
  dial and the answer. Measured in Chromium 159 in both roles:
  `targetBitrate` 32000 → 64000, 43 → 76 kbps on the wire. Safe toward
  the PBX by source: FreeSWITCH keeps no receive-side bitrate cap and
  every Opus decoder accepts any Opus stream. The spec-clean completion
  is the PBX advertising 64 kbps itself (a stack TODO). Research, the
  rejected levers and the stack-side ones:
  `docs/research/2026-12-16_audio-quality-research.md`.
- **The connection-quality panel reads the last ten seconds, not the
  whole call** (2026-12-16): a new quality line shows loss in, loss out
  (the PBX's own receiver reports), the share of synthesized audio,
  jitter and buffer depth over a sliding 10 s window, beside the
  negotiated codec and the in/out bitrate on the audio line. Hints
  (English and German) fire on the RATE — at least 2 % loss or
  synthesis inside a window of at least 5 s, 300 ms round trip, a
  non-Opus codec — and the first poll prints "—" for every rate
  instead of a zero that would read as measured and fine. The PBX's
  receiver reports can arrive seconds into the call, so the out-rate is
  measured from the first sample that carries them (running the shipped
  module over a live Chromium pair caught an earlier sample without
  them voiding that rate for the whole window).

- **Digit keys send tones in a live call** (2026-12-10): `0`–`9`, `*`
  and `#` on the physical keyboard send DTMF while the focused call is
  up (the same INFO door as the on-screen keypad), and stay the
  browser's keys otherwise. An IVR that says "press 1" was unanswerable
  from the keyboard. Listed in the shortcut help.
- **The desktop sidebar leads with a dedicated Phone area** (2026-12-09):
  the rail's first group is `Phone` with a `Dial pad` entry (`#wp-nav-phone-open`,
  en/de) that brings a collapsed phone panel back and puts the caret in the
  dial field, and carries the live-call count as its badge. It is a view
  control, not a route, so the island never reloads; the phone-width bottom
  bar keeps its own Phone tab.

- **A second, hourly detector watches main** (2026-12-08, issue #355): the
  `*/15` observer was the only thing watching main, so every failure mode it
  ever had (listing pagination, workflow-name misreads, search-index lag, its
  own runs crowding the listing) silently disabled detection — main sat red
  ~32h in 2026-11-22..24 with no tracker issue. `scripts/red-window-persist.sh`
  (`.github/workflows/red-window.yml`, hourly at :23) shares no reader code, no
  cadence and no dedup with it: it resolves the CI workflow to its workflow ID
  and reads the latest CONCLUDED run of that ID on main through the runs API —
  a green observer row cannot answer for it, and a foreign workflow id is a
  loud reader error rather than a verdict. Nothing open naming the run means it
  files one; past the 4h bar it comments once per bar-sized bucket whether or
  not the run is already tracked, because a long red window is itself the
  signal. Dedup reads the run id out of open issue titles AND bodies through
  the LIST api, never the lagging search index. Verdicts stay advisory (exit 0
  — the issue is the signal), while a broken reader or a failed tracker write
  exits 3/4 so the lane pages instead of passing silently. `--self-test` pins
  18 decision-core checks.
- **A git hook guards every manual push**: `.githooks/pre-push` runs the
  six-gate battery (`scripts/pre-push-gates.sh`) before anything leaves the
  machine and refuses the push while a gate is red; `git push --no-verify`
  bypasses it once. The battery judges the pushed commit in a detached
  worktree whenever the shared working tree is dirty, re-runs inside `nix
  develop` when the Go toolchain is missing, warns when `core.hooksPath`
  is unset, and `scripts/pre-push-guard-selftest.sh` proves all of it.
- **Fix commits are one printable number**: `scripts/bug-census.sh
  --since=<date>` counts fix-type commits per ISO week and splits them into
  tooling and other, the bug-rate figure the halving plan is graded on.
- **The CRM context strip shows won deals too**: the conversation strip and
  the live-call panel (which share the markup) render the contact's
  closed-won deals under a "Won deal" label after the open ones, with a
  muted "+N won" tail for the overflow, fed by the CRM's new `won_deals`
  and `won_deal_count` fields; an older CRM that omits them renders the
  strip exactly as before.
- **The Voicemail tab has a real read state**: each row carries a toggle
  whose label names the state it will set ("Mark read" / "Mark unread"),
  an unread row shows a "New" chip, and a "Mark all read" button sits in
  the count line exactly while an unread message exists (it reports a
  partial verdict, "1 of 2 messages marked read", when the PBX refuses
  one).
- **Playing a message marks it read on the PBX**: the browser POSTs the
  read through the server on the first `playing` event, and the row
  styling, the chip, the toggle label and the nav badge follow only a
  confirmed answer (one honest toast when the write fails). Listening in
  the browser used to never clear the message-waiting lamp on the desk
  phones.

- **Receiver retry state is one object**: each chat receiver loop owns a
  `chatloop.Ladder` (its retry attempts and delay cap) instead of
  threading an attempt counter through every failure branch; a rejected
  lane still stops loudly and a failed round still waits out the same
  jittered delay.
- **Chat receiver loops are supervised**: the matrix and signal
  receivers run under one `chatloop.Supervisor` — the container's
  shutdown waits for them (own cancellation, bounded) and the health
  probe carries a non-critical `chat-loops` leg that names a lane which
  exited while the app lived, instead of one Error line — and `/healthz`
  carries the same leg when a lane is configured, so the stack's health
  timer pages on a dead intake lane (calls keep working).
- **Identity wiring lives in `internal/authwiring`**: the passkey, SSO
  and admin config adapters moved out of the composition root, and the
  push-device registry adapter moved home to `internal/readmodels`
  (same behavior; the composition root's depth pin fell 2010 → 1945
  after R6 and to 1925 with the registry move).
- **A failed boot releases what it opened**: when the composition
  root dies mid-build (a half-constructed container, a journal that
  composed and then failed), every service and handle opened so far is
  shut down on the way out, so a restart loop never accumulates file
  descriptors.
- **The DI audit journal records health batches**: with
  `DO_AUDITLOG_ENABLED=1`, every container health check (the dashboard's
  batches, `/livez`, `/startupz`) lands as a `health_check` debug line;
  off, nothing is written.
- **A stuck health check cannot park a probe batch**: services whose
  health check ignores its context are abandoned after 2 s on the
  injector path (the dashboard's batches, `/livez`, `/startupz`), a
  sibling of the bound `/healthz` already kept per named check.
- **The journal gates readiness**: `/healthz` carries a `cqrs` leg and
  `/startupz` holds until the journal's engine answers, so a broken
  journal is a 503 the stack's health timer reports instead of a green
  probe over a phone that cannot send, receive or note.
- **Call notes snapshot their owner stream**: the call-notes aggregate
  now declares the thread aggregate's snapshot strategy, so a note save folds
  a snapshot plus a short tail instead of re-decoding every note event the
  owner ever wrote (measured 94.6 s per 2 000 saves before; the note suite
  runs 201 saves in under a second now).
- **Lines are phone numbers (Track A)**: `auth.users` accounts declare
  their lines by NUMBER (`numbers: ["+49 …"]`, resolved through
  `identities` at load; `extensions` is deprecated with a boot warning
  and the two keys never mix on one account); the break-glass login takes
  the number as well as the extension; the header, Settings' "My
  account", the island line switcher and the admin chips show the number
  alone; the Admin tab gains the "FreeSWITCH lines" table — the one
  place a PBX extension is shown (number, extension, owner, password
  file provisioned). One number on two extensions refuses the boot.
- **Login by number is a tested journey**: the smoke's `numberlogin`
  scenario signs in by formatted, unspaced and plus-less number and
  proves a duplicate number refuses the boot; the workflow E2E logs the
  browser in by number through `/login`; a server test renders every
  signed-in surface and refuses a visible extension for a number-bearing
  line. The login door's number index is built once at boot.
- **Call-state surfaces in the visual harness**: `ui-capture.py` shoots
  eight live call states (ringing, established, keypad, transfer, dock,
  ended, incoming, incoming queue) through the booted island itself, and
  every strict run now pins geometry (no horizontal overflow; call keys
  and controls sized), which caught the ASR transcript tools starving
  the call card's icon keys and the mobile header overflowing at 390px.
- **Route listing**: `GET /endpoints` answers every pattern the mux
  serves (JSON or an HTML table by `Accept`). Each registration now
  mounts and records itself through one declaration (`routeTable` over
  `httputil/endpoints`), so the listing cannot drift from the code; it is
  loopback-only like the other machine surfaces.
- **DI audit plugin**: the composition root's container runs with the
  `samber-do-auditlog` hooks. OFF unless `DO_AUDITLOG_ENABLED` is set;
  on, every container registration, invocation and shutdown journals a
  debug line and a failed one a warning (bounded to 4096 events).
- **Microphone picker**: the phone island's audio-devices popover now
  carries a microphone choice beside the speaker one (hidden until a
  physical input exists). The pick is remembered per device and applies
  from the next call; the popover says so while a call is up.
- **Ringing dims the shell**: `html.wp-incoming-focus` had been set for
  weeks without a single rule reading it, so the documented "the page
  recedes while the phone rings" never rendered. It does now.
- **One icon sheet for the call surface**: `phone.templ` renders the
  call controls' glyphs ONCE from the templ-components icons package into
  a hidden `#wp-call-icons` sheet; the island clones them, so the
  library's paths are the only source (no hand-copied twins in JS).

- **Native-shell sign-in handoff (the Android call shell's Pocket ID
  login)**: a native shell cannot finish the OIDC dance inside an
  embedded WebView — Pocket ID is passkey-only and a WebView's WebAuthn
  origin is the app's, not the web's — so the shell now hands the dance
  to the system browser and the server hands the finished sign-in back.
  `GET /api/auth/oauth2/shell` advertises the contract (204; a server
  that predates it keeps answering 404), `begin?shell=android&app_state=
  …&proof=…` marks the attempt, the callback answers a one-time ticket
  at the shell's return address (`cloud.larsartmann.webphone://auth/
  finish`) instead of a session cookie, and `GET /api/auth/oauth2/finish`
  redeems it: single use, five minutes, bound to the proof only the
  shell holds (a rogue app that catches the return link gets nothing)
  and refused to any request without the `X-WebPhone-Shell` header (a
  cross-site page cannot spend a ticket). A plain browser sign-in is
  byte-identical. The ledger is in memory (`internal/sso/handoff`); a
  server restart voids pending handoffs and the shell lands on the
  login card's own "attempt expired" sentence. Error codes
  `sso.handoff.{request,ticket,proof,entropy}`.
  The wire names (the probe, begin and finish paths, the query
  parameters, both headers and the literal return link) are rendered
  into `docs/contracts/wire/sso-handoff.json`, which the Android shell
  vendors and decodes, so a renamed name fails a local test on whichever
  side moved second.

### Changed

- **The device check proves the microphone a call will open, and says
  what the browser applied to it** (2026-12-16): it used to ask for
  `audio: true` — the browser's default device — while a call opens the
  owner's PICKED one, so the check could pass and the call still fail.
  It now acquires with the call's own constraints (`micConstraints()`),
  logs the applied track settings (sample rate, channels, echo / noise /
  gain / voice-isolation flags), and a stale pick fails with a sentence
  naming where to pick again.

- **The module-graph vendor hash is re-pinned (2026-12-16)**: the
  2026-12-15 go.sum checksum recording changed the module graph's
  content and landed without a CI run, so the first build of the
  recorded tree red on the stale pin. The pin now names the fresh
  download set (CI's `got:` value, reproduced by the local
  `.#webphone.goModules` build). No module version changes; `go mod
  verify` keeps resolving the same tree.
- **The journal boot and dispatch idioms have one home each (2026-12-16)**:
  the five companion boots (`NewThreadsSystem`, `NewCoreSystem`,
  `NewFaxesSystem`, `NewEnrollSystem`, `NewContactsSystem`) shared a
  verbatim body — test-backoff append, system construction, `Start`,
  close-on-failed-start — and the three stream-key dispatchers shared the
  traced build + dispatch tail. Both now ride `cqrs.bootSystem` +
  `cqrs.testBackoff` and `cqrs.dispatchTraced`; the seven test harnesses
  and the `internal/fax` harness ride the same homes. Behavior-
  preserving: every error code stays at its constructor site (the
  registry is untouched), and a failed boot's wrap message now says
  "boot <what> at %s" for both the construct and the start phase
  (nothing pinned the split). Leaves the dedup detector with zero
  actionable clone groups at `-t 5` type-aware.
- **The voicemail nudge is quiet for reads that change nothing**: the
  `/phone-api` proxy publishes the `voicemail` SSE nudge for the
  message-list read and for every write; the summary count probe and the
  audio stream stay silent (every audio range fetch used to re-render
  the open panel).
- **The new read routes ride the hook-grade templ rate-limit bucket**:
  `POST /voicemail/read` (desired state `read=1|0`, a retry re-asserts
  instead of toggling past its goal) and `POST /voicemail/read-all`
  answer an htmx request with the re-rendered panel and a plain fetch
  with a terse 204, so nothing swaps mid-playback.

- **CI stops doing the same work several times (2026-12-05)**: superseded
  pull-request runs are cancelled (main pushes never are, so every commit
  keeps a readable CI verdict), the live smoke and the browser journeys
  wait for the build instead of each failing separately when a rev does
  not compile, and the duplicate package build left the fast-checks job.
  The browser lane and the smoke now take their toolchain from this
  flake's locked nixpkgs (`nix run .#workflow-e2e`, python3 in the `ci`
  shell) instead of the floating registry nixpkgs, so a driver or
  interpreter can no longer move under a commit that changed no input.
- **A healthy CRM is asked less often**: a successful CRM health probe is
  remembered for 10 s, so the dashboard's once-a-second batches cost the
  CRM one request per memo period instead of one per second. Failures
  are never remembered; a revoked token now shows on `/healthz` at the
  first read after the memo expires (at most 10 s) instead of instantly.
- **Command dispatch is hardened (2026-12-02 leverage train, T05-T07)**:
  every dispatched command rides the library's recovery (a panicking
  handler is a failed dispatch, never a dead worker), a transient-only
  retry ladder (`errorfamily.IsRetryable`; a poison command dead-letters
  with a greppable WARN) and a durable idempotency guard over the
  `command_idem` dedup collection (1h TTL, swept with the hook windows).
  A command carrying `webphone.idempotency_key` metadata replays as a
  duplicate instead of running twice; no producer sends the key yet.
- **Optional CQRS tracing and metrics (2026-12-02 leverage train,
  T08-T10)**: `observability.otel.mode: stdout` exports CQRS spans to
  stderr and `observability.prometheus.enable: true` appends the
  library's `cqrs_operation_*` families (command, event, publish; labeled
  by operation kind, type and status only — the aggregates-only
  /metrics doctrine is pinned on them) to `/metrics`. Both default off
  and the off shape is byte-identical; providers are never registered
  globally.
- **One SQLite deployment literal (T15)**: the eleven aggregate decls
  build their engine through `cqrs.SQLiteDeployment(dsn)`; the per-decl
  engine blocks are gone.
- **Journal events carry declared schemas (2026-12-02 leverage train,
  T01+T02+T03)**: `cqrs.Domain` now merges every `DomainConfig` field
  (queries, timers, evolutions, middleware, shutdown edges concatenate or
  chain; flags OR; a decoder or checkpoint store named by two decls panics
  at composition), and all 30 journal event types across the 11 aggregates
  declare their payload contract (`journalSchemaVersion` 1) with the wire
  name derived from the Go type, validated by the library's own
  `schema.Declare` at every composition. The declarations are deliberately
  NOT armed on the event store yet: at system v4.19 a declared schema
  decorates the store and the trim surfaces (the GDPR erasure arm) only
  accept the raw engine adapter; arming waits on the upstream trim fix.
  go-cqrs-lite pins moved again, to the 2026-11-24 batch on top of the
  engine wave ("Dependency bump train 1" below): system v4.19.1, otel
  v4.5.5, commandlifecycle v4.3.2, schema v4.7.2, and prometheus/v4 +
  systemscenario/v4 joined as direct modules.
- **The call surface speaks the shell's language (2026-12-02 rebuild)**:
  the call card is a first-class shell citizen instead of an island-only
  block — the peer renders as the shell's `.wp-avatar` with the contact
  name over the formatted number and a direction glyph; every in-call
  action is an icon key with a label (Mute, Keypad, Transfer, Hold, End as
  the one filled key; setup and teardown show End alone); the keypad opens
  as a sheet INSIDE the focused card and the transfer row is a styled
  destination field with its Blind/Attended pair; per-call volume moved to
  a quiet footer. The incoming call is a document-level takeover banner
  above every surface (large avatar, filled Accept, quiet Reject, queued
  callers as slots with their own keys). Speaker and microphone live in
  one native-Popover devices panel. Outbound setup now says "Calling"
  until the far end rings ("Ringing" on 180 progress). Island classes
  renamed to the `wp-call-*` namespace (ids and `.call-card` unchanged):
  `controls`, `call-state`, `target`, `incoming`, `incoming-slot`. The
  island column sizes to its parent (`contain: inline-size`), so a long
  caller list or a wide chip row wraps instead of pushing the phone past
  a narrow viewport, and the card's keys step down below 360px. With the
  ASR seam on, the transcript tools (Transcribe, Copy, Clear) moved onto
  the captions strip's head: in the key row their text widths starved
  the five icon keys down to zero width. On phone-width viewports the
  header no longer scrolls sideways: the identity pill truncates and the
  header's padding and gaps tighten.
- **Commands carry their request's tracing metadata**: every command the
  journal world dispatches (threads, faxes, dial windows and the other
  owner-keyed aggregates) is stamped with the request id and correlation id
  of the HTTP request that caused it, so journal and audit surfaces can tie
  a command back to its request. `cqrs-lint` config: the feature profile is
  pinned, twelve structurally inapplicable scorecard modules are recorded as
  auditable waivers, and the owner-policy locked rules F003/F004/F005/F007
  are enabled and kept visible instead of disabled.
- **One stylesheet for the whole product**: the phone island's own
  stylesheet (`/assets/island/style.css`) is merged into `app.css` as
  its `PHONE ISLAND` section. The duplicated token block (previously
  mirrored and held in sync by a test), the duplicated reduced-motion
  guard and the island-only tokens (`--led`, `--key`, `--key-down`,
  `--danger-strong`) now have one home; the `/enroll` page links
  `app.css`. The generic island classes keep their `.island` scoping
  (the "CSS review sweep" bullet below) and the theme blocks carry
  the full set including the island's (`TestCSSThemeBlocksCarryTheFullSet`).
  The island's DOM, modules and served bytes are unchanged — only where
  its CSS lives.
- **The watch lane replays the fleet-audit verify blocks (pareto
  T05)**: a new `audit-red-watch.sh` observer runs `audit-verify.sh` on
  the */15 schedule, so a rotted verify claim in `docs/review/libs/`
  is caught the day it breaks instead of at the next manual sweep — one
  tracker issue per failing report (exact-title dedup on the LIST api),
  with a tip-unchanged skip that reuses the watch lane's own run
  history (same HEAD with a prior green audit step skips the replay).
  The four missed red windows got their structural answer filed as the
  pma detection-lane ask (projects-management-automation#355).

- **Deps train: the cqrs-htmx family + templ-components v1.27.2 (pareto
  T08)**: cqrs-htmx root v4.18.1→v4.19.0, usermgmt v4.20.0→v4.21.0,
  the login-door module →v4.19.0, the identity model →v4.18.0, the id
  library →v0.8.0 (zero-API), templ v0.3.1100→v0.3.1118
  (family-required; views regenerated byte-identical; the CLI-paired
  follow-up is the "Dependency bump train 2" bullet below), plus the
  pre-adjudicated ride-alongs: templ-components →v1.27.2 — the library
  renamed its palette blue-* → accent-*, so the tw.css/login.css green
  remap gained the mirrored accent-* shades — and go-datastar/static
  v0.8.0 (indirect). New upstream API is additive; webphone's import
  sites unchanged. The gate's crypto/sha1 arrival is dispositioned as a
  reasoned library-policy skip (coturn TURN REST credentials are
  HMAC-SHA1 by protocol; upstream ask filed).
- **`faxCopyKeys` — the fax capability copy-key mapping is ONE home
  (dedup sweep)**: the panel-subtitle and empty-state key switches
  (`faxSubtitleKey`/`faxEmptyKey`) were structural twins differing only
  in the key-family prefix, so a capability-axis change had to land in
  both. One switch now derives both families in lockstep; rendered
  bytes unchanged (pinned by the fax capability tests in all four
  states × both languages).
- **`scripts/citation-sweep.py` — fleet-libs citation sweep (pareto T10)**:
  every `file:line` cite in docs/review/libs/*.md re-resolved against the
  tree (checkout-relative, absolute, `<lib>/`-qualified against ~/projects with
  unique-suffix fallback, unique-basename; `-`/en-dash ranges); classes
  OK / OUT-OF-RANGE / MISSING / AMBIGUOUS / UNKNOWN, `--self-test` proves
  every class fires. First run surfaced 16 bad cites, all fixed: the
  templ-components `.wp-error` pins (391→422, 206→208, 251→173), the
  go-idempotency library cite qualified, four basename-ambiguous cites
  made directory-qualified, six `internal/`-truncated paths completed,
  and go-atomic-write's "four Save call sites" corrected to five (the
  2026-11-19 retry-owns-its-copy fix); rides as an advisory tail in
  `scripts/audit-verify.sh`, never gating its exit.
- **fleet-tags.sh: the no-v heading blind spot closed and silent skips
  made honest (00-52 §f 13/25, pareto T09)**: the version regex demanded a
  v-prefixed heading, silently skipping 20 of the 24 fleet checkouts whose
  CHANGELOGs write `## [1.2.3]`; the script now accepts the optional v,
  excludes vendored CHANGELOGs, ends every sweep with a tally line (swept
  vs skipped and why; a failed ls-remote is a SKIP, not a phantom untagged
  verdict) and pins 6 self-test cases; the fixed re-sweep of all 24
  checkouts and 53 CHANGELOGs found no real missing tags (go-cqrs-lite
  root v4.14.1 is a release-train heading artifact).
- **release.sh `--resume-tail` + wait-for-drain load gate**: a stalled
  post-tag tail no longer re-pays ~25 min of gates — `--resume-tail`
  skips steps 1-5 (the tag on origin is the evidence; HEAD must BE the
  tag commit) and runs only lychee/stack/aarch64/gh release; the step-7
  load gate now polls every 30s until the 1-min average drops below the
  bar (30-min cap, `WEBPHONE_RELEASE_LOAD_WAIT_SECS`) instead of failing
  on a single sample taken inside the gates' own load residual (both
  §e-1/§e-2 of the 2026-11-21 19:50 report; runbook updated).
- **Dependency bump train 4 — small SDKs ×5**: httputil v1.9.0 (additive
  `Capabilities.Pusher`), go-paperless v0.5.3, go-idempotency
  v0.3.2→v0.6.0 (test-side pin; the contract suite over the journal
  dedup window stays TimingScale 5 — v0.6.0's `WithClock` is
  MemoryStore-only and cannot reach the metaengine window, ask filed as
  go-idempotency#15), nanoid v1.67.0 (+prng-chacha/aes-ctr-drbg rides),
  golang.org/x/oauth2 v0.38.0. Full suite green; contract suite 3×
  green under `-race`; vendorHash re-pinned and proven by the package
  build.
- **Dependency bump train 3 — modernc.org/sqlite v1.62.0** (libc
  v1.80.1 rides): the pure-Go SQLite driver under both journals. Full
  suite 37/37 green; vendorHash re-pinned and proven by the package
  build, the aarch64 cross-build, and the backup-drill check.
- **Dependency bump train 2 — templ v0.3.1118, CLI-paired**: the
  library, the devshell compiler pin (rev + version + the CLI's own
  vendorHash), and the 16 regenerated views move together — the
  committed codegen always comes from the same compiler the library
  pins. Full suite 37/37 green; both the `.#templ` package and
  `.#webphone` build green on the re-pinned hashes.
- **Dependency bump train 1 — the go-cqrs-lite engine wave**:
  `system` v4.18.0→v4.19.0, `metaengine` v4.23.0→v4.26.0 (the RawQuery
  crash-loop fix's wave), `metaengine/sqliteengine` v4.8.0→v4.9.1.
  Full suite 37/37 green on the wave; vendorHash re-pinned from the FOD
  probe and proven by a real package build.
- **`catalog/v4` rides v4.16.1**: the event-catalog module moved
  v4.15.0→v4.16.0 (2026-12-03) and on to v4.16.1 (2026-12-04); no
  catalog import site, wire contract or catalog render changed with
  either hop.
- **Typed feed maps at the config boundary (F7)**: `identities` keys
  and `matrix.owner`/`signal.owner` decode as `domain.Extension` — a
  strict parse-at-decode door where a sanitizable-but-unnormalized
  spelling ("10 01") fails the boot AT LOAD instead of silently
  missing its lookup later. The DID join rides the parsed value
  end-to-end (config → authmap → admin inventory → self-send guard),
  so no raw-vs-parsed spelling can disagree; the old validate-loop and
  admin re-validation are deleted. Wire and stored bytes unchanged.

### Fixed

- **Live updates really morph now**: the live-update surfaces have declared
  `hx-swap="morph:innerHTML"` (idiomorph) since 2026-09-18 so a re-render
  keeps stateful nodes such as a playing voicemail alive, but htmx 2
  applies a `morph:*` swap style only when the `morph` extension is
  enabled through `hx-ext` on the element or an ancestor — the extension
  was served and registered by `/htmx-ext.js` yet `hx-ext` named only
  `sse`, so every "morph" silently fell back to a plain `innerHTML`
  replacement and re-created the whole panel on every nudge, and a
  voicemail stopped playing at its first re-render (the read-state train
  made that nudge land right at playback start, which exposed it). The
  shell root now opts into `morph` too, in the server render
  (`layout.templ`) AND in the island's `connectLiveUpdates`, which
  replaces the attribute at runtime for client-side sessions; a
  served-bytes test (`TestEveryPrefixedSwapStyleHasItsExtensionEnabled`)
  pins every prefixed swap style to an enabled extension at both sites.

- **The Voicemail count spoke a key the phone API never sent**: the
  summary decoder read `old` while the stack has answered `saved` since
  its API was born, so the tab showed "0 saved" against every real PBX
  for eleven weeks while every test fake echoed the decoder's spelling.
  The decoder reads `saved`, and a wire-contract fixture captured from
  the stack's routes (`internal/pbx/testdata/phone_api_voicemail.json`)
  pins summary, messages, read, unread and delete.
- **The German delete toast says what was deleted**: it said "Mailbox
  gelöscht." ("mailbox deleted") for one removed message; it now names
  the message ("Mailbox-Nachricht gelöscht.").
- **The speed label survives a panel morph**: the player re-asserts it
  from the audio element's actual playback rate (it used to reset to
  "1×" while the rate stayed where the user set it).

- **A failed boot closes the flight recorder it built**: the
  recorder lives outside the container, so the failed-build defer
  now releases it itself (journaled at debug level) instead of leaking
  its handle for the life of the process.
- **The audit replay survives a CI checkout**: `scripts/audit-verify.sh`
  now skips (and counts) verify commands that name a sibling checkout
  CI does not have, instead of failing them; the tally line reads
  `N passed, N failed, N skipped of N`.
- **The audit watcher no longer crashes on a red replay**:
  `scripts/audit-red-watch.sh` reads the failing report names from the
  harness's own `=> FAIL` list, so a failing report files one issue
  instead of dying under `set -eo pipefail`.
- **The templ package hash is its own again**: a daemon repair had
  pasted the webphone module hash into the templ package's `vendorHash`,
  which reddened every build job.
- **A phone without a CRM reads green, and a phone with one probes it
  once**: the CRM client, its resolver and the named alias were all
  registered as separate probe rows, so a zero-config deployment showed two
  `crm not configured` warnings on a healthy system and a configured one
  hit the CRM three times per probe batch. The seam is now one row named
  `crm`, present only when configured, costing one authenticated request
  per batch; the never-read push-fanout and unnamed speech-to-text rows
  are gone with it.
- **The journal health verdict no longer fails on a quiet phone**: the
  leg read a projection worker's "lag" — the time since its last
  processed event — as staleness, so any system idle for 30 seconds was
  one promotion away from a false alarm. The verdict now fails only on a
  worker that exhausted its restart budget or a broken engine (pinned
  against every other worker status).

- **The light theme dims overlays with its own scrim**: `--scrim` had one
  (dark) value, so the palette, the lightbox and the dialog backdrop on
  the light theme washed a 62% near-black over a white page; the light
  blocks now carry a 40% ink wash. In the same token pass the soft
  accent/danger fills follow their accent (`color-mix`), the micro type
  sizes ride `--text-2xs`/`--text-3xs`, the keypad keycap literals are
  tokens, every island rule (the `wp-` ones included) sits under
  `.island` (pinned over the island section only), the call-dock chips
  share the shell's avatar hue grammar, the library's target-less skip
  link is hidden, and the workflow browser E2E asserts the island scope
  through computed styles (`J11`).

- **`export-legacy` reports a failed write**: the contacts-check report
  ignored every write error on its way to stdout; one failed write now
  fails the check instead of printing a truncated verdict.

- **`ci-verdict.sh` pages past the watch-lane flood**: the CI verdict now
  walks every `actions/runs?head_sha=` page until `total_count` is covered
  (capped, greppable rc 3), so a RED tip whose CI run slid off the
  watch-filled page 1 no longer reads NO-RUN (`10327ed8`: was rc 1, now
  rc 2).

- **`ci-verdict.sh` answers NO-RUN for a sha with zero workflow runs**: the
  paging rewrite left a page's stats line in the row list whenever a page
  held no runs, so an unpushed commit (or the window before CI creates its
  run) crashed the verdict with a traceback and rc 3 instead of the
  documented rc 1; the self-test now pins the zero-run page.

- **`export-legacy` tolerates a concurrent writer**: the legacy dump
  handle now carries `busy_timeout(5000)` like every other sqlite
  handle in the repo, so a momentary write lock on a live database
  waits instead of failing the dump with "database is locked"
  (pinned by `TestExportLegacyWaitsOutAHeldWriteLock`; the handle
  stays WAL-free and inert per the §5 design memo).
- **release.sh evals the tree at step 1 before burning gate cycles**:
  a `nix flake check --no-build` precondition now fails an eval-red
  main immediately — previously such a tree passed every step-1 check
  and cost a full buildflow cycle before step 4 caught it.
- **CSS review sweep (shell + island stylesheets)**: every generic
  island selector (`.card`, `.badge`, `.hint`, `.status`, `.toast`, the
  `primary`/`ghost`/`small` keys, ~96 selectors) is now scoped under
  `.island`, so the phone's look can no longer leak into the tabs or be
  inherited by a library component shipping the same class name (pinned
  by `TestIslandGenericSelectorsAreScoped`); the SSE live dot sits above
  the mobile bottom tab bar instead of hidden beneath it; one `.wp-chip`
  rule replaces two competing definitions; the three metadata chips and
  the note-saved/status lines share one rule; focus rings and the dock's
  sticky offset ride the design tokens instead of literals; dead rules
  (`.wp-link`, `.wp-fax-dir`, `.passkey-breakglass`, an unused grid
  token) are gone. No markup changed.

## [2.15.0] - 2026-11-21

**Deployed 2026-11-22 14:37:11Z — live on pbx.artmann.tech** by the owner's
activation (source ledger: the pbx-artmann CHANGELOG entry "## 2026-11-22
(15:37 cet — deployed: the v2.15.0 absorb went live by the owner's
activation)" — its no-ssh verify-live readback: 97 pass / 0 fail / 10 warn
/ 12 skip, freshness arm matching). Live `/version` = v2.15.0 @ `75913f1a`;
post-deploy anonymous read-only probes (2026-11-24) passed 6/6 — `/version`,
`/login`, `/manifest.webmanifest`, `/openapi.json`, `/healthz`, and a bogus
path answering the styled 404; `webphone-smoke --base` itself stays OFF prod
(its foreign arms POST). Still not live: live transcription (no `asr.*` in
the deployed config) and the xml_curl cutover; passkey + Pocket ID sign-in
and CRM enrichment ARE config-live on the box (passkey wrapper since the
2026-10-07 switch; the crm healthz authenticated probe answers `ok`), but
the owner-side live proofs (first passkey login + fail-closed drill, the
issue #9 acceptance) remain owed.

### Added


- **Read-only pbx-lens deep links on History rows** (the 2026-11-15
  do-not-merge ruling's integration half): `lens.url` (browser-facing
  origin, absolute http(s), no credentials, never loopback — validation
  fails the boot otherwise) arms an "Open in pbx-lens" anchor on every
  CDR row carrying the PBX uuid, opening in a new tab so a live island
  call never unloads. Zero config or uuid-less rows render
  byte-identically; the uuid is path-escaped so a hostile PBX row
  cannot steer the anchor outside the configured origin.
- **Note prose joins the History query corpus** (2026-11-21): a call
  whose ONLY match is its post-call note body now surfaces in the
  transcript search results exactly as segment text does — rendered
  with an honest "Noted call (no transcript)" label, the note editor
  carrying the prose, and no transcript affordances (copy/download/
  delete address a transcript that does not exist). `NotesGate`
  gained `SearchBodies` (the transcript Search's case-insensitive
  contains contract, owner-scoped, newest first; a deleted slot leaves
  the corpus — pinned by test).
- **Projection dead-letter observability** — a poison event landing in
  the projection DLQ now WARNs greppably (`projection dead-lettered an
  event`), and every boot re-WARNs while durable entries remain (count
  + oldest age); the worker's silent `sendToDLQ` was the event-sourced
  core's one unobservable failure mode. Operator copy: README §
  Troubleshooting.
- **`webphone export-legacy` — the §5 DROP-window safety tool**
  (2026-11-20, pareto T10, per the 2026-11-14 design memo): `-table
  contacts -format json|csv` dumps every legacy contacts row through a
  RAW read-only sqlite handle (never `store.Open` — a dump binary must
  be inert at any schema version, including after the DROP itself) with
  a self-describing header (count, sha256 over the row payload,
  timestamp; a missing `webphone.db` dumps zero rows — the
  fresh-install proof of absence). `-check` classifies legacy rows
  against the journal projection by the digit-string key (in-both /
  legacy-only / unparseable / new-world totals) and exits NONZERO while
  legacy-only rows exist without a per-owner written confirmation file
  covering them — the machine gate the storage ladder's final DROP
  migration cites.
- **Cadence pre-drain sweep** (2026-11-21, pareto T16):
  `scripts/status-predrain.sh` classifies every unarchived status report
  READY/BLOCKED through the real archive gates (annotate
  `check-rows --strict` + `bare-rows`), oldest first, and prints the
  exact banner + `git mv` ritual for each READY file — so cadence
  pressure is drained before it reds CI, not discovered by it. Wired
  into `scripts/docs-gates.sh` as the advisory `predrain` WARN lane
  (never fails the battery; CI skips it like table-damage). Fixture
  self-test pins the classifier. First run found the pin at 66/66 with
  14 gates-green candidates; the 8 oldest were drained the same train.

### Changed

- **The trace observer and the latency histogram share one
  /metrics exclusion** — `TraceMiddleware` no longer observes metric
  self-scrapes (a fast 200 could never fire the capture trigger, so
  the observation was dead weight; skipped scrapes also bypass the
  response-recorder wrap). Pinned by
  `TestTraceMiddlewareSkipsMetricsScrapes`.

- **Hardening parity is structural** — the NixOS module's service and
  backup oneshot now read ONE shared `commonHardening` directive set
  (the ~20-line sandbox spine was comment-tied before; a directive
  added to the spine lands on both units). Rendered units are
  byte-identical (module-output goldens unchanged); the ruling row
  lives in docs/dedup-registry.md.
- **The test-only legacy messages store is deleted** —
  `internal/store/messages.go` (test-only since the journal swap; the
  composition root stopped registering it 2026-11-12) plus its seven
  dead-surface test files. `ErrNotFound` moved to `db.go` (the
  journal-backed seams' absence sentinel); the retention sweep's
  behavior pins now seed the frozen tables with raw SQL, keeping the
  sweep honest until the §5 DROP migration removes the tables
  themselves. The README's `readmodels.db` note now says explicitly
  the orphan is safe to delete.
- **`/metrics` totals read the journal only** — the legacy
  webphone.db contribution to `webphone_threads_total`/
  `webphone_messages_total` is retired: every reachable deployment
  reads zero from the frozen tables (the A35 importer stamped its
  marker before its deletion; fresh boots never wrote legacy rows), so
  the per-scrape reads were permanently-zero cost and a future
  "no such table" 500 once the storage ladder's DROP migration lands.
  `ReadCounts` shrinks to `CountSessions`; `FlagPresent` retires with
  it (the import markers' last reader).
- `FindThread` is now **`ResolveThreadID`** (2026-11-20, pareto T12, the
  naming review's first big-blast-radius rename): the readmodels gate
  method, both implementations (store + journal), the messaging call
  sites and every test/comment reference — the old name lied slightly
  (it resolves an existing thread's id; creation is the first append's
  job, as the doc comment always said).
- The **workflow-e2e browser lane is now a blocking CI job**
  (2026-11-19): eight consecutive green advisory runs earned the gate —
  `continue-on-error` is gone and a red browser journey is a red main.
- **The browser e2e gained the five deferred journeys** (2026-11-20,
  pareto T07–T09): passkey (CLI-minted enroll token → `/enroll` →
  `/login` driven through chromedriver's virtual authenticator on a
  domain origin), admin inventory + deep link, line switcher (two
  owned lines, "DID · extension" labels, reload + SSE resubscribe),
  dial-gate chip (window → deny → inline state → "Dial anyway" →
  spent override), and voicemail (play through the session-gated
  `/phone-api` proxy, honest toast-once on the dead recording,
  delete, empty state) — 40 checks, twice-consecutive green locally.
  The harness's fake phone API now normalizes the app's
  `/phone-api`-prefixed upstream paths and serves CSP-clean relative
  recording URLs (the absolute cross-port form was media-blocked by
  the strict CSP).
- **A resent fax owns its own document copy** (2026-11-19, full-code-review
  M1): a resend used to reference the original job's blob path, and the
  retention sweep could unlink that shared file while the retry row was
  still live — the retry's download failing with `blob.open` for a job the
  fax list still rendered. Each retry now spools its own copy (one extra
  disk write per retry, bounded by the send-size cap), so the original
  stays expirable on its own schedule and no sweep can destroy a live
  row's document; the ownership invariant is service-pinned.

- **The `review.saved` event joined the event catalog** (2026-11-19,
  full-code-review M2): the automatic call-review event was live since
  2026-10-28 but missing from the `webphone catalog` export (4 of 5 seam
  events documented). It now carries its schema mirror, its
  `review.saved` message, a parity-pair ↔ catalog count cross-check so
  the next event cannot silently miss either list, and the catalog
  version bumped to 1.1.0 — with every message now stamped explicitly
  (message versions default to "1.0.0" regardless of the catalog
  version; the bump caught all five riding the stale stamp).

- **The inbound-signal attachment filename is percent-escaped into the
  data URI** (2026-11-19, full-code-review F-G): the name is
  remote-controlled; a raw `;` or `%` could terminate the parameter or
  forge the base64 payload marker.

- **The three Nix fixture checks can now actually fail** (2026-11-19,
  nix-review): `statix`, `deadnix` and the `vulnix-triage` check piped
  into `tee`, so the derivation saw tee's exit 0 and a red verdict still
  built green — the same pipeline-masking class the `island-js` check
  was fixed for. All three redirect straight into `$out`.

- **A stale SIP agent can no longer double-ring the island** (2026-11-19,
  from the production storm log): a `stop()` that hangs dies inside
  sip.js's unregister choreography before the transport ever
  disconnects, so the old WebSocket stayed open and the PBX kept
  serving the stale registration until expiry — every inbound call was
  FORKED to the dead agent: double "incoming call / missed call"
  waves, one blocked-AudioContext autoplay warning per forked
  invitation (nine at once), and a burst of "closed before the
  connection is established" sockets when the lingerers were finally
  closed. Every delegate in `connection.js` now compares its agent
  against the current one at event time (a superseded agent is fully
  inert: no rings, no announcements, no reconnect chains, no pill
  flips, no stale re-register), and a hung stop force-closes the old
  transport directly. Alongside, the shared ring AudioContext arms a
  capture-phase pointerdown/keydown unlock at creation, so a
  never-gestured tab (cookie session restore) rings on the first
  interaction anywhere instead of staying silent, and the ring no
  longer attempts a doomed resume (and its autoplay warning) per
  invite; resume failures warn at most once per page. The
  `[object Event]` line beside every SSE flap is the vendored
  cqrs-htmx bundle's own logging — the readable, greppable record of
  the same failure is the island's `htmx:sseError` line, unchanged.

- **Full-code-review fix-forward batch** (2026-11-19): five surgical
  fixes out of the 2026-11-19 four-part file-by-file review — the SSE
  shutdown incident line counts the hubs it released BEFORE deleting
  them (it always logged `hubs=0`); `/metrics` renders
  `webphone_transcripts_total 0` instead of panicking in test
  compositions where the Transcripts store is nil; the `/login` CSP
  override carries the `report-uri`/`report-to` tail so violations on
  the front door reach the one CSP journal (the header middleware
  already rode every response); the contacts-import failure banner no
  longer double-escapes the filename (renderPanelError is the one-home
  escaper); and the agent summarize hint's transcript tail-cap walks
  forward to a UTF-8 rune boundary instead of handing the agent a
  split character (test-pinned). Plus, from the same day's data-model
  review: a disposition re-select of the verdict already on record is
  an inert no-op at the journal (matching the note-body echo rule and
  the API's documented "same verdict again is an inert 204"), and the
  dial-windows `Active()` list reads the seam's overridable clock like
  every other path.
- **The login favicon is green** (2026-11-19): the auth front door's
  brand-initial favicon square renders the product's green accent
  (`#17a467`) via the loginpage library's `AccentColor` knob — the
  library default (indigo) contradicted the 2026-11-11 brand ruling on
  the one page every anonymous visitor sees.
- **A failed app start now drains the container** (2026-11-19): when
  `App.Start` fails partway (e.g. a rejected chat-network config after the
  cqrs workers and health probe came up), the process-layer boot path now
  runs the container cascade (`application.Shutdown`) before exiting —
  the SQLite handles, the projection drain and the dashboard pusher are
  closed on every exit path, not only the serve paths (the samber/do
  DO-2 audit; same `bootJoin` shape as the listener-failure path).
- **Island error-path justifications made explicit** (2026-11-19): four
  fire-and-forget promise sites that lacked a written at-site
  justification (ringback resume, the latency beacon POST, the read
  receipt, the dial-anyway `placeCall`) now carry one — the dial-anyway
  call additionally gained the explicit `void` fire-and-forget marker —
  closing the four gaps the erraudit JS sweep found against the
  2026-10-27 owner ruling; one stale `//nolint:erraudit` directive in
  `voicemail_chain_test.go` removed (nolint-audit 69/69 clean).
- **The island note status line announces politely** (2026-11-18): the
  ended-call card's autosave status span carries `aria-live="polite"`,
  matching the History row's span (one save status, one screen-reader
  contract on both editor surfaces); pinned in the island debounce
  spec.
- **Autosave echoes are silent end to end** (2026-11-18): a note PUT
  whose body already is the stored note still answers 204 but no
  longer journals an event or publishes the live-update nudge (other
  tabs re-fetching on an echo would re-render the same unchanged
  note). Real revisions keep publishing exactly one payload-less
  nudge.
- **One home for the direction chip markup** (2026-11-18): the
  History, Admin and Fax rows' inbound/outbound glyph chip renders
  through one shared `dirChip` component instead of four hand-kept
  copies (byte-identical output; the Admin CDR row's parity with the
  History row is structural now, not comment-enforced). The Admin
  numbers inventory likewise composes its no-DID/owners meta into one
  `adminNumberMeta` line.
- **Line-labeled surfaces share one fallback rule** (2026-11-18): the
  Settings account rows and both Admin inventories (users, phone
  numbers) render line names computed once via `authmap.Line.Display`
  — DID when declared, bare extension otherwise — instead of
  hand-rolling the rule in markup. A DID-less line now names itself
  once (before: "1001 · 1001" repeated the extension); the owned-lines
  list leads with the ACTIVE line (mapping order after); the Admin
  phone-numbers inventory renders the same labeled chips the users
  inventory does. SSO-only deployments resolving their whoami identity
  is now pinned by test (previously shipped unpinned).
- **Call notes autosave as the owner types** (2026-11-18): every note
  editor — History rows and the island's ended-call card — re-arms a
  250ms trailing debounce per keystroke, flushes on blur, and carries
  the unsaved tail out with `keepalive` on pagehide/card close. Saves
  ride the same event-sourced PUT lane (one `CallNoteSaved` change per
  real edit; same-body echoes append nothing server-side, and the lane
  got its own rate bucket so sustained editing never drains the
  contacts grade). A quiet `Saving…/Saved/Not saved` status line
  carries the verdict; failures toast once per episode and never
  retry-loop — a save re-dispatches only when input is NEWER than the
  in-flight body. The explicit Save button stays as the "done"
  affordance.
- Phone numbers connect to users through a named **line ownership
  model** (2026-11-18): `authmap.Line` (extension + presented DID) is
  the one owned-identity type, joined exactly once from the three
  operator feeds and carried typed through every login mode, the line
  switcher, whoami, Settings and the Admin inventory. The session
  identity wire replaces the parallel `numbers`/`extensions` lists with
  a typed `lines` array (`{extension, did}`); the switcher's options
  read "DID · extension" instead of bare PBX codes, and the whoami line
  leads with the ACTIVE line's number. SSO-only deployments now resolve
  their mapped identity too (the one resolution home covers both
  authmaps).
- The sidebar rail is now a DOCKED sidebar: the shell body is a full-bleed
  app frame, so the rail sits flush against the viewport's left edge and
  runs the full height under the sticky header (its own surface + hairline,
  collapse toggle pinned to the foot), instead of floating as a stray
  column inside the old centred 1560px body box. The workspace column caps
  at 1120px and centres in the remaining space; the phone dock keeps its
  right edge. Tokens gained `--header-h` (the header and the rail's dock
  edge share one source) and a repurposed `--content-max`.

### Added

- The backup set now covers **`usermgmt.db`** (the passkey identity
  database: accounts, WebAuthn credentials, and the durable auth-audit
  journal) — guarded-if like `system.db` in BOTH the single-snapshot and
  the dated-history branches, so passkey identities and the login audit
  trail survive a restore. Pinned by the backup VM test (boots WITH
  passkey enabled and asserts presence + sqlite integrity in both
  branches) and both module-output goldens (2026-11-19, closing the
  companion debt the pbx-lens decision analysis flagged).
- Settings gains a **"My account"** group (`wp-settings-account`): the
  signed-in identity (display name + email, admin chip) and every owned
  line as "DID · extension" with the active line marked — extension
  logins still see their one active line. Admin user rows show the same
  labeled line chips.
- A grouped **sidebar rail** replaces the horizontal tab strip on desktop:
  Workspace (Messages, Voicemail, Fax), Calls (History, Reports), People
  (Contacts) and System (Settings, Admin), one glyph per destination and
  unread badges on the rail. It compacts 216px -> 72px from a foot toggle
  (stored in `localStorage`, applied before first paint) and auto-compacts
  below 1200px; the phone island becomes the right-hand call dock. Every
  link keeps its real route and HTMX partial swap, so deep links,
  back/forward and (critically) the mounted SIP island are unchanged. On
  phones the same nav markup is the fixed bottom bar, so there is one nav
  tree, not two. Owner directive: multipage IA as a Google-Voice + CCaaS
  mix (`docs/planning/2026-11-15_11-30_SUPERB-gv-ccaas-workspace-rail.md`;
  this supersedes the D1 "multipage: NO" reading of 2026-10-29, which
  answered a reload question that was never the gap).
- `DELETE /api/calls/{id}/note` — the note slot's explicit delete, the
  409 remedy made real: the per-owner cap counts open slots, and
  freeing one is the way out the conflict message names. An
  event-sourced tombstone (`CallNoteDeleted`) removes the slot from
  the projection and the decision state; the Settings panel gains a
  "Noted calls N / 2000" row (fail-open), and History transcript rows
  show a glanceable "Noted" chip when a slot carries prose.
- The NixOS module grows a typed `services.webphone.textagent` front
  (`enable`/`url`/`secretFile`) for the post-call AI chain: the secret
  rides a systemd credential (LoadCredential, 0400 unit-private copy),
  half a config fails `nixos-rebuild` with a legible message, and a
  store-path secret trips the eval-time leak guard. Loopback http is
  the normal url shape (the review API rides the consuming stack);
  the raw `settings.textagent` lane stays untouched, and typed+raw
  for the same key is an eval conflict (one home per fact).
- A typed `services.webphone.passkey` door for passkey-ONLY
  deployments: `enable` turns the identity layer on and derives the
  WebAuthn `rp_id`/`rp_origins` from `caddy.hostName` exactly as the
  OIDC lane does (previously that derivation was keyed on
  `oauth2.enable`, so a passkey-without-SSO deployment had to
  hand-write the rp). The shared `settings.auth.users` map and one
  SIP-password file per mapped extension stay asserted; an operator's
  explicit `settings.auth.passkey.*` pin beats the derivation.

### Changed

- The agent-mode pill speaks operator language: per-mode tooltip +
  aria-label decode the raw mode names (off/drafts/after-hours/full),
  the pill re-reads the live identity on `wp:drafts-changed` so another
  tab's mode change cannot leave it stale, and a `D` keyboard shortcut
  cycles the mode (Settings cheat-sheet + `?` help list it).

### Fixed

- Push devices whose registration a provider refuses at the
  resource level are now pruned instead of warned about forever: an
  ntfy 403 (the ACL refuses this topic — the topic IS the device
  identity) and FCM's two device-scoped 403 codes
  (`SENDER_ID_MISMATCH`, `THIRD_PARTY_PERMISSION_DENIED`) now answer
  `ErrUnregistered`, riding the existing prune lane. A server-side
  credential failure (401 everywhere) still never prunes — an ntfy
  token rotation must not mass-delete the registry — and neither does
  a 403 against a tokenless deployment: an ACL-protected server
  refusing every unauthenticated publish indicts the deployment, not
  any single device, so that verdict stays a loud retryable error.
- The FCM token mint's single-flight joiner no longer ships the zero
  result: the leader hands its grant to ONE parked joiner by direct
  channel handoff and then closes the channel, so every other joiner
  woke holding `tokenResult{}` and sent with an empty Bearer (a 401
  that invalidated the cache the leader had just filled). Joiners now
  re-read the filled cache on the zero result; `sso.providerFor`'s
  discovery carried the identical latent shape and got the same fix
  (a missed joiner there returned a nil provider with a nil error).
  Pinned by `TestFcmTokenMintIsSingleFlight` (8 concurrent sends, one
  grant, all shipped the shared token; the pre-fix shape reproduced
  empty tokens 1-in-6 runs in an isolated probe) and
  `TestSaveMalformedExtensionLeavesNoOrphanedFile` (the
  brand-before-write reorder's edge: a refused Save leaves no file).
- The favicon is the brand green again — the tab icon painted a
  Tailwind-stock teal (`#0f766e`) against the app's `#17a467` accent,
  so the browser chrome disagreed with the product it belonged to. The
  square now carries the accent with the dark `--on-accent` ink, and a
  pin test holds the favicon, the PWA manifest's `theme_color` and the
  `--accent` token to `views.AccentColor` so the green cannot fork
  again.
- The ended call card's "Summarize → draft SMS" button no longer renders
  when the ASR seam is off — with no transcript seam no transcript can
  exist, so the button could only ever 404 into an announce. The gate
  now requires agent AND ASR AND media (`calls.js`); the manual
  summarize producer audits its agent asks through the Server audit
  seam (event `summarize`, outcomes ok/refused/failed — the manual
  counterpart of the detached job's `auto_review`), pinned by a new
  journal-shape test.
- Passkey enrollment now unwraps the WebAuthn `{publicKey}` envelope on BOTH
  sides of the ceremony (upstream issue #120, go-cqrs-lite 2026-11-11 wave):
  `prepareRegistrationOptions` opens `begun.Options` and asserts
  `publicKey.challenge` is a non-empty string (the Go test walks the REAL
  wrapped wire), the island stub carries a challenge like userauth's stub
  instead of the flat lying shape, and the node:test suites
  (`webauthn.test.mjs` + `enroll.test.mjs`, 13/13) pin the corrected wire.
  Full `go test ./...` re-verified green (37 packages) alongside the row.

### Changed

- The shell's column templates are tokens (`--grid-full`,
  `--grid-no-island`, `--grid-door`, ...) and the rail/workspace/dock grid
  is one shape per state; the mobile rules reuse the rail markup instead of
  keeping a second navigation tree.
- `push.Fanout.Settle` awaits the detached delivery goroutines, and the
  ring-hook tests settle before TempDir cleanup so a fan's store read
  can no longer race the journal directory's removal (CI flake
  hardening; production behavior unchanged).
- The digits-only rune reduction has ONE home (`domain.DigitsOf`),
  shared by the contact upsert key, the dialable sanitize and the
  avatar digit tail; the CRM context strip's muted meta lines render
  through one `crmMutedItem` component. Pure dedup, no behavior
  change (clone-gate baseline 110 → 109 groups).
- The shared contact directory no longer rides the pre-auth
  `/config.js` (the island boot surface any anonymous fetcher could
  read): the payload drops the `contacts` key and the island adopts
  the directory post-login from the session-gated `GET /api/contacts`
  answer (`{shared}`). Stack fixtures updated in the same train.
- The catalog dependency rides v4.15.0 (the release tag needed a
  same-day fix upstream: the published `catalog/v4/v4.15.0` shape is
  inert to Go's tag mapping, so the proxy could not serve the release;
  the correctly-shaped `catalog/v4.15.0` tag landed on the same verified
  commit). Generated contracts and the catalog render are byte-identical
- `scripts/fleet-tags.sh` checks the ONE Go-resolvable tag form
  (`<module-path-minus-major-suffix>/vX.Y.Z`): a release tagged only in
  the suffixed shape is now FLAGGED instead of silently read as tagged
  (the heuristic that missed the catalog v4.15.0 incident)

- The flight-recorder debug seam is a declared module surface
  (`debug.flightrecorder.enable` sets the env gate), its snapshot
  endpoint is rate-limited (tight bucket: each hit writes a trace
  window), enabling it logs the seam's directory and capture policy at
  boot, its snapshot writes fold into a `/metrics` counter family
  (`webphone_flightrecorder_snapshots_total` by outcome + byte total),
  and a 1 GiB free-disk floor guards every capture path so a
  pathological upstream cannot fill the disk.
- Island hardening: the dial form guards double submits (two rapid
  Enters no longer race two gate consults into two INVITEs), the tab
  restore and live-context `htmx.ajax` promises carry rejections (a
  failed restore toasts once; a failed live-context fetch degrades to
  the empty slot, the doctrine's mid-call silence), and specs pin all
  three paths.
- The call-note cap now counts characters, not bytes: the server's
  4000 bound matches its own "max 4000 chars" wire doc and the
  editors' `maxLength=4000`, so a 4000-character CJK note is accepted
  instead of rejected at the byte comparison (multibyte pins in
  `TestCallNoteGuards`).
- Storage guards on the `/login` page script and the island's language
  module: browser privacy settings that block site data make the
  `localStorage` property itself throw — the boot reads and writes now
  degrade (no remember, navigator-default language) instead of killing
  the sign-in handler and every translated string (specs pin the
  throwing-storage class).
- `/health` CSP drops `'unsafe-eval'`: the go-health-dashboard v0.13.3
  bump ships the `data-nonce` root bridge (upstream issue #23), letting
  the Datastar SDK compile its expressions without the Function path —
  the subtree now serves `script-src 'self' 'nonce-…'` with no eval
  grant, browser-verified upstream and pinned by the app tests and the
  smoke's inverted `dashboard nonce csp` check.

- **Six oversized Go files split along their natural seams** (the
  file-size gate's 350-line cap): the session API becomes login /
  switch / identity+mint files, the ASR seam separates its contract,
  OpenAI-compatible client and shared transport tail, the server shell
  moves the 404 pair and the auth seam wrappers into their own files,
  the transcript and CRM-view test suites split by concern, and the
  matrix receiver's `/sync` wire surface (response shapes + the
  long-poll) moves to `sync.go`, leaving the loop in `receiver.go`.
  Served behavior, wire bytes and error-code vocabulary are unchanged;
  the error registry's seam-file column was regenerated for the moved
  ASR code sites.
- **The island's inline-row icons are SVG, not platform glyphs.** The
  history row's redial/save buttons and the contacts row's call/remove
  buttons render the same `wp-icon` SVG vocabulary as the rest of the
  island, so they stop reading as OS-dependent decoration.
- **The island's post-call card family moved to its own module**
  (`postcall.js`: the ended-reason line, note editor, disposition
  chips, and AI-draft affordances) — calls.js sheds ~340 lines and
  keeps the settle machinery; served behavior is unchanged (the
  import closure and the 336-spec island suite pin it).
- **Admin call records show the caller's name when the PBX carried
  one** (the raw number stays the fallback), matching the History row's
  party vocabulary; the section's three-state ladder (phone API off /
  per-line fetch failure / empty) is pinned by a structural view test.
- **Visual craft + token pass across the shell and the island.** A typed
  token ramp (`--text-lg/xl/2xl`, hover/pressed state layers, visible
  focus rings, press duration, one easing vocabulary) now drives both
  stylesheets; nav links compact fluidly instead of wrapping, message
  bubbles group into bursts, the rail preview clamps to two lines, list
  empty states carry the brand accent, toasts slide in, and the
  lightbox backdrop blurs. Reduced motion hardens
  (`animation-iteration-count: 1`).
- **History, Reports and Contacts restructure.** History renders as a
  real table (sticky column heads, right-aligned tabular When/Duration,
  day sections; on narrow columns it stacks via `data-label` cells);
  Reports gains a dashboard grid (day/hour ladders side by side at
  wide tab columns); Contacts lays out in a fitted grid (two-up on
  desktop, one column narrow).
- **Capture harness per-surface controls.** `--hover-map SURFACE=SELECTOR`
  varies the hover lane per shot, `--seed-class SELECTOR=CLASS` pre-seeds
  a class (the dialer-focus layout is capturable without taps),
  `--lang de|en` shoots localized surfaces, and `--tap-through` proves
  the mobile Phone→island→tab-return flow (asserts all three states in
  the DOM before each shot, exits non-zero on a miss). The History
  day-head row class split (`wp-table-day-head`) separates the CDR
  table lane from the transcript lane that keeps `wp-day-head`.
- **The scrollable table wrapper answers keyboard focus** with a
  visible ring (`:focus-visible`, offset inside the sticky-head clip),
  and the app's z-index ladder is commented at the sticky-head rule.
- **go-paperless bumped to v0.5.2** (fleet-currency train; the consumed
  adapter surface is unchanged — fire-and-forget archiving reads
  nothing the two minors touched).

### Added

- **The Phone tab (mobile):** a strip button that focuses the island as
  the one body column for dialing — clears on any real tab tap,
  re-installs after nav morphs, `aria-pressed` carries the state.
- **Capture harness `--hover SELECTOR`** (interactive states are now
  capturable) and a **pre-commit Python syntax gate** (`py_compile`
  over staged `scripts/*.py` blobs).

### Fixed

- **The matrix receiver self-heals a poisoned or oversized sync
  instead of wedging.** A saved sync cursor the homeserver refuses
  (400 M_UNKNOWN) used to stop the loop loudly on a self-inflicted
  Rejection, and a resumed backlog beyond the 1 MiB answer cap used to
  fail forever as a confusing decode error; the cap now sits at 16 MiB
  with its own `matrix.too_large` verdict, and both arms reset the
  cursor and re-sync fresh (bounded by the backoff ladder).
- **The FCM sender no longer replays a refused access token.** A 401/403
  on `messages:send` now drops the cached OAuth grant, so the next ring
  mints a fresh one instead of failing until the nominal expiry.
- **The CRM lookup and context reads are capped** (1 MiB, a distinct
  `crm.too_large` Transient) — a broken or hostile CRM can no longer
  balloon the process through the render-time enrichment path.
- **The mobile Phone focus no longer traps navigation.** The
  dialer-focus rule hid `.wp-main-col` — which contains the tab nav,
  the only way back out of island focus. It now hides `#tab-content`
  and `#wp-tab-error` only; the nav stays reachable and the
  `--tap-through` capture proves the return (found by that proof
  2026-11-12).
- **Passkey Settings is the session's OWN account.** The Settings passkey
  list/revoke resolved the owner through the shared-extension fallback
  (MappedByExtension), so on a shared line a classic extension-password
  login could view and revoke the sorted-first human's passkeys. Both
  surfaces now resolve through the session's login identity
  (MappedByLogin); a line-password session has no own passkeys — the
  section renders nothing and revocation answers the uniform 404.
  (2026-11-11 full-code-review C7, verified; session suite green.)
- **The ended-call Close button no longer strands the call badge and CRM
  context.** Close removed only the card DOM node without the
  wp:calls-changed re-dispatch, leaving "on call" and the live-context
  slot on a call the shell could no longer see. Close now re-dispatches
  (pinned by the island test), and the settle path disposes the
  remote-audio watcher instead of polling a dead stream from the ended
  card.
- **The admin thread inventory actually shows the most recent threads.**
  ListAllThreads sorted AFTER the engine-side limit cut, so the Admin
  tab's 50-thread window was an arbitrary slice of the fleet, not the
  newest one. The sort now runs engine-side (last_activity), matching
  Faxes.ListAll.
- **The transcript retention sweep can no longer spin.** Its page walk
  lacked the enroll sweep's per-page termination guard: a page whose
  expunges all applied as no-ops (projection lag already removed them)
  rescanned the same window forever. Guard added per page.
- **Summarize verdict statuses ride an allowlist.** The textagent's HTTP
  status passed straight through; only actionable verdicts
  (409/422/429/503) do now — auth/404-shaped agent internals collapse
  to 502 like the unreachable arm.
- **The textagent client owns its connection pool** (httpclient.Isolated)
  instead of contending over http.DefaultTransport — the last seam
  outside the 2026-11-08 per-client pool ruling.
- **The dial-gate POST caps its body** (api.JSONBodyLimit mount), the
  last /api JSON surface without one; badge-count failures are logged
  instead of silently swallowed; the note textarea carries the server's
  4000-char maxlength; five comment sites stop describing the retired
  readmodels.db world as live.

### Changed

- **One credential-answer policy (`sessionAnswer`).** The passkey
  finish and resume mint paths built their post-mint credential
  responses by hand; both now answer through one home that owns the
  SIP derived-credential + identity shape, so a policy change cannot
  fork between the login lanes.
- **One push delivery policy (`push.Fanout.Fan`).** Ring hooks and
  draft notifications each hand-rolled their detach-and-budget
  goroutine; `Fan(ctx, owner, fact)` is now the single fire path
  (`context.WithoutCancel` + 15s budget + prune-on-unregistered), and
  the per-site loops are deleted.
- **Thread vocabulary lives in readmodels.** `ThreadSummary`/`ThreadFlag`
  — the row shapes the UI actually renders — moved next to their
  projection; the store's SQL-ladder spellings are unexported with a
  dated retirement note, ending the two-sources-of-truth for the
  thread-list shape.
- **The auth surface is its own package (`internal/server/auth`).** Both
  login lanes (extension+password, passkey ceremony+enrollment), the
  OIDC dance, the library `/login` page and the session spine
  (create/resume/destroy/switch) moved out of the server god-package
  behind a narrow `auth.Shell` seam — the session gate and the render
  helpers keep their one home in the server package. Wire behavior is
  byte-identical (route table, flood budgets, nonce CSP lane untouched);
  the error-code registry and the i18n key-scan now cover the new home.
  (The 2026-10-17 carve adjudication's reopen trigger — the next
  auth-surface change — fired with the login-page front-door train.)
- **The machine surfaces are their own package (`internal/server/platform`).**
  The asset tree, /metrics and its recorders, the CSP report intake, the
  flight-recorder seam (+ `platform.TraceRecorder`'s new home), the
  /phone-api proxy, the directory bridge, /config.js and the data export
  moved out of the server god-package behind a narrow `platform.Shell`
  seam; the voicemail SSE nudge and the directory bearer gate keep their
  one home in the server package. Same byte-identical wire contract.
- **The templates speak view-owned shapes.** The voicemail feed
  (`VoicemailItem`/`VoicemailSummary`), the agent review queue
  (`AgentReviews`/`AgentDraft` + frozen/suppressed mirrors) and the call
  records (`CDREntry`) convert once at the server boundary
  (`voicemailItems`/`agentReviewsOf`/`cdrEntries` — the arch review's
  P2 reach-through resolved), and the compose cap moved to
  `domain.MaxBodyLength` (one home for the validation rule and the
  rendered maxlength). views now imports only domain, readmodels and
  reports — the two ratified shape homes.
- **Package depth is a budget, not a narrative** (`depthbudget_test.go`):
  every `internal/` package fits 1 500 hand-written LOC / 60 exports or
  carries a named, measured pin (cqrs/domain/server/api/store/app);
  raising a pin is a ratchet act with its reason in the same commit.
  Mutation-proven on a planted 170-export package.
- **Type-and-name polish tail rode the same trains:** the login page's
  extra-section props are `LoginLanes{PasskeyOn, SSOOn}` (no positional
  bools), the push transport is typed end-to-end (`push.Transport`
  through the registration gate, command, projection row and app
  adapter — wire and stored bytes unchanged), the naming review's last
  renames landed (`views.VoicemailMessage`, `authmap.Ownership` — the
  `Shell` pair is the auth/platform carve above), and the note-slot
  upsert has one home (`Notes.upsertSlot`) so `Set`/`SetDisposition`
  cannot drift apart.

### Fixed

- **Hold settles on the far-end verdict, not the send.** The hold/resume
  toggle committed `held` when the re-INVITE left the browser; a dead
  link now shows the truth. `sipverdict.js` (`inviteVerdict`) wraps the
  re-INVITE in a requestDelegate and settles on onAccept/onReject
  (accepted/rejected/send-failed/timeout, 30s cap); failed toggles
  return the SETTLED prior state.
- **Admin call-record rows prefer the caller's name.** The admin CDR
  rows rendered only the raw caller number even when the PBX carried a
  CallerIDName, so named callers read as bare numbers where the History
  tab already showed the name. `cdrParty` (name → number → unknown) is
  now the one fallback home, and a structural view test pins the whole
  section ladder: phone-API-off explains itself, a failed line is named
  while surviving lines still render, and an empty page gets the honest
  empty state.

## [2.14.0] - 2026-11-11

### Changed

- **Visual craft pass (UI/UX destination Train 1, plan:
  `docs/planning/2026-11-11_15-11_ui-ux-destination.md`).** The shell gets
  an elevation ladder (`--shadow-1/2/3`: resting panels, raised chrome,
  overlays — one meaning per level), motion tokens (`--dur-fast/--dur/
  --ease`, the M3 emphasized curve) on every component transition, and a
  control radius bump to 12px with PILL actions: primary/danger buttons,
  row minis, the thread search field, and the island's keys all read as
  the Google pill idiom (the dial-pad keys stay keycaps). List-row actions
  become ghost text-buttons — the wall of outlined keys is gone, and on
  phones the pin/mute/archive flags leave the row entirely (they stay on
  the thread head), so the preview finally gets its width back and the
  compose form stacks one field per line. Bubbles reshape to the
  asymmetric 16px/6px scheme with a borderless inbound tint; empty states
  trade their dashed boxes for tonal surfaces; Reports stat cards go
  tonal; the island's status/language pills gain fills and the offline
  banner loses its hard rail for a tonal container. tw.css/login.css
  re-pinned to the 12px radius and rebuilt after the shell edits
  (login.css inlines app.css, so every later shell edit re-lands there).
- **Visible redesign: green identity kept, icon navigation, content-first
  mobile.** The 2026-11-07 UX review validated the design against its own
  craft bar while the owner kept asking for a different look — this train
  changes what you see, not just what audits green. The GREEN accent
  family stays (owner ruling 2026-11-11: green is the brand; the train's
  first indigo draft was vetoed same-day and reverted before release);
  what changed is structure and presence: the tab strip is a segmented
  pill bar with per-tab icons (inbox, printer, microphone, clock, chart,
  users, settings, shield); the mobile bottom bar stacks icon-over-label
  so eight tabs fit a 390px screen; phones put tab content BEFORE the
  dialer island (a live call still jumps to the front); page titles carry
  real display weight (1.5rem/700); the shell gets a faint accent wash
  behind the header; panels get deeper elevation (radius 16, layered
  shadows); and tab swaps cross-fade via View Transitions
  (`htmx.config.globalViewTransitions`, reduced motion removes them
  entirely). tw.css/login.css radii re-pinned to the new scale.
- **Auth is ONE dedicated page.** `/login` — the cqrs-htmx loginpage
  library page (v4.18.0, new `Config.ExtraSection` seam) — is now the
  front door in EVERY deployment mode: it carries the extension +
  password form (`views.LoginPageExtra`, break-glass disclosure under
  the passkey ceremony, primary method when the identity layer is off)
  and the Pocket ID door; an anonymous root navigation redirects there
  (303) and the island login card is gone. Signing in redirects home,
  where the island's boot probe resumes and REGISTERs — the passkey
  lane's proven path. SSO failures land on `/login?sso_error=` and the
  page translates the reason into its alert; the island-side
  `ssoerror.js` and its toast vocabulary are retired. Deep links keep
  the SignInHint door (now linking to `/login`); `/login` serves the
  form's standalone module at `/assets/login-page.js` (same-origin
  script — no nonce needed).

### Added

- The ended call card names WHY a dial failed, per verdict: the trunk's
  live signature — a 403 carrying `Q.850;cause=21` — reads as a network
  rejection instead of a block (the Reason header's Q.850 cause outranks
  the SIP code), 488 gets its own incompatible-audio line, 401/407 name
  the credential refusal, and a silent far end now has an island-owned
  deadline: 32 s (Timer B's shape) cancels the hanging INVITE, records
  408, and renders "No answer in time." (`calls.js` `failureReasonOf`,
  i18n keys in both maps, `calls-reason.test.mjs`).
- The Reports tab answers WHY the outbound calls never connected: the
  fold buckets each never-connected outbound's FreeSWITCH hangup cause
  verbatim (`Report.NoAnswerByCause`, empty cause counts as UNKNOWN)
  and a subline under the No answer card ranks them loudest-first
  (`noAnswerCausesLine`, i18n both maps).
- The watch lane's third observer, `scripts/stale-prod-watch.sh`: prod's
  public /version against the newest GitHub release; drift past 24 h
  files a `stale-prod` issue carrying the evidence and the deploy path —
  the 2026-11-09/10 lesson (a fix on main is not a fix in prod until
  /version matches) now has an owner. Prod unreachable stays the
  trunk-watch's signal, not this one's.

### Removed

- The LAST two prod-dead `readmodels` engine stores (push devices and
  agent audit): the journal backends are the one implementation behind
  `readmodels.PushDeviceGate`/`AgentAuditGate` â gates + view types are
  all the package holds now, and a new arch test pins that purity (no
  sqliteengine import, no engine constructor â the second storage brain
  can never grow back). The five consumer test sites boot the journal
  backends, and both write doors carry the D7 `awaitOwnWrite`
  read-your-writes beat (the engine folded synchronously; the ring
  prune flaked 1/5 without the await). `internal/cqrs` is now the ONE
  home of the sqlite engine-driver registration â the deleted
  readmodels.go silently carried it, so without the new blank import
  every `system.New` boot (prod included) would have died
  unknown-driver. 10 `readmodels.push_*` / `readmodels.agent_audit_*`
  error codes leave the contract table.
- The prod-dead `readmodels` contacts, snippets and dial-cooldown
  stores: the engine-backed twins (prod has answered all three from
  the cqrs journal since the SUPERB swaps) are deleted; `readmodels`
  keeps only the gate/view surface (`ContactGate`/`ContactView`,
  `SnippetGate`/`SnippetView`, `DialGate`/`DialWindowView`/
  `DialOverrideView`/`ActiveSlot` with the cap constants and
  sentinels). The server test harness and the fuzz/cap/store-failure
  pins drive the journal-backed backends (the throwaway journal boots
  through one `newCoreSystem` helper); the live-engine delete-miss
  envelope pins retire with the stores â the cqrs backends' own
  delete tests carry the contract. Also retires the now-userless
  `readmodels.notFound` envelope helper.
- The prod-dead `readmodels` call-note and call-review stores: the
  engine-backed `Notes`/`Reviews` twins (prod has answered both from
  the cqrs journal since Phase 4) are deleted; `readmodels` keeps only
  the gate/view surface (`NotesGate`/`CallNoteView`,
  `ReviewsGate`/`CallReviewView`, the cap constants and sentinels).
  The two missing slot-shape pins port to the cqrs backend tests, and
  both backends' write doors now carry the D7 `awaitOwnWrite`
  read-your-writes beat (the engine store's synchronous fold used to
  provide it; the History panel re-fetches right behind the SSE
  nudge). 7 retired `readmodels.note_*` / `readmodels.review_*` /
  `readmodels.disposition_*` error codes leave the contract table.
- The prod-dead `readmodels` transcript store: the engine-backed
  `Transcripts` (prod has answered transcripts from the cqrs journal
  since A27) is deleted; the server test harness drives the
  journal-backed backend directly and `readmodels` keeps only the
  gate/view surface (`TranscriptGate`, `TranscriptSegmentView`, the
  retention-cap constants, `ReassembleTranscripts` in
  transcriptsgate.go). The window/cap/owner-scope/concurrency
  coverage ports to the cqrs backend tests. 8 retired
  `readmodels.transcript_*` error codes leave the contract table.
- The prod-dead `readmodels` fax store and enrollment-token store: the
  engine-backed `Faxes` (prod has answered faxes from the cqrs journal
  since P7) and `EnrollTokens` (the CLI journal swap made them
  test-only twins) are deleted; the fax tests drive the journal-backed
  backend directly and `readmodels` keeps only the shared fold types
  (`FaxView`, `FaxesProjection`, `FaxJobOfView`) and the gate
  interfaces (`FaxGate`, `EnrollGate`). 14 retired `readmodels.fax_*` /
  `readmodels.enroll_*` error codes leave the contract table.

### Changed

- Every outbound HTTP seam (pbx proxy, ASR providers, matrix, push
  transports, crm) now mints its client through the one home
  `httpclient.Isolated`: each client owns a private clone of the default
  transport instead of sharing the process-global connection pool, which
  a parallel test's httptest.Server.Close could retire mid-roundtrip
  (the flake class the 2026-11-08 crm repair killed at one seam;
  production behavior unchanged).
- Event-sourcing hygiene across every cqrs decider (the cqrs-lint triage
  train): event versions now advance through the library's own
  `Version.Increment()` arithmetic instead of hand-counted literals, every
  new event carries an explicit schema-version stamp, the note and review
  deciders take their timestamps FROM the command (`At`, stamped once at the
  service seam) so a replay can never reorder a journal, every fold applies
  through `decider.StrictApply` (an unknown stream event type is corruption,
  loudly), and the journaled thread-tombstone facts carry exact-name JSON
  tags (byte-neutral on the wire). No observable behavior changes — this is
  the replay-safety and future-proofing floor under the one-journal-world
  design.
- The PBX proxy's URL builder is named for what it returns
  (`pbx.Client.UpstreamURL`, was `ResolvePath`): join path and query
  separately, one home, same bytes.
- The visual harness's `--open` decision is a pure helper (`open_target`)
  and, with the EMPTY-run discard guard, carries `--self-test` cases — the
  crashed-capture bug that once let an empty run hijack the next compare's
  "previous" cannot silently return (35 checks, both environments).
- UI-hygiene fixes from the whole-TODO-list pass: the drafts panel's 30 s
  poll now pauses while an open editor has unsaved keystrokes (a WeakSet
  dirty flag beside the `[open]` guard — a poll mid-typing could swap the
  list and drop the draft), the message typeahead's initial aria-label
  rides the i18n dictionary instead of a hardcoded English string, and
  the remaining hard-coded 6px/8px corner radii move onto the shared
  radius tokens (byte-identical CSS output).

## [2.13.0] - 2026-11-10

### Added

- Consumer wire fixtures under `docs/contracts/wire/` (rendered by the
  same `webphone contracts` command, freshness-gated with the asyncapi
  document): byte-pinned payload examples for the push facts on both
  transports (ring/ring_end/draft_ready — FCM data envelope and ntfy
  publish body), both `sessionIdentity` credential arms, and the
  push-device registration request. The Android shell vendors these
  into its JVM tests, so a renamed key reds a local test on either
  side instead of surfacing at the first device boot (the shell's
  `sip_domain`/`sip_password` field drift — the bug this exists for —
  was caught and fixed at landing). The push payload builders were
  extracted into pure functions shared by the senders and the renderer,
  so fixture truth cannot diverge from wire truth.
- Prod screenshot tracking in the visual harness (`scripts/ui-capture.py`):
  `--base-url <deployment>` points the existing 24-shot matrix at a LIVE
  instance (session minted over the session API from env credentials, live
  thread deep links resolved off the real list, markers degraded to
  warnings instead of aborts) and `--track` keeps timestamped history runs
  under `ui-shots/<host>/` with a per-run gallery + summary and a
  `compare.html` that pixel-diffs the newest run against the previous one.
  Shots are full-page by default (CDP captureBeyondViewport), extra
  `--viewport WxH` passes cover the mobile layout, and `--anonymous`
  shoots the deployment's login surfaces without credentials.
- The Reports tab names the top talkers from the operator's own address
  book first (the CRM answers the numbers nobody saved, and both lanes —
  full render and SSE push — merge through one home so a live update can
  never rename a row differently), and its totals grid accounts for the
  outbound calls that never connected: a neutral "No answer" card appears
  only when the window held one, so 73 calls minus 24 answered no longer
  silently vanish.

### Fixed

- The Reports tab stopped lying about time: FreeSWITCH writes CDR
  `start_stamp` with seconds (`%Y-%m-%d %T`) but the projection parsed
  minute-only, so every live record landed in "unreadable timestamp" and the
  tab headline read "This week — 0 calls" beside an empty By-day ladder. The
  parser now accepts the real wire format (a minute-only timestamp still
  degrades to the counted-undated state, never a guess), and a window whose
  records all fail the parse renders an honest "Time views unavailable" state
  — totals, the undated count and the contact ranking — instead of a fake
  quiet week; in a mixed window the caveat sits under the temporal sections
  it explains, and renders through one home (`reportsUndatedNote`) behind a
  single temporal guard — byte-identical output, proven by render diff.
- Voicemail play failures are no longer silent: a recording that fails to
  load (404/403/undecodable) now surfaces one honest toast per failure
  episode instead of a dead button — the `play()` rejection is no longer
  swallowed and the audio element carries an `error` listener (benign
  `AbortError` interruptions stay silent), and the waveform-unavailable
  fallback toast stays silent when the recording itself could not be
  fetched, so a dead player never shows two contradicting verdicts. The
  `/phone-api` proxy now also forwards the browser's `Range` header
  upstream and passes `Accept-Ranges`/`Content-Range` back, so the
  operator's 206 range support engages through the app path
  (Safari-class browsers refuse a 200-full-body stream; seek works
  everywhere).

## [2.12.0] - 2026-11-09

### Changed

- **ONE journal world — the SUPERB unification lands** (Phase 7 /
  A41-A45): the read-model engine left the composition root, the backup
  set and the drill. `readmodels.db` stopped opening at boot (an inert
  orphan on upgraded deployments — safe to delete by hand); every seam
  it served answers from `system.db`, and the dedup windows
  (`hooksIdem`/`CallsIdem`, riding the same CAS capability as the fax
  replay guard) resolve from the system now — one dedup home. The
  retention pass re-pointed its transcripts leg journal-side (the
  Phase-4 gap: the engine leg had kept sweeping the frozen lane while
  the journal grew — expired journal segments delete again, pinned by
  the retention suite). The storage ladder is FROZEN (store/db.go
  header): sessions stay SQL per the D2 ruling (ephemeral auth
  substrate, no domain invariants — the ruling + the table death map:
  docs/planning/2026-11-09_storage-ladder-retirement.md). Upgrade
  chain: v2.12.0 requires passing through v2.10.0/v2.11.0 first on
  deployments with pre-SUPERB data (the one-time importers lived in
  those releases); fresh installs need nothing. Wire contracts, the
  OpenAPI surface and the EventCatalog export verified drift-free in
  the same train.

### Fixed

- **`-enroll-passkey` minted into the wrong database** (P7 residue,
  caught by the consuming stack's enroll-verify VM check as a
  fresh-token 503): the operator CLI kept writing through the retired
  readmodels engine while the server verifies from `system.db` — a
  cross-process split-brain. The CLI now boots the minimal enroll-only
  journal system over the same `system.db`, and the mint awaits its
  own projection fold before the process exits, so a freshly minted
  token verifies immediately (local end-to-end proof: fresh 200,
  burned 503). Affected every 2.1x deployment using passkey enrollment
  via the CLI since the engine's retirement.

## [2.11.0] - 2026-11-09

### Changed

- **Fax jobs are event-sourced** (SUPERB Phase 6 / A39-A40): one
  journal stream per fax job answers the whole lane — sends, receipts,
  status verdicts and the admin reads. `faxMoves` stays the ONE
  legality home (the decider judges every lifecycle move; the inbound
  "received" fact is terminal; same-status verdicts legally refresh
  with richer payloads), duplicate job ids are decision Rejections,
  and the webhook replay guard became DURABLE: `sys.Dedup()` in
  system.db supersedes the engine's readmodels.db-scoped
  ApplyIdempotent (a crash between dispatch and record re-dispatches
  and converges by the same-status doctrine). The server's seam is
  `readmodels.FaxGate` (the engine-backed store kept as import source
  and rollback lane); a one-time marker-gated importer ports every job
  as ONE `FaxReceipted` fact carrying its settled row image, pinned by
  a dual-run parity diff at honest microsecond stamps (the journal's
  CBOR epoch quantizes time by ~200 ns — the recorded constraint).
  Retention gained the faxes journal leg (tombstone, TrimStream,
  document paths back for unlinking — only the swept job's own). The
  paperless archive seam, the fax capability declaration and every
  panel/SSE pin are untouched; the faxcap smoke scenario passes
  unchanged.

## [2.10.0] - 2026-11-08

One catch-up release carrying SUPERB Phases 2-5 (dial windows, small
aggregates, medium aggregates, THE conversation core) plus the island
latency beacon. Per D4 as amended by this train: releases cut at
ship-visible boundaries, and the core swap ships COMPLETE — aggregate,
swap, importer and retention in one releasable story, never a seam
that undercounts its own history.

### Changed

- **The conversation core is event-sourced** (SUPERB Phase 5 / A31-A38):
  threads, messages and attachments answer from per-thread journal
  streams in system.db. `domain.AppendToThread` and the delivery
  machine stay the ONE legality homes (the decider consumes them
  verbatim; `deliveryMoves` judges at the decision), duplicate message
  ids are Rejections by decision (importer retries and webhook replays
  converge instead of double-appending), and the server's seam is
  `readmodels.ThreadGate` (the SQL store kept as import source and
  rollback lane). A one-time importer ports webphone.db history with
  the legacy list's own ordering and stamps (every fact carries the
  FINAL legacy summary image — read receipts and organization flags
  are row state the message sequence cannot re-derive), pinned by a
  dual-run row-by-row diff against the legacy lane; message-less
  legacy threads drop by design (no thread exists until a message
  lands). Retention journal-side: expired threads tombstone out of the
  views AND their journal bytes trim to zero (blob paths return for
  unlinking — only the swept thread's own), pinned by the deletion gate
  (journal empty, views gone, fresh replay rebuilds without the
  content); `webphone_threads_total`/`webphone_messages_total` sum the
  legacy tables with the journal until the importer's marker flips,
  then the journal is the one count. D8 snapshots tuned from the A38
  perf data (EveryNEvents 200 + read-pressure 50): measured — append
  dispatch ~0.22 ms/op on a fresh thread (budget < 2 ms), the awaited
  send lane ~0.84 ms/op steady-state on a 1400-event single-thread
  grind, and the thread-list read ~0.11-0.14 ms vs the legacy SQL's
  ~0.18-0.20 ms (the projection beats the query it replaced).
- The go-cqrs-lite pins ride the journal-trim + cap-lock-order upstream
- wave (metaengine v4.22.0 → v4.23.0, metaengine/sqliteengine v4.7.0 →
- v4.8.0, system v4.17.0 → v4.18.0): the EnforceCap fold-lock/connection
- deadlock that Phase 4's batteries surfaced is fixed upstream (the trim
- now takes the engine transaction before the query's fold lock; the
- backends' await-first posture stays as defense in depth), and the
- journal byte-erasure primitives webphone's Phase-5 retention gate
- needs (`System.TrimStream` for GDPR erasure, `TrimJournalBefore` for
- age sweeps, with snapshot co-trim in the same transaction) are
- released and pinned.

### Added

- Contacts, call transcripts, call notes and call reviews answer from
  the event-sourced journal (SUPERB Phase 4 / A26–A28): the 500-contact
  and 2000-note caps now REJECT from the DECISION on per-owner streams
  (the readmodels ErrListFull / ErrNoteListFull contracts survive
  verbatim, the note cap surfacing as the same 409 Conflict), transcript
  segments reassemble newest-call-first with the 1500-per-call floor and
  the 5000-per-owner trim enforced journal-side, and notes/reviews carry
  their merge semantics (a disposition save keeps the body and vice
  versa) and wholesale-replace review semantics in the decisions. The
  `readmodels.ContactGate`/`TranscriptGate`/`NotesGate`/`ReviewsGate`
  interfaces are the seams (engine-backed stores kept as import sources
  and rollback lanes); all four legacy row families import once at boot
  with the crash-safe marker discipline. Fixed on the way (found by the
  new aggregate batteries, which are now the definition of
  code-complete): a negative-capacity panic on a transcript stream's
  first append, and an upstream metaengine lock-order inversion where
  `EnforceCap` could deadlock permanently against a concurrent
  projection fold batch on a bounded pool (go-cqrs-lite #123, fix
  de39a43a9 — webphone's backends await projection visibility FIRST and
  bound the trim call with a 5 s budget until the bump rides it).
- The island's latency is now MEASURABLE (the measure-first latency
  design, docs/planning/2026-11-08_latency-measure-first-design.md):
  with `metrics.island_beacon` on, the island posts one fire-and-forget
  beacon per completed interval — dial-press → first remote audio split
  into island_overhead/signaling/media_attach/audio_gap (the audio-gap
  leg comes from an AnalyserNode RMS watcher, so ringback vs
  instant-audio deployments separate honestly), and a spoken ASR
  segment → text on screen split into capture_to_post,
  post_to_first_byte, first_byte_to_complete, parse_to_insert with the
  segment size on its own histogram. `POST /api/metrics/latency`
  (session-gated, 2 KiB cap, hook-grade budget) folds the fixed leg
  vocabulary into `webphone_island_latency_seconds{interval,leg}` and
  `webphone_island_asr_segment_bytes` on /metrics; a failed or
  malformed beacon is a silent 204 by design (instrumentation never
  alerts on itself), and the flag-off product stays byte-identical
  (no route family, no config.js key, no island POSTs). Pinned by the
  island latency specs (5) and the smoke `metrics` scenario.
- Enroll tokens, agent-audit rows and registered push devices answer
  from the event-sourced journal (SUPERB Phase 3 / A22–A24): per-stream
  commands and decisions own the semantics — consume-once burns decide
  inert no-ops for unknown/already-burned hashes (expiry classification
  stays at the userauth door; the mint-side opportunistic sweep is now
  burn commands on each expired token's own stream), audit rows land on
  a per-owner append-only stream carrying actor (`user:<email>`) and
  command-causation event metadata with the 500-row window trim inside
  the same event batch, and the device registry's 8-per-owner cap and
  rotation-replaces semantics live in the decision (the wake token
  stays write-only; the LIST wire shape is unchanged). The
  `readmodels.EnrollGate`/`AgentAuditGate`/`PushDeviceGate` interfaces
  are the seams (engine-backed stores kept as import sources and
  rollback lanes); agent-audit and push-device rows import once at boot
  with the crash-safe marker discipline (enroll tokens are EXEMPT —
  the 15-minute TTL re-mint doctrine). Passkey enrollment, Settings'
  recent-actions and the ring lane behave identically.
- The reply-snippet list answers from the event-sourced journal (SUPERB
  Phase 3 / A21): save/list/delete ride per-owner snippet streams, the
  replace-keeps-creation-time semantics and the 100-per-owner cap for
  new ids now live in the DECISION, and the ErrSnippetListFull contract
  survives verbatim. The server's snippet seam is the
  `readmodels.SnippetGate` interface (engine-backed store kept as
  import source and rollback lane); a one-time importer ports legacy
  rows with the same crash-safe marker discipline as the dial import.
  Found + recorded: journal CBOR time encoding quantizes `time.Time`
  payloads by ~200 ns (float64 epoch) — bounded, invisible here, and a
  recorded constraint for Phase 5's ordering fidelity.
- The dial gate answers from the event-sourced journal (SUPERB Phase 2,
  2026-11-08): the cooldown decision (allow / deny-in-window / spend the
  one-shot override) is a DECIDER on a per-owner stream in system.db —
  the 500-slot per-owner cap enforced by the decision (expunge facts,
  no post-write sweep), denied attempts still record nothing, and the
  verdict answers from the decision itself (no read-your-write wait).
  The server's dial seam is now an interface (`readmodels.DialGate`)
  with the engine-backed store kept as the import source and rollback
  lane; `/api/dials`, `/config.js` semantics and every TestDialGate pin
  are unchanged. A one-time importer ports legacy engine rows into the
  journal with original timestamps (crash-safe per-stream tail sync,
  app_flags marker, second boot appends nothing). Measured on this
  host: attempt dispatch ~0.8 ms/op vs the engine path's ~0.45 ms,
  deny (decision-only) ~0.03 ms, projection read ~0.08 ms.
- The go-cqrs-lite system composition root rides the container (SUPERB
  Phase 1, 2026-11-08): `system/v4 v4.17.0` (with `metaengine v4.22.0`)
  lands as ONE named eager service (`"cqrs"`) inside the samber/do
  injector — its own `system.db` journal (source-of-truth + projections
  instances on one sqlite engine, WAL), started with the app's boot,
  drained by the container cascade (`GracefulClose` under a 10s bound).
  The projection host carries a persistent dead-letter store (poison
  events dead-letter after 3 failures instead of wedging the worker;
  test-pinned), and `/healthz` gains an optional non-critical `cqrs`
  leg that names a failed or lagging projection worker. Zero routes
  change; the only new observable is the `system.db` file and the
  health leg. The backup oneshot, drill, VM assertions, module check
  and README restore path all carry `system.db` from this train on.
- The CRM new-contact template key (`crm.create_url`) and the
  "New contact in the CRM" affordance are documented and translated
  (2026-11-08), completing the CRM create-link train's dictionary and
  operator-doc halves.
- The thread search is shareable (2026-11-08, pack A5): the debounced
  search fetch pushes `/messages?q=…`, so a typed query survives a
  share or refresh (the server's full-page render already filtered on
  `q`) and the back button unwinds the query stepwise; a failed fetch
  pushes nothing, and the popstate restore re-fetches without
  creating the entry it just unwound.
- The missed-calls badge clears when the Recent calls panel lands
  (2026-11-08, pack A4b): the History panel's arrival now clears the badge
  whatever the door was (nav link, palette entry, language re-fetch) —
  the panel opening IS the review happening. The M38 honesty arm keeps
  its home: a failed History load clears nothing.
- Templ form-POST rate buckets (2026-11-08): every write lane outside
  `/api/*` now rides a keyed bucket by cost class — compose (messages/fax
  send, resend, AI draft, draft approve) at 20/min, contacts forms at the
  import grade, state toggles (flags, snippets, read, voicemail delete,
  draft mode/discard) at the hook grade. The 429 carries
  `Retry-After` and a `.wp-error` element, so htmx swaps the honest copy
  into the tab instead of discarding it.
- Metrics fencing in the NixOS module (2026-11-08): a non-loopback
  `settings.addr` with the generated Caddy vhost disabled now emits an
  eval-time warning naming the exposed monitoring surfaces
  (`/metrics`, `/version`, `/openapi.json`, the health probes) and the two
  closes — `caddy.enable` or a loopback bind. Loopback defaults and caddied
  shapes stay silent; pinned by the `metrics-fencing` module check.
- Freeform literal-secret guard in the NixOS module (2026-11-08): a
  secret-shaped `settings` key (`*secret*`/`*token*`/`*password*`/…) carrying
  an inline value now fails the deployment's eval, naming the key — inline
  secrets used to render straight into the world-readable config JSON. The
  sanctioned lanes (`*_file` keys, `/run/…` values, `environmentFile`) stay
  clean; pinned by the `literal-secret-guard` module check.
- CSP violation reporting (2026-11-08): the strict CSP now carries `report-uri
  /csp-report` + `report-to csp-endpoint` (with the matching
  `Reporting-Endpoints` header on every response), and `POST /csp-report`
  journals one greppable `csp_report` line per accepted report — a live
  XSS-class event becomes observable instead of silent. Session-free by
  design (the browser delivers without credentials); the fences are a tight
  per-host bucket (30/min, burst 10), a 4 KiB body cap (honest 413), and
  best-effort 204 for malformed reports.
- `paperless.token_file` (2026-11-07): the inbound-fax archive's bearer can now
  come from a runtime file via the same systemd `LoadCredential` lane as
  `crm.token_file`, so the token never has to sit in the config JSON. The field
  previously did not exist — a deployment setting it got the key silently
  dropped and a misleading "token is set without paperless.url" boot failure.
- Documentation health is now enforced, not remembered (2026-11-07): the
  docs gates are a pinned flake package present in the devShell CI enters and
  run as their own CI step, so a docs drift reds the build instead of waiting
  for a session to volunteer. The wrapper also refuses to certify the newest
  status report when it carries no harvest section, closing the "fresh" verdict
  that a report with nothing to check used to earn.
- CHANGELOG coverage is checked (2026-11-07): a pull request that changes
  product code without an `[Unreleased]` line now fails a dedicated job, so the
  ratified bar has teeth instead of being a preference nobody could verify.
- The frontend-UX fix train (2026-11-07): the UX review's 67 findings land
  as one train — the dark accent ink now passes WCAG AA, the signed-out
  page drops the tab row and centers the login, Settings reads in three
  audiences, archive asks once, double submits are guarded (login,
  composer, contacts), a live call protects itself in the tab title and
  on beforeunload/logout, focus survives the swaps that replace nodes,
  the palette works from a touch button, the ring and dock render
  contact names, missed-call counts survive a failed History load, the
  Admin tab gains a find filter and its read-only badge, forms carry
  maxlength/spinners/disabled buttons, the DTMF trail and the reconnect
  pill speak honestly, and the type scale and geometry collapsed onto
  tokens. Findings: docs/review/2026-11-07_01-51_frontend-design-ux-review.html.
- Declarative per-owner retention caps (2026-11-06): the dial windows and call
  transcripts now declare their per-extension bound instead of hand-looping an
  expunge after every write, which is what let one owner's flood compete with
  another's rows. The per-call transcript floor stays a loop, because a cap
  still addresses one group and the floor needs owner-and-call nesting.
- Typed response headers in the API contract (2026-11-06): the 17 throttling
  responses now declare `Retry-After` as a header in `/openapi.json` instead of
  only describing it in prose, so a generated client can read the wait time.

### Changed

- CRM machine calls now ask for JSON explicitly (2026-11-07): the client states
  an `Accept` header, so a proxy in front of a CRM that shares an origin with
  its human UI can no longer answer HTML that then reads as a decode bug.
- A saved post-call note now refreshes every open tab (2026-11-07): the save
  publishes a payload-less live-update nudge the way reviews already did, so a
  second tab showing the same call stops holding a stale note box. The
  generated wire contract also declares the review nudge it had shipped
  undeclared.
- The command palette's touch button now announces its state: it names the
  dialog it opens and reports whether the palette is showing, so a screen
  reader user is no longer told the palette is closed while it covers the page.
- Panel load failures speak (M20): a failed voicemail reload no longer
  shows the auth-failure line for a network error — it names the real
  cause — and the call-history and contacts loads announce a warning
  toast on failure instead of silently leaving the panel stale.
- The JSON contracts ride catalog v4.13: the transcript upload declares its
  multipart body, and the fabricated server entry that the asyncapi export
  used to invent is gone.
- The Reports tab's stat cards render through one `reportsStat` component
  (2026-11-06): the six hand-rolled card blocks in the totals grid collapsed
  into a single home, render-diff-proven byte-identical, so a future card
  change cannot miss one of six copies. Pinning view tests added.
- One-command documentation health check (2026-11-06): `scripts/docs-gates.sh`
  runs the documentation ritual in the order that actually works — format
  first, then the issue gates (harvest freshness, struck-verdict evidence,
  routing, archive cadence), then a damage detector for the table-shape rot a
  formatter pass can leave behind. Thresholds live in `.docs-gates.json` and
  are ratchets: each pins today's measured backlog so a NEW problem turns the
  check red while the old one drains, and they can only be lowered.
  `scripts/status-index.py` now formats its own output, so regenerating the
  report index no longer leaves the tree dirty.
- Live-call context beside the island (2026-11-06, issue #10): while a
  call is up, the phone column shows who is on the line and what is
  outstanding with them in the CRM — the same company/deals/follow-up line
  the conversation strip renders, from the same helper. The shell asks once
  per remote and empties the slot when the last call ends; every degraded
  answer (seam off, unknown number, CRM down) is an empty body, so the slot
  never holds an empty shell, a spinner or an error. Session-gated, because
  the answer is resolved with the server's CRM token.
- Ring tones follow the audio output picker (2026-11-06, issue #10): the
  chosen device now carries both halves of call audio — the remote stream
  and the locally generated ring — through WebAudio's `setSinkId`
  (feature-detected). On a multi-output desk the ring lands where the
  operator's headset is instead of on the system speaker, and choosing
  "Default" now moves the call audio back (it was silently skipped).
  Browsers without the WebAudio half keep the room alarm.
- Reports tab (2026-11-06, issue #12): the call log's arithmetic beside
  the log itself. A pure projection (`internal/reports`) over the same
  CDR page History lists — total talk time, calls split by direction and
  outcome (two independent axes, so an outbound call that never
  connected is neither), a per-day talk-time ladder, the busiest hour
  buckets, and the contacts that consumed the most time, CRM-named when
  the integration is configured. The current ISO week is measured
  against the new optional `reports.weekly_talk_budget` as one bar,
  flagged when the week overspends. Nothing is stored and nothing is
  reconstructed: the same records always reproduce the same numbers, and
  records whose start timestamp cannot be parsed still count in the
  totals (reported as "without a readable timestamp") so the ladders are
  never silently short.
- `crm.ca_file` (2026-11-06, issue #9's in-repo half): an optional
  PEM bundle that vouches for the CRM vhost's TLS chain, trusted by the
  CRM client ALONE. A private-CA CRM (the usual `*.cloud` vhost) no
  longer forces host-wide `security.pki` trust or a process-wide
  `SSL_CERT_FILE` — both of which would vouch for every TLS connection
  the machine makes, the OIDC issuer included. The bundle is additive
  (system roots stay valid), read and parsed at boot, refuses the boot
  with `crm.ca_file` when missing or certificate-free, and the NixOS
  module gains the matching `services.webphone.crm.caFile` (a plain
  host path: a CA certificate is public material, so it never rides
  `LoadCredential`). Zero config stays byte-identical.
- History review-state SSE nudge (2026-11-05, F89): every call-review
  artifact save (pending at dispatch, present when the AI draft lands,
  failed on a refusal/outage) publishes one payload-less `review` SSE
  event, and an open History tab re-fetches its rows on it (filters
  preserved) — a pending review row no longer sits stale until the
  next manual fetch. The projection is the Notifier's policy table;
  the detached review job reports through an explicit `Notify` seam
  (nil-safe for test compositions).
- CRM name links reach the last two surfaces (2026-11-05, closing the
  CRM data-mesh deferred tail): a voicemail caller the CRM resolves
  now renders the linked profile name (same new-tab/noopener contract
  as the other three surfaces), and the drafts panel's caller labels
  (pending, frozen, suppressed) render linked with the dialable number
  kept beside them. Zero CRM config renders byte-identically to the
  pre-integration product on both surfaces.
- Admin surface: read-only visibility across every line (2026-11-04).
  An account carrying `admin: true` on the shared `auth.users` mapping
  gets an Admin tab (`/admin`) with the account inventory (live session
  counts included), the phone-numbers inventory (identities + mapped
  lines), every line's conversations (read-only transcript at
  `/admin/threads/{id}`; attachments and fax documents stream through
  admin-gated fallbacks on the owner-scoped routes), every fax job,
  merged per-line call records (one CDR page per mapped line, sourced
  with that line's own directory credentials) and every transcribed
  call. Admin is a property of the identity, resolved per request from
  the live mapping — nothing is minted into the session, so a config
  demotion bites on the admin's next request, and a deployment with no
  admin configured stays byte-identical (every admin route answers the
  styled 404 for everyone). Owner-scoping stays the rule everywhere
  else: the only cross-owner reads are the deliberate `*Any`/`ListAll`
  seams, reachable solely from admin-gated handlers and pinned as such.
- Post-call note editor on the island's ended card (2026-11-04, issue
  #11): when a call ends, the card now carries a draft box over the SAME
  note slot History renders (`PUT /api/calls/{id}/note`), so the
  conversation is written down at the hangup moment with zero
  navigation. A save collapses the editor to a saved line; the
  note-list-full 409 and any failure keep the draft editable and
  announce the reason (hand-written content is never silently
  expunged). Pinned by island tests (`calls-note.test.mjs`).

### Fixed

- The note-dispatch error code is registry-visible again (2026-11-08):
  the shared dispatch-error helper passed its `<seam>.<op>` code as a
  function parameter, which the arch registry scan cannot resolve, so
  `TestErrorCodeRegistryIsFresh` went red. The two write doors now share
  one scanner-resolved const (`cqrs.note_dispatch`) — the failing
  operation is the dispatch, not a door's save — and the decision
  verdicts and per-door codes on the build path are unchanged.
- A flaky CRM transport under parallel tests (2026-11-08): the
  no-CA client rode the process-global `http.DefaultTransport`, and
  every `httptest.Server.Close` in the test binary closes idle
  connections on exactly that global transport, so one test's cleanup
  could break another test's in-flight round trip
  (`TestContactContextFailureClassesStayDistinct`). The client now
  clones the default transport (the CA path already did), giving the
  seam its own connection pool; production behavior is unchanged.
- A red-main loop between the openapi golden test and dprint
  (2026-11-08): the wire render carries no trailing newline but dprint
  requires one, so the two gates could never both pass — the test now
  pins the document bytes and tolerates exactly that one EOF newline,
  and `-update` seeds the golden dprint-canonically.
- The docs-health battery's CI leg red-ed twice on its first day
  (2026-11-07), both times only off this workstation: the wrapper
  fail-closes on a missing dprint that the devShell borrowed from the
  host PATH (now `pkgs.dprint` rides the shell itself, formatting pinned
  by the wasm plugins in dprint.json), and the annotate gate then counted
  373 findings against a ratchet pinned at 205 because the default
  depth-1 checkout left most git-history references unresolvable (the
  fast-checks checkout now fetches full history, like the changelog-guard
  job already did).
- A voicemail caller carrying only a withheld-name (CIDName, no CID
  number) rendered `Name ()` with an empty parenthesised number — the
  bare name is the row label now (2026-11-05).
- The chat-network lanes never started (2026-11-04, found by the
  go-retry closeout's research step): `wireChatNetworks` was born
  without a caller on 2026-10-23 — the matrix `/sync` and signal ping
  receiver loops existed only as uncalled closures, so a matrix/signal
  deployment received no inbound messages and outbound chat-network
  sends answered "unregistered network" even with correct config.
  `App.Start` now wires and runs the config-gated loops under the app
  context; a lane exiting while the app lives logs an Error naming the
  coded reason. A fake-homeserver test proves the sync actually
  arrives (it fails on every commit before the fix).

- daemon-audit deduplication (2026-11-04): the */15 watcher filed one
  identical ci-red issue per run while the flagged commit stayed HEAD —
  199 duplicates accumulated because titles carried the literal ref
  `HEAD` instead of the resolved sha, making every flag indistinguishable
  and un-dedupable. `scripts/daemon-audit.sh` now resolves the ref to a
  real sha before anything else (titles become per-sha) and skips filing
  when an open ci-red issue with the same title already exists, matched
  on the fresh list API rather than the lagging search index (a
  search-based check raced its own creation during verification).

### Changed

- Enabling the health dashboard now logs a boot WARN naming where its
  authentication fence lives (2026-11-04, the fence decision): the
  dashboard ships no app-side authentication by design — the reverse
  proxy is the fence (module default: operator SSO gate in
  forwardAuth mode, loopback-only otherwise), and an app-side
  middleware was declined because the app cannot see client
  addresses behind a proxy and a header gate would duplicate the
  module's fence mode as a second config home. The WARN makes the
  contract visible at the moment the surface turns on.

- Chat-network reconnects jitter and stop on permanent failures
  (2026-11-04, the go-retry adoption): the receivers' shared backoff
  ladder now computes each wait with go-retry's `ComputeDelay` —
  exponential doubling with up to 50% additive jitter, hard-capped —
  instead of deterministic doubling that made every lane reconnect in
  lockstep after a shared-server restart. A Rejection-classified
  failure (a revoked matrix token, a signal daemon that refuses)
  stops the loop with a loud Error instead of retrying forever;
  transient and infrastructure failures keep retrying. Successful
  rounds reset the ladder to 1s.

- The two machine-readable root documents answer conditional GETs
  (2026-11-04, T16 of the fleet-libs closeout): `/openapi.json` and
  `/manifest.webmanifest` carry ETags (go-etag/server middleware) and
  answer a matching `If-None-Match` with a bodyless `304 Not Modified`
  — revalidating the generated API contract (fetched with
  `Cache-Control: no-cache`) no longer costs the full document body.
  The mount IS the skip set: only those two handlers are wrapped, so
  the no-store fences on session/credential surfaces are untouched by
  construction (`TestConditionalGETRootDocuments` pins the 304/weak/
  stale behavior and asserts `/config.js` carries no ETag).
  `/version` deliberately stays bare.

- Blob persistence is now crash-durable (2026-11-04, the fleet-libs
  audit's top finding): `blob.Save` — the one runtime write path for
  attachments and fax PDFs — rides go-atomic-write (fsync file, atomic
  rename, fsync directory) instead of a bare `os.WriteFile`. A power
  loss can no longer leave a database row referencing truncated or
  zero-length blob bytes (for inbound faxes that row is the only copy).
  Write ordering was verified file-then-row at all four call sites, so
  "Save returned" now implies "content on stable storage" exactly when
  the referencing row can land. The `webphone catalog` and
  `webphone contracts` spec writers ride the same library's
  `WriteIfChanged` (no torn writes, no mtime churn on identical reruns).

- Request-body caps consolidated onto `httputil.MaxBodySize` (2026-11-04,
  the standing 2026-09-24 audit finding): the fourteen JSON surfaces
  (login, line switch, the five passkey ceremonies, contacts save, call
  log, notes, disposition, push-device registration, transcribe,
  transcript save) are now capped by a route-table middleware mount
  instead of fourteen inline `http.MaxBytesReader` wraps — same
  mechanism, same limits, same responses; the cap is now visible beside
  each route's rate limiter. `api.JSONBodyLimit` is the one home for the
  4 KiB small-JSON guard. The two deliberate funnels (the multipart
  action prologue and the provider-hook JSON decoder, each the single
  cap home for several routes) keep the stdlib wrap with written
  rulings at the site, and a new test pins that an oversized login body
  still answers 400 without minting a session.

- go-health bumped to v0.9.0 (2026-11-04): probe JSON can never emit
  invalid UTF-8 — the library now coerces every response string at its
  serialization seam, so a driver error carrying raw bytes turns into
  U+FFFD instead of refusing to marshal. No webphone code changed: the
  coercion lives inside the library's single write seam, and webphone
  never marshals a health response itself. The coordinated wave also
  required go-health-dashboard v0.13.0 (the previous pin predates the
  go-health v0.9.0 API); its release commit was already pushed upstream
  with the tag missing, so the closeout train verified the commit green
  in a detached worktree and tagged it to unblock the fleet.

- Fax status badges ride the templ-components Badge component
  (2026-11-04): the fax row's status chip renders `display.Badge` with
  a dedicated status→tone table (queued/sending amber, transmitted/
  received green, failed red) instead of hand-rolled `wp-status-*`
  spans — same localized labels, one consistent badge shape shared
  with the rest of the shell, dark-mode variants from the library's
  token set. The messages badges stay hand-rolled deliberately: their
  classes are pinned test contract DOM that styles the failed message
  bubble, and the delivered checkmark is an asserted affordance.

- The call-note list-full error is now classified Conflict (2026-11-04):
  the note cap is the one list cap whose HTTP surface answers 409, and
  the error family now agrees (the owner's state conflicts and can be
  resolved by deleting another note — the Conflict contract). Wire
  behavior unchanged; the error taxonomy and docs/error-contract.md
  row are honest about it. The sibling caps keep their Rejection
  classification: their 422 answers are correct as-is.

- Asset revalidation rides the go-etag entitytag package (2026-11-04):
  the hand-rolled If-None-Match list comparison for embedded assets is
  replaced by the library's RFC 7232 matcher — the same sha256 content
  ETags, now compared with the spec's weak comparison (a `W/`-prefixed
  candidate matches correctly instead of being compared character-wise)
  and wildcard handling straight from the spec. The 304 contract is
  unchanged and pinned by the existing asset revalidation test.

### Added

- Unknown configuration keys warn at boot (2026-10-30): one `WARN` line
  lists the key paths a binary does not know (never values), so a config
  written for a newer webphone on an older binary shows up in the journal
  instead of silently vanishing — the pin-gap that kept the deployed PBX
  lying about fax. Dynamic-key maps (`identities`, `auth.passkey.users`)
  are exempt; a clean config logs nothing.

- The Settings fax row is now unconditional and symmetric (2026-10-30,
  owner decision): every deployment states its fax lanes — "sending and
  receiving available" when both are up, the named missing half with its
  reason when not. This ends the Settings byte-parity era deliberately;
  the four combinations are pinned by a view test.

- The Settings panel states the Paperless archive seam (2026-10-30,
  the capability audit's one real gap): a row renders only when
  `paperless.url`+`paperless.token` are configured, saying inbound
  faxes are copied to the archive — the config fact, never an uptime
  claim (the copy is fire-and-forget; the blob store stays the storage
  truth). Off renders no row; the zero-config panel is byte-identical.

- The Settings gateway row is renamed "Message gateway" (2026-10-30):
  fax is a declared lane of its own with its own row, so the gateway
  row claiming fax was the small lie in the other direction. EN and DE.

- The Fax tab states what the deployment can actually do (2026-10-30):
  `fax.send` and `fax.receive` declare the two lanes independently. With a
  lane off, the panel keeps stored faxes and document links, drops the
  affordance it cannot honour, and says in place which half is missing
  (Settings gains a fax row naming it; SSE payloads agree with the full
  render). Both off renders one combined "Fax is not available on this
  server" notice. Unset keeps both on, so the zero-config product is
  byte-identical; the shipped PBX stack — one voice DID, no outbound fax
  provider — declares both off instead of offering a send form whose only
  possible outcome is a failed job.

- CRM contact context beside an open conversation (2026-10-29): when the
  optional CRM is configured and publishes context for the caller, opening a
  conversation shows one quiet line of what is outstanding with them — their
  company, the deals in flight with values, the number of open follow-ups and
  the next one due, and how long since the last touch. Fetched for that one
  contact only (never for list rows), cached for two minutes, and entirely
  absent when the CRM is off, the number is unknown, or the CRM does not
  publish the product — no empty shell, no error surface.
- Caller names are links into the CRM (2026-10-29): setting `crm.contact_url`
  to a template such as `https://crm.example/contacts/{id}` turns a resolved
  caller's name in Messages, Fax and History into a link to that contact in the
  CRM, opened in a new tab so a live call is never unloaded. Unset means plain
  names, exactly as before; a number with no CRM match stays raw text.
- CRM call outcomes now arrive in the CRM's own vocabulary (2026-10-29): the
  phone's dispositions are translated (`answered` to `connected`, `missed` to
  `no_answer`, `failed` to `disconnected`, voicemail and IVR verbatim, and an
  honest `unknown` recorded as "no outcome" rather than a guess). Previously
  the raw phone vocabulary was sent, which the CRM now rejects — every answered
  call would have failed to journal.

### Changed

- The CRM integration speaks to the CRM only about phone numbers (2026-10-29):
  a Matrix or Session conversation no longer has its address sent to the CRM's
  number lookup, which answered such a value with an error that was never
  cached and so repeated on every render. Signal conversations, whose
  addresses ARE phone numbers, now get the same CRM context as SMS instead of
  a name with no context beside it.
- The CRM seam carries contact identity, not just a name (2026-10-29): the
  integration now returns the CRM's own contact reference alongside the display
  name, which is what makes a resolved caller reachable at all. Views receive a
  single projection (`CRMContacts`) rather than a bare number-to-name map, so a
  caller's name and its link can never disagree.

- Inbound Signal attachments (2026-10-29): setting `signal.attachments_dir`
  to signal-cli's received-attachment directory arms inbound media — files
  arrive in Messages like MMS (5 per message, 10 MiB each, honest
  content type; per-attachment failures keep the text, nothing drops a
  whole message over one bad file). Without the key the attachment fence
  stays exactly as it was: skipped loudly, text-only.
- Caption-lag honesty for live transcription (2026-10-29): each segment now
  carries its real capture stamp (persisted rows previously shared the call
  start, so History could not show when words were actually said), and when
  the provider answers a segment more than three capture cycles late the
  operator hears one polite announcement per lag streak — a slow provider
  no longer drifts the captions silently. A punctual segment re-arms the
  warn, and capture itself never pauses.
- Messages master–detail on wide layouts (2026-10-29): opening a conversation
  keeps the conversation LIST beside it instead of replacing the tab, so
  switching threads no longer costs the reader their place. The rail marks the
  open conversation for assistive tech, and a failed list read degrades to the
  previous single-column conversation rather than hiding it behind an error.
  The split engages from the tab COLUMN's width (a CSS container query), so
  collapsing the phone panel widens it automatically — one layout, no second
  render path, and narrow windows keep the exact pre-change behaviour.
- Collapsible phone panel (2026-10-29): a header control hides the phone column
  on desktop so a wide tab gets the full page width. The choice is remembered
  per browser and applied before first paint (no layout flash), and a live call
  always re-expands the panel because hiding the phone mid-call is never what
  the user meant. The phone itself is untouched — collapsing hides the column,
  never the registration.
- Shell geometry tokens (2026-10-29): the island's column bounds, the content
  ceiling and the shell gap are now custom properties, so the collapse and the
  grid cannot drift apart.

- Cooldown state in the dial typeahead rows (2026-10-29, issue #7 owner
  ruling): `GET /api/dials` lists the signed-in extension's ACTIVE cooldown
  windows (newest first, capped, expired windows skipped lazily), and the
  dial typeahead decorates matching contact rows with the remaining wait —
  the state is visible where the number is PICKED, not only after the gate
  denies the dial. The cache is server truth (refreshed debounced and after
  every gate consult; a local guess would lie after a reload or on the
  second device), a failed fetch hides the decoration — it never blocks a
  dial — and the remaining-window phrasing moved to one home in
  dialgate.js shared by the chip and the rows.
- Durable automatic call review with its History render (2026-10-28, issue
  #8 train): a media call that settles with the textagent seam on now
  dispatches the same AI draft the manual summarize button asks for as a
  detached job (`POST /api/calls/{id}/review`, 202 — replay answers
  `duplicate:true` without a second agent round trip, an outage stays
  retryable because the idem window records successes only), the verdict
  lands in a readmodels `call_reviews` slot (one per owner+call, wholesale
  replace semantics, 2000/extension REJECT cap like the notes — never
  silent eviction, rides readmodels.db and its backups), `GET
  /api/calls/{id}/review` reads it back (present with draft dims, pending
  while the job runs, failed on a refusal/outage; absent is the empty
  body), and the History tab renders the state under the transcript —
  draft text + confidence when present, honest pending/failed lines
  otherwise, a "review not configured" chip when the seam is off, nothing
  when there is no review to show.
- Durable agent-action audit read model (D5, 2026-10-28 — the F107
  trigger armed by the multi-actor substrate): every `agentAudit` line
  now DUAL-WRITES into a readmodels `agent_audit` collection
  (append-only, owner-scoped, 500/extension cap with the
  oldest-first trim, rides readmodels.db and its backups). Settings
  grows a "Recent agent actions" section (`wp-agent-audit-*`,
  conditional on rows-or-seam) answering "who approved what, when"
  without journal archaeology — actor (login email, else the line),
  event, outcome, subject, stamp; the greppable journal line stays
  the operator-grep surface, a nil store degrades to the line alone,
  and the identity seam (usermgmt.db) remains untouched.
- Per-remote redial cooldown, advisory with a one-shot override
  (issue #7, 2026-10-28): `dial.cooldown` (a duration, off by default
  = byte-identical product) arms a per-(extension, remote) window in
  readmodels (`dial_windows` + `dial_overrides`, restart-proof, rides
  the backup set). Every dial path funnels through one pre-invite ask
  (`POST /api/dials`): allowed records the attempt; a remote inside its
  window is denied — nothing recorded, a retry loop cannot extend the
  window it fights — and the island renders the state INLINE (last
  call age + time left) with a "Dial anyway" chip whose click spends
  the remote's one-shot override server-side, never a modal. The gate
  advises, it never traps: 404 (off), a store failure, or an
  unreachable server all dial anyway, and the off verdict is latched
  for the page's life. Denied verdicts carry `last_at` + `window` so
  the phrasing needs no guessing.
- Line switcher for mapped multi-line users (D1, 2026-10-28): the
  session identity now carries every extension mapped to the signed-in
  user (`extensions`), and more than one renders a JS-created select
  next to the whoami line. `POST /api/session/switch` (session-gated,
  CSRF, tight PBX-bound rate bucket, registered only when the identity
  layer is wired) re-mints the session for another extension mapped to
  the SAME login email: the target's directory password is sourced
  fresh from its password file, directory-verified, the old session row
  deleted after the successful mint, CSRF rotated, and one
  `auth switch email=… 1000 -> 1001` audit line records the human move.
  The client reloads — the boot probe re-registers, resubscribes and
  re-renders every surface for the new line (one boot path, no
  half-switched state); a live call blocks the switch (the reload would
  tear it down); extension logins never switch (they authenticated
  exactly one line); switching to the current line is an idempotent
  no-op.
- Sessions remember who minted them — the multi-user substrate
  (2026-10-28): passkey and OIDC logins persist their login email on the
  session row (`sessions.login_email`, guarded idempotent migration;
  empty for the classic extension login, byte-parity). The agent-action
  audit lines (`agent approve/discard/mode/auto_review`) and the logout
  line name the HUMAN actor (`actor=<email>`) alongside the extension —
  two people sharing one line are finally distinguishable in the
  journal. whoami resolution prefers the session's own mapped user via
  the new `authmap.MappedByLogin` (a shared extension's plain lookup is
  now deterministic, sorted by email — it was Go-map random before), and
  the drafts panel renders each pending draft's age (`· 2h`, raw agent
  stamp on hover) — the review-urgency signal a future veto-window mode
  will surface. Design + tiers: docs/planning/2026-10-28_21-54_SUPERB-multi-actor-hitl-pareto-plan.html.
- Composing a NEW conversation now rides the network the address shape names
  (2026-10-28, chat lane v2): `domain.ParseComposedAddress` detects the two
  unambiguous chat-network shapes — a Matrix `@localpart:server` and a Session
  `05…` id — and routes them through the sender registry, everything else
  staying the sms dialable lane. The compose form's field (placeholder and
  aria label in both languages) names the Matrix form; the `inputmode="tel"`
  hint is gone. Signal stays compose-born-inbound by design: its phone-shaped
  addresses are indistinguishable from sms, so a Signal conversation starts
  from its inbound message and continues in that thread.
- Matrix read receipts now advance outbound delivery (2026-10-28, chat lane
  v2): the sync receiver consumes the room's `m.receipt` ephemera and a
  peer's `m.read` on the homeserver event id — the sender's provider ref —
  flips the outbound bubble to delivered through the SAME
  `messaging.Service.DeliveryReceipt` path a provider webhook takes (verdicts
  are legal from every state by the delivery machine's own table). Own read
  echoes are skipped; receipts for events webphone never correlated
  (inbound messages, other clients) answer `store.ErrNotFound` and are benign.
  The `chatloop.Sink` contract grew the `RemoteRead` leg — compile-time
  complete, both receivers' fakes carry it.
- The federation hub's inventory page now links webphone's wire contracts
  (2026-10-28): the exported eventcatalog service page carries an
  EventCatalog `specifications` block, and `webphone catalog` renders BOTH
  spec files into the export tree — the AsyncAPI doc from the same pure
  generator behind `webphone contracts` and the OpenAPI doc from the pure
  render behind `GET /openapi.json` (newly exported as
  `server.RenderOpenAPIContract`). Pinned by a cmd-level test (spec bytes +
  frontmatter references) and a domain-level specification pin.
- An advisory Tailwind-artifact freshness lane in CI (2026-10-28): the
  committed `tw.css`/`login.css` had drifted from their inputs (the agent-UX
  and review trains changed views without rebuilding; a 10-25 refresh had
  shipped 15 unreferenced utilities the other way). The new `tw-freshness`
  job rebuilds both artifacts via `scripts/build-tw-css.sh` — byte-stable by
  construction: flake-locked tailwind, module-cache sources pinned by go.mod,
  staged tree — and diffs against the committed bytes. Advisory like
  `reproduce-first` (the daemon pushes in-flight view edits before a train's
  tail rebuilds); both artifacts were rebuilt and committed with the lane.
- The shell's time reads go through one injectable clock seam (2026-10-28):
  `shell.js` read the error-throttle clock through an optional
  `window.__wpClock` global that no spec ever installed, while the specs
  monkey-patched `Date.now` to fake the throttle window. All time reads (the
  throttle and the relative-time tick) now go through one replaceable holder
  exported on the module seam; the specs drive the holder and the global is
  deleted (type-gate plan item 19).

- Island type gate (2026-10-27): every served JavaScript file — the SIP
  island's ES modules, the shell glue, the theme preload and the enrolment
  page, 26 files — is now checked by `tsc --checkJs --strict`
  (`tsconfig.json`, wired as the `island-typecheck` flake check). The
  campaign retired 680 type errors to zero and, along the way, fixed real
  defects the compiler could see and nobody had: a failure reason compared
  against a number that was declared as a string (so the reason switch could
  never match), a declined passkey prompt dereferencing `null`, three
  screens rendering "undefined" from optional fields, and a dial-button
  handler that assigned to undeclared variables (a strict-mode
  `ReferenceError` on every click). The project's own pins refuse a shrunken
  include, a second exclusion, a disabled `strict`/`checkJs`, or a bare
  `@ts-ignore`; the vendored sip.js bundle is the single carve-out.
- `errorMessage` in the shell glue (2026-10-27): a thrown value is narrowed
  in one place — Error, string, plain object or null all render something
  readable — so the transcription failure line can no longer print
  "undefined".
- A JavaScript syntax gate in the pre-commit hook (2026-10-28): every staged
  file under `internal/web/assets/` is checked with `node --check` before the
  commit lands (vendored bundle skipped; a missing node is a warning, never a
  block). The island type gate and oxlint only run inside `nix flake check`, so
  a syntax error used to survive for hours — three did, and the auto-commit
  daemon committed one of them twice. `scripts/pre-commit-guard-selftest.sh`
  pins six cases now, including the ES-module and vendored-skip boundaries.
- `docs/type-gate.md` (2026-10-28): how to add a served file without breaking
  the type gate — the three annotation patterns, the two forbidden escapes,
  the commands, and the two properties the pins defend (no excluded red file,
  no narrowed include).

### Changed

- History and Voicemail no longer claim emptiness they cannot know (2026-10-29):
  when the phone API cannot be reached, the panels show the error alone instead
  of pairing it with "no calls recorded" / "no voicemail" or a zeroed counter.
  An unreachable provider means unknown, not empty.
- `go-health` bumped to v0.8.1 (2026-10-28) — the CI-green re-cut the rest of
  the fleet runs. The bump shipped without its vendored-module hash, which is
  the class that has red-ed main three times now; the hash was re-derived from
  this checkout and the build plus a live smoke (48 + 4 + 8, zero failures) are
  green on the resulting binary.
- Backup-unit sandbox parity (2026-10-27, nix-review train): the
  `webphone-backup` oneshot now runs under the same systemd sandbox as
  the main unit (the ProtectClock/Hostname/Kernel* family,
  RestrictAddressFamilies AF_UNIX-only, RestrictRealtime/SUIDSGID,
  LockPersonality, MemoryDenyWriteExecute, empty CapabilityBoundingSet,
  SystemCallArchitectures=native, SystemCallFilter @system-service) —
  it reads the same private data the main unit guards. Verified by the
  KVM backup VM test, which still runs the oneshot green.
- NixOS module seam split (2026-10-27, nix-review train): the oauth2 and
  crm typed seams now live END TO END in `package/oauth2.nix` /
  `package/crm.nix` (options + eval-time assertions + settings +
  LoadCredential wiring; the shared https-URL check in `package/lib.nix`),
  taking `package/nixos-module.nix` from 463 to 291 lines — every module
  file back under the ~300-line guideline. The webphone-module check
  rebuilds to byte-identical outputs, pinning the restructure as
  behavior-preserving.
- Filter selects render their rows through one component (2026-10-27): the
  History verdict filter spelled out six `<option>` rows and the drafts
  picker one, a seven-member clone group the dedup gate reads as new
  duplication. Both now feed a shared `filterOptions` component from typed
  option builders, so the row markup exists once and the rendered bytes are
  unchanged (pinned by a Go test).
- Dedup baseline carries four adjudicated template groups (2026-10-29): the
  10-28 agent-audit section and the P2 island toggle plus rail row landed
  clone groups the gate correctly flagged; all four were ruled intentional
  parallel markup (registry rows in docs/dedup-registry.md) and the baseline
  was re-recorded with the CI-pinned detector so the clone gate is green
  again — no template bytes changed.

### Fixed

- The dial gate's allowed verdict leaked cooldown state and the off state
  leaked a config key (2026-10-29): an allowed answer carried the denied
  ask's `last_at` + `window` echo (contradicting the endpoint's own DTO
  contract — those are the cooldown-phrasing state of a DENIED verdict),
  and `/config.js` shipped a zero `dialCooldownSeconds` when the gate was
  off because encoding/json/v2's `omitempty` keeps zero numbers, breaking
  the opt-in-off byte-identical promise. Allowed verdicts are now exactly
  `{"allowed":true}` and the config key is present only when a cooldown is
  configured.
- Live transcripts stop repainting a settled call (2026-10-29): a
  segment still in flight when the call ends no longer announces a
  caption for a call nobody is on, and no longer re-creates the call's
  in-memory segment log (one entry per hung-up call, for the rest of the
  tab's life). Teardown now CLOSES the log (`closeCallSegments`, which a
  new capture for the same id reopens) instead of only clearing it;
  the segment itself still saves, because the audio really was heard and
  the durable History row wants the tail. The dial gate's unreachable
  log line also names the cause instead of dropping it.
- The whitespace-drift pre-commit gate no longer refuses formatter output
  (2026-10-28): a staged diff whose whitespace-only lines were the formatter's
  reflow of a neighbouring construct used to trip the byte heuristic and force
  `--no-verify`. The gate now materializes the diverging staged blobs into a
  temp tree and asks the flake's own treefmt (the exact config CI's format
  check runs) whether the bytes are canonical — clean acquits, anything else
  keeps the refusal. The daemon-audit `--ref` mode adjudicates landed commits
  the same way, so a formatter reflow no longer files a false drift flag;
  the selftest pins both directions (8 cases).
- The voicemail waveform cache no longer grows without bound (2026-10-28): the
  panel decoded a 48-bar waveform per call and kept it forever in a `Map`,
  which is a slow leak in a page that stays open all day. Oldest-first
  eviction at 48 entries; a re-decode is cheap because the browser already has
  the audio. The command palette also builds its rows once per open instead of
  on every keystroke, and the failed-send Retry looks the composer up inside
  the messages panel (the contacts forms share the `.wp-compose` class).
- The automatic review dispatch answers a queued job from one place
  (2026-10-28): the idem replay and the in-flight guard spelled the same
  202 + `duplicate:true` answer twice, so a retry contract could drift between
  them; both now call `answerReviewDuplicate`.
- Backup script path quoting (2026-10-27, nix-review train): every
  interpolated path in the generated backup script is shell-quoted, so a
  `dataDir`/`destDir` containing spaces can no longer word-split the
  sqlite `.backup`/rsync/find invocations (golden fixture regenerated).
- The automatic post-call review's settle hook read a card that is not in its
  scope (2026-10-28): the button lookup now goes through the session entry's
  own DOM handle, and the `reviewQueued` label the queued state needs exists in
  both languages — so an accepted review says so instead of throwing on the way
  to the toast, and a duplicate replay reports as already drafted.
- Error-code registry scanning (2026-10-27): a code declared as a named
  constant (`Newf(family, HealthCodeFailed, …)`) was mis-read as the message
  text, which red-ed the registry drift test while the documented row sat
  unreachable. The scanner now resolves the identifier from the file's own
  const block — naming a code is the better practice, so the tool follows
  the code rather than the other way round.

- Honest call dispositions (2026-10-27, issue #6 train): a typed
  `domain.Disposition` (answered/missed/voicemail/ivr/failed/unknown)
  replaces the island's `established ? "answered" : "missed"` guess —
  legacy outcome values demote through a table, so a voicemail call can
  no longer journal as "answered" in the CRM. The operator confirms on
  the ended card (chips, saved verdict survives a CRM outage as a
  retryable 502), the verdict rides the `call_logged` payload verbatim,
  and the history tab gains a verdict filter plus a confirmed-verdict
  badge whose unknown/absent state renders no glyph at all.
- Typed CRM deployment lane (2026-10-27, issue #9 train):
  `services.telephony.webphone.crm.{enable,url,tokenFile}` in the NixOS
  module wires the CRM token as a systemd `LoadCredential` secret with
  eval-time assertions (half shapes, knob-without-enable, store leaks
  refuse the build); `crm.token_file` joins the app config with the
  same boot-time read + both-or-neither rule as the webhook and SIP
  secrets. Off = the raw `settings.crm` lane, untouched.
- CRM health leg (2026-10-27, issue #9 train): with the CRM seam
  configured, `/healthz` gains a non-critical `crm` probe (one
  authenticated round trip against a reserved never-matched number,
  cache-bypassing); 401/403 names the credential ("rotate the CRM
  token"), other failures report the transport. The leg is absent when
  the seam is off — byte-identical `/healthz`.
- Goroutine containment (2026-10-27, error-surface train): every
  fire-and-forget/background goroutine (the post-call draft fan-out, the fax
  archive offer, the signal read loop, the retention and dedup sweeps) now
  recovers its own panics with a greppable log line — a transport bug can no
  longer kill the whole process; a containment test pins the class.
- Call-failure reasons (2026-10-27, error-surface train): a call that never
  connected settles its ended card with a human reason line and an aria-live
  announce — SIP cause mapped once (busy / number does not exist / blocked /
  far end did not answer / cancelled / no answer / code / missed class), the
  same mapping the operator disposition work must align with.
- Processing-locality labels (2026-10-27, agent UX train): the
  Settings ASR row names where caller audio goes ("processed on this
  server" vs "sent to the external provider", from the same
  config-honest `asrLocality` classifier the caption chip uses), and a
  new agent row (only when the textagent seam is wired) names the
  effective draft mode plus the review API's loopback home — an
  unreachable agent still shows the row, never a lie.
- Agent audit trail (2026-10-27, agent UX train): every drafts-panel
  action (approve, discard, mode pin/reset) lands one greppable
  `agent <event>` journal line with the actor extension, the draft id
  and the outcome — success and failure share the shape, draft body
  text never appears. The durable-journal question is decided: the
  usermgmt journal is the identity seam, so the structured line is the
  audit home.
- Post-call notes (2026-10-27, agent UX train): every History
  transcript row grows a freeform note box — Save rides the new
  session-gated `GET/PUT /api/calls/{id}/note` (one slot per owner+call
  in the readmodels engine, idempotent upsert, empty body clears, a
  full note list is a 409 because hand-written content is never
  silently expunged). A "Prefill from AI draft" button rides the
  summarize chain and inserts the draft text for a human edit — the AI
  never writes the note itself; the save is always the owner's
  keystroke. Notes live in `readmodels.db`, so the existing backup and
  restore path carries them.
- Post-call summarize chain (2026-10-26, agent UX train): a normally
  ended call now settles into a muted ended card instead of vanishing —
  Close always, plus "Summarize → draft SMS" when the textagent seam is
  on and the call carried media. The ask rides the new session-gated
  `POST /api/calls/{id}/summary-draft` (owner-scoped transcript read,
  idempotent replay `duplicate:true`, agent refusal phrasing passed
  through, dead agent → 502 and retryable). Success and duplicates
  toast the destination and nudge the nav; a failed ask returns the
  settled retryable state. Next to the header badges, an agent-mode
  pill (from the session identity's `agent_mode*` fields; hidden when
  the seam is off) makes the textagent's draft autonomy glanceable:
  click cycles the modes, a runtime pin grows a reset chip, every
  change announces politely — the Messages panel select stays the one
  settings home.

- Multi-call island train (2026-10-26): the island answers N-deep —
  a second inbound INVITE now QUEUES (ringing-queue state, banner
  stack with per-slot answer/reject, per-caller notifications,
  `A` answers the oldest ring, `Esc` rejects only the newest and
  never a live call) instead of auto-rejecting the second caller.
  Two live calls collapse into a call dock: one chip per call
  (avatar, state pill, duration; click = hold & take through the
  existing hold pending machine) plus one expanded focused card,
  with `[`/`]` focus cycling (established calls only, polite
  announce), per-call volume on the expanded card, and a held-call
  attention blip (reduced-motion respected). The live transcript
  became a bounded caption strip (30 line segments, aria-hidden —
  the polite announce path already speaks each segment) with a
  config-honest locality chip (`asrLocality`, derived from the ASR
  provider host: loopback/private/.lan = local, else remote).
- Error-agents tooling train (2026-10-26, SUPERB plan — pure tooling,
  zero product code): `scripts/error-context.py` routes an error code or
  journal line to its context bundle (registry row, seam files, family
  pin, lessons/ledger mentions, recent commits; `--json` for agents).
  `scripts/reproduce-first-check.sh` + an advisory `reproduce-first` CI
  job pin that a fix train's new tests FAIL on the merge base (kills the
  false-green class; blocking is a deliberate later flip). A */15
  `watch.yml` carries the observers: `main-red-watch.sh` files a tracker
  issue with a DRAFT ledger row + recurrence matches for a red main,
  and `daemon-audit.sh` flags auto-commit landings that touch guarded
  files or carry whitespace drift (a new `--ref` mode in
  `whitespace-drift.sh`; both verdicts advisory, state in the tracker).
  `scripts/bump-preflight.sh` pre-reads a dependency bump from the
  module proxy (capped diff, removed exported symbols, usage sites;
  fail-open offline). `scripts/incident-bundle.sh` assembles the
  evidence pack (traces window, run window, code sweep) with TBD-verdict
  doc skeletons. The KVM-gated `webphone-error-drill` VM test asserts
  the failure shape in the real module context: five-part boot block on
  the journal, exit taxonomy, restart loop, `/healthz` degrading 503
  naming the wedged leg, and `/hooks/*` failing closed without a
  secret. The LLM prose gate and agent dispatch stay UNIMPLEMENTED —
  gated sketches with decision menus live in `docs/drafts/gated-sketches/`.
- cqrs-htmx leverage train (2026-10-25): `/healthz` now carries a
  passkey-gated `projections` readiness check
  (`cqrshtmx.ProjectionReadinessCheck` over the wired usermgmt service)
  so a draining or failed projectionhost degrades readiness naming the
  failed worker — plus the `OnProjectionFailed` WARN hook in the
  identity-layer boot. `ExtensionHubs.Shutdown` closes every SSE hub
  BEFORE the HTTP drain (and again, idempotently, in the container
  cascade), so a restart with a signed-in tab releases the live
  `/events` stream immediately instead of burning the 30s drain budget.
  The identity version train (usermgmt v4.16.0, identity-model v4.14.0,
  webauthn v4.13.0) is fully landed: both test stubs return the used
  credential, WebAuthn clone detection is pinned by test (a
  non-advancing signature counter rejects the login naming the clone),
  and the durable auth-audit journal was verified in a live boot
  (LoginFailed Auth rows queryable in usermgmt.db).

- Library-owned passkey login page (2026-10-25): `/login` now renders
  the cqrs-htmx `loginpage` library page (published tag v4.13.0 —
  pinned so it rides the exact usermgmt/templ-components/httputil
  versions webphone already pins, zero dependency bumps) with the
  passkey ceremony only (no registration — enrollment stays
  token-gated at `/enroll` — and no OAuth2 buttons; the island card's
  Pocket ID link stays the SSO door). The login ceremony endpoints
  moved to the usermgmt-canonical paths the library JS drives:
  `POST /api/auth/webauthn/login/{begin,finish}` (the old
  `/api/auth/passkey/{begin,finish}` paths are gone; handlers and
  wire shape unchanged — they still mint the webphone session and
  source the SIP credential server-side). After finish, the library
  redirects to `/` where the existing island boot probe resumes the
  session. The page ships its own standalone Tailwind build
  (`/assets/login.css`, regenerated with tw.css by
  `scripts/build-tw-css.sh` — now module-cache-sourced instead of the
  dead `vendor/` path) and is the ONE HTML surface with a per-request
  nonce CSP lane (`script-src 'self' 'nonce-…'`, the health-dashboard
  pattern); every other surface keeps the strict no-inline-scripts
  CSP. The island login card replaces its passkey form with a styled
  link to `/login` — fixing a pre-existing gap where the SSO and
  break-glass links had never received the primary-button treatment.
  `webauthn.js` moved from `island/app/` to `assets/enroll/` (its only
  consumer — the island module list stays exactly main.js's import
  closure). Off by default: zero passkey config keeps `/login` a
  styled 404 and the login card byte-identical.
- loginpage dark-mode fix + visual coverage (2026-10-25, owner GO on
  the T23 extension): the login stylesheet's gray family no longer
  remaps through app tokens — the loginpage's standard Tailwind dark
  idiom needs the stock palette (the shell's remap inverted dark mode:
  light page background, invisible heading; found by the harness's new
  dark shot). The T23 visual matrix grows to 24 shots: the boot turns
  passkey on and two anonymous `/login` surfaces (island login card +
  library page) are captured cookie-less per theme, with the library
  page's OS-scheme theme driven by CDP media emulation. The build
  script now gates the non-gray @theme parity and refuses gray
  overrides in the login input, and the shell build runs before the
  loginpage sources land in the stage (a comment naming a utility in a
  sibling input EMITS it into the other build — the twice-learned
  auto-scan leak).
- Typed NixOS surface for OIDC/SSO login (2026-10-25):
  `services.webphone.oauth2.*` renders the app's `auth.oauth2` block,
  hands the client secret to systemd via `LoadCredential` (the app reads
  the unit's private copy, so no host-side group grant is needed and a
  missing secret fails the unit start, not the first login), and derives
  the callback and passkey `rp_id`/`rp_origins` from `caddy.hostName`.
  An enabled-but-half configuration now fails at eval time with a named
  fix (issuer, secret, `openid`, callback, `auth.users`, per-extension
  password files); typed and raw `auth.oauth2` for the same key is a
  conflict. Zero config keeps the generated settings byte-identical.
- Native whisper.cpp provider variant (2026-10-25): `asr.provider =
  "whispercpp"` posts the same multipart body and decodes the same
  `{"text"}` answer, but targets the server's native `/inference`
  endpoint instead of the OpenAI-compatible
  `/v1/audio/transcriptions` path; the Settings row names the kind.
  Default config is untouched.
- Live transcripts now say they persist (2026-10-25): the first
  server-confirmed segment save reveals a persistent
  "Saved to History — N segments." count on the call card (en/de),
  announced politely once per call. Failed saves change nothing on the
  card — the existing once-per-call warn toast stays the failure
  signal.
- Settings surfaces the push seam (2026-10-25): when a ring-while-closed
  transport is configured, the Settings tab gains a "Ring while closed"
  fact row (naming the live wires) and a read-only registered-devices
  list for the signed-in extension — identity and recency only, the
  wake address (token) never leaves the store. Zero push config keeps
  the panel byte-identical (the chat-lane conditional pattern).
- Machine-API contracts generated from the wire types (2026-10-24):
  `/openapi.json` is no longer a hand-written 227-line constant — it is
  RENDERED via go-cqrs-lite/catalog from the same named DTOs the
  handlers decode and encode, now covering ALL eleven session-gated
  JSON surfaces (session ×3, csrf, contacts ×3, calls, transcribe,
  transcripts ×2, push-devices ×3) instead of the old four, with the
  honest status inventory (the CSRF 403s, limiter 429s with their
  Retry-After contract, disabled-seam 404s, and the DELETE /api/session
  truth: 204, not the phantom 200/401). A route-vs-registry drift test
  and seam pins keep the generated spec honest. `webphone contracts`
  renders the machine-to-machine lanes (five `/hooks/*` ingest types,
  the `{"provider_ref"}` gateway receipt, the five SSE kinds) as the
  committed `docs/contracts/asyncapi.yaml` — regenerated, never
  hand-edited; the split rule (browser JSON→OpenAPI, machine
  lanes→AsyncAPI) lives in docs/contracts/README.md.
- EventCatalog federation (2026-10-24): webphone joined catalog.home.lan
  as a full source — `internal/domain/catalog.go` declares the four
  service-seam events (`message.received`, `message.delivery.advanced`,
  `thread.flag.changed`, `fax.advanced`) with explicit mirror schema
  structs (the branded ID types hide their values from the schema
  reflector; `TestCatalogSchemaParity` fails the build on drift),
  service meta + `telephony`-domain membership + owner `lars`, and ZERO
  commands by design (writes are HTTP; the build test asserts it).
  New `webphone catalog [-o dir] [-plain]` one-shot renders the
  EventCatalog tree (pure render: no config, no database); export +
  frontmatter tests pin `1.0.0` versions, owners, and summaries on every
  message (the zlota44 lesson), and `.eventcatalog-hub.json` carries the
  hub build/export recipe. Local; the push is gated on the hub push-pair
  (see TODO_LIST).
- Ring-while-closed push seam (the native-app decision's P2, shipped
  with the owner go on P1): the optional `push.*` config gates two
  independent transports — `push.ntfy.{url,token}` (self-hosted ntfy,
  JSON publish to per-device topics) and `push.fcm.credentials_file`
  (FCM HTTP v1 via service-account JWT-bearer, no Google SDK, two
  POSTs of stdlib) — both-or-neither per transport, zero config =
  byte-identical product (the device API 404s, the ring hook
  acknowledges inertly). Native shells register their wake address on
  the new session-gated `/api/push-devices` registry (owner-scoped,
  8-device cap, re-registration replaces rotated tokens, the list
  never echoes the token); the stack's FS dialplan rings them all via
  the shared-secret `POST /hooks/ring` ({owner, from, call_id, state:
  ring|end} — fire-and-forget 202, dead tokens pruned on the
  transport's unregistered verdict). Registry: readmodels
  (`push_devices` collection); senders: `internal/push` with
  errorfamily codes `push.ntfy_send`, `push.fcm_token`,
  `push.fcm_send`, `push.transport`, `config.push.*`.
- Installable as an app (PWA-LITE): the shell links a served
  `manifest.webmanifest` (standalone display, teal theme color, maskable
  192/512 PNG icons + the SVG favicon as any-purpose), so Chrome on
  Android offers home-screen install and desktop Chrome/Edge installs it
  as a standalone window with a dock/taskbar entry. No service worker —
  the 2026-09-22 verdict stands (a stale cached island is a bug class
  invisible to every gate; offline is impossible for a phone).
- Chat-network conversations in the Messages tab: threads carry a typed
  network axis (`sms` since ever, plus `signal`, `session`, `matrix`) and
  a network-validated remote address; the same number can now hold one
  telephony AND one Signal conversation (store migration v5 widens the
  thread key). The messaging service routes outbound by network through
  a sender registry, and two new optional lanes ship behind config gates,
  both OFF by default (zero config = byte-identical product):
  - `matrix.*` — a thin stdlib Client-Server API client (no SDK): DM
    text both ways, media upload/download, encrypted rooms and non-DM
    rooms skipped loudly, sync cursor persisted in app_flags.
  - `signal.*` — a JSON-RPC client over a local signal-cli daemon unix
    socket: DM text outbound with data-URI attachments, delivery/read
    receipts flip the status badge live, groups skipped loudly (v1).
  Thread rows/heads show a network prefix for chat conversations; dial
  affordances render for SMS threads only; reply and retry derive the
  destination from the stored thread, never from client strings.
- Session messenger: researched and DECLINED for now — no Go library, no
  official headless path (verdict + reopen triggers in the chat-networks
  plan doc and TODO_LIST).
- The AI-drafts panel now owns the agent's auto-reply mode: a selector
  pins `off` / `drafts` / `after-hours` / `full` through the new
  `POST /messages/drafts/mode` route (the agent persists the override
  across restarts) and a reset action returns to the mode the
  deployment configured. The header names a runtime override; the
  STOP/VIP/kill-switch/confidence gates are untouched by a flip.
- A 404 page that actually says what happened: `views.NotFoundPanel`
  shows the literal 404, echoes the requested path back, and links home
  (no reload button, since reloading a wrong address fails the same way).
  Every HTML surface now renders it, including `/health` and its subtree
  while the go-health dashboard is disabled (previously bare stdlib text)
  and a missing asset the browser navigated to; programmatic asset fetches
  keep the terse answer. The response shape follows the caller: a browser
  navigation gets the page, an HTMX request gets a one-line notice (htmx
  discards non-2xx bodies, so a shell there would be wasted bytes), and
  JSON/webhook/byte-stream surfaces keep their own terse writers.
- `/metrics` now carries request latency: a duration histogram (12
  buckets, 5 ms to 30 s) plus a status-class counter, both aggregates
  only — no path or extension label, and self-scrapes excluded.
- An opt-in flight recorder (`WEBPHONE_DEBUG_FLIGHTRECORDER=1`, off by
  default): the runtime keeps a rolling trace window and writes a
  snapshot into `<dataDir>/traces` when a request runs longer than two
  seconds or answers 5xx, retaining the newest 20. `GET
  /internal/flightrecorder` (loopback only) captures one on demand and
  answers with the file path; `go tool trace` reads it after gunzip.

### Fixed

- The post-call summarize toast no longer conflates causes (2026-10-27): a
  network-dead ask says "you are offline" instead of blaming the AI agent;
  HTTP failures keep their own message. The SSE pill's tooltip reads
  "reconnecting…" while the feed retries, and each retry logs a readable
  failure-count line instead of only the extension's `[object Event]` spam.
- "Draft with AI" no longer aborts at the panel-read timeout: the
  on-demand draft is a synchronous model round trip inside the agent,
  so it rides a generation-sized budget (`textAgentDraftTimeout`)
  instead of the 5 s review-list ceiling that made nearly every draft
  look broken.
- The ringing queue's pinned Accept/Reject buttons are wired once, next
  to the slot actions they dispatch (the multicall train had left a
  duplicated listener block in the shell bootstrap), and the island
  test suite covers the queue semantics it ships: the second INVITE
  queues instead of auto-rejecting, and the Esc-shortcut test drives a
  stub that settles into Terminated the way the real SIP stack does.

### Changed

- Typed error products at every erraudit `--max` site (2026-10-27,
  error-surface train): every function that constructed an anonymous
  stdlib error (`errors.New`/`fmt.Errorf`/`errors.Join`) now builds a
  specific typed error — `gateway.ForwardError` (the shared
  provider-lane forward failure for fax + messaging), the gateway
  formError, the paperless archiveError, the store migrateError and
  pageError, the config ConfigInvalidError, the app ShutdownError and
  the boot path's bootStepError/staticBootError/bootJoinError, plus a
  one-home `notFound` verdict in readmodels (sentinel + coded
  Rejection, errors.Join format and traversal preserved). Messages are
  byte-identical, sentinel matching and family classification see
  every cause through Unwrap, and the sso entropy failure gained the
  coded `sso.random_token` (Infrastructure) in place of a bare
  crypto/rand wrap. Function signatures stay the idiomatic `error` —
  no interface or caller churn.

- metaengine v4.19.0 → v4.20.0 (2026-10-25, with go-cqrs-lite/id
  v4.7.3): the codec-contract train. The readmodels seam is untouched —
  no direct stream-codec use (the engine owns encoding inside the
  query declarations), and the Open-asserted capabilities
  (DedupStore, AggregateReader) held under the full suite, the race
  suite, buildflow, the format/island/contracts-fresh checks, and the
  KVM backup/restore drill. The shared graph's YAML marshaller style
  changed (indentation + ref quoting), regenerating the committed
  asyncapi.yaml content-inertly.
- Consolidated the push-train surfaces onto one-home helpers: JSON
  responses and cap refusals (`api.writeJSONBody`, `api.storeAtCapacity`),
  the device-API prologue (`api.pushSession`), the HTML render tail
  (`server.renderHTML`), the session+id thread prologue
  (`server.requireThread`), the loopback-only machine-surface prologue
  (`server.machineSurface`), the drafts-panel session/gate/action sequence
  (`server.textAgentSession`/`textAgentGate`/`textAgentPanelAction`) and
  the 2xx transport verdict (`push.statusOK`). Behavior parity; the push
  transports keep their literal error codes at each call site so the
  error-code registry stays authoritative. Also restored the
  daemon-truncated `.buildflow.yml` policy file and re-applied treefmt to
  the prettier-owned island/shell sources (a formatter pass had deleted
  the config and reflowed the JS to a non-prettier width).

- Carved the machine-facing webhook ingest and its idempotency gates out
  of the server wiring into `internal/server/hooks` (behavior parity:
  same routes, same status codes, same dedupe semantics; the mount, flood
  budgets and Deps stay in `internal/server`, and the composition root's
  dedup adapter + sweeper now target `hooks.DedupWindow`) — phase 1 of
  the round-5 `internal/server` carve train.
- Carved the island's session-gated JSON endpoints (CSRF refresh,
  contacts panel API, CRM call journal, transcription pair) into
  `internal/server/api` (phase 2): the wiring keeps mux, limiters and the
  one-home 401 session gate, exposed to the carved handlers through the
  narrow `api.Server` seam; `passkey_settings` and `internal_directory`
  were adjudicated to stay (view/wiring-coupled, not JSON leaves).
- Brought the strong-id brand-adoption scan (`brandid-lint -rules all`) to
  zero findings: every deliberately-raw identifier site (wire DTOs, engine
  read-model shapes, retired legacy rows, foreign tokens) now carries a
  recorded suppression beside its existing rationale comment. Removed a
  tautological dead condition in the userauth shutdown path.
- Closed the data-model vocabulary gaps (round-5 batch 1): message
  Channel/Direction/OutboundStatus and fax Status/FaxDirection gained
  `Parse*`/`Must*` homes (empty stays legal for inbound rows), and the
  store scan sites now panic naming the seam on corrupt enum columns
  instead of laundering garbage rows; `retention_days` rejects negatives
  at `config.validate`; the gateway constructors dispatch exhaustively
  (an unknown mode panics instead of degrading to loopback); transcript
  POSTs parse the remote through the domain phone rule at the boundary
  and store the sanitized form so transcript grouping keys can never
  drift from the threads' spelling.
- Data-model batch 2 (brands + constructors): stored blob paths are
  branded `domain.RelPath` at the blob seam (the traversal guard moved
  into the type — Save/Open/Abs/Remove only trade branded paths);
  `New{In,Out}boundMessage`/`New{In,Out}boundFaxJob` constructors make
  direction/channel/birth-status consequences of construction instead
  of scattered literals; the message and fax status-update store seams
  collapsed onto the machines' `Delivery`/`FaxDelivery` values (two
  swap-risk suppressions deleted with the loose params); and the
  session token is a branded `session.Token` end-to-end across the
  Store seam, cookie reads and the derived-credential HMAC inputs
  (auth battery green: session, app, TestServer).
- Data-model batch 3 (audits + perf): the thread transcript's
  attachment fan-out collapsed from one query per message to a single
  chunked IN-query (pinned by a fan-out spec), and the SSE hub registry
  keys its hubs/languages/reaper bookkeeping by the branded
  `domain.Extension` instead of raw strings. Audit trail: the
  idempotency TTL-map invariants are recorded at the type (per-key TTL,
  lazy expiry, distinct-key growth), the sessions-vs-store time
  granularities and the `Lifetime.normalized`/config-validation
  split are ruled in their packages, `views.Lang` is verified a closed
  enum (the review's stat card annotated), and the dedup registry's
  cited rulings were cross-checked at HEAD and re-sighted past the
  carve moves.
- ASR hardening + polish (round-5 E15/E16): both provider wires now
  track rolling transcription outcomes (count, failures, latency mean,
  last error/success) with a per-request debug latency line, and the
  provider joins the health surface as an OPTIONAL NON-CRITICAL leg
  when the seam is on — degraded only when real transcriptions are
  failing with no success since, never by probing; /api/transcribe
  gained a concurrency ceiling (4 in flight, 503 past a short queue
  wait) so the surface's buffered memory stays bounded; the live call
  card caps its transcript DOM (newest tail kept, marked) and gained a
  per-call Clear affordance; History transcript rows gained a Download
  affordance (shell-side text/plain save named after the call). The
  429 combined-budget contract (transcribe + transcripts share one
  hook-grade bucket) is now server-pinned by a flood spec. Verified
  already-present from earlier trains: segment retry/backoff + the
  unavailable toast, the language hint, and the voicemail button test.
- The two ASR provider clients share one transport classifier
  (`asr.providerRoundTrip`): request execution, body draining, and the
  HTTP verdict mapping (401/403, 429, non-200 family) live in one home
  per wire-agnostic concern. A 429 from the OpenAI-compatible wire is
  now Transient (retryable) like the Google wire always was, so a
  loaded self-hosted provider is backed off, not rejected.
- The island call card's lifecycle is a declarative transition table
  (CALL_TRANSITIONS in state.js): hold/queue toggles and sip.js
  stateChange arrivals both route through it — an illegal transition
  is refused with a loud warn instead of drifting the UI into a state
  the network never confirmed, and the rendered view state derives
  from the same fields the table guards.
- Every metaengine read-model declaration now carries an explicit
  `Volume` hint (`humanScaleVolume` in readmodels): single-tenant
  fact rates, so the cost planner stops assuming its 1000/sec
  default — three orders above anything webphone emits.

## [2.9.0] - 2026-10-15

### Changed

- Reply snippets, faxes, call transcripts, and enrollment tokens moved to
  the metaengine read model (readmodels.db) behind their unchanged method
  contracts: snippet list/create/delete (100-per-extension cap), fax
  receipt/status folds with `FaxReceipted`/`FaxStatusAdvanced` facts and an
  in-process idempotent webhook lane, keyed transcript segments
  (5,000-per-extension / 1,500-per-call converging trims) with
  ASCII-case-insensitive search, and hash-keyed enroll tokens
  (`Mint`/`Lookup`/`Burn`, sweep-on-mint; the 15-minute TTL needs no legacy
  import). Legacy rows import once at boot for the first three; the deleted
  SQL stores (`store/snippets.go`, `store/faxes.go`, `store/transcripts.go`,
  the `wp_enroll_tokens` table) are gone and retention plus the metrics
  census now read the engine. The NixOS backup oneshot, the restore drill,
  and the documented restore path now snapshot `readmodels.db` alongside
  `webphone.db` (it carries user data since this train).
- Webhook and call-log idempotency windows are DURABLE: the engine-backed
  dedup store (readmodels.db) replaces the in-memory maps, so a restart no
  longer forgets which provider verdicts and ended-call logs were already
  recorded; a 15-minute sweeper bounds growth and test compositions keep the
  map fallback behind the same seam.
- Personal contacts moved to the metaengine read model: the same per-extension
  list (500 cap, rename keeps id and age, owner-scoped newest-first) now lives
  in its own readmodels.db behind the unchanged store contract; a one-time
  boot import (schema v4 flag) re-saves legacy SQL contacts so upgrades lose
  nothing, and webphone_contacts_total counts through the engine's native
  aggregate.
- In-memory test databases no longer lose their schema to idle connection
  trimming: `:memory:` pools skip the idle reaper entirely, fixing spurious
  "no such table" failures under load-starved test runs.
- Thread append invariants (unread increments on inbound, last activity
  follows the message, inbound unarchives) moved from SQL CASE logic
  into one pure domain function the store's append transaction
  consults; behavior is byte-identical, including the unconditional
  last-activity overwrite.
- Fax transitions are a declarative state machine: a domain-owned
  legality table plus a pure advance function now govern submit,
  settle, and provider verdicts. Same-status verdicts stay legal
  refreshing moves (a later hook carries the real page count) and
  replay dedup remains the webhook seam's job; events against an
  inbound "received" fact are inert.
- Service change notifications are typed domain events (message
  received, delivery advanced, thread flag changed, fax advanced)
  projected to SSE pushes by a single policy switch: message events
  push list plus transcript, flag changes push the list only, fax
  events push the fax list. Payload bytes are unchanged.
- Outbound message delivery is a declarative state machine: the legal
  transitions (send accepted/refused, provider verdicts) live in one
  domain-owned table with a pure advance function, and the retry
  vocabulary ("transient"/"rejected"/"provider") is a closed
  `FailureKind` type instead of scattered string literals — the retry
  affordance asks the type. Behavior is byte-identical: out-of-order
  verdicts overwrite exactly as before, database and wire strings are
  unchanged.
- Failed session lookups log the driver error instead of silently
  answering "sign in first": a transient database failure on a
  degraded box is now distinguishable from an unknown session token.
- Visual redesign of the shell and island around the desk-phone vernacular:
  all platform-emoji icons (call/pin/mute/archive, attachment, voicemail
  play/delete, diagnostics gear) are replaced by consistent inline SVG
  strokes — the server side renders them from the templ-components icons
  package, the JS-created buttons carry matching inline markup; thread
  avatars for unknown numbers show the number's last two digits instead of
  a country signum every same-country peer shared; desktop panels stretch
  to viewport height so lists read as desk surfaces and the reply composer
  pins to the panel's bottom edge; radii tighten, the light theme gains
  separation (deeper background, stronger card shadow), the header blurs
  over scrolled content, empty states go dashed-quiet, section headings
  become uppercase eyebrows, file-picker buttons stop shouting green, the
  offline banner carries a danger rail instead of a pink box, and the
  active tab's underline gains the line-light glow. All ids, row classes,
  and the DOM contract are unchanged; the 18-shot matrix re-captured. A
  served-markup change, so the stack browser E2E re-run is owed at the
  next release train.
- SSE event names are now the defined type `server.EventName` (the five
  constants were already named): swapping an event for its HTML payload
  at a `Publish` call site is a compile error instead of a silent
  cross-tab breakage. Wire event names unchanged.
- Transcript reassembly (`Recent`/`Search`/`Export`) is now single-pass:
  lines append in fetch order with one finishing reverse per call
  instead of a prepend-per-segment (quadratic on a 1500-segment
  marathon call). Behavior identical; the store test suite drops from
  ~6.7 s to ~0.1 s.
- The identity layer imports `cqrs-htmx/identity-model/v4` directly:
  every deprecated `usermgmt` re-export (user ids, sentinel errors,
  the WebAuthn provider seam) is gone from webphone code, so a future
  usermgmt release can drop them without breaking this app.
- The Settings identity/service facts render through the
  templ-components `display.DefinitionList` instead of a hand-rolled
  `<dl>`, and the remaining unicode glyphs in that panel (`✕` on
  removable chips, `⚡` before the ASR detail) come from the icons
  package like every other surface. Markup diff vs the previous
  render is intentional-only (6 of 7 panels byte-identical; the
  shortcuts `<dl>` stays hand-rolled for its `kbd` semantics), and
  the scoped Tailwind build's `@source` now covers the adopted
  component. A served-markup change: the stack browser E2E re-run
  is owed at the next release train.
- Live transcription degrades gracefully under a struggling provider:
  transient segment failures back off on a doubling window (2 s to a
  60 s cap, below the ~4 s segment cadence until the streak deepens),
  three consecutive failures raise ONE polite "keeps failing" toast
  per streak (en/de), and a success clears the streak together with
  the backoff. The 429 cooldown deadline is now shared across the
  island's surfaces: a rate-limit hit by the voicemail button or any
  on-demand POST quiets the live capture loop too (the server's
  per-IP bucket is shared; the shell's classic-script auto path keeps
  its own serialized queue by design).

### Added

- `scripts/module-cache-janitor.sh`: reports (and with `--sweep`,
  deletes) the zero-byte `.tmp` download corpses interrupted go
  commands leave in GOMODCACHE — report-only by default, age-floored
  so an in-flight download is never touched, self-tested, with
  wedged non-zero downloads reported but never deleted.
- Optional supervised text-agent seam (`textagent.url` +
  `textagent.secret_file`, both or neither; auto-wired by the stack's
  `services.telephony.textagent`): the Messages tab gains an AI-drafts
  review panel (`wp-drafts`, its own 30 s poll at
  `GET /partials/messages/drafts`) listing every pending draft with its
  language, confidence, missed-call flag and English gloss behind a
  disclosure, plus Approve (verbatim or as a human edit — the agent
  records the correction), Discard, and per-conversation freeze/opt-out
  footers; both composers gain an on-demand Draft-with-AI button whose
  answer round-trips into the textarea as a prefill (nothing sends
  until Send is pressed). All four routes are session-gated,
  CSRF-protected, answer 404 with the seam off, and degrade honestly
  through the panel-error contract when the agent is unreachable or
  fail-closed (a 5 s bound per call so a dead agent never stalls the
  tab). New i18n keys in both maps; conditional ids documented in
  docs/dom-contract.md; errorfamily codes `textagent.*`.
- A `commit-msg` git hook (`.githooks/`) refuses daemon-pattern
  auto-commits that touch `go.mod`, `go.sum`, `go.work*`,
  `flake.lock`, or `.buildflow.yml` — the dependency files whose
  silent daemon edits have twice landed a red main; `--no-verify`
  bypasses it for legitimate tool-driven bumps.
- `scripts/push-stall-watch.sh` exits non-zero when the oldest
  unpushed commit is older than the threshold (default 60 minutes,
  the ratified manual-push anchor), so the stall is detectable by
  script instead of by noticing a quiet daemon.
- CI gains a `dup-gate` job: `art-dupl check` against the ratified
  `-t 1` deep-sweep baseline (`.art-dupl-baseline.json`, 58 accepted
  intentional-similarity groups, zero harmful clones), failing only
  on NEW clone groups so accepted similarity stays recorded while
  fresh duplication is caught at the gate.
- SIP credential brokering (opt-in; zero config = byte-identical
  behavior): with `sip.credential_secret`/`sip.credential_secret_file`
  set, the directory password never reaches the browser again.
  Sessions REGISTER with a per-session derived credential
  (`base64url(HMAC-SHA256(secret, session token))`), the new
  machine-facing `GET /internal/directory/{extension}` (loopback +
  Bearer secret) answers each live session's derived credentials to
  the stack's FreeSWITCH directory bridge, and logout revokes the
  credential at the next REGISTER. The session wire answers exactly
  one credential field (`sip_credential` when brokering, the legacy
  `password` otherwise), and a fresh extension login mints its session
  BEFORE registering while brokering is on.
- Settings passkey management: the signed-in extension sees its
  enrolled passkeys in Settings and can revoke them one by one
  (confirm-gated, session + CSRF protected; the owner is resolved from
  the session's mapping, never from the request). Revoking re-renders
  the panel from store truth.
- Semantic auth audit trail: one greppable journal line per login,
  denied login, logout, passkey enrollment (post-success only), and
  passkey revocation — identifiers only, never secrets (pinned by
  test).
- The Settings panel names the transcription provider when the seam is
  on: the ASR row now reads "connected · <provider kind> · <model>"
  (e.g. `openai-compatible · whisper-1`, `google · telephony`) instead
  of a bare on/off — the operator can see WHICH wire answers without
  reading config files.
- The settings export zip gains a `transcripts.json` leg: the
  extension's whole call-transcript history, reassembled per call
  (newest first, lines in spoken order), owner-scoped like every other
  leg — a neighboring extension's words can never ride along. A
  transcript read failure fails the whole export rather than shipping
  a silently incomplete archive.
- Copy-to-clipboard on every transcript surface: History transcript
  rows carry a copy button (server-rendered, label localized en/de),
  the live call card gains a "Copy transcript" control (island,
  en/de), and a real voicemail/attachment transcription plants a
  small "Copy" chip next to its text (empty results plant nothing).
  One delegated shell handler owns the clipboard write with honest
  toasts both ways ("Nothing to copy yet.", "Could not copy — select
  the text manually."); a chip that cannot attach never fails the
  render it accompanies.
- History search now covers call transcripts: the tab's `q` filter
  (shared with the CDR lane) also runs an owner-scoped `LIKE` search
  over transcript text — matching calls render in the transcripts
  section with a "Transcript matches for: `<q>`" hint (matching lines
  only), non-matching transcripts hide under an active query, and a
  no-hit query hides the section entirely. LIKE metacharacters are
  escaped, so searching for `100%` matches the literal, never widens.
- Provider and budget safety for live transcription: one call's
  transcript is now bounded (`TranscriptSegmentsMaxPerCall` = 1500
  segments ≈ 100 min — a marathon call can no longer eat the owner's
  whole 5000-segment budget before the other calls' history), and the
  island taps the call's audio mix with an AnalyserNode to skip
  near-silent segments (RMS floor 0.004 ≈ −48 dBFS: mute, hold,
  ringing) before they POST — Whisper-family models hallucinate
  confident text on pure silence. The probe FAILS OPEN: a browser (or
  stub) without the pieces always POSTs; skips are logged so
  "nothing was said" stays distinguishable from "capture broke".
- End-user transcript erasure: every History transcript row carries a
  confirm-gated delete button (`DELETE /api/transcripts?call=`,
  session owner-scoped, idempotent 204). The confirm prompt is
  localized (en/de); a failed delete keeps the row and says so — the
  store row state stays the truth. Call content no longer lives in
  policy limbo between operator sweeps and user erasure.
- Call transcripts join the retention story: the daily age-sweep
  (shared `retention_days` cutoff with messages/faxes) now deletes
  expired transcript segments, the sweep log counts them, and
  `webphone_transcripts_total` joins the metrics surface.
- Live-transcription resilience on both client surfaces: the shell's
  auto-start transcription SERIALIZES rendered clips through one promise
  chain (a dozen swapped-in rows no longer stampede the seam's flood
  budget into 429s) and a 429 is retried exactly once after the
  `Retry-After` delay (bounded to 10 s — a hostile header cannot freeze
  the tab); the island's live capture loop honors a 429 with a 10 s
  segment cooldown (capture keeps running, the budget recovers, no
  retry storm).
- Dropped `/api/transcripts` saves no longer lose segments: each call
  carries an in-memory save queue (order-preserving, capped at 50
  segments per call, drop-oldest) that flushes one-at-a-time on the
  next successful save and once more when the call ends. A failed save
  warns once per call and never blocks the live card.
- Google Cloud Speech-to-Text V2 as a second ASR provider kind
  (`asr.provider: google` + `asr.project`/`asr.location`/`asr.language`;
  `asr.token` becomes the `x-goog-api-key`). The seam
  (`internal/asr.Provider`) now has two implementations — the
  OpenAI-compatible wire (Speaches/whisper.cpp) and the Google JSON
  recognize wire (base64 audio, `telephony` model, regional
  `europe-west3` endpoint so caller audio stays in the EU; V2 bills per
  second with no per-request minimum). The composition root picks the
  kind per config; `/api/transcribe`, `/config.js` and every UI gate are
  provider-agnostic.
- Passkey (WebAuthn) login mode, config-gated and DEFAULT OFF (a
  deployment without `auth.passkey.*` keeps the byte-identical
  extension login card): an embedded cqrs-htmx/usermgmt v4 identity
  layer (`internal/userauth`, own `usermgmt.db` under the data dir)
  backs an email-first front door; the finish ceremony resolves the
  configured email→extension mapping, sources the SIP directory
  password from operator-managed runtime files (read per login, never
  cached, fail-closed on empty/missing), directory-verifies it and
  mints the webphone session (the password returns to the island
  no-store so it can REGISTER; the whoami line leads with the display
  name and the user's numbers). The extension login stays as a
  break-glass `<details>`; sessions resume with the same identity
  fields. Enrollment is CLI-minted one-time tokens
  (`webphone -enroll-passkey <email>` — registers idempotently, prints
  a 15-minute single-use link; `GET /enroll` runs the browser ceremony
  on a standalone CSP-clean page). New island modules `webauthn.js`
  (the one base64url↔ArrayBuffer wire coercion, node:test-pinned) and
  `passkey.js`; `session.js` extracts `adoptServerSession` as the one
  post-session sequence both login paths share. Uniform anti-enumeration
  401 on begin/finish (no account oracle); userauth.* error codes ride
  the error-family registry.
- Live transcription of every audio stream (calls, voicemail, MMS audio),
  config-gated and DEFAULT OFF via the new `asr.url`/`asr.token`/`asr.model`
  seam (a URL alone enables; a token without a URL fails closed). One
  OpenAI-compatible endpoint (`POST /api/transcribe`, session-gated,
  CSRF-protected, flood-budgeted) forwards a whole audio segment to a
  self-hosted whisper.cpp / OpenAI-compatible provider (`internal/asr`,
  error-family pinned) and returns the text; a disabled seam answers 404.
  The island captures live-call segments (remote + operator audio mixed
  through an AudioContext that now CLOSES on stop, `MediaRecorder` every
  4 s) and streams them into the call card; the Voicemail and Messages
  tabs gain transcribe buttons through one delegated shell.js handler.
  New island module `transcribe.js`; `window.PBX_CONFIG.asr` gates every
  affordance (server-rendered buttons included); the Settings tab reports
  the seam's state.
- Transcription auto-start and persistence: with the seam on, live capture
  begins when a call connects (pausing on hold, resuming after), voicemail
  and MMS audio transcribe themselves once per page life (morph re-renders
  never re-POST), and every live-call segment is appended to an
  owner-scoped `call_transcripts` store (schema v3, 5000-segment cap per
  extension) that the History tab renders as its own "Call transcripts"
  section. Segments carry the UI language as the provider hint; transcript
  deltas ride the polite live region; a failed save warns once per call
  and never blocks the capture.
- Error-code registry (error-contract.md): a 104-code table of every
  `<seam>.<op>` error code, generated from the source and freshness-pinned
  by `TestErrorCodeRegistryIsFresh` — a code rename now fails the suite
  instead of silently breaking journal greps. The page also tells the
  "error families are total" story (families, principles P1–P7, the
  `[family:code]` log vocabulary, and the two runtime-split codes).
- Tooling: the health.css rebuild script now runs the treefmt formatter on
  its artifact (a raw rebuild used to re-break the `format` gate), and the
  smoke suite is mypy- and ruff-clean (the 8 tuple-shape warnings were
  lying annotations, now truthful).
- Thread organization (M21/M22, T18): conversations can be pinned,
  muted, and archived — three 0/1 columns behind a VERSIONED migration
  (schema_version v2; migrations now run as ordered steps, never ad-hoc
  ALTERs). Row toggles answer 204 + a list-only SSE nudge; the open
  thread's head buttons re-render in place (one handler branches on the
  HX-Target header, so the transcript, scroll position, and draft stay
  untouched while the buttons flip to the network-confirmed state).
  Inbound messages auto-unarchive their thread; mute hides the unread
  badge without touching stored truth. Thread rows carry stable wrapper
  ids so live morph updates never rebuild a row mid-click. Design
  decisions D1–D14: docs/planning/2026-10-02_10-02_T18-m21-m22-seam-design.md.
- Reply snippets (M21, T18): a per-extension snippet store (cap 100)
  managed from Settings; up to five "quick" snippets render as chips
  above the reply composer with every snippet also behind a picker.
  Inserting replaces the draft and focuses it. Image attachments open
  in a lightbox dialog. Scheduled sends were cut (NO-GO on a gateway
  seam with no deferred-send concept — a scheduled UI would promise a
  state the transport cannot honor).
- Call island feedback and trust (M17, T15): aria-live politeness
  everywhere except the assertive incoming-call announce; a failed
  optimistic send grows Retry/Dismiss buttons inside the failed bubble
  with draft restore; SSE recovery announces once, only after an
  announced drop; history's empty state is filter-aware.
- Incoming-call focus mode + device self-test (A6/A10, T19): an
  incoming call dims the chrome and focuses Accept (typing in an input
  never loses focus); the advanced panel gains a pre-call device check
  (mic label, immediate release, speaker count, honest degradation).
- Voicemail playback (M13, T14): inline player with scrubber, speed
  control, and elapsed-time readout. Fax depth (M14, T14): per-job
  status timeline and resend.
- Island performance (T11): modulepreload for the island module graph,
  mic pre-warm timing baseline (scripts/perf-baseline.py), and an ICE
  gathering-time panel in the advanced area.
- Passkey health leg: with the mode on, `/healthz` gains a `userauth`
  named check pinging the identity layer's own `usermgmt.db` (a 503
  naming `userauth` replaces unexplained passkey 503s when that database
  breaks); the go-health probe picks the service up NON-critical (a
  broken identity DB degrades one login mode — it must not flap liveness
  or hold the startup latch), so the dashboard shows it as warn-state.
  Mode-off deployments keep probing exactly sqlite + blob-dir.
- Tier-2 pins for the passkey train: config family pins for every
  `config.auth.passkey.*` rejection code (in-package table + an
  env-driven Load row), enroll begin/finish handler tests (ceremony walk
  + honest 400s), and the `userauth.Shutdown` lifecycle test (closes
  `usermgmt.db`; the health check fails afterwards, never silently
  passes).
- README § "Passkey sign-in (optional)": the one home for the
  enrollment/token/wire/health detail (moved out of AGENTS.md), next to
  the CRM and Paperless integration contracts.
- Dial affordances (M9, T12) + SMS segment countdown (M12, T12):
  number-bearing rows offer one-tap dial into the island; the composer
  counts billable GSM-7/UCS-2 segments past the first.
- Visual tokens, theming, and shell sizing (M15/M20/M26, T16): mirrored
  light/dark token blocks across app and island styles, a three-state
  theme toggle persisted pre-paint (theme-preload.js), calmer shell
  sizing.
- Onboarding and mobile (M18/M19, T17): a dismissible welcome note for
  fresh sessions; fixed bottom tab bar and touch sizing on small
  screens.
- i18n/RTL groundwork (M24, T19): stylesheets swept to CSS logical
  properties (a guard test pins it); dead dictionary keys are now a
  test failure (the guard found and removed two on day one).
- Visual capture harness (T23): scripts/ui-capture.py boots a fresh
  binary, seeds deterministic content over HTTP, injects the session
  cookie into headless chromium, asserts each surface's DOM markers,
  and captures the 14-shot light/dark matrix into ui-shots/. Local-only
  by budget decision (see AGENTS § Commands).
- Operator boot-error contract: the operator is a user. Every boot
  failure (config, data dir, timezone, paperless, bind/listen, panic,
  or unclassified) now renders the five-part error contract (WHAT /
  REASSURE / WHY / FIX / ESCAPE) plus the underlying error to the
  journal, version-stamped and class-tagged, English-only, with a
  documented exit taxonomy (1 = designed failure, 2 = panic). The
  fail-fast panic mechanism at the composition root is unchanged;
  `App.Start`'s three panics became returned errors; guards: golden +
  enum-coverage + classification + EN-only pins (`bootreport_test.go`),
  an arch test confining samber/do to the composition root, and a new
  smoke `boot failure scenario`.
- Speak ASAP after accepting a call: the island now pre-warms the
  microphone while a call RINGS (new `mic.js` seam) and hands the warm
  stream to sip.js at accept time through a custom session-description
  media factory, so mic acquisition (up to seconds on Bluetooth
  headsets) no longer sits inside the answer path. The ICE gathering
  wait before the 200 OK is capped at 1 s (sip.js 0.21.2 default: 5 s).
  The mic indicator lights while ringing (deliberate tradeoff), and
  the device is released on reject, missed calls, and logout.
- Honest hold UI + loud offline banner in the call island: the hold
  button no longer flips to the settled state optimistically — a
  pending re-INVITE shows the WORK ("holding…" / "resuming…", pulsing
  chip, disabled button) and only a settled 200-OK shows "on hold" /
  "in call"; a failed toggle snaps the card back to the state that
  actually still holds. The phone view gains an `#offline-banner`
  (new DOM-contract id) driven by the same registration truth as the
  status pill — visible from login until the REGISTER lands, on any
  transport loss or rejected registration, and on the browser's own
  `offline` event (whose `online` counterpart nudges recovery without
  ever claiming registered on its own). Banner text rides data-i18n
  (en/de); new island i18n keys ship in both dictionaries.
- Optional Paperless-ngx archive for inbound faxes (`paperless.url` +
  `paperless.token`, both-or-neither like the CRM seam): each inbound
  fax is offered to a go-paperless-backed archiver fire-and-forget after
  persist + SSE notify — tagged `fax`, typed `Fax`, titled
  `Fax from <number> <date>`, provenance custom field carrying the
  webphone fax id; a content-hash duplicate refusal is inert. The blob
  store stays the only storage truth: a slow or dead Paperless never
  delays or fails a fax, failures WARN in the log, and unconfigured
  deployments behave exactly as before. Outbound faxes are v1
  out-of-scope (seam supports them; hook lands later).
- Service-oriented composition root: `internal/app` wires every service
  through a samber/do v2 container (promoted from indirect — it arrived
  via go-health). The critical pair (`sqlite`, `blob-dir`) registers as
  named services implementing the container's health-check interface,
  the go-health probe reads them from the injector, and `App.Shutdown`
  runs the container cascade (dashboard pusher drain, SQLite close)
  after the HTTP drain. Wire contracts are unchanged: `/healthz` keeps
  the cqrshtmx readiness shape, `/livez` and `/startupz` serve from
  the injected probe (a nil `Deps.Probe` falls back to the equivalent
  standalone probe, so test composition is untouched).
- Optional health dashboard (go-health-dashboard v0.10.1) at `/health`,
  disabled by default (`WEBPHONE_DASHBOARD__ENABLE=true` or
  `dashboard.enable`; `dashboard.title` names the deployment). Live
  check cards over SSE, status trend, JSON via content negotiation,
  and its own scoped Tailwind build at `/assets/health.css` (the app's
  `tw.css` stays untouched). CSP: per-request nonces + the dashboard's
  verified policy with `unsafe-eval` scoped to the subtree (the
  Datastar SDK compiles its expressions); every other surface keeps
  the stricter app-wide policy. The NixOS module's Caddy vhost proxies
  `/health/*` unbuffered like `/events`. The smoke suite boots with
  the dashboard enabled and covers the page, the CSP nonce, the
  same-origin SDK, and the probe aliases. Footprint: +1.1 MB unstripped
  (+5.1%), stripped release binary 15.25 → ~15.4 MB — far inside the
  ≤ +8 MB / ≤ +20 % gate that rejected the 2026-09-30 setup-shell
  adoption.
- Trust + accessibility batch (2026-10-01 UI/UX train, committed after the
  v2.8.0 tag): the reply composer shows an optimistic pending bubble that
  flips to failed and restores the draft on a send error; transcripts gained
  day separators (Today / Yesterday / weekday) with a group count and an
  "N unread" divider; navigation swaps move focus to the new panel heading
  and announce through a screen-reader live region while the nav marks the
  current tab with `aria-current`; a tab-loading skeleton and a short panel
  transition make swaps feel instant; a skip-to-content link and form
  `aria-describedby` aid keyboard/screen-reader users; the nav becomes a
  fixed bottom tab bar on phones with a sticky call-prominent island; and a
  Ctrl/Cmd-K command palette plus a "?" shortcut help (mirrored as a
  Settings cheat-sheet) expose the shell's actions. A contacts-manager
  workstream built in the same train was reverted — contacts depth is
  Ledger's domain, not this app's.

### Changed

- Dependency train (buildflow `go-mod-update`): templ-components
  v1.20.0 → v1.20.1 (v1.20.0 shipped an unresolvable
  `errorpage@00010101…` require that fails every module-graph
  resolution — vendor mode masked it), the go-cqrs-lite v4 submodule
  set to latest (storage v4.10.4, watermill v4.6.4, stack v4.4.3,
  snapshot v4.6.1, scheduling v4.6.1, …), go-flightrecorder v0.2.1,
  go-sse/sseparse v0.2.1; `vendorHash` re-pinned to match (and again
  after the post-train `go mod tidy` moved go.mod/go.sum — a tidy
  landing after the pin red-ed CI with a hash mismatch).

- Session stores (`internal/session`) take an injectable clock: the
  SQLite and mem stores read time through an unexported `now` field
  (default `time.Now`), so the TTL/sweep tests drive expiry with an
  explicit `Advance` instead of real sleeps — the "young session not
  live" CI flake (test lost a race against a loaded runner) is
  structurally impossible now. No behavior change.

- Server lifecycle: `cmd/webphone` now serves via `httputil.NewServer`
  (the primitive the rejected cqrs-htmx setup bundle's RunHandler
  wraps) — SSE-safe timeouts (ReadHeaderTimeout 5s bounds slowloris,
  IdleTimeout 60s reaps dead keep-alives, deliberately NO read/write
  deadlines so SSE streams outlive any fixed bound) and a 30s shutdown
  drain budget replacing the hand-rolled 10s one. This is the salvage
  of the 2026-09-30 setup-shell adoption NO-GO: adopting the bundle
  measured +10.40 MB (+68.2%) against the recorded ≤ +8 MB / ≤ +20%
  footprint gate — importing the setup package links its +72-module
  import graph even through the prunable constructor — so the bundle
  stays rejected (identity split-brain + footprint) and the lifecycle
  value rides the already-dependency at +8 KB. Verdict + measurement:
  `docs/planning/2026-09-30_10-37_SUPERB-setup-shell-adoption.html`.
- Nix flake polish (2026-10-01 nix-review train): the `webphone-module`
  check split into base/csrf/backup files, its NixOS stand-in gained a
  `freeformType` so a new config key can no longer break the check, and
  the `services.webphone.package` option moved to `mkPackageOption`
  (still required). Added a minimal `devShells.ci` (go + templ +
  golangci-lint) that the `go-tests` CI job now enters instead of the
  heavy interactive shell. The NixOS module was split under the
  ~300-line guideline — config stays in `nixos-module.nix`, with
  options, the Caddy vhost body, and the backup shell in their own
  files — output proven byte-identical by an eval diff of the generated
  vhost and both backup scripts.
- Island module homes (2026-10-04 tail): `csrf.js` is the CSRF token
  reader's ONE exported home (session.js, passkey.js and the standalone
  enroll page import it — three private copies were drift bait);
  `whoamiLine` moved from passkey.js to the neutral `ui.js` (both login
  paths render it); the session-identity wire shape (`GET /api/session`,
  login, passkey finish) is now the typed `sessionIdentity` struct
  instead of a `map[string]any` — omitempty tags keep the wire
  byte-compatible.
- AGENTS.md compacted 419 → 129 lines (the `docs/agents-md-size`
  preflight cap is 377): every rule kept, evidence parentheticals moved
  to docs/ (passkey detail → README), the userauth health leg, the
  csrf.js/whoamiLine homes and the python-not-jq lock-read guard folded
  in.
- Nix-review batch 2 (2026-10-02). The generated module output (Caddy
  vhost body + the retention=7 backup script + the settings JSON) is now
  pinned by a full-text golden (`nix/module-output.golden`, rendered by
  `nix/module-output.nix`) so the reordering/whitespace drift the
  substring checks miss fails `checks.webphone-module`. `release.sh`
  gained a release-time guard that the flake's `webphoneVersion` matches
  the newest tag — drift the eval can never see; override with
  `WEBPHONE_RELEASE_SKIP_VERSION_GUARD=1`. The two devShells now share
  one `goTools`/`goEnv` binding so the CI and interactive Go pins cannot
  drift. `deadnix` excludes vendored third-party `flake.nix` files. The
  scoped `/health` stylesheet gained a committed Tailwind input
  (`health.css.input`) recording the class-based dark variant (the
  missing line that silently dropped every `dark:` utility), a rebuild
  script, and a `checks.health-css` canary. Reply-snippet persistence
  gained error-family pins. The `go-standard` migration stays declined
  (this repo's bespoke flake checks are not modelled by it); the
  hardcoded `webphoneVersion` and the module-check stand-in's
  permissiveness remain accepted exceptions.
- Dependency sweep (2026-10-05, the 15:42 train): templ v0.3.1020 →
  v0.3.1070, templ-components v1.19.4 → v1.20.0 (with its icons/utils/
  datastar/htmx submodules), cqrs-htmx/usermgmt v4.13.1 → v4.14.0,
  go-health v0.4.1 → v0.5.0, indirect go-webauthn v0.18.1 → v0.18.2 and
  opentelemetry v1.46.0 → v1.47.0 (go-health-dashboard held at v0.10.2).
  The templ-components ride moved the button outline-warning/success
  variants from amber/green-600 text to -700, so the tw.css token remap
  gained matching -700 entries and the artifact was rebuilt — its
  utilities keep resolving through `--warn`/`--ok`, not the raw palette.
  vendorHash re-pinned; full suite and `nix flake check` green post-sweep.
- The error-code registry freshness pin (`TestErrorCodeRegistryIsFresh`)
  now compares table cell content with padding collapsed: the auto-commit
  daemon's markdown table re-alignment broke the byte-exact pin twice on
  2026-10-05 (main CI-red twice); column re-padding is inert now, while
  missing/stale/family-drifted codes still fail the suite by name.
- The same registry's `-update` WRITER now emits the daemon-aligned
  table shape (columns at max content width, plus the blank line the
  formatter keeps after the BEGIN marker), so regeneration is
  byte-idempotent — the daemon has nothing left to re-pad, killing
  the 2026-10-05 red-class churn outright rather than merely making
  it inert.
- Island module homes (2026-10-06 auth tail): `auth.js`'s `authedFetch`
  imports the `csrf.js` token reader instead of querying the meta tag
  itself — the last private copy of the CSRF read, closing the one-home
  rule the 10-04 tail established for session.js, passkey.js and the
  enroll page.

### Fixed

- Enrollment error copy (2026-10-04 tail): a network failure on the
  standalone `/enroll` page rendered "Enrollment failed (HTTP 0)" — the
  status-0 transport sentinel leaked to the user. It now maps to the
  purpose-written network message, and the (browser-unreachable, but
  honest) empty-token guard says to paste the token from the link
  instead of masquerading as an HTTP status.
- The adopted templ-components layer was visually inert: the island
  stylesheet's bare element rules (`button`, `input`, …) were unlayered,
  and ANY unlayered rule beats ANY Tailwind `@layer utilities` rule at
  any specificity — so Send/Call rendered as island-styled keys instead
  of Primary green everywhere the components reached. The island
  stylesheet now scopes its element rules to `.island` (box-sizing and
  the reduced-motion block deliberately stay global), the history filter
  button gets `wp-mini` (it would have gone UA-gray unclassed), and the
  tab region's snippet-picker summary keeps its focus ring. The capture
  harness waits on the island call view per shot instead of a fixed
  sleep (the resume reveal raced the old 0.4s).
- A resumed session was silently deleted whenever the SIP WebSocket was
  unreachable at page load: the boot-resume path treated ANY connect
  failure as "stored credentials are stale" and dropped the server
  session — kicking the user out of every tab (messages, fax, all of
  it) because the phone transport was briefly down. The island now
  distinguishes a refused REGISTER (stale credentials → drop + login)
  from a transport failure (keep the session, show the honest offline
  phone, let the reconnect backoff own recovery; tabs stay usable).
  Found by the T23 harness: the bare-boot island deleted its session
  within a second of every page load.
- Thread deep links rendered the wrong surface: `GET /messages/{id}` —
  the URL every thread row pushes to the address bar — always rendered
  the conversation LIST, so a refresh or shared link lost the open
  thread (caught by the T23 harness: the thread shots were byte-
  identical to the messages shots). The deep link now renders the open
  conversation; unresolvable ids degrade to the list with a
  gone-notice. Pinned by TestThreadDeepLinkOpensConversation.
- `config.js` hardcoded `wss://` for the SIP WebSocket, so a bare-HTTP
  dev boot could never connect the island; the scheme now follows the
  page protocol (HTTPS deployments unchanged).
- The committed `/assets/health.css` was stale: it carried zombie
  classes from earlier builds and missed the `--blur-xs` token. Rebuilt
  via the new staged, locked-nixpkgs script; a canary check now guards
  the dark-variant fingerprint.
- `deadnix` no longer fails on vendored third-party `flake.nix` files
  (excluded) — a latent red final gate.

### Security

- Auth-hardening pass over the login surfaces (2026-10-06): the session
  cookie now carries `Secure` on TLS-fronted deployments — behind the
  consuming stack's TLS-terminating proxy `r.TLS` is always nil, so the
  flag is derived from the same https trusted-origin signal the CSRF
  cookie uses (`session.CookiePolicy` wired once in `server.New`;
  directly-TLS requests still upgrade on their own); login/logout CSRF
  rotation deletes the cookie with the REAL config's attributes (a
  non-Secure deletion of a Secure cookie is rejected by strict
  browsers, silently degrading the rotation); and the `/hooks/*` shared
  secret is compared constant-time over SHA-256 digests (no
  early-exit/length leak — the same bar the CRM seam holds). Pinned by
  TestCookieSecurePolicy and the TLS-fronted login spec.

## [2.8.0] - 2026-09-30

Ships together with the never-separately-tagged [2.7.0] content below
(prod jumps 2.6.0 → 2.8.0 in one release).

### Breaking (NixOS module)

- `services.webphone.nginx.*` is REPLACED by `services.webphone.caddy.*`:
  the module now generates a Caddy vhost (automatic HTTPS, `encode zstd
  gzip`, unbuffered `/events` via `flush_interval -1`) instead of an
  nginx one. The old nginx generator had zero users — the telephony
  stack force-disables it (`nginx.enable = mkForce false` plus an
  assertion) and fronts the app with its own vhost. `nginx.gzip.enable`
  is gone with it (Caddy compresses unconditionally). The csrf fronting
  defaults (`trusted_proxies`/`trusted_origins`) now derive from
  `caddy.enable`/`caddy.hostName` with the same precedence. New
  `caddy.sipUpstream` bridges the SIP WebSocket path to the PBX when
  set — fixing a latent dead-end: the old vhost proxied the websocket
  path to the app, which never terminates the SIP wss (the island's
  connection must reach the PBX; the stack routes it there itself).

### Changed

- Error architecture: completed the tier-2 family adoption — every
  internal error constructor site now builds `go-error-family` errors
  with stable dot-notation codes (blob/store/session/config/pbx/crm/
  domain/messaging/fax/gateway seams; sentinels keep their
  `errors.New` identity and classify via package registration).
  Wire behavior is unchanged: rendered strings, HTTP statuses, and
  the classify ladder are pinned by tests; log lines gain the
  `[family:code]` prefix. Startup wiring wraps stay family-neutral by
  design (inner constructors own the family). The enforced erraudit
  tier-2 set reads zero findings; the decision record lives in the
  error-excellence plan appendix.
- Added `SECURITY.md` (nix-ssh-config parity adapted to a runtime
  service): GitHub private vulnerability reporting as the preferred
  channel, per-surface triage guidance (island / tabs / phone-api
  proxy / bundle / NixOS module), posture facts verified at module
  source, tags-trail-versions note for lock-riding consumers.
- Webhook gateway: attachment and fax file parts now carry their honest
  Content-Type on the wire (the attachment's stored mime; fax parts are
  `application/pdf`) instead of the `application/octet-stream` default
  Go's `CreateFormFile` stamps on every part. The producing side owns
  the type, so consuming bridges can stop magic-byte sniffing; the
  Content-Disposition bytes are unchanged.
- Nix: split the 803-line `flake.nix` into focused flake-parts modules
  under `nix/` (packages, checks, module-check, vm-tests, apps,
  devshell, treefmt). The `webphoneVersion` binding stays in
  `flake.nix` — `scripts/release.sh` continues to sed it there.
- Internal: the pbx client's `ErrDisabled`/`ErrUnauthorized` sentinels
  construct via `errors.New` (matching crm/store) instead of
  directive-less `fmt.Errorf` — zero behavior change, identity
  preserved for `errors.Is`.
- Typography accessibility + craft (retro bullet, added by the
  docs-health v6 sweep 2026-10-03: the 2026-09-30 typography train
  shipped in this release without an entry). The root `html` rule now
  sizes text as a percentage (93.75%) so browser font-size preferences
  are honored (px ignores them), carries the rendering baseline
  (antialiasing), and sets a local mono stack for the event log and
  ICE panel; headings get `text-wrap: balance` and message bubbles
  `text-wrap: pretty`. One real defect fixed with it: `html lang` now
  follows the session language instead of staying static
  (`TestShellHtmlLangFollowsSessionLang` pins it).

### Fixed

- NixOS module: `services.webphone.backup.destDir` now gets the same
  `/var/lib/` assertion as `dataDir` (an off-`/var/lib` path used to
  render a unit systemd refuses to load, with no clear message).
- Nix: the flake-version drift test no longer false-matches the
  version string inside comments — the 2026-09-29 flake split added a
  comment containing the literal `webphoneVersion = "`, tripping the
  unanchored regex; it now anchors to the assignment.
- NixOS module: backup oneshot orders `after = [ "webphone.service" ]`
  so a boot-time Persistent timer catch-up cannot race the database
  into existence.

### Security

- NixOS module: both units set `UMask=0077` and
  `StateDirectoryMode=0750` — message threads, faxes, and voicemail
  blobs are no longer world-readable on disk (existing files keep
  their old modes; re-backup or `chmod` to tighten in place).

## [2.7.0 (staged 2026-09-24, never tagged; ships in v2.8.0 above)]

### Added

- Self-sends to your own number are refused before the provider
  roundtrip (send-failure train C): a message or fax addressed to the
  extension's own DID (config `identities`) fails fast with the 422
  refusal arm — the provider (Telnyx 40310) would reject it anyway —
  while the failed row/job is still persisted first, so the evidence a
  provider refusal would have left survives. The guard is off entirely
  when no identities are configured; both lanes pinned by service and
  server tests.
- Empty states now render through the templ-components
  `display.EmptyState` (six true empty-state sites: messages search,
  thread list, fax list, contacts, voicemail inbox, history) with a
  permanent scoped Tailwind v4 build served at `/assets/tw.css`
  (18.9KB): coexistence with the hand-rolled token CSS is PROVEN, not
  assumed — a Chromium A/B spike found all existing surfaces
  byte-identical across 14 computed properties because Tailwind v4
  emits `@layer` only and unlayered CSS wins every collision (verdict
  with data: docs/planning/archived/2026-09-24_16-38).

### Changed

- Provider refusals answer 422 with their reason (send-failure train
  E): a provider that ANSWERS with a 4xx (Telnyx 40310 self-send,
  invalid destination, content policy) is input feedback the user can
  act on, not a system fault — the refusal arm of the shared
  send-failure ladder moved from 502 to 422 while keeping the
  provider's own detail text verbatim and the no-retry affordance. A
  provider 5xx ANSWER classifies transient by its own status and now
  lands on the 502 transport arm with the honest `family=transient`
  log line. Pinned by the classify table, the messages refusal arm,
  and a new fax-lane refusal test; error-contract + stack runbook
  ladders updated in lockstep.
- Dependency train swept: cqrs-htmx v4.12.0, httputil v1.3.0,
  go-error-family v0.10.2, go-sse v0.6.1 (go-health held at v0.3.0 —
  the evaluation-hook telemetry idea was parked with evidence: the
  hook cannot fire in this wiring; see TODO_LIST).
- Internal quality: family-field logging via
  `errorfamily.LogErrorContext`, library asserts via
  `errorfamilytest`, and the middleware chain pinned by httputil's
  19-spec httpspec suite (all green first run — zero divergences).

### Fixed

- Upload bodies are bounded (61MB envelope) before multipart parsing:
  `http.MaxBytesReader` wraps the request body, so an oversized upload
  answers a plain 400 instead of streaming unbounded into memory — the
  ParseMultipartForm argument was only a memory threshold, not a size
  cap. Pinned by a unit test and a live smoke probe.
- Shared contacts render in the dial typeahead again: `SharedContact`
  marshaled Go-style `Name`/`Number` onto `window.PBX_CONFIG` while
  the island reads lowercase `name`/`number` (the README always
  documented lowercase), so every operator-configured shared contact
  silently vanished from the dial suggestions. The json tags now pin
  the wire shape, asserted capitalized-absent by
  `TestConfigJSContactsWireKeys` (re-do of the fix the 2026-09-24 host
  reboot destroyed in a /tmp worktree).
- Store/render failures on panel and thread loads send only the
  op-prefixed family default to the browser; the raw error text goes
  to the operator log (one-home `internalError`/`safeDetail` helpers,
  SafeDetail at every 500 writer).
- Fail-closed surfaces answer 503 with a `Retry-After: 1` hint: the
  unconfigured inbound-hooks gate and the unconfigured phone-api proxy
  tell well-behaved callers when to come back (liveness probes ignore
  headers, so startupz deliberately carries none).
- The message composer's attachment picker now offers the audio and
  video types the messaging bridge already delivers (`bd77669`): the
  dialog was filtered to images, PDFs and vCards, so a user could not
  even select a voice note or video clip the backend would have
  accepted. The accept list mirrors the bridge's media types
  (mp3/wav/amr/ogg audio, mp4/3gpp/mov video) and is pinned by a
  render test — the island suite stubs the file input and cannot see
  the attribute.

## [2.6.0] - 2026-09-23

### Added

- Call cards carry a state chip + spoken transitions (plan T20a):
  `data-state` (ringing/established/ending) drives a colored dot —
  pulsing while ringing, green when established,
  `prefers-reduced-motion` aware — and state TRANSITIONS announce
  through the toast live region (en/de); the per-second duration tick
  stays silent.
- Affordances across the surfaces (plan T20c/d/e): thread-LIST rows
  offer a dial button OUTSIDE the anchor; history and voicemail rows
  offer `data-sms` (Messages tab, recipient prefilled) and the ☆
  save-as-contact bridging to the island (`wp:save-contact` — the
  island keeps sole /api/contacts ownership, saved/failed toasts en/de,
  the CDR's caller-id name rides along first).
- Bounded retention (plan T25): `retention_days` (default 0 = keep
  everything forever). When set, a daily sweep (boot + 24h ticker in
  the binary — no extra endpoint to protect) deletes messages with
  their attachments, fax jobs with their documents, and the threads
  those deletions empty; blob files are collected before their rows go
  and unlinked after. Session rows stay out of scope: the session
  store already sweeps its own expiry. Pinned by a store sweep test
  (old-only deletion, live content kept, idempotent second pass,
  empty-thread age rule).
- Short-lived TURN credentials (plan T26b): `turn_rest.secret` +
  `turn_rest.ttl` (default 48h). When the secret is set, `/config.js`
  derives a coturn REST pair per response (username = unix expiry,
  credential = base64(HMAC-SHA1(secret, username))) for every
  `turn:`/`turns:` entry, so a long-lived TURN password never sits in
  config or the browser; STUN-only entries and the static passthrough
  (secret unset) stay verbatim. Validation rejects a secret without a
  TURN URL (dead config) and non-positive TTLs.
- Per-extension data export (plan T26c): `GET /api/export`
  (session-gated, Settings-tab download link) zips everything the
  signed-in extension owns — messages.json (every thread with its
  messages and attachment manifest), faxes.json, contacts.vcf. Owner
  scoping comes from the store queries; document blobs stay in the
  blob store (names/sizes listed in the JSON), keeping the archive a
  portable manifest.
- Per-thread composer drafts (plan T21d): message text survives tab
  and thread switches — the paths that re-render the composer empty.
  Drafts save debounced (4k cap), restore only into an EMPTY composer,
  and clear after a successful send; a failed send keeps the draft for
  the retry. Pinned by a shell spec driving the real listeners.
- The failed bubble tells its story (plan T21a/b): failure kind +
  reason persist on the message row (idempotent column migration);
  the send path classifies (rejection vs transient via the error
  family), the delivery webhook persists the provider reason, and a
  delivered verdict clears it. The bubble shows the reason and a
  retry form (same recipient + body) ONLY for transient failures; the
  delivered badge gained the ✓ glyph.
- Inline image thumbnails with sniffed types (plan T21c + T26e):
  image attachments render lazy CSS-scaled inline; the server no
  longer trusts client-declared multipart types
  (http.DetectContentType when missing or octet-stream). The
  legacy-contacts migration announces itself (en/de toast).
- Single-source DOM contract (plan T22): the 35 island element ids now
  live in `docs/dom-contract.md`; `TestServedPageHoldsTheDomContract`
  parses that file as the golden source, so the test, AGENTS, and the
  stack-side docs can never drift from one hand-maintained list.
- Optional Ledger CRM integration (both repos, off by default):
  `crm.url` + `crm.token` (config / `WEBPHONE_CRM__*`) point at a
  Ledger CRM running with `-api-token`. Phone numbers in History,
  Messages, Fax and Voicemail resolve against the CRM's contacts
  (digit matching, trunk/country-code tolerant, TTL-cached 6 h,
  misses 5 min; any failure degrades to the raw number), and every
  finished call is reported by the island to `POST /api/calls`
  (session + CSRF gated) which journals it on the matching CRM
  contact — unknown numbers are never logged and the integration
  never mints contacts. CRM side: contacts gained a `phones` list
  (form, search, CSV import) plus the machine API
  (`GET /api/contacts/by-phone`, `POST /api/contacts/{id}/calls`)
  behind `-api-token`. Pinned by `internal/crm` unit tests, the
  `/api/calls` contract test, the history-enrichment render test,
  and the CRM's api_test + phone-matching tables.
- Dated backup history (plan T18a):
  `services.webphone.backup.retentionDays` (default `null` = today's
  single-snapshot behavior). When set — e.g. `30` — each daily run
  also writes `destDir/snapshots/<date>/` (blob tree hardlinked
  against the previous snapshot, so unchanged blobs cost no space) and
  prunes snapshot directories older than the given days; point-in-time
  restore copies db + blobs back from the chosen directory. Pinned by
  the module eval check (option gates the history/prune script) and
  the KVM backup VM test (stale dir pruned, today's snapshot intact,
  same-day rerun never links against itself). Also documents the
  readiness contract (T18c): the unit deliberately stays
  `Type=simple` — `/startupz` is the readiness truth, not sd_notify.
- Contacts API hardening (plan T12): `POST /api/contacts` is rate
  limited (60/min, burst 60 — sized for legacy imports, which POST one
  row at a time), the per-extension store enforces an atomic cap of
  500 contacts (renames never consume slots; a full list answers 422),
  and the OpenAPI 3.1 spec now documents `GET`/`POST`/`DELETE
  /api/contacts` (a spec-vs-handler test pins the three paths).
- Live contacts nudge (plan T13): every contacts mutation — tab
  save/delete/import AND island API writes — publishes a payload-less
  `contacts` SSE event; the open contacts tab re-fetches its own panel
  (morph swap, stable input ids), so island edits appear without a
  reload. The last stale live surface goes live.
- Transient rebuild pill (plan T17): while the connection watchdog
  rebuilds a lost registration the pill shows an explicit
  "rebuilding registration…" state (en/de) instead of a stale
  "connected"; island tests pin the re-entrancy collapse guard and the
  transient state, and the CSRF adoption retry ladder (recover on
  retry 2, reload only after 3 failures) is pinned by island tests
  (T14; rotation-on-slide itself stays a documented NOT-DO — verdict
  in `docs/planning/archived/2026-09-22_14-45_csrf-rotation-on-slide-verdict.md`).
- `scripts/webphone-smoke.py --expect-version X.Y.Z`: asserts the
  running server's `/version` (verified positive and negative) — the
  deploy-verification companion.
- Double-submit guard on outbound sends: the new-message, thread
  reply, and fax forms disable their submit button for the duration
  of the request (`hx-disabled-elt`) — a live self-send test produced
  TWO identical failed messages because the multi-second gateway
  round-trip left Send live. Pinned by `TestSendFormsDisableWhileInFlight`.
- Self-send notice (plan
  `docs/planning/archived/2026-09-22_16-07_SUPERB-send-failure-ux.md`): opening
  a thread whose remote number is the extension's own DID (config
  `identities`) renders a warn notice (en/de) at intent time —
  providers refuse self-addressed sends (Telnyx 40310), and the
  notice lands before the user can discover that by failing. The
  comparison runs both sides through `ParsePhone` (config DID spacing
  cannot hide the match); pinned by `TestIsSelfThread` and
  `TestThreadViewWarnsOnSelfSend`.
- Composer UX batch (plan
  `docs/planning/archived/2026-09-22_16-36_SUPERB-composer-ux.md`): message
  composers are auto-growing textareas (Enter sends, Shift+Enter breaks
  a line — IME-composition guarded, shell.js; the multipart wire format
  is unchanged), a correct SMS segment counter shows "N SMS" past one
  segment (GSM-7 160/153 with two-unit extension characters, UCS-2
  70/67 — language-neutral by design), attachment chips with remove
  cover the reply and fax file inputs (DataTransfer rebuild,
  feature-detected; the native input stays the fallback), and German
  renders 24h timestamps (`formatClock` "16:09" for bubbles,
  `formatStamp` "22.09. 16:09" for row fallbacks in messages, fax and
  voicemail) while English output stays byte-identical. Pinned by
  `TestFormatClockAndStampFollowLanguage`,
  `TestComposerCarriesSegmentCounterAndTextarea`,
  `TestBubbleClockFollowsLanguage`, and five composer specs in
  `island-tests/composer.test.mjs` (49/49 node tests).
- `/metrics` endpoint (plan T26a): Prometheus text format, AGGREGATES
  only by design — build info, uptime, table counts — never
  per-extension data; a test fails on any extension-like string, and
  the NixOS module gained a dedicated fenced `/metrics` vhost location
  (asserted by the module flake check).
- `services.webphone.nginx.gzip.enable` (plan T27a): flips nginx's
  recommended gzip settings on the generated vhost (SSE is never
  gzipped by nginx itself); module-eval stand-in pinned.
- Signed release tags (plan T27c): `scripts/release.sh` now cuts
  `git tag -s` and verifies the signature locally before pushing.
- Thread search in the Messages tab (ux-raw-ideas E): a debounced
  search form (300 ms, morph-safe focus via `wp-thread-search-input`)
  filters threads by remote or any message body — `SearchThreads`
  matches with `ESCAPE '\''` handling so `%`/`_` search literally,
  orders by last activity, and stays owner-scoped (7-case store test).
  Live SSE pushes are suppressed while a query is active (shell.js
  guard) so a filtered view is never stomped by a newest-row push.
- Audio output picker (ux-raw-ideas F): when the machine exposes two
  or more real outputs, the island unhides a `setSinkId` picker for the
  REMOTE audio only (ring tones stay room alarms); the pick persists
  in `localStorage["wp-sink"]`, follows `devicechange` with live
  selection preserved, re-labels on language change, and every
  unsupported/failure path stays hidden (6 island specs incl. the
  single-output env).
- Hover timestamps (ux-raw-ideas A): `fullStamp` titles on thread-row
  relative times and bubble clocks carry the full date (de
  "22.09.2026 16:09", en "Sep 22, 2026, 4:09PM") — relative stamps
  stay relative, the absolute truth is one hover away. Pinned by
  `TestFullStampCarriesDateYearAndTime` and
  `TestTranscriptCarriesHoverStampsAndJumpChip`.
- Jump-to-latest chip (ux-raw-ideas B): while the transcript is
  scrolled away from the bottom, live SSE pushes accumulate into a
  hidden server-rendered chip ("↓ N new", language-neutral); clicking
  returns to the newest message, near-bottom pushes still pin the
  view, scrolling back down resets it (shell.js §3b-2, 2 specs).
- Missed-call badge (ux-raw-ideas C): the island dispatches
  `wp:call-missed` on the two genuinely-missed paths (caller gave up
  pre-answer; accepted call died before media — a deliberate REJECT
  never dispatches); shell.js renders an English "missed · N" header
  badge cleared when History opens (5 island specs).
- Dial typeahead (ux-raw-ideas D): the dial field suggests
  `PBX_CONFIG.contacts` as you type — zero round-trips, ranked
  name-prefix < name-contains < number-contains, capped at 6, full
  keyboard support (↑/↓/Enter/Escape), idempotent init, and a
  JS-created listbox so the served DOM contract stays untouched;
  re-labels on language change (en/de).
- Idempotent CRM call journal: `POST /api/calls` accepts an
  island-generated UUID `key` — a browser-level retry or double-fire
  replays the SAME key and journals once (replay answers inert 204);
  a failed (502) attempt stays retryable, the silent unknown-number
  drop consumes its key too, and an absent/empty key keeps the legacy
  never-dedupe shape (4 new contract tests). The island sends
  `crypto.randomUUID()` per ended call; dedupe is extension-
  namespaced with its own 1h TTL store.
- CRM resolver hardening: a 30-row history cache-miss burst now
  fans out ONE upstream lookup per number (leader/waiter single-
  flight, waiters honor their own context), and the resolver
  counts upstream outcomes (hit/miss/failure, upstream round-trips
  only — cache hits don't count). Both nil-safe, race-tested.
- `/metrics` gains `webphone_crm_lookups_total{outcome="hit|miss
  |failure"}` when the CRM integration is on; the family is absent
  entirely when off (a disabled deploy must not publish zero-lines
  that read as "CRM broken"). Aggregates only — pinned by the
  leak-guard.

### Changed

- `/favicon.ico` answers with the SVG icon (plan T27b); the views
  gained the i18n referenced-keys guard (every `T(lang, "…")` literal
  must exist in the dictionary — T() would render the raw key at
  runtime) and a validated `timezone` config key owning every wall
  clock and log line (plan T27d + T26d).
- The dial field clears once the INVITE actually went out
  (`placeCall` reports it; validation errors keep the typed text) —
  until now the value accumulated, and the stack E2E literally dialed
  "10011001" on its post-transfer redials.
- AGENTS.md size pass (plan T16a): 705 → 337 lines. Every rule stays;
  war stories moved to `docs/lessons.md`, the failure→feedback table
  to `docs/error-contract.md` (now carrying the rate-limit-keying ops
  note), the release dance + pbx-artmann relock ritual to
  `docs/release-runbook.md`.
- `GOEXPERIMENT=jsonv2` is gone everywhere (devShell, buildGoModule,
  buildflow env, release.sh, smoke, README/CONTRIBUTING/AGENTS): Go
  1.27.1 ships a stable `encoding/json/v2`, the flag had become a
  footgun (it contributed to a failed release run outside the
  devShell), and the full suite is green 13/13 without it.
- Zero inline scripts: templ-components v1.19.2 ships the
  `PageProps.NoThemeScript` knob this repo's roadmap asked for, so the
  CSP-hash-pinned library theme preload is replaced by the same-origin
  `/assets/theme-preload.js` (render-blocking, sets `data-theme`
  pre-paint like shell.js §4). script-src drops the hash — a
  dependency bump can never change served script bytes — and the
  app.css forced-theme `color-scheme` rules lose their `!important`
  (nothing inline fights them anymore). `TestServedPageSatisfiesStrictCSP`
  now fails on ANY inline script instead of pinning one.
- templ-components bumped v1.18.0 → v1.19.2 (upstream: popover/dropdown
  positioning fixes, `DropdownProps.Trigger`, `ListNote` count variant,
  `NoMainWrapper`, `NoThemeScript`).
- `crm.Client` adopts the same disabled-policy chokepoint as
  `pbx.Client` (a `do()` prologue that fails every method with the
  sentinel when the integration is unconfigured; a nil client is
  nil-safe) — the deliberate split brain between the two gateway
  seams is closed, and a disabled CRM builds no URL at all.

## [2.5.0] - 2026-09-22

### Added (2026-09-22 error-excellence train)

- Typed error families at the two outbound seams (plan:
  `docs/planning/archived/2026-09-22_01-20_SUPERB-error-excellence.md`):
  gateway transport/receipt failures classify as Transient, form-build
  and store failures as Infrastructure, validation and provider 4xx
  answers as Rejection (`github.com/larsartmann/go-error-family` —
  already an indirect dependency, promoted to direct at the same
  version; zero new dependencies). The message and fax handlers now
  share ONE failure ladder (`sendFailure` + `classifyForUser`) instead
  of two duplicated type-ladders; every rendered string and status is
  byte-identical to before (pinned by tests) and the family rides the
  log line (`family=rejection|transient|infrastructure`).
- Boundary observability (logs only, zero behavior change): mid-stream
  response-write failures (fax/attachment/vCard streams, phone-api
  proxy, error banner, openapi) and contact-import skips (count +
  first reason in one line) are now visible in the journal instead of
  silently discarded.
- The erraudit bar is defined (AGENTS): the enforced set
  (`--type-aware`) gates green; `--enforce-go-error-family` becomes
  family-adoption tracking (102 stdlib-constructor sites remain
  outside the seams — must shrink, never grow); oops/generic-return
  stay owner-audit-only.

### Changed (same train)

- Removed the dead `messaging.ErrThreadNotFound` sentinel (zero
  producers, zero consumers — thread absence already flows through
  `store.ErrNotFound`).

### Added

- Sign-in once per device, not once per visit: the island now RESUMES a
  live cookie session at boot (`GET /api/session` hands the session's
  SIP credentials back, the browser re-registers silently, the login
  form only appears when there is genuinely no live session — first
  visit, logout, expired, or credentials that no longer register, in
  which case the stale row is dropped with an explanatory hint in
  en/de). Sessions slide while in use: activity past the halfway point
  of the idle window (`session_ttl`, now `7d` by default) renews the
  session and re-issues the cookie with the server's remaining
  lifetime, so a regularly used device never re-signs-in. The new
  `session_max_ttl` (`30d`) is the absolute cap from sign-in that
  expires even a continuously renewed (or stolen) session. This
  deliberately widens the idle window the session-persistence spike
  bounded at 24h (7d idle + 30d absolute vs the old flat 24h) — the
  trade is documented on both config keys, and both stay operator-settable.

### Fixed

- A registration lost AFTER it was established no longer wedges the
  phone silently: the island's connection watchdog now rebuilds the
  whole agent (fresh Registerer) when a Registerer that had reached
  `Registered` later goes `Unregistered`/`Terminated` outside logout or
  a rebuild (a rejected re-REGISTER after a transport reconnect, a
  server-side contact drop — the never-root-caused 1001 E2E anomaly
  where sofia said `user_not_registered` while the island kept its dead
  Registerer forever). The reconnect retry path also rebuilds on a
  Terminated registerer instead of retrying `register()` on a dead
  object, a registration lost during a transport OUTAGE stays on the
  backoff (no rebuild into a dead network), and an INDEPENDENT
  cycle-deadline timer (15s) force-rebuilds if a reconnect cycle wedges
  without settling. A bogus-credentials LOGIN still shows the
  `registration rejected` pill with no rebuild loop (E2E contract
  preserved). Pinned by `island-tests/connection.test.mjs` (nine
  scenarios over a SIP.js stub: happy path, lost/terminated-after-
  registered rebuilds, bogus-login pill, Terminated-registerer retry
  rebuild, logout inertness, outage gate, cycle deadline, stale pill).
- The reconnect pill no longer lies after a successful recovery:
  sip.js fires NO `stateChange` when a Registerer re-registers without
  having left `Registered` (a transport loss does not demote it), so
  the pill kept showing the last backoff state ("reconnecting in 4s
  (try 2)") while the phone was fully re-registered — the 2026-09-22
  E2E failure chain started exactly there (the suite read the stale
  pill as "stuck", fell back to reloads, and the reloaded pages
  resumed without a login click). The reconnect success path now sets
  the registered pill explicitly (plus the preserved-sessions note).
  Same class as the watchdog's bounded rebuild: recovery must never
  depend on a state event that only fires on a transition.
- Provider rejections no longer masquerade as "The message gateway is
  unreachable": a non-2xx gateway ANSWER is now a typed
  `gateway.ErrProviderRejected` whose detail (unwrapped from the
  `{"error": "…"}` envelope) is shown in the panel, for messages and fax
  alike. Transport failures keep the generic banner + log detail (they can
  carry internal URLs). 2026-09-21 production burn: sending an SMS to the
  PBX's own DID is structurally refused by Telnyx (400 "Source and
  destination cannot be the same number") and surfaced as "gateway
  unreachable" — a working system telling the user it is broken.
- Avatars no longer emit inline `style` attributes: the deterministic
  per-peer hue rides a `wp-av-h<deg>` class (10° buckets, 36 rules in
  app.css) instead. The strict `style-src 'self'` CSP silently blocked
  the old `style="--av-h: …"` attribute on every contacts/messages
  render, so avatar tints never applied in production browsers (console:
  "Applying inline style violates …"). Style attributes cannot be
  hash-allowlisted per-value, so class bucketing is the only CSP-strict
  shape.
- No more 401 storm on cold login: the voicemail badge and server
  history refreshes now run on `wp:session-opened` (after the session
  cookie is minted and the fresh CSRF adopted) instead of racing the
  un-awaited session POST at login-submit. A signed-out shell
  (welcome-hint tab area) additionally auto-loads the default
  messages tab + nav once the session opens, so tabs work without a
  manual reload after the island login.

### Added

- SQLite-backed session store: tab sessions now survive service
  restarts (the pre-2.0 "every deploy signs everyone out" failure class
  is deleted at the root, not narrated). Same cookie, same TTL
  semantics, fail-closed gates unchanged; the in-memory store remains
  for tests and the design/threat review lives in
  `docs/planning/archived/2026-09-20_17-41_session-persistence-spike-verdict.md`
  (`TestSQLiteSessionStoreSurvivesRestart` + a kill -9 smoke scenario
  pin it).
- Durable inline errors for failed tab actions: the shell ships an htmx
  `responseHandling` override that swaps the server's `.wp-error` panel
  banner into a dedicated `#wp-tab-error` slot (rendered outside
  `#tab-content` so tab swaps and compose drafts are never touched);
  401 stays swap-free by exception. The toast-plus-inline pairing on
  502 gateway outages is test-pinned.
- Completed toast feedback map: server-session login failures toast
  status-specific advice in the user's language (credentials, 429,
  other HTTP, unreachable), the shell names 429 as
  client-correctable instead of a generic failure, and a dead SSE feed
  toasts once after three consecutive failures (recovery resets the
  counter). New copy in both en/de dictionaries.
- Accessible, keyboard-dismissable toasts: the `#toasts` live region
  (`role="status" aria-live="polite"`) is now pinned on the served page,
  and toasts take focus on Tab and dismiss with Enter/Space/Escape in
  both the island and the shell.
- Island tests for the server-session feedback map (login failure
  classes, quiet-success, SSE failure counter) — session.js was the
  last untested island module with user-visible error paths.
- Smoke suite restart scenario: login → `kill -9` → reboot on the same
  data dir → the old session cookie still opens session-gated surfaces
  while anonymous requests stay rejected.
- `checks.webphone-backup-drill`: the backup/restore drill (tar →
  restore → byte-identical attachment retrieval) now runs as a
  sandbox-safe flake check, proving the RESTORE path, not just the
  online snapshot the kvm-gated VM test covers.
- `scripts/release-hygiene.sh`: the post-train sweeps (fanout
  benchmark when the SSE libraries moved, vulnix, lychee, origin/main
  vs HEAD) as one command with a failing exit status.
- Depth suites: store owner-scoping table (every owner-taking query
  pinned against a foreign extension), webhook error-branch table
  (transport/timeout/5xx-with-truncated-detail/JSON-ish/oversized
  receipts), dialable + branded-id parser edge table (pasted RTL
  numbers, charset, boundary lengths), and a fuzz target over the
  contacts JSON API (malformed bodies are always 400/422/204).
- Shell load-error boundary: a throw during shell wiring leaves a
  breadcrumb in `#log` + console instead of a silently half-wired
  page; the error-toast throttle reads an injectable clock
  (`window.__wpClock`) so tests stop monkey-patching `Date.now`.
- Fax compose shows an upload indicator on the submit button while the
  PDF posts; `prefers-reduced-motion` now kills all island animation/
  transitions (parity with app.css).
- Toolchain self-heal: `scripts/webphone-smoke.py` and
  `scripts/buildflow.sh` detect the host go-below-floor trap
  (`GOTOOLCHAIN=local` with an old go) and re-exec inside
  `nix develop -c`; the buildflow wrapper also promotes the gitleaks
  and codespell scans into the default run (`.codespellrc` silences
  the deliberate German copy, taking codespell to zero real findings;
  `.bandit` documents the drill-script exclusion).

### Changed

- Island JS test runner (the standing gap is closed): `node:test` with
  minimal DOM stubs under Nix — tests live in `internal/web/assets/
island-tests/` (a sibling of the served tree, never embedded) and run
  as the `island-js` flake check. First ports replace grep-only
  tripwires with real behavior tests: toast rendering (kind, stack cap)
  and island i18n en/de key parity (mirroring the Go-side sync test).
- `checks.vulnix-triage`: the vulnix triage verdict logic is now the
  `webphone-vulnix-triage` CLI (shared by `nix run .#vulnix` and the
  fixture check), so the grep-in-pipeline verdict-inversion bug class
  from 2026-09-20 fails at check time instead of at the next train.
- `scripts/release.sh` step 8 asserts the aarch64 cross-build's ELF
  machine bytes (`b700` = EM_AARCH64): `--system` is a restricted nix
  setting an untrusted client's daemon may silently ignore while
  exiting 0 — the false-green cross-build gate now fails loudly.
- Own-number identity (config `identities`): map an extension to its
  presented PSTN number (DID) and the UI finally answers "what is my
  number" — the signed-in header shows `extension · DID`, the island's
  whoami line gains the DID from the session response, and the messages
  and fax composers show the sending identity. Display-only and
  session-scoped (never rendered into the unauthenticated `/config.js`);
  unmapped extensions keep today's extension-only display
  (`TestIdentitySurfacesOwnNumber` pins all surfaces).
- NixOS module: dedicated nginx locations for the probe triple
  (`/healthz`, `/livez`, `/startupz`) instead of riding `/` — a fleet
  health hub can be scraped from or fenced (`allow`/`deny` via
  `extraConfig`) per location without touching the app's location; the
  `webphone-module` flake check asserts all six vhost locations.
- NixOS module: typed `services.webphone.csrf.trustedProxies` /
  `trustedOrigins` options rendering into `settings.csrf` (empty lists
  preserve the `nginx.enable` defaults; non-empty lists override them)
  and `services.webphone.serverTiming.enable` setting the
  `WEBPHONE_DEBUG_TIMING` env gate — both pinned by new flake-check
  assertions.
- Backup-timer NixOS VM test (`checks.x86_64-linux.webphone-backup`,
  kvm-gated): boots the real service with `backup.enable`, runs the
  oneshot, and asserts the snapshot pair lands under `destDir`, the
  copied database passes `pragma integrity_check`, the timer renders
  `OnCalendar`/`Unit`, and the service never restarted (the online
  claim). Fax-feed-test style from the consuming stack.
- Styled 404 page: unknown paths render the app shell around the error
  panel (reload affordance included) instead of Go's bare
  `404 page not found` text — error-page parity with the pre-2.0 static
  site, re-verified and restored after the templ-components adoption
  (`TestNotFoundRendersTheShell` pins it; the status stays 404).
- Smoke suite: `/partials/nav` anonymous-vs-signed-in shape checks —
  labels render anonymously and badges never do; the signed-in re-fetch
  shows the unread badge in its honest window before the thread opens.

### Changed

- The styled 404 message is translated: `error.notfound` joins the
  en/de dictionaries ("There is nothing at this address." /
  "Unter dieser Adresse gibt es nichts."), ending the one hardcoded
  string on an otherwise i18n'd error panel (both languages
  test-pinned; smoke covers the English side).
- NixOS module csrf precedence under conflict is now deterministic and
  pinned: typed `csrf.trustedProxies/trustedOrigins` WIN over raw
  `settings.csrf.trusted_*` values (previously both set = Nix's generic
  duplicate-definition eval error); raw still beats the nginx-derived
  defaults, so the escape hatch stands when typed options are empty.
  Pinned by a new `csrf-conflict-precedence` case in the
  `webphone-module` check.
- cqrs-htmx v4.11.0 (from v4.9.0, with the idiomorph adoption): the one
  wire change is the SSE stream — `/events` now opens with the
  library's `retry:` reconnect hint before the `connected` frame
  (`TestSSEStreamCarriesConnectedThenEvents` pins it; the htmx sse
  extension consumes it). MD1's bump-trigger obligations closed
  2026-09-20: the hub fan-out benchmark re-ran clean (baseline doc
  updated) and the stack browser E2E passed on the bumped tree.
- The dial alphabet now keeps letters end to end: the island's
  dial/transfer/contact sanitize regex matches the server's
  `sanitizeDialable` exactly (`[^\d+*#a-zA-Z]`), so alphanumeric SIP
  user parts survive pasting and saving instead of being silently
  stripped client-side (DECIDED 2026-09-20; both sides pinned —
  served-asset grep + `TestParsePhoneSanitizesLikeTheIsland`).
- The two htmx extensions now load as one bundle: `/htmx-ext.js` serves
  sse + idiomorph concatenated via `cqrshtmx.HTMXExtensionsHandler`
  (composite ETag, per-extension version comments) — one script tag and
  one request instead of two.
- Voicemail rows and their `<audio>` elements carry stable uuid-derived
  ids (`vm-<uuid>`, `vm-audio-<uuid>`): idiomorph persists any element
  whose id exists in both trees, so a voicemail re-fetch morph can
  reorder rows without re-creating an audio element mid-playback (the
  im-preserve audit's one stateful morph surface;
  `TestVoicemailRowsCarryStableMorphIds` pins the ids).
- `scripts/release.sh`: the gates now include `nix run .#vulnix`
  (runtime-closure advisory scan every train — cadence institutionalized
  instead of remembered).

### Fixed

- Silent dead-tab-session failures: after a server restart (or any 401 /
  network error) htmx tab clicks and form submits failed invisibly —
  htmx swaps nothing on error responses and nothing listened. The shell
  now toasts throttled, honest feedback on `htmx:responseError` /
  `htmx:sendError` (401 wording reassures that calls keep working;
  never an auto-reload, the island must survive) and skips responses
  that already carry `HX-Trigger` server feedback.
- Server-authored toasts rendered in `info` styling: the island's kind
  map spoke the dispatch-layer vocabulary (`success`/`warning`) while
  the server emits island kinds (`ok`/`error`), so every error toast
  looked neutral. `toastKindFor` accepts both vocabularies and is
  pinned by island tests.
- `scripts/release.sh` release-notes extraction: the section-matching
  awk treated `## [2.4.0]` as a regex bracket expression and never
  matched, shipping v2.3.0 and v2.4.0 with empty GitHub release bodies.
  The brackets are now escaped and both release objects were backfilled
  from their CHANGELOG sections (audit 2026-09-20: v2.1.0/v2.2.0 were
  already byte-identical to the CHANGELOG).

### Documentation

- README: module-options table (including the new `csrf.*`,
  `serverTiming`, backup options), the probe-triple +
  fleet-scraping paragraph, the backup drill invocation line, and an
  explicit off-machine restic/borg pointer (`destDir` shares the host
  with the service — it is not a backup until copied off).

## [2.4.0] - 2026-09-20

### Fixed

- The NixOS module satisfies statix's repeated-key gate: the three
  `systemd` assignments (service, backup service, backup timer) are
  merged into one attrset — eval-equivalent, no behavior change.

### Added

- Live-update surfaces now morph-swap instead of innerHTML-replacing:
  thread list, message transcript, fax list, voicemail panel and the
  nav badge refresh carry `hx-swap="morph:innerHTML"` and are
  reconciled by idiomorph (the self-contained extension bundled with
  cqrs-htmx v4.11.0, served same-origin at `/htmx-ext/idiomorph.js`
  — no new dependency). Matched DOM nodes are preserved in place, so
  focus, draft text, paging state (`data-page`/`data-thread`) and
  shell.js listeners survive live SSE pushes. The stack browser E2E
  passed against the branch before merging (148 s, full
  call/transfer/DTMF/reconnect flow).
- Backup story, drill-verified: the NixOS module gains
  `services.webphone.backup.{enable,destDir,calendar}` — a daily
  online-backup timer (sqlite `.backup` + blob-tree rsync, no phone
  downtime) — and `scripts/webphone-backup-drill.py` proves the cold
  restore path end to end: a real binary, an inbound webhook message
  with a binary attachment, tar the data dir, restore to scratch,
  reboot and pull the attachment back byte-identical. The README
  documents inventory, the online snapshot commands and the restore
  steps.

## [2.3.0] - 2026-09-19

### Added

- Liveness + startup probes complete the health triple: `GET /livez`
  (go-health v0.3.0 `NewChecks`, container-free — fetch-free process
  liveness, 200 while the process serves, no checks run) and
  `GET /startupz` (503 until the `sqlite` + `blob-dir` checks first
  pass, then latched 200). Both are JSON, session-free GETs that share
  `/healthz`'s check functions — readiness keeps a single home at
  `/healthz` (no second readiness truth). Readiness checks are bounded
  by cqrs-htmx v4.11.0's `NamedCheck.Timeout` (2s per check — F1 of the
  2026-09-19 DI/health review, fixed upstream and consumed here; the
  local `boundedCheck` wrapper was deleted). Also ships the Go 1.27.1
  fleet floor (go.mod + flake builder/devShell on `go_1_27`) required
  by go-health v0.3.0 and cqrs-htmx v4.11.0; samber/do appears only as
  go-health's transitive dep — the container stays rejected. New probe
  tests pin the split: broken deps degrade `/startupz` to 503 while
  `/livez` stays 200. F2 liveness decision + fleet/CSP options:
  `docs/architecture-understanding/2026-09-19_20-59_health-probes-fleet-options.md`.
- The `nanoid` dependency is bumped to v1.65.1 (its Go >= 1.27 floor
  was the watch's blocker; the transitive prng/aes-ctr-drbg siblings
  came along), unblocked by this release's toolchain floor.
- The version-drift guard learned the release window: a flake version
  ahead of the newest tag passes only while a dated CHANGELOG section
  for it exists (the runbook's fold step), so the guard no longer
  rejects the runbook itself while still failing real drift.
- The smoke suite grew to 28 checks: `/livez` and `/startupz`
  assertions keep the new probe pair honest.

## [2.2.0] - 2026-09-19

### Security

- Login (`POST /api/session`) now verifies the submitted
  extension/password against the PBX directory before a session is
  minted, failing closed (401 rejected credentials, 502 PBX
  unreachable). Previously the endpoint trusted the island's claim
  that a SIP REGISTER had succeeded; a forged request could open a
  session scoped to any extension and read that extension's stored
  message threads, fax documents and contacts (the tab partials,
  attachment streams and SSE fragments scope by the session alone).
  Found by live-probing the production deployment; deployments without
  a phone API (loopback dev) skip verification and log a warning at
  boot.
- The CSRF cookie's `Secure` flag is now derived from the configured
  trusted origins: any `https://` origin marks the cookie `Secure`, so
  it can never ride a plaintext hop in a TLS-fronted deployment
  (`TestCSRFSecureFollowsTrustedOrigins` pins the rule).

### Added

- NixOS module: `services.webphone.nginx.hsts.{enable,maxAge}` opt-in
  Strict-Transport-Security on the generated vhost (default off, with
  the flake check asserting the header appears when enabled).
- Every server-rendered tab can now reach the phone in one click:
  History rows dial the caller (inbound legs) or the dialled
  destination (outbound legs), Voicemail rows call back the sender,
  and an open Messages thread offers a call to the remote number.
  Rows without a dialable number render no button.
- `data-dial` buttons no longer dead-end silently when the phone is
  signed out: the shell focuses the login field and explains via a
  toast (same toast markup and CSS as the island's).
- The shell header shows a live-call presence badge ("on call · N",
  pulsing) driven by the island's existing `wp:calls-changed` event,
  so every tab reflects that the phone is busy.
- Personal contacts have one home: new session-gated JSON endpoints
  (`GET`/`POST`/`DELETE /api/contacts`, extension-scoped) expose the
  same store the Contacts tab renders from. The island's contact
  panel reads and writes the server store and migrates its legacy
  `localStorage` list once after login — cleared only after the
  server accepted every row; failed imports retry on the next login
  (the store upserts by number, so re-import cannot duplicate).

### Fixed

- A hung backing resource no longer hangs the prober: every
  `/healthz` named check now runs under a 2s deadline and a timeout
  degrades the probe to 503 naming the check (`sqlite: timed out`),
  while the underlying call keeps running.
- A transient failure adopting the rotated CSRF token after login now
  retries with backoff (3 attempts) before falling back to the page
  reload, so a blip no longer costs the fresh SIP registration.
- Test harness: two HTTP clients in one server test no longer share
  a cookie jar — `httptest.Server.Client()` returns one cached
  `*http.Client`, and setting a Jar on it hijacked every client the
  test had built earlier (surfaced as CSRF 403s).
- Client-supplied identifiers (path segments, query parameters) that
  are not valid ids now answer `404` instead of panicking the handler:
  the domain gained `ParseThreadID`/`ParseFaxID`/`ParseAttachmentID`/
  `ParseContactID`/`ParseMessageID`, and the handlers use them; the
  `Must*` forms stay reserved for database rows, where a malformed id
  means corruption.
- The `webphone-module` flake check's HSTS variant evaluated the extra
  module config at the wrong nesting level, failing every
  `nix flake check` since the HSTS option landed; corrected, the check
  runs green.

## [2.1.0] - 2026-09-19

### Added

- NixOS module: `services.webphone.memoryMax` option wiring systemd
  `MemoryMax` (default null = uncapped), an `/events` SSE location in
  the module's own nginx vhost (proxy buffering off, HTTP/1.1, 3600s
  read timeout), and `recommendedProxySettings` on the websocket
  location.
- `nixosModules.webphone` alias next to `nixosModules.default`.
- The `webphone-module` flake check now asserts the generated vhost
  locations (`/`, the websocket path, `/events`) and the `webphone`
  systemd unit in the evaluated config, not just the rendered config
  JSON.
- Island lint gate: `checks.island-lint` runs oxlint (fail-closed,
  `no-undef` error) over the island modules and `shell.js` on every
  `nix flake check` — the class of silent ReferenceError behind the
  accept/reject bug can no longer ship.
- Contract-pinning tests: session gates live only in the shared helper
  (401-writer scan), provider multipart field order, verbatim-served
  reload asset, and htmx-config-meta-before-script ordering.
- In-repo live smoke suite (`scripts/webphone-smoke.py`, 21 checks,
  stdlib-only): builds the binary, boots it on a temp data dir and
  probes shell/CSRF/session/SSE/webhook/phone-api end to end.
- `vulnix` flake app scanning the RUNTIME closure (`--closure`), so the
  honest advisory count (8 derivations, currently zero real findings)
  is one command instead of tribal knowledge.
- Transcript paging state (`data-page`) survives SSE `thread` pushes
  (cancelable `htmx:sseBeforeMessage` guard), and a live transcript swap
  marks the thread read client-side and refreshes the nav badges via the
  new `GET /partials/nav` + `POST /messages/{id}/read` endpoints.
- Nav labels follow the extension language switch without a full reload
  (`wp:lang-changed`).
- Request-ID correlation on every request: the cqrs-htmx enrichment
  middleware now sits outermost in the server chain, so each response
  carries an `X-Request-ID` header and each request-log line records the
  identical `request_id` — a response can be matched to its 3 a.m. log
  line.
- A calibrated `Permissions-Policy` header (`microphone=(self)` for the
  WebRTC phone; camera, display-capture, geolocation, payment and usb
  denied). The library's recommended policy stays rejected because it
  denies the microphone outright.
- Webhook 5xx responses are redacted: internal error detail (store paths,
  SQL state) now goes only to the server log (`webhook apply failed`);
  providers receive the library's redacted SafeDetail text.

### Changed

- NixOS module: a `dataDir` outside `/var/lib/` fails evaluation with
  an explanatory assertion (systemd StateDirectory is derived from it).
- devShell exports `GOEXPERIMENT=jsonv2` + `GOTOOLCHAIN=local`, so
  bare `go` commands work inside `nix develop`.
- Flake style: `lib.*` (flake-parts perSystem lib) instead of
  `pkgs.lib.*`, no `with pkgs;` in the devShell, and the package `src`
  narrowed to `cmd/`, `internal/`, `go.mod`, `go.sum` via
  `lib.fileset` (smaller store source).
- `/version` reports the build version injected by the flake via
  ldflags (previously `(devel)` outside `go install` contexts).
- Frontend CSRF wiring is JSON-valid by construction: the shell's
  `hx-headers` attribute is built with `templ.JSONString` instead of
  string concatenation (a regression test parses the rendered attribute).
- CSRF token rotation on login and logout (`InvalidateCSRFCookie`, the
  nosurf fixation defense): the island adopts the fresh masked token
  without a reload via the new `GET /api/csrf` endpoint (`session.js`
  updates the meta tag and the body `hx-headers`; every token consumer
  reads live). Adoption failure falls back to a reload, which the
  post-login server session survives.
- The `Server-Timing` debug header is produced by the httputil
  servertiming middleware instead of a hand-rolled response writer
  (~40 lines deleted), keeping the same `WEBPHONE_DEBUG_TIMING` opt-in
  gate while adding CRLF sanitization and an SSE-safe writer.
- The toast wire-shape struct is now a type alias of the library's
  `cqrshtmx.ToastDetail`, so an upstream shape change fails this build
  instead of silently breaking the island's toast listener.

- `scripts/release.sh`: the release runbook (preconditions, fold
  check, version bump, gates, tag/push/verify, link check, stack
  relock + gates, aarch64 cross-builds, GitHub release) as one
  fail-fast command with `--dry-run`.
- `scripts/webphone-smoke.py --base` now probes foreign servers
  honestly: secret/injection-dependent checks are skipped with a
  stated reason, and bogus login credentials must be REJECTED (a 201
  flags a pre-v2.1.1 build that still mints sessions without
  verification).

### Fixed

- CSRF rejected every browser login behind the TLS-terminating proxy:
  a truthful browser POST arrives with `Origin: https://host` +
  `Sec-Fetch-Site: same-origin`, which the plain-HTTP listener read as
  a forged same-origin attestation and answered 403 — tabs never
  unlocked in any fronted deployment (v2.0.0 shipped this). The new
  `csrf.trusted_proxies` / `csrf.trusted_origins` config teaches the
  middleware the fronting shape; the NixOS module sets both when its
  vhost is enabled, and a subtest pins the exact fronted request.
- `hookFaxStatus` error mapping: empty `provider_ref` is now 400 (was
  404), unknown ref 404, other store failures 500 — parity with the
  message status hook.
- `messages.provider_ref` carries the same UNIQUE partial index as
  `fax_jobs`, closing the duplicate-receipt window on the messages side.
- Delivered messages render the distinct `wp-status-delivered` badge
  instead of reusing the sent style.
- Session→PBX credential construction is centralized
  (`Session.PBXCredentials()` + `SignInFirst`), removing four inline
  copies in the server handlers.
- Unreachable send gateways (message/fax) now answer 502 with a
  localized "saved as failed" note instead of 422 with the gateway's
  internal error text; validation mistakes keep their 422 reasons.

## [2.0.0] - 2026-09-19

### Added

- **Go unified-communications service** replacing the static site: the
  proven SIP call island plus server-rendered tabs for Messages
  (SMS/MMS), Fax, Voicemail, History, Contacts and Settings on one page
  (templ + HTMX partial swaps — the island never unloads, calls survive
  tab switches).
- Messaging: threads with unread badges, attachments in and out
  (content-addressed blob store), validation limits, live updates over a
  per-extension SSE feed (`threads`, `thread`, `fax`, `voicemail`).
- Fax: send PDFs (signature-checked, ≤20 MiB), receive documents via
  webhook, provider status callbacks, owner-scoped downloads.
- Voicemail and CDR history through the per-extension phone API, both
  directly and via a transparent `/phone-api/*` reverse proxy that
  injects the session's Basic credentials server-side.
- Gateway seam for outbound traffic: `loopback` (zero dependencies —
  everything works with no PBX) and `webhook` (multipart to a provider
  URL, `{"provider_ref"}` receipts). Inbound webhooks `/hooks/message`,
  `/hooks/fax`, `/hooks/fax/status` are guarded by a Bearer secret and
  fail closed when none is configured.
- Session model: the island's SIP REGISTER proves the extension
  credentials; the tabs share that login via a cookie session, and the
  SSE feed connects without a page reload after sign-in.
- Single-binary Nix package (`buildGoModule`, tests run inside the
  sandbox); aarch64-linux cross-build verified.
- Go test suite: DOM contract (34 island element ids), store lifecycle
  (caught a real unread-upsert bug), SSE fragment pushes, phone-api
  proxy, webhook gates, fax status callbacks.
- Integration contracts (gateway, hooks, phone API, `window.PBX_CONFIG`,
  FreeSWITCH bridge example, reverse-proxy deployment) documented in the
  README.
- Message delivery receipts: providers call `/hooks/message/status`
  (Bearer secret, fail-closed like every hook) with the `provider_ref`
  from the send receipt; the transcript's status badge flips to
  delivered/failed live over SSE, mirroring the fax status callback.
- German for the server-rendered tabs: ~90-key en/de dictionary, chosen
  per extension (settings tab, remembered server-side), with a header
  toggle that writes the `wp-lang` cookie and hot-swaps the tab without a
  reload; SSE-pushed fragments follow the extension's language.
- NixOS module (`nixosModules.default`): hardened systemd unit, all
  settings via a JSON file (`WEBPHONE_CONFIG`), `environmentFile` for
  secrets, optional nginx vhost with the WSS `/sip` proxy; evaluated by
  a flake check. The stale v1 `package/default.nix` is gone.
- Login rate limiting: per-IP token buckets on `/api/session` and the
  inbound `/hooks/*` endpoints (the hook limiter sits outside the
  secret gate so unknown secrets are throttled too).
- vCard import/export for personal contacts: `/contacts/import`
  (upsert-by-number) and `/contacts/export`.
- Transcript pagination: "Load older messages" fetches prior pages
  instead of a fixed window.
- History search/filter: `?q=` text and `?dir=` direction, with a wider
  fetch while filtering.
- Keyboard shortcuts in the island: A answer, H hangup, M mute, P hold,
  Esc reject/cancel, plus headset media keys.
- Manual theme toggle: cycles auto → light → dark, persists the choice
  (`wp-theme` in localStorage), overrides `prefers-color-scheme`.
- Fax page-count parsing: provider status payloads may quote pages as
  number or string (`pages`/`page_count`/`num_pages`); stored as a
  count.
- Architecture enforcement tests (`internal/arch`): the domain imports
  nothing internal, services never import server/web, and the island's
  calls/ice/connection modules stay pairwise independent.
- Expanded test coverage: config loader, gateway webhook mode, pbx
  client error paths, login rate limiting, history filter, vCard, i18n
  dictionary sync, unread-cache invalidation, webhook gates.

### Changed

- The static-site derivation is gone: consumers run the service binary
  and put TLS + the WSS `/sip` proxy in front (see README deployment).
- `window.PBX_CONFIG` is rendered by the server at `/config.js` from its
  own configuration instead of being supplied by the serving PBX.
- cqrs-htmx middleware adoption (the 2026-09-18 Pareto plan's 1%/4%/20%
  tiers, `docs/planning/archived/2026-09-18_21-45_cqrs-htmx-adoption-pareto-execution-plan.md`):
  the hand-rolled panic `recovery()` is now `cqrshtmx.RecoveryMiddleware`
  (full stack trace + method/path in the log, `http.ErrAbortHandler`
  re-raised per net/http convention); `cqrshtmx.RequestLoggingSlog` sits
  outermost so every request leaves one structured log line (200/404/401/
  429/SSE disconnects) with no bodies or credentials; the 83-line
  `keyedLimiter` is deleted in favor of `httputil.KeyedRateLimiter`
  (TTL-evicted per-key buckets, `MaxKeys`-cappable, computed
  `Retry-After`; keys stay port-stripped peer hosts until the stack
  proves XFF sanitization); `/healthz` no longer answers a constant "ok" —
  it serves `cqrshtmx.ReadinessHandler` with named `sqlite` (ping) and
  `blob-dir` (write probe) checks, 503 bodies name the failing check;
  and the SSE `events` handler's 36-line hand loop collapsed onto
  `Broadcaster.ServeSSE` (adds the library's `connected` handshake frame;
  `threads`/`thread`/`fax`/`voicemail` payloads untouched; no `retry:`
  hint at v4.9.0 — tag-verified).
- The unread badge count is cached per extension (5s TTL, invalidated
  on inbound/status/deletes) instead of rescanning every thread on each
  shell render.

### Fixed

- SSE payloads are swap-safe fragments: live pushes can no longer nest
  panels or wipe a half-typed composer draft, and open transcripts now
  update live (`thread` events were defined but never published before).
- The voicemail tab refreshes live on deletes and island voicemail polls
  (payload-less SSE nudge; the event was previously never sent).
- The `/phone-api` proxy rides a timeout-bounded HTTP client instead of
  the timeout-less `http.DefaultClient`.
- The phone-API client built request bodies it then never sent.
- A missing data directory is created at startup instead of failing with
  SQLite's cryptic "unable to open database file (14)".
- The on-screen Accept and Reject buttons did nothing: the island's
  module split left them calling `answerIncoming`/`rejectIncoming`
  without importing those functions, so every click died with a silent
  ReferenceError (keyboard shortcuts kept working). Incoming calls
  could not be answered from the UI; the upstream browser E2E caught
  it (callee never sent its 200 OK, the PBX timed the ring out at 60s).
- Strict-CSP console errors on every page load: htmx no longer injects
  its inline indicator styles (disabled via the `htmx-config` meta, with
  htmx deferred after it and the same rules shipped in `app.css`); the
  error panel's reload button uses a delegated `data-reload` listener
  instead of an inline `onclick`; and the framework's theme-preload
  script is allowed by exact CSP hash, two-way-guarded by
  `TestServedPageSatisfiesStrictCSP`.
- `/favicon.ico` 404: the shell now declares
  `<link rel="icon" href="/favicon.svg">`.
- The phone-api client percent-encoded `?` in request URLs
  (`history%3Flimit=30`), so history/voicemail requests 404'd upstream;
  path and query are now joined correctly (caught by the new client
  tests).

## [0.1.0] - 2026-09-17

### Added

- Standalone webphone UI, extracted from
  [nix-international-telephony](https://github.com/LarsArtmann/nix-international-telephony)
  `packages/webphone` (the UI lived there since v0.1.0 of that stack).
  That stack now consumes this flake as its `webphone` input.
- The 1590-line single-file app is restructured into ES modules
  (`src/app/`: config, i18n, ui, state, auth, audio, notify, panels,
  ice, connection, calls, main) bundled by esbuild into one
  same-origin `app.js` — unchanged behavior, reviewable pieces.
- Light theme alongside dark: full design-token system following
  `prefers-color-scheme` (previously dark-only).
- LED-style status pill, tactile keypad/button press states, focus
  rings, `prefers-reduced-motion` support, incoming-call pulse, stricter
  toast styling — same DOM contract as before (see AGENTS.md).
- `package/update.sh` for repinning the bundled sip.js tarball.

[Unreleased]: https://github.com/LarsArtmann/webphone/compare/v2.15.0...HEAD
[2.15.0]: https://github.com/LarsArtmann/webphone/compare/v2.14.0...v2.15.0
[2.14.0]: https://github.com/LarsArtmann/webphone/compare/v2.13.0...v2.14.0
[2.13.0]: https://github.com/LarsArtmann/webphone/compare/v2.12.0...v2.13.0
[2.12.0]: https://github.com/LarsArtmann/webphone/compare/v2.11.0...v2.12.0
[2.11.0]: https://github.com/LarsArtmann/webphone/compare/v2.10.0...v2.11.0
[2.10.0]: https://github.com/LarsArtmann/webphone/compare/v2.9.0...v2.10.0
[2.9.0]: https://github.com/LarsArtmann/webphone/compare/v2.8.0...v2.9.0
[2.8.0]: https://github.com/LarsArtmann/webphone/releases/tag/v2.8.0
[2.7.0]: https://github.com/LarsArtmann/webphone/releases/tag/v2.8.0
[2.6.0]: https://github.com/LarsArtmann/webphone/releases/tag/v2.6.0
[2.5.0]: https://github.com/LarsArtmann/webphone/releases/tag/v2.5.0
[2.4.0]: https://github.com/LarsArtmann/webphone/releases/tag/v2.4.0
[2.3.0]: https://github.com/LarsArtmann/webphone/releases/tag/v2.3.0
[2.2.0]: https://github.com/LarsArtmann/webphone/releases/tag/v2.2.0
[2.1.0]: https://github.com/LarsArtmann/webphone/releases/tag/v2.1.0
[2.0.0]: https://github.com/LarsArtmann/webphone/releases/tag/v2.0.0
[0.1.0]: https://github.com/LarsArtmann/webphone/releases/tag/v0.1.0
