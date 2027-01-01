// The post-call card family: everything the settled ended card offers
// after the conversation is over — the outcome words (state line,
// reason line), the call back, the note editor, the disposition chips,
// and the two AI-draft affordances.
// calls.js owns the settle machinery (morphToEndedCard) and imports the
// pieces from here; this module imports only ui/auth/i18n/panels, never
// calls.js.

import { authedFetch } from "./auth.js";
import { t } from "./i18n.js";
import {
  hangupCauseExplanation,
  refreshServerHistory,
  shownHangupCause,
} from "./panels.js";
import {
  announce,
  dialFromUi,
  durationLabel,
  errorMessage,
  focusAfterReplace,
  log,
} from "./ui.js";

// q850CauseOf reads the Q.850 cause out of a SIP Reason header value
// ("Q.850;cause=21;text=...") — the carrier verdict that rides UNDER a
// 403 wrapper. 0 when the header is absent or names another numbering
// plan. THE parser for the trunk's live failure signature (the settle
// path in calls.js reads it too).
/** @param {string | undefined} reason @returns {number} */
export function q850CauseOf(reason) {
  if (!reason) return 0;
  const match = /Q\.850;\s*cause=(\d+)/i.exec(reason);
  return match ? Number(match[1]) : 0;
}

// dispositionRow is the operator-confirm affordance (issue #6): three
// chips answering "how did this call end" — the ONE authority that may
// upgrade the auto-report's honest "unknown" to a claimed answer (the
// island cannot see who picked up; only the human can). Success
// collapses the row to the saved verdict; a failure keeps the chips
// clickable (the server kept the verdict on 502 — only the CRM
// correction is retryable; re-click re-POSTs the same verdict, which
// the server dedupes per call+verdict).
/** @param {string} id @param {IslandCallEntry} entry @returns {HTMLDivElement} */
export function dispositionRow(id, entry) {
  const row = document.createElement("div");
  row.className = "disposition-row";
  const ask = document.createElement("span");
  ask.className = "disposition-ask";
  ask.textContent = t("dispositionAsk");
  row.append(ask);
  /** @type {Array<[string, IslandMessageKey]>} */
  const chips = [
    ["answered", "dispositionAnswered"],
    ["voicemail", "dispositionVoicemail"],
    ["ivr", "dispositionIvr"],
  ];
  for (const [value, key] of chips) {
    const chip = document.createElement("button");
    chip.className = "ghost disposition-chip";
    chip.dataset.disposition = value;
    chip.textContent = t(key);
    chip.addEventListener("click", () => {
      confirmDisposition(row, id, entry, value, key).catch((err) =>
        log(`disposition confirm failed: ${errorMessage(err)}`, "warn"),
      );
    });
    row.append(chip);
  }
  return row;
}

/**
 * @param {HTMLElement} row
 * @param {string} id
 * @param {IslandCallEntry} entry
 * @param {string} value
 * @param {IslandMessageKey} labelKey
 * @returns {Promise<void>}
 */
async function confirmDisposition(row, id, entry, value, labelKey) {
  const chips = /** @type {NodeListOf<HTMLButtonElement>} */ (
    row.querySelectorAll(".disposition-chip")
  );
  for (const chip of chips) chip.disabled = true;
  try {
    const res = await authedFetch(
      `/api/calls/${encodeURIComponent(id)}/disposition`,
      {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          disposition: value,
          number: entry.target,
          direction: entry.session instanceof SIP.Inviter ? "out" : "in",
          seconds:
            entry.startedAt > 0
              ? Math.floor((Date.now() - entry.startedAt) / 1000)
              : 0,
        }),
      },
    );
    if (!res.ok) {
      for (const chip of chips) chip.disabled = false;
      announce(t("dispositionFailed"), "warn");
      return;
    }
    const saved = Object.assign(document.createElement("span"), {
      className: "disposition-ask",
      textContent: t("dispositionSaved")(t(labelKey)),
    });
    focusAfterReplace(
      row,
      () =>
        /** @type {HTMLElement | null} */ (
          row.querySelector(".disposition-ask")
        ),
      () => row.replaceChildren(saved),
    );
    announce(t("dispositionSaved")(t(labelKey)));
  } catch (err) {
    for (const chip of chips) chip.disabled = false;
    announce(t("dispositionFailed"), "warn");
    throw err;
  }
}

