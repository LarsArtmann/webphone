// Server session sync: the island rides the session cookie the server
// mints (the login page's form POST, a passkey finish, or the OIDC
// callback — the boot resume probe reads the same row). The session
// lives in an HttpOnly cookie server-side; the password is never
// persisted in the browser.
//
// Failures are deliberately non-fatal: the call UI does not depend on the
// server session — if a resume fails, the island is never rendered (the
// anonymous root redirects to /login) and a broken probe answers the
// front door. Every outcome lands in #log (English, operator-facing)
// so a tab-only breakage is visible in the island's own history.

import { t } from "./i18n.js";
import { announce, errorMessage, log } from "./ui.js";
import { csrfToken } from "./csrf.js";
import { sessions, viewStateOf } from "./state.js";

// adoptServerSession finishes every client-side step of a login whose
// server session ALREADY exists (the extension path mints it in
// createSession; the passkey path gets it minted by the finish
// endpoint): adopt the rotated CSRF token (retries with backoff, the
// page reload is the last resort — it keeps the server session cookie
// but costs the SIP registration), attach the SSE feed, then announce
// wp:session-opened with the caller's detail (did, displayName,
// numbers — whatever the identity surface knows). Returns false when it
// fell back to the reload; true otherwise.
/** @param {Record<string, unknown>} [detail] @returns {Promise<boolean>} */
export async function adoptServerSession(detail = {}) {
  /** @type {unknown} */
  let adoptionError = null;
  for (let attempt = 1; attempt <= 3; attempt += 1) {
    try {
      await adoptFreshCsrfToken();
      adoptionError = null;
      break;
    } catch (err) {
      adoptionError = err;
      await new Promise((resolve) => setTimeout(resolve, attempt * 250));
    }
  }
  if (adoptionError) {
    log(
      `csrf adoption failed (${errorMessage(adoptionError)}); reloading page`,
      "error",
    );
    console.warn(
      "webphone: CSRF token adoption failed (" +
        errorMessage(adoptionError) +
        "), reloading",
    );
    // The fresh server session survives a reload (cookie); the served
    // page then carries a matching token again. No call is lost: no
    // call can exist before the REGISTER that just succeeded.
    window.location.reload();
    return false;
  }
  log("server session created; csrf token adopted");
  connectLiveUpdates();
  // Panels that need the session (the contacts home) load now — the
  // cookie is minted and the fresh CSRF token adopted, so their POSTs
  // ride a live token. Mirrors the wp:lang-changed seam: modules
  // coordinate through document events, never imports.
  document.dispatchEvent(new CustomEvent("wp:session-opened", { detail }));
  return true;
}

export async function destroySession() {
  try {
    await fetch("/api/session", {
      method: "DELETE",
      headers: { "X-CSRF-Token": csrfToken() },
      keepalive: true,
    });
  } catch {
    // signing out of the server session is best-effort; the cookie dies
    // with the tab session anyway
  }
  // Reload: the page was rendered signed-in (SSE feed connected, tabs
  // unlocked); after logout the server must render the login-card shell
  // again. Safe by construction — logout ends every call first, so no
  // live call state is lost.
  window.location.reload();
}

// --- session resume ---------------------------------------------------------

// Ask the server whether this browser still holds a live session. The
// answer carries the session's REGISTER credential — the derived one
// when brokering is on, else the row's own payload (the same one the
// /phone-api proxy rides). Returns null when there is nothing to
// resume: no cookie, an expired one, or a server that did not answer —
// in every one of those cases the login form is the right next screen.
export async function fetchLiveSession() {
  try {
    const res = await fetch("/api/session");
    if (!res.ok) return null;
    const data = await res.json();
    if (!data || !data.extension || (!data.password && !data.sip_credential))
      return null;
    return data;
  } catch {
    return null;
  }
}

// DELETE the server session WITHOUT the reload destroySession() does:
// the boot-resume path drops a row whose credentials no longer register
// (the PBX password changed) while the page is still effectively
// anonymous — no live call state to lose, so no reload.
export async function signOutQuiet() {
  try {
    await fetch("/api/session", {
      method: "DELETE",
      headers: { "X-CSRF-Token": csrfToken() },
    });
  } catch {
    // best-effort: an expired row is dead on the server's next read
  }
}

