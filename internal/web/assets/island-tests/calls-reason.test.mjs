// The ended card's outcome mapping (C1, rebuilt 2026-12-28 around what
// the call MEANS to the user): every trunk verdict gets its own honest
// state line and reason — a call that rang and was never picked up is
// "No answer · rang m:ss" whether the island's own ring cap, the
// network's ring timeout (480 after it rang) or the carrier's Q.850
// cause ended it; the Q.850 cause under a 403 wrapper names the network
// rejection; a hang-up while it rings is the user's own; unknown codes
// still name themselves. The setup deadlines are pinned here too: a
// RINGING call survives the no-progress deadline. Driven through the
// real placeCall path (onProgress/onReject → Terminated → settled
// card), never by poking private helpers. Beside the sentence the card
// carries the wire's raw verdict (SIP code + reason phrase, Q.850 cause)
// and nothing for a verdict the island made up itself.
import test from "node:test";
import assert from "node:assert/strict";

import { installBrowserGlobals } from "./helpers.mjs";

installBrowserGlobals();
// The phone API is on: a failed call's reason line is upgraded from the
// switch's own record, which only a phone-API session can read (auth.js).
globalThis.window.PBX_CONFIG = {
  agent: true,
  sipDomain: "sip.test",
  phoneApi: true,
};

globalThis.SIP = {
  SessionState: {
    Establishing: "Establishing",
    Established: "Established",
    Terminating: "Terminating",
    Terminated: "Terminated",
  },
  Inviter: class {
    constructor() {
      this.id = "call-s1";
      this.cancelled = false;
      this.state = globalThis.SIP.SessionState.Establishing;
      this.stateChange = {
        listeners: [],
        addListener(fn) {
          this.listeners.push(fn);
        },
      };
    }
    invite(options) {
      this.inviteOptions = options;
      return Promise.resolve();
    }
    cancel() {
      this.cancelled = true;
    }
  },
};
globalThis.SIP.UserAgent = { makeURI: (raw) => ({ toString: () => raw }) };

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

const stubFetch = async () => ({ ok: true, status: 204 });
let fetchImpl = stubFetch;
globalThis.fetch = async (url, options = {}) => fetchImpl(url, options);

const { bindSession, hangup, placeCall, renderCalls } = await import("../island/app/calls.js");
const { sessions, state } = await import("../island/app/state.js");
const { clearCredentials, setCredentials } = await import("../island/app/auth.js");
// i18n.js without a query string: the spec switches the language on the
// SAME instance the ended card reads its sentences from.
const { I18N, setLang } = await import("../island/app/i18n.js");
const { els } = await import("../island/app/ui.js");
const { readHistory } = await import("../island/app/panels.js");

els.remoteAudio.play = () => Promise.resolve();

const flush = async (rounds = 12) => {
  while (rounds--) await new Promise((resolve) => setImmediate(resolve));
};

// One outbound call, live and waiting for an answer. `rangSeconds` > 0
// makes it a RINGING call whose first ring was that long ago (the
// far end's 180 arrived: the onProgress delegate).
async function waitingCall(rangSeconds = 0) {
  state.userAgent = {};
  await placeCall("+4930123456");
  const entry = sessions.get("call-s1");
  assert.ok(entry, "the call is live");
  if (rangSeconds > 0) {
    entry.session.inviteOptions.requestDelegate.onProgress();
    entry.dialedAt = Date.now() - rangSeconds * 1000;
    renderCalls();
  }
  return entry;
}

// The library's order: the verdict delegate, THEN the Terminated state
// change that settles the card (and one microtask later the reason).
async function settle(entry, res) {
  const inviter = entry.session;
  if (res) inviter.inviteOptions.requestDelegate.onReject(res);
  inviter.state = globalThis.SIP.SessionState.Terminated;
  inviter.stateChange.listeners.forEach((fn) => fn("Terminated"));
  await flush();
}

