// audio.js under node:test — the shared-AudioContext contract. Chrome
// leaves a context created outside a user gesture `suspended`, so the
// incoming ring (which has no gesture) would be SILENT. The module must
// therefore (a) never construct the context at import, (b) share ONE
// context across ringback and ring tone, and (c) expose resumeAudio()
// for the gesture handlers in calls.js to bring it to running.
import test from "node:test";
import assert from "node:assert/strict";

import { installBrowserGlobals } from "./helpers.mjs";

installBrowserGlobals();

const contexts = [];
const node = () => ({ connect: () => node(), start() {}, stop() {} });
globalThis.AudioContext = class {
  constructor() {
    this.currentTime = 0;
    this.destination = {};
    this.state = "suspended";
    this.resumeCalls = 0;
    /** Every oscillator the context was asked for, in order. */
    this.oscillators = [];
    /** Every gain node the context was asked for, in order. */
    this.gains = [];
    contexts.push(this);
  }
  createOscillator() {
    const osc = {
      frequency: {},
      connect: node,
      starts: [],
      stops: [],
      start(at) {
        this.starts.push(at);
      },
      stop(at) {
        this.stops.push(at);
      },
    };
    this.oscillators.push(osc);
    return osc;
  }
  createGain() {
    // A recording AudioParam: each automation call lands as one event.
    const events = [];
    const gain = {
      value: 0,
      setValueAtTime(value, at) {
        events.push(["set", value, at]);
      },
      linearRampToValueAtTime(value, at) {
        events.push(["ramp", value, at]);
      },
    };
    const param = { gain, events, connect: node };
    this.gains.push(param);
    return param;
  }
  resume() {
    this.resumeCalls += 1;
    this.state = "running";
    return Promise.resolve();
  }
  setSinkId(deviceId) {
    this.sinkCalls = this.sinkCalls || [];
    this.sinkCalls.push(deviceId);
    return Promise.resolve();
  }
};

const loadAudio = (tag) => import(`../island/app/audio.js?case=${tag}`);

test("importing constructs no AudioContext; the first tone creates it lazily", async () => {
  const before = contexts.length;
  const audio = await loadAudio("lazy-create");
  assert.equal(contexts.length, before, "import must not construct an AudioContext");
  audio.ringToneStart();
  assert.equal(contexts.length, before + 1, "the ring tone lazily creates the context");
  audio.ringToneStop();
});

test("ringback and ring tone share ONE context", async () => {
  const before = contexts.length;
  const audio = await loadAudio("shared-ctx");
  audio.ringToneStart();
  audio.ringbackStart();
  assert.equal(contexts.length, before + 1, "one shared context for both tones");
  audio.ringToneStop();
  audio.ringbackStop();
});

test("resumeAudio brings a suspended context to running, once", async () => {
  const audio = await loadAudio("resume");
  await audio.resumeAudio();
  const ctx = contexts.at(-1);
  assert.equal(ctx.state, "running");
  assert.equal(ctx.resumeCalls, 1);
  await audio.resumeAudio();
  assert.equal(ctx.resumeCalls, 1, "no duplicate resume once running");
});

test("setToneSink routes the tone context to the picker's device", async () => {
  const before = contexts.length;
  const audio = await loadAudio("sink-applied");
  audio.setToneSink("spk-1");
  assert.equal(
    contexts.length,
    before,
    "remembering a device must not create the context (apps pay for silence)",
  );
  audio.ringToneStart();
  const sinkCtx = contexts.at(-1);
  assert.deepEqual(
    sinkCtx.sinkCalls,
    ["spk-1"],
    "the remembered device applies the moment the context exists",
  );
  audio.setToneSink("");
  assert.deepEqual(
    sinkCtx.sinkCalls,
    ["spk-1", ""],
    "the browser default is a real pick, not a no-op",
  );
  audio.ringToneStop();
});