// noteRow is the post-call note editor (issue #11 + the 2026-11-18
// autosave train): the hangup moment gets the SAME note slot History
// renders later (PUT /api/calls/{id}/note), so the conversation is
// written down with zero navigation. The note saves itself as the
// owner types — every keystroke re-arms a 250ms debounce, blur (the
// change event) flushes, and every save rides the same event-sourced
// PUT (the server drops same-body echoes). The explicit button stays
// the "done" affordance: it saves AND collapses the row to the saved
// line; the 409/failure paths keep the draft in the editor
// (hand-written content is never silently expunged); dismissing the
// card flushes the unsaved tail first (calls.js), so it loses nothing
// already typed.

// The autosave tuning seam (the clock-seam precedent): tests shrink
// the debounce instead of sleeping real 250ms windows.
export const noteAutosave = { delayMs: 250 };

/**
 * @typedef {Object} NoteAutosaveEntry
 * @property {string} id
 * @property {string} saved - the last CONFIRMED body
 * @property {ReturnType<typeof setTimeout> | null} timer
 * @property {boolean} inflight
 * @property {boolean} announced - one failure announcement per episode
 */
/** @type {Map<HTMLElement, NoteAutosaveEntry>} */
const noteAutosaveEntries = new Map();

// flushPendingCallNotes fires every editor's unsaved tail NOW: the
// ended card's Close button calls it before the DOM goes away, and the
// pagehide flush keeps the last PUT alive past teardown (keepalive).
/** @param {boolean} [keepalive] */
export function flushPendingCallNotes(keepalive = false) {
  for (const entry of noteAutosaveEntries.values()) {
    if (entry.timer) {
      clearTimeout(entry.timer);
      entry.timer = null;
    }
  }
  for (const [row, entry] of noteAutosaveEntries) {
    if (!entry.inflight) runNoteAutosave(row, entry, keepalive);
  }
}

window.addEventListener("pagehide", () => flushPendingCallNotes(true));

/**
 * @param {HTMLElement} row
 * @param {string} text
 */
function setNoteStatus(row, text) {
  const status = row.querySelector(".call-note-status");
  if (status) status.textContent = text;
}

/**
 * @param {HTMLElement} row
 * @param {NoteAutosaveEntry} entry
 * @param {number} status - the HTTP verdict; 0 = transport failure
 */
function noteAutosaveFailed(row, entry, status) {
  setNoteStatus(row, t("callNoteUnsaved"));
  // Autosave must not announce on every typing-pause retry: one
  // announcement per failure episode, reset on the next success.
  if (!entry.announced) {
    announce(status === 409 ? t("callNoteFull") : t("callNoteFailed"), "warn");
    entry.announced = true;
  }
}

/**
 * The quiet save lane: latest keystroke wins, no collapse, no success
 * announcement (the status line carries it). A newer body that lands
 * mid-flight re-runs on completion — PUTs never race out of order.
 * @param {HTMLElement} row
 * @param {NoteAutosaveEntry} entry
 * @param {boolean} keepalive
 */
