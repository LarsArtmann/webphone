// callui.js — the call surface's shared vocabulary (2026-12-02 rebuild):
// avatars mirror the server's helpers.go hash + label rules so a peer
// looks identical in the thread list, the call card and the ringing
// banner; keys carry icon + label + a settled pressed state that the
// look and aria-pressed cannot disagree about.
import test from "node:test";
import assert from "node:assert/strict";

import { installBrowserGlobals } from "./helpers.mjs";

const doc = installBrowserGlobals();

const config = await import("../island/app/config.js");
const {
  avatarHueClass,
  avatarLabel,
  callIcon,
  callerAvatar,
  callerIdentity,
  callKey,
  relabelKey,
  setPressed,
} = await import("../island/app/callui.js");

// The reference values are helpers.go's arithmetic worked by hand
// (sum = (sum*31 + rune) % 360, bucketed to 10 degrees), so a drift on
// either side of the wire shows up here as a tint mismatch.
const hueVectors = [
  ["+441632960961", "wp-av-h40"],
  ["+493012345678", "wp-av-h280"],
  ["Marta Jensen", "wp-av-h210"],
  ["1001", "wp-av-h100"],
  ["M\u00fcller", "wp-av-h220"],
];

test("avatarHueClass buckets the rolling hash like helpers.go", () => {
  for (const [seed, want] of hueVectors) {
    assert.equal(avatarHueClass(seed), want, `hue class for ${seed}`);
  }
  assert.equal(avatarHueClass(""), "wp-av-h0", "a blank seed is hue 0");
  assert.notEqual(
    avatarHueClass("Anna"),
    avatarHueClass("Bolt"),
    "different seeds land in different buckets",
  );
  for (const [seed] of hueVectors) {
    assert.match(
      avatarHueClass(seed),
      /^wp-av-h(?:0|[1-9]0|[12]\d0|3[0-5]0)$/,
      "the class names a 10-degree bucket",
    );
  }
});

test("avatarLabel mirrors helpers.go avatarFor", () => {
  assert.equal(avatarLabel("+441632960961"), "61", "numbers show the last two digits");
  assert.equal(avatarLabel("7"), "7", "a single digit stays single");
  assert.equal(avatarLabel("+"), "+", "a signum without digits");
  assert.equal(avatarLabel("Marta Jensen"), "MJ", "two words -> two initials");
  assert.equal(avatarLabel("  Ada   Lovelace  "), "AL", "runs of spaces collapse");
  assert.equal(avatarLabel("Cher"), "C", "one word -> one initial");
  assert.equal(avatarLabel(""), "?", "blank asks");
  assert.equal(avatarLabel("   "), "?", "whitespace is blank");
});

test("callerIdentity splits a remote into name + number + tint seed", () => {
  const unknown = callerIdentity("+493012345678");
  assert.deepEqual(unknown, {
    name: "",
    number: "+493012345678",
    seed: "+493012345678",
  });
  const { setExtraContacts } = config;
  setExtraContacts([{ name: "Marta Jensen", number: "+493012345678" }]);
  const known = callerIdentity("+493012345678");
  assert.deepEqual(known, {
    name: "Marta Jensen",
    number: "+493012345678",
    seed: "Marta Jensen",
  });
  setExtraContacts([]);
});

test("callerAvatar wears the shell's avatar pair with the label rule", () => {
  const avatar = callerAvatar("+441632960961");
  assert.equal(avatar.className, "wp-avatar wp-call-avatar wp-av-h40");
  assert.equal(avatar.textContent, "61");
  assert.equal(avatar.getAttribute("aria-hidden"), "true", "decorative beside the name");
});

test("callKey builds one icon-plus-label control", () => {
  const clicks = [];
  const key = callKey({
    icon: "mic",
    label: "Mute",
    cls: "mute-btn",
    iconClass: "wp-call-ic-x",
    onClick: (event) => clicks.push(event),
  });
  assert.equal(key.type, "button");
  assert.equal(key.className, "wp-call-key mute-btn");
  assert.equal(key.getAttribute("aria-label"), "Mute", "the accessible name");
  assert.equal(key.title, "Mute", "the tooltip says the same");
  assert.equal(key.disabled, false, "enabled by default");
  assert.equal(
    key.querySelector(".wp-call-key-label").textContent,
    "Mute",
    "the visible label",
  );
  const face = key.querySelector(".wp-call-key-face");
  assert.equal(face.getAttribute("aria-hidden"), "true", "the glyph never speaks twice");
  assert.equal(
    face.children[0].className,
    "wp-icon wp-call-ic-x",
    "the icon degrades to a blank sheet slot under the stub DOM",
  );
  assert.equal(key.getAttribute("aria-pressed"), "false", "an action key is not pressed");
  assert.equal(key.classList.contains("wp-on"), false);

  key.click();
  assert.equal(clicks.length, 1, "one click reaches the handler");

  const disabled = callKey({
    icon: "phone",
    label: "End",
    pressed: true,
    disabled: true,
    onClick: () => {},
  });
  assert.equal(disabled.disabled, true, "disabled propagates");
  assert.equal(disabled.getAttribute("aria-pressed"), "true", "pressed at birth");
  assert.equal(disabled.classList.contains("wp-on"), true);
});

test("setPressed keeps the look and aria-pressed in one step", () => {
  const key = callKey({ icon: "pause", label: "Hold", onClick: () => {} });
  setPressed(key, true);
  assert.equal(key.getAttribute("aria-pressed"), "true");
  assert.equal(key.classList.contains("wp-on"), true);
  setPressed(key, false);
  assert.equal(key.getAttribute("aria-pressed"), "false");
  assert.equal(key.classList.contains("wp-on"), false);
});

test("relabelKey swaps every label channel in place", () => {
  const key = callKey({ icon: "pause", label: "Hold", onClick: () => {} });
  const before = key.querySelector(".wp-call-key-face");
  relabelKey(key, "Resume", "play", "wp-call-ic-resume");
  assert.equal(key.getAttribute("aria-label"), "Resume");
  assert.equal(key.title, "Resume");
  assert.equal(key.querySelector(".wp-call-key-label").textContent, "Resume");
  const face = key.querySelector(".wp-call-key-face");
  assert.equal(face, before, "the face node is kept, its content replaced");
  assert.equal(face.getAttribute("aria-hidden"), "true");
  assert.equal(face.children[0].className, "wp-icon wp-call-ic-resume");

  relabelKey(key, "Holding…");
  assert.equal(key.querySelector(".wp-call-key-label").textContent, "Holding…");
  assert.equal(
    face.children[0].className,
    "wp-icon wp-call-ic-resume",
    "no icon argument keeps the glyph",
  );
});

test("callIcon degrades to a blank aria-hidden span without a sheet", () => {
  assert.equal(doc.getElementById("wp-call-icons").children.length, 0);
  const icon = callIcon("phone", "wp-call-ic-hangup");
  assert.equal(icon.className, "wp-icon wp-call-ic-hangup");
  assert.equal(icon.getAttribute("aria-hidden"), "true");
  const bare = callIcon("phone");
  assert.equal(bare.className, "wp-icon");
});
