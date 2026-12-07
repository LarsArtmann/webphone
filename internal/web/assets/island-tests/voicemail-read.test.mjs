// The voicemail panel's play-marks-read lane under node:test: clicking
// play on an UNREAD row POSTs the server's /voicemail/read route through
// authedFetch exactly once and only after the Audio.play() promise
// resolves; a 204 dispatches wp:voicemail-changed (the shell's nav badge
// listens) and re-reads summary + messages, an already-read row posts
// nothing, a refused answer announces once and leaves the list alone,
// and a successful delete nudges the same event. Modeled on the
// neighbors (voicemail-transcribe.test.mjs, voicemail-noasr.test.mjs):
// same stubs, same click idioms, fresh process because config.js reads
// PBX_CONFIG at import time.
import test from "node:test";
import assert from "node:assert/strict";

import { installBrowserGlobals } from "./helpers.mjs";

const doc = installBrowserGlobals();
globalThis.window.PBX_CONFIG = { phoneApi: true };

// The one fixture row; tests flip `read` to pin the already-read arm and
// the summary count derives from it, so a re-fetch shows the same truth.
const message = {
  uuid: "u-1",
  cid_number: "1002",
  seconds: 12,
  created: Date.now() / 1000,
  read: false,
  audio_url: "/phone-api/voicemail/1000/audio/u-1",
};

let fetchCalls = [];
let readStatus = 204;
let readMethod = "";
const respond = (url, options = {}) => {
  fetchCalls.push(String(url));
  if (String(url).includes("/voicemail/read?")) {
    readMethod = options.method || "GET";
    return {
      ok: readStatus >= 200 && readStatus < 300,
      status: readStatus,
      headers: new Headers(),
    };
  }
  if (String(url).includes("/summary")) {
    return {
      ok: true,
      status: 200,
      headers: new Headers(),
      json: async () => ({ new: message.read ? 0 : 1 }),
    };
  }
  if (String(url).includes("/messages")) {
    return {
      ok: true,
      status: 200,
      headers: new Headers(),
      json: async () => ({ messages: [message] }),
    };
  }
  return { ok: false, status: 404, headers: new Headers() };
};
globalThis.fetch = respond;

// Audio.play() stays PENDING until a test calls releasePlay(): the gap
// between "clicked" and "actually started" is exactly what the spec pins.
let releasePlay = null;
globalThis.Audio = class {
  constructor(src) {
    this.src = src;
  }
  play() {
    return new Promise((resolve) => {
      releasePlay = resolve;
    });
  }
};

const changed = [];
doc.addEventListener("wp:voicemail-changed", () => changed.push(1));

// Credentials ride the SHARED no-query auth.js instance: panels.js
// resolves "./auth.js" unqualified, and a ?query import would mint a
// second instance whose credentials panels never sees.
const i18n = await import("../island/app/i18n.js");
const { setCredentials } = await import("../island/app/auth.js");
setCredentials("1000", "pw");

const panels = await import("../island/app/panels.js?test=vm-read");
const flush = () => new Promise((resolve) => setTimeout(resolve, 20));
const toasts = () =>
  [...doc.getElementById("toasts").children].map((el) => el.textContent);
const row = () => doc.getElementById("vm-list").children[0];
// Asr off: the row is caller, len, when, play, del (buttons at 3 and 4).
const playButton = () => row().children[3];
const deleteButton = () => row().children[4];

test("an unread row posts the read route once playback starts", async () => {
  message.read = false;
  readStatus = 204;
  await panels.refreshVoicemail();
  assert.equal(row().className, "unread", "the fixture row renders unread");
  assert.ok(
    playButton().listeners.click,
    "the row carries a wired play button",
  );

  fetchCalls = [];
  playButton().listeners.click[0]();
  await flush();
  assert.equal(
    fetchCalls.filter((u) => u.includes("/voicemail/read?")).length,
    0,
    "nothing posts while Audio.play() is still pending",
  );

  releasePlay();
  await flush();
  const reads = fetchCalls.filter((u) => u.includes("/voicemail/read?"));
  assert.equal(reads.length, 1, "the mark-read POST fires exactly once");
  assert.equal(
    reads[0],
    "/voicemail/read?uuid=u-1&read=1",
    "the server route carries the uuid and the read flag",
  );
  assert.equal(readMethod, "POST", "the mark-read rides the POST verb");
});