// One outbound call rejected with the given shape: the settled card's
// reason line carries the mapping's verdict.
async function rejectedCall(res) {
  const entry = await waitingCall();
  await settle(entry, res);
  return entry;
}

const stateText = (entry) => entry.dom.querySelector(".call-state-text")?.textContent ?? "";
const reasonText = (entry) => entry.dom.querySelector(".call-reason-text")?.textContent ?? "";
// The raw verdict beside the sentence; null when the card shows none.
const rawText = (entry) => entry.dom.querySelector(".call-reason-raw")?.textContent ?? null;
const lastToast = () => els.toasts.children.at(-1);

// What /phone-api/history answers while a test has a phone-API session.
const historyAnswer = (rows) => ({
  ok: true,
  status: 200,
  headers: new Headers(),
  json: async () => ({ entries: rows }),
});

// Runs `run` with a phone-API session (the history answers `rows`, every
// other route keeps the stub above); `gate` holds the answer until opened.
async function withHistory(rows, run, gate = null) {
  setCredentials("1000", "pw");
  fetchImpl = async (url, options) => {
    if (!String(url).includes("/phone-api/history?")) return stubFetch();
    if (gate) await gate.promise;
    return historyAnswer(rows);
  };
  try {
    await run();
    await flush();
  } finally {
    fetchImpl = stubFetch;
    clearCredentials();
  }
}

// A promise the test resolves when a held history fetch may answer.
function deferred() {
  let open = () => {};
  const promise = new Promise((resolve) => {
    open = resolve;
  });
  return { promise, open };
}

// The CDR's start stamp: "YYYY-MM-DD HH:MM:SS" in the browser's zone,
// the shape mod_cdr_csv writes.
function stamp(ms) {
  const pad = (part) => String(part).padStart(2, "0");
  const date = new Date(ms);
  const [year, month, day, hour, minute, second] = [
    date.getFullYear(),
    pad(date.getMonth() + 1),
    pad(date.getDate()),
    pad(date.getHours()),
    pad(date.getMinutes()),
    pad(date.getSeconds()),
  ];
  return `${year}-${month}-${day} ${hour}:${minute}:${second}`;
}

// One CDR row of the call that just ended, with FreeSWITCH's field names.
// `cause === undefined` leaves hangup_cause off the wire shape entirely.
function cdrRow(entry, cause, overrides = {}) {
  return {
    context: "default",
    caller_id_number: "1000",
    destination_number: entry.target,
    start: stamp(entry.dialedAt),
    billsec: 0,
    ...(cause === undefined ? {} : { hangup_cause: cause }),
    ...overrides,
  };
}

test("a 403 that carries Q.850;cause=21 names the network rejection", async () => {
  const entry = await rejectedCall({
    statusCode: 403,
    message: {
      getHeader: (name) => (name === "Reason" ? 'Q.850;cause=21;text="Call rejected"' : undefined),
    },
  });
  assert.match(
    reasonText(entry),
    /Call rejected by the phone network/,
    "the carrier verdict outranks the 403 wrapper",
  );
  assert.equal(stateText(entry), "Call failed");
  assert.match(lastToast().className, /toast-warn/, "a failure announces as a warning");
});

test("Q.850 cause 17 reads as busy", async () => {
  const entry = await rejectedCall({
    statusCode: 403,
    message: { getHeader: (name) => (name === "Reason" ? "Q.850;cause=17" : undefined) },
  });
  assert.match(reasonText(entry), /Busy/);
  assert.equal(stateText(entry), "Busy", "a busy line is named, not filed as a failure");
  assert.match(lastToast().className, /toast-info/, "news, not a fault");
});

test("a 486 says Busy and a 603 says Declined, both as outcomes", async () => {
  const busy = await rejectedCall({ statusCode: 486, reasonPhrase: "Busy Here" });
  assert.equal(stateText(busy), "Busy");
  assert.match(reasonText(busy), /line is in use/);
  assert.match(lastToast().className, /toast-info/);

  const declined = await rejectedCall({ statusCode: 603, reasonPhrase: "Decline" });
  assert.equal(stateText(declined), "Declined");
  assert.match(reasonText(declined), /declined on the other side/);
  assert.match(lastToast().className, /toast-info/);
  assert.match(declined.dom.querySelector(".wp-call-redial").textContent, /Call again/);
});

