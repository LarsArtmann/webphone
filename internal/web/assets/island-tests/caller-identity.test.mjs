// The inbound caller identity (connection.js callerIdentityOf) under
// node:test. On a trunk the From user part of an INVITE is the carrier's
// credential-connection username, not the caller — the webphone showed
// "incoming call from artmannpbxtrial01" for every external call — so the
// network's own statement wins: Remote-Party-ID, then P-Asserted-Identity,
// then the From display name, and the user part stays the last resort.
// The NUMBER is what contacts, callbacks and history key on; the NAME is
// the matching contact's, else the network's, else the number. A display
// name that is empty or equals the user part is ignored, so an
// extension-to-extension call reads exactly as before.
import test from "node:test";
import assert from "node:assert/strict";

import { installBrowserGlobals } from "./helpers.mjs";

const doc = installBrowserGlobals();
globalThis.window.PBX_CONFIG = {};

const config = await import("../island/app/config.js");
const connection = await import("../island/app/connection.js");
const ui = await import("../island/app/ui.js");
const { state } = await import("../island/app/state.js");
const { t } = await import("../island/app/i18n.js");

// The invitation shape callerIdentityOf documents: remoteIdentity with
// the uri user and the display name as sip.js parsed the From header,
// and request.getHeader answering "" for an absent header (sip.js's
// IncomingRequestMessage contract).
const invitation = ({ user = "", displayName = "", headers = {} } = {}) => ({
  remoteIdentity: { uri: user ? { user } : undefined, displayName },
  request: { getHeader: (name) => headers[name] ?? "" },
});

const JANE_RPID =
  '"Jane Doe" <sip:+4915112345678@sip.carrier.de>;party=calling;screen=no;privacy=off';

// --- the pure derivation ---------------------------------------------------

test("callerIdentityOf derives the caller by preference", () => {
  const cases = [
    [
      "(a) Remote-Party-ID carries the name and the plus number",
      invitation({ user: "artmannpbxtrial01", headers: { "Remote-Party-ID": JANE_RPID } }),
      { number: "+4915112345678", name: "Jane Doe" },
    ],
    [
      "(a) Remote-Party-ID as a tel: URI parses the same",
      invitation({
        user: "artmannpbxtrial01",
        headers: { "Remote-Party-ID": "Jane Doe <tel:+4915112345678>;party=calling" },
      }),
      { number: "+4915112345678", name: "Jane Doe" },
    ],
    [
      "(b) P-Asserted-Identity with a number only",
      invitation({
        user: "artmannpbxtrial01",
        headers: { "P-Asserted-Identity": "<sip:+441632960111@carrier.example>" },
      }),
      { number: "+441632960111", name: "+441632960111" },
    ],
    [
      "(c) a From display name with a username user part",
      invitation({ user: "artmannpbxtrial01", displayName: "Jane Doe" }),
      { number: "artmannpbxtrial01", name: "Jane Doe" },
    ],
    [
      "(d) none of the above keeps today's user part",
      invitation({ user: "artmannpbxtrial01" }),
      { number: "artmannpbxtrial01", name: "artmannpbxtrial01" },
    ],
    [
      "(e) a display name equal to the user part is ignored",
      invitation({ user: "102", displayName: "102" }),
      { number: "102", name: "102" },
    ],
    [
      "(f) an internal extension call keeps its user part",
      invitation({ user: "102" }),
      { number: "102", name: "102" },
    ],
    [
      "Remote-Party-ID outranks P-Asserted-Identity",
      invitation({
        user: "artmannpbxtrial01",
        displayName: "artmannpbxtrial01",
        headers: {
          "Remote-Party-ID": JANE_RPID,
          "P-Asserted-Identity": '"John Smith" <sip:+441632960111@carrier.example>',
        },
      }),
      { number: "+4915112345678", name: "Jane Doe" },
    ],
    [
      "a header number with no header name takes the From display name",
      invitation({
        user: "artmannpbxtrial01",
        displayName: "Jane Doe",
        headers: { "Remote-Party-ID": "<sip:+4915112345678@sip.carrier.de>" },
      }),
      { number: "+4915112345678", name: "Jane Doe" },
    ],
    [
      "the trunk username never shows as a name beside a header number",
      invitation({
        user: "artmannpbxtrial01",
        displayName: "artmannpbxtrial01",
        headers: { "P-Asserted-Identity": "<sip:+4915112345678@sip.carrier.de>" },
      }),
      { number: "+4915112345678", name: "+4915112345678" },
    ],
    [
      "a header value without a sip:/tel: URI is ignored",
      invitation({ user: "artmannpbxtrial01", headers: { "Remote-Party-ID": "garbage" } }),
      { number: "artmannpbxtrial01", name: "artmannpbxtrial01" },
    ],
    [
      "an invitation without any identity stays unknown",
      invitation(),
      { number: "unknown", name: "unknown" },
    ],
  ];
  for (const [label, invite, expected] of cases) {
    assert.deepEqual(connection.callerIdentityOf(invite), expected, label);
  }
});

test("a matching contact outranks the network's name", () => {
  config.setExtraContacts([{ name: "Marta", number: "+4915112345678" }]);
  try {
    const caller = connection.callerIdentityOf(
      invitation({ user: "artmannpbxtrial01", headers: { "Remote-Party-ID": JANE_RPID } }),
    );
    assert.deepEqual(caller, { number: "+4915112345678", name: "Marta" });
    assert.equal(config.callerDisplay(caller.number, caller.name), "Marta (+4915112345678)");
  } finally {
    config.setExtraContacts([]);
  }
});

