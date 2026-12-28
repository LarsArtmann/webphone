// DOM handles and feedback primitives (event log, toasts, status pill,
// inline dial error). Every id in `els` is part of the published DOM
// contract — external E2E harnesses drive this page through them (see
// AGENTS.md before renaming anything).

import { callKey, callerAvatar } from "./callui.js";
import { callerDisplay, sipDomain } from "./config.js";
import { t } from "./i18n.js";
import { state } from "./state.js";

/**
 * The DOM handle lookup. Every id it accepts is served markup pinned by
 * TestServedPageHoldsTheDomContract (docs/dom-contract.md), so the result
 * is non-null BY CONTRACT and an unknown id is a compile error rather
 * than a silent `null`.
 * @template {keyof IslandDomIds} K
 * @param {K} id
 * @returns {IslandDomIds[K]}
 */
export const $ = (id) =>
  /** @type {IslandDomIds[K]} */ (document.getElementById(id));

export const els = {
  regStatus: $("reg-status"),
  lang: $("lang"),
  phoneView: $("phone-view"),
  whoami: $("whoami-ext"),
  logout: $("logout"),
  dialForm: $("dial-form"),
  dest: $("dest"),
  calls: $("calls"),
  keypad: $("keypad"),
  history: $("history-list"),
  historyWrap: $("history-wrap"),
  incoming: $("incoming-call"),
  incomingFrom: $("incoming-from"),
  incomingQueue: $("incoming-queue"),
  accept: $("accept-btn"),
  reject: $("reject-btn"),
  contactsWrap: $("contacts-wrap"),
  contactsList: $("contacts-list"),
  vmWrap: $("vm-wrap"),
  vmBadge: $("vm-badge"),
  vmList: $("vm-list"),
  vmRefresh: $("vm-refresh"),
  vmStatus: $("vm-status"),
  iceWrap: $("ice-wrap"),
  icePanel: $("ice-panel"),
  log: $("log"),
  toasts: $("toasts"),
  dialError: $("dial-error"),
  dialHint: $("wp-dial-hint"),
  offlineBanner: $("offline-banner"),
  remoteAudio: $("remote-audio"),
};

/**
 * One event-log line. English by policy: #log is the operator trail in
 * both UI languages.
 * @param {string} message
 * @param {IslandToastKind} [level]
 */
export function log(message, level = "info") {
  const entry = document.createElement("li");
  entry.textContent = `${new Date().toISOString().slice(11, 19)} ${message}`;
  if (level !== "info") entry.dataset.level = level;
  els.log.prepend(entry);
  while (els.log.children.length > 100) els.log.lastChild?.remove();
  // Devtools mirror: the on-page log is the operator trail, the browser
  // console is where a user actually looks when something misbehaves.
  const mirror =
    level === "error"
      ? console.error
      : level === "warn"
        ? console.warn
        : console.info;
  mirror("webphone:", message);
}

/**
 * The message of a caught unknown. A throw site may throw anything;
 * the island only ever renders a string, so this is the ONE narrowing
 * point (a bare `err.message` is a compile error under checkJs and a
 * `undefined` in the copy when someone throws a string). The shell glue
 * carries a deliberate twin (`errorMessage` in assets/shell.js): the two
 * live in different module systems — an ES module cannot import the
 * classic-script IIFE — so they stay separate by construction, and both
 * must narrow the same way.
 * @param {unknown} err
 * @returns {string}
 */
export function errorMessage(err) {
  if (err instanceof Error) return err.message;
  if (typeof err === "string") return err;
  return String(err);
}

// --- call time --------------------------------------------------------------
//
// ONE home for a call's m:ss: the live card's ticking line, the tab
// title, the hang-up announcement and the ended card all read it, so
// the same call can never show two durations.

/** @param {number} seconds @returns {string} */
export function clockLabel(seconds) {
  const sec = Math.max(0, Math.floor(seconds));
  return `${Math.floor(sec / 60)}:${String(sec % 60).padStart(2, "0")}`;
}

