// Calls: the session table, call cards, hold/focus/mute, blind and
// attended transfer, DTMF, hangup and outgoing dialing.
//
// Transfer: FreeSWITCH executes the actual transfer server-side on the
// REFER (the REFERing party's partner leg is re-routed through the
// dialplan on blind; the two existing calls are bridged on attended via
// Replaces) — the browser only sends REFER and waits for the NOTIFY
// sipfrag verdict.

import {
  callKey,
  callerAvatar,
  callerIdentity,
  callIcon,
  relabelKey,
  setPressed,
} from "./callui.js";
import {
  resumeAudio,
  ringbackStart,
  ringbackStop,
  ringToneStop,
  watchRemoteAudio,
} from "./audio.js";
import {
  asrEnabled,
  asrLocality,
  agentEnabled,
  callerDisplay,
  crmEnabled,
  metricsBeacon,
  sipDomain,
} from "./config.js";
import {
  agoLabel,
  consultDialGate,
  cooldownRemainder,
  overrideDialGate,
  refreshDialSlots,
} from "./dialgate.js";
import { hdVoiceModifier } from "./hdvoice.js";
import { getLang, t } from "./i18n.js";
import { sendLatencyBeacon } from "./latency.js";
import { releaseWarmMic, warmMic } from "./mic.js";
import {
  hangupCauseExplanation,
  recordCrmCall,
  recordHistory,
  refreshServerHistory,
  scheduleVoicemailRefresh,
  shownHangupCause,
} from "./panels.js";
import { restoreTitle, titleFlashStop } from "./notify.js";
import {
  callOutcome,
  dispatchAutoReview,
  dispositionRow,
  endedActions,
  noteRow,
  q850CauseOf,
  showEndedReason,
  summarizeButton,
} from "./postcall.js";
import { inviteVerdict } from "./sipverdict.js";
import { applyTransition, sessions, state, viewStateOf } from "./state.js";
import {
  CAPTION_LINE_CAP,
  callSegments,
  closeCallSegments,
  isTranscribing,
  pauseLiveTranscription,
  saveTranscriptSegment,
  startLiveTranscription,
  stopLiveTranscription,
  subscribeCallSegments,
} from "./transcribe.js";
import {
  announce,
  durationLabel,
  els,
  errorMessage,
  focusAfterReplace,
  hideIncomingBanner,
  log,
  renderIncomingSlots,
  setIncomingSlotActions,
  showDialError,
} from "./ui.js";

function outgoingCount() {
  let n = 0;
  sessions.forEach(({ session }) => {
    if (
      session instanceof SIP.Inviter &&
      session.state === SIP.SessionState.Establishing
    )
      n++;
  });
  return n;
}

// The media ask every dialog carries — one home for the dial and the
// answer: a voice-only stream plus the HD-voice description modifier
// (hdvoice.js), which sip.js applies to every offer and answer of the
// dialog, its own and the PBX's.
/** @returns {SipSessionMediaOptions} */
function sessionMediaOptions() {
  return {
    sessionDescriptionHandlerOptions: {
      constraints: { audio: true, video: false },
    },
    sessionDescriptionHandlerModifiers: [hdVoiceModifier],
  };
}

/** @param {string} id */
function attachRemoteAudio(id) {
  const entry = sessions.get(id);
  if (!entry || !entry.session.sessionDescriptionHandler) return;
  const pc = entry.session.sessionDescriptionHandler.peerConnection;
  const remoteStream = new MediaStream();
  pc.getReceivers().forEach((receiver) => {
    if (receiver.track) remoteStream.addTrack(receiver.track);
  });
  els.remoteAudio.srcObject = remoteStream;
  // Per-call volume (the dock's slider): the focused call's remembered
  // level rides every (re)attach — the shared element plays exactly one
  // call at a time (held calls carry no receiver audio).
  els.remoteAudio.volume = entry.volume ?? 1;
  els.remoteAudio.play().catch((err) => {
    log(`audio playback blocked: ${errorMessage(err)}`, "warn");
    announce(t("audioBlocked"), "warn");
  });
}

/**
 * setTracks flips one call's media directions through the 0.21 hold helpers.
 * Both flags are optional: a caller that only mutes passes `send` alone.
 * @param {IslandCallEntry} entry
 * @param {{recv?: boolean, send?: boolean}} tracks
 */
function setTracks(entry, { recv, send }) {
  const sdh = entry.session.sessionDescriptionHandler;
  if (!sdh) return;
  if (recv !== undefined && sdh.enableReceiverTracks)
    sdh.enableReceiverTracks(recv);
  if (send !== undefined && sdh.enableSenderTracks)
    sdh.enableSenderTracks(send);
}

/** @param {string} id @param {boolean} hold */
async function holdSession(id, hold) {
  const entry = sessions.get(id);
  if (!entry || entry.session.state !== SIP.SessionState.Established) return;
  // Mid-flight toggle: queue the latest wish (the honesty contract —
  // a focus preemption must never be lost), BEFORE the table gate.
  if (entry.holdPending) {
    entry.holdQueued = hold;
    return;
  }
  // The declarative gate (CALL_TRANSITIONS): asking for the state you
  // already have (hold from active-hold, resume from active) is simply
  // illegal in the table — one rule, no re-derived guards. A genuinely
  // illegal move from any other state would land here too: logged and
  // kept, never rendered.
  const to = hold ? "holding" : "resuming";
  const move = applyTransition(viewStateOf(entry), to);
  if (!move.changed) return;
  entry.holdPending = hold ? "holding" : "resuming";
  renderCalls();
  // The verdict lane (sipverdict): the re-INVITE verdict — not the
  // send — settles the state. sip.js resolves invite() on SEND; a
  // bare await would flip `held` before any 200 OK and strand the
  // toggle on a refused re-INVITE with no error surface (the honesty
  // contract's oldest gap, closed 2026-11-11).
  try {
    const verdict = await inviteVerdict(entry.session);
    if (verdict === "accepted") {
      entry.held = hold;
      setTracks(entry, { recv: !hold, send: !hold && !entry.muted });
      // A held call carries no audio either way — pause the capture so
      // the provider never receives (and hallucinates on) silence.
      pauseLiveTranscription(id, hold);
      // M22: the SETTLED state is the announcement (the pending chip text
      // swaps silently) — the screen reader hears where the call landed.
      announce(t(hold ? "heldAnnounce" : "resumedAnnounce"), "info");
    } else {
      // Keep the prior settled state; the failed-toggle announce names
      // what happened (rejected / timed-out / send-failed all land here
      // with the honest reason, never a silent stranded `held`).
      log(`hold toggle ${verdict}`, "error");
      announce(t(hold ? "holdFailed" : "resumeFailed")(verdict), "error");
    }
  } finally {
    entry.holdPending = null;
    const queued = entry.holdQueued;
    entry.holdQueued = undefined;
    if (
      queued !== undefined &&
      queued !== entry.held &&
      entry.session.state === SIP.SessionState.Established
    ) {
      holdSession(id, queued);
    } else {
      renderCalls();
    }
  }
}

/** @param {string} id */
function focusSession(id) {
  if (!sessions.has(id)) return;
  state.focusedId = id;
  sessions.forEach((entry, otherId) => {
    if (otherId === id) {
      if (entry.held) holdSession(otherId, false);
    } else if (
      entry.session.state === SIP.SessionState.Established &&
      !entry.held
    ) {
      holdSession(otherId, true);
    }
  });
  attachRemoteAudio(id);
  renderCalls();
}

/** @param {string} id */
export function teardownSession(id) {
  const entry = sessions.get(id);
  if (!entry) return;
  stopLiveTranscription(id);
  if (entry.captionUnsub) entry.captionUnsub();
  if (entry.audioWatch) entry.audioWatch();
  closeCallSegments(id);
  // The call's undelivered transcript segments get one last flush
  // attempt before the entry goes away (the queue drains in the
  // background; a still-failing save stays logged, never blocking).
  flushTranscriptSaves(entry);
  if (entry.timer) clearInterval(entry.timer);
  // An instantly removed call takes its transfer follow-up with it; the
  // normal end path (settleEndedCall) deliberately keeps it.
  cancelTransferFollowup(id);
  if (entry.dom) entry.dom.remove();
  sessions.delete(id);
  if (state.focusedId === id) {
    const next = sessions.keys().next();
    state.focusedId = next.done ? null : next.value;
    if (state.focusedId) attachRemoteAudio(state.focusedId);
  }
  renderCalls();
}

