// The voicemail panel's length rendering under node:test: the island's
// vmDuration (panels.js) must read like the server-rendered tab's helper
// of the same name, or the two lists would disagree about one number.
// Under a minute stays seconds-shaped, a minute or more reads m:ss with
// a zero-padded tail, and a zero-length message stays "0s". Modeled on
// voicemail-noasr.test.mjs (same stubs, same render path), with the
// mutable-fixture re-render idiom of voicemail-read.test.mjs. Own file
// because config.js reads window.PBX_CONFIG at import time.
import test from "node:test";
import assert from "node:assert/strict";

import { installBrowserGlobals } from "./helpers.mjs";

const doc = installBrowserGlobals();
globalThis.window.PBX_CONFIG = { phoneApi: true };

// The mutable fixture: tests re-render after swapping the rows.
const message = (uuid, seconds) => ({
  uuid,
  cid_number: "1002",
  seconds,
  created: Date.now() / 1000,
  read: true,
  audio_url: `/phone-api/voicemail/1000/audio/${uuid}`,
});
let rows = [message("u-1", 12), message("u-2", 95)];

globalThis.fetch = async (url) => {
  if (String(url).includes("/summary")) {
    return {
      ok: true,
      status: 200,
      headers: new Headers(),
      json: async () => ({ new: rows.length }),
    };
  }
  return {
    ok: true,
    status: 200,
    headers: new Headers(),
    json: async () => ({ messages: rows }),
  };
};

// Credentials ride the SHARED no-query auth.js instance: panels.js
// resolves "./auth.js" unqualified, and a ?query import would mint a
// second instance whose credentials panels never sees.
const { setCredentials } = await import("../island/app/auth.js");
setCredentials("1000", "pw");

const panels = await import("../island/app/panels.js?test=vm-duration");

test("row lengths read seconds under a minute and m:ss above", async () => {
  await panels.refreshVoicemail();
  const list = doc.getElementById("vm-list");
  assert.equal(list.children.length, 2, "both fixture messages render");
  const lenOf = (row) => row.children.find((c) => c.className === "len");
  assert.ok(lenOf(list.children[0]), "each row carries the len span");
  assert.equal(
    lenOf(list.children[0]).textContent,
    "12s",
    "a 12 second message stays seconds-shaped",
  );
  assert.equal(
    lenOf(list.children[1]).textContent,
    "1:35",
    "a 95 second message reads m:ss with a padded tail",
  );

  rows = [message("u-3", 0)];
  await panels.refreshVoicemail();
  const zero = doc.getElementById("vm-list").children[0];
  assert.equal(
    zero.children.find((c) => c.className === "len").textContent,
    "0s",
    "a zero-length message stays seconds-shaped",
  );
});
