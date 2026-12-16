// ice.js panel rendering under node:test: the live stats lines, the
// setup-timing line composed from pcsetup's event marks plus the
// first-media timestamp the poll itself records, and the audio-quality
// window — rates and hints are read over the last seconds, never over the
// whole call.
import test from "node:test";
import assert from "node:assert/strict";

import { installBrowserGlobals } from "./helpers.mjs";

const doc = installBrowserGlobals();

// The panel ticks on a 2 s interval and stamps samples with Date.now();
// the test owns both clocks, so a "call" advances exactly as far as a
// test says it did.
let clock = 1_000_000;
Date.now = () => clock;
/** @type {(() => Promise<void>) | null} */
let tickFn = null;
globalThis.setInterval = /** @type {any} */ ((fn) => {
  tickFn = /** @type {any} */ (fn);
  return 1;
});
globalThis.clearInterval = /** @type {any} */ (() => {});

const { sessions, state } = await import("../island/app/state.js");
const { startIcePanel, stopIcePanel } = await import("../island/app/ice.js");
const { instrumentSessionDescriptionHandler } = await import("../island/app/pcsetup.js");
const i18n = await import("../island/app/i18n.js");

const flush = async (rounds = 12) => {
  while (rounds--) await new Promise((resolve) => setImmediate(resolve));
};

/** One poll, 2 s after the previous one. */
const tick = async () => {
  clock += 2000;
  assert.ok(tickFn, "the panel is ticking");
  await tickFn();
  await flush();
};

const makePC = (statsEntries) => {
  const listeners = {};
  return {
    iceConnectionState: "connected",
    iceGatheringState: "complete",
    addEventListener(type, fn) {
      (listeners[type] ??= []).push(fn);
    },
    fire(type) {
      for (const fn of listeners[type] ?? []) fn();
    },
    async getStats() {
      return new Map(typeof statsEntries === "function" ? statsEntries() : statsEntries);
    },
  };
};

const opus = { type: "codec", mimeType: "audio/opus", clockRate: 48000 };

/**
 * The stats of one poll. `c` carries the cumulative audio counters.
 * @returns {Array<[string, object]>}
 */
const statsFrame = (c = /** @type {any} */ ({}), codec = opus) => [
  ["t1", { type: "transport", selectedCandidatePairId: "p1" }],
  [
    "p1",
    {
      type: "candidate-pair",
      id: "p1",
      selected: true,
      nominated: true,
      state: "succeeded",
      currentRoundTripTime: c.rtt ?? 0.021,
      localCandidateId: "l1",
      remoteCandidateId: "r1",
    },
  ],
  ["l1", { type: "local-candidate", candidateType: "srflx" }],
  ["r1", { type: "remote-candidate", candidateType: "host" }],
  [
    "in",
    {
      type: "inbound-rtp",
      kind: "audio",
      codecId: "c",
      packetsLost: c.lostIn ?? 0,
      packetsReceived: c.received ?? 0,
      jitter: 0.002,
      bytesReceived: c.bytesIn ?? 0,
      headerBytesReceived: 0,
      concealedSamples: c.concealed ?? 0,
      totalSamplesReceived: c.samples ?? 0,
      jitterBufferDelay: c.delay ?? 0,
      jitterBufferEmittedCount: c.emitted ?? 0,
    },
  ],
  [
    "out",
    {
      type: "outbound-rtp",
      kind: "audio",
      codecId: "c",
      packetsSent: c.sent ?? 0,
      bytesSent: c.bytesOut ?? 0,
      headerBytesSent: 0,
    },
  ],
  ["rin", { type: "remote-inbound-rtp", kind: "audio", packetsLost: c.lostOut ?? 0 }],
  ["c", codec],
];

// Two seconds of a healthy 64 kbps call: 100 packets each way, nothing
// lost, nothing synthesized, a 50 ms jitter buffer.
const healthyStep = (c, loss = {}) => ({
  lostIn: c.lostIn + (loss.in ?? 0),
  received: c.received + 100 - (loss.in ?? 0),
  lostOut: c.lostOut + (loss.out ?? 0),
  sent: c.sent + 100 - (loss.out ?? 0),
  bytesIn: c.bytesIn + 16000,
  bytesOut: c.bytesOut + 16000,
  concealed: c.concealed + (loss.concealed ?? 0),
  samples: c.samples + 96000 - (loss.concealed ?? 0),
  delay: c.delay + 5,
  emitted: c.emitted + 100,
  ...(loss.rtt != null ? { rtt: loss.rtt } : {}),
});

const zeroCounters = {
  lostIn: 0,
  received: 0,
  lostOut: 0,
  sent: 0,
  bytesIn: 0,
  bytesOut: 0,
  concealed: 0,
  samples: 0,
  delay: 0,
  emitted: 0,
};

