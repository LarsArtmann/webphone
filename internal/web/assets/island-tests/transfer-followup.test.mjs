// The transfer follow-up (the transfer-fail-ux second half). A 2xx
// NOTIFY says the network TOOK a blind transfer, never that the leg it
// created survived: a screened gateway can still refuse it seconds
// later. The island never holds that leg, but the server's CDR history
// does. After a grace the watch re-reads it through the ONE history
// fetch and reports the newest row to the transfer target: a non-normal
// hangup cause becomes a warn toast with the translated explanation and
// the raw token; a normal end ends the watch silently; no row after the
// last poll ends it just as quietly; the island's teardown takes it
// along. No card stays on "transferring" past the first poll, and a
// refused transfer returns the card to the live call at once. The
// attended refusal names the next step with the button's real label.
// Driven through the real transfer row (Blind / Attended clicks) under
// mock timers, the way calls-reason.test.mjs drives the setup deadlines.
import test from "node:test";
import assert from "node:assert/strict";

import { installBrowserGlobals } from "./helpers.mjs";

installBrowserGlobals();
globalThis.window.PBX_CONFIG = { phoneApi: true, sipDomain: "sip.test" };

// The number every blind transfer below dials: the leg the REFER creates
// is the row to this destination.
const TARGET = "+491731559729";

// refer() records its options: a test plays the network's NOTIFYs into
// onNotify, the only way the island learns a transfer's verdict.
class Inviter {
  constructor() {
    this.id = "call-t1";
    this.state = globalThis.SIP.SessionState.Establishing;
    this.stateChange = {
      listeners: [],
      addListener(fn) {
        this.listeners.push(fn);
      },
    };
  }
  invite() {
    return Promise.resolve();
  }
  cancel() {
    this.cancelled = true;
  }
  refer(target, options) {
    this.referTarget = target;
    this.referOptions = options;
    return Promise.resolve();
  }
}
globalThis.SIP = {
  SessionState: {
    Establishing: "Establishing",
    Established: "Established",
    Terminating: "Terminating",
    Terminated: "Terminated",
  },
  Inviter,
  UserAgent: { makeURI: (raw) => ({ toString: () => raw }) },
};

const node = () => ({
  connect() {
    return node();
  },
  start() {},
  stop() {},
});
globalThis.AudioContext = class {
  constructor() {
    this.currentTime = 0;
    this.destination = {};
  }
  createOscillator() {
    return { frequency: {}, connect: node, start() {}, stop() {} };
  }
  createGain() {
    return { gain: {}, connect: node };
  }
  createMediaStreamDestination() {
    return { stream: { id: "mixed", getTracks: () => [] } };
  }
  createMediaStreamSource() {
    return { connect() {} };
  }
  close() {
    return Promise.resolve();
  }
};
globalThis.window.AudioContext = globalThis.AudioContext;
globalThis.MediaStream = class {
  constructor() {}
  addTrack() {}
};

// `t` is node:test's context under mock timers, so the island's own t()
// rides another name here.
const { placeCall, teardownAll, toggleTransferRow } = await import(
  "../island/app/calls.js"
);
const { sessions, state } = await import("../island/app/state.js");
const { setCredentials } = await import("../island/app/auth.js");
const { I18N, t: translate } = await import("../island/app/i18n.js");
const { els } = await import("../island/app/ui.js");

els.remoteAudio.play = () => Promise.resolve();
// The history fetch needs a session (auth.js mints the header from it).
setCredentials("1001", "pw");

const flush = async (rounds = 12) => {
  while (rounds--) await new Promise((resolve) => setImmediate(resolve));
};

// Every toast the island appends, in order. The stub host keeps toasts
// from earlier tests (their expiry died with their mock clocks) and a
// tick expires newer ones, so "the newest toast" proves nothing across
// a tick; what a step announced is what was appended since a mark.
const appended = [];
const appendToHost = els.toasts.append.bind(els.toasts);
els.toasts.append = (...toasts) => {
  appended.push(...toasts);
  return appendToHost(...toasts);
};
const announcedSince = (mark) => appended.slice(mark);

// What the next /phone-api/history answers. Only history fetches are
// counted: the poll count is the observable for "no timer left".
let historyRows = [];
const historyFetches = [];
globalThis.fetch = async (url) => ({
  ok: true,
  status: 200,
  headers: new Headers(),
  json: async () => {
    if (!String(url).includes("/history?")) return { messages: [] };
    historyFetches.push(String(url));
    return { entries: historyRows };
  },
});

