// keypad.js under node:test — ONE pad node, two modes. At home its keys
// compose #dest (the pre-call pad); inside a focused call's sheet the
// same keys send DTMF. The mode is read from the DOM position, so these
// specs plant the pad at each position and drive the real wiring.

import test from "node:test";
import assert from "node:assert/strict";

import { installBrowserGlobals } from "./helpers.mjs";

const doc = installBrowserGlobals();
globalThis.SIP = {
  SessionState: {
    Establishing: "Establishing",
    Established: "Established",
    Terminating: "Terminating",
    Terminated: "Terminated",
  },
  Inviter: class {},
};

const { sessions, state } = await import("../island/app/state.js");
const { renderCalls } = await import("../island/app/calls.js");
const {
  composeTone,
  keypadMode,
  wireKeypad,
} = await import("../island/app/keypad.js");

const keypadEl = doc.getElementById("keypad");
const dest = doc.getElementById("dest");

// The stub keeps one element tree per process: every test plants fresh
// keys on a cleaned pad (wireKeypad attaches at wire time, so keys go in
// FIRST), clears the field and resets the input-event counter. Element
// stubs carry no dispatchEvent (the shared helper ships it on document
// only) — this module defines it on #dest, the one node keypad.js
// dispatches on, as a counting stand-in.
const inputEvents = [];
dest.dispatchEvent = (event) => {
  if (event.type === "input") inputEvents.push(event.type);
  return event;
};

const freshPad = (atSheet = false) => {
  for (const kid of keypadEl.children.slice()) kid.remove();
  keypadEl.listeners = {};
  dest.value = "";
  inputEvents.length = 0;
  if (atSheet) {
    const sheet = doc.createElement();
    sheet.className = "wp-call-sheet";
    sheet.append(keypadEl);
  } else {
    doc.getElementById("calls").append(keypadEl);
  }
  return keypadEl;
};

const plantKey = (tone) => {
  const key = doc.createElement();
  key.selector = "button[data-tone]";
  key.dataset.tone = tone;
  keypadEl.append(key);
  return key;
};

const plantBackspace = () => {
  const back = doc.createElement();
  back.className = "ghost small wp-dial-back";
  doc.getElementById("dial-form").append(back);
  back.listeners = {};
  return back;
};

test("keypadMode reads compose at home and dtmf in a call sheet", () => {
  freshPad();
  assert.equal(keypadMode(), "compose");
  const sheet = doc.createElement();
  sheet.className = "wp-call-sheet";
  sheet.append(keypadEl);
  assert.equal(keypadMode(), "dtmf");
  doc.getElementById("calls").append(keypadEl);
  assert.equal(keypadMode(), "compose");
});

test("a home-pad tap composes the destination field and announces the input", () => {
  freshPad();
  const key = plantKey("5");
  wireKeypad();

  key.click();

  assert.equal(dest.value, "5", "the tapped digit lands in the field");
  assert.deepEqual(inputEvents, ["input"], "typeahead + dial hint re-render");
  assert.equal(keypadMode(), "compose");
});

test("composeTone accumulates digits", () => {
  freshPad();
  composeTone("1");
  composeTone("2");
  assert.equal(dest.value, "12");
  assert.equal(inputEvents.length, 2);
});

test("the backspace deletes one digit and no-ops on an empty field", () => {
  freshPad();
  composeTone("4");
  composeTone("9");
  inputEvents.length = 0;
  const back = plantBackspace();
  wireKeypad();

  back.click();
  assert.equal(dest.value, "4");
  assert.equal(inputEvents.length, 1);

  back.click();
  back.click();
  assert.equal(dest.value, "", "both remaining digits delete");
  assert.equal(inputEvents.length, 3);

  back.click();
  assert.equal(dest.value, "", "an empty field stays empty");
  assert.equal(inputEvents.length, 3, "no input event on a no-op backspace");
});

test("long-press 0 inserts a plus and the following click stays suppressed", async () => {
  freshPad();
  const zero = plantKey("0");
  wireKeypad({ longPressMs: 15 });

  zero.listeners.pointerdown[0]();
  await new Promise((resolve) => setTimeout(resolve, 40));

  assert.equal(dest.value, "+", "the held key inserted the promised +");

  zero.click();
  assert.equal(dest.value, "+", "the post-press click did not also send 0");

  zero.click();
  assert.equal(dest.value, "+0", "a fresh tap composes again");
});

test("a released long-press without a click does not swallow the next tap", async () => {
  freshPad();
  const zero = plantKey("0");
  wireKeypad({ longPressMs: 1000 });

  zero.listeners.pointerdown[0]();
  for (const type of ["pointerup", "pointercancel", "pointerleave"]) {
    zero.listeners[type][0]();
  }
  await new Promise((resolve) => setTimeout(resolve, 30));

  zero.click();
  assert.equal(dest.value, "0", "the cancelled hold composed a plain 0");
});

test("a sheet-pad tap sends DTMF instead of composing", () => {
  const infos = [];
  sessions.set("pad1", {
    session: {
      state: globalThis.SIP.SessionState.Established,
      info: (payload) => {
        infos.push(payload.requestOptions.body.content);
        return Promise.resolve();
      },
    },
    startedAt: Date.now(),
  });
  state.focusedId = "pad1";
  freshPad(true);
  const key = plantKey("5");
  wireKeypad();

  key.click();

  assert.equal(infos.length, 1, "the live call received the tone");
  assert.match(infos[0], /Signal=5/);
  assert.equal(dest.value, "", "DTMF never touches the field");
  assert.equal(inputEvents.length, 0, "no compose events fired");

  sessions.delete("pad1");
  state.focusedId = null;
  doc.getElementById("calls").append(keypadEl);
  assert.equal(keypadMode(), "compose");
});

test("renderCalls returns the pad home, visible, with the DTMF trail faded", () => {
  const sheet = doc.createElement();
  sheet.className = "wp-call-sheet";
  sheet.append(keypadEl);
  // The stub's getElementById auto-registers: the trail obtained here is
  // the same element renderCalls' fade will resolve (the registry IS the
  // document).
  const trail = doc.getElementById("wp-tones");
  trail.hidden = false;

  doc.getElementById("calls").append(keypadEl);
  renderCalls();

  assert.equal(keypadEl.hidden, false, "the pre-call pad is visible at home");
  assert.equal(trail.hidden, true, "the in-call tone trail fades at home");
});