const focus = (id, pc) => {
  sessions.set(id, {
    session: { sessionDescriptionHandler: { peerConnection: pc } },
    startedAt: Date.now(),
  });
  state.focusedId = id;
};

const panelText = () =>
  doc
    .getElementById("ice-panel")
    .children.map((line) => line.textContent)
    .join("\n");

const hintLines = () =>
  doc
    .getElementById("ice-panel")
    .children.filter((line) => line.className === "hintline")
    .map((line) => line.textContent);

test("the panel renders live stats plus the setup story once media flows", async () => {
  const pc = makePC(statsFrame({ bytesIn: 4096, received: 128 }));
  instrumentSessionDescriptionHandler({ peerConnection: pc });
  pc.iceGatheringState = "gathering";
  pc.fire("icegatheringstatechange");
  pc.iceGatheringState = "complete";
  pc.fire("icegatheringstatechange");
  pc.iceConnectionState = "connected";
  pc.fire("iceconnectionstatechange");

  focus("c1", pc);

  startIcePanel();
  await flush();
  const text = panelText();
  stopIcePanel();

  assert.match(text, /ice: connected\s+path: srflx → host/);
  assert.match(text, /audio: opus 48 kHz\s+out —\s+in —\s+rtt 21 ms/);
  // The first poll has no window to measure over: every rate is unknown,
  // never a zero that would read as "measured and fine".
  assert.match(
    text,
    /quality \(10 s\):  loss — in · — out · synthesized — · jitter 2 ms · buffer —/,
  );
  assert.match(text, /setup: gather \d+ ms/);
  assert.match(text, /ice \+\d+\.\d s/);
  assert.match(text, /first media \+\d+\.\d s/);
  assert.doesNotMatch(text, /packets lost|round trip|instead of Opus/);
  sessions.delete("c1");
  i18n.setLang("en");
});

test("an uninstrumented call shows the live lines but no setup line", async () => {
  const pc = makePC(statsFrame());
  focus("c2", pc);

  startIcePanel();
  await flush();
  const text = panelText();
  stopIcePanel();

  assert.match(text, /path: srflx → host/, "the pair still resolves");
  assert.match(text, /loss — in/, "no window yet, nothing claimed");
  assert.doesNotMatch(text, /setup:/, "no event marks, no setup story");
  assert.doesNotMatch(text, /first media/, "no bytes, no first-media mark");
  sessions.delete("c2");
});

test("rates are measured over the window and read clean on a healthy call", async () => {
  let counters = { ...zeroCounters };
  const pc = makePC(() => statsFrame(counters));
  focus("c3", pc);

  startIcePanel();
  await flush();
  for (let i = 0; i < 4; i += 1) {
    counters = healthyStep(counters);
    await tick();
  }
  const text = panelText();
  const hints = hintLines();
  stopIcePanel();
  sessions.delete("c3");

  assert.match(text, /audio: opus 48 kHz\s+out 64 kbps\s+in 64 kbps\s+rtt 21 ms/);
  assert.match(
    text,
    /quality \(10 s\):  loss 0\.0% in · 0\.0% out · synthesized 0\.0% · jitter 2 ms · buffer 50 ms/,
  );
  assert.deepEqual(
    hints,
    [`· ${i18n.t("iceSrflx")}`],
    "a clean window adds no quality hint",
  );
});

test("loss hints follow the RATE, not the call-long count", async () => {
  // 500 packets were lost earlier in the call; the last seconds are clean.
  let counters = { ...zeroCounters, lostIn: 500, lostOut: 500 };
  const pc = makePC(() => statsFrame(counters));
  focus("c4", pc);

  startIcePanel();
  await flush();
  for (let i = 0; i < 4; i += 1) {
    counters = healthyStep(counters);
    await tick();
  }
  assert.deepEqual(
    hintLines().filter((line) => /never (arrived|reached)/.test(line)),
    [],
    "an old loss never warns again",
  );

  // Now 5 of every 100 packets go missing in both directions.
  for (let i = 0; i < 5; i += 1) {
    counters = healthyStep(counters, { in: 5, out: 5 });
    await tick();
  }
  const text = panelText();
  const hints = hintLines();
  stopIcePanel();
  sessions.delete("c4");

  assert.match(text, /loss 5\.0% in · 5\.0% out/);
  assert.ok(hints.includes(`· ${i18n.t("iceLossIn")("5.0")}`), hints.join("\n"));
  assert.ok(hints.includes(`· ${i18n.t("iceLossOut")("5.0")}`), hints.join("\n"));
  // The cumulative count (525 lost over the whole call) says nothing on
  // its own and is not what the panel prints.
  assert.equal(counters.lostIn, 525);
  assert.doesNotMatch(text, /525/);
});