// The CDR's start stamp: "YYYY-MM-DD HH:MM:SS" in the browser's zone,
// the shape mod_cdr_csv writes.
function stamp(ms) {
  const date = new Date(ms);
  const pad = (part) => String(part).padStart(2, "0");
  const day = `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
  return `${day} ${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`;
}

// One row of the transferred leg, with FreeSWITCH's wire field names.
function legRow(cause, overrides = {}) {
  return {
    context: "default",
    caller_id_number: "+4930111222333",
    destination_number: TARGET,
    start: stamp(Date.now()),
    billsec: 0,
    hangup_cause: cause,
    ...overrides,
  };
}

const stateText = (entry) =>
  entry.dom.querySelector(".call-state-text").textContent;

// One established outbound call: the call the operator transfers.
async function establishedCall() {
  state.userAgent = {};
  await placeCall("1002");
  const entry = sessions.get("call-t1");
  assert.ok(entry, "the call is live");
  entry.session.state = globalThis.SIP.SessionState.Established;
  entry.session.stateChange.listeners.forEach((fn) => fn("Established"));
  await flush();
  return entry;
}

// The established call, blind-transferred to TARGET through the real
// transfer row (the Blind button's own click handler).
async function blindTransferredCall() {
  const entry = await establishedCall();
  const row = toggleTransferRow(entry.dom, "call-t1");
  row.querySelector(".transfer-dest").value = TARGET;
  row.children
    .find((el) => el.textContent === translate("transferBlind"))
    .click();
  await flush();
  assert.ok(entry.session.referOptions, "the REFER went out");
  assert.equal(entry.transferring, true, "the card is transferring");
  return entry;
}

// The network's NOTIFY for the REFER, as sip.js hands it to onNotify:
// the sipfrag body carries the transfer's verdict line.
function notify(entry, verdict) {
  entry.session.referOptions.onNotify({
    request: { body: verdict },
    accept: () => Promise.resolve(),
  });
}

// The far end releases the transferor's leg, as a completed transfer
// does right after its NOTIFY: the normal end path.
async function farEndReleases(entry) {
  entry.session.state = globalThis.SIP.SessionState.Terminated;
  entry.session.stateChange.listeners.forEach((fn) => fn("Terminated"));
  await flush();
}

const liveCallLine = new RegExp(`^${translate("inCall")} · `);

test("a 2xx NOTIFY followed by a CALL_REJECTED row warns with the explanation and the token", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout", "Date"], now: Date.now() });
  const entry = await blindTransferredCall();
  notify(entry, "SIP/2.0 200 OK");
  await farEndReleases(entry);
  assert.equal(
    sessions.has("call-t1"),
    false,
    "the transferor's own leg is gone by the poll",
  );
  assert.match(stateText(entry), /^Ended/, "the card settled as an ordinary ended call");
  // An older call to the same number is not the leg: only the newest row
  // that started with the transfer is.
  historyRows = [
    legRow("NO_ANSWER", { start: stamp(Date.now() - 3_600_000) }),
    legRow("CALL_REJECTED"),
  ];
  historyFetches.length = 0;
  const mark = appended.length;
  t.mock.timers.tick(8_000);
  await flush();
  assert.deepEqual(
    historyFetches,
    ["/phone-api/history?limit=20"],
    "the poll rides the one history fetch",
  );
  const [toast, ...more] = announcedSince(mark);
  assert.equal(more.length, 0, "exactly one toast for the verdict");
  assert.match(toast.className, /toast-warn/, "the follow-up is a warning");
  assert.equal(
    toast.textContent,
    `The transferred call to ${TARGET} ended early: ${I18N.en.historyCauseCallRejected} (CALL_REJECTED)`,
  );
  historyFetches.length = 0;
  t.mock.timers.tick(300_000);
  await flush();
  assert.deepEqual(historyFetches, [], "the verdict ended the watch: no poll survives it");
});

test("a cause the island cannot explain is said once, as its token", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout", "Date"], now: Date.now() });
  const entry = await blindTransferredCall();
  notify(entry, "SIP/2.0 200 OK");
  await farEndReleases(entry);
  historyRows = [legRow("LOSE_RACE")];
  const mark = appended.length;
  t.mock.timers.tick(8_000);
  await flush();
  const [toast] = announcedSince(mark);
  assert.equal(
    toast.textContent,
    `The transferred call to ${TARGET} ended early: LOSE_RACE`,
  );
});

test("a normal end of the transferred leg ends the watch silently and clears the transferring card", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout", "Date"], now: Date.now() });
  const entry = await blindTransferredCall();
  notify(entry, "SIP/2.0 200 OK");
  // The far end has not released the transferor's leg yet (no BYE): the
  // live card is still the one reading "transferring".
  assert.equal(stateText(entry), translate("transferring"));
  const mark = appended.length;
  historyRows = [legRow("NORMAL_CLEARING")];
  t.mock.timers.tick(8_000);
  await flush();
  assert.equal(entry.transferring, false, "the first poll clears the transferring state");
  assert.notEqual(stateText(entry), translate("transferring"));
  assert.match(stateText(entry), liveCallLine, "a lingering leg is the live call again");
  historyFetches.length = 0;
  t.mock.timers.tick(300_000);
  await flush();
  assert.deepEqual(historyFetches, [], "the normal end ended the watch");
  assert.deepEqual(announcedSince(mark), [], "a normal end announces nothing");
  await farEndReleases(entry);
});

test("no row after both polls ends the watch quietly: no timer, no toast", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout", "Date"], now: Date.now() });
  const entry = await blindTransferredCall();
  notify(entry, "SIP/2.0 200 OK");
  await farEndReleases(entry);
  // The transferor's own row is in the history; the transferred leg's
  // is not (the PBX has not written it yet).
  historyRows = [legRow("NORMAL_CLEARING", { destination_number: "1002" })];
  historyFetches.length = 0;
  const mark = appended.length;
  t.mock.timers.tick(8_000);
  await flush();
  assert.equal(historyFetches.length, 1, "the first poll, after the grace");
  t.mock.timers.tick(21_999);
  await flush();
  assert.equal(historyFetches.length, 1, "the second poll waits for its full 30 s");
  t.mock.timers.tick(1);
  await flush();
  assert.equal(historyFetches.length, 2, "the second poll");
  t.mock.timers.tick(600_000);
  await flush();
  assert.equal(historyFetches.length, 2, "no timer survives the last poll");
  assert.deepEqual(announcedSince(mark), [], "nothing to announce");
});

test("the island's teardown takes a pending watch along: no poll afterwards", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout", "Date"], now: Date.now() });
  const entry = await blindTransferredCall();
  notify(entry, "SIP/2.0 200 OK");
  await farEndReleases(entry);
  historyRows = [legRow("CALL_REJECTED")];
  historyFetches.length = 0;
  teardownAll();
  t.mock.timers.tick(600_000);
  await flush();
  assert.deepEqual(
    historyFetches,
    [],
    "sign-out ended the watch: no timer leaks across calls",
  );
});

test("a refused transfer NOTIFY returns the card to the live call and starts no watch", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout", "Date"], now: Date.now() });
  const entry = await blindTransferredCall();
  const mark = appended.length;
  notify(entry, "SIP/2.0 503 Service Unavailable");
  await flush();
  assert.equal(entry.transferring, false, "the refusal ends the transferring state");
  assert.match(stateText(entry), liveCallLine, "the network bridged the far end back");
  const [toast] = announcedSince(mark);
  assert.match(toast.className, /toast-error/);
  historyFetches.length = 0;
  t.mock.timers.tick(600_000);
  await flush();
  assert.deepEqual(historyFetches, [], "no leg was created: nothing is watched");
  await farEndReleases(entry);
});

test("the attended refusal without a consult leg names the next step with the button's label", async () => {
  const entry = await establishedCall();
  const row = toggleTransferRow(entry.dom, "call-t1");
  const mark = appended.length;
  row.children
    .find((el) => el.textContent === translate("transferAttended"))
    .click();
  await flush();
  const [toast, ...more] = announcedSince(mark);
  assert.equal(more.length, 0, "the refusal is the one announcement");
  assert.match(toast.className, /toast-warn/);
  assert.equal(toast.textContent, I18N.en.transferNoPartner(I18N.en.transferAttended));
  assert.match(toast.textContent, /^No second call yet\. Dial the person/);
  assert.ok(
    toast.textContent.includes(`“${translate("transferAttended")}”`),
    `names the Attended button by its real label, got ${toast.textContent}`,
  );
  assert.equal(
    entry.session.referOptions,
    undefined,
    "nothing went out: there is nothing to merge",
  );
  await farEndReleases(entry);
});

test("both new sentences follow the UI language", () => {
  const german = I18N.de.transferNoPartner(I18N.de.transferAttended);
  assert.match(german, /^Noch kein zweiter Anruf\. /);
  assert.ok(
    german.includes("„Rückfrage“"),
    `the German sentence names its button: ${german}`,
  );
  assert.equal(german.includes("Attended"), false, "never the English button name");
  for (const lang of ["en", "de"]) {
    const sentence = I18N[lang].transferFollowup("+491700123456", "Weil (TOKEN)");
    assert.ok(sentence.includes("+491700123456"), `${lang}: names the target`);
    assert.ok(
      sentence.includes("Weil (TOKEN)"),
      `${lang}: carries the explanation and the token`,
    );
  }
  assert.notEqual(
    I18N.en.transferFollowup("x", "y"),
    I18N.de.transferFollowup("x", "y"),
    "German is not the English copy",
  );
});
