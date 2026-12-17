# AGENTS.md carve evidence: the 2026-12-16 audio-quality train (2026-12-17)

**What this is.** Text moved VERBATIM out of `AGENTS.md` on 2026-12-17,
when the file reached its 160 000-byte readability ceiling
(`TestAgentsMdStaysReadable`). Every paragraph below once stood in
`AGENTS.md` at the named place; nothing was reworded. The no-loss proof
is `scripts/agents-md-carve-check.sh 3cc8da67 --evidence docs/evidence`
(3cc8da67 is the last revision before the train touched the file). Each
section names the rule that stayed behind and the paragraph's one home.

## Fleet-libs currency snapshot: the landed list and the forward items

Once the last two sentences of the "Fleet-libs utilization audit
(2026-11-04 …)" paragraph in `AGENTS.md` § What this is. What stayed:
the audit's scores, rulings and reopen triggers. Homes: the per-library
reports in `docs/review/libs/*.md` and the TODO_LIST reopen-trigger
registry. Each forward item below has its TODO_LIST row (the 1.27.4
toolchain roll, the dashboard `WithOIDC` trigger, the go-cqrs-lite
core/v5 trigger) or is marked done there (the cqrs-htmx family bump).

LANDED since the last sweep: httputil v1.9.0 + go-etag v0.6.2 (no-code treadmill) + go-paperless v0.5.3 via deps train 4 (8b4a45e8); go-idempotency walked v0.3.2→v0.6.0 by the fleet treadmill (18 invariants now; prod NO-GO unmoved); go-health v0.10.0 IS the Routes release (breaking DefaultRoutes/WithVersion — inert here, 0 hits, why the bump landed untouched); go-codec keeps its one test-side import (the D014 tombstone wire pin, v0.3.4 current).

FORWARD ITEMS: the cqrs-htmx 4-tag bump LANDED 2026-11-27 in go.mod (b95db765) (root v4.19.0, usermgmt v4.21.0, loginpage v4.19.0, identity-model v4.18.0; CHANGELOG [Unreleased] deps train); the go1.27.4 toolchain roll (GO-2026-6859 / CVE-2026-97054 MaxBytesReader crash flagged in httputil [Unreleased]; webphone builds 1.27.3); dashboard's in-flight native WithOIDC login (the first in-process fence alternative when tagged); go-cqrs-lite core/v5 pre-tag finalization (the next structural migration).

## cqrs-htmx round-3 audit: the shipped list

Once the first sentence of the "cqrs-htmx round-3 audit (2026-10-25 …)"
paragraph in `AGENTS.md` § What this is. What stayed: the score, the
"ALL SHIPPED" verdict and the UNWIRED AuditLog ruling. Home:
`docs/research/2026-10-25_cqrs-htmx-deep-dive.html`.

cqrs-htmx round-3 audit (2026-10-25, score 71/100 over 5 adopted modules; supersedes the 09-19 root-only baseline): adoption is deep and deliberate; the three opportunities it flagged were ALL SHIPPED the same day by the SUPERB train: (1) `cqrshtmx.ProjectionReadinessCheck` + `ServiceConfig.OnProjectionFailed` are WIRED — /healthz carries a passkey-gated "projections" check (failed/draning projectionhost ⇒ 503 naming the worker, guard-pinned) and userauth.New logs the OnProjectionFailed WARN; (2) the identity train (usermgmt v4.16.0 + identity-model v4.14.0 + webauthn v4.13.0) is fully LANDED — both FinishLogin stubs return the used credential, WebAuthn clone detection is pinned by test (non-advancing counter ⇒ Rejection), and the durable auth-audit journal was verified queryable in a live boot (LoginFailed Auth rows in usermgmt.db); (3) `ExtensionHubs.Shutdown` (Broadcaster.Close, pre-drain in cmd/webphone) releases live /events streams instantly — restarts no longer burn the 30s drain budget with a tab open (drain test pins ≪30s).

## gomod-check's retired false-positive family

Once the "Buildflow health warning" paragraph of `AGENTS.md`. What
stayed: this repo never commits `vendor/`, and a stray one is trashed.
Homes: `docs/lessons.md` (Nix) and `.buildflow.yml`.