// settleEndedCall is the NORMAL termination pipeline (transcription
// stops, queued segments flush, timers clear, the session-table entry
// goes exactly as teardownSession would) — but the card STAYS as a
// settled ended card: the post-call row replaces the live controls
// (the summarize affordance when the agent seam is on and the call
// actually carried media — only established calls have a transcript —
// plus Close always). Nothing reads the session map afterwards: the
// DOM outlives the call, the state does not. Error-path teardowns
// (failed setup, watchdog rebuilds) keep teardownSession's instant
// removal — a card for a call that never lived offers nothing.
/** @param {string} id */
export function settleEndedCall(id) {
  const entry = sessions.get(id);
  if (!entry) return;
  stopLiveTranscription(id);
  if (entry.captionUnsub) entry.captionUnsub();
  // The remote-audio watcher rides the LIVE stream (the audio-gap leg
  // of the latency beacon); the call is over, so it dies here rather
  // than polling a dead stream from the ended card (teardown would
  // dispose it too, but a settled card can outlive the session table
  // for a long time).
  if (entry.audioWatch) {
    entry.audioWatch();
    entry.audioWatch = undefined;
  }
  // The segment STORE dies with the live call (it feeds the next live
  // card's pre-render); the ended card's strip lines live in the DOM and
  // keep serving Copy/Clear after it. Closing, not clearing, is what
  // keeps a segment still in flight from resurrecting the entry.
  closeCallSegments(id);
  flushTranscriptSaves(entry);
  if (entry.timer) clearInterval(entry.timer);
  // The transfer follow-up is NOT cancelled here, on purpose: it watches
  // the leg the transfer CREATED, not this session, and this end (the BYE
  // that follows the NOTIFY) is what a completed blind transfer looks like.
  morphToEndedCard(id, entry);
  showEndedReason(id, entry);
  // The AUTOMATIC review (issue #8): a media call's settle dispatches
  // the review job server-side (202, detached, idempotent with the
  // manual button) — the operator stops clicking for the standard path.
  // The button is the status surface: queued while the job runs,
  // back to the manual affordance on failure. ASR gates this too: with
  // the transcript seam off no transcript can exist, so the ask would
  // only ever 404 (the summarize micro-cluster's hiding rule).
  if (agentEnabled && asrEnabled && entry.established) {
    const card = entry.dom;
    const summarizeBtn = /** @type {HTMLButtonElement | null} */ (
      card ? card.querySelector(".summarize-btn") : null
    );
    if (summarizeBtn) dispatchAutoReview(id, summarizeBtn);
  }
  sessions.delete(id);
  if (state.focusedId === id) {
    const next = sessions.keys().next();
    state.focusedId = next.done ? null : next.value;
    if (state.focusedId) attachRemoteAudio(state.focusedId);
  }
  renderCalls();
}

// morphToEndedCard turns one live call card into its settled ended
// shape: the ended state line, the post-call action row, and the
// wp-ended-card hook the stylesheet uses to mute the card.
/** @param {string} id @param {IslandCallEntry} entry */
function morphToEndedCard(id, entry) {
  const card = entry.dom;
  if (!card) return;
  card.classList.add("wp-ended-card");
  card.dataset.callId = id;
  const stateEl = card.querySelector(".call-state-text");
  // The outcome words (postcall.js callOutcome). A connected call is
  // final here; a call that never connected may not know its cause yet
  // (the library fires the cause delegate after the state change), so
  // showEndedReason writes the settled line one microtask later.
  if (stateEl) stateEl.textContent = callOutcome(entry).state;
  const controls = card.querySelector(".wp-call-controls");
  if (!controls) return;
  focusAfterReplace(
    controls,
    () =>
      /** @type {HTMLElement | null} */ (
        card.querySelector(".call-note-input") ||
          card.querySelector(".close-ended-btn")
      ),
    () => {
      controls.replaceChildren();
      // A call that never connected puts the call back FIRST: "no
      // answer" and "missed" end in a redial far more often than in a
      // note. A conversation that took place keeps the note on top and
      // the call back at the end.
      if (!entry.established) controls.append(endedActions(card, entry));
      controls.append(noteRow(id));
      if (crmEnabled) {
        controls.append(dispositionRow(id, entry));
      }
      // ASR gates the summarize row with the agent seam (see
      // settleEndedCall): no transcript seam, no transcript, no ask.
      if (agentEnabled && asrEnabled && entry.established) {
        controls.append(summarizeButton(id));
      }
      if (entry.established) controls.append(endedActions(card, entry));
    },
  );
}

// The island's own setup deadlines. sip.js 0.21 has no INVITE timeout
// in the browser, so without them a dead far end leaves the card
// "Calling" forever and the cause mapping never sees a cause at all.
//
//   NO_PROGRESS_MS — the far end gave no 180/183 at all. The INVITE is
//   cancelled and recorded as 408 (32s is Timer B's shape).
//   RING_CAP_MS — the far end IS ringing but nobody picks up. A ringing
//   call is the USER's to end (a phone keeps ringing while the caller
//   waits); the network's own no-answer timer normally ends it first.
//   This cap only makes sure "Ringing" can never last forever.
const NO_PROGRESS_MS = 32000;
const RING_CAP_MS = 300000;

export function teardownAll() {
  [...sessions.keys()].forEach(teardownSession);
  // A settled call is gone from the table, so a follow-up outlives the
  // loop above; the island is going away (sign-out) and takes it along.
  cancelTransferFollowup();
  state.focusedId = null;
  keypadOpen = false;
}

// liveStateLine derives the card/chip state line for one entry — the
// ONE derivation both surfaces read (the dock chip and the expanded
// card can never disagree about what a call is doing). Setup splits in
// two honest states (2026-12-02): "calling" is the INVITE on the wire
// with no 180 Ringing back yet; "ringing" means the far end's phone is
// actually ringing (onProgress). An accepted inbound call has no
// ringing phase on our side — it reads as ringing until media flows.
/**
 * @param {IslandCallEntry} entry
 * @returns {{dataState: IslandCallDockState, text: string}}
 */
function liveStateLine(entry) {
  const sessionState = entry.session.state;
  if (sessionState === SIP.SessionState.Established) {
    const dataState =
      entry.holdPending || (entry.held ? "held" : "established");
    const text = entry.transferring
      ? t("transferring")
      : entry.holdPending
        ? t(entry.holdPending === "holding" ? "callHolding" : "callResuming")
        : `${entry.held ? t("onHold") : t("inCall")} · ${durationLabel(entry.startedAt)}`;
    return { dataState, text };
  }
  if (sessionState === SIP.SessionState.Establishing) {
    // The clock starts with the dial: waiting is time, and a person
    // waiting for an answer wants to see it pass (tabular digits, the
    // same m:ss the connected line ticks).
    const waited = durationLabel(entry.dialedAt);
    if (entry.progress || entry.direction === "in") {
      return {
        dataState: "ringing",
        text: `${t("callProgress")} · ${waited}`,
      };
    }
    return { dataState: "calling", text: `${t("callDialing")} · ${waited}` };
  }
  return { dataState: "ending", text: t("ending") };
}

// The in-card sheet: one slot per card that hosts whichever tool is
// open — the keypad (#keypad, a served node with pinned ids, MOVED into
// the focused card so its listeners survive) or the transfer row. Only
// one tool is open at a time; the flag resets with the last call.
/** @type {boolean} */
let keypadOpen = false;

/**
 * The sheet slot of a card (absent only on a stub DOM, which then
 * degrades to the card itself).
 * @param {HTMLElement} card
 * @returns {HTMLElement}
 */
function sheetOf(card) {
  return (
    /** @type {HTMLElement | null} */ (card.querySelector(".wp-call-sheet")) ||
    card
  );
}

// --- the call dock (multi-call train) ---------------------------------------
//
// More than one live call collapses the cards into a dock: one chip per
// call (stable id wp-dock-chip-<callId>) plus ONE expanded card for the
// focused call. The chip click IS hold & take — focusSession holds the
// current call and resumes the target through the existing
// holdPending/holdQueued pending machine, so the swap stays honest (the
// UI shows the work; a mid-flight toggle queues, never lies).

/** @type {Map<string, HTMLDivElement>} */
const dockChips = new Map();
/** @type {HTMLDivElement | null} */
let dockEl = null;

function renderCallDock() {
  if (sessions.size < 2) {
    dockChips.forEach((chip) => chip.remove());
    dockChips.clear();
    if (dockEl) {
      dockEl.remove();
      dockEl = null;
    }
    return;
  }
  if (!dockEl) dockEl = createCallDock();
  // Bound once: the forEach callbacks below are closures, so the module-level
  // `let` does not stay narrowed inside them.
  const dock = dockEl;
  dockChips.forEach((chip, id) => {
    if (!sessions.has(id)) {
      chip.remove();
      dockChips.delete(id);
    }
  });
  sessions.forEach((entry, id) => {
    let chip = dockChips.get(id);
    if (!chip) {
      chip = buildDockChip(id, entry);
      dockChips.set(id, chip);
      dock.append(chip);
    }
    updateDockChip(chip, id, entry);
  });
}

/** @returns {HTMLDivElement} */
function createCallDock() {
  const dock = document.createElement("div");
  dock.id = "wp-call-dock";
  dock.className = "wp-call-dock";
  dock.setAttribute("role", "toolbar");
  dock.setAttribute("aria-label", t("dockLabel"));
  els.calls.prepend(dock);
  return dock;
}

/** @param {string} id @param {IslandCallEntry} entry @returns {HTMLDivElement} */
function buildDockChip(id, entry) {
  const chip = document.createElement("div");
  chip.className = "wp-dock-chip";
  chip.id = `wp-dock-chip-${id}`;
  chip.dataset.callId = id;
  chip.tabIndex = 0;
  chip.append(callerAvatar(entry.target), chipName(entry.target));
  const pill = document.createElement("span");
  pill.className = "wp-chip-pill";
  chip.append(pill);
  // The whole chip is the one-gesture hold & take: focus (hold current,
  // resume this one) lands where the user clicked.
  const take = () => focusSession(id);
  chip.addEventListener("click", take);
  chip.addEventListener("keydown", (event) => {
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      take();
    }
  });
  return chip;
}

/** @param {HTMLDivElement} chip @param {string} id @param {IslandCallEntry} entry */
function updateDockChip(chip, id, entry) {
  const { dataState, text } = liveStateLine(entry);
  chip.dataset.state = dataState;
  chip.classList.toggle("focused", id === state.focusedId);
  const pill = /** @type {HTMLElement} */ (chip.children[2]);
  pill.textContent = text;
}

/** @param {string} target @returns {HTMLSpanElement} */
function chipName(target) {
  const name = document.createElement("span");
  name.className = "wp-chip-name";
  name.textContent = callerDisplay(target);
  return name;
}