/** @param {number} startedAt @returns {string} */
export function durationLabel(startedAt) {
  return clockLabel((Date.now() - startedAt) / 1000);
}

// --- toasts: action feedback visible without opening the event log -------

const TOAST_MAX = 4;
const TOAST_MS = { info: 4000, ok: 4000, warn: 6000, error: 8000 };

// The server's HX-Trigger toasts carry the ISLAND's kind vocabulary
// ("ok"/"error"/"warn"/"info" — notifyToast in toast.go owns it; the
// library only owns the wire shape). The dispatch-layer vocabulary
// (success/warning) is accepted too so a future library-emitted toast
// degrades to the right color instead of plain info.
/** @type {Record<string, IslandToastKind>} */
const TOAST_KINDS = {
  ok: "ok",
  error: "error",
  warn: "warn",
  info: "info",
  success: "ok",
  warning: "warn",
};

/**
 * @param {string} kind
 * @returns {IslandToastKind}
 */
export function toastKindFor(kind) {
  return TOAST_KINDS[kind] || "info";
}

// Politeness policy (M17 J9 audit): every announcement is POLITE by
// default — toasts are status, never interruptions. The single
// assertive exception is the incoming call: a ringing phone must break
// through whatever the screen reader is reading, so that one toast
// carries role="alert" (aria-live assertive) on the node itself while
// the host region stays polite for everything else.
/**
 * @param {string} message
 * @param {IslandToastKind} [kind]
 * @param {{ assertive?: boolean }} [options]
 */
export function announce(message, kind = "info", { assertive = false } = {}) {
  // Identical-consecutive dedup: a retry loop (or a repeated identical
  // failure) must not stack look-alike toasts; a different message or an
  // expired first toast passes freely.
  const host = els.toasts;
  const last = host.children[host.children.length - 1];
  if (last && last.textContent === message) return;
  const toast = document.createElement("div");
  toast.className = `toast toast-${kind}`;
  if (assertive) toast.setAttribute("role", "alert");
  toast.textContent = message;
  // Focusable so keyboard users can dismiss (Enter/Space/Escape); the
  // container's role="status" aria-live="polite" already announced it to
  // screen readers — focus is never stolen on creation. The title is
  // the visible-cursor's explanation (M25): click dismisses.
  toast.tabIndex = 0;
  toast.title = "Dismiss";
  const dismiss = () => removeToast(toast);
  toast.addEventListener("click", dismiss);
  toast.addEventListener("keydown", (event) => {
    if (event.key === "Enter" || event.key === " " || event.key === "Escape") {
      event.preventDefault();
      dismiss();
    }
  });
  els.toasts.append(toast);
  while (els.toasts.children.length > TOAST_MAX) {
    removeToast(/** @type {HTMLElement} */ (els.toasts.firstChild));
  }
  setTimeout(dismiss, TOAST_MS[kind] ?? TOAST_MS.info);
}

// M42: a toast that held focus must not evict it to <body> when it is
// removed — by expiry, by the stack cap, or by dismissal. Focus moves
// to the newest surviving toast; with none left it lands on the host's
// next focusable (the browser default for a removed focused node would
// be the body, a dead end for keyboard users).
/** @param {HTMLElement} toast */
function removeToast(toast) {
  const active = document.activeElement;
  if (active && toast.contains(active)) {
    const rest = /** @type {HTMLElement[]} */ (
      Array.from(els.toasts.children)
    ).filter((node) => node !== toast);
    const next = rest.length ? rest[rest.length - 1] : null;
    if (next) next.focus();
  }
  toast.remove();
}

