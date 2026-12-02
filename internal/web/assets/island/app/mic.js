// The chosen microphone (the devices popover writes it, see audioout.js
// MIC_KEY): the pick rides every acquisition — the warm-up AND the
// session's own media request — so a call never opens the browser's
// default device while the owner picked another. Read at use time, never
// cached: a pick made mid-page applies to the next acquisition.
const MIC_KEY = "wp-mic";

/** @returns {string} */
function chosenMic() {
  try {
    return localStorage.getItem(MIC_KEY) || "";
  } catch {
    // Private-mode storage: the browser's default microphone.
    return "";
  }
}

/**
 * The audio constraints for every microphone acquisition: the chosen
 * device pinned exactly, or the browser default.
 * @returns {MediaStreamConstraints}
 */
export function micConstraints() {
  const deviceId = chosenMic();
  return {
    video: false,
    audio: deviceId ? { deviceId: { exact: deviceId } } : true,
  };
}

/** @type {MediaStream | null} */
let warmStream = null;
let warmToken = 0;
/** @type {ReturnType<typeof setTimeout> | null} */
let warmTimer = null;

/** @param {MediaStream} stream */
function trackEnded(stream) {
  return () => {
    if (warmStream === stream) warmStream = null;
  };
}

/** @param {MediaStream} stream */
function adopt(stream) {
  warmStream = stream;
  for (const track of stream.getTracks()) {
    track.addEventListener("ended", trackEnded(stream));
  }
}

/** @param {MediaStream} stream */
function discard(stream) {
  for (const track of stream.getTracks()) track.stop();
}

function clearWarmTimer() {
  if (warmTimer) clearTimeout(warmTimer);
  warmTimer = null;
}

// scheduleWarmExpiry bounds a DECAYING warm (the dial-focus kind):
// dial intent goes stale, and an unbounded warm would keep the mic
// indicator lit long after the user abandoned dialing. The identity
// guard means an expired timer can never kill a LATER warm (e.g. the
// incoming-call one, which carries no TTL — a ring may outlast any
// sensible dial window).
/**
 * @param {MediaStream} stream
 * @param {number} ttlMs
 */
function scheduleWarmExpiry(stream, ttlMs) {
  clearWarmTimer();
  warmTimer = setTimeout(() => {
    warmTimer = null;
    if (warmStream === stream) releaseWarmMic();
  }, ttlMs);
}

// warmMic starts the pre-acquisition. ttlMs > 0 arms an expiry: if the
// stream is neither consumed (takeWarmMic) nor released by then, it is
// returned to the device — the caller expresses how long its intent
// stays fresh (dial focus: seconds-to-a-minute; incoming ring: no TTL,
// the caller-gave-up/reject paths own the release).
/** @param {number} [ttlMs] */
export function warmMic(ttlMs = 0) {
  if (warmStream || warmToken) return;
  const mediaDevices = navigator.mediaDevices;
  if (!mediaDevices || !mediaDevices.getUserMedia) return;
  const token = ++warmToken;
  mediaDevices
    .getUserMedia(micConstraints())
    .then((stream) => {
      if (token !== warmToken) {
        discard(stream);
        return;
      }
      adopt(stream);
      if (ttlMs > 0) scheduleWarmExpiry(stream, ttlMs);
    })
    .catch(() => {
      // Denial surfaces through the call setup path; warming is
      // best-effort pre-acquisition.
    })
    .finally(() => {
      if (token === warmToken) warmToken = 0;
    });
}

export function releaseWarmMic() {
  if (warmStream) discard(warmStream);
  warmStream = null;
  warmToken = 0;
  clearWarmTimer();
}

/** @returns {MediaStream | null} */
export function takeWarmMic() {
  const stream = warmStream;
  warmStream = null;
  warmToken = 0;
  clearWarmTimer();
  return stream;
}

/**
 * @param {MediaStreamConstraints} [constraints]
 * @returns {Promise<MediaStream>}
 */
export function micMediaStreamFactory(constraints) {
  const asked = constraints ?? {};
  if (constraints && !asked.audio && !asked.video) {
    return Promise.resolve(new MediaStream());
  }
  const wantAudio = Boolean(asked.audio);
  const warm = wantAudio && !asked.video ? takeWarmMic() : null;
  if (warm) return Promise.resolve(warm);
  const mediaDevices = navigator.mediaDevices;
  if (!mediaDevices || !mediaDevices.getUserMedia) {
    return Promise.reject(
      new Error("Media devices not available in insecure contexts."),
    );
  }
  // An audio ask without its own device pin takes the owner's pick —
  // but ONLY the audio half: every other key the caller handed (video,
  // advanced, …) passes through untouched, and with no pick stored the
  // caller's own constraints go to the browser as-is.
  const deviceId = chosenMic();
  if (wantAudio && asked.audio === true && deviceId) {
    return mediaDevices.getUserMedia({
      ...asked,
      audio: { deviceId: { exact: deviceId } },
    });
  }
  return mediaDevices.getUserMedia(asked);
}