test("a browser without AudioContext.setSinkId keeps the room alarm", async () => {
  const saved = AudioContext.prototype.setSinkId;
  delete AudioContext.prototype.setSinkId;
  try {
    const audio = await loadAudio("sink-unsupported");
    audio.setToneSink("spk-1");
    assert.doesNotThrow(
      () => audio.ringToneStart(),
      "an unsupported sink must never break the ring",
    );
    audio.ringToneStop();
  } finally {
    AudioContext.prototype.setSinkId = saved;
  }
});

// --- the gesture unlock (2026-11-19 ring-silence + autoplay storm) ---------
// A cookie session restore boots the island without any click, so the
// first ring creates the context OUTSIDE a gesture: Chrome suspends it
// forever and prints one "not allowed to start" warning per blocked
// attempt — N warnings under a fork-storm. The unlock contract: arming
// at creation, no failed resume per ring, one interaction unlocks.

// Each fresh module instance arms its own listener pair on the SHARED
// window stub; the gesture tests reset the registry so every assertion
// counts exactly its own module's pair.
const resetWindowListeners = () => {
  globalThis.window.listeners = {};
};
const pointerBaseline = () => (globalThis.window.listeners.pointerdown ?? []).length;

test("a never-gestured ring does not resume; the first interaction unlocks", async () => {
  resetWindowListeners();
  const baseline = pointerBaseline();
  const audio = await loadAudio("gesture-unlock");
  audio.ringToneStart();
  const ctx = contexts.at(-1);
  assert.equal(ctx.state, "suspended");
  assert.equal(
    ctx.resumeCalls,
    0,
    "a ring carries no gesture: no doomed resume attempt per invite",
  );
  globalThis.window.dispatchWindow("pointerdown");
  await new Promise((resolve) => setImmediate(resolve));
  assert.equal(ctx.state, "running", "the first interaction unlocks the ring");
  assert.equal(ctx.resumeCalls, 1);
  assert.equal(pointerBaseline(), baseline, "the unlock disarms itself after succeeding");
  globalThis.window.dispatchWindow("keydown");
  assert.equal(ctx.resumeCalls, 1, "no duplicate resume from the keydown");
  audio.ringToneStop();
});

test("a refused resume stays armed; the next gesture retries", async () => {
  resetWindowListeners();
  const baseline = pointerBaseline();
  const audio = await loadAudio("gesture-retry");
  audio.ringToneStart();
  const ctx = contexts.at(-1);
  ctx.resume = () => Promise.reject(new Error("no user activation"));
  globalThis.window.dispatchWindow("pointerdown");
  await new Promise((resolve) => setImmediate(resolve));
  assert.equal(ctx.state, "suspended", "the refused resume changes nothing");
  assert.equal(pointerBaseline(), baseline + 1, "the unlock stays armed for the next interaction");
  ctx.resume = function () {
    this.resumeCalls = (this.resumeCalls ?? 0) + 1;
    this.state = "running";
    return Promise.resolve();
  };
  globalThis.window.dispatchWindow("keydown");
  await new Promise((resolve) => setImmediate(resolve));
  assert.equal(ctx.state, "running", "the second gesture unlocks");
  assert.equal(pointerBaseline(), baseline, "disarmed after success");
  audio.ringToneStop();
});

test("a running context never re-arms the unlock", async () => {
  resetWindowListeners();
  const audio = await loadAudio("gesture-running");
  await audio.resumeAudio(); // explicit gesture path creates + unlocks
  const ctx = contexts.at(-1);
  globalThis.window.dispatchWindow("pointerdown"); // disarm whatever creation armed
  await new Promise((resolve) => setImmediate(resolve));
  const baseline = pointerBaseline();
  audio.ringToneStart();
  assert.equal(pointerBaseline(), baseline, "a running context must not arm listeners");
  assert.equal(ctx.resumeCalls, 1, "no resume attempt on an already-running context");
  audio.ringToneStop();
});