async function runNoteAutosave(row, entry, keepalive) {
  const input = /** @type {HTMLTextAreaElement | null} */ (
    row.querySelector(".call-note-input")
  );
  if (!input || entry.inflight) return;
  const body = input.value;
  if (body === entry.saved) return;
  entry.inflight = true;
  const carried = body;
  let landed = false;
  setNoteStatus(row, t("callNoteSaving"));
  try {
    const res = await authedFetch(
      `/api/calls/${encodeURIComponent(entry.id)}/note`,
      {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ body }),
        keepalive,
      },
    );
    if (!res.ok) {
      noteAutosaveFailed(row, entry, res.status);
      return;
    }
    entry.saved = body;
    entry.announced = false;
    landed = true;
    setNoteStatus(row, t("callNoteStatusSaved"));
  } catch (err) {
    noteAutosaveFailed(row, entry, 0);
    log(`note autosave failed: ${errorMessage(err)}`, "warn");
  } finally {
    entry.inflight = false;
    // Only input NEWER than this flight's body re-dispatches — a
    // FAILED save whose text is still sitting in the editor must not
    // retry itself in a loop; the next keystroke (or the re-arm below)
    // carries it. Success carries immediately; failure re-arms the
    // debounce once, bounded by the unchanged-body guard above.
    const live = /** @type {HTMLTextAreaElement | null} */ (
      row.querySelector(".call-note-input")
    );
    if (!live || entry.timer || live.value === carried) return;
    if (landed) {
      runNoteAutosave(row, entry, false);
      return;
    }
    entry.timer = setTimeout(() => {
      entry.timer = null;
      runNoteAutosave(row, entry, false);
    }, noteAutosave.delayMs);
  }
}

/** @param {string} id @returns {HTMLDivElement} */
export function noteRow(id) {
  const row = document.createElement("div");
  row.className = "call-note-row";
  const input = document.createElement("textarea");
  input.className = "call-note-input";
  input.placeholder = t("callNotePlaceholder");
  input.maxLength = 4000;
  input.rows = 3;
  const status = document.createElement("span");
  status.className = "call-note-status";
  status.setAttribute("aria-live", "polite");
  /** @type {NoteAutosaveEntry} */
  const entry = {
    id,
    saved: "",
    timer: null,
    inflight: false,
    announced: false,
  };
  noteAutosaveEntries.set(row, entry);
  input.addEventListener("input", () => {
    if (entry.timer) clearTimeout(entry.timer);
    entry.timer = setTimeout(() => {
      entry.timer = null;
      runNoteAutosave(row, entry, false);
    }, noteAutosave.delayMs);
  });
  // Blur is the natural "done typing" beat: change fires only when the
  // value moved, so the flush never PUTs a settled box.
  input.addEventListener("change", () => {
    if (entry.timer) {
      clearTimeout(entry.timer);
      entry.timer = null;
    }
    runNoteAutosave(row, entry, false);
  });
  const save = document.createElement("button");
  save.className = "ghost call-note-save";
  save.textContent = t("callNoteSave");
  save.addEventListener("click", () => {
    if (entry.timer) {
      clearTimeout(entry.timer);
      entry.timer = null;
    }
    saveCallNote(row, entry).catch((err) =>
      log(`note save failed: ${errorMessage(err)}`, "warn"),
    );
  });
  row.append(input, save, status);
  return row;
}

/**
 * The explicit lane: save now and collapse the row to the saved line —
 * with autosave the button means "done", and an unchanged body still
 * collapses (nothing new to carry, the owner is finished here).
 * @param {HTMLElement} row
 * @param {NoteAutosaveEntry} entry
 * @returns {Promise<void>}
 */
async function saveCallNote(row, entry) {
  const save = /** @type {HTMLButtonElement | null} */ (
    row.querySelector(".call-note-save")
  );
  const input = /** @type {HTMLTextAreaElement | null} */ (
    row.querySelector(".call-note-input")
  );
  if (!save || !input) return;
  if (entry.inflight) return; // the flying autosave carries this body
  const body = input.value;
  if (body === entry.saved) {
    collapseNoteRow(row);
    return;
  }
  save.disabled = true;
  try {
    const res = await authedFetch(
      `/api/calls/${encodeURIComponent(entry.id)}/note`,
      {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ body }),
      },
    );
    if (!res.ok) {
      save.disabled = false;
      entry.announced = false; // a manual retry announces again
      if (res.status === 409) announce(t("callNoteFull"), "warn");
      else announce(t("callNoteFailed"), "warn");
      setNoteStatus(row, t("callNoteUnsaved"));
      return;
    }
    entry.saved = body;
    entry.announced = false;
    collapseNoteRow(row);
    announce(t("callNoteSaved"));
  } catch (err) {
    save.disabled = false;
    announce(t("callNoteFailed"), "warn");
    setNoteStatus(row, t("callNoteUnsaved"));
    throw err;
  }
}

