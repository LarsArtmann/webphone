// ICE/media diagnostics for the focused call: live stats (selected
// candidate pair types, RTT, loss, jitter, codec) plus plain-language
// hints — NAT/ICE is this stack's #1 failure mode, so the panel says
// WHAT to suspect instead of only showing numbers.
//
// Audio quality is read over a sliding window (the last ~10 s), never
// over the whole call: getStats() counters are cumulative, so a call-long
// average keeps answering "fine" through the dip that started a minute
// ago.

import { t } from "./i18n.js";
import { setupSummary } from "./pcsetup.js";
import { sessions, state } from "./state.js";
import { els } from "./ui.js";

/** The window every quality rate is measured over. */
const QUALITY_WINDOW_MS = 10_000;
/** A shorter window has seen too few packets for a rate to become a hint
 * (a call's first seconds always conceal a little while buffers fill). */
const QUALITY_HINT_AFTER_MS = 5_000;
/** Share of lost packets, either direction, that reads as a bad network. */
const LOSS_HINT_PERCENT = 2;
/** Share of synthesized audio that reads as audible dropouts. */
const CONCEALMENT_HINT_PERCENT = 2;
/** Round-trip time past which a conversation audibly lags. */
const RTT_HINT_MS = 300;

// First-media timestamps per peer connection: the polled counterpart to
// pcsetup's event marks (setup timing needs both — events catch the
// sub-second gathering phase, only the poll sees bytes actually flow).
/** @type {WeakMap<RTCPeerConnection, number>} */
const firstMediaByPC = new WeakMap();

/** The retained audio counters per peer connection, oldest first. */
/** @type {WeakMap<RTCPeerConnection, IslandAudioCounters[]>} */
const audioWindows = new WeakMap();

/**
 * @param {RTCPeerConnection} pc
 * @param {number} bytesReceived
 * @returns {number | null}
 */
function noteFirstMedia(pc, bytesReceived) {
  if (bytesReceived > 0 && !firstMediaByPC.has(pc)) {
    firstMediaByPC.set(pc, Date.now());
  }
  return firstMediaByPC.get(pc) ?? null;
}

// setupLine composes the one-time setup story from the event marks
// (gather duration, ICE connect) and the first-media timestamp, all
// measured from gathering start — the moment media setup began. On the
// answering side that is effectively accept→speak.
/**
 * @param {RTCPeerConnection} pc
 * @param {number | null} firstMediaAt
 * @returns {string | null}
 */
function setupLine(pc, firstMediaAt) {
  const setup = setupSummary(pc);
  // gatheringStartedAt is the baseline every "+X s" is measured from: an
  // instrumented PC whose gathering had not started yet cannot express a
  // setup story, and rendering one would print "NaN s" (the type gate
  // caught this hole — previously reachable only in theory).
  if (!setup || setup.gatheringStartedAt == null) return null;
  const baseline = setup.gatheringStartedAt;
  /** @param {number} ts */
  const secondsFrom = (ts) => `${((ts - baseline) / 1000).toFixed(1)} s`;
  const parts = [];
  if (setup.gatherMs != null) parts.push(`gather ${setup.gatherMs} ms`);
  else if (setup.gatherCapped)
    parts.push("gather capped (>1 s, partial candidates)");
  if (setup.iceConnectedAt)
    parts.push(`ice +${secondsFrom(setup.iceConnectedAt)}`);
  if (firstMediaAt) parts.push(`first media +${secondsFrom(firstMediaAt)}`);
  return parts.length ? `setup: ${parts.join("  ·  ")}` : null;
}

/**
 * @param {RTCStatsReport} stats
 * @param {string} candidateId
 * @returns {string}
 */
function candidateTypeOf(stats, candidateId) {
  const candidate = /** @type {IslandRtcStat | undefined} */ (
    stats.get(candidateId)
  );
  return candidate ? `${candidate.candidateType || "?"}` : "?";
}

// delta is the change of one cumulative counter across the window. A
// counter that is unknown at either end, or went backwards (a new media
// section after a re-INVITE restarts it), answers null so the caller
// voids the window instead of printing a negative or an invented rate.
/**
 * @param {number | null | undefined} current
 * @param {number | null | undefined} previous
 * @returns {number | null}
 */
