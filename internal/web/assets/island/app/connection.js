// SIP connection: user agent, registerer, and the reconnect watchdog.
//
// SIP.js 0.21's userAgent.reconnect() can hang forever after a transport
// loss (observed by the browser E2E reconnect drill even with the server
// reachable again). Every attempt is therefore bounded; a hung one gets
// a full teardown-and-rebuild instead of an eternal "try N" pill.
// A registration lost AFTER it was established gets the same rebuild:
// retrying register() on the dead Registerer never recovers (the 1001
// E2E anomaly: sofia said user_not_registered, the island kept its
// dead Registerer forever).

import { setCredentials, clearCredentials, getCredentials } from "./auth.js";
import {
  callerDisplay,
  contactName,
  iceServers,
  sipDomain,
  websocketUrl,
} from "./config.js";
import { ringbackStop, ringToneStart, ringToneStop } from "./audio.js";
import { micMediaStreamFactory, releaseWarmMic, warmMic } from "./mic.js";
import { instrumentSessionDescriptionHandler } from "./pcsetup.js";
import { recordHistory } from "./panels.js";
import { titleFlashStart, titleFlashStop, notifyIncoming } from "./notify.js";
import { t } from "./i18n.js";
import { sessions, state } from "./state.js";
import {
  announce,
  els,
  errorMessage,
  hideIncomingBanner,
  log,
  renderIncomingSlots,
  setOfflineBanner,
  setRegStatus,
} from "./ui.js";

/** @type {SipRegisterer | null} */
let registerer = null;
let reconnectAttempts = 0;
/** @type {ReturnType<typeof setTimeout> | null} */
let reconnectTimer = null;
/** @type {ReturnType<typeof setTimeout> | null} */
let reconnectCycleTimer = null;
let stopping = false;
// True while a wedged user agent is being torn down and rebuilt;
// suppresses the teardown's own disconnect/unregistered events.
let resetting = false;
// The server rejected the REGISTER itself (bad credentials, account
// disabled) — as opposed to a transport that never carried it. The
// resume path keys on this: only a genuine rejection means the stored
// session's credentials are stale; a dead network must NOT log the
// user out of the whole app.
let registerRejected = false;

// Whether the last connect() ended in a REGISTER the server refused.
export function registerWasRejected() {
  return registerRejected;
}

const RECONNECT_ATTEMPT_TIMEOUT_MS = 5000;
// Hard ceiling for one whole reconnect cycle, watched by an
// INDEPENDENT timer: the 2026-09-22 E2E run observed the attempt's
// own withTimeout chain going silent while the page stayed alive
// (pill frozen mid-cycle, sofia 200-OK'd the re-REGISTER, no further
// SIP or pill updates) — the cycle deadline force-rebuilds regardless
// of the wedged chain.
const RECONNECT_CYCLE_DEADLINE_MS = 15000;

// Every offline-truth pill flips the banner on: the pill carries the
// precise reason, the banner is the loud "you cannot call right now".
/** @param {string} text */
function setOfflinePill(text) {
  setRegStatus("status-offline", text);
  setOfflineBanner(true);
}

// The browser's network came back: recover ONLY if the transport is
// actually down and no retry is pending. It never claims registered —
// that verdict stays with the REGISTER (the pill flips there).
export function networkOnline() {
  if (stopping || resetting) return;
  if (!state.userAgent || state.userAgent.isConnected()) return;
  if (!reconnectTimer) scheduleReconnect();
}

/** @param {string} extension @param {string} password @returns {Promise<void>} */
export async function connect(extension, password) {
  stopping = false;
  reconnectAttempts = 0;
  registerRejected = false;
  setCredentials(extension, password);
  // Honest until proven otherwise: between login and the REGISTER's
  // 200-OK the phone cannot call — the banner says so.
  setOfflineBanner(true);
  await buildConnection();
}

function scheduleReconnect() {
  if (stopping || reconnectTimer) return;
  reconnectAttempts += 1;
  const delay = Math.min(30, 2 ** reconnectAttempts);
  // F18: the pill carries the calm truth ("reconnecting in 2s…") — the
  // attempt counter stays telemetry, it lives in the #log line below.
  setOfflinePill(t("reconnecting")(delay));
  log(`transport lost; reconnect try ${reconnectAttempts} in ${delay}s`);
  reconnectTimer = setTimeout(() => {
    reconnectTimer = null;
    attemptReconnect();
  }, delay * 1000);
}