test("a plain 403 without a Reason header stays a network block", async () => {
  const entry = await rejectedCall({
    statusCode: 403,
    message: { getHeader: () => undefined },
  });
  assert.match(reasonText(entry), /phone network blocked it/);
});

test("488 names the audio format the other side needs", async () => {
  const entry = await rejectedCall({ statusCode: 488 });
  assert.match(reasonText(entry), /audio format/);
});

test("401 names the refused sign-in", async () => {
  const entry = await rejectedCall({ statusCode: 401 });
  assert.match(reasonText(entry), /sign-in/);
});

test("an unknown code still names itself", async () => {
  const entry = await rejectedCall({ statusCode: 499 });
  assert.match(reasonText(entry), /network code 499/);
});

test("the island's own no-progress deadline records 408, cancels, and says so", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout", "Date"], now: Date.now() });
  const entry = await waitingCall();
  const inviter = entry.session;
  assert.equal(entry.rejectCause, undefined, "no verdict yet");
  t.mock.timers.tick(32000);
  assert.equal(entry.rejectCause, 408, "the deadline recorded its verdict");
  assert.equal(inviter.cancelled, true, "the hanging INVITE was cancelled");
  await settle(entry);
  assert.equal(stateText(entry), "No answer", "it never rang, so there is no ring time");
  assert.match(reasonText(entry), /the phone network did not respond/);
  assert.match(lastToast().className, /toast-warn/, "an unresponsive network is a warning");
  assert.equal(sessions.has("call-s1"), false, "the session table is clean");
  assert.equal(readHistory()[0]?.dur, 0, "a call that never connected has no talk time");
});

test("a RINGING call survives the no-progress deadline and rings until the ring cap", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout", "Date"], now: Date.now() });
  const entry = await waitingCall(10);
  const inviter = entry.session;
  t.mock.timers.tick(32000);
  assert.equal(inviter.cancelled, false, "32s must not cut a call that is ringing");
  assert.equal(entry.rejectCause, undefined, "no verdict was forced");
  assert.ok(sessions.has("call-s1"), "the call is still live");
  t.mock.timers.tick(300000 - 32000);
  assert.equal(inviter.cancelled, true, "the ring cap ends a ring that never ends");
  assert.equal(entry.ringTimedOut, true);
  await settle(entry);
  assert.equal(stateText(entry), `No answer · rang 5:10`);
  assert.match(reasonText(entry), /nobody picked up/);
  assert.match(lastToast().className, /toast-info/, "no answer is an outcome, not a fault");
});

test("the ringing line shows the time since the dial", async () => {
  const entry = await waitingCall(23);
  assert.equal(entry.dom.dataset.state, "ringing");
  assert.equal(stateText(entry), "Ringing · 0:23");
});

test("the calling line ticks too, before the first ring", async () => {
  const entry = await waitingCall();
  entry.dialedAt = Date.now() - 4000;
  renderCalls();
  assert.equal(entry.dom.dataset.state, "calling");
  assert.equal(stateText(entry), "Calling · 0:04");
});

test("a 480 after the far end rang is a no answer with the ring time", async () => {
  const entry = await waitingCall(58);
  await settle(entry, { statusCode: 480 });
  assert.equal(stateText(entry), "No answer · rang 0:58");
  assert.match(reasonText(entry), /nobody picked up/);
});

test("a 480 before the far end rang is an unavailable network", async () => {
  const entry = await rejectedCall({ statusCode: 480 });
  assert.equal(stateText(entry), "Call failed");
  assert.match(reasonText(entry), /not answering right now/);
});

