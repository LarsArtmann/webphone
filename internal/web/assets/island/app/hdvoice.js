// HD voice: keep the browser's Opus encoder at voice-grade bandwidth.
//
// Chrome caps an audio-only call's Opus uplink at 32 kbps, and the PBX
// asks for even less: FreeSWITCH's mod_opus advertises
// `maxaveragebitrate=30000` from compiled defaults in the offers it
// sends. Two levers move the browser's encoder, and the LOCAL
// description's fmtp is neither (it says what THIS side accepts, not
// what it sends): the REMOTE description's `maxaveragebitrate`, and
// `RTCRtpSender.setParameters({ encodings: [{ maxBitrate }] })` (both
// measured on Chrome 159; `maxBitrateBps` is the NATIVE API's name and
// a silent no-op on the web encodings object). The description wins:
// it rides the negotiation itself, so sip.js re-applies it to every
// re-INVITE and nothing has to find a sender afterwards, and it needs
// only the RFC 7587 negotiation every Opus engine implements (Firefox
// grew `maxBitrate` for audio in 144). So one sip.js description
// modifier pins the parameter on every description it sees (sip.js runs
// a session's modifiers on the local offer/answer AND on the remote
// one, for the first INVITE and every re-INVITE alike):
//   - remote — "our encoder may send up to 64 kbps": raised above the
//     PBX's 30 kbps, lowered under a PBX that allows 510 kbps. Every Opus
//     decoder decodes every valid Opus stream, and FreeSWITCH keeps no
//     receive-side cap (its parse of the field feeds the encoder only),
//     so the higher uplink is safe toward the PBX.
//   - local  — "we accept up to 64 kbps": a PBX that honors the field
//     (vanilla FreeSWITCH ignores it) never sends more than that.
// RFC 7587 §7.1 tells a sender not to exceed what the receiver declared.
// The remote override is deliberate and holds while the PBX anchors the
// media and keeps no receive-side cap (vanilla FreeSWITCH on both
// counts): the spec-clean form is the PBX advertising 64 kbps itself
// (opus.conf.xml `maxaveragebitrate=64000`), after which this line
// changes nothing on the wire. Opus spends what the voice needs under a
// cap (about 50 kbps for speech at 64 kbps), so the budget is a ceiling,
// not a constant cost.

/** The Opus budget both directions are pinned to, in bits per second. */
export const OPUS_MAX_BITRATE = 64_000;

const MAX_AVERAGE_BITRATE = "maxaveragebitrate";

// withParam replaces one `key=value` pair of an fmtp parameter list, or
// appends it when the list lacks the key. Other pairs survive in order.
/**
 * @param {string} params the text after `a=fmtp:<payload type> `
 * @param {string} name
 * @param {string} value
 * @returns {string}
 */
function withParam(params, name, value) {
  /** @type {string[]} */
  const kept = [];
  let replaced = false;
  for (const part of params.split(";")) {
    const trimmed = part.trim();
    if (!trimmed) continue;
    const at = trimmed.indexOf("=");
    const isWanted =
      at > 0 && trimmed.slice(0, at).trim().toLowerCase() === name;
    kept.push(isWanted ? `${name}=${value}` : trimmed);
    replaced = replaced || isWanted;
  }
  if (!replaced) kept.push(`${name}=${value}`);
  return kept.join("; ");
}

// tuneOpusFmtp pins `maxaveragebitrate` on every Opus fmtp line of an
// SDP, whatever payload type the far end gave Opus. Line endings are
// preserved byte for byte (CRLF and LF both occur), every other line is
// returned untouched, and an SDP carrying no Opus comes back as the same
// string.
/**
 * @param {string} sdp
 * @param {number} bitrate
 * @returns {string}
 */
export function tuneOpusFmtp(sdp, bitrate) {
  if (typeof sdp !== "string" || sdp.length === 0) return sdp;
  const lines = sdp.split("\n");
  /** @type {Set<string>} */
  const opus = new Set();
  /** @type {Set<string>} */
  const described = new Set();
  for (const line of lines) {
    const rtpmap = /^a=rtpmap:(\d+) opus\/48000\/2\r?$/i.exec(line);
    if (rtpmap) opus.add(rtpmap[1]);
    const fmtp = /^a=fmtp:(\d+)/i.exec(line);
    if (fmtp) described.add(fmtp[1]);
  }
  if (opus.size === 0) return sdp;
  /** @type {string[]} */
  const tuned = [];
  for (const line of lines) {
    const eol = line.endsWith("\r") ? "\r" : "";
    const fmtp = /^a=fmtp:(\d+) ?(.*)\r?$/i.exec(line);
    if (fmtp && opus.has(fmtp[1])) {
      tuned.push(
        `a=fmtp:${fmtp[1]} ${withParam(fmtp[2], MAX_AVERAGE_BITRATE, String(bitrate))}${eol}`,
      );
      continue;
    }
    tuned.push(line);
    // An Opus rtpmap with no fmtp line anywhere: the new line belongs
    // right after its rtpmap.
    const rtpmap = /^a=rtpmap:(\d+) opus\/48000\/2\r?$/i.exec(line);
    if (rtpmap && !described.has(rtpmap[1])) {
      tuned.push(`a=fmtp:${rtpmap[1]} ${MAX_AVERAGE_BITRATE}=${bitrate}${eol}`);
    }
  }
  return tuned.join("\n");
}

// hdVoiceModifier is the sip.js description modifier: it pins the Opus
// budget on one offer or answer and hands a description without SDP
// straight back (sip.js rejects that case itself, with its own error).
/**
 * @param {RTCSessionDescriptionInit} description
 * @returns {Promise<RTCSessionDescriptionInit>}
 */
export async function hdVoiceModifier(description) {
  if (!description || typeof description.sdp !== "string") {
    return description;
  }
  return {
    type: description.type,
    sdp: tuneOpusFmtp(description.sdp, OPUS_MAX_BITRATE),
  };
}