// The server only renders sse-connect for already-signed-in pages; a
// session created client-side (or resumed from the cookie) attaches the
// SSE feed dynamically so live tab updates work from this login on —
// without a reload, which would drop the in-memory password and any
// call in progress. hx-ext must name both sse and morph: htmx applies a
// morph:* swap style only when the morph extension is enabled on an
// ancestor, and without it every morph swap silently falls back to a
// plain innerHTML replacement.
export function connectLiveUpdates() {
  const root = document.querySelector(".wp-root");
  if (!root || root.hasAttribute("sse-connect")) return;
  root.setAttribute("hx-ext", "sse, morph");
  root.setAttribute("sse-connect", "/events");
  if (window.htmx) window.htmx.process(root);
}

// --- SSE live indicator ----------------------------------------------------
// Live tab updates deserve their own visibility, separate from SIP
// registration: the feed can drop while calls keep working. htmx's SSE
// extension fires htmx:sseOpen/-Close/-Error on the sse-connect element
// and they bubble, so one document-level listener covers both the
// server-rendered feed and the post-login dynamic attach. The pill is
// created here (JS-only) so the served markup — and with it the DOM
// contract and the upstream E2E — is untouched.
export function initSseLiveIndicator() {
  // querySelector (not getElementById): identical semantics in the
  // browser, and it stays honest under the test stubs, whose
  // getElementById materializes any id on first touch.
  if (document.querySelector("#wp-sse-live")) return;
  const pill = document.createElement("div");
  pill.id = "wp-sse-live";
  // The pill is real state, not decoration: screen readers get a labeled
  // indicator (role="img" + localized label) that flips with the feed,
  // and the label — not the toast — is the quiet always-present surface.
  pill.setAttribute("role", "img");
  /** @param {boolean} live */
  const setPillLabel = (live) =>
    pill.setAttribute("aria-label", t(live ? "ssePillLive" : "ssePillDown"));
  setPillLabel(false);
  pill.title = t("ssePillDown");
  // Consecutive SSE failures before the user is told once: the feed
  // reconnects on its own, so one flap must not toast — but a genuinely
  // dead feed (server down, network gone) deserves visibility without
  // opening the log. sseOpen resets the count, so a recovered feed
  // silences the counter again.
  let sseFailures = 0;
  const SSE_FAILURES_BEFORE_TOAST = 3;
  // Auto-recovery notice (M17 J2): "restored" is only told when the
  // drop itself was told — a flap the user never heard about must not
  // narrate its healing either.
  let sseAnnouncedDrop = false;
  document.addEventListener("htmx:sseOpen", () => {
    pill.dataset.live = "1";
    setPillLabel(true);
    pill.title = t("ssePillLive");
    sseFailures = 0;
    if (sseAnnouncedDrop) {
      sseAnnouncedDrop = false;
      announce(t("sseRestored"), "ok");
    }
  });
  document.addEventListener("htmx:sseClose", () => {
    delete pill.dataset.live;
    setPillLabel(false);
    pill.title = t("ssePillDown");
  });
  document.addEventListener("htmx:sseError", () => {
    // The extension's own console output stringifies the raw event
    // ("[object Event]"); this line is the readable, operator-greppable
    // record of the retry cadence.
    log(
      `live feed error; the feed keeps retrying (failure ${sseFailures + 1})`,
      "warn",
    );
    delete pill.dataset.live;
    setPillLabel(false);
    pill.title = t("ssePillRetry");
    sseFailures += 1;
    if (sseFailures === SSE_FAILURES_BEFORE_TOAST) {
      sseAnnouncedDrop = true;
      announce(t("sseDropped"), "warn");
    }
  });
  document.body.append(pill);
}

// The server renders the CSRF token into <meta name="csrf-token">
// (csrf.js owns the reader); login rotates it — adoptFreshCsrfToken
// below re-arms the meta and the body's hx-headers after a mint.