function delta(current, previous) {
  if (current == null || previous == null || current < previous) {
    return null;
  }
  return current - previous;
}

// audioRates folds the retained samples of one peer connection into
// window rates and files the new sample. The first sample of a window
// answers every rate as unknown.
/**
 * @param {RTCPeerConnection} pc
 * @param {IslandAudioCounters} now
 * @returns {IslandAudioRates}
 */
function audioRates(pc, now) {
  const unknown = {
    warm: false,
    lossInPct: null,
    lossOutPct: null,
    concealedPct: null,
    inKbps: null,
    outKbps: null,
    bufferMs: null,
  };
  const kept = (audioWindows.get(pc) ?? []).filter(
    (sample) => now.at - sample.at <= QUALITY_WINDOW_MS,
  );
  const first = kept[0];
  if (!first) {
    audioWindows.set(pc, [now]);
    return unknown;
  }
  const lostIn = delta(now.lostIn, first.lostIn);
  const received = delta(now.received, first.received);
  const sent = delta(now.sent, first.sent);
  const bytesIn = delta(now.bytesIn, first.bytesIn);
  const bytesOut = delta(now.bytesOut, first.bytesOut);
  const concealed = delta(now.concealed, first.concealed);
  const samples = delta(now.samples, first.samples);
  const delay = delta(now.delay, first.delay);
  const emitted = delta(now.emitted, first.emitted);
  if (
    lostIn == null ||
    received == null ||
    sent == null ||
    bytesIn == null ||
    bytesOut == null ||
    concealed == null ||
    samples == null ||
    delay == null ||
    emitted == null
  ) {
    // A restarted counter: this sample is the new baseline.
    audioWindows.set(pc, [now]);
    return unknown;
  }
  // The PBX's view of our uplink arrives with its first receiver report —
  // sometimes after the window opened — and stays unknown on a leg that
  // sends none. It is measured from the oldest retained sample that
  // carries it (never voiding the rest), and the sent-packet total it is
  // weighed against spans the same samples.
  const firstOut = kept.find((sample) => sample.lostOut != null);
  const lostOut =
    now.lostOut == null || !firstOut
      ? null
      : delta(now.lostOut, firstOut.lostOut);
  const sentOut = firstOut ? delta(now.sent, firstOut.sent) : null;
  audioWindows.set(pc, [...kept, now]);
  const spanSec = (now.at - first.at) / 1000;
  /** @param {number} bytes */
  const kbps = (bytes) => (spanSec <= 0 ? null : (bytes * 8) / spanSec / 1000);
  /** @param {number} lost @param {number} total */
  const percent = (lost, total) => (total > 0 ? (100 * lost) / total : 0);
  return {
    warm: now.at - first.at >= QUALITY_HINT_AFTER_MS,
    lossInPct: percent(lostIn, lostIn + received),
    lossOutPct:
      lostOut == null || sentOut == null
        ? null
        : percent(lostOut, lostOut + sentOut),
    concealedPct: percent(concealed, concealed + samples),
    inKbps: kbps(bytesIn),
    outKbps: kbps(bytesOut),
    bufferMs: emitted > 0 ? (delay / emitted) * 1000 : null,
  };
}

// negotiatedCodec names the codec a stream actually runs, read through
// the stream's codecId — never "the first audio codec in the report",
// which lists every codec the far end offered.
/**
 * @param {RTCStatsReport} stats
 * @param {IslandRtcStat | null} stream
 * @returns {{ label: string; isOpus: boolean | null }}
 */