/**
 * @param {HTMLElement} row
 */
function collapseNoteRow(row) {
  const input = row.querySelector(".call-note-input");
  const save = row.querySelector(".call-note-save");
  const status = row.querySelector(".call-note-status");
  const saved = Object.assign(document.createElement("span"), {
    className: "call-note-saved",
    textContent: t("callNoteSaved"),
  });
  noteAutosaveEntries.delete(row);
  focusAfterReplace(
    row,
    () =>
      /** @type {HTMLElement | null} */ (row.querySelector(".call-note-saved")),
    () => {
      if (input) input.remove();
      if (save) save.remove();
      if (status) status.remove();
      row.append(saved);
    },
  );
}

/**
 * How one ended call reads to the person who made or took it.
 * @typedef {Object} IslandCallOutcome
 * @property {"connected" | "no-answer" | "busy" | "declined" | "missed"
 *   | "cancelled" | "failed"} kind
 * @property {string} state - the card's short state line
 * @property {string | null} reason - what happened and what to do; null once a call connected
 * @property {IslandToastKind} tone - how the reason is announced
 */

// callOutcome maps one call's end to what it MEANS for the user — the
// ONE derivation the ended card's state line, its reason line and the
// announcement read, so they can never disagree. It is written from the
// person's side, not the network's: a call that rang and was never
// picked up is "No answer" whether the island's own ring cap, the
// network's ring timeout (480 after it rang) or the carrier's Q.850
// cause 18/19 ended it, and a busy line or a person who declined are
// outcomes a person caused, not faults; only a call that got no
// response at all reads as a failure. The SIP cause decides; the Q.850
// cause under a wrapper outranks it (the trunk's live failure is a 403
// that carries Q.850;cause=21 — "blocked" would blame the wrong side).
/** @param {IslandCallEntry} entry @returns {IslandCallOutcome} */
export function callOutcome(entry) {
  if (entry.established) {
    return {
      kind: "connected",
      state: `${t("ended")} · ${durationLabel(entry.startedAt)}`,
      reason: null,
      tone: "ok",
    };
  }
  if (!(entry.session instanceof SIP.Inviter)) {
    // Inbound call that never carried media: the caller hung up before
    // the user answered, or the accepted call died in setup.
    return {
      kind: "missed",
      state: t("callStateMissed"),
      reason: t("callMissed"),
      tone: "info",
    };
  }
  /**
   * @param {string} reason
   * @param {IslandToastKind} [tone] - an outcome reads as info; a network that
   *   did not respond at all is abnormal and announces as a warning
   * @returns {IslandCallOutcome}
   */
  const noAnswer = (reason, tone = "info") => ({
    kind: "no-answer",
    // "No answer · rang m:ss" once the far end's phone actually rang;
    // a call that never got that far carries no ring time to report.
    state:
      entry.progress && entry.dialedAt > 0
        ? `${t("callStateNoAnswer")} · ${t("callRangFor")(durationLabel(entry.dialedAt))}`
        : t("callStateNoAnswer"),
    reason,
    tone,
  });
  /** @param {string} reason @returns {IslandCallOutcome} */
  const failed = (reason) => ({
    kind: "failed",
    state: t("callStateFailed"),
    reason,
    tone: "warn",
  });
  /**
   * An outcome a person caused (a busy line, a declined call): named as
   * what it is, announced as news rather than as a fault.
   * @param {"busy" | "declined"} kind
   * @param {Parameters<typeof t>[0]} stateKey
   * @param {string} reason
   * @returns {IslandCallOutcome}
   */
  const personOutcome = (kind, stateKey, reason) => ({
    kind,
    state: t(stateKey),
    reason,
    tone: "info",
  });
  const busy = () => personOutcome("busy", "callStateBusy", t("callBusy"));
  const declined = () =>
    personOutcome("declined", "callStateDeclined", t("callDeclined"));
  // The island's own ring cap: it rang, nobody picked up.
  if (entry.ringTimedOut) return noAnswer(t("callNoAnswerRing"));
  switch (entry.rejectQ850 || 0) {
    case 17:
      return busy();
    case 21:
      return failed(t("callRejectedRemote"));
    case 18:
    case 19:
      return noAnswer(t("callNoAnswerRing"));
    case 20:
      return noAnswer(t("callAbsent"));
  }
  switch (entry.rejectCause || 0) {
    case 486:
    case 600:
      return busy();
    case 603:
      return declined();
    case 404:
      return failed(t("callNotFound"));
    case 403:
    case 604:
      return failed(t("callBlocked"));
    case 488:
      return failed(t("callNotAcceptable"));
    case 480:
      // 480 after the far end rang is the network's own ring timeout.
      return entry.progress
        ? noAnswer(t("callNoAnswerRing"))
        : failed(t("callUnreachable"));
    case 502:
    case 503:
    case 504:
      return failed(t("callUnreachable"));
    case 487:
      return {
        kind: "cancelled",
        state: t("callStateCancelled"),
        reason: t("callCancelled"),
        tone: "info",
      };
    case 408:
      // The island's own no-progress deadline (a RINGING call is never
      // cut by it — see calls.js NO_PROGRESS_MS).
      return entry.progress
        ? noAnswer(t("callNoAnswerRing"))
        : noAnswer(t("callNoAnswer"), "warn");
    case 401:
    case 407:
      return failed(t("callAuthFailed"));
    default: {
      const cause = entry.rejectCause || 0;
      return failed(
        cause ? t("callFailedCode")(cause) : t("callFailedUnknown"),
      );
    }
  }
}