// Login rotates the CSRF token (fixation defense): the login response
// deletes the cookie, so this fetches the fresh masked token from the
// CSRF middleware (the GET regenerates the deleted cookie) and updates
// every token consumer. They all read live: the meta tag here and in
// auth.js, and htmx re-reads the body's hx-headers per request, so
// updating those two spots re-arms every later POST.
async function adoptFreshCsrfToken() {
  const res = await fetch("/api/csrf");
  if (!res.ok) throw new Error("HTTP " + res.status);
  const data = await res.json();
  if (!data.token) throw new Error("empty token");
  const meta = document.querySelector('meta[name="csrf-token"]');
  if (meta) meta.setAttribute("content", data.token);
  if (document.body.hasAttribute("hx-headers")) {
    document.body.setAttribute(
      "hx-headers",
      JSON.stringify({ "X-CSRF-Token": data.token }),
    );
  }
}

// --- line switcher (D1) -----------------------------------------------------

// hasLiveCall answers whether any call is still on the line (ringing,
// active, held — anything but ended): the switch reloads the page, and
// a reload must never silently drop a call. It reads the shared state
// table (state.js) — session.js must not import the call modules.
/** @returns {boolean} */
function hasLiveCall() {
  for (const entry of sessions.values()) {
    if (viewStateOf(entry) !== "ended") return true;
  }
  return false;
}

// renderLineSwitcher draws the whoami line's switcher when the session's
// user owns MORE THAN ONE line (the identity's lines list; single-line
// and extension logins render nothing — the served markup stays
// untouched). Options are LABELED with the line's number: a phone
// product switches between numbers, not between PBX codes — the label
// is the number alone, the bare extension only when no DID is declared.
// Selecting another line POSTs /api/session/switch and reloads: the
// boot probe then re-registers, resubscribes and re-renders every
// surface for the new line — one boot path, no half-switched state.
// Failures announce and reset the select; a live call blocks the
// switch outright (the reload would tear it down).
/** @param {IslandSessionIdentity} data */
export function renderLineSwitcher(data) {
  const whoami = document.querySelector(".whoami");
  if (!whoami) return;
  document.getElementById("wp-ext-switch")?.remove();
  const lines = Array.isArray(data.lines) ? data.lines.filter(Boolean) : [];
  if (lines.length < 2) return;
  const select = document.createElement("select");
  select.id = "wp-ext-switch";
  select.className = "wp-ext-switch";
  select.setAttribute("aria-label", t("lineSwitchLabel"));
  select.title = t("lineSwitchLabel");
  for (const line of lines) {
    if (!line.extension) continue;
    const option = document.createElement("option");
    option.value = line.extension;
    option.textContent = line.did || line.extension;
    if (line.extension === data.extension) option.selected = true;
    select.append(option);
  }
  select.addEventListener("change", () => {
    const target = select.value;
    if (!target || target === data.extension) return;
    if (hasLiveCall()) {
      announce(t("switchBlockedByCall"), "warn");
      select.value = data.extension;
      return;
    }
    switchLine(target, data.extension, select);
  });
  whoami.append(select);
}

/** @param {string} target @param {string} current @param {{ value: string }} select */
async function switchLine(target, current, select) {
  try {
    const res = await fetch("/api/session/switch", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "X-CSRF-Token": csrfToken(),
      },
      body: JSON.stringify({ extension: target }),
    });
    if (!res.ok) {
      announce(t("switchFailed")(res.status), "warn");
      select.value = current;
      log(`line switch failed (HTTP ${res.status})`, "error");
      return;
    }
    log(`line switched ${current} -> ${target}; reloading`);
    announce(t("switchDone")(target), "ok");
    // The switch rotated the CSRF cookie and killed the old session
    // row; the reload re-runs the boot probe against the NEW cookie —
    // registration, SSE and every panel follow from that one path.
    window.location.reload();
  } catch (err) {
    announce(t("switchFailed")(errorMessage(err)), "warn");
    select.value = current;
    log(`line switch failed (${errorMessage(err)})`, "error");
  }
}