export function renderCalls() {
  renderCallDock();
  sessions.forEach((entry, id) => {
    if (!entry.dom) return;
    const { dataState, text } = liveStateLine(entry);
    const stateEl = /** @type {HTMLElement} */ (
      entry.dom.querySelector(".call-state-text")
    );
    stateEl.textContent = text;
    entry.dom.dataset.state = dataState;
    announceCallState(entry, dataState);
    entry.dom.classList.toggle("focused", id === state.focusedId);
    // Dock mode: the chips carry the other calls; only the focused call
    // keeps its expanded card. A single call renders the plain card.
    entry.dom.hidden = sessions.size > 1 && id !== state.focusedId;
    const holdBtn = /** @type {HTMLButtonElement} */ (
      entry.dom.querySelector(".hold-btn")
    );
    holdBtn.disabled = Boolean(entry.holdPending);
    const settled = entry.held ? "held" : "active";
    relabelKey(
      holdBtn,
      entry.holdPending
        ? t(entry.holdPending === "holding" ? "callHolding" : "callResuming")
        : entry.held
          ? t("resume")
          : t("hold"),
      entry.holdPending ? "" : entry.held ? "play" : "pause",
    );
    setPressed(holdBtn, settled === "held");
    const muteBtn = /** @type {HTMLButtonElement} */ (
      entry.dom.querySelector(".mute-btn")
    );
    relabelKey(muteBtn, entry.muted ? t("unmute") : t("mute"), "mic");
    setPressed(muteBtn, entry.muted);
    const endBtn = /** @type {HTMLElement | null} */ (
      entry.dom.querySelector(".hangup-btn")
    );
    if (endBtn) relabelKey(endBtn, t("end"), "phone", "wp-call-ic-hangup");
    const slider = /** @type {HTMLInputElement | null} */ (
      entry.dom.querySelector(".volume-slider")
    );
    if (slider) slider.value = String(Math.round((entry.volume ?? 1) * 100));
    const transcribeBtn = /** @type {HTMLElement | null} */ (
      entry.dom.querySelector(".transcribe-btn")
    );
    if (transcribeBtn)
      transcribeBtn.textContent = isTranscribing(id)
        ? t("transcribeStop")
        : t("transcribe");
    const savedEl = entry.dom.querySelector(".call-transcript-saved");
    if (savedEl && entry.transcriptSaved) {
      savedEl.textContent = t("transcriptSavedToHistory")(
        entry.transcriptSaved,
      );
    }
  });
  const focused = state.focusedId ? sessions.get(state.focusedId) : undefined;
  const mediaUp = Boolean(
    focused && focused.session.state === SIP.SessionState.Established,
  );
  const keypadBtn = /** @type {HTMLElement | null} */ (
    focused && focused.dom.querySelector(".keypad-btn")
  );
  if (keypadBtn) setPressed(keypadBtn, keypadOpen);
  // The keypad is a sheet in the focused card while a call carries media
  // AND the owner opened it; everywhere else it lives at home, visible,
  // where its keys compose the destination field (the pre-call pad —
  // keypad.js branches the key clicks by this DOM position). The MOVE
  // (not a copy) keeps the served node's pinned ids and its listeners;
  // with no card wanting it, it goes back home (never orphaned inside a
  // torn-down card), and the DTMF trail it may carry fades there.
  if (mediaUp && keypadOpen && focused) {
    sheetOf(focused.dom).append(els.keypad);
  } else {
    if (!mediaUp) keypadOpen = false;
    if (els.keypad.parentElement !== els.calls) els.calls.append(els.keypad);
    const trail = document.getElementById("wp-tones");
    if (trail) trail.hidden = true;
  }
  els.keypad.hidden = false;
  // ice.js listens for this (calls and ice never import each other —
  // the module-graph invariant the arch test enforces).
  document.dispatchEvent(new CustomEvent("wp:calls-changed"));
  if (outgoingCount() === 0) ringbackStop();
  renderInCallTitle();
}

// M18: the tab title carries the live call — "what is my phone doing"
// is answerable from any other tab. The 1s render tick IS the clock
// (mm:ss from the oldest established call's start). An outbound call
// that is still waiting for an answer holds the title with the same
// line its card shows ("● Ringing · 0:23"): a person who tabs away while
// the phone rings still sees the time pass. notify.js's ring flash owns
// an INCOMING call's title, so inbound calls stay out of this; the title
// is handed back when the last call ends.
let inCallTitle = false;
function renderInCallTitle() {
  /** @type {IslandCallEntry | undefined} */
  let oldest;
  /** @type {IslandCallEntry | undefined} */
  let waiting;
  sessions.forEach((entry) => {
    if (
      entry.session.state === SIP.SessionState.Established &&
      (!oldest || entry.startedAt < oldest.startedAt)
    ) {
      oldest = entry;
    }
    if (
      entry.direction === "out" &&
      entry.session.state === SIP.SessionState.Establishing &&
      (!waiting || entry.dialedAt < waiting.dialedAt)
    ) {
      waiting = entry;
    }
  });
  if (oldest) {
    document.title = `● ${t("inCall")} · ${durationLabel(oldest.startedAt)}`;
    inCallTitle = true;
  } else if (waiting) {
    document.title = `● ${liveStateLine(waiting).text}`;
    inCallTitle = true;
  } else if (inCallTitle) {
    restoreTitle();
    inCallTitle = false;
  }
}

// M17: closing the tab mid-call hangs up silently — make the browser
// ask first. A live call is the only reason; closing an idle phone
// must never nag.
window.addEventListener("beforeunload", (event) => {
  if (sessions.size > 0) {
    event.preventDefault();
    event.returnValue = "";
  }
});

// announceCallState speaks only state TRANSITIONS through the toast
// live region: the state text itself swaps silently, and once
// established it ticks once per second — announcing those would be
// noise, not signal (screen readers get ringing/connected/ended as
// discrete events instead).
/** @param {IslandCallEntry} entry @param {IslandCallDockState} dataState */
function announceCallState(entry, dataState) {
  if (entry.announcedState === dataState) return;
  entry.announcedState = dataState;
  if (dataState === "ringing") {
    announce(t("callRinging")(entry.target), "info");
  } else if (dataState === "established") {
    announce(t("callEstablished")(entry.target), "ok");
  } else if (dataState === "ending") {
    announce(t("callEnded")(entry.target), "info");
  }
}

/**
 * The call card (2026-12-02 rebuild): a header that says WHO (the
 * shell's avatar grammar, the contact name over the number, the
 * direction glyph), one state line, icon keys with labels, a sheet slot
 * for the in-call tools, and a quiet footer for the per-call volume.
 * Every hook class the tests and the ended-card morph read is kept.
 * @param {string} id @param {string} target @returns {HTMLDivElement}
 */
