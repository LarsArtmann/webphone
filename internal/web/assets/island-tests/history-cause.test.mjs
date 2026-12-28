// The hangup cause on a History row. /phone-api/history has always
// carried `hangup_cause` and the island dropped it, so a rejected or
// failed call read exactly like one that was simply never answered (the
// transfer-fail-ux gap: the transferred leg's fate stayed invisible). A
// non-normal cause now shows as quiet secondary text beside the
// duration: the raw FreeSWITCH token verbatim, with a translated
// sentence in the title. Normal ends and rows without the field render
// exactly as before.
import test from "node:test";
import assert from "node:assert/strict";

import { installBrowserGlobals } from "./helpers.mjs";

const doc = installBrowserGlobals();
globalThis.window.PBX_CONFIG = { phoneApi: true, asr: false };

// i18n.js without a query string: the spec switches the language on the
// SAME instance panels.js reads its titles from.
const { I18N, setLang } = await import("../island/app/i18n.js");
const { setCredentials } = await import("../island/app/auth.js");
setCredentials("1000", "pw");
const panels = await import("../island/app/panels.js");

// The causes the island promises to explain, and the key each one carries.
const NAMED = [
  ["CALL_REJECTED", "historyCauseCallRejected"],
  ["NO_ANSWER", "historyCauseNoAnswer"],
  ["USER_BUSY", "historyCauseUserBusy"],
  ["ORIGINATOR_CANCEL", "historyCauseOriginatorCancel"],
  ["DESTINATION_OUT_OF_ORDER", "historyCauseDestinationOutOfOrder"],
  ["NETWORK_OUT_OF_ORDER", "historyCauseNetworkOutOfOrder"],
  ["EXCHANGE_ROUTING_ERROR", "historyCauseExchangeRoutingError"],
  ["UNSPECIFIED", "historyCauseUnspecified"],
];

// One outbound CDR row. `cause === undefined` leaves the field off the
// wire shape entirely (the proxy forwards fields verbatim; any can be absent).
const cdr = (cause, billsec = 0) => ({
  context: "default",
  caller_id_number: "1000",
  destination_number: "+49301111",
  start: "2026-12-28 10:00:00",
  billsec,
  ...(cause === undefined ? {} : { hangup_cause: cause }),
});

// Renders one server row (the local session list stays out of the way)
// and returns it.
async function renderRow(entry) {
  globalThis.localStorage.store.delete("pbx-history");
  globalThis.fetch = async () => ({
    ok: true,
    status: 200,
    headers: new Headers(),
    json: async () => ({ entries: [entry] }),
  });
  await panels.refreshServerHistory();
  const list = doc.getElementById("history-list");
  assert.equal(list.children.length, 1, "exactly one server row renders");
  return list.children[0];
}

// Class + text of every child of a row. This is the shape a row had
// before the cause detail existed (the two icon buttons carry no text).
const shapeOf = (li) => li.children.map((child) => [child.className, child.textContent]);
const SHAPE_BEFORE = [
  ["dir", "→"],
  ["", "+49301111"],
  ["when", "2026-12-28 10:00:00"],
  ["when", "—"],
  ["ghost small redial", ""],
  ["ghost small save", ""],
];
const causeOf = (li) => li.children.find((child) => child.className.split(" ").includes("cause"));

test("a rejected call shows CALL_REJECTED with its explanation", async () => {
  const li = await renderRow(cdr("CALL_REJECTED"));
  const cause = causeOf(li);
  assert.ok(cause, `the row carries a cause detail, got ${JSON.stringify(shapeOf(li))}`);
  assert.equal(cause.textContent, "CALL_REJECTED", "the raw token, verbatim");
  assert.equal(cause.className, "when cause", "it rides the row's quiet secondary styling");
  assert.equal(cause.title, I18N.en.historyCauseCallRejected);
  assert.equal(
    cause.title,
    "The other side refused the call.",
    "the title is the translated sentence, not the token",
  );
  // The detail sits where the duration lives: right after it, before the
  // row's buttons.
  const at = li.children.indexOf(cause);
  assert.equal(li.children[at - 1].textContent, "—");
  assert.ok(li.children[at + 1].className.includes("redial"));
});

test("the explanation follows the UI language; the token never does", async () => {
  setLang("de");
  try {
    const cause = causeOf(await renderRow(cdr("USER_BUSY")));
    assert.ok(cause, "the German row carries the cause detail too");
    assert.equal(cause.textContent, "USER_BUSY");
    assert.equal(cause.title, I18N.de.historyCauseUserBusy);
    assert.equal(cause.title, "Die Gegenseite führt bereits ein anderes Gespräch.");
  } finally {
    setLang("en");
  }
});

test("every cause the island can name explains itself in both languages", async () => {
  for (const [token, key] of NAMED) {
    const cause = causeOf(await renderRow(cdr(token)));
    assert.ok(cause, `${token} must show a cause detail`);
    assert.equal(cause.textContent, token, `${token}: the text is the verbatim token`);
    assert.equal(cause.title, I18N.en[key], `${token}: the English sentence is the title`);
    assert.notEqual(cause.title, token, `${token}: a named cause is explained, not echoed`);
    assert.notEqual(I18N.de[key], I18N.en[key], `${key}: German is not the English copy`);
  }
  setLang("de");
  try {
    for (const [token, key] of NAMED) {
      const cause = causeOf(await renderRow(cdr(token)));
      assert.equal(cause.textContent, token, `${token}: German UI, same token`);
      assert.equal(cause.title, I18N.de[key], `${token}: the German sentence is the title`);
    }
  } finally {
    setLang("en");
  }
});

test("a normal end shows no cause detail", async () => {
  for (const cause of ["NORMAL_CLEARING", "NORMAL_UNSPECIFIED", ""]) {
    const li = await renderRow(cdr(cause));
    assert.equal(causeOf(li), undefined, `${JSON.stringify(cause)} must not show a cause`);
    assert.deepEqual(shapeOf(li), SHAPE_BEFORE, `${JSON.stringify(cause)}: the row stays quiet`);
  }
});

test("an unknown token shows the raw token alone", async () => {
  // Answered first, then it died: the cause joins the duration, it never
  // replaces it.
  const cause = causeOf(await renderRow(cdr("LOSE_RACE", 42)));
  assert.ok(cause, "an unknown cause is still shown, never hidden");
  assert.equal(cause.textContent, "LOSE_RACE");
  assert.equal(cause.title, "LOSE_RACE", "no explanation is invented for it");
  assert.equal(li_siblingDuration(cause), "0:42");
});

function li_siblingDuration(cause) {
  return cause.parent.children[cause.parent.children.indexOf(cause) - 1].textContent;
}

test("a row without the field renders as before", async () => {
  const li = await renderRow(cdr(undefined));
  assert.equal(causeOf(li), undefined);
  assert.deepEqual(shapeOf(li), SHAPE_BEFORE);
});

test("a local session row never grows a cause", () => {
  const at = Date.now();
  panels.recordHistory({ dir: "out", target: "1002", at, dur: 5 });
  const li = doc.getElementById("history-list").children[0];
  assert.equal(causeOf(li), undefined);
  assert.deepEqual(shapeOf(li), [
    ["dir", "→"],
    ["", "1002"],
    ["when", new Date(at).toLocaleString()],
    ["when", "0:05"],
    ["ghost small redial", ""],
    ["ghost small save", ""],
  ]);
});
