// selftest.js under node:test — the pre-call device check (M25 A10):
// the happy path proves the mic and releases it, the failure path names
// the error, and a browser without mediaDevices degrades honestly.
import test from "node:test";
import assert from "node:assert/strict";

import { installBrowserGlobals } from "./helpers.mjs";

const doc = installBrowserGlobals();
const { runDeviceCheck, initDeviceCheck } = await import("../island/app/selftest.js");

const logTexts = () => doc.getElementById("log").children.map((li) => li.textContent);

const stubMedia = ({ gum, devices, settings } = {}) => {
  const stopped = [];
  /** @type {MediaStreamConstraints[]} */
  const asked = [];
  const tracks = [
    {
      label: "USB Mic",
      stop: () => stopped.push("USB Mic"),
      ...(settings ? { getSettings: () => settings } : {}),
    },
  ];
  const stream = { getTracks: () => tracks };
  Object.defineProperty(globalThis, "navigator", {
    value: {
      language: "en-US",
      mediaDevices: {
        getUserMedia: (constraints) => {
          asked.push(constraints);
          return gum ? Promise.reject(gum) : Promise.resolve(stream);
        },
        enumerateDevices: () =>
          Promise.resolve(
            devices || [
              { kind: "audiooutput", deviceId: "a" },
              { kind: "audioinput", deviceId: "b" },
              { kind: "audiooutput", deviceId: "c" },
            ],
          ),
      },
    },
    configurable: true,
  });
  return { stopped, asked };
};

// What Chrome 159 reports for `audio: true` on Linux: the processing
// flags are on by default, voice isolation is advertised but inert here.
const CHROME_SETTINGS = {
  autoGainControl: true,
  channelCount: 1,
  echoCancellation: true,
  noiseSuppression: true,
  sampleRate: 48000,
  sampleSize: 16,
  voiceIsolation: false,
};

test("the device check proves the mic, releases it, and counts speakers", async () => {
  doc.getElementById("log").replaceChildren();
  localStorage.store.delete("wp-mic");
  const { stopped, asked } = stubMedia();
  await runDeviceCheck();
  const texts = logTexts().join("\n");
  assert.match(texts, /device check: microphone OK \(USB Mic\)/);
  assert.match(texts, /device check: 2 audio output\(s\) visible/);
  assert.deepEqual(stopped, ["USB Mic"], "the borrowed stream is released");
  // The same ask a call makes: with no pick stored, the browser default.
  assert.deepEqual(asked, [{ video: false, audio: true }]);
});

test("the check opens the PICKED microphone, exactly as a call would", async () => {
  doc.getElementById("log").replaceChildren();
  localStorage.setItem("wp-mic", "dev-9");
  try {
    const { asked } = stubMedia();
    await runDeviceCheck();
    assert.deepEqual(asked, [
      { video: false, audio: { deviceId: { exact: "dev-9" } } },
    ]);
  } finally {
    localStorage.store.delete("wp-mic");
  }
});

test("a stale pick fails in the check and says where to fix it", async () => {
  doc.getElementById("log").replaceChildren();
  localStorage.setItem("wp-mic", "dev-unplugged");
  try {
    stubMedia({ gum: Object.assign(new Error("unplug"), { name: "OverconstrainedError" }) });
    await runDeviceCheck();
    assert.match(
      logTexts().join("\n"),
      /microphone FAILED — OverconstrainedError — the picked microphone is gone; pick it again/,
    );
  } finally {
    localStorage.store.delete("wp-mic");
  }
});

test("the check reports what the browser applied to the track", async () => {
  doc.getElementById("log").replaceChildren();
  stubMedia({ settings: CHROME_SETTINGS });
  await runDeviceCheck();
  assert.match(
    logTexts().join("\n"),
    /microphone OK \(USB Mic\) — 48 kHz, mono, echoCancellation=on, noiseSuppression=on, autoGainControl=on, voiceIsolation=off/,
  );
});

test("a track that reports no settings still passes, without a dangling dash", async () => {
  doc.getElementById("log").replaceChildren();
  stubMedia({ settings: undefined });
  await runDeviceCheck();
  assert.match(
    logTexts().find((text) => /microphone OK/.test(text)),
    /device check: microphone OK \(USB Mic\)$/,
  );
});

test("a build without a processing flag leaves it off the line", async () => {
  doc.getElementById("log").replaceChildren();
  const { voiceIsolation, ...safariLike } = CHROME_SETTINGS;
  stubMedia({ settings: { ...safariLike, autoGainControl: undefined } });
  await runDeviceCheck();
  assert.match(
    logTexts().find((text) => /microphone OK/.test(text)),
    /microphone OK \(USB Mic\) — 48 kHz, mono, echoCancellation=on, noiseSuppression=on$/,
  );
});

test("a refused microphone names the error and stops there", async () => {
  doc.getElementById("log").replaceChildren();
  stubMedia({ gum: Object.assign(new Error("denied"), { name: "NotAllowedError" }) });
  await runDeviceCheck();
  const texts = logTexts().join("\n");
  assert.match(texts, /microphone FAILED — NotAllowedError/);
  assert.doesNotMatch(texts, /audio output/);
});

test("a browser without mediaDevices degrades honestly", async () => {
  doc.getElementById("log").replaceChildren();
  Object.defineProperty(globalThis, "navigator", {
    value: { language: "en-US" },
    configurable: true,
  });
  await runDeviceCheck();
  assert.match(logTexts().join("\n"), /media devices unavailable/);
});

test("the button runs the check disabled-while-pending", async () => {
  doc.getElementById("log").replaceChildren();
  stubMedia();
  const button = doc.getElementById("wp-devtest-btn");
  initDeviceCheck();
  button.disabled = false;
  assert.ok(button.listeners.click, "the click handler is wired");
  button.listeners.click.forEach((fn) => fn());
  assert.equal(button.disabled, true, "pending disables the button");
  await new Promise((resolve) => setTimeout(resolve, 0));
  assert.equal(button.disabled, false, "settled re-enables the button");
  assert.match(logTexts().join("\n"), /microphone OK/);
});