function negotiatedCodec(stats, stream) {
  const codec =
    stream && stream.codecId
      ? /** @type {IslandRtcStat | undefined} */ (stats.get(stream.codecId))
      : undefined;
  if (!codec || !codec.mimeType) return { label: "", isOpus: null };
  const name = codec.mimeType.replace(/^audio\//i, "");
  // G.722 is declared with an 8 kHz clock and carries 16 kHz audio. The
  // channel count stays off the label: Opus is declared "opus/48000/2"
  // even for the mono stream a call runs.
  const kHz = codec.clockRate ? codec.clockRate / 1000 : null;
  const label = [
    name,
    kHz != null ? `${/^g722$/i.test(name) ? kHz * 2 : kHz} kHz` : "",
  ]
    .filter(Boolean)
    .join(" ");
  return { label, isOpus: /^opus$/i.test(name) };
}

/**
 * @param {IslandIceSummary} summary
 * @returns {string[]}
 */
function iceHints(summary) {
  const hints = [];
  const pair = summary.selectedPair ? summary.selectedPairData : null;
  if (summary.localType === "relay" || summary.remoteType === "relay") {
    hints.push(t("iceRelay"));
  } else if (summary.localType === "srflx" || summary.remoteType === "srflx") {
    hints.push(t("iceSrflx"));
  } else if (summary.localType === "host") {
    hints.push(t("iceHost"));
  } else if (
    (pair && pair.state === "failed") ||
    summary.iceState === "failed"
  ) {
    hints.push(t("iceFailed"));
  } else {
    hints.push(t("iceNoMedia"));
  }
  const { rates } = summary;
  // Loss and concealment hints wait for a window long enough to mean
  // something; latency and codec are facts the moment they are known.
  if (rates.warm) {
    if ((rates.lossInPct ?? 0) >= LOSS_HINT_PERCENT) {
      hints.push(t("iceLossIn")(rates.lossInPct?.toFixed(1)));
    }
    if ((rates.lossOutPct ?? 0) >= LOSS_HINT_PERCENT) {
      hints.push(t("iceLossOut")(rates.lossOutPct?.toFixed(1)));
    }
    if ((rates.concealedPct ?? 0) >= CONCEALMENT_HINT_PERCENT) {
      hints.push(t("iceConcealed")(rates.concealedPct?.toFixed(1)));
    }
  }
  if (summary.rtt != null && summary.rtt * 1000 >= RTT_HINT_MS) {
    hints.push(t("iceRtt")(String(Math.round(summary.rtt * 1000))));
  }
  if (summary.codecIsOpus === false) {
    hints.push(t("iceCodec")(summary.codec));
  }
  return hints;
}

/**
 * @param {number | null} seconds
 * @returns {string}
 */
function msText(seconds) {
  return seconds != null ? `${Math.round(seconds * 1000)} ms` : "—";
}

/**
 * @param {number | null} rate kilobits per second
 * @returns {string}
 */
function bitrateText(rate) {
  return rate != null ? `${Math.round(rate)} kbps` : "—";
}

/**
 * @param {number | null} share
 * @returns {string}
 */
function percentText(share) {
  return share != null ? `${share.toFixed(1)}%` : "—";
}

async function updateIcePanel() {
  if (!state.focusedId) return;
  const entry = sessions.get(state.focusedId);
  const pc =
    entry && entry.session.sessionDescriptionHandler
      ? entry.session.sessionDescriptionHandler.peerConnection
      : null;
  if (!pc) return;
  let stats;
  try {
    stats = await pc.getStats();
  } catch {
    // getStats is a per-tick poll: one failed sample skips one ICE
    // summary and the next tick retries. Nothing user-visible is lost.
    return;
  }
  /** @type {IslandIceSummary} */
  const summary = {
    iceState: pc.iceConnectionState,
    selectedPair: null,
    selectedPairData: null,
    localType: "",
    remoteType: "",
    rtt: null,
    jitter: null,
    codec: "",
    codecIsOpus: null,
    bytesReceived: 0,
    rates: {
      warm: false,
      lossInPct: null,
      lossOutPct: null,
      concealedPct: null,
      inKbps: null,
      outKbps: null,
      bufferMs: null,
    },
  };
  /** @type {IslandRtcStat | null} */
  let inbound = null;
  /** @type {IslandRtcStat | null} */
  let outbound = null;
  /** @type {IslandRtcStat | null} */
  let remoteInbound = null;
  for (const stat of stats.values()) {
    if (stat.type === "transport" && stat.selectedCandidatePairId) {
      summary.selectedPair = stat.selectedCandidatePairId;
    }
    if (
      stat.type === "candidate-pair" &&
      (stat.selected || stat.nominated) &&
      stat.state === "succeeded"
    ) {
      summary.selectedPair = stat.id;
    }
    if (stat.kind !== "audio") continue;
    const audio = /** @type {IslandRtcStat} */ (stat);
    if (stat.type === "inbound-rtp") inbound = audio;
    else if (stat.type === "outbound-rtp") outbound = audio;
    else if (stat.type === "remote-inbound-rtp") remoteInbound = audio;
  }
  if (summary.selectedPair) {
    const pair = stats.get(summary.selectedPair);
    if (pair) {
      summary.selectedPairData = /** @type {IslandRtcStat} */ (pair);
      summary.rtt = pair.currentRoundTripTime ?? null;
      summary.localType = candidateTypeOf(stats, pair.localCandidateId);
      summary.remoteType = candidateTypeOf(stats, pair.remoteCandidateId);
    }
  }
  const codec = negotiatedCodec(stats, inbound ?? outbound);
  summary.codec = codec.label;
  summary.codecIsOpus = codec.isOpus;
  summary.jitter = inbound && inbound.jitter != null ? inbound.jitter : null;
  summary.bytesReceived = inbound?.bytesReceived ?? 0;
  summary.rates = audioRates(pc, {
    at: Date.now(),
    lostIn: inbound?.packetsLost ?? null,
    received: inbound?.packetsReceived ?? null,
    // What the PBX says it missed of our uplink, from its receiver reports.
    lostOut: remoteInbound?.packetsLost ?? null,
    sent: outbound?.packetsSent ?? null,
    bytesIn:
      inbound && inbound.bytesReceived != null
        ? inbound.bytesReceived + (inbound.headerBytesReceived ?? 0)
        : null,
    bytesOut:
      outbound && outbound.bytesSent != null
        ? outbound.bytesSent + (outbound.headerBytesSent ?? 0)
        : null,
    concealed: inbound?.concealedSamples ?? null,
    samples: inbound?.totalSamplesReceived ?? null,
    delay: inbound?.jitterBufferDelay ?? null,
    emitted: inbound?.jitterBufferEmittedCount ?? null,
  });
  const { rates } = summary;
  const firstMediaAt = noteFirstMedia(pc, summary.bytesReceived);
  const setup = setupLine(pc, firstMediaAt);
  const lines = [
    `ice: ${summary.iceState}  path: ${summary.localType || "?"} → ${summary.remoteType || "?"}`,
    `audio: ${summary.codec || "?"}  out ${bitrateText(rates.outKbps)}  in ${bitrateText(rates.inKbps)}  rtt ${msText(summary.rtt)}`,
    `quality (${Math.round(QUALITY_WINDOW_MS / 1000)} s):  loss ${percentText(rates.lossInPct)} in · ${percentText(rates.lossOutPct)} out · synthesized ${percentText(rates.concealedPct)} · jitter ${msText(summary.jitter)} · buffer ${rates.bufferMs != null ? `${Math.round(rates.bufferMs)} ms` : "—"}`,
  ];
  if (setup) lines.push(setup);
  const hints = iceHints(summary).map((hint) => `· ${hint}`);
  els.icePanel.replaceChildren(
    ...[...lines, ...hints].map((line) => {
      const div = document.createElement("div");
      if (line.startsWith("·")) div.className = "hintline";
      div.textContent = line;
      return div;
    }),
  );
}

/** @type {ReturnType<typeof setInterval> | null} */
let iceTimer = null;

export function startIcePanel() {
  if (iceTimer) return;
  updateIcePanel();
  iceTimer = setInterval(updateIcePanel, 2000);
}

export function stopIcePanel() {
  if (!iceTimer) return;
  clearInterval(iceTimer);
  iceTimer = null;
  els.icePanel.replaceChildren();
}

// calls.js announces session-table changes as an event because calls and
// ice must never import each other (module-graph invariant, enforced by
// the arch test); main.js imports this module for the listener.
document.addEventListener("wp:calls-changed", () => {
  els.iceWrap.hidden = sessions.size === 0;
  if (sessions.size > 0) startIcePanel();
  else stopIcePanel();
});
