# Audio quality: what the island can move, measured (2026-12-16)

**Snapshot:** measured and source-read 2026-12-16 on webphone `main`
against Chromium 159.0.0.0 (Linux, headless loopback), libopus 1.6.1
from the nix store, the vendored sip.js 0.21.2 sources, the
`signalwire/freeswitch` sources, and the stack checkout
`~/projects/nix-international-telephony`. Verdict up front: **four
island changes shipped, each resting on a measurement** — the Opus
uplink budget doubled (32 → 64 kbps), the connection-quality panel
tells the truth about a call's last ten seconds, the device check
proves the microphone a call will actually open, and the ring tones
stopped clicking. The largest remaining lever is not in this repo: the
stack offers external legs narrowband G.711 first.

## Method

- **Browser probe.** Two peer connections (`RTCPeerConnection`) in one
  headless Chromium,
  (fake file-backed microphone), offer/answer applied in sip.js's
  order (create → modifiers → setLocal; far side → modifiers →
  setRemote), then `getStats()` over fixed 8 s windows. The shipped
  module was imported from the checkout over a loopback HTTP server, so
  the browser ran the bytes that ship.
- **Encoder probe.** libopus through `ctypes`, the exact store build
  FreeSWITCH 1.11.1 links, fed white noise and a formant-shaped
  speech-like signal (mono, 20 ms frames, VBR, VOIP mode, FEC on).
- **Source reading.** sip.js 0.21.2 (tarball), `mod_opus.c`,
  `switch_rtp.c`, `switch_core_media.c` and the vanilla configs of
  `signalwire/freeswitch`, plus the `strings` of the local `mod_opus.so`.
  Every claim below says which of the three it stands on.

## Ground truth

### The browser's Opus uplink budget (measured)

The budget is set by what the REMOTE description declares, never by the
local one:

| What the sender applied as its remote description                | `targetBitrate` | on the wire |
| ---------------------------------------------------------------- | --------------: | ----------: |
| Chrome's default fmtp (`minptime=10;useinbandfec=1`)             |          32 000 |  43–44 kbps |
| FreeSWITCH's offer fmtp (`maxaveragebitrate=30000`)              |          30 000 |     42 kbps |
| the same offer after the shipped `hdvoice.js` modifier           |          64 000 |     76 kbps |
| Chrome's default, then `setParameters` with `maxBitrate: 64000`  |          64 000 |     76 kbps |
| Chrome's default, then `setParameters` with `maxBitrate: 128000` |         128 000 |    140 kbps |

Wire figures include IP/UDP/RTP headers (about 12 kbps at 50 packets
per second). Adding `maxaveragebitrate` to the sender's OWN offer
changes nothing (measured). `setParameters` moves the budget too, but
only with the standard field name `maxBitrate` — `maxBitrateBps` is the
native API's name and is silently dropped on the web `encodings`
object (measured: the first probe run used it and read "no effect").

### What the PBX sends (measured encoder, source-read config)

| Encoder setting                            | white noise | speech-like |
| ------------------------------------------ | ----------: | ----------: |
| `OPUS_AUTO` (FreeSWITCH's vanilla default) |   45.4 kbps |   40.2 kbps |
| capped at 64 kbps                          |   57.1 kbps |   50.4 kbps |
| capped at 32 kbps                          |   28.7 kbps |   25.5 kbps |

### The microphone (measured)

`getUserMedia({ audio: true })` on Chromium 159 reports
`echoCancellation`, `noiseSuppression` and `autoGainControl` on, one
channel, 48 kHz — asking for them explicitly is a no-op. `voiceIsolation`
is listed in `getSupportedConstraints()` and stays `false` even when
requested: the flag (Chrome 123+) only takes effect on platforms with a
system denoiser, which this Linux desktop is not.

### Stat names (measured)

Inbound audio carries `concealedSamples`, `silentConcealedSamples`,
`concealmentEvents`, `jitterBufferDelay`, `jitterBufferEmittedCount`,
`jitterBufferTargetDelay` and `totalSamplesReceived`; `totalSamplesConcealed`
does not exist. `RTCRtpReceiver.jitterBufferTarget` exists and defaults
to `null`; setting 150 raised the average buffer delay to about 126 ms
against a 30–78 ms baseline.

## The PBX side (source-read)

With the vanilla `opus.conf.xml` the stack ships:

- **Offers** (incoming calls) carry the Opus fmtp
  `useinbandfec=1; maxaveragebitrate=30000; maxplaybackrate=48000; ptime=20; minptime=10; maxptime=40`
  — `maxaveragebitrate=30000` is a compiled default of `mod_opus`.
- **Answers** to a browser offer carry `useinbandfec=1; minptime=10`:
  no budget, so Chrome's 32 kbps default stands.
- **The encoder** runs at `OPUS_AUTO` with in-band FEC on and a fixed
  20 % loss expectation. A browser's `maxaveragebitrate` is parsed and
  then discarded for the encoder unless `bitrate-negotiation` or
  `asymmetric-sample-rates` is on, and the browser's receiver reports
  are not consumed unless `adjust-bitrate` is on.
- **No receive-side cap.** `switch_opus_decode()` hands every packet to
  libopus; Opus packets are self-describing.
- **No audio retransmission, either way.** FreeSWITCH emits no
  `a=rtcp-fb` for audio, parses none for audio, and `handle_nack()`
  needs the VIDEO session flag plus a video-only send buffer. Lost
  audio is repaired by in-band FEC and prediction alone.
- **WebRTC legs exchange RTCP** for audio every 1000 ms
  (`switch_core_session_set_ice`), which is what the panel's "loss out"
  reads.
- **No receive jitter buffer by default** (`auto-jitterbuffer-msec`
  unset): a late packet is concealed, not waited for.

## What shipped

1. **HD voice — `hdvoice.js`.** One sip.js description modifier pins
   `maxaveragebitrate=64000` on the Opus line of every offer and answer
   of a dialog, the browser's own and the PBX's. Result (measured, both
   roles): `targetBitrate` 32 000 → 64 000 and 43 → 76 kbps on the wire.
   RFC 7587 §7.1 tells a sender not to exceed what the receiver
   declared; the override is deliberate and safe toward this PBX (no
   receive-side cap, source-read). The spec-clean form is the PBX
   advertising 64 kbps itself, after which the modifier changes nothing
   on the wire. One trade is accepted: Chrome does not adapt the audio
   bitrate to the link, so an uplink that cannot carry about 62 kbps of
   speech loses more at this budget than at 32 — the panel's loss hints
   are what makes that visible.
2. **Connection-quality panel (`ice.js`).** Rates over a sliding 10 s
   window instead of call-long counters: loss in, loss out (the PBX's
   receiver reports — measured from the first sample that carries
   them, because they arrive seconds into the call), synthesized-audio
   share, jitter, buffer depth, in/out bitrate, and the NEGOTIATED codec
   read through the stream's `codecId` (the old code printed the first
   audio codec in the report, which is every codec the far end
   offered). Hints, English and
   German, fire on the rate: at least 2 % loss or synthesis inside a
   window of at least 5 s, 300 ms round trip, a non-Opus codec. The old
   hint fired at a cumulative 50 lost packets — a false alarm in every
   long call and silence in a short bad one.