function addCallCard(id, target) {
  const card = document.createElement("div");
  card.className = "call-card";
  // The remote party as data, not just text: the shell reads it to fetch
  // the live call's CRM context beside the island (issue #10). The shell
  // owns that fetch on purpose — it must work when the island scripts
  // fail, and a data attribute is the one channel both sides share
  // without importing each other.
  card.dataset.remote = target;
  const { name, number } = callerIdentity(target);

  const head = document.createElement("div");
  head.className = "wp-call-head";
  head.append(callerAvatar(target));
  const ident = document.createElement("div");
  ident.className = "wp-call-ident";
  const nameEl = document.createElement("span");
  nameEl.className = "wp-call-name";
  nameEl.textContent = name || number;
  ident.append(nameEl);
  if (name) {
    const numberEl = document.createElement("span");
    numberEl.className = "wp-call-number wp-call-target";
    numberEl.textContent = number;
    ident.append(numberEl);
  } else {
    nameEl.classList.add("wp-call-target");
  }
  const direction = document.createElement("span");
  direction.className = "wp-call-dir";
  direction.append(callIcon("phone"));
  head.append(ident, direction);

  const state = document.createElement("div");
  state.className = "wp-call-state";
  const stateEl = document.createElement("span");
  stateEl.className = "call-state-text";
  stateEl.textContent = t("calling");
  state.append(stateEl);

  const controls = document.createElement("div");
  controls.className = "wp-call-controls";
  /**
   * A text-only key (the transcript tools): no glyph, the shell's mini.
   * @param {string} label
   * @param {string} cls
   * @param {(event: MouseEvent) => void} onClick
   * @returns {HTMLButtonElement}
   */
  const mkBtn = (label, cls, onClick) => {
    const b = document.createElement("button");
    b.type = "button";
    b.textContent = label;
    b.className = `wp-mini ${cls}`;
    b.addEventListener("click", onClick);
    return b;
  };
  controls.append(
    callKey({
      icon: "mic",
      cls: "mute-btn",
      label: t("mute"),
      onClick: () => {
        const entry = sessions.get(id);
        if (!entry) return;
        entry.muted = !entry.muted;
        setTracks(entry, { send: !entry.held && !entry.muted });
        // M22: the settled mute state announces — the button label swap
        // is silent by design (announceCallState owns transitions).
        announce(t(entry.muted ? "mutedAnnounce" : "unmutedAnnounce"), "info");
        renderCalls();
      },
    }),
    callKey({
      icon: "keypad",
      cls: "keypad-btn",
      label: t("keypad"),
      onClick: () => toggleKeypad(card),
    }),
    callKey({
      icon: "forward",
      cls: "transfer-btn",
      label: t("transfer"),
      onClick: () => toggleTransferRow(card, id),
    }),
    callKey({
      icon: "pause",
      cls: "hold-btn",
      label: t("hold"),
      onClick: () => {
        const entry = sessions.get(id);
        if (entry) holdSession(id, !entry.held);
      },
    }),
    callKey({
      icon: "phone",
      iconClass: "wp-call-ic-hangup",
      cls: "hangup-btn wp-call-end",
      label: t("end"),
      onClick: () => hangup(id),
    }),
  );
  const sheet = document.createElement("div");
  sheet.className = "wp-call-sheet";
  // Per-call volume (multi-call train): the focused call's slider
  // drives the shared remote-audio element directly and is remembered
  // per entry, so switching back to a call restores its level. It sits
  // in the quiet footer, not among the keys.
  const foot = document.createElement("div");
  foot.className = "wp-call-foot";
  foot.append(callIcon("speaker"));
  const volume = document.createElement("input");
  volume.type = "range";
  volume.className = "volume-slider";
  volume.min = "0";
  volume.max = "100";
  volume.value = "100";
  volume.setAttribute("aria-label", t("volume"));
  volume.addEventListener("input", () => {
    const entry = sessions.get(id);
    if (!entry) return;
    entry.volume = Number(volume.value) / 100;
    els.remoteAudio.volume = entry.volume;
  });
  foot.append(volume);
  // Live captions (only when the ASR seam is configured): the strip is
  // the line-based reading surface under the card (last CAPTION_LINE_CAP
  // segments, aria-hidden — the polite announce path already speaks each
  // segment; the strip must not double-speak), with a config-honest
  // locality chip naming where the audio is processed. The inner
  // .call-transcript node stays the copy/clear surface.
  const transcript = document.createElement("div");
  transcript.className = "call-transcript";
  transcript.id = `call-transcript-${id}`;
  card.append(head, state, controls, sheet, foot);
  if (asrEnabled) {
    const strip = document.createElement("div");
    strip.className = "wp-captions";
    strip.id = `wp-captions-${id}`;
    strip.setAttribute("aria-hidden", "true");
    const captionsHead = document.createElement("div");
    captionsHead.className = "wp-captions-head";
    const title = document.createElement("span");
    title.className = "wp-captions-title";
    title.textContent = t("captionsTitle");
    captionsHead.append(title);
    if (asrLocality) {
      const locality = document.createElement("span");
      locality.className = "wp-captions-locality";
      locality.textContent = t(
        asrLocality === "local" ? "captionsLocal" : "captionsRemote",
      );
      captionsHead.append(locality);
    }
    // The transcript tools live ON the strip they act on. They used to
    // sit in the key row, where their text widths starved the five icon
    // keys (flex-basis 0) down to zero width whenever the seam was on
    // (the 2026-12-02 ui-capture call-state pass caught it).
    const actions = document.createElement("span");
    actions.className = "wp-captions-actions";
    actions.append(
      mkBtn(t("transcribe"), "transcribe-btn", () =>
        toggleTranscription(id, transcript),
      ),
      mkBtn(t("copyTranscript"), "copy-transcript-btn", () =>
        copyCardTranscript(transcript),
      ),
      mkBtn(t("clearTranscript"), "clear-transcript-btn", () =>
        clearCardTranscript(transcript),
      ),
    );
    captionsHead.append(actions);
    strip.append(captionsHead, transcript);
    card.append(strip);
    for (const line of callSegments(id)) appendTranscript(transcript, line);
  } else {
    card.append(transcript);
  }
  if (asrEnabled) {
    const saved = document.createElement("div");
    saved.className = "call-transcript-saved";
    saved.hidden = true;
    card.append(saved);
  }
  els.calls.append(card);
  return card;
}

// The keypad opens as a sheet inside its own card (one tool at a time:
// opening it closes a transfer row on the same card).
/** @param {HTMLElement} card */
function toggleKeypad(card) {
  const row = card.querySelector(".transfer-row");
  if (row) row.remove();
  keypadOpen = !keypadOpen;
  renderCalls();
}

// toggleTranscription starts or stops live-call transcription for one
// call. Starting reports each segment's text through onCallTranscript;
// when the browser cannot capture (no MediaRecorder/AudioContext, or no
// media yet) the transcript shows an honest "unsupported" notice instead
// of a silent dead button.
/** @param {string} id @param {HTMLElement} target */
function toggleTranscription(id, target) {
  const entry = sessions.get(id);
  if (!entry) return;
  if (isTranscribing(id)) {
    stopLiveTranscription(id);
    announce(t("transcribeStopped"), "info");
  } else if (!startCallTranscription(id, entry)) {
    target.textContent = t("transcribeUnsupported");
  }
  renderCalls();
}

// startCallTranscription is the ONE start path (auto-start on connect
// and the manual toggle both ride it): it wires segment text to
// onCallTranscript and passes the UI language as the provider hint.
/** @param {string} id @param {IslandCallEntry} entry @returns {boolean} */
function startCallTranscription(id, entry) {
  return startLiveTranscription(
    id,
    entry,
    (text, capturedAt) => onCallTranscript(id, entry, text, capturedAt),
    {
      language: getLang(),
    },
  );
}

// ensureTranscription is the auto-start hook: transcription begins by
// itself when the ASR seam is on (owner decision 2026-10-07) — the
// button remains the honest manual override. An honest notice replaces
// a silent failure to start.
/** @param {string} id @param {IslandCallEntry} entry */
function ensureTranscription(id, entry) {
  if (!asrEnabled) return;
  const target = entry.dom && entry.dom.querySelector(".call-transcript");
  if (!target || isTranscribing(id)) return;
  if (startCallTranscription(id, entry)) {
    announce(t("transcribeStarted"), "info");
    renderCalls();
  } else {
    target.textContent = t("transcribeUnsupported");
  }
}

// onCallTranscript is the per-segment sink: the screen reader hears the
// delta (polite — this IS the product for them), and the segment goes
// through the per-call save queue (a failed save costs the LATER
// re-read, never the live card). The strip renders via the
// transcribe.js segment subscription — this path never touches the DOM
// (one renderer per surface).
/**
 * @param {string} id
 * @param {IslandCallEntry} entry
 * @param {string} text
 * @param {number} capturedAt
 */
function onCallTranscript(id, entry, text, capturedAt) {
  // A segment that lands after the call settled still saves (the audio
  // was heard, and the durable History row wants the tail), but it must
  // not announce a caption for a call the operator already hung up.
  if (sessions.get(id) === entry) announce(clipForAnnounce(text), "info");
  queueTranscriptSave(entry, {
    callId: id,
    direction: entry.session instanceof SIP.Inviter ? "out" : "in",
    remote: entry.target,
    // The segment's honest capture stamp (when its audio window closed),
    // not the call start every segment used to share — the wire contract
    // says "segment start" and History renders it as one. The >0 guard
    // keeps stub-produced segments (no stamp) at the old fallback.
    startedAt: capturedAt > 0 ? capturedAt : entry.startedAt,
    text,
  });
}

// The save queue bounds what a flaky network can eat: failed segments
// stay queued (order preserved, cap 50 per call, drop-oldest) and flush
// one-at-a-time on the next successful save — and once more when the
// call ends. No timer: the queue is honest about being best-effort, and
// the once-per-call warn toast keeps the operator informed without
// nagging at the ~15 segments/minute cadence.
const TRANSCRIPT_SAVE_QUEUE_CAP = 50;

/** @param {IslandCallEntry} entry @param {IslandTranscriptSegment} segment */
function queueTranscriptSave(entry, segment) {
  const queue = (entry.transcriptSaveQueue ??= []);
  queue.push(segment);
  if (queue.length > TRANSCRIPT_SAVE_QUEUE_CAP) {
    queue.shift();
  }
  flushTranscriptSaves(entry);
}

/** @param {IslandCallEntry} entry */
function flushTranscriptSaves(entry) {
  if (entry.transcriptSaveFlushing || !entry.transcriptSaveQueue?.length)
    return;
  entry.transcriptSaveFlushing = true;
  const queue = /** @type {IslandTranscriptSegment[]} */ (
    entry.transcriptSaveQueue
  );
  saveTranscriptSegment(queue[0])
    .then(() => {
      queue.shift();
      entry.transcriptSaved = (entry.transcriptSaved || 0) + 1;
      entry.transcriptSaveFlushing = false;
      showTranscriptSaved(entry);
      flushTranscriptSaves(entry);
    })
    .catch((err) => {
      entry.transcriptSaveFlushing = false;
      log(`transcript save failed: ${errorMessage(err)}`, "warn");
      if (!entry.transcriptSaveWarned) {
        entry.transcriptSaveWarned = true;
        announce(t("transcriptSaveFailed")(errorMessage(err)), "warn");
      }
    });
}

// showTranscriptSaved is the #13 discoverability affordance: a CONFIRMED
// save surfaces a persistent "saved to History" count on the card and
// announces once per call — the live transcript must not read as a
// card-only artifact that vanishes on hangup.
/** @param {IslandCallEntry} entry */
function showTranscriptSaved(entry) {
  const marker = /** @type {HTMLElement | null} */ (
    entry.dom && entry.dom.querySelector(".call-transcript-saved")
  );
  if (marker) {
    marker.textContent = t("transcriptSavedToHistory")(entry.transcriptSaved);
    marker.hidden = false;
  }
  if (!entry.transcriptSavedAnnounced) {
    entry.transcriptSavedAnnounced = true;
    announce(t("transcriptSavedToHistory")(entry.transcriptSaved), "info");
  }
}

// clipForAnnounce bounds what the live region reads per segment: a
// full paragraph would jam the SR queue at the ~15 segments/minute cadence.
/** @param {string} text @returns {string} */
function clipForAnnounce(text) {
  const clipped = text.length > 140 ? `${text.slice(0, 139)}…` : text;
  return t("transcriptDelta")(clipped);
}