RETIRED KNOWN TOOL BUG — gomod-check's vendor-consistency false-positive family (99 findings after the passkey train's usermgmt/webauthn deps, verified FALSE POSITIVE) HEALED by 2026-10-15 (metaengine train's tidy + direct go-cqrs-lite requires); the tool runs UNSKIPPED (rationale in .buildflow.yml). 2026-10-17: the 10-15 note's "committed-vendor stance" was DRIFT — this repo NEVER committed vendor/ (git history is empty on that path); it was a stray local `go mod vendor` artifact, trashed 2026-10-17 (a present vendor/ silently forces -mod=vendor on local builds and masks module-graph breakage; nix builds are proxyVendor=true from the proxy, CI checks out no vendor/). Cache-clean gomod-check: ZERO findings.

## The audio-quality rule in its long form (2026-12-16)

The first, long form of the "Audio quality" rule in `AGENTS.md` §
Hard-won rules, shortened the day after to the rule alone. Homes:
`docs/research/2026-12-16_audio-quality-research.md` (every measurement)
and `docs/lessons.md` (the two stories).

- **Audio quality (2026-12-16 train; research: `docs/research/2026-12-16_audio-quality-research.md`)**: Chrome's Opus UPLINK budget is set by the REMOTE description's `maxaveragebitrate` (audio-only default 32 kbps; FreeSWITCH's offers carry 30000 from compiled `mod_opus` defaults, its answers carry nothing) — `hdvoice.js` is the sip.js description modifier pinning `maxaveragebitrate=64000` on every offer AND answer of a dialog (sip.js runs a session's modifiers on both sides' descriptions, so a modifier never knows which side it sees), wired through `calls.js` `sessionMediaOptions` (the ONE media-ask home, shared by the dial and the answer; re-INVITEs inherit it). Measured in Chromium 159, both roles: `outbound-rtp.targetBitrate` 32000 → 64000, 43 → 76 kbps on the wire. `RTCRtpSender.setParameters({encodings:[{maxBitrate}]})` moves it too — `maxBitrateBps` is the NATIVE API's name and a silent no-op on the web encodings object (the first probe read that typo as "setParameters does nothing for audio"; story: docs/lessons.md). SAFE toward the PBX by source: `mod_opus` keeps no receive-side bitrate cap; RFC 7587 §7.1's "sender MUST NOT exceed" is overridden deliberately — the spec-clean completion is `opus.conf.xml` `maxaveragebitrate=64000` in the stack. NEVER add explicit echo/noise/AGC constraints (they ARE the measured Chrome defaults; `voiceIsolation` is advertised but stays `false` on Linux desktop Chrome). Quality panel (`ice.js`): the codec is read through the stream's `codecId` (the report lists every codec the far end offered) and every rate is a 10 s window (`concealedSamples` exists, `totalSamplesConcealed` does not); hints are rate-based, en + de. FreeSWITCH never retransmits audio (no audio `a=rtcp-fb`, `handle_nack` is video-flag-gated), runs its encoder at `OPUS_AUTO` with FEC at a fixed 20 % loss expectation, has no receive jitter buffer by default, and exchanges RTCP every 1 s on WebRTC legs (the panel's "loss out"). The device check acquires with `micConstraints()` (the PICKED mic) and logs the applied track settings. Ring tones ride 15 ms gain envelopes and `toneTicker` queues ONE burst while the AudioContext is suspended (its clock stands still — every interval callback used to land on the same instant). Stack-side levers (out of repo): narrowband-first `outbound_codec_prefs`, `auto-jitterbuffer-msec`, `adjust-bitrate`.

## The docs-gates pre-flight rule in its long form (2026-12-16)

The first, long form of the sentence appended to the "Docs-health
ritual" rule in `AGENTS.md` § Conventions, shortened the day after to
the rule alone. Story: `docs/lessons.md` (the audio-quality train).

The pre-flight judges TODO rows ONLY — a CHANGELOG / FEATURES / AGENTS line can tip the same bar after the fact
(2026-12-16: five new prose lines took one ordinary word from 26 to 29 living lines, and an ARCHIVED 2026-09-19 item flipped to UNHARVESTED
though its plan's checkboxes were long closed): when `--audit-all` names an OLD item and `--explain-item` says "only generic tokens matched",
reword the NEW lines, never the archived verdict.

### The middle form (the same day)

- **Audio quality (2026-12-16; every measurement, the rejected levers and the stack-side ones: `docs/research/2026-12-16_audio-quality-research.md`)**: Chrome's Opus uplink follows the REMOTE fmtp's `maxaveragebitrate` (default 32 kbps; FreeSWITCH's offers say 30000), so `hdvoice.js` pins 64000 on every offer and answer — above the PBX's declared cap on purpose (safe: `mod_opus` has no receive-side cap, and FreeSWITCH never retransmits audio), through `calls.js` `sessionMediaOptions`, the ONE media-ask home. Never request echo/noise/AGC/`voiceIsolation` constraints (they are the defaults, or inert); `setParameters` spells it `maxBitrate` (`maxBitrateBps` is a silent no-op). `ice.js` reads the codec through the stream's `codecId` and every rate over a 10 s window.

## The served-JS-file counts of the island type-gate bullet

Until 2026-12-17 the bullet read "EVERY served JS file (31, 26 of them
under island/app/)". The train's `hdvoice.js` made it (32, 27); the old
numbers are recorded here so the no-loss proof stays exact.