// rawVerdict is the wire's own verdict, built only from what was captured
// and only when a SIP line really ended the call: "SIP 403 Forbidden",
// "SIP 403 Forbidden, Q.850 cause 21". Data, not copy — it is never
// translated and never announced (the reason line's sentence is). The
// island's own deadlines record a bare 408 no SIP line carried: no detail.
/** @param {IslandCallEntry} entry @returns {string} */
function rawVerdict(entry) {
  /** @type {string[]} */
  const parts = [];
  if (entry.rejectFromWire) {
    parts.push(
      `SIP ${entry.rejectCause}${entry.rejectPhrase ? ` ${entry.rejectPhrase}` : ""}`,
    );
    if (entry.rejectQ850) parts.push(`Q.850 cause ${entry.rejectQ850}`);
  }
  // The switch's record (bridgeCause) stands beside the wire's verdict,
  // or alone when no SIP line was captured.
  const cause = entry.bridgeCause || "";
  if (cause && !parts.some((part) => part.includes(cause))) {
    parts.push(`CDR ${cause}`);
  }
  return parts.join(", ");
}

// The PBX host stamps a CDR's `start` on its own clock: a row that
// started up to this long "before" the dial is still the dial's own row.
const HISTORY_DIAL_SLACK_MS = 60_000;

// The switch's record of one ended outbound call: the freshest history
// row to the dialled destination, started no earlier than the dial.
/**
 * @param {IslandServerHistoryRow[] | null} rows
 * @param {IslandCallEntry} entry
 * @returns {IslandServerHistoryRow | null}
 */
function endedCallRow(rows, entry) {
  if (!rows) return null;
  /** @type {IslandServerHistoryRow | null} */
  let newest = null;
  let newestStarted = -Infinity;
  for (const row of rows) {
    if (row.destination_number !== entry.target) continue;
    const started = Date.parse(String(row.start || "").replace(" ", "T"));
    if (!(started >= entry.dialedAt - HISTORY_DIAL_SLACK_MS)) continue;
    if (started > newestStarted) {
      newest = row;
      newestStarted = started;
    }
  }
  return newest;
}