test("Q.850 cause 20 (subscriber absent) is a no answer, not a failure", async () => {
  const entry = await waitingCall(12);
  await settle(entry, {
    statusCode: 480,
    message: { getHeader: (name) => (name === "Reason" ? "Q.850;cause=20" : undefined) },
  });
  assert.equal(stateText(entry), "No answer · rang 0:12");
  assert.match(reasonText(entry), /switched off or out of range/);
});

test("hanging up while it rings reads as the user's own hang-up", async () => {
  const entry = await waitingCall(9);
  await hangup("call-s1");
  assert.equal(entry.session.cancelled, true, "the CANCEL went out");
  await settle(entry, { statusCode: 487 });
  assert.equal(stateText(entry), "Cancelled");
  assert.match(reasonText(entry), /You hung up before the call connected/);
});

test("an unanswered call ends in a Call again button that dials the same number", async () => {
  const entry = await waitingCall(30);
  const controls = entry.dom.querySelector(".wp-call-controls");
  await settle(entry, { statusCode: 480 });
  const again = entry.dom.querySelector(".wp-call-redial");
  assert.equal(again?.textContent, "Call again");
  assert.equal(
    controls.children[0].querySelector(".wp-call-redial"),
    again,
    "the call back leads the row",
  );
  const submits = [];
  els.dialForm.requestSubmit = () => submits.push(els.dest.value);
  again.click();
  assert.deepEqual(submits, ["+4930123456"], "it rides the dial form with the same number");
  assert.equal(entry.dom.parent, null, "the settled card went away with the dial");
});

test("a connected call keeps the note on top and puts Call again last", async () => {
  const entry = await waitingCall();
  const inviter = entry.session;
  inviter.state = globalThis.SIP.SessionState.Established;
  inviter.stateChange.listeners.forEach((fn) => fn("Established"));
  await flush();
  await settle(entry);
  const controls = entry.dom.querySelector(".wp-call-controls");
  assert.match(stateText(entry), /^Ended · /);
  assert.equal(reasonText(entry), "", "a conversation that took place needs no reason line");
  assert.ok(controls.children[0].querySelector(".call-note-input"), "the note leads");
  const last = controls.children.at(-1);
  assert.equal(last.querySelector(".wp-call-redial")?.textContent, "Call again");
  assert.equal(last.querySelector(".close-ended-btn")?.textContent, "Close");
});

test("an inbound call that never connected reads as a missed call with a Call back button", async () => {
  const invitation = {
    id: "call-in1",
    state: globalThis.SIP.SessionState.Establishing,
    stateChange: {
      listeners: [],
      addListener(fn) {
        this.listeners.push(fn);
      },
    },
    accept() {
      return Promise.resolve();
    },
  };
  bindSession(invitation, "+441632960061");
  const entry = sessions.get("call-in1");
  assert.ok(entry, "the inbound call is bound");
  entry.dialedAt = Date.now() - 7000;
  invitation.state = globalThis.SIP.SessionState.Terminated;
  invitation.stateChange.listeners.forEach((fn) => fn("Terminated"));
  await flush();
  assert.equal(stateText(entry), "Missed call");
  assert.match(reasonText(entry), /hung up before you answered/);
  assert.equal(entry.dom.querySelector(".wp-call-redial")?.textContent, "Call back");
});

test("a wire verdict shows its raw SIP line beside the sentence, sentence first", async () => {
  const entry = await rejectedCall({
    statusCode: 403,
    reasonPhrase: "Rejected",
    message: {
      getHeader: (name) => (name === "Reason" ? 'Q.850;cause=21;text="Call rejected"' : undefined),
    },
  });
  const sentence = "Call rejected by the phone network. Check the number and try again.";
  const line = entry.dom.querySelector(".call-reason-text");
  assert.equal(line.textContent, sentence, "the sentence stays the line's own text");
  const detail = entry.dom.querySelector(".call-reason-raw");
  assert.equal(line.children[0], detail, "the raw detail follows the sentence");
  assert.equal(detail.textContent, " · SIP 403 Rejected, Q.850 cause 21");
  assert.match(detail.className, /\bhint\b/, "the detail rides the quiet hint style");
  assert.equal(lastToast().textContent, sentence, "only the sentence is announced");
  assert.equal(entry.rejectPhrase, "Rejected");
  assert.equal(entry.rejectFromWire, true);
});