test("a 204 answer dispatches the nudge and re-reads the list", async () => {
  message.read = false;
  readStatus = 204;
  await panels.refreshVoicemail();
  changed.length = 0;
  fetchCalls = [];

  playButton().listeners.click[0]();
  releasePlay();
  await flush();

  assert.equal(
    changed.length,
    1,
    "wp:voicemail-changed dispatches on document",
  );
  const afterRead = fetchCalls.slice(
    fetchCalls.findIndex((u) => u.includes("/voicemail/read?")) + 1,
  );
  assert.ok(
    afterRead.some((u) => u.includes("/summary")) &&
      afterRead.some((u) => u.includes("/messages")),
    "summary and messages are fetched again after the 204",
  );
});

test("play on an already-read row posts nothing", async () => {
  message.read = true;
  readStatus = 204;
  await panels.refreshVoicemail();
  assert.equal(
    row().className,
    "",
    "the read row renders without the unread class",
  );
  changed.length = 0;
  fetchCalls = [];

  playButton().listeners.click[0]();
  releasePlay();
  await flush();

  assert.equal(
    fetchCalls.filter((u) => u.includes("/voicemail/read?")).length,
    0,
    "no mark-read POST for a row the PBX already counts read",
  );
  assert.equal(changed.length, 0, "no nudge without a write");
});

test("a refused answer announces once and changes nothing", async () => {
  message.read = false;
  readStatus = 502;
  await panels.refreshVoicemail();
  changed.length = 0;
  fetchCalls = [];
  const rowBefore = row();

  playButton().listeners.click[0]();
  releasePlay();
  await flush();

  const readAt = fetchCalls.findIndex((u) => u.includes("/voicemail/read?"));
  assert.ok(readAt >= 0, "the mark-read POST was attempted");
  assert.equal(
    fetchCalls.slice(readAt + 1).length,
    0,
    "the list does not re-fetch behind a refused write",
  );
  assert.equal(row(), rowBefore, "no row re-render behind a refused write");
  assert.equal(rowBefore.className, "unread", "the row stays unread");
  assert.equal(changed.length, 0, "no nudge for a refused answer");
  const refusals = toasts().filter((t) =>
    t.includes("could not mark message as read: 502"),
  );
  assert.equal(
    refusals.length,
    1,
    `expected the refusal toast once, got ${JSON.stringify(toasts())}`,
  );
});

test("a successful delete dispatches the same changed event", async () => {
  message.read = false;
  readStatus = 204;
  await panels.refreshVoicemail();
  changed.length = 0;
  fetchCalls = [];
  assert.ok(
    deleteButton().listeners.click,
    "the row carries a wired delete button",
  );

  deleteButton().listeners.click[0]();
  await flush();

  assert.ok(
    fetchCalls.includes("/phone-api/voicemail/1000/messages/u-1"),
    "the delete rode the proxied message route",
  );
  assert.equal(
    changed.length,
    1,
    "wp:voicemail-changed dispatches after the delete",
  );
  const afterDelete = fetchCalls.slice(
    fetchCalls.indexOf("/phone-api/voicemail/1000/messages/u-1") + 1,
  );
  assert.ok(
    afterDelete.some((u) => u.includes("/messages")),
    "the list is read again after the delete",
  );
});

test("the refusal toast speaks German when the ui is German", async () => {
  i18n.setLang("de");
  try {
    message.read = false;
    readStatus = 502;
    await panels.refreshVoicemail();
    playButton().listeners.click[0]();
    releasePlay();
    await flush();
    assert.ok(
      toasts().some((t) =>
        t.includes("Nachricht konnte nicht als gelesen markiert werden: 502"),
      ),
      `expected the German refusal toast, got ${JSON.stringify(toasts())}`,
    );
  } finally {
    i18n.setLang("en");
  }
});