// writeReasonLine rebuilds the reason line: the sentence as its text,
// the raw verdict as its one child — the first write and the upgrade.
/** @param {HTMLElement} line @param {string} sentence @param {string} raw */
function writeReasonLine(line, sentence, raw) {
  line.replaceChildren();
  line.textContent = sentence;
  if (!raw) return;
  const detail = document.createElement("span");
  detail.className = "call-reason-raw hint";
  detail.textContent = ` · ${raw}`;
  line.append(detail);
}

// upgradeEndedReason is the ONE asynchronous upgrade of a failed call's
// reason line: the switch's own record names what the wire verdict did not.
/**
 * @param {IslandCallEntry} entry
 * @param {HTMLElement} line
 * @returns {Promise<void>}
 */
async function upgradeEndedReason(entry, line) {
  const dialAt = entry.dialedAt;
  // settleEndedCall fires the history fetch without awaiting it, so the
  // lookup repeats it once; it resolves to the rows, or null when unavailable.
  const rows = await refreshServerHistory();
  // The answer belongs to the dial it was asked for, and lands on the
  // line captured for it: never on a later call's card.
  if (entry.dialedAt !== dialAt) return;
  const row = endedCallRow(rows, entry);
  // A normal end (NORMAL_CLEARING) or no cause at all keeps the sentence
  // that was written; anything else is the carrier's verdict.
  const cause = row ? shownHangupCause(row) : "";
  if (!cause) return;
  entry.bridgeCause = cause;
  writeReasonLine(
    line,
    t("callFailedBridgeCause")(cause, hangupCauseExplanation(cause)),
    rawVerdict(entry),
  );
}

// showEndedReason settles the ended card's words: the reason line and
// its announcement, and the state line the outcome decides ("No answer
// · rang 0:58", "Missed call", "Cancelled", "Call failed"). It runs one
// microtask after the Terminated state change because the library
// fires the cause delegate synchronously AFTER the state change this
// card settled in — the cause decides the outcome, so the state line
// morphToEndedCard wrote from the pre-cause entry is replaced here.
/** @param {string} id @param {IslandCallEntry} entry */
export function showEndedReason(id, entry) {
  queueMicrotask(() => {
    if (entry.endedReasonShown) return;
    const outcome = callOutcome(entry);
    const card = entry.dom;
    const stateEl =
      card &&
      /** @type {HTMLElement | null} */ (
        card.querySelector(".call-state-text")
      );
    if (stateEl) stateEl.textContent = outcome.state;
    if (!outcome.reason) return;
    entry.endedReasonShown = true;
    announce(outcome.reason, outcome.tone);
    if (!stateEl || !stateEl.parentElement) return;
    const line = document.createElement("div");
    line.className = "call-reason-text";
    // The raw verdict follows the sentence as quiet plain text inside the
    // same line (the card's " · " separator); the sentence stays the first
    // thing read and the only thing announced.
    writeReasonLine(line, outcome.reason, rawVerdict(entry));
    stateEl.parentElement.insertBefore(line, stateEl.nextSibling);
    // A failed call's line is not final: the switch's own record may
    // name the failure. The guard above makes it exactly one upgrade.
    if (outcome.kind === "failed") {
      upgradeEndedReason(entry, line).catch((err) =>
        log(`bridge cause lookup failed: ${errorMessage(err)}`, "warn"),
      );
    }
  });
}

// endedActions is the settled card's last row: the one call back (a new
// outbound call, or a return call to a missed caller) and the way out.
// The redial rides the dial form like every click-to-dial button, so the
// dial gate, the typed-number check and the latency t0 apply to it
// exactly as to a hand-typed dial. Close is pure DOM removal PLUS a
// re-dispatch — a bare remove() would strand the live-call badge and the
// CRM context slot on a call the shell can no longer see. Both flush an
// unsaved note tail first (hand-written content is never silently
// expunged).
/** @param {HTMLElement} card @param {IslandCallEntry} entry @returns {HTMLDivElement} */
export function endedActions(card, entry) {
  const row = document.createElement("div");
  row.className = "wp-ended-actions";
  /** @type {Array<[string, string, () => void]>} */
  const buttons = [
    [
      "primary wp-call-redial",
      t(entry.direction === "out" ? "callAgain" : "callBack"),
      () => {
        dismissEndedCard(card);
        dialFromUi(entry.target);
      },
    ],
    ["ghost close-ended-btn", t("close"), () => dismissEndedCard(card)],
  ];
  for (const [className, label, onClick] of buttons) {
    const button = document.createElement("button");
    button.type = "button";
    button.className = className;
    button.textContent = label;
    button.addEventListener("click", onClick);
    row.append(button);
  }
  return row;
}

