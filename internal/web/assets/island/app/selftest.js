// Pre-call device check (M25 A10): one button in the advanced
// diagnostics area proves the audio path BEFORE the first call — the
// mic permission, a live stream, what the browser actually applied to
// it, and the speaker count. The check acquires with the SAME
// constraints a call uses (mic.js), so it proves the owner's picked
// microphone, not the browser's default one, and a stale pick fails
// here instead of at the next call. The stream is released
// immediately: the check BORROWS the devices, it never holds them (the
// mic indicator must go dark again). #log copy is English — operator
// diagnostics, the same policy as every #log line.
import { $, log } from "./ui.js";
import { micConstraints } from "./mic.js";

/**
 * The processing flags a microphone track reports in its settings. The
 * first three are the WebRTC defaults (on in every current browser);
 * `voiceIsolation` is the mediacapture-extensions name Chrome 123+
 * lists and only a platform with a system denoiser turns on.
 * @type {Array<keyof MediaTrackSettings>}
 */
const PROCESSING_FLAGS = [
  "echoCancellation",
  "noiseSuppression",
  "autoGainControl",
  "voiceIsolation",
];

// appliedSettings names what the browser delivered for a track: the
// constraints ask, the settings say. A flag the build does not expose
// stays off the line instead of printing "undefined".
/**
 * @param {MediaStreamTrack} track
 * @returns {string} "" when the track reports no settings
 */
function appliedSettings(track) {
  if (typeof track.getSettings !== "function") return "";
  let settings;
  try {
    settings = track.getSettings();
  } catch {
    return "";
  }
  const parts = [];
  if (settings.sampleRate) parts.push(`${settings.sampleRate / 1000} kHz`);
  if (settings.channelCount) {
    parts.push(
      settings.channelCount === 1 ? "mono" : `${settings.channelCount} ch`,
    );
  }
  for (const flag of PROCESSING_FLAGS) {
    if (typeof settings[flag] === "boolean") {
      parts.push(`${flag}=${settings[flag] ? "on" : "off"}`);
    }
  }
  return parts.join(", ");
}

// acquisitionFailure explains the two failures an operator can fix
// from the devices menu; every other name speaks for itself.
/** @param {string} reason */
function acquisitionHint(reason) {
  if (reason === "OverconstrainedError" || reason === "NotFoundError") {
    return " — the picked microphone is gone; pick it again under the output device";
  }
  return "";
}

export async function runDeviceCheck() {
  log("device check: starting");
  const media = navigator.mediaDevices;
  if (!media || typeof media.getUserMedia !== "function") {
    log("device check: media devices unavailable in this browser", "error");
    return;
  }
  try {
    const stream = await media.getUserMedia(micConstraints());
    const tracks = stream.getTracks();
    const track = tracks[0];
    const label = track && track.label ? ` (${track.label})` : "";
    const applied = track ? appliedSettings(track) : "";
    for (const open of tracks) open.stop();
    log(`device check: microphone OK${label}${applied ? ` — ${applied}` : ""}`);
  } catch (err) {
    // A rejected getUserMedia throws a DOMException (or, in a broken
    // embedder, anything at all): read the name defensively, never
    // assume an Error.
    const failure = /** @type {{ name?: string }} */ (err);
    const reason = failure && failure.name ? failure.name : "error";
    log(
      `device check: microphone FAILED — ${reason}${acquisitionHint(reason)}`,
      "error",
    );
    return;
  }
  if (typeof media.enumerateDevices !== "function") return;
  try {
    const devices = await media.enumerateDevices();
    const outputs = devices.filter((device) => device.kind === "audiooutput");
    log(`device check: ${outputs.length} audio output(s) visible`);
  } catch {
    log("device check: could not enumerate outputs", "warn");
  }
}

// initDeviceCheck wires the button: the check runs disabled-while-
// pending so a double click cannot stack two acquisitions.
/** @returns {void} */
export function initDeviceCheck() {
  const button = $("wp-devtest-btn");
  if (!button) return;
  button.addEventListener("click", () => {
    button.disabled = true;
    runDeviceCheck().finally(() => {
      button.disabled = false;
    });
  });
}