test("callerDisplay composes the network name beside the number", () => {
  assert.equal(config.callerDisplay("+4915112345678", "Jane Doe"), "Jane Doe (+4915112345678)");
  assert.equal(config.callerDisplay("+4915112345678", "+4915112345678"), "+4915112345678");
  assert.equal(config.callerDisplay("102"), "102");
  assert.equal(config.callerDisplay("", "Jane Doe"), "");
});

// --- the ring surfaces (render outcomes) -----------------------------------

test("the banner and the queue slots show the name beside the number", () => {
  const queue = state.incomingSessions;
  try {
    queue.push(
      { invitation: {}, from: "+4915112345678", name: "Jane Doe" },
      { invitation: {}, from: "+441632960111", name: "+441632960111" },
    );
    ui.renderIncomingSlots();
    assert.equal(
      doc.getElementById("incoming-from").textContent,
      "Jane Doe (+4915112345678)",
      "the banner names the network's caller",
    );
    const row = doc.getElementById("incoming-queue").children[0];
    assert.equal(
      row.querySelector(".wp-incoming-slot-from").textContent,
      "+441632960111",
      "a number-only identity stays the number",
    );
    assert.equal(row.children[0].textContent, "JD", "the avatar carries the name's initials");
  } finally {
    queue.length = 0;
    ui.hideIncomingBanner();
  }
});

// A queue entry planted without a name (the ui-capture harness shape)
// still renders: the name is an optional input to the display.
test("a queue entry without a name renders its number", () => {
  const queue = state.incomingSessions;
  try {
    queue.push({ invitation: {}, from: "102" });
    ui.renderIncomingSlots();
    assert.equal(doc.getElementById("incoming-from").textContent, "102");
  } finally {
    queue.length = 0;
    ui.hideIncomingBanner();
  }
});

// --- the onInvite path ------------------------------------------------------

// The light connection.js harness of missed-call.test.mjs: onInvite rings
// through the real delegate, so the queue entry, the banner, the assertive
// announce and the missed-call path are all driven from one INVITE.
class StubEmitter {
  constructor() {
    this.listeners = [];
  }
  addListener(fn) {
    this.listeners.push(fn);
  }
  fire(value) {
    for (const fn of this.listeners) fn(value);
  }
}

const agents = [];
class StubRegisterer {
  constructor() {
    this.stateChange = new StubEmitter();
  }
  async register() {
    this.stateChange.fire("Registered");
  }
}
class StubUserAgent {
  constructor(options) {
    this.delegate = options.delegate;
    agents.push(this);
  }
  static makeURI(uri) {
    return { toString: () => uri };
  }
  isConnected() {
    return true;
  }
  async start() {}
  async stop() {}
  async reconnect() {}
}

globalThis.SIP = {
  UserAgent: StubUserAgent,
  Registerer: StubRegisterer,
  Web: { defaultSessionDescriptionHandlerFactory: () => () => ({}) },
  RegistererState: { Registered: "Registered" },
  SessionState: { Terminated: "Terminated" },
};

// Silent audio contexts (the ring tone starts with the incoming banner).
const node = () => ({ connect: () => node(), start() {}, stop() {} });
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
};

const missed = [];
doc.addEventListener("wp:call-missed", (event) => missed.push(event.detail));

const toasts = () => doc.getElementById("toasts").children;
const ringingInvitation = (spec) => ({
  ...invitation(spec),
  stateChange: new StubEmitter(),
  reject() {},
});

test("an external INVITE rings under the network's caller, keyed on its number", async () => {
  state.incomingSessions.length = 0;
  await connection.connect("1001", "pw");
  const mark = missed.length;

  const invite = ringingInvitation({
    user: "artmannpbxtrial01",
    headers: { "Remote-Party-ID": JANE_RPID },
  });
  agents.at(-1).delegate.onInvite(invite);

  assert.deepEqual(
    { from: state.incomingSessions[0].from, name: state.incomingSessions[0].name },
    { from: "+4915112345678", name: "Jane Doe" },
    "the queue keys on the E.164 and carries the name",
  );
  assert.equal(doc.getElementById("incoming-call").hidden, false);
  assert.equal(
    doc.getElementById("incoming-from").textContent,
    "Jane Doe (+4915112345678)",
    "the banner names the caller instead of the trunk username",
  );
  const announce = toasts().at(-1);
  assert.equal(announce.textContent, t("incomingCall")("Jane Doe (+4915112345678)"));
  assert.equal(announce.getAttribute("role"), "alert", "the ring stays assertive");

  // The caller gives up: the missed-call path names the same caller and
  // keys the badge on the E.164, never on the trunk username.
  invite.stateChange.fire(globalThis.SIP.SessionState.Terminated);
  assert.equal(missed.length, mark + 1);
  assert.equal(missed[mark].target, "+4915112345678");
  assert.equal(toasts().at(-1).textContent, t("missedCall")("Jane Doe (+4915112345678)"));
  assert.equal(doc.getElementById("incoming-call").hidden, true);
});

test("an internal INVITE rings exactly as before", async () => {
  state.incomingSessions.length = 0;
  await connection.connect("1001", "pw");

  const invite = ringingInvitation({ user: "102", displayName: "102" });
  agents.at(-1).delegate.onInvite(invite);

  assert.deepEqual(
    { from: state.incomingSessions[0].from, name: state.incomingSessions[0].name },
    { from: "102", name: "102" },
  );
  assert.equal(doc.getElementById("incoming-from").textContent, "102");
  assert.equal(toasts().at(-1).textContent, t("incomingCall")("102"));

  invite.stateChange.fire(globalThis.SIP.SessionState.Terminated);
  assert.equal(doc.getElementById("incoming-call").hidden, true);
});