test("an unknown code without a reason phrase shows the bare SIP code", async () => {
  const entry = await rejectedCall({ statusCode: 499 });
  assert.match(reasonText(entry), /network code 499/);
  assert.equal(rawText(entry), " · SIP 499", "no phrase and no Q.850 cause: the code alone");
});

test("a call that ended without a rejection shows no raw detail", async () => {
  const entry = await waitingCall(9);
  await hangup("call-s1");
  // The switch's record carries no row for this call either.
  await withHistory([], () => settle(entry));
  assert.equal(entry.rejectCause, undefined, "no verdict was captured");
  assert.equal(entry.bridgeCause, undefined, "and no CDR cause names the end");
  assert.match(reasonText(entry), /failed before it connected/);
  assert.equal(rawText(entry), null, "no raw detail element");
});

test("the island's own deadline is no wire verdict: no raw detail for its 408", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout", "Date"], now: Date.now() });
  const entry = await waitingCall();
  t.mock.timers.tick(32000);
  assert.equal(entry.rejectCause, 408, "the deadline recorded its code");
  assert.equal(entry.rejectFromWire, undefined, "nothing came off the wire");
  await settle(entry);
  assert.match(reasonText(entry), /the phone network did not respond/);
  assert.equal(rawText(entry), null, "no SIP 408 ever arrived, so none is shown");
});

// A failed call's reason line is upgraded ONCE from the switch's own
// record: the hangup_cause of the call's CDR row, read through the real
// history fetch. Anything that is not the carrier's verdict keeps the
// sentence the wire's outcome wrote.
test("a failed call whose CDR row says CALL_REJECTED names the carrier's verdict", async () => {
  const entry = await waitingCall();
  await withHistory([cdrRow(entry, "CALL_REJECTED")], () => settle(entry));
  assert.equal(entry.bridgeCause, "CALL_REJECTED", "the cause is kept on the entry");
  assert.equal(
    reasonText(entry),
    "The call failed before it connected: the carrier ended it with CALL_REJECTED. The other side refused the call.",
    "the token and its explanation replace the generic sentence",
  );
  assert.equal(rawText(entry), " · CDR CALL_REJECTED", "the token rides the raw detail");
  assert.equal(stateText(entry), "Call failed", "the state line is not the upgrade's");
});

test("a token the island cannot explain is said once, not twice", async () => {
  const entry = await waitingCall();
  await withHistory([cdrRow(entry, "LOSE_RACE")], () => settle(entry));
  assert.equal(
    reasonText(entry),
    "The call failed before it connected: the carrier ended it with LOSE_RACE.",
  );
  assert.equal(rawText(entry), " · CDR LOSE_RACE");
});

test("the carrier verdict follows the UI language; the token never does", async () => {
  const entry = await waitingCall();
  setLang("de");
  try {
    await withHistory([cdrRow(entry, "CALL_REJECTED")], () => settle(entry));
    assert.equal(
      reasonText(entry),
      I18N.de.callFailedBridgeCause("CALL_REJECTED", I18N.de.historyCauseCallRejected),
    );
    assert.match(
      reasonText(entry),
      /^Der Anruf ist vor dem Verbinden fehlgeschlagen: /,
      "the sentence is German copy, not the English one",
    );
    assert.match(reasonText(entry), /mit CALL_REJECTED beendet\. Die Gegenseite/);
  } finally {
    setLang("en");
  }
});