/**
 * withTimeout bounds one promise. The loser of the race is cleared, so a
 * settled attempt never leaves a timer armed (a leaked one would reject an
 * already-resolved promise — harmless, but it keeps the event loop awake).
 * @template T
 * @param {Promise<T>} promise
 * @param {number} ms
 * @param {string} label
 * @returns {Promise<T>}
 */
function withTimeout(promise, ms, label) {
  /** @type {ReturnType<typeof setTimeout>} */
  let timer;
  return Promise.race([
    promise.then(
      (value) => {
        clearTimeout(timer);
        return value;
      },
      (err) => {
        clearTimeout(timer);
        throw err;
      },
    ),
    new Promise((_, reject) => {
      timer = setTimeout(() => reject(new Error(label)), ms);
    }),
  ]);
}

// The independent cycle watchdog: armed when a reconnect attempt
// starts, cleared the moment registration succeeds or a rebuild takes
// over. If the attempt chain wedges without settling, THIS timer still
// fires and rebuilds the agent.
function armReconnectCycleDeadline() {
  clearReconnectCycleDeadline();
  reconnectCycleTimer = setTimeout(() => {
    reconnectCycleTimer = null;
    if (stopping || resetting) return;
    log("reconnect cycle exceeded its deadline — forcing rebuild");
    rebuildConnection("reconnect cycle deadline exceeded").catch((err) => {
      log(`rebuild failed: ${errorMessage(err)}`);
      scheduleReconnect();
    });
  }, RECONNECT_CYCLE_DEADLINE_MS);
}

function clearReconnectCycleDeadline() {
  if (reconnectCycleTimer) {
    clearTimeout(reconnectCycleTimer);
    reconnectCycleTimer = null;
  }
}

// Tear the wedged agent down and build a fresh one (the page-reload
// recovery path without losing the UI state).
/** @param {string} reason @returns {Promise<void>} */
async function rebuildConnection(reason) {
  if (resetting) {
    log(`reconnect watchdog: ${reason} — rebuild already in progress`);
    return;
  }
  log(`reconnect watchdog: ${reason} — rebuilding connection`);
  resetting = true;
  // The transient rebuilding pill: the watchdog just decided to tear
  // the agent down — the user sees WORK happening before the fresh
  // REGISTER lands (or fails) and flips the pill for real.
  setOfflinePill(t("regRebuilding"));
  // A rebuild supersedes every pending recovery rhythm: the reconnect
  // timer AND the cycle deadline belong to the fresh agent from here.
  if (reconnectTimer) {
    clearTimeout(reconnectTimer);
    reconnectTimer = null;
  }
  clearReconnectCycleDeadline();
  const old = state.userAgent;
  state.userAgent = null;
  registerer = null;
  try {
    await withTimeout(
      old ? old.stop() : Promise.resolve(),
      3000,
      "stop timed out",
    );
  } catch (err) {
    log(`old agent stop: ${errorMessage(err)}`);
    // A hung stop dies inside sip.js's unregister choreography, BEFORE
    // the transport ever disconnects — the old WebSocket is left open
    // and the PBX keeps serving that stale registration until expiry,
    // forking every inbound call to a dead agent (the 2026-11-19
    // production storm: double rings, N× missed-call announcements, a
    // burst of "closed before established" sockets). Close the
    // transport directly; the delegates' staleness guards make any
    // agent that still squirms inert regardless.
    if (old) {
      try {
        await withTimeout(
          old.transport.disconnect(),
          1000,
          "transport disconnect timed out",
        );
      } catch (closeErr) {
        log(`old transport force-close: ${errorMessage(closeErr)}`);
      }
    }
  }
  try {
    await withTimeout(
      buildConnection(),
      RECONNECT_ATTEMPT_TIMEOUT_MS,
      "rebuild timed out",
    );
  } finally {
    resetting = false;
  }
}