3. **Device check (`selftest.js`).** It acquires with the call's own
   constraints (`micConstraints()`), so the picked microphone is what
   gets proven and a stale pick fails there with a sentence saying where
   to fix it, and it logs what the browser applied to the track.
4. **Ring tones (`audio.js`).** Every burst rides a 15 ms gain envelope
   (Web Audio de-clicks nothing on `start`/`stop`), and a suspended
   context queues ONE burst: its clock stands still, so each interval
   tick used to schedule onto the same instant and the first interaction
   fired them all at once.

## Considered and not shipped

- **`voiceIsolation`.** Inert on this platform (measured), destructive
  for anything that is not speech, absent from Firefox and Safari. The
  device check reports the applied value instead.
- **Explicit echo/noise/gain constraints.** Already the defaults
  (measured); adding them would only duplicate the browser.
- **A fixed `jitterBufferTarget`.** Adds latency without evidence that
  this deployment needs it; NetEq stays adaptive and the panel now
  shows the delay it chooses.
- **`setParameters` as the uplink lever.** Works (measured) but is
  imperative: it needs a sender to exist and a per-sender call, where
  the description modifier rides the negotiation sip.js already runs
  for every re-INVITE, and needs only the RFC 7587 negotiation (Firefox
  grew `maxBitrate` for audio in 144).
- **Asking the PBX for audio NACK.** Impossible on this PBX
  (source-read above); not a webphone change.

## Levers outside this repo

The stack (`modules/freeswitch.nix`) sets
`outbound_codec_prefs=PCMU,PCMA,G722,OPUS` and overrides nothing in
`opus.conf.xml` or the internal profile's jitter buffer:

- **Trunk codec order.** External legs are offered narrowband G.711
  first, so an external call is narrowband end to end however good the
  browser leg is. Wideband-first (G.722, Opus) is the largest
  perceived-quality lever for external calls and depends on what the
  carrier negotiates — verify before reordering.
- **`opus.conf.xml` `maxaveragebitrate=64000`.** Makes the PBX advertise
  64 kbps in offers and answers (the spec-clean form of change 1) and
  caps its own encoder at 64 kbps, above the 40–45 kbps it spends today.
- **`auto-jitterbuffer-msec` on the internal profile.** FreeSWITCH
  conceals a late packet instead of waiting for it. A 60–100 ms buffer
  is the common WebRTC answer; this is an inference from the verified
  default, not a measurement, and owes a listening test.
- **`adjust-bitrate=1`.** Lets the encoder follow the browser's loss
  reports instead of a fixed 20 % FEC expectation. Optional.

## The panel, rendered by the shipped module

The same loopback pair also ran the real `ice.js` (imported from the
checkout; stubs replaced only the island's DOM and session-table
singletons). Thirteen seconds into a clean call it rendered:

```text
ice: connected  path: host → host
audio: opus 48 kHz  out 76 kbps  in 76 kbps  rtt 1 ms
quality (10 s):  loss 0.0% in · 0.0% out · synthesized 0.0% · jitter 1 ms · buffer 32 ms
· direct local-network path
```

against a raw `targetBitrate` of 64 000 and a `codecId` resolving to
`audio/opus/48000`. That run found one defect the unit fixtures could
not: the PBX-side receiver report arrives seconds into the call, and
the window's first sample without it had voided the out-loss rate.

## Re-measuring

The probe scripts lived in a session cache and are not part of the
tree. To rebuild: serve a blank page and the island directory over a
loopback HTTP server, open it in Chromium with
`--use-fake-device-for-media-stream --use-file-for-fake-audio-capture=<wav>`,
build an offer/answer pair with and without
`hdVoiceModifier`, and read `outbound-rtp.targetBitrate` plus
`bytesSent + headerBytesSent` over a fixed window. Expect 32 000
without the modifier and 64 000 with it.