// The live card's DOM cap (multi-call train): the transcript renders as
// bounded LINE divs (CAPTION_LINE_CAP, scalar-bounded like the server
// store cap) — a marathon call cannot grow the strip. The durable whole
// lives server-side (History) regardless.
/** @param {HTMLElement} target @param {string} text */
function appendTranscript(target, text) {
  if (!text) return;
  const line = document.createElement("div");
  line.className = "wp-caption-line";
  line.textContent = text;
  target.append(line);
  while (target.children.length > CAPTION_LINE_CAP) target.firstChild?.remove();
  target.scrollTop = target.scrollHeight;
}

// clearCardTranscript is the per-call clear affordance (#39): the live
// card is presentation only — clearing it never touches the stored
// History transcript (nor the per-call segment log), and the announce
// says exactly that scope.
/** @param {HTMLElement} target */
function clearCardTranscript(target) {
  if (!target.children.length && !target.textContent) {
    announce(t("transcribeEmpty"), "warn");
    return;
  }
  target.replaceChildren();
  announce(t("transcriptCleared"), "info");
}

// transcriptText reads the call's words for the clipboard: the line
// divs join with spaces (the browser DOM would concatenate bare); a
// plain text node (the unsupported notice) passes through.
/** @param {HTMLElement} target @returns {string} */
function transcriptText(target) {
  if (!target.children.length) return (target.textContent || "").trim();
  return Array.from(target.children, (line) => line.textContent)
    .join(" ")
    .trim();
}

// copyCardTranscript puts the card's accumulated transcript on the
// clipboard (secure context — the stack fronts TLS). Honest feedback
// either way: an empty transcript announces that instead of copying
// nothing, a missing clipboard API announces the manual fallback.
/** @param {HTMLElement} target */
function copyCardTranscript(target) {
  const text = transcriptText(target);
  if (!text) {
    announce(t("transcribeEmpty"), "warn");
    return;
  }
  const clip = navigator.clipboard;
  if (!clip || !clip.writeText) {
    announce(t("copyFailed"), "warn");
    return;
  }
  clip.writeText(text).then(
    () => announce(t("copied"), "info"),
    () => announce(t("copyFailed"), "warn"),
  );
}

// Transfer row: inline destination input with blind/attended actions.
// Returns the open row (null = the toggle closed an existing one).
/** @param {HTMLElement} card @param {string} id @returns {HTMLElement | null} */
export function toggleTransferRow(card, id) {
  const existing = card.querySelector(".transfer-row");
  if (existing) {
    existing.remove();
    return null;
  }
  const row = document.createElement("div");
  row.className = "transfer-row";
  keypadOpen = false;
  const label = document.createElement("label");
  label.className = "wp-transfer-label";
  label.textContent = t("transferPrompt");
  const input = document.createElement("input");
  input.type = "tel";
  input.inputMode = "tel";
  input.placeholder = t("transferPrompt");
  input.className = "transfer-dest";
  input.setAttribute("aria-label", t("transferPrompt"));
  label.append(input);
  const blind = document.createElement("button");
  blind.type = "button";
  blind.className = "wp-mini wp-primary transfer-blind";
  blind.textContent = t("transferBlind");
  const attended = document.createElement("button");
  attended.type = "button";
  attended.className = "wp-mini transfer-attended";
  attended.textContent = t("transferAttended");
  blind.addEventListener("click", () => {
    const dest = input.value.trim();
    if (dest) {
      blindTransfer(id, dest);
    } else {
      // M24: an empty destination is a mistake to correct, not a no-op
      // to swallow — the row stays open for editing.
      announce(t("transferEmpty"), "warn");
    }
  });
  attended.addEventListener("click", () => attendedTransfer(id));
  input.addEventListener("keydown", (event) => {
    if (event.key === "Escape") row.remove();
  });
  row.append(label, blind, attended);
  sheetOf(card).append(row);
  renderCalls();
  input.focus();
  return row;
}

// --- the transferred leg's follow-up -----------------------------------------
//
// A 2xx NOTIFY says the network TOOK the transfer; the leg it created
// has its own fate, and it can still die at a screened gateway seconds
// later (2026-12-28: a blind transfer to an external number whose CDR
// read CALL_REJECTED 25 s after the transfer). The island never holds
// that leg, but the server's CDR history does: after a short grace the
// watch re-reads it through the ONE history fetch and looks for the
// newest row to the transfer target that started no earlier than the
// transfer. A non-normal hangup cause is worth a warn toast; a normal
// end ends the watch silently, and so does a last poll that saw no row.
// The last poll sits past the 25 s evidence above on purpose.
//
// One watch at a time (the newest transfer wins). It describes a leg the
// session table never held, so it OUTLIVES the transferor's own card
// settling (the BYE that follows the NOTIFY) and is cancelled by the
// island's teardown, by an instant teardown of its call, by a newer
// transfer, or by its own last poll.
const TRANSFER_FOLLOWUP_POLLS_MS = [8_000, 30_000];
// The PBX host stamps `start` on its own clock: a row that started up to
// this long "before" the transfer still counts as the transferred leg.
const TRANSFER_FOLLOWUP_SLACK_MS = 60_000;

/** The leg a blind transfer creates: its number and the REFER's moment. */
/** @typedef {{target: string, at: number}} TransferredLeg */

/**
 * The transfer a NOTIFY answers: the call that sent the REFER, plus for
 * a blind transfer the leg the REFER creates. An attended transfer
 * creates no new leg and carries the id alone.
 * @typedef {{id: string, leg?: TransferredLeg}} TransferSent
 */

/**
 * @typedef {object} TransferFollowup
 * @property {string} id The call that sent the REFER (its instant teardown cancels the watch).
 * @property {TransferredLeg} leg
 * @property {number} polls The polls that have run.
 * @property {ReturnType<typeof setTimeout> | null} timer The pending poll.
 */

/** @type {TransferFollowup | null} */
let transferFollowup = null;

/**
 * Cancels the watch of one call, or of every call when `id` is omitted.
 * @param {string} [id]
 * @returns {void}
 */
function cancelTransferFollowup(id) {
  if (!transferFollowup || (id !== undefined && transferFollowup.id !== id))
    return;
  if (transferFollowup.timer) clearTimeout(transferFollowup.timer);
  transferFollowup = null;
}

/**
 * Arms the next poll from the transfer moment, so a slow fetch never
 * pushes the schedule.
 * @param {TransferFollowup} watch
 * @returns {void}
 */
function scheduleTransferFollowup(watch) {
  const due = TRANSFER_FOLLOWUP_POLLS_MS[watch.polls];
  watch.timer = setTimeout(
    () => {
      watch.timer = null;
      pollTransferredLeg(watch);
    },
    Math.max(0, due - (Date.now() - watch.leg.at)),
  );
}

/**
 * @param {string} id
 * @param {TransferredLeg} leg
 * @returns {void}
 */
function startTransferFollowup(id, leg) {
  cancelTransferFollowup();
  transferFollowup = { id, leg, polls: 0, timer: null };
  scheduleTransferFollowup(transferFollowup);
}

/**
 * The newest history row of the leg a blind transfer created: the last
 * call to the transfer target that started no earlier than the transfer.
 * @param {IslandServerHistoryRow[] | null} rows
 * @param {TransferredLeg} leg
 * @returns {IslandServerHistoryRow | null}
 */
function transferredLegRow(rows, leg) {
  if (!rows) return null;
  /** @type {IslandServerHistoryRow | null} */
  let newest = null;
  let newestStarted = -Infinity;
  for (const row of rows) {
    if (row.destination_number !== leg.target) continue;
    // The CDR's start is "YYYY-MM-DD HH:MM:SS" on the PBX host's clock.
    // The ISO-shaped rewrite reads as local time everywhere (a date-time
    // without an offset is local time), and an unparsable stamp never
    // qualifies (NaN fails the comparison).
    const started = Date.parse(String(row.start || "").replace(" ", "T"));
    if (!(started >= leg.at - TRANSFER_FOLLOWUP_SLACK_MS)) continue;
    if (started > newestStarted) {
      newest = row;
      newestStarted = started;
    }
  }
  return newest;
}

/**
 * One poll: the history fetch, then the verdict on the transferred leg.
 * @param {TransferFollowup} watch
 * @returns {Promise<void>}
 */
async function pollTransferredLeg(watch) {
  const rows = await refreshServerHistory();
  // The watch may have been cancelled while the fetch was in flight (a
  // teardown, a newer transfer): its verdict then belongs to no one.
  if (transferFollowup !== watch) return;
  watch.polls++;
  // Never a card stuck on "transferring": the leg is normally gone by
  // this poll; one that lingers is an ordinary established call again.
  const entry = sessions.get(watch.id);
  if (entry?.transferring) {
    entry.transferring = false;
    renderCalls();
  }
  const row = transferredLegRow(rows, watch.leg);
  if (row) {
    const cause = shownHangupCause(row);
    if (cause) {
      // An explanation the island does not have is the token itself
      // (hangupCauseExplanation's fallback): it is said once, not twice.
      const explanation = hangupCauseExplanation(cause);
      const detail =
        explanation === cause ? cause : `${explanation} (${cause})`;
      log(t("transferFollowup")(watch.leg.target, detail), "warn");
      announce(t("transferFollowup")(watch.leg.target, detail), "warn");
    }
    cancelTransferFollowup();
    return;
  }
  if (watch.polls >= TRANSFER_FOLLOWUP_POLLS_MS.length) {
    cancelTransferFollowup();
    return;
  }
  scheduleTransferFollowup(watch);
}

/**
 * @param {SipNotification} notification
 * @param {TransferSent} [transfer] The transfer this NOTIFY answers.
 * @returns {void}
 */