test("a failed call whose CDR row ended normally keeps the generic sentence", async () => {
  for (const [label, cause] of [
    ["NORMAL_CLEARING", "NORMAL_CLEARING"],
    ["no cause field", undefined],
  ]) {
    const entry = await waitingCall();
    await withHistory([cdrRow(entry, cause)], () => settle(entry));
    assert.equal(
      reasonText(entry),
      "The call failed before it connected. Try again.",
      `${label}: the generic sentence stays`,
    );
    assert.equal(entry.bridgeCause, undefined, `${label}: nothing is kept`);
    assert.equal(rawText(entry), null, `${label}: no raw detail`);
  }
});

test("a failed call with no CDR row of its own keeps the generic sentence", async () => {
  const entry = await waitingCall();
  // Another number's row, and an earlier call to this number: neither
  // is this dial.
  const rows = [
    cdrRow(entry, "CALL_REJECTED", { destination_number: "+498001234567" }),
    cdrRow(entry, "CALL_REJECTED", { start: stamp(entry.dialedAt - 120_000) }),
  ];
  await withHistory(rows, () => settle(entry));
  assert.equal(reasonText(entry), "The call failed before it connected. Try again.");
  assert.equal(entry.bridgeCause, undefined, "a row that is not this call's names nothing");
  assert.equal(rawText(entry), null, "no raw detail");
});

test("the upgrade rewrites the line that is there, never a second one", async () => {
  const gate = deferred();
  const entry = await waitingCall();
  await withHistory(
    [cdrRow(entry, "CALL_REJECTED")],
    async () => {
      await settle(entry, { statusCode: 499 });
      const line = entry.dom.querySelector(".call-reason-text");
      assert.match(line.textContent, /network code 499/, "the wire's verdict is written first");
      assert.equal(rawText(entry), " · SIP 499");
      gate.open();
      await flush();
      const lines = entry.dom.querySelectorAll(".call-reason-text");
      assert.equal(lines.length, 1, "still exactly one reason line");
      assert.equal(lines[0], line, "the same element, its text replaced");
      assert.match(line.textContent, /carrier ended it with CALL_REJECTED/);
      assert.equal(
        rawText(entry),
        " · SIP 499, CDR CALL_REJECTED",
        "the token joins the wire's verdict",
      );
    },
    gate,
  );
});

test("a slow history answer for an earlier call lands on that call's card only", async () => {
  const gate = deferred();
  const earlier = await waitingCall();
  let later = null;
  setCredentials("1000", "pw");
  fetchImpl = async (url) => {
    if (!String(url).includes("/phone-api/history?")) return stubFetch();
    // The earlier call's answer is slow and old; the later call's is quick.
    const rows = later ? [cdrRow(later, "USER_BUSY")] : [cdrRow(earlier, "CALL_REJECTED")];
    if (!later) await gate.promise;
    return historyAnswer(rows);
  };
  try {
    const generic = "The call failed before it connected. Try again.";
    await settle(earlier);
    assert.equal(reasonText(earlier), generic, "the answer is still out");
    later = await waitingCall();
    await settle(later);
    assert.match(reasonText(later), /ended it with USER_BUSY/);
    assert.equal(reasonText(earlier), generic, "untouched by the later call's answer");
    gate.open();
    await flush();
    assert.match(reasonText(earlier), /ended it with CALL_REJECTED/, "its own answer, late");
    assert.match(reasonText(later), /ended it with USER_BUSY/, "the later card keeps its verdict");
  } finally {
    fetchImpl = stubFetch;
    clearCredentials();
  }
});

test("an answer that no longer belongs to the entry's dial is dropped", async () => {
  const gate = deferred();
  const entry = await waitingCall();
  await withHistory(
    [cdrRow(entry, "CALL_REJECTED")],
    async () => {
      await settle(entry);
      // The entry now describes another dial than the one the lookup was
      // asked for (the row would still match inside the clock slack).
      entry.dialedAt += 30_000;
      gate.open();
      await flush();
      assert.equal(entry.bridgeCause, undefined, "the stale answer names nothing");
      assert.equal(reasonText(entry), "The call failed before it connected. Try again.");
    },
    gate,
  );
});
