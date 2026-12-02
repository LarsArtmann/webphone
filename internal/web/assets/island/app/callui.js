// The call surface's component vocabulary (2026-12-02 rebuild): the
// pieces the call card, the incoming takeover and the device popover
// share, so the island speaks the shell's grammar instead of its own.
//
//   icons    — cloned from the server-rendered sheet (phone.templ renders
//              the templ-components icons package once; the island clones
//              the nodes). ONE source: the library's paths, never a
//              hand-copied twin in JS.
//   avatars  — the shell's `.wp-avatar wp-av-h<deg>` pair, seeded by the
//              same hash and label rule as views/helpers.go, so a peer
//              looks identical in the thread list, the call card and the
//              ringing banner.
//   keys     — the icon-plus-label control every in-call action uses.

import { contactName } from "./config.js";

/**
 * Clone one icon out of the served sheet. Unknown name, a missing sheet
 * (a page that renders no island) or a stub DOM all degrade to a blank
 * `wp-icon` span: the control keeps its text label either way.
 * @param {string} name
 * @param {string} [extraClass]
 * @returns {HTMLElement}
 */
export function callIcon(name, extraClass = "") {
  const sheet = document.getElementById("wp-call-icons");
  const slot =
    sheet && typeof sheet.querySelector === "function"
      ? sheet.querySelector(`[data-icon="${name}"]`)
      : null;
  const source =
    slot && slot.firstElementChild ? slot.firstElementChild : null;
  if (source && typeof source.cloneNode === "function") {
    const clone = /** @type {HTMLElement} */ (source.cloneNode(true));
    if (extraClass) clone.classList.add(extraClass);
    return clone;
  }
  const blank = document.createElement("span");
  blank.className = extraClass ? `wp-icon ${extraClass}` : "wp-icon";
  blank.setAttribute("aria-hidden", "true");
  return blank;
}

// avatarHueClass mirrors views/helpers.go avatarHueClass: the same
// 31-multiplier rolling hash, the same 10-degree buckets.
/** @param {string} seed @returns {string} */
export function avatarHueClass(seed) {
  let sum = 0;
  for (const ch of String(seed)) sum = (sum * 31 + ch.charCodeAt(0)) % 360;
  return `wp-av-h${Math.floor(sum / 10) * 10}`;
}

// avatarLabel mirrors views/helpers.go avatarFor: the last two digits
// for a number, the first letters of a name's words, "?" for a blank.
/** @param {string} nameOrNumber @returns {string} */
export function avatarLabel(nameOrNumber) {
  const trimmed = String(nameOrNumber).trim();
  if (!trimmed) return "?";
  if (/^[+\d]/.test(trimmed)) {
    const digits = trimmed.replace(/\D/g, "");
    if (!digits.length) return "+";
    return digits.length === 1 ? digits : digits.slice(-2);
  }
  const letters = [];
  let wantLetter = true;
  for (const rune of trimmed) {
    if (rune === " ") {
      wantLetter = true;
      continue;
    }
    if (!wantLetter) continue;
    letters.push(rune);
    wantLetter = false;
    if (letters.length === 2) break;
  }
  return letters.join("") || "?";
}

// callerIdentity splits a remote party into the card's two lines: the
// contact name ("" for an unknown caller) and the number. The name is
// the seed when there is one, so a saved contact keeps its tint even
// when the number is rewritten.
/**
 * @param {string} target
 * @returns {{name: string, number: string, seed: string}}
 */
export function callerIdentity(target) {
  const name = contactName(target);
  return { name, number: String(target), seed: name || String(target) };
}

/** @param {string} target @returns {HTMLSpanElement} */
export function callerAvatar(target) {
  const { seed } = callerIdentity(target);
  const avatar = document.createElement("span");
  avatar.className = `wp-avatar wp-call-avatar ${avatarHueClass(seed)}`;
  avatar.textContent = avatarLabel(seed);
  avatar.setAttribute("aria-hidden", "true");
  return avatar;
}

/**
 * One in-call control: a round icon key with a text label under it.
 * `pressed` is the settled toggle state (muted, held): it rides
 * aria-pressed AND the wp-on class, so the look and the accessible state
 * cannot disagree.
 * @param {{
 *   icon: string,
 *   label: string,
 *   cls?: string,
 *   iconClass?: string,
 *   pressed?: boolean,
 *   disabled?: boolean,
 *   onClick: (event: MouseEvent) => void,
 * }} spec
 * @returns {HTMLButtonElement}
 */
export function callKey({
  icon,
  label,
  cls = "",
  iconClass = "",
  pressed = false,
  disabled = false,
  onClick,
}) {
  const key = document.createElement("button");
  key.type = "button";
  key.className = `wp-call-key${cls ? ` ${cls}` : ""}`;
  key.setAttribute("aria-label", label);
  key.title = label;
  setPressed(key, pressed);
  key.disabled = disabled;
  const glyph = document.createElement("span");
  glyph.className = "wp-call-key-face";
  glyph.setAttribute("aria-hidden", "true");
  glyph.append(callIcon(icon, iconClass));
  const text = document.createElement("span");
  text.className = "wp-call-key-label";
  text.textContent = label;
  key.append(glyph, text);
  key.addEventListener("click", onClick);
  return key;
}

/**
 * @param {HTMLElement} key
 * @param {boolean} pressed
 */
export function setPressed(key, pressed) {
  key.classList.toggle("wp-on", pressed);
  key.setAttribute("aria-pressed", pressed ? "true" : "false");
}

/**
 * Relabel a key in place (icon, text, tooltip and the glyph's own
 * class) — the one path every label swap takes.
 * @param {HTMLElement} key
 * @param {string} label
 * @param {string} [icon]
 * @param {string} [iconClass]
 */
export function relabelKey(key, label, icon, iconClass = "") {
  key.setAttribute("aria-label", label);
  key.title = label;
  const text = key.querySelector(".wp-call-key-label");
  if (text) text.textContent = label;
  if (icon) {
    const face = key.querySelector(".wp-call-key-face");
    if (face) {
      face.replaceChildren(callIcon(icon, iconClass));
      face.setAttribute("aria-hidden", "true");
    }
  }
}