function referOnNotify(notification, transfer) {
  const body = (notification.request && notification.request.body) || "";
  const status = body.match(/^SIP\/2\.0 (\d{3})/m);
  // accept() rejects only on prompt dismissal; the transfer verdict
  // below carries the user surface.
  notification.accept().catch(() => {
    // Prompt dismissal is the user's answer — the NOTIFY verdict below
    // is the surface, so the rejection itself is deliberately unobserved.
  });
  const entry = transfer && sessions.get(transfer.id);
  if (status && /^2/.test(status[1])) {
    log(t("transferComplete"));
    announce(t("transferComplete"), "ok");
    if (transfer?.leg) startTransferFollowup(transfer.id, transfer.leg);
    return;
  }
  const detail = status ? status[1] : "no final NOTIFY";
  log(t("transferFailed")(detail), "error");
  announce(t("transferFailed")(detail), "error");
  // A refused transfer leaves the call in place (the network bridges the
  // far end back): the card is the live call again, never "transferring".
  if (entry) {
    entry.transferring = false;
    renderCalls();
  }
}

/** @param {string} id @param {string} destination @returns {Promise<void>} */
async function blindTransfer(id, destination) {
  const entry = sessions.get(id);
  if (!entry || entry.session.state !== SIP.SessionState.Established) return;
  const target = destination.replace(/[^\d+*#a-zA-Z]/g, "");
  const uri = SIP.UserAgent.makeURI(`sip:${target}@${sipDomain}`);
  if (!uri) {
    log(t("transferFailed")("bad destination"), "error");
    announce(t("transferFailed")("bad destination"), "error");
    return;
  }
  entry.transferring = true;
  renderCalls();
  // The leg the network creates starts with this REFER: its number and
  // this moment are what the follow-up looks for in the history.
  const transfer = {
    id,
    leg: { target, at: Date.now() },
  };
  try {
    await entry.session.refer(uri, {
      onNotify: (notification) => referOnNotify(notification, transfer),
    });
    log(`blind transfer ${entry.target} → ${target} sent`);
  } catch (err) {
    entry.transferring = false;
    log(t("transferFailed")(errorMessage(err)), "error");
    announce(t("transferFailed")(errorMessage(err)), "error");
    renderCalls();
  }
}

/** @param {string} id @returns {Promise<void>} */
async function attendedTransfer(id) {
  const entry = sessions.get(id);
  if (!entry || entry.session.state !== SIP.SessionState.Established) return;
  // The other ESTABLISHED call is the consult leg; Replaces points at
  // its dialog so the network bridges the two far ends.
  /** @type {IslandCallEntry | null} */
  let partner = null;
  sessions.forEach((other, otherId) => {
    if (
      otherId !== id &&
      other.session.state === SIP.SessionState.Established &&
      !other.transferring
    )
      partner = other;
  });
  // The forEach above ran in a closure, so TypeScript still sees the
  // initializer (`null`) here — the cast names what the closure wrote.
  const other = /** @type {IslandCallEntry | null} */ (partner);
  if (!other) {
    // Names the Attended button by its own label, in the UI language.
    const nextStep = t("transferNoPartner")(t("transferAttended"));
    log(nextStep, "warn");
    announce(nextStep, "warn");
    return;
  }
  entry.transferring = true;
  renderCalls();
  try {
    await entry.session.refer(other.session, {
      onNotify: (notification) => referOnNotify(notification, { id }),
    });
    log(`attended transfer ${entry.target} ↔ ${other.target} sent`);
  } catch (err) {
    entry.transferring = false;
    log(t("transferFailed")(errorMessage(err)), "error");
    announce(t("transferFailed")(errorMessage(err)), "error");
    renderCalls();
  }
}

// Diagnostic handle: the E2E suite reads getStats() from these to
// prove real media flows (bytes on the wire), not just signaling.
window.__pcs = window.__pcs || new Map();

/** @param {SipSession} newSession @param {string} target */
/**
 * The dial_to_audio beacon fires once, when all four legs have stamped.
 * @param {IslandCallEntry} entry
 * @returns {void}
 */
function sendDialLatency(entry) {
  const l = entry.latency;
  if (!l || l.beaconSent) return;
  if (!l.invitedAt || !l.establishedAt || !l.playingAt || !l.firstAudioAt)
    return;
  l.beaconSent = true;
  sendLatencyBeacon("dial_to_audio", {
    island_overhead: Math.max(0, l.invitedAt - l.t0),
    signaling: Math.max(0, l.establishedAt - l.invitedAt),
    media_attach: Math.max(0, l.playingAt - l.establishedAt),
    audio_gap: Math.max(0, l.firstAudioAt - l.playingAt),
  });
}

/**
 * Registers one session in the table and wires its lifecycle listeners.
 * @param {SipSession} newSession
 * @param {string} target
 * @param {{ latencyT0?: number }} [options] latencyT0 stamps the
 *   dial_to_audio interval's t0 (outbound dials only)
 * @returns {void}
 */
export function bindSession(newSession, target, options = {}) {
  newSession.stateChange.addListener((sessionState) => {
    if (sessionState === SIP.SessionState.Established) {
      const pc =
        newSession.sessionDescriptionHandler &&
        newSession.sessionDescriptionHandler.peerConnection;
      if (pc && window.__pcs) window.__pcs.set(newSession.id, pc);
    }
  });
  const id = newSession.id;
  /** @type {IslandCallEntry} */
  const entry = {
    session: newSession,
    target,
    held: false,
    holdPending: null,
    holdQueued: undefined,
    muted: false,
    established: false,
    direction: newSession instanceof SIP.Inviter ? "out" : "in",
    startedAt: Date.now(),
    dialedAt: Date.now(),
    timer: null,
    dom: addCallCard(id, target),
  };
  entry.dom.dataset.dir = entry.direction;
  // The outbound dial path carries the dial-press t0 (the measure-first
  // latency design); inbound calls get no interval — ring routing forks
  // the inbound shape and is out of the note's scope.
  if (typeof options.latencyT0 === "number") {
    entry.latency = {
      t0: options.latencyT0,
      invitedAt: 0,
      establishedAt: 0,
      playingAt: 0,
      firstAudioAt: 0,
      beaconSent: false,
    };
  }
  sessions.set(id, entry);
  // The 1s tick starts with the card, not with the connection: the
  // Calling and Ringing lines tick too (the settle clears it).
  entry.timer = setInterval(renderCalls, 1000);
  state.focusedId = state.focusedId || id;
  if (newSession instanceof SIP.Inviter) ringbackStart();
  // The caption strip rides the per-call segment subscription: new
  // segments render as bounded lines; the subscription dies with the
  // card (teardownSession unsubscribes and clears the log).
  if (asrEnabled) {
    const target = /** @type {HTMLElement | null} */ (
      entry.dom.querySelector(".call-transcript")
    );
    if (target) {
      entry.captionUnsub = subscribeCallSegments(id, (text) =>
        appendTranscript(target, text),
      );
    }
  }

  newSession.stateChange.addListener((sessionState) => {
    const live = sessions.get(id);
    if (!live) return;
    log(`call ${target} ${sessionState}`);
    // Emission through the declarative table (D-train): every sip.js
    // state arrival maps onto a view state and is legality-checked
    // against CALL_TRANSITIONS. A refused arrival (Established twice,
    // traffic after ended) is a wiring bug — logged loudly here, the
    // view-state derivation below stays single-sourced either way.
    /** @type {Partial<Record<SipSessionStateName, IslandCallViewState>>} */
    const sipToView = {
      [SIP.SessionState.Established]: "active",
      [SIP.SessionState.Terminating]: "ending",
      [SIP.SessionState.Terminated]: "ended",
    };
    const proposed = sipToView[sessionState];
    if (proposed) {
      const from = viewStateOf(live);
      if (from !== proposed) {
        const move = applyTransition(from, proposed);
        if (!move.changed) {
          log(
            `call ${target}: refused illegal view transition ${from} -> ${proposed} (${sessionState})`,
            "warn",
          );
        }
      }
    }
    if (sessionState === SIP.SessionState.Established) {
      live.established = true;
      live.startedAt = Date.now();
      if (live.latency) {
        live.latency.establishedAt = Date.now();
        // Media-attach leg: the first remote frame the shared element
        // actually schedules for playback (established alone means the
        // signaling succeeded, not that anything was heard).
        els.remoteAudio.addEventListener(
          "playing",
          () => {
            const current = sessions.get(id);
            if (!current || !current.latency || current.latency.playingAt)
              return;
            current.latency.playingAt = Date.now();
            sendDialLatency(current);
          },
          { once: true },
        );
      }
      if (!live.timer) live.timer = setInterval(renderCalls, 1000);
      focusSession(id);
      if (live.latency && metricsBeacon) {
        // Audio-gap leg: the first non-silent remote sample, watched on
        // the shared graph (audio.js). The stream object is captured by
        // reference, so a later focus steal does not retarget the watch.
        const stream = /** @type {MediaStream | null} */ (
          els.remoteAudio.srcObject
        );
        if (stream) {
          live.audioWatch = watchRemoteAudio(stream, () => {
            const current = sessions.get(id);
            if (!current || !current.latency || current.latency.firstAudioAt)
              return;
            current.latency.firstAudioAt = Date.now();
            sendDialLatency(current);
          });
        }
      }
      // Auto-start (owner decision 2026-10-07): with the ASR seam on,
      // transcription begins with the call's media — the transcribe
      // button stays as the manual stop/restart override.
      ensureTranscription(id, live);
      // Call is no longer ringing: the incoming UX stops either way.
      titleFlashStop();
      ringToneStop();
    } else if (sessionState === SIP.SessionState.Terminated) {
      // A dead session settles its hold state machine: the re-INVITE
      // answer never arrives, so no pending chip may outlive the call
      // (the watchdog-rebuild teardown lands here too).
      live.holdPending = null;
      live.holdQueued = undefined;
      // Talk time only: a call that never connected has no duration,
      // however long it rang (the history row and the CRM journal both
      // read this number).
      const dur = live.established
        ? Math.max(0, Math.floor((Date.now() - live.startedAt) / 1000))
        : 0;
      if (live.established) {
        announce(t("callEnded")(durationLabel(live.startedAt)));
      }
      if (!(newSession instanceof SIP.Inviter) && !live.established) {
        // Inbound call that never carried media: the caller gave up
        // before the user answered, or the accepted call died in setup.
        // shell.js mirrors this into the missed-call header badge; a
        // user REJECT never reaches this path (rejected calls are seen
        // calls).
        document.dispatchEvent(
          new CustomEvent("wp:call-missed", { detail: { target } }),
        );
      }
      if (!(newSession instanceof SIP.Inviter)) releaseWarmMic();
      recordHistory({
        dir: newSession instanceof SIP.Inviter ? "out" : "in",
        target,
        at: Date.now(),
        dur: dur > 0 ? dur : 0,
      });
      // Fire-and-forget CRM report: enrichment for the journal, never a
      // call-path dependency — a dead CRM must not delay teardown.
      recordCrmCall({
        dir: newSession instanceof SIP.Inviter ? "out" : "in",
        target,
        dur: dur > 0 ? dur : 0,
        established: live.established,
      });
      settleEndedCall(id);
      // A just-ended call may have left a voicemail deposit.
      scheduleVoicemailRefresh();
      refreshServerHistory();
    }
    renderCalls();
  });
  renderCalls();
}

/** @param {string} id @returns {Promise<void>} */
export async function hangup(id) {
  const entry = sessions.get(id);
  if (!entry) return;
  const current = entry.session;
  try {
    if (
      current instanceof SIP.Inviter &&
      current.state === SIP.SessionState.Initial
    ) {
      await current.cancel();
    } else if (current.state === SIP.SessionState.Established) {
      await current.bye();
    } else if (current instanceof SIP.Inviter) {
      await current.cancel();
    } else {
      await current.reject();
    }
  } catch (err) {
    log(`hangup: ${errorMessage(err)}`, "error");
    announce(t("hangupFailed")(errorMessage(err)), "error");
    teardownSession(id);
  }
}

// DTMF feedback (A8): the pressed key pulses — on INVOCATION, not
// delivery, so keyboard-triggered tones flash too and the press is
// acknowledged instantly; the #log line records the verdict.
/** @param {string} tone */
function flashKey(tone) {
  const key = /** @type {HTMLElement | null} */ (
    els.keypad.querySelector(`button[data-tone="${tone}"]`)
  );
  if (!key || !key.classList) return;
  key.classList.remove("wp-key-sent");
  void key.offsetWidth; // restart the animation on rapid repeats
  key.classList.add("wp-key-sent");
}

// The transient tones-sent trail under the keypad: the last ≤12 digits,
// fading to hidden after 3 s of silence. #log stays the durable record;
// this is the in-the-moment confirmation for mid-call menus.
/** @type {string[]} */
let tonesSent = [];
/** @type {ReturnType<typeof setTimeout> | null} */
let tonesTimer = null;

/** @param {string} tone */
function noteToneSent(tone) {
  /** @type {HTMLElement | null} */
  let trail = document.getElementById("wp-tones");
  if (!trail) {
    trail = document.createElement("p");
    trail.id = "wp-tones";
    trail.className = "wp-tones";
    els.keypad.append(trail);
  }
  // M45: the trail is a status region — each sent digit is confirmed
  // politely to screen readers. Set unconditionally (idempotent): a
  // trail that arrived from anywhere else still becomes the one
  // announcement surface.
  trail.setAttribute("role", "status");
  tonesSent.push(tone);
  trail.textContent = tonesSent.slice(-12).join("·");
  trail.hidden = false;
  if (tonesTimer) clearTimeout(tonesTimer);
  tonesTimer = setTimeout(() => {
    trail.hidden = true;
    trail.textContent = "";
    tonesSent = [];
  }, 3000);
}

// The one question both DTMF doors ask (the keypad's buttons and the
// physical keyboard's digit keys): is the focused call carrying media?
/** @returns {boolean} */
export function focusedCallIsUp() {
  const entry = state.focusedId && sessions.get(state.focusedId);
  return Boolean(entry && entry.session.state === SIP.SessionState.Established);
}

/** @param {string} tone */
export function sendDtmf(tone) {
  const entry = state.focusedId && sessions.get(state.focusedId);
  if (!entry || entry.session.state !== SIP.SessionState.Established) {
    announce(t("noActiveCall"), "info");
    return;
  }
  flashKey(tone);
  // application/dtmf-relay with "Signal=<d>" (equals): that is the
  // only form mod_sofia parses, and only with the profile flag
  // extended-info-parsing enabled (the generated profiles set it).
  // The colon form is 200-OK'd and silently dropped.
  const body = {
    contentDisposition: "render",
    contentType: "application/dtmf-relay",
    content: `Signal=${tone}\r\nDuration: 2000`,
  };
  entry.session
    .info({ requestOptions: { body } })
    .then(() => {
      log(`dtmf ${tone}`);
      noteToneSent(tone);
    })
    .catch((err) => {
      log(`dtmf failed: ${errorMessage(err)}`, "error");
      announce(t("dtmfFailed")(errorMessage(err)), "error");
    });
}

// sanitizeDialable strips everything that is not dialable: pasted
// numbers routinely carry invisible Unicode direction marks (macOS/phone
// apps add them around telephone numbers) and formatting (spaces,
// dashes, parentheses), and makeURI rejects all of it. ONE home for the
// charset — placeCall dials it, initDialHint previews it.
/** @param {string} raw @returns {string} */
export function sanitizeDialable(raw) {
  return raw.replace(/[^\d+*#a-zA-Z]/g, "");
}

// Input-time normalization preview (A5): shows exactly what placeCall
// would dial, while the number is still being typed — a pasted
// "+49 (30) 1234-56" reveals its dialable form before the Call button
// commits to it. Visual aid only (aria-hidden): screen readers already
// hear the input, and dial errors announce themselves.
export function initDialHint() {
  els.dest.addEventListener("input", () => {
    const raw = els.dest.value;
    const dialable = sanitizeDialable(raw);
    if (dialable && dialable !== raw.trim()) {
      els.dialHint.textContent = `→ ${dialable}`;
      els.dialHint.hidden = false;
    } else {
      els.dialHint.textContent = "";
      els.dialHint.hidden = true;
    }
  });
}

// Dial-focus mic warm (the outgoing mirror of the incoming onInvite
// warm): the first focus in the dial field IS dial intent — start the
// getUserMedia acquisition while the user is still typing, so the
// INVITE's session-description handler finds a warm stream instead of
// paying the device-open latency on the call path. The TTL bounds the
// intent: an abandoned dial must not keep the mic indicator lit.
// Session-open is deliberately NOT a trigger — lighting the mic right
// after login expresses no call intent at all.
const DIAL_WARM_TTL_MS = 45_000;

export function initDialWarm() {
  els.dest.addEventListener("focus", () => warmMic(DIAL_WARM_TTL_MS));
}

// The dial-cooldown chip (issue #7): a denied gate verdict renders
// INLINE under the dial form — the state line (last call age, remaining
// window) plus ONE "Dial anyway" chip whose click spends the remote's
// one-shot override server-side and re-runs the dial. Never a modal
// (the #54 lesson). JS-created, so the served markup and the DOM
// contract stay untouched.
function hideDialCooldown() {
  document.getElementById("wp-dial-cooldown")?.remove();
}

/** @param {string} target @param {{ allowed: boolean, last_at?: number, window?: number }} verdict */
function showDialCooldown(target, verdict) {
  hideDialCooldown();
  const line = document.createElement("p");
  line.id = "wp-dial-cooldown";
  line.className = "hint wp-dial-cooldown";
  line.setAttribute("role", "status");
  const lastAgo = verdict.last_at ? agoLabel(verdict.last_at) : "";
  line.textContent = t("cooldownNotice")(
    lastAgo,
    verdict.window && verdict.last_at ? cooldownRemainder(verdict) : "",
  );
  const anyway = document.createElement("button");
  anyway.type = "button";
  anyway.className = "wp-mini";
  anyway.textContent = t("dialAnyway");
  anyway.addEventListener("click", async () => {
    anyway.disabled = true;
    const allowed = await overrideDialGate(target);
    if (allowed) {
      hideDialCooldown();
      // Fire-and-forget by design: force skips the gate consult and
      // invite() is try-caught inside placeCall, so the promise cannot
      // reject here — the void marks the intent explicitly.
      void placeCall(target, { force: true, latencyT0: Date.now() });
    } else {
      announce(t("cooldownOverrideFailed"), "warn");
      anyway.disabled = false;
    }
  });
  line.append(anyway);
  els.dialError.parentElement?.insertAdjacentElement("afterend", line);
}

// placeCall returns whether an INVITE actually went out, so the dial
// form can clear itself ONLY then (a validation error keeps the typed
// text for editing). force skips the dial gate (the spent-override
// re-run).
/** @param {string} raw @param {{ force?: boolean, latencyT0?: number }} [options] @returns {Promise<boolean>} */
export async function placeCall(raw, { force = false, latencyT0 } = {}) {
  // The dial click is a user gesture: unlock the shared AudioContext so
  // the ringback is audible (audio.js).
  resumeAudio().catch(() => {
    // A refused resume degrades to the room alarm path — dialling
    // proceeds either way.
  });
  const userAgent = state.userAgent;
  if (!userAgent) {
    announce(t("notConnected"), "error");
    return false;
  }
  if (!raw) {
    showDialError(t("dialEmpty"));
    return false;
  }

  const target = sanitizeDialable(raw);
  if (!target) {
    log(
      `nothing dialable in "${raw}" — enter digits or letters, or + * #`,
      "warn",
    );
    showDialError(t("nothingDialable"));
    return false;
  }

  const uri = SIP.UserAgent.makeURI(`sip:${target}@${sipDomain}`);
  if (!uri) {
    log(`invalid destination "${target}"`, "warn");
    showDialError(t("invalidDest"));
    return false;
  }

  // The advisory dial gate (issue #7): every dial path funnels here
  // (form submit AND the redial/click-to-dial helpers submit the same
  // form), so one consult covers them all. force is the spent-override
  // re-run — the gate already said yes. A null verdict (seam off,
  // unreachable) dials: the gate advises, it never traps.
  if (!force) {
    const verdict = await consultDialGate(target);
    void refreshDialSlots(true);
    if (verdict && !verdict.allowed) {
      log(`dial gate: ${target} is cooling down; showing the override chip`);
      showDialCooldown(target, verdict);
      return false;
    }
  }
  hideDialCooldown();

  const inviter = new SIP.Inviter(userAgent, uri, sessionMediaOptions());
  bindSession(inviter, target, latencyT0 === undefined ? {} : { latencyT0 });
  try {
    // A SIP rejection never rejects invite(): sip.js resolves once the
    // INVITE is sent, the verdict arrives through the requestDelegate.
    // The cause lands on the session entry so the ended card can tell
    // the user WHY the call failed (ONE mapping, failureReasonOf).
    await inviter.invite({
      requestDelegate: {
        // 180 Ringing back from the far end: the card's state line moves
        // from "Calling" to "Ringing" the moment their phone rings.
        onProgress: () => {
          const entry = sessions.get(inviter.id);
          if (!entry || entry.progress) return;
          entry.progress = true;
          renderCalls();
        },
        onReject: (
          /** @type {{statusCode?: number, reasonPhrase?: string, message?: {getHeader?: (name: string) => string | undefined}} | null | undefined} */ res,
        ) => {
          const entry = sessions.get(inviter.id);
          if (!entry) return;
          // First verdict wins: the watchdog's 408 (the island's own
          // deadline) must not be overwritten by the far end's 487 to
          // the CANCEL it caused.
          if (res && res.statusCode && !entry.rejectCause) {
            entry.rejectCause = res.statusCode;
            // The wire's own words for that code ("403 Forbidden") stay
            // beside it for the ended card's raw verdict (postcall.js
            // rawVerdict). Only a verdict that really arrived as a SIP
            // line is marked as from the wire: the deadlines below record
            // a bare code that no SIP line ever carried.
            entry.rejectFromWire = true;
            if (res.reasonPhrase) entry.rejectPhrase = res.reasonPhrase;
          }
          const q850 = q850CauseOf(
            res && res.message && typeof res.message.getHeader === "function"
              ? res.message.getHeader("Reason")
              : undefined,
          );
          if (q850 && !entry.rejectQ850) entry.rejectQ850 = q850;
        },
      },
    });
    // The INVITE is on the wire: the island-overhead leg closes here
    // (everything before this line — gate consult, URI assembly — is
    // overhead the dial-press paid).
    const sent = sessions.get(inviter.id);
    if (sent && sent.latency && !sent.latency.invitedAt) {
      sent.latency.invitedAt = Date.now();
    }
    // The island's two setup deadlines (NO_PROGRESS_MS, RING_CAP_MS).
    // Each timer self-guards (only a call that is neither established
    // nor already failed acts), so no explicit clear is needed; a
    // settled call just lets them no-op later. The verdict is recorded
    // BEFORE cancel() because a synchronous Terminated teardown could
    // remove the entry out from under the assignment. A verdict returns
    // whether the INVITE is to be cancelled at all.
    /**
     * @param {number} ms
     * @param {(waiting: IslandCallEntry) => boolean} verdict
     */
    const deadline = (ms, verdict) => {
      setTimeout(() => {
        const waiting = sessions.get(inviter.id);
        if (!waiting || waiting.established || waiting.rejectCause) return;
        if (!verdict(waiting)) return;
        try {
          inviter.cancel();
        } catch {
          // Already terminating — the verdict line below still lands.
        }
      }, ms);
    };
    deadline(NO_PROGRESS_MS, (waiting) => {
      // The far end is ringing: from here the call is the user's to end.
      if (waiting.progress) return false;
      waiting.rejectCause = 408;
      return true;
    });
    deadline(RING_CAP_MS, (waiting) => {
      log(
        `ring cap: no answer after ${RING_CAP_MS / 1000}s — cancelling`,
        "warn",
      );
      waiting.ringTimedOut = true;
      waiting.rejectCause = 408;
      return true;
    });
    return true;
  } catch (err) {
    log(`invite failed: ${errorMessage(err)}`, "error");
    showDialError(t("callFailed")(errorMessage(err)));
    teardownSession(inviter.id);
    return false;
  }
}

// Keyboard-shortcut surface (shortcuts.js drives these; the call-card
// buttons and the incoming-call banner share the same primitives).

export function toggleMuteFocused() {
  const entry = state.focusedId ? sessions.get(state.focusedId) : undefined;
  if (!entry) return;
  entry.muted = !entry.muted;
  setTracks(entry, { send: !entry.held && !entry.muted });
  renderCalls();
}

export function toggleHoldFocused() {
  if (!state.focusedId) return;
  const entry = sessions.get(state.focusedId);
  if (entry) holdSession(state.focusedId, !entry.held);
}

export function hangupFocused() {
  if (state.focusedId) hangup(state.focusedId);
}

// cycleFocus walks the ESTABLISHED calls ([ and ]) — ringing-only
// sessions are skipped (a ring is answered or rejected, not focused).
// The move announces politely with the remote party's name so a screen
// reader user knows whose voice just came up.
/** @param {number} step */
export function cycleFocus(step) {
  const established = [...sessions.entries()].filter(
    ([, entry]) => entry.session.state === SIP.SessionState.Established,
  );
  if (established.length < 2) return;
  const at = established.findIndex(([id]) => id === state.focusedId);
  const next =
    established[
      (Math.max(at, 0) + step + established.length) % established.length
    ];
  if (!next) return;
  focusSession(next[0]);
  announce(t("focusChanged")(next[1].target), "info");
}

// The ringing queue's answer/reject primitives. The no-arg answer pops
// the OLDEST ring (the A key and the pinned Accept button land here);
// the no-arg reject takes the NEWEST ring (Esc) — the freshest
// interruption clears first and the focused live call is never touched.
// An explicit INVITE (the banner stack's per-slot buttons) targets that
// exact slot, so a button can never reject a different caller than the
// one it labels.
/**
 * @param {SipInvitation | number | undefined} target
 *   undefined = the queue head, a number = the slot index, a SipInvitation
 *   = that exact ring (the banner stack's per-slot buttons).
 * @returns {IslandIncomingSession | null}
 */
function takeIncomingEntry(target) {
  const queue = state.incomingSessions;
  if (!queue.length) return null;
  /** @type {number} */
  let at;
  if (target === undefined) at = 0;
  else if (typeof target === "number") at = target;
  else at = queue.findIndex((entry) => entry.invitation === target);
  if (at < 0 || at >= queue.length) return null;
  return queue.splice(at, 1)[0];
}

// After one slot leaves the queue: remaining rings re-render the stack
// and keep ringing; the LAST one out hides the banner and stands the
// ring UX down (the warm mic stays for an answer, is released on a
// reject-to-empty by the reject path).
function settleIncomingAfterRemoval() {
  if (state.incomingSessions.length > 0) {
    renderIncomingSlots();
    return;
  }
  hideIncomingBanner();
  ringToneStop();
  titleFlashStop();
}

/** @param {SipInvitation | number} [target] @returns {boolean} */
export function answerIncoming(target) {
  const entry = takeIncomingEntry(target);
  if (!entry) return false;
  // The accept click is a user gesture — bring the shared AudioContext
  // out of Chrome's suspended state so call audio starts immediately.
  resumeAudio().catch(() => {
    // A refused resume falls back to the default output path; the call
    // itself must not wait on it.
  });
  settleIncomingAfterRemoval();
  bindSession(entry.invitation, entry.from);
  entry.invitation.accept(sessionMediaOptions()).catch((err) => {
    log(`accept failed: ${errorMessage(err)}`, "error");
    announce(t("acceptFailed")(errorMessage(err)), "error");
    teardownSession(entry.invitation.id);
  });
  return true;
}

/** @param {SipInvitation | number} [target] */
export function rejectIncoming(target) {
  /** @type {IslandIncomingSession | null | undefined} */
  let entry;
  if (target === undefined) {
    const queue = state.incomingSessions;
    entry = queue.length ? queue.pop() : null;
  } else {
    entry = takeIncomingEntry(target);
  }
  if (!entry) return;
  // Gesture: unlock the shared context for every later tone.
  resumeAudio().catch(() => {
    // The reject path needs no audio; a refused unlock is inert here.
  });
  entry.invitation.reject();
  settleIncomingAfterRemoval();
  if (!state.incomingSessions.length) releaseWarmMic();
}

// The banner stack's per-slot buttons route through here (ui.js owns
// the rows, calls.js owns the actions — the import stays one-way).
setIncomingSlotActions({ answer: answerIncoming, reject: rejectIncoming });
// The PINNED Accept/Reject buttons label slot 1 (the OLDEST ring the
// #incoming-from line displays): Accept answers the queue head; Reject
// must reject exactly that caller, never a newer one down the stack.
// The wiring lives here — next to the actions they dispatch — so the
// buttons work in any page that loads the island, and the queue's
// tests can drive them without importing main.js.
els.accept.addEventListener("click", () => answerIncoming());
els.reject.addEventListener("click", () => rejectIncoming(0));