/** @param {HTMLElement} card */
function dismissEndedCard(card) {
  // A note typed in the last 250ms has not flown yet — flush the
  // autosave tail BEFORE the editor's DOM goes away.
  flushPendingCallNotes();
  card.remove();
  document.dispatchEvent(new CustomEvent("wp:calls-changed"));
}

// summarizeButton is the ended card's one AI affordance: the ask is
// idempotent server-side, the busy state disables the row (a double
// click must not double-speak), and every settle is honest — success
// and duplicates point at Messages (nav nudge), a failure returns the
// SETTLED retryable state with the reason as a toast.
/** @param {string} id @returns {HTMLButtonElement} */
export function summarizeButton(id) {
  const btn = document.createElement("button");
  btn.className = "ghost summarize-btn";
  btn.textContent = t("summarizeDraft");
  btn.addEventListener("click", () => summarizeCall(id, btn));
  return btn;
}

/** @param {string} id @param {HTMLButtonElement} btn @returns {Promise<void>} */
async function summarizeCall(id, btn) {
  btn.disabled = true;
  btn.textContent = t("summarizing");
  let status = 0;
  let duplicate = false;
  try {
    const res = await authedFetch(
      `/api/calls/${encodeURIComponent(id)}/summary-draft`,
      { method: "POST" },
    );
    status = res.status;
    if (res.ok) {
      const body = await res.json().catch(() => ({}));
      duplicate = body.duplicate === true;
    }
  } catch {
    status = 0;
  }
  if (status === 200) {
    announce(duplicate ? t("summarizeDuplicate") : t("summarizeReady"), "ok");
    document.dispatchEvent(new CustomEvent("wp:drafts-changed"));
    btn.textContent = t("summarizeSettled");
    return;
  }
  btn.disabled = false;
  btn.textContent = t("summarizeDraft");
  if (status === 404) announce(t("summarizeNoTranscript"), "warn");
  else if (status === 0) announce(t("summarizeOffline"), "warn");
  else announce(t("summarizeFailed"), "error");
}

// dispatchAutoReview fires the AUTOMATIC review ask once per settle
// (issue #8): the server detaches the job and answers 202 — duplicate
// names the idem replay when the manual button won the race, or the
// job is already running. The button is the status surface: queued
// text while accepted, back to the manual affordance on failure (the
// failure is the server's too — the job audited and stayed retryable).
/** @param {string} id @param {HTMLButtonElement} btn @returns {Promise<void>} */
export async function dispatchAutoReview(id, btn) {
  btn.disabled = true;
  btn.textContent = t("summarizing");
  let status = 0;
  let duplicate = false;
  try {
    const res = await authedFetch(
      `/api/calls/${encodeURIComponent(id)}/review`,
      {
        method: "POST",
      },
    );
    status = res.status;
    if (res.ok) {
      const body = await res.json().catch(() => ({}));
      duplicate = body.duplicate === true;
    }
  } catch {
    status = 0;
  }
  if (status === 202) {
    // A duplicate replay means the job was already queued (or the manual
    // button won the race): say so instead of pretending it just started.
    const label = t(duplicate ? "summarizeDuplicate" : "reviewQueued");
    announce(label, "ok");
    btn.textContent = label;
    return;
  }
  btn.disabled = false;
  btn.textContent = t("summarizeDraft");
  if (status === 404) announce(t("summarizeNoTranscript"), "warn");
  else if (status === 0) announce(t("summarizeOffline"), "warn");
  else announce(t("summarizeFailed"), "error");
}