test("a loss inside a window too short to judge stays silent", async () => {
  let counters = { ...zeroCounters };
  const pc = makePC(() => statsFrame(counters));
  focus("c5", pc);

  startIcePanel();
  await flush();
  // Two polls span 4 s — under the 5 s a rate needs before it hints.
  for (let i = 0; i < 2; i += 1) {
    counters = healthyStep(counters, { in: 50 });
    await tick();
  }
  const text = panelText();
  stopIcePanel();
  sessions.delete("c5");

  assert.match(text, /loss 50\.0% in/, "the number is shown as measured");
  assert.ok(
    !hintLines().some((line) => /never arrived/.test(line)),
    "but a 4 s window is not a verdict",
  );
});

test("synthesized audio and a long round trip each earn their hint", async () => {
  let counters = { ...zeroCounters };
  const pc = makePC(() => statsFrame({ ...counters, rtt: 0.45 }));
  focus("c6", pc);

  startIcePanel();
  await flush();
  for (let i = 0; i < 4; i += 1) {
    // 5% of the played audio was bridged by the decoder.
    counters = healthyStep(counters, { concealed: 4800 });
    await tick();
  }
  const text = panelText();
  const hints = hintLines();
  stopIcePanel();
  sessions.delete("c6");

  assert.match(text, /synthesized 5\.0%/);
  assert.ok(hints.includes(`· ${i18n.t("iceConcealed")("5.0")}`), hints.join("\n"));
  assert.ok(hints.includes(`· ${i18n.t("iceRtt")("450")}`), hints.join("\n"));
});

test("the codec is the negotiated one, not the first the far end offered", async () => {
  // OpUS is listed first in the report, but the streams run PCMU.
  const pcmu = { type: "codec", mimeType: "audio/PCMU", clockRate: 8000 };
  const frame = () => {
    const entries = statsFrame(zeroCounters, pcmu);
    entries.splice(3, 0, ["c-first", opus]);
    return entries;
  };
  const pc = makePC(frame);
  focus("c7", pc);

  startIcePanel();
  await flush();
  const text = panelText();
  const hints = hintLines();
  stopIcePanel();
  sessions.delete("c7");

  assert.match(text, /audio: PCMU 8 kHz/, "read through the stream's codecId");
  assert.ok(hints.includes(`· ${i18n.t("iceCodec")("PCMU 8 kHz")}`), hints.join("\n"));
});

test("a leg without PBX receiver reports keeps the other rates", async () => {
  let counters = { ...zeroCounters };
  const pc = makePC(() => statsFrame(counters).filter(([id]) => id !== "rin"));
  focus("c8", pc);

  startIcePanel();
  await flush();
  for (let i = 0; i < 4; i += 1) {
    counters = healthyStep(counters);
    await tick();
  }
  const text = panelText();
  stopIcePanel();
  sessions.delete("c8");

  assert.match(text, /out 64 kbps\s+in 64 kbps/);
  assert.match(text, /loss 0\.0% in · — out/, "the PBX's view is unknown, not zero");
});

test("receiver reports that arrive after the window opened do not void it", async () => {
  // Seen in a real Chromium: the PBX side's remote-inbound-rtp appears a
  // few seconds into the call, after the panel's first samples.
  let counters = { ...zeroCounters };
  let haveReports = false;
  const pc = makePC(() => {
    const entries = statsFrame(counters);
    return haveReports ? entries : entries.filter(([id]) => id !== "rin");
  });
  focus("c9", pc);

  startIcePanel();
  await flush();
  for (let i = 0; i < 2; i += 1) {
    counters = healthyStep(counters);
    await tick();
  }
  assert.match(panelText(), /loss 0\.0% in · — out/, "unknown until a report exists");

  haveReports = true;
  for (let i = 0; i < 2; i += 1) {
    counters = healthyStep(counters);
    await tick();
  }
  assert.match(
    panelText(),
    /loss 0\.0% in · 0\.0% out/,
    "the first sample lacking the report no longer voids the out-rate",
  );

  // 10 of the 200 packets sent since the reports arrived are missed — 10
  // of the 300 the window covers: the share is weighed against the span
  // the reports cover (5.0%), never against the whole window (3.3%).
  counters = healthyStep(counters, { out: 10 });
  await tick();
  const text = panelText();
  stopIcePanel();
  sessions.delete("c9");

  assert.match(text, /loss 0\.0% in · 5\.0% out/);
});

test("the quality hints exist in German too", () => {
  const de = i18n.I18N.de;
  assert.match(de.iceLossIn("4.0"), /4\.0 %/);
  assert.match(de.iceLossOut("4.0"), /4\.0 %/);
  assert.match(de.iceConcealed("4.0"), /4\.0 %/);
  assert.match(de.iceRtt("450"), /450 ms/);
  assert.match(de.iceCodec("PCMU 8 kHz"), /PCMU 8 kHz statt Opus/);
});