async function attemptReconnect() {
  armReconnectCycleDeadline();
  // Snapshotted at entry: a rebuild that supersedes THIS attempt (its
  // own deadline fired first, or a registration-lost event won the
  // race) owns recovery from here — letting the loser log, flip the
  // pill, or schedule another reconnect would stack a second chain
  // beside the fresh agent's (the 2026-11-19 nested-chain storm).
  const agent = state.userAgent;
  const registered = registerer;
  const superseded = () => stopping || resetting || state.userAgent !== agent;
  try {
    if (!agent || !registered) throw new Error("not connected");
    await withTimeout(
      (async () => {
        await agent.reconnect();
        await registered.register();
      })(),
      RECONNECT_ATTEMPT_TIMEOUT_MS,
      "reconnect timed out",
    );
    if (superseded()) return;
    reconnectAttempts = 0;
    clearReconnectCycleDeadline();
    // sip.js fires NO stateChange when the Registerer never left
    // Registered (a transport loss does not demote it), so the
    // listener cannot refresh the pill here — without this explicit
    // set it shows the last backoff state forever while the phone is
    // fully re-registered (the 2026-09-22 E2E runs read that stale
    // pill as "stuck" and fell back to reloads).
    setRegStatus("status-registered", t("registered"));
    setOfflineBanner(false);
    if (sessions.size > 0) {
      log(t("reconnectPreserved")(sessions.size));
    }
    log("transport reconnected; re-registered");
  } catch (err) {
    if (superseded()) return;
    log(`reconnect failed: ${errorMessage(err)}`);
    // A hung attempt or a Terminated registerer leaves the agent
    // unusable (retrying register() on a Terminated registerer throws
    // forever); rebuild it.
    const message = errorMessage(err);
    const unusable =
      message.includes("timed out") ||
      registerer?.state === SIP.RegistererState.Terminated;
    if (unusable) {
      try {
        await rebuildConnection(message);
        reconnectAttempts = 0;
        return;
      } catch (resetErr) {
        log(`rebuild failed: ${errorMessage(resetErr)}`);
      }
    }
    scheduleReconnect();
  }
}

// --- inbound caller identity ----------------------------------------------

// The caller of an inbound INVITE. On a trunk the From user part is the
// carrier's credential-connection username, not the caller ("incoming
// call from artmannpbxtrial01" for every external call), so the
// network's own statement wins, per field, in this order: the
// Remote-Party-ID header, the P-Asserted-Identity header, the From
// display name; the From user part stays the last resort for the
// number. A display name that is empty, equals the user part or equals
// the number is ignored, so extension-to-extension calls read exactly
// as before.
const CALLER_IDENTITY_HEADERS = ["Remote-Party-ID", "P-Asserted-Identity"];

// One name-addr header value: `"Name" <sip:+49…@host>;party=calling`,
// `<tel:+49…>` or a bare `sip:+49…@host`. Parsed here rather than with
// SIP.Grammar.nameAddrHeaderParse: the pinned 0.21.2 parser answers
// undefined for tel: URIs and for the bare addr-spec, both common
// carrier shapes.
const NAME_ADDR = /^(?:"((?:[^"\\]|\\.)*)"|([^"<]*))?\s*<([^<>]*)>/;

/**
 * @param {string} header the raw header value, "" when absent
 * @returns {{ number: string, name: string } | null} null when the value
 *   carries no sip:/sips:/tel: URI
 */
function partyOfHeader(header) {
  const value = String(header || "").trim();
  if (!value) return null;
  const match = NAME_ADDR.exec(value);
  const uri = (match ? match[3] : value.split(/[;,]/)[0]).trim();
  const colon = uri.indexOf(":");
  const scheme = colon === -1 ? "" : uri.slice(0, colon).toLowerCase();
  if (!(["sip", "sips", "tel"].includes(scheme))) return null;
  const number = uri
    .slice(colon + 1)
    .split("@")[0]
    .split(";")[0]
    .split(":")[0]
    .trim();
  if (!number) return null;
  // A value with no display name leaves BOTH name groups undefined
  // (the optional group is skipped when it would match empty).
  const name = match
    ? match[1] !== undefined
      ? match[1].replace(/\\(.)/g, "$1")
      : match[2] || ""
    : "";
  return { number, name: name.trim() };
}

/** @param {SipInvitation} invitation @param {string} header */
function inviteHeader(invitation, header) {
  const request = invitation.request;
  return request && typeof request.getHeader === "function"
    ? request.getHeader(header)
    : "";
}

/**
 * The caller of an inbound INVITE. `number` is what contacts, callbacks
 * and history key on (the E.164 a carrier header carries, else the From
 * user part); `name` is the matching contact's name, else the network's
 * display name, else the number. Pure: it reads `remoteIdentity.{uri.user,
 * displayName}` and `request.getHeader(name)` and touches nothing else
 * (a stub invitation may omit `request`).
 * @param {SipInvitation} invitation
 * @returns {{ number: string, name: string }}
 */
export function callerIdentityOf(invitation) {
  const identity = invitation.remoteIdentity;
  const user = String(
    (identity && identity.uri && identity.uri.user) || "",
  ).trim();
  let number = "";
  let presented = "";
  for (const header of CALLER_IDENTITY_HEADERS) {
    const party = partyOfHeader(inviteHeader(invitation, header));
    if (!party) continue;
    if (!number) number = party.number;
    if (!presented) presented = party.name;
  }
  number = number || user;
  if (!presented && identity && identity.displayName) {
    presented = String(identity.displayName).trim();
  }
  if (!presented || presented === user || presented === number) {
    presented = "";
  }
  if (!number) number = "unknown";
  return { number, name: contactName(number) || presented || number };
}