/** @type {ReturnType<typeof setTimeout> | null} */
let dialErrorTimer = null;
// Inline dial-form error: the failure lands where the user is looking.
/** @param {string} message */
export function showDialError(message) {
  els.dialError.textContent = message;
  els.dialError.hidden = false;
  if (dialErrorTimer) clearTimeout(dialErrorTimer);
  dialErrorTimer = setTimeout(() => {
    els.dialError.hidden = true;
  }, 6000);
}

/**
 * @param {string} state
 * @param {string} text
 */
export function setRegStatus(state, text) {
  els.regStatus.textContent = text;
  els.regStatus.className = `status ${state}`;
}

// The offline banner: the loud honest surface for "you cannot call right
// now". Visibility is the only API — its text lives in the markup with
// data-i18n so a language switch re-localizes it; the precise reason
// stays in the #reg-status pill.
/** @param {boolean} visible */
export function setOfflineBanner(visible) {
  els.offlineBanner.hidden = !visible;
}

// Incoming-call focus mode (M25 A6): while a call rings, the shell dims
// (app.css rides the root class — the island owns the ringing state)
// and every banner path funnels through these helpers so the class can
// never outlive the banner. The dim is visual only: nothing is
// pointer-blocked, a user mid-task keeps full control.
/** @param {boolean} active */
export function setIncomingFocusMode(active) {
  document.documentElement.classList.toggle("wp-incoming-focus", active);
}

// The ringing queue's slot rendering (the N-deep banner stack). Slot 1
// IS the served markup: the pinned ids (#incoming-from, #accept-btn,
// #reject-btn) belong to the OLDEST ring, so the stack's browser E2E
// keeps driving the first invite through them. Slots 2..N render as
// per-invite rows into #incoming-queue, each with its own answer/reject
// pair. The extra-slot buttons ride the actions registry below — ui.js
// must not import calls.js (calls imports ui; the registry keeps the
// graph one-way).
/** @type {IslandIncomingSlotActions | null} */
let slotActions = null;

/** @param {IslandIncomingSlotActions} actions */
export function setIncomingSlotActions(actions) {
  slotActions = actions;
}

/**
 * Keep keyboard focus with a surface an island transition is about to
 * replace (F8): if the focused node sat inside `departing`, the helper
 * runs `mutate` and then moves focus to whatever `target` resolves to
 * afterwards; if focus was elsewhere, the mutation runs and nothing is
 * disturbed. `target` resolves AFTER the mutation so it can find the
 * replacement in the live DOM; resolve null to deliberately drop focus
 * (the browser default).
 * @param {Element} departing node the transition replaces or empties
 * @param {() => HTMLElement | null} target focus destination post-mutate
 * @param {() => void} mutate the replacement itself
 * @returns {void}
 */
export function focusAfterReplace(departing, target, mutate) {
  const active = document.activeElement;
  const held =
    !!active &&
    typeof departing.contains === "function" &&
    (departing === /** @type {Node} */ (active) ||
      departing.contains(/** @type {Node} */ (active)));
  mutate();
  if (!held) return;
  const next = target();
  if (next && typeof next.focus === "function") next.focus();
}