// --- the tone envelope (audio-quality train, 2026-12-16) -------------------
// Web Audio de-clicks nothing: an oscillator switched on or off at a
// non-zero amplitude clicks. Every burst rises from and falls back to
// silence over a few milliseconds, and the oscillators stop only after
// the envelope has reached zero.

const envelope = (level, seconds) => [
  ["set", 0, 0],
  ["ramp", level, 0.015],
  ["set", level, Number((seconds - 0.015).toFixed(3))],
  ["ramp", 0, seconds],
];

test("the ringback ramps in and out around its two seconds", async () => {
  const audio = await loadAudio("envelope-ringback");
  await audio.resumeAudio();
  audio.ringbackStart();
  const ctx = contexts.at(-1);
  audio.ringbackStop();
  assert.deepEqual(
    ctx.oscillators.map((osc) => osc.frequency.value),
    [440, 480],
  );
  assert.deepEqual(
    ctx.gains.map((gain) => gain.events),
    [envelope(0.06, 2), envelope(0.06, 2)],
  );
  assert.deepEqual(
    ctx.oscillators.map((osc) => [osc.starts, osc.stops]),
    [
      [[0], [2.02]],
      [[0], [2.02]],
    ],
    "the oscillators outlive the envelope's last ramp",
  );
});

test("the ring burst ramps in and out around its 0.4 seconds", async () => {
  const audio = await loadAudio("envelope-ring");
  await audio.resumeAudio();
  audio.ringToneStart();
  const ctx = contexts.at(-1);
  audio.ringToneStop();
  assert.deepEqual(
    ctx.oscillators.map((osc) => osc.frequency.value),
    [480, 960],
  );
  assert.deepEqual(
    ctx.gains.map((gain) => gain.events),
    [envelope(0.05, 0.4), envelope(0.05, 0.4)],
  );
  assert.deepEqual(
    ctx.oscillators.map((osc) => osc.stops.map((at) => Number(at.toFixed(3)))),
    [[0.42], [0.42]],
  );
});

test("a gain node without automation still plays the burst at its level", async () => {
  const saved = AudioContext.prototype.createGain;
  AudioContext.prototype.createGain = function () {
    const plain = { gain: { value: 0 }, connect: node };
    this.gains.push(plain);
    return plain;
  };
  try {
    const audio = await loadAudio("no-automation");
    audio.ringToneStart();
    const ctx = contexts.at(-1);
    assert.deepEqual(
      ctx.gains.map((gain) => gain.gain.value),
      [0.05, 0.05],
      "the level is set directly when the param cannot be automated",
    );
    assert.doesNotThrow(() => audio.ringToneStop());
  } finally {
    AudioContext.prototype.createGain = saved;
  }
});

test("a suspended context queues ONE burst; a running clock keeps the cadence", async () => {
  resetWindowListeners();
  const savedInterval = globalThis.setInterval;
  const savedClear = globalThis.clearInterval;
  /** @type {Array<() => void>} */
  const ticks = [];
  globalThis.setInterval = /** @type {any} */ (
    (fn) => {
      ticks.push(/** @type {() => void} */ (fn));
      return 1;
    }
  );
  globalThis.clearInterval = /** @type {any} */ (() => {});
  try {
    const audio = await loadAudio("suspended-queue");
    audio.ringToneStart();
    const ctx = contexts.at(-1);
    assert.equal(ctx.state, "suspended");
    assert.equal(ctx.oscillators.length, 2, "the first burst is queued");
    const tick = /** @type {() => void} */ (ticks.at(-1));
    tick();
    tick();
    tick();
    assert.equal(
      ctx.oscillators.length,
      2,
      "ticks are dropped while the clock stands still: they would all land on the same instant",
    );
    ctx.state = "running";
    tick();
    assert.equal(ctx.oscillators.length, 4, "a running clock plays every burst");
    tick();
    assert.equal(ctx.oscillators.length, 6);
    audio.ringToneStop();
  } finally {
    globalThis.setInterval = savedInterval;
    globalThis.clearInterval = savedClear;
  }
});
