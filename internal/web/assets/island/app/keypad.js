// The dial pad serves BOTH contexts with ONE node. At home (below the
// calls column) its keys compose the destination field — the pre-call
// pad; moved into a focused call's sheet (calls.js owns the move) the
// same keys send DTMF. The mode is read from the DOM position, so there
// is no second state flag for calls.js and keypad.js to disagree about.

import { sendDtmf } from "./calls.js";
import { els } from "./ui.js";

const LONG_PRESS_MS = 500;

/** @returns {"compose" | "dtmf"} */
export function keypadMode() {
  return els.keypad.closest(".wp-call-sheet") ? "dtmf" : "compose";
}

// The pad taps deliberately leave #dest UNfocused: on a phone, focusing
// the field would pop the OS keyboard over the pad. The dispatched input
// event still drives the typeahead and the dial-hint preview.
function dispatchDestInput() {
  els.dest.dispatchEvent(new Event("input", { bubbles: true }));
}

/** @param {string} tone */
export function composeTone(tone) {
  els.dest.value += tone;
  dispatchDestInput();
}

export function composeBackspace() {
  if (!els.dest.value) return;
  els.dest.value = els.dest.value.slice(0, -1);
  dispatchDestInput();
}

/**
 * Wires the pad's keys and the dial row's backspace. `longPressMs` is a
 * test hook; the shipped gesture is the 500ms phone standard.
 * @param {{ longPressMs?: number }} [options]
 */
export function wireKeypad(options = {}) {
  const longPressMs = options.longPressMs ?? LONG_PRESS_MS;
  // The long-press's synthetic "+" must not ALSO insert a "0" through
  // the click that follows pointerup. A fresh press always clears a
  // stale flag, so a released long-press that never produced a click
  // cannot swallow the next tap.
  /** @type {boolean} */
  let suppressClick = false;
  /** @type {ReturnType<typeof setTimeout> | null} */
  let pressTimer = null;
  const cancelPress = () => {
    if (pressTimer) {
      clearTimeout(pressTimer);
      pressTimer = null;
    }
  };

  els.keypad.querySelectorAll("button[data-tone]").forEach((node) => {
    const button = /** @type {HTMLButtonElement} */ (node);
    button.addEventListener("click", () => {
      if (suppressClick) {
        suppressClick = false;
        return;
      }
      const tone = button.dataset.tone || "";
      if (keypadMode() === "dtmf") sendDtmf(tone);
      else composeTone(tone);
    });
    // A held key must not pop a browser context menu or select its label
    // mid-long-press (the 0 key's gesture depends on a clean hold).
    button.addEventListener("contextmenu", (event) => event.preventDefault());
    if (button.dataset.tone === "0") {
      button.addEventListener("pointerdown", () => {
        suppressClick = false;
        cancelPress();
        if (keypadMode() !== "compose") return;
        pressTimer = setTimeout(() => {
          pressTimer = null;
          suppressClick = true;
          composeTone("+");
        }, longPressMs);
      });
      for (const type of ["pointerup", "pointercancel", "pointerleave"]) {
        button.addEventListener(type, cancelPress);
      }
    }
  });

  const back = els.dialForm.querySelector(".wp-dial-back");
  if (back) {
    back.addEventListener("click", composeBackspace);
  }
}