export function renderIncomingSlots() {
  const queue = state.incomingSessions;
  if (!queue.length) return;
  els.incoming.hidden = false;
  setIncomingFocusMode(true);
  els.incomingFrom.textContent = callerDisplay(queue[0].from, queue[0].name);
  renderIncomingAvatar(queue[0].from);
  if (!els.incomingQueue) return;
  let heldSlotId = "";
  const active = document.activeElement;
  if (
    active &&
    typeof (/** @type {Element} */ (active).closest) === "function"
  ) {
    const slotRow = /** @type {Element} */ (active).closest(
      ".wp-incoming-slot",
    );
    if (slotRow) heldSlotId = slotRow.id || "";
  }
  focusAfterReplace(
    els.incomingQueue,
    () => {
      if (!heldSlotId) return null;
      const row = document.getElementById(heldSlotId);
      const button = /** @type {HTMLElement | null} */ (
        row ? row.querySelector("button") : null
      );
      return button;
    },
    () => {
      els.incomingQueue.replaceChildren();
      for (let i = 1; i < queue.length; i += 1) {
        const entry = queue[i];
        const row = document.createElement("div");
        row.className = "wp-incoming-slot";
        row.id = `wp-incoming-slot-${i}`;
        const label = document.createElement("span");
        label.className = "wp-incoming-slot-from";
        label.textContent = callerDisplay(entry.from, entry.name);
        const answer = callKey({
          icon: "phone",
          cls: "wp-call-accept",
          label: t("accept"),
          onClick: () => {
            if (slotActions) slotActions.answer(i);
          },
        });
        const reject = callKey({
          icon: "phone",
          iconClass: "wp-call-ic-hangup",
          cls: "wp-call-reject",
          label: t("reject"),
          onClick: () => {
            if (slotActions) slotActions.reject(i);
          },
        });
        row.append(callerAvatar(entry.from), label, answer, reject);
        els.incomingQueue.append(row);
      }
    },
  );
}

// renderIncomingAvatar fills the takeover's avatar with the caller's
// identity: the shell's hue class and the same label rule as the thread
// list, so the ring names the person the way Messages does.
/** @param {string} from */
function renderIncomingAvatar(from) {
  const avatar = /** @type {HTMLElement | null} */ (
    els.incoming.querySelector(".wp-incoming-avatar")
  );
  if (!avatar) return;
  const source = callerAvatar(from);
  avatar.className = source.className.replace(
    "wp-call-avatar",
    "wp-incoming-avatar",
  );
  avatar.textContent = source.textContent;
}

export function hideIncomingBanner() {
  focusAfterReplace(
    els.incoming,
    () => {
      const live = /** @type {HTMLElement | null} */ (
        document.querySelector(
          ".call-card:not(.wp-ended-card) .wp-call-controls button",
        )
      );
      return live || els.dest;
    },
    () => {
      els.incoming.hidden = true;
      setIncomingFocusMode(false);
      if (els.incomingQueue) els.incomingQueue.replaceChildren();
    },
  );
}

/** @param {string} number */
export function dialFromUi(number) {
  els.dest.value = number;
  els.dialForm.requestSubmit();
}

// whoamiLine renders the signed-in identity: the human's name plus the
// ACTIVE line's number (the line you act from), the bare extension
// otherwise. It lives in this NEUTRAL module (not the passkey feature
// module) because BOTH login paths render it — the resume path and the
// passkey path carry the same fields. The user's OTHER lines live in
// the switcher beside this line, not in a flattened number join.
/**
 * @param {IslandSessionIdentity} data
 * @returns {string}
 */
export function whoamiLine(data) {
  const active = data.did || `${data.extension}@${sipDomain}`;
  if (data.display_name) {
    return `${data.display_name} · ${active}`;
  }
  return active;
}

// The diagnostics gear (K5): collapses the ICE panel + event log on
// request. Ships OPEN — the E2E and the operator runbook must never
// meet a hidden diagnostics tree — and persists the choice, the same
// key style as the theme/extension precedents.
const ADVANCED_COLLAPSED_KEY = "wp-advanced-collapsed";

export function initAdvancedToggle() {
  const toggle = $("wp-adv-toggle");
  const advanced = $("wp-advanced");
  if (!toggle || !advanced) return;

  /** @param {boolean} collapsed */
  const apply = (collapsed) => {
    advanced.hidden = collapsed;
    toggle.setAttribute("aria-expanded", collapsed ? "false" : "true");
  };
  apply(localStorage.getItem(ADVANCED_COLLAPSED_KEY) === "1");

  toggle.addEventListener("click", () => {
    const collapsed = localStorage.getItem(ADVANCED_COLLAPSED_KEY) !== "1";
    localStorage.setItem(ADVANCED_COLLAPSED_KEY, collapsed ? "1" : "0");
    apply(collapsed);
  });
}
