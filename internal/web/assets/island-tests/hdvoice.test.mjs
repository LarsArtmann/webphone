// hdvoice.js under node:test: the SDP tuning is pure string work, so every
// shape the browser and the PBX hand us is pinned byte for byte.
import test from "node:test";
import assert from "node:assert/strict";

const { OPUS_MAX_BITRATE, hdVoiceModifier, tuneOpusFmtp } =
  await import("../island/app/hdvoice.js");

// Chrome's own audio section (CRLF), as sip.js hands it to a modifier.
const chromeOffer = [
  "v=0",
  "o=- 46117317 2 IN IP4 127.0.0.1",
  "s=-",
  "t=0 0",
  "m=audio 9 UDP/TLS/RTP/SAVPF 111",
  "a=rtpmap:111 opus/48000/2",
  "a=fmtp:111 minptime=10;useinbandfec=1",
  "a=extmap:1 urn:ietf:params:rtp-hdrext:ssrc-audio-level",
  "",
].join("\r\n");

const linesOf = (sdp) => sdp.split("\r\n");

test("the budget is the documented 64 kbps", () => {
  assert.equal(OPUS_MAX_BITRATE, 64000);
});

test("a Chrome-shaped description gains the budget on its Opus line only", () => {
  const tuned = tuneOpusFmtp(chromeOffer, OPUS_MAX_BITRATE);
  assert.deepEqual(linesOf(tuned), [
    "v=0",
    "o=- 46117317 2 IN IP4 127.0.0.1",
    "s=-",
    "t=0 0",
    "m=audio 9 UDP/TLS/RTP/SAVPF 111",
    "a=rtpmap:111 opus/48000/2",
    "a=fmtp:111 minptime=10; useinbandfec=1; maxaveragebitrate=64000",
    "a=extmap:1 urn:ietf:params:rtp-hdrext:ssrc-audio-level",
    "",
  ]);
});

test("a FreeSWITCH offer (30 kbps, spaced pairs) is raised to the budget", () => {
  const fsOffer =
    "a=rtpmap:107 opus/48000/2\r\n" +
    "a=fmtp:107 useinbandfec=1; maxaveragebitrate=30000; maxplaybackrate=48000; ptime=20; minptime=10; maxptime=40\r\n";
  assert.equal(
    tuneOpusFmtp(fsOffer, OPUS_MAX_BITRATE),
    "a=rtpmap:107 opus/48000/2\r\n" +
      "a=fmtp:107 useinbandfec=1; maxaveragebitrate=64000; maxplaybackrate=48000; ptime=20; minptime=10; maxptime=40\r\n",
  );
});

test("a PBX that allows 510 kbps is pinned DOWN to the budget", () => {
  const generous =
    "a=rtpmap:111 opus/48000/2\r\na=fmtp:111 maxaveragebitrate=510000; useinbandfec=1\r\n";
  assert.equal(
    tuneOpusFmtp(generous, OPUS_MAX_BITRATE),
    "a=rtpmap:111 opus/48000/2\r\na=fmtp:111 maxaveragebitrate=64000; useinbandfec=1\r\n",
  );
});

test("the key's case and spacing do not matter", () => {
  const odd = "a=rtpmap:111 opus/48000/2\na=fmtp:111 MaxAverageBitRate = 30000;minptime=10\n";
  assert.equal(
    tuneOpusFmtp(odd, OPUS_MAX_BITRATE),
    "a=rtpmap:111 opus/48000/2\na=fmtp:111 maxaveragebitrate=64000; minptime=10\n",
  );
});

test("the bitrate argument is carried verbatim", () => {
  assert.match(tuneOpusFmtp(chromeOffer, 96000), /maxaveragebitrate=96000\r\n/);
});

test("telephone-event and narrowband fmtp lines are untouched", () => {
  const mixed = [
    "m=audio 9 UDP/TLS/RTP/SAVPF 111 0 8 101",
    "a=rtpmap:111 opus/48000/2",
    "a=fmtp:111 minptime=10;useinbandfec=1",
    "a=rtpmap:0 PCMU/8000",
    "a=fmtp:0 0-15",
    "a=rtpmap:101 telephone-event/8000",
    "a=fmtp:101 0-16",
    "",
  ].join("\r\n");
  const tuned = linesOf(tuneOpusFmtp(mixed, OPUS_MAX_BITRATE));
  assert.equal(tuned[2], "a=fmtp:111 minptime=10; useinbandfec=1; maxaveragebitrate=64000");
  assert.equal(tuned[4], "a=fmtp:0 0-15");
  assert.equal(tuned[6], "a=fmtp:101 0-16");
  assert.equal(tuned.length, 8, "no line was added or dropped");
});

test("an Opus rtpmap without any fmtp line gets one right below it", () => {
  const bare = "a=rtpmap:111 opus/48000/2\r\na=setup:actpass\r\n";
  assert.equal(
    tuneOpusFmtp(bare, OPUS_MAX_BITRATE),
    "a=rtpmap:111 opus/48000/2\r\na=fmtp:111 maxaveragebitrate=64000\r\na=setup:actpass\r\n",
  );
});

test("every Opus payload type of every audio section is tuned", () => {
  const two = [
    "m=audio 5004 UDP/TLS/RTP/SAVPF 111",
    "a=rtpmap:111 opus/48000/2",
    "a=fmtp:111 minptime=10;useinbandfec=1",
    "m=audio 5006 UDP/TLS/RTP/SAVPF 107",
    "a=rtpmap:107 opus/48000/2",
    "a=fmtp:107 maxaveragebitrate=30000",
    "",
  ].join("\n");
  const tuned = tuneOpusFmtp(two, OPUS_MAX_BITRATE).split("\n");
  assert.match(tuned[2], /maxaveragebitrate=64000$/);
  assert.equal(tuned[5], "a=fmtp:107 maxaveragebitrate=64000");
});

test("no Opus, no change: the same string comes back", () => {
  const narrow = "m=audio 9 RTP/AVP 0\r\na=rtpmap:0 PCMU/8000\r\na=fmtp:0 0-15\r\n";
  assert.equal(tuneOpusFmtp(narrow, OPUS_MAX_BITRATE), narrow);
  assert.equal(tuneOpusFmtp("", OPUS_MAX_BITRATE), "");
});

test("LF-only SDP keeps its line endings", () => {
  const lf = "a=rtpmap:111 opus/48000/2\na=fmtp:111 useinbandfec=1\n";
  assert.equal(
    tuneOpusFmtp(lf, OPUS_MAX_BITRATE),
    "a=rtpmap:111 opus/48000/2\na=fmtp:111 useinbandfec=1; maxaveragebitrate=64000\n",
  );
});

test("the modifier keeps the type and pins the budget on what sip.js hands it", async () => {
  const tuned = await hdVoiceModifier({ type: "offer", sdp: chromeOffer });
  assert.equal(tuned.type, "offer");
  assert.match(tuned.sdp, /a=fmtp:111 minptime=10; useinbandfec=1; maxaveragebitrate=64000\r\n/);
  // A description sip.js would reject anyway comes straight back: the
  // modifier never invents an error of its own.
  const empty = {};
  assert.equal(await hdVoiceModifier(/** @type {any} */ (empty)), empty);
});