async function buildConnection() {
  const credentials = getCredentials();
  if (!credentials) throw new Error("not signed in");
  const { extension, password } = credentials;
  const uri = SIP.UserAgent.makeURI(`sip:${extension}@${sipDomain}`);
  if (!uri) throw new Error(`invalid extension "${extension}"`);

  // The base factory hands the warm mic to the session; the thin wrap
  // additionally instruments each fresh handler's peer connection so
  // ICE setup timings are captured from construction (pcsetup.js) —
  // sip.js invokes the factory as a plain function, so an arrow wrapper
  // is safe, and the base call stays eager (one factory, many sessions).
  const baseDescriptionHandlerFactory =
    SIP.Web.defaultSessionDescriptionHandlerFactory(micMediaStreamFactory);

  state.userAgent = new SIP.UserAgent({
    uri,
    authorizationUsername: extension,
    authorizationPassword: password,
    transportOptions: { server: websocketUrl },
    sessionDescriptionHandlerFactory: (
      /** @type {SipSession} */ session,
      /** @type {unknown} */ options,
    ) => {
      const handler = baseDescriptionHandlerFactory(session, options);
      instrumentSessionDescriptionHandler(handler);
      return handler;
    },
    sessionDescriptionHandlerFactoryOptions: {
      iceGatheringTimeout: 1000,
      peerConnectionConfiguration: { iceServers },
    },
    // Built-in logger sends SIP-stack warnings (transport failures,
    // malformed responses) to the browser console; without it the
    // console is silent exactly when the connection misbehaves.
    logBuiltinEnabled: true,
    logLevel: "warn",
    delegate: {
      onDisconnect: (/** @type {Error | null} */ error) => {
        if (state.userAgent !== agent || stopping || resetting) return;
        // Surface WHY the transport died — the pill is the first place
        // a user looks when audio goes quiet; "offline" alone hides
        // certificate/TLS vs network failures.
        const reason = error
          ? `offline: ${error.message || error}`
          : t("offline");
        setOfflinePill(reason);
        if (error) scheduleReconnect();
      },
      onInvite: (/** @type {SipInvitation} */ invitation) => {
        // An INVITE aimed at a superseded agent is a stale
        // registration talking, never a real caller — ring only for
        // the agent the PBX should be talking to.
        if (state.userAgent !== agent) return;
        warmMic();
        const caller = callerIdentityOf(invitation);
        // The ringing queue (N-deep): every invite takes a slot answered
        // oldest-first. A second ring never rejects itself.
        state.incomingSessions.push({
          invitation,
          from: caller.number,
          name: caller.name,
        });
        renderIncomingSlots();
        // A6 incoming focus: a ringing phone moves focus to Accept —
        // unless the user is mid-type somewhere (the assertive
        // announcement already reached them; stealing keystrokes would
        // be hostile).
        const active = document.activeElement;
        const focused = /** @type {HTMLElement | null} */ (active);
        const midType =
          focused &&
          (focused.tagName === "INPUT" ||
            focused.tagName === "TEXTAREA" ||
            focused.isContentEditable);
        if (!midType) els.accept.focus();
        // Assertive announcement (M17 J9): a hidden→visible swap of the
        // banner is invisible to screen readers — the ringing call is
        // the one message allowed to interrupt (role=alert). Per invite:
        // N simultaneous callers are N announcements.
        const label = callerDisplay(caller.number, caller.name);
        announce(t("incomingCall")(label), "info", {
          assertive: true,
        });
        // Incoming-call UX: system notification (per caller, so N callers
        // are N notifications), audible ring, tab flash.
        notifyIncoming(label);
        ringToneStart();
        titleFlashStart();
        invitation.stateChange.addListener(
          (/** @type {SipSessionStateName} */ state2) => {
            if (state2 !== SIP.SessionState.Terminated) return;
            // An answered (or deliberately rejected) invite left the queue
            // already; a Terminated arrival only means "the caller gave
            // up" while the invite still held its slot — remove exactly
            // that slot, keep the remaining rings ringing.
            const slot = state.incomingSessions.findIndex(
              (entry) => entry.invitation === invitation,
            );
            if (slot === -1) return;
            state.incomingSessions.splice(slot, 1);
            if (state.incomingSessions.length > 0) {
              renderIncomingSlots();
            } else {
              hideIncomingBanner();
              ringToneStop();
              titleFlashStop();
              releaseWarmMic();
            }
            // The far end gave up before the user answered: say so and
            // keep the attempt in Recent calls (dir in, no duration).
            log(`missed call from ${caller.number}`, "warn");
            announce(t("missedCall")(label), "warn");
            // shell.js mirrors this into the missed-call header badge; a
            // deliberate REJECT empties the queue slot first and never
            // lands here (the queue-membership check above).
            document.dispatchEvent(
              new CustomEvent("wp:call-missed", {
                detail: { target: caller.number },
              }),
            );
            recordHistory({
              dir: "in",
              target: caller.number,
              at: Date.now(),
              dur: 0,
            });
          },
        );
        log(`incoming call from ${caller.number}`);
      },
    },
  });

  // The staleness handle: every delegate below compares its agent
  // against state.userAgent at event time, so a superseded agent (its
  // own stop hung, or a newer rebuild took over) stays INERT — its
  // transport flaps and its forked INVITEs (the PBX still serves the
  // stale registration until expiry) belong to the teardown, never to
  // the shared phone state (the 2026-11-19 double-ring storm).
  const agent = state.userAgent;

  await state.userAgent.start();

  registerer = new SIP.Registerer(state.userAgent);
  // Per-registerer "ever reached Registered" flag: the wedge detector
  // below keys on it so a bogus-credentials LOGIN keeps its pill while
  // a lost-after-established registration triggers a rebuild.
  let wasRegistered = false;
  // A registration that HAD succeeded is gone (the server rejected the
  // re-REGISTER after a transport reconnect, dropped the contact, or the
  // Registerer terminated). Retrying on the same Registerer can wedge
  // forever, so rebuild the whole agent like the watchdog does; if even
  // the rebuild fails, fall back to the backoff loop. While the
  // transport is DOWN the reconnect backoff owns recovery instead (a
  // rebuild would build into a dead network and reset the backoff
  // rhythm) — the rebuild is for a registration lost while the
  // transport is UP.
  const registrationLost = () => {
    if (state.userAgent && !state.userAgent.isConnected()) {
      log("registration lost during transport outage; backoff owns it");
      return;
    }
    rebuildConnection("registration lost after it was established").catch(
      (err) => {
        log(`rebuild failed: ${errorMessage(err)}`);
        scheduleReconnect();
      },
    );
  };
  registerer.stateChange.addListener((/** @type {string} */ regState) => {
    // Superseded registerers report teardown noise ("Unregistered",
    // "Terminated" from the stop path); only the current agent's
    // registerer owns the pill and the recovery rhythm.
    if (state.userAgent !== agent) return;
    log(`registration ${regState}`);
    if (regState === SIP.RegistererState.Registered) {
      wasRegistered = true;
      registerRejected = false;
      clearReconnectCycleDeadline();
      const wasReconnecting = reconnectAttempts > 0;
      reconnectAttempts = 0;
      setRegStatus("status-registered", t("registered"));
      setOfflineBanner(false);
      // Reconnect polish: after a transport recovery, say what the user
      // still has instead of silently resuming.
      if (wasReconnecting && sessions.size > 0) {
        log(t("reconnectPreserved")(sessions.size));
      }
      return;
    }
    // Deliberate logout or a rebuild's teardown sets its own pill.
    if (stopping || resetting) return;
    if (regState === SIP.RegistererState.Unregistered) {
      if (wasRegistered) {
        registrationLost();
        return;
      }
      // The REGISTER never succeeded (wrong credentials, account
      // disabled): say so instead of "offline", and mark it so the
      // resume path knows the session's credentials are the problem —
      // not the network.
      registerRejected = true;
      setOfflinePill(t("regRejected"));
      return;
    }
    if (regState === SIP.RegistererState.Terminated && wasRegistered) {
      registrationLost();
      return;
    }
    setOfflinePill(regState.toLowerCase());
  });
  // Register only while still current: a rebuild that superseded this
  // one mid-start() must not have its stale registerer re-claim the
  // PBX registration underneath the fresh agent.
  if (state.userAgent !== agent) return;
  await registerer.register();
}

export async function disconnect() {
  stopping = true;
  clearCredentials();
  if (reconnectTimer) clearTimeout(reconnectTimer);
  reconnectTimer = null;
  clearReconnectCycleDeadline();
  setOfflineBanner(false);
  ringbackStop();
  releaseWarmMic();
  // Null the handles like the original single-file app did on logout:
  // a later placeCall must see "not connected", not a stopped agent.
  state.userAgent = null;
  registerer = null;
}
