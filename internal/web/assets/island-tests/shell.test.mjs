// shell.js under node:test — the error surfacing the Go asset tripwires
// can only grep for. htmx swaps NOTHING on error responses, so before the
// 3c handler a dead tab session made every tab click and form submit fail
// silently. These specs drive the real document-level listeners the way
// htmx fires them: responseError carries detail.xhr, sendError carries
// none.
import test from "node:test";
import assert from "node:assert/strict";

import { installBrowserGlobals } from "./helpers.mjs";

const doc = installBrowserGlobals();
await import("../shell.js");
// shell.js is CommonJS under node (query-string re-imports return the
// cached module, never a fresh evaluation), so the specs below drive
// the exported seam directly.
const shellApi = (await import("../shell.js")).default;

// The shell's clock seam (island-tests README): specs replace the holder's
// now instead of monkey-patching Date.now.
const withClock = (offsetMs, fn) => {
  const realNow = shellApi.clock.now;
  shellApi.clock.now = () => realNow() + offsetMs;
  try {
    fn();
  } finally {
    shellApi.clock.now = realNow;
  }
};

const toasts = () => doc.getElementById("toasts");
const fakeXhr = (status, headers = {}) => ({
  status,
  getResponseHeader: (name) => headers[name] ?? null,
});

test("a 401 from a dead tab session toasts what happened, without reloading", () => {
  doc.dispatch("htmx:responseError", { detail: { xhr: fakeXhr(401) } });
  const toast = toasts().children.at(-1);
  assert.equal(toast.className, "toast toast-error");
  assert.match(toast.textContent, /session ended/i);
  assert.match(toast.textContent, /calls keep working/i);
  assert.match(toast.textContent, /reload/i);
});

test("server-authored feedback (HX-Trigger) is never double-toasted", () => {
  const before = toasts().children.length;
  doc.dispatch("htmx:responseError", {
    detail: { xhr: fakeXhr(422, { "HX-Trigger": '{"showMessage":{}}' }) },
  });
  assert.equal(toasts().children.length, before);
});

test("the throttle collapses an error storm into one toast", () => {
  const before = toasts().children.length;
  for (let i = 0; i < 5; i++) {
    doc.dispatch("htmx:responseError", { detail: { xhr: fakeXhr(401) } });
  }
  doc.dispatch("htmx:responseError", { detail: { xhr: fakeXhr(502) } });
  doc.dispatch("htmx:sendError", {});
  assert.equal(toasts().children.length, before);
});

test("after the throttle window the next failure toasts again", () => {
  withClock(10_000, () => {
    doc.dispatch("htmx:sendError", {});
    const toast = toasts().children.at(-1);
    assert.equal(toast.className, "toast toast-error");
    assert.match(toast.textContent, /network request failed/i);
  });
});

test("429 toasts the client-correctable feedback (slow down)", () => {
  withClock(30_000, () => {
    doc.dispatch("htmx:responseError", { detail: { xhr: fakeXhr(429) } });
    const toast = toasts().children.at(-1);
    assert.match(toast.textContent, /too many requests/i);
    assert.match(toast.textContent, /wait a moment/i);
  });
});

test("statuses without server feedback get an honest generic toast", () => {
  withClock(60_000, () => {
    doc.dispatch("htmx:responseError", { detail: { xhr: fakeXhr(500) } });
    assert.match(toasts().children.at(-1).textContent, /HTTP 500/);
  });
});

// 3d. Per-thread draft persistence (plan T21d): composer text survives
// the re-renders that empty it (tab/thread switches), restores only
// into an empty composer, and clears after a successful send.
test("composer drafts persist per thread and restore after re-render", async () => {
  const transcript = doc.getElementById("thread-transcript");
  transcript.dataset.thread = "t-42";
  const composer = {
    value: "",
    closest(selector) {
      return selector === "textarea.wp-compose-body" ? this : null;
    },
    querySelector(selector) {
      return selector === "textarea.wp-compose-body" ? this : null;
    },
  };
  const realQuerySelector = doc.querySelector.bind(doc);
  doc.querySelector = (selector) =>
    selector === "textarea.wp-compose-body" ? composer : realQuerySelector(selector);

  composer.value = "hallo draft";
  doc.dispatch("input", { target: composer });
  await new Promise((resolve) => setTimeout(resolve, 400));
  assert.equal(localStorage.getItem("wp-draft:t-42"), "hallo draft");

  // A swap re-renders the composer empty: the draft comes back.
  composer.value = "";
  doc.dispatch("htmx:afterSwap", {});
  assert.equal(composer.value, "hallo draft");

  // A successful send clears the draft — and an empty swap stays empty.
  const sendForm = {
    matches: (selector) => selector === "form",
    hasAttribute: () => false,
    querySelector: (selector) => (selector === "textarea.wp-compose-body" ? composer : null),
  };
  composer.value = "hallo draft";
  doc.dispatch("htmx:afterRequest", {
    target: sendForm,
    detail: { successful: true },
  });
  assert.equal(localStorage.getItem("wp-draft:t-42"), null);
  composer.value = "";
  doc.dispatch("htmx:afterSwap", {});
  assert.equal(composer.value, "");

  // A FAILED send keeps the draft for the retry.
  composer.value = "still typing";
  doc.dispatch("input", { target: composer });
  await new Promise((resolve) => setTimeout(resolve, 400));
  doc.dispatch("htmx:afterRequest", {
    target: sendForm,
    detail: { successful: false },
  });
  assert.equal(localStorage.getItem("wp-draft:t-42"), "still typing");

  doc.querySelector = realQuerySelector;
  delete transcript.dataset.thread;
});

// M17 J7: navigating between threads never cross-contaminates drafts —
// each thread restores its own, and a thread without one starts empty.
test("drafts survive thread navigation without cross-contamination", async () => {
  const transcript = doc.getElementById("thread-transcript");
  const composer = {
    value: "",
    closest(selector) {
      return selector === "textarea.wp-compose-body" ? this : null;
    },
    querySelector(selector) {
      return selector === "textarea.wp-compose-body" ? this : null;
    },
  };
  const realQuerySelector = doc.querySelector.bind(doc);
  doc.querySelector = (selector) =>
    selector === "textarea.wp-compose-body" ? composer : realQuerySelector(selector);

  // Type in thread A, then navigate to thread B.
  transcript.dataset.thread = "t-a";
  composer.value = "draft for A";
  doc.dispatch("input", { target: composer });
  await new Promise((resolve) => setTimeout(resolve, 400));

  transcript.dataset.thread = "t-b";
  composer.value = "";
  doc.dispatch("htmx:afterSwap", {});
  assert.equal(composer.value, "", "thread B starts clean");

  // Type in B, navigate back to A: A's draft returns, B's stays stored.
  composer.value = "draft for B";
  doc.dispatch("input", { target: composer });
  await new Promise((resolve) => setTimeout(resolve, 400));

  transcript.dataset.thread = "t-a";
  composer.value = "";
  doc.dispatch("htmx:afterSwap", {});
  assert.equal(composer.value, "draft for A");
  assert.equal(localStorage.getItem("wp-draft:t-b"), "draft for B");

  doc.querySelector = realQuerySelector;
  delete transcript.dataset.thread;
  localStorage.removeItem("wp-draft:t-a");
  localStorage.removeItem("wp-draft:t-b");
});

// 2b2. data-sms opens the Messages tab and prefills the composer's
// recipient once the partial swapped in; data-save-contact only
// bridges the gesture to the island's wp:save-contact event.
test("data-sms prefills the new-message composer after the tab swap", () => {
  const nav = doc.getElementById("nav-messages");
  nav.dataset.tab = "messages";
  let navClicked = false;
  nav.click = () => {
    navClicked = true;
  };
  const composer = {
    value: "",
    focus() {
      composer.focused = true;
    },
    focused: false,
  };
  const realQuerySelector = doc.querySelector.bind(doc);
  doc.querySelector = (selector) =>
    selector === "form.wp-compose-new input[name='to']"
      ? composer
      : selector === "[data-tab='messages']"
        ? nav
        : realQuerySelector(selector);

  doc.dispatch("click", {
    target: {
      closest: (sel) => (sel === "[data-sms]" ? { getAttribute: () => "+4930" } : null),
    },
  });
  assert.ok(navClicked, "the messages nav was clicked");

  doc.dispatch("htmx:afterSwap", {});
  assert.equal(composer.value, "+4930");
  assert.ok(composer.focused, "recipient field focused");

  // The prefill listener is one-shot: later swaps do not re-focus.
  composer.focused = false;
  doc.dispatch("htmx:afterSwap", {});
  assert.ok(!composer.focused, "prefill is one-shot");

  doc.querySelector = realQuerySelector;
  delete nav.dataset.tab;
});

test("data-save-contact bridges to the island's wp:save-contact event", () => {
  let seen = null;
  doc.addEventListener("wp:save-contact", (event) => {
    seen = event.detail;
  });
  doc.dispatch("click", {
    target: {
      closest: (sel) =>
        sel === "[data-save-contact]"
          ? {
              getAttribute: (name) => (name === "data-save-contact" ? "+441632960961" : null),
            }
          : null,
    },
  });
  assert.equal(seen.number, "+441632960961");
});

// 3b-2. Jump-to-latest: a live push landing while the reader is scrolled
// up must not yank them down NOR go unseen — it counts into the chip.
// Near-bottom pushes keep the pinned-scroll behavior instead.
test("scrolled-away live pushes count into the jump chip; near-bottom pushes pin", async () => {
  const transcript = doc.getElementById("thread-transcript");
  transcript.dataset.page = "0";
  transcript.dataset.thread = "t-7";
  transcript.scrollHeight = 1000;
  transcript.clientHeight = 500;
  transcript.scrollTop = 0; // scrolled 500px away from the bottom

  const wrap = doc.createElement();
  const chip = doc.createElement();
  chip.className = "wp-jump-latest";
  chip.hidden = true;
  wrap.append(transcript, chip);

  doc.dispatch("htmx:sseBeforeMessage", { target: transcript });
  doc.dispatch("htmx:sseMessage", { target: transcript });
  assert.equal(chip.hidden, false, "chip appears for a scrolled-away push");
  assert.equal(chip.textContent, "↓ 1 new");

  transcript.scrollTop = 0; // still away
  doc.dispatch("htmx:sseBeforeMessage", { target: transcript });
  doc.dispatch("htmx:sseMessage", { target: transcript });
  assert.equal(chip.textContent, "↓ 2 new", "pushes accumulate");

  // Scrolling back to the bottom by hand hides and resets the chip.
  transcript.scrollTop = 480;
  doc.dispatch("scroll", { target: transcript });
  assert.equal(chip.hidden, true, "chip hides at the bottom");
  assert.equal(chip.textContent, "");

  // A near-bottom push pins to the newest bubble instead of counting.
  doc.dispatch("htmx:sseBeforeMessage", { target: transcript });
  doc.dispatch("htmx:sseMessage", { target: transcript });
  await new Promise((resolve) => setTimeout(resolve, 0));
  assert.equal(transcript.scrollTop, 1000, "near-bottom push pins the scroll");
  assert.equal(chip.hidden, true, "no chip for a near-bottom push");

  wrap.remove();
  delete transcript.dataset.page;
  delete transcript.dataset.thread;
});

test("clicking the jump chip returns to the newest bubble and resets", () => {
  const transcript = doc.getElementById("thread-transcript");
  transcript.dataset.page = "0";
  transcript.dataset.thread = "t-8";
  transcript.scrollHeight = 1000;
  transcript.clientHeight = 500;
  transcript.scrollTop = 0;

  const wrap = doc.createElement();
  const chip = doc.createElement();
  chip.className = "wp-jump-latest";
  chip.hidden = true;
  wrap.append(transcript, chip);

  doc.dispatch("htmx:sseBeforeMessage", { target: transcript });
  doc.dispatch("htmx:sseMessage", { target: transcript });
  assert.equal(chip.hidden, false);

  chip.closest = (selector) => (selector === ".wp-jump-latest" ? chip : null);
  doc.dispatch("click", { target: chip });
  assert.equal(transcript.scrollTop, 1000, "click jumps to the bottom");
  assert.equal(chip.hidden, true, "click resets the chip");

  wrap.remove();
  delete transcript.dataset.page;
  delete transcript.dataset.thread;
});

// 2d. Missed-call presence: island wp:call-missed events count into the
// header badge; opening the History tab clears it (a REJECT never
// dispatches — that lives in the island tests).
test("missed calls badge in the header and clear when History opens", () => {
  const actions = doc.createElement();
  actions.className = "wp-header-actions";
  const realQuerySelector = doc.querySelector.bind(doc);
  doc.querySelector = (selector) =>
    selector === ".wp-header-actions" ? actions : realQuerySelector(selector);

  doc.dispatch("wp:call-missed", {});
  const badge = actions.children.find((el) => el.id === "missed-badge");
  assert.ok(badge, "badge appears on the first missed call");
  assert.equal(badge.textContent, "missed · 1");
  assert.equal(actions.children[0], badge, "badge leads the header actions");

  doc.dispatch("wp:call-missed", {});
  assert.equal(badge.textContent, "missed · 2", "counts accumulate on one node");

  const historyNav = {
    closest: (sel) => (sel === "[data-tab='history']" ? historyNav : null),
    hasAttribute: (name) => name === "data-tab",
  };
  // M38: the click only ARMS the clear — a failed History swap must not
  // erase counts the operator never saw. The arm is per-click: a spent
  // arm does not clear on a later stray response; the retry's own click
  // re-arms.
  doc.dispatch("click", { target: historyNav });
  assert.equal(
    actions.children.some((el) => el.id === "missed-badge"),
    true,
    "the click alone keeps the badge",
  );
  doc.dispatch("htmx:afterRequest", {
    target: historyNav,
    detail: { elt: historyNav, successful: false },
  });
  assert.equal(
    actions.children.some((el) => el.id === "missed-badge"),
    true,
    "a failed History response keeps the badge",
  );
  doc.dispatch("htmx:afterRequest", {
    target: historyNav,
    detail: { elt: historyNav, successful: true },
  });
  assert.equal(
    actions.children.some((el) => el.id === "missed-badge"),
    true,
    "a stray success after a spent arm clears nothing",
  );
  doc.dispatch("click", { target: historyNav });
  doc.dispatch("htmx:afterRequest", {
    target: historyNav,
    detail: { elt: historyNav, successful: true },
  });
  assert.equal(
    actions.children.some((el) => el.id === "missed-badge"),
    false,
    "the link's successful response clears the badge",
  );

  doc.querySelector = realQuerySelector;
});

// A4b: the badge also clears when the Recent calls PANEL lands, whatever
// the door was — a swap whose target is #history-panel means the reads
// are on screen. A failed load never reaches afterSwap, and a different
// panel's swap must not clear anything.
test("the missed badge clears when the history panel lands (any door)", () => {
  const actions = doc.createElement();
  actions.className = "wp-header-actions";
  const realQuerySelector = doc.querySelector.bind(doc);
  doc.querySelector = (selector) =>
    selector === ".wp-header-actions" ? actions : realQuerySelector(selector);

  doc.dispatch("wp:call-missed", {});
  doc.dispatch("wp:call-missed", {});
  assert.equal(
    actions.children.some((el) => el.id === "missed-badge"),
    true,
    "two misses arm the badge",
  );

  doc.dispatch("htmx:afterSwap", {
    detail: { target: { id: "messages-panel" } },
  });
  assert.equal(
    actions.children.some((el) => el.id === "missed-badge"),
    true,
    "a different panel's swap keeps the badge",
  );

  doc.dispatch("htmx:afterSwap", {
    detail: { target: { id: "history-panel" } },
  });
  assert.equal(
    actions.children.some((el) => el.id === "missed-badge"),
    false,
    "the history panel landing clears the badge",
  );

  doc.querySelector = realQuerySelector;
});

// 3b-3. Thread-search guard: a live threads push must not stomp an
// active search; it goes through once the box is empty again. The next
// keystroke's debounced fetch re-renders the list, so nothing is lost.
// A5: the thread search is shareable — a successful search-form fetch
// pushes /messages?q=… (the server's panel route renders the same filter),
// clearing pushes the bare /messages, a failed fetch pushes nothing, and
// popstate restores the input and re-fetches WITHOUT creating a new entry.
test("search deep-links the URL and unwinds on back", () => {
  const pushed = [];
  const triggered = [];
  const realHistory = globalThis.window.history;
  const realHtmx = globalThis.window.htmx;
  // The stub mirrors browser truth: pushState changes the URL (and thus
  // window.location.search), or the shell's already-there guard would
  // never fire again.
  globalThis.window.history = {
    pushState: (_s, _t, url) => {
      pushed.push(url);
      globalThis.window.location.pathname = url.split("?")[0];
      globalThis.window.location.search = url.includes("?") ? url.slice(url.indexOf("?")) : "";
    },
  };
  globalThis.window.htmx = {
    trigger: (_target, eventName) => triggered.push(eventName),
  };
  globalThis.window.location.pathname = "/messages";
  globalThis.window.location.search = "";

  const input = doc.getElementById("wp-thread-search-input");
  const form = {
    classList: { contains: (c) => c === "wp-thread-search" },
    matches: () => false,
    hasAttribute: () => false,
  };
  const realQuerySelector = doc.querySelector.bind(doc);
  doc.querySelector = (selector) =>
    selector === "form.wp-thread-search" ? form : realQuerySelector(selector);

  input.value = "kilt";
  doc.dispatch("htmx:afterRequest", {
    target: form,
    detail: { elt: form, successful: true },
  });
  assert.deepEqual(pushed, ["/messages?q=kilt"], "the query deep-links");

  input.value = "";
  doc.dispatch("htmx:afterRequest", {
    target: form,
    detail: { elt: form, successful: true },
  });
  assert.deepEqual(pushed[1], "/messages", "clearing pushes the bare path");

  input.value = "strава";
  globalThis.window.location.search = "?q=%D1%81%D1%82%D1%80%D0%B0%D0%B2%D0%B0";
  // The window stub collects listeners: fire the shell's popstate arm.
  for (const fn of globalThis.window.listeners.popstate ?? []) fn();
  assert.equal(input.value, "страва", "popstate decodes the restored query");
  assert.deepEqual(triggered, ["submit"], "popstate re-fetches via submit");

  doc.dispatch("htmx:afterRequest", {
    target: form,
    detail: { elt: form, successful: true },
  });
  assert.equal(pushed.length, 2, "the restore does not push a new entry");

  doc.dispatch("htmx:afterRequest", {
    target: form,
    detail: { elt: form, successful: false },
  });
  assert.equal(pushed.length, 2, "a failed fetch pushes nothing");

  globalThis.window.history = realHistory;
  globalThis.window.htmx = realHtmx;
  globalThis.window.location.search = "";
  doc.querySelector = realQuerySelector;
});

test("live threads pushes are cancelled while a search query is active", () => {
  const list = doc.createElement();
  list.className = "wp-thread-list";
  // The registry auto-creates the search input the guard reads.
  const input = doc.getElementById("wp-thread-search-input");
  input.value = "launch code";

  let prevented = 0;
  doc.dispatch("htmx:sseBeforeMessage", {
    target: list,
    preventDefault: () => (prevented += 1),
  });
  assert.equal(prevented, 1, "push cancelled while the query is set");

  input.value = "   ";
  doc.dispatch("htmx:sseBeforeMessage", {
    target: list,
    preventDefault: () => (prevented += 1),
  });
  assert.equal(prevented, 1, "whitespace-only counts as an empty box");

  input.value = "";
  doc.dispatch("htmx:sseBeforeMessage", {
    target: list,
    preventDefault: () => (prevented += 1),
  });
  assert.equal(prevented, 1, "empty box lets the push through");

  // An unrelated target (no wp-thread-list class) is never touched by
  // the guard — a transcript id here would trip the 3b paging guard
  // instead, so this element carries a neutral id.
  const other = doc.createElement();
  other.id = "some-other-region";
  doc.dispatch("htmx:sseBeforeMessage", {
    target: other,
    preventDefault: () => (prevented += 1),
  });
  assert.equal(prevented, 1, "the guard only guards the thread list");
});

// 3e. Optimistic send: the reply composer appends a pending bubble on
// submit; a failure flips it to the failed state and restores the draft.
const makeComposeForm = () => {
  const area = {
    selector: "textarea.wp-compose-body",
    value: "optimistic hello",
  };
  const files = { selector: 'input[type="file"]', files: [] };
  const form = {
    selector: "form.wp-compose",
    className: "wp-compose",
    dataset: {},
    matches: (sel) => sel === "form.wp-compose",
    classList: {
      contains: (name) => form.className.split(" ").includes(name),
    },
    querySelector(sel) {
      if (sel === "textarea.wp-compose-body") return area;
      if (sel === 'input[type="file"]') return files;
      return null;
    },
  };
  return { form, area, files };
};

test("the reply composer appends a pending bubble the moment it submits", () => {
  const transcript = doc.getElementById("thread-transcript");
  const before = transcript.children.length;
  const { form } = makeComposeForm();
  doc.dispatch("htmx:beforeRequest", { target: form });
  assert.equal(transcript.children.length, before + 1);
  const bubble = transcript.children.at(-1);
  assert.match(bubble.className, /\bwp-bubble\b/);
  assert.match(bubble.className, /\bwp-out\b/);
  assert.match(bubble.className, /\bwp-opt\b/);
  assert.match(bubble.querySelector(".wp-bubble-body").textContent, /optimistic hello/);
  assert.match(bubble.querySelector(".wp-status").className, /wp-status-queued/);
  assert.match(bubble.querySelector(".wp-status").textContent, /sending/);
});

test("attachment-only sends render the optimistic attachment chips", () => {
  const transcript = doc.getElementById("thread-transcript");
  const before = transcript.children.length;
  const { form, area, files } = makeComposeForm();
  area.value = "";
  files.files = [{ name: "cat.png" }, { name: "notes.pdf" }];
  doc.dispatch("htmx:beforeRequest", { target: form });
  assert.equal(transcript.children.length, before + 1);
  const bubble = transcript.children.at(-1);
  const chips = bubble.children.filter((kid) =>
    String(kid.className).split(" ").includes("wp-attachment"),
  );
  assert.equal(chips.length, 2);
  assert.match(chips[0].textContent, /cat\.png/);
  assert.match(bubble.querySelector(".wp-status").textContent, /sending/);
});

test("a failed send flips the optimistic bubble to failed and restores the draft", () => {
  const transcript = doc.getElementById("thread-transcript");
  const before = transcript.children.length;
  const { form, area } = makeComposeForm();
  doc.dispatch("htmx:beforeRequest", { target: form });
  assert.equal(transcript.children.length, before + 1);
  area.value = ""; // htmx may already have reset the form when errors fire
  doc.dispatch("htmx:responseError", { target: form });
  const bubble = transcript.children.at(-1);
  assert.match(bubble.className, /\bwp-opt-failed\b/);
  assert.match(bubble.querySelector(".wp-status").className, /wp-status-failed/);
  assert.match(bubble.querySelector(".wp-status").textContent, /failed/);
  assert.equal(area.value, "optimistic hello", "the draft comes back");
  // A validation failure (HX-Trigger) still rolls the bubble back via
  // the same listener, while the 3c toast contract stays untouched.
  doc.dispatch("htmx:responseError", {
    target: form,
    detail: { xhr: fakeXhr(422, { "HX-Trigger": '{"showMessage":{}}' }) },
  });
  assert.equal(area.value, "optimistic hello");
});

// M17 J3/J4: the failed bubble carries its own recovery — Retry
// re-submits the reply composer, Dismiss drops the failed bubble while
// the draft stays in the composer.
test("the failed bubble offers Retry and Dismiss affordances", () => {
  const transcript = doc.getElementById("thread-transcript");
  const { form, area } = makeComposeForm();
  doc.dispatch("htmx:beforeRequest", { target: form });
  area.value = "";
  doc.dispatch("htmx:responseError", { target: form });
  const bubble = transcript.children.at(-1);
  const actions = bubble.querySelector(".wp-opt-actions");
  assert.ok(actions, "the failed bubble grows an actions row");
  const [retry, dismiss] = actions.children;
  assert.equal(retry.textContent, "Retry");
  assert.equal(dismiss.textContent, "Dismiss");

  // Retry: the failed bubble goes away and the CURRENT reply composer
  // (the draft was restored into it) submits again. The selector is
  // PANEL-SCOPED on purpose — the contacts add/import forms carry
  // .wp-compose too, so a document-wide query could rebuild the wrong
  // composer; the stub mirrors the scoped string so that narrowing is
  // pinned here and cannot be undone silently.
  const realQuerySelector = doc.querySelector.bind(doc);
  const submits = [];
  doc.querySelector = (selector) =>
    selector === "#messages-panel form.wp-compose:not(.wp-compose-new)"
      ? { requestSubmit: () => submits.push(1) }
      : realQuerySelector(selector);
  for (const fn of retry.listeners.click ?? []) fn();
  doc.querySelector = realQuerySelector;
  assert.equal(submits.length, 1, "retry re-submits the composer");
  assert.equal(bubble.parent, null, "the failed bubble is gone");

  // Dismiss: same removal, no submit — the draft stays in the composer.
  doc.dispatch("htmx:beforeRequest", { target: form });
  area.value = "";
  doc.dispatch("htmx:responseError", { target: form });
  const second = transcript.children.at(-1);
  const dismissAgain = second.querySelector(".wp-opt-actions").children[1];
  for (const fn of dismissAgain.listeners.click ?? []) fn();
  assert.equal(second.parent, null);
  assert.equal(submits.length, 1, "dismiss never submits");
  assert.equal(area.value, "optimistic hello", "the draft survives dismiss");
});

test("dismissing the welcome intro persists the choice and collapses now", () => {
  localStorage.removeItem("wp-welcome-dismissed");
  doc.documentElement.classList.remove("wp-welcome-dismissed");
  const button = doc.getElementById("wp-welcome-dismiss");
  button.className = "wp-mini wp-welcome-dismiss";
  doc.dispatch("click", { target: button });
  assert.equal(localStorage.getItem("wp-welcome-dismissed"), "1");
  assert.ok(
    doc.documentElement.classList.contains("wp-welcome-dismissed"),
    "the collapse applies without a reload",
  );

  // Unrelated clicks never mint the flag.
  localStorage.removeItem("wp-welcome-dismissed");
  doc.documentElement.classList.remove("wp-welcome-dismissed");
  const stranger = doc.getElementById("wp-welcome-stranger");
  doc.dispatch("click", { target: stranger });
  assert.equal(localStorage.getItem("wp-welcome-dismissed"), null);
  assert.ok(!doc.documentElement.classList.contains("wp-welcome-dismissed"));
});

test("the new-conversation composer and non-compose forms never get a bubble", () => {
  const transcript = doc.getElementById("thread-transcript");
  const before = transcript.children.length;
  const fresh = makeComposeForm();
  fresh.form.className = "wp-compose wp-compose-new";
  doc.dispatch("htmx:beforeRequest", { target: fresh.form });
  assert.equal(transcript.children.length, before);
  doc.dispatch("htmx:beforeRequest", {
    target: { selector: "form.wp-other" },
  });
  assert.equal(transcript.children.length, before);
  const empty = makeComposeForm();
  empty.area.value = "   ";
  doc.dispatch("htmx:beforeRequest", { target: empty.form });
  assert.equal(transcript.children.length, before, "no empty-body bubbles");
});

// 5. Command palette: Ctrl/Cmd-K opens the overlay over collected
// commands, filtering narrows it, Enter runs the selection, Escape
// closes; "?" opens the shortcut help without touching the island.
// The overlay wires its input listeners on the ELEMENT (not document),
// so element events are fired through the stub's listener registry.
const realQuerySelectorAll = doc.querySelectorAll.bind(doc);
const fireOn = (el, type, props = {}) =>
  (el.listeners[type] ?? []).forEach((fn) =>
    fn({ target: el, preventDefault: () => {}, ...props }),
  );
const findOverlay = () => doc.body.children.find((el) => el.id === "wp-palette");

test("Ctrl+K opens the palette, filters, runs, and closes", () => {
  const clicked = [];
  const link = {
    id: "nav-messages",
    textContent: "Messages",
    closest: () => null,
    hasAttribute: (name) => name === "data-tab",
    getAttribute: () => "messages",
    className: "wp-nav-link wp-active",
    click: () => clicked.push("messages"),
    addEventListener() {},
  };
  doc.querySelectorAll = () => [link];
  try {
    doc.dispatch("keydown", {
      key: "k",
      ctrlKey: true,
      preventDefault: () => {},
    });
    const overlay = findOverlay();
    assert.ok(overlay, "overlay created");
    assert.equal(overlay.open, true);
    const input = overlay.children[0];
    const list = overlay.children[1];
    assert.ok(list.children.length >= 4, "tabs plus shell actions listed");
    assert.match(list.children[0].textContent, /Go to Messages/);

    input.value = "theme";
    fireOn(input, "input");
    assert.equal(list.children.length, 1);
    assert.match(list.children[0].textContent, /theme/i);

    input.value = "";
    fireOn(input, "input");
    fireOn(input, "keydown", { key: "Enter" });
    assert.deepEqual(clicked, ["messages"], "Enter runs the selected row");
    assert.equal(overlay.open, false, "overlay closes after running");
  } finally {
    doc.querySelectorAll = realQuerySelectorAll;
  }
});

test("Escape closes the palette without running anything", () => {
  doc.querySelectorAll = () => [];
  try {
    doc.dispatch("keydown", {
      key: "k",
      metaKey: true,
      preventDefault: () => {},
    });
    const overlay = findOverlay();
    assert.equal(overlay.open, true);
    const input = overlay.children[0];
    fireOn(input, "keydown", { key: "Escape" });
    assert.equal(overlay.open, false);
  } finally {
    doc.querySelectorAll = realQuerySelectorAll;
  }
});

test("? opens the shortcut help outside typing fields", () => {
  doc.dispatch("keydown", {
    key: "?",
    target: { closest: () => null },
    preventDefault: () => {},
  });
  const overlay = findOverlay();
  assert.equal(overlay.open, true);
  const list = overlay.children[1];
  assert.ok(list.children.length >= 8, "every real binding is listed");
  assert.match(list.children[0].textContent, /Answer/);

  const input = overlay.children[0];
  fireOn(input, "keydown", { key: "Escape" });
  assert.equal(overlay.open, false);

  // Typing "?" inside a field must not hijack the key.
  doc.dispatch("keydown", {
    key: "?",
    target: {
      closest: (sel) => (sel === "input, textarea, select, [contenteditable='true']" ? {} : null),
    },
    preventDefault: () => {
      throw new Error("preventDefault should not fire while typing");
    },
  });
  assert.equal(overlay.hidden, true, "stays closed");
});

// 3h. Tab skeleton (F1): a NAVIGATING swap (tab link, thread row, back
// link) reveals the shimmer while the partial is in flight; a
// typing-driven fetch (search, composer) deliberately stays quiet —
// morph keeps those surfaces alive and a flash there would be noise.
test("the tab skeleton reveals during a navigating swap and hides after", () => {
  const skeleton = doc.getElementById("wp-tab-skeleton");
  const tabLink = {
    matches: () => false,
    hasAttribute: (attr) => attr === "data-tab",
    closest: () => null,
  };
  skeleton.hidden = true;
  doc.dispatch("htmx:beforeRequest", { target: tabLink, detail: {} });
  assert.equal(skeleton.hidden, false, "navigating swap reveals the skeleton");
  doc.dispatch("htmx:afterRequest", { target: tabLink, detail: {} });
  assert.equal(skeleton.hidden, true, "the settled swap hides it again");
});

test("typing-driven fetches never flash the skeleton", () => {
  const skeleton = doc.getElementById("wp-tab-skeleton");
  const search = {
    matches: () => false,
    hasAttribute: () => false,
    closest: () => null,
  };
  skeleton.hidden = true;
  doc.dispatch("htmx:beforeRequest", { target: search, detail: {} });
  assert.equal(skeleton.hidden, true, "search/composer stays quiet");
});

// 1. Nav active state after a partial swap (shell §1): the server marks
// the active link on full renders, but after a partial swap only the
// clicked link knows — the shell mirrors wp-active onto aria-current so
// screen readers keep the active-tab announcement in step.
test("a partial swap moves aria-current to the clicked nav link", () => {
  const clicked = doc.createElement();
  clicked.className = "wp-nav-link";
  clicked.setAttribute("data-tab", "messages");
  const other = doc.createElement();
  other.className = "wp-nav-link";
  const nav = doc.createElement();
  nav.querySelectorAll = (selector) => (selector === ".wp-nav-link" ? [clicked, other] : []);
  clicked.closest = (selector) => (selector === ".wp-nav" ? nav : null);

  doc.dispatch("htmx:afterRequest", { target: clicked });
  assert.equal(clicked.getAttribute("aria-current"), "page");
  assert.equal(other.getAttribute("aria-current"), "false");
  assert.ok(clicked.classList.contains("wp-active"));
  assert.ok(!other.classList.contains("wp-active"));
});

// 3e (edge). The successful server swap owns the bubble: once the send
// settles OK the pending record is dropped, so a LATER unrelated error
// must not resurrect a rollback of the already-sent bubble (the morph
// swap replaced it with the real one).
test("a settled send is never rolled back by a later error", () => {
  const transcript = doc.getElementById("thread-transcript");
  const before = transcript.children.length;
  const { form } = makeComposeForm();
  // The nav-active listener (shell §1) fires on every htmx:afterRequest;
  // give the form the DOM method it probes.
  form.hasAttribute = () => false;
  doc.dispatch("htmx:beforeRequest", { target: form });
  assert.equal(transcript.children.length, before + 1);
  const bubble = transcript.children.at(-1);

  doc.dispatch("htmx:afterRequest", {
    target: form,
    detail: { successful: true },
  });
  doc.dispatch("htmx:responseError", { target: form });
  assert.match(bubble.className, /\bwp-opt\b/, "still the pending bubble");
  assert.doesNotMatch(bubble.className, /wp-opt-failed/, "no rollback after success");
  assert.match(bubble.querySelector(".wp-status").textContent, /sending/);
});

test("a tab navigation stores the last-active tab (E3)", () => {
  localStorage.removeItem("wp-last-tab");
  const nav = doc.createElement();
  nav.className = "wp-nav";
  nav.querySelectorAll = (selector) => (selector === ".wp-nav-link" ? [link] : []);
  const link = doc.createElement();
  link.setAttribute("data-tab", "voicemail");
  link.className = "wp-nav-link";
  nav.append(link);
  doc.dispatch("htmx:afterRequest", { target: link });
  assert.equal(localStorage.getItem("wp-last-tab"), "voicemail");
  localStorage.removeItem("wp-last-tab");
});

test("a plain / load restores the remembered tab (E3)", () => {
  const calls = [];
  globalThis.window.htmx = {
    ajax: (verb, url) => {
      calls.push(url);
      return Promise.resolve();
    },
  };
  globalThis.window.location = { pathname: "/" };

  // Signed-in shell: real tab content (no welcome hint), a stored tab,
  // and a rendered nav link for it.
  const content = doc.getElementById("tab-content");
  const panel = doc.createElement();
  panel.className = "wp-panel";
  content.append(panel);
  const nav = doc.getElementById("wp-nav");
  const link = doc.createElement();
  link.setAttribute("data-tab", "history");
  link.className = "wp-nav-link";
  nav.append(link);
  // The stub document's querySelector is a null sink; the restore path
  // reads the nav through it, so route the selector it asks for.
  const realQuerySelector = doc.querySelector;
  doc.querySelector = (selector) =>
    selector === '#wp-nav .wp-nav-link[data-tab="history"]'
      ? link
      : realQuerySelector.call(doc, selector);
  localStorage.setItem("wp-last-tab", "history");
  const replaced = [];
  globalThis.window.history = {
    replaceState: (...args) => replaced.push(args[2]),
  };

  shellApi.restoreLastTab();

  assert.deepEqual(
    calls,
    ["/partials/history", "/partials/nav?active=history"],
    "the stored tab is fetched, content + nav",
  );
  assert.deepEqual(replaced, ["/history"], "the address follows the content");

  doc.querySelector = realQuerySelector;
  localStorage.removeItem("wp-last-tab");
  delete globalThis.window.history;
  delete globalThis.window.htmx;
});

test("restore never overrides a deep link, garbage, or the sign-in hint (E3)", () => {
  const calls = [];
  globalThis.window.htmx = {
    ajax: (verb, url) => {
      calls.push(url);
      return Promise.resolve();
    },
  };
  globalThis.window.location = { pathname: "/messages" };
  localStorage.setItem("wp-last-tab", "history");

  shellApi.restoreLastTab();
  assert.deepEqual(calls, [], "a deep link keeps its own tab");

  globalThis.window.location = { pathname: "/" };
  localStorage.setItem("wp-last-tab", "not-a-tab");
  shellApi.restoreLastTab();
  assert.deepEqual(calls, [], "a stored value no tab renders is ignored");

  // With the link rendered again, the welcome hint is the guard that
  // must refuse the swap (not a missing link).
  localStorage.setItem("wp-last-tab", "history");
  const nav = doc.getElementById("wp-nav");
  const link = doc.createElement();
  link.setAttribute("data-tab", "history");
  link.className = "wp-nav-link";
  nav.append(link);
  const realQuerySelector = doc.querySelector;
  doc.querySelector = (selector) =>
    selector === '#wp-nav .wp-nav-link[data-tab="history"]'
      ? link
      : realQuerySelector.call(doc, selector);
  const content = doc.getElementById("tab-content");
  const welcome = doc.createElement();
  welcome.className = "wp-welcome";
  content.append(welcome);
  shellApi.restoreLastTab();
  assert.deepEqual(calls, [], "the sign-in hint is never replaced");

  welcome.remove();
  doc.querySelector = realQuerySelector;
  localStorage.removeItem("wp-last-tab");
  delete globalThis.window.htmx;
});

test("refreshNav scrolls the active tab back into view (E8)", () => {
  const calls = [];
  // M23: htmx.ajax returns a promise; the .catch rides it.
  globalThis.window.htmx = {
    ajax: (verb, url) => {
      calls.push(url);
      return Promise.resolve();
    },
  };
  const link = doc.createElement();
  link.className = "wp-nav-link wp-active";
  // refreshNav reads the tab from dataset (disconnected from
  // attributes in the stub), so seed it there.
  link.dataset.tab = "history";
  const scrolled = [];
  link.scrollIntoView = (opts) => scrolled.push(opts);
  const realQuerySelector = doc.querySelector;
  doc.querySelector = (selector) =>
    selector === "#wp-nav .wp-nav-link.wp-active" ? link : realQuerySelector.call(doc, selector);

  shellApi.refreshNav();

  assert.deepEqual(
    calls,
    ["/partials/nav?active=history"],
    "the active tab survives the nav re-fetch",
  );
  assert.deepEqual(
    scrolled,
    [{ block: "nearest", inline: "nearest" }],
    "nearest keeps in-view tabs untouched",
  );

  // No scrollIntoView on the node (old browsers): the guard skips the
  // scroll without breaking the re-fetch.
  delete link.scrollIntoView;
  shellApi.refreshNav();
  assert.equal(calls.length, 2, "the re-fetch itself is unaffected");

  doc.querySelector = realQuerySelector;
  delete globalThis.window.htmx;
});

test("a failed nav refresh announces instead of half-applying (M23)", async () => {
  let rejecter;
  globalThis.window.htmx = {
    ajax: () =>
      new Promise((_resolve, reject) => {
        rejecter = reject;
      }),
  };
  const link = doc.createElement();
  link.className = "wp-nav-link wp-active";
  link.dataset.tab = "history";
  const realQuerySelector = doc.querySelector;
  doc.querySelector = (selector) =>
    selector === "#wp-nav .wp-nav-link.wp-active" ? link : realQuerySelector.call(doc, selector);
  doc.getElementById("toasts").replaceChildren();

  // Earlier specs fired the throttled error toast — one through a
  // FUTURE-shifted clock, so the module's lastErrorToast sits a minute
  // ahead. Shift past it for this failure (the 8s window is module
  // state; the clock seam is the one legitimate lever).
  const realNow = shellApi.clock.now;
  shellApi.clock.now = () => realNow() + 120_000;
  try {
    shellApi.refreshNav();
    rejecter(new Error("network down"));
    await Promise.resolve();
    await Promise.resolve();

    const toast = doc.getElementById("toasts").children.at(-1);
    assert.ok(
      toast && toast.textContent.includes("tab strip could not refresh"),
      `the failed refresh names itself, got ${toast && toast.textContent}`,
    );
  } finally {
    shellApi.clock.now = realNow;
    doc.querySelector = realQuerySelector;
    delete globalThis.window.htmx;
  }
});

// T24 V1: the M26 contract — a stale tab-error banner must not outlive
// the request that supersedes it. A successful response clears the slot;
// a failed response keeps it (the banner IS the failed request's
// surface).
test("a successful response clears the tab-error slot; a failed one keeps it", () => {
  const slot = doc.getElementById("wp-tab-error");
  const banner = doc.createElement();
  banner.textContent = "could not load the tab";
  slot.replaceChildren(banner);

  doc.dispatch("htmx:afterRequest", {
    target: doc.createElement(),
    detail: { successful: false },
  });
  assert.ok(slot.children.includes(banner), "a failed response keeps its banner");

  doc.dispatch("htmx:afterRequest", {
    target: doc.createElement(),
    detail: { successful: true },
  });
  assert.equal(slot.children.length, 0, "success supersedes the banner");
});

// T24 V5: the live-context ask runs ONCE per remote — repeated
// wp:calls-changed events for the same call must not re-fetch (the CRM
// race), and an empty remote clears without asking.
test("the live context asks once per remote and clears on the last call end", () => {
  const fetched = [];
  globalThis.window.htmx = {
    ajax: (verb, url) => {
      fetched.push(url);
      return Promise.resolve();
    },
  };
  const slot = doc.getElementById("wp-live-context");
  slot.replaceChildren();
  const calls = doc.getElementById("calls");
  const card = doc.createElement();
  card.selector = ".call-card[data-remote]";
  card.setAttribute("data-remote", "+49301234567");
  calls.replaceChildren(card);

  doc.dispatch("wp:calls-changed", {});
  doc.dispatch("wp:calls-changed", {});
  doc.dispatch("wp:calls-changed", {});
  assert.deepEqual(
    fetched,
    ["/partials/live-context?remote=%2B49301234567"],
    "one ask per remote, however often the event fires",
  );

  calls.replaceChildren();
  doc.dispatch("wp:calls-changed", {});
  assert.equal(slot.children.length, 0, "the last call end clears the slot");
  assert.deepEqual(fetched.length, 1, "clearing never re-asks");

  delete globalThis.window.htmx;
});

test("a rejected live-context fetch degrades silently (no banner mid-call)", async () => {
  let rejecter;
  globalThis.window.htmx = {
    ajax: () =>
      new Promise((_resolve, reject) => {
        rejecter = reject;
      }),
  };
  const slot = doc.getElementById("wp-live-context");
  slot.replaceChildren();
  doc.getElementById("toasts").replaceChildren();
  const calls = doc.getElementById("calls");
  const card = doc.createElement();
  card.selector = ".call-card[data-remote]";
  card.setAttribute("data-remote", "+49301234999");
  calls.replaceChildren(card);

  const unhandled = [];
  const onUnhandled = (err) => unhandled.push(err);
  process.on("unhandledRejection", onUnhandled);
  try {
    doc.dispatch("wp:calls-changed", {});
    rejecter(new Error("network gone"));
    await new Promise((resolve) => setImmediate(resolve));
    await new Promise((resolve) => setImmediate(resolve));
    assert.equal(unhandled.length, 0, "the rejection is handled — no unhandled-rejection noise");
    assert.equal(
      slot.children.length,
      0,
      "the slot stays empty — the doctrine forbids a banner during a live call",
    );
    assert.equal(
      doc.getElementById("toasts").children.length,
      0,
      "no toast either — silence is the written degradation",
    );
  } finally {
    process.off("unhandledRejection", onUnhandled);
    calls.replaceChildren();
    delete globalThis.window.htmx;
  }
});

// --- voicemail player (M13 C1–C3/C9) ------------------------------------

// Builds one player row from REGISTRY instances: the shell looks every
// node up by getElementById, and only registry hits resolve to the same
// object the test holds.
const makePlayerRow = (uuid, { unread = true } = {}) => {
  const row = doc.createElement();
  row.id = "vm-" + uuid;
  row.className = "wp-row wp-vm-row" + (unread ? " wp-unread" : "");
  const audio = doc.getElementById("vm-audio-" + uuid);
  audio.setAttribute("data-vm-src", "/phone-api/x");
  audio.paused = true;
  audio.controls = false;
  const played = [];
  audio.play = () => {
    played.push("play");
    audio.paused = false;
    return Promise.resolve();
  };
  audio.pause = () => {
    played.push("pause");
    audio.paused = true;
  };
  audio.playCalls = played;
  const play = doc.getElementById("vm-play-" + uuid);
  play.className = "wp-mini wp-vm-play";
  play.innerHTML = "";
  play.hidden = false;
  play.setAttribute("data-vm-play", uuid);
  play.setAttribute("data-label-play", "Play");
  play.setAttribute("data-label-pause", "Pause");
  const speed = doc.getElementById("vm-speed-" + uuid);
  speed.className = "wp-mini wp-vm-speed";
  speed.textContent = "1×";
  speed.setAttribute("data-vm-speed", uuid);
  row.append(audio, play, speed);
  return { row, audio, play, speed };
};

test("vmPeaks reduces PCM to max-abs bars", () => {
  const empty = shellApi.vmPeaks([], 4);
  assert.deepEqual(empty, [0, 0, 0, 0], "silence renders as flat bars");

  const two = shellApi.vmPeaks([0, -1, 0.5, 0.25], 2);
  assert.deepEqual(two, [1, 0.5], "each bar is the max abs of its slice");

  const carried = shellApi.vmPeaks([0.5], 3);
  assert.deepEqual(carried, [0.5, 0.5, 0.5], "bars beyond the samples carry the neighbor");
});

test("vmClock renders the server's m:ss shape", () => {
  assert.equal(shellApi.vmClock(0), "0:00");
  assert.equal(shellApi.vmClock(5.9), "0:05");
  assert.equal(shellApi.vmClock(65), "1:05");
  assert.equal(shellApi.vmClock(-3), "0:00");
  assert.equal(shellApi.vmClock(undefined), "0:00");
  assert.equal(shellApi.vmClock(NaN), "0:00");
});

test("errorMessage quotes every throw shape the shell can see", () => {
  assert.equal(shellApi.errorMessage(new Error("boom")), "boom");
  assert.equal(shellApi.errorMessage("plain string"), "plain string");
  assert.equal(shellApi.errorMessage({ code: 42 }), "[object Object]");
  assert.equal(shellApi.errorMessage(null), "null");
  assert.equal(shellApi.errorMessage(undefined), "undefined");
});

test("the play button drives the audio and falls back honestly", async () => {
  const { row, audio, play } = makePlayerRow("u1");
  // No fetch in node: the waveform build must fail → native controls.
  doc.dispatch("click", { target: play });
  assert.deepEqual(audio.playCalls, ["play"], "the click starts the audio");
  // The fallback rides vmBuildWave's rejection — a microtask later.
  await new Promise((resolve) => setTimeout(resolve, 0));
  assert.equal(audio.controls, true, "without WebAudio the native UI takes over");
  assert.equal(play.hidden, true, "the custom play button hides in the fallback");
  const toast = toasts().children.at(-1);
  assert.match(toast.textContent, /built-in player controls/);
});

// The silent-play defect: a failed recording (404/403/undecodable) used to
// answer NOTHING — the play() rejection was swallowed. The element error and
// the rejection now surface ONE honest toast per failure episode.
test("a failed recording surfaces one honest toast, deduped", async () => {
  const { audio, play } = makePlayerRow("u9");
  const failedCount = () =>
    toasts()
      .children.map((toast) => toast.textContent)
      .filter((text) => text.includes("playback failed")).length;
  const before = failedCount();
  audio.play = () => Promise.reject({ name: "NotSupportedError" });
  doc.dispatch("click", { target: play });
  const onError = audio.listeners.error[0];
  onError();
  await new Promise((resolve) => setTimeout(resolve, 0));
  assert.equal(
    failedCount() - before,
    1,
    "the element error and the play() rejection dedup into one toast",
  );
  assert.match(toasts().children.at(-1).textContent, /could not be loaded/);
});

// The 2026-12-10 prod defect: the phone API mints a fresh signed token on
// every message-list read, so every panel re-render carried a different
// recording URL. With that URL on a src attribute the morph synced it onto
// the kept element, which re-ran the media load and silenced the clip at
// its first millisecond (the player's own read receipt triggers the swap).
// The shell sources the element from data-vm-src ONCE; a morph may hand it
// a fresher token and strip the JS-written src, and a resume must keep the
// resource that is already loaded.
test("a morph's fresh token never re-loads a sourced element", async () => {
  const { audio, play } = makePlayerRow("u-token");
  const assigned = [];
  Object.defineProperty(audio, "src", {
    configurable: true,
    set(value) {
      assigned.push(value);
    },
    get() {
      return assigned.at(-1) || "";
    },
  });
  doc.dispatch("click", { target: play });
  await new Promise((resolve) => setTimeout(resolve, 0));
  assert.deepEqual(
    assigned,
    ["/phone-api/x"],
    "the first play sources the element from data-vm-src",
  );
  // What a panel morph does to the kept element.
  audio.setAttribute("data-vm-src", "/phone-api/x?t=fresh&e=2");
  audio.removeAttribute("src");
  doc.dispatch("click", { target: play });
  assert.equal(audio.paused, true, "the second click pauses the running clip");
  doc.dispatch("click", { target: play });
  assert.equal(audio.paused, false, "the third click resumes it");
  assert.deepEqual(
    assigned,
    ["/phone-api/x"],
    "a resume keeps the loaded resource; the fresh token is not forced onto src",
  );
});

// A load that FAILED is the one case where a newer URL is wanted: the
// same dead recording must not loop, a refreshed token must be picked up.
test("a failed load re-sources only from a URL it has not tried", async () => {
  const { audio, play } = makePlayerRow("u-retry");
  const assigned = [];
  Object.defineProperty(audio, "src", {
    configurable: true,
    set(value) {
      assigned.push(value);
    },
    get() {
      return assigned.at(-1) || "";
    },
  });
  Object.defineProperty(audio, "error", {
    configurable: true,
    get() {
      return assigned.length ? { code: 4 } : null;
    },
  });
  const click = async () => {
    doc.dispatch("click", { target: play });
    await new Promise((resolve) => setTimeout(resolve, 0));
  };
  await click();
  audio.removeAttribute("src");
  await click();
  assert.deepEqual(assigned, ["/phone-api/x"], "the same URL is not retried");
  audio.setAttribute("data-vm-src", "/phone-api/x?t=fresh&e=2");
  await click();
  assert.deepEqual(
    assigned,
    ["/phone-api/x", "/phone-api/x?t=fresh&e=2"],
    "a fresher token is picked up after a failure",
  );
});

test("an interrupted play attempt stays silent (AbortError is benign)", async () => {
  const { audio, play } = makePlayerRow("u10");
  const failedCount = () =>
    toasts()
      .children.map((toast) => toast.textContent)
      .filter((text) => text.includes("playback failed")).length;
  const before = failedCount();
  audio.play = () => Promise.reject({ name: "AbortError" });
  doc.dispatch("click", { target: play });
  await new Promise((resolve) => setTimeout(resolve, 0));
  assert.equal(failedCount() - before, 0, "an interruption is not a product failure");
});

// One honest toast per failure: an unreachable recording used to speak
// TWICE — the playback-failed toast AND the "waveform unavailable"
// fallback toast, a contradicting verdict on a dead player. The fallback
// now stays silent when the recording fetch itself failed and the honest
// toast owns the verdict.
test("a dead recording keeps one toast — the fallback stays silent", async () => {
  const { audio, play } = makePlayerRow("u11");
  const realFetch = globalThis.fetch;
  const realCtor = window.AudioContext;
  globalThis.fetch = () => Promise.reject(new TypeError("Failed to fetch"));
  window.AudioContext = function FakeAudioContext() {};
  // Fresh host: earlier specs leave toasts behind and shellToast's
  // identical-consecutive dedup would swallow this spec's honest toast
  // after u9's look-alike — counting an EMPTY host makes the assertion
  // absolute (exactly one toast, no fallback noise) instead of a delta.
  toasts().children.length = 0;
  try {
    doc.dispatch("click", { target: play });
    audio.listeners.error[0]();
    await new Promise((resolve) => setTimeout(resolve, 0));
  } finally {
    globalThis.fetch = realFetch;
    if (realCtor === undefined) delete window.AudioContext;
    else window.AudioContext = realCtor;
  }
  assert.equal(audio.controls, true, "native controls still engage for a broken row");
  assert.equal(
    toasts().children.length,
    1,
    "exactly one honest toast — no waveform-fallback noise",
  );
  assert.match(toasts().children.at(-1).textContent, /could not be loaded/);
});

// C9, rewritten for the confirmed write: playing a message is the user
// reading it, but the unread styling drops only on the server's 2xx, the
// nav badge follows from refreshNav instead of an optimistic count, and
// one request covers a whole play intent (the shell marks the audio at
// request start; vmTogglePlay spends that mark right before a fresh play).
const VM_READ_FAILED_TEXT =
  "voicemail not marked as read: the update failed, press play again or use Mark read";

// Records the mark-read POSTs. vmBuildWave stays out of the recorder's
// way: no AudioContext is installed here, so the waveform build rejects
// before it ever reaches fetch.
const recordReads = (respond) => {
  const calls = [];
  const realFetch = globalThis.fetch;
  globalThis.fetch = (url, init) => {
    calls.push({ url, init });
    return Promise.resolve(respond());
  };
  return {
    calls,
    restore: () => {
      globalThis.fetch = realFetch;
    },
  };
};

const flushAsync = () => new Promise((resolve) => setTimeout(resolve, 0));

const failedReadToasts = () =>
  toasts().children.filter((t) => t.textContent === VM_READ_FAILED_TEXT).length;

test("a first playing on an unread row posts the read once, with the CSRF header", async () => {
  const reads = recordReads(() => ({ ok: true, status: 200 }));
  // csrfToken() reads the server-rendered meta; the stub DOM resolves
  // selectors through the exact .selector convention, so the fake carries
  // it verbatim under a parked host element.
  const csrfMeta = doc.createElement("");
  csrfMeta.selector = 'meta[name="csrf-token"]';
  csrfMeta.setAttribute("content", "vm-spec-csrf-token");
  doc.getElementById("vm-spec-meta-host").append(csrfMeta);
  const { row, audio, play } = makePlayerRow("u2");
  try {
    doc.dispatch("click", { target: play });
    // The media listeners were wired lazily on first interaction.
    audio.listeners.playing[0]();
    audio.listeners.playing[0](); // a stuttering stream fires playing twice
    audio.listeners.timeupdate[0](); // repaints ride the same play intent
    assert.deepEqual(
      reads.calls.map((call) => call.url),
      ["/voicemail/read?uuid=u2&read=1"],
      "one POST per play intent, however often playing fires",
    );
    const post = reads.calls[0];
    assert.equal(post.init.method, "POST");
    assert.equal(post.init.credentials, "same-origin");
    assert.equal(
      post.init.headers["X-CSRF-Token"],
      "vm-spec-csrf-token",
      "the write carries the CSRF header like every shell POST",
    );
    // The repaint doubles as the C3 chrome check on the live row.
    assert.ok(row.classList.contains("wp-playing"), "C3: the row is marked playing");
    assert.match(String(play.innerHTML), /<svg/, "the pause control is an inline SVG icon");

    const settled = makePlayerRow("u2-read", { unread: false });
    doc.dispatch("click", { target: settled.play });
    settled.audio.listeners.playing[0]();
    assert.equal(reads.calls.length, 1, "an already-read row posts nothing");
  } finally {
    await flushAsync();
    csrfMeta.remove();
    reads.restore();
  }
});

test("a confirmed read drops the unread styling and nudges the panel and nav", async () => {
  const reads = recordReads(() => ({ ok: true, status: 200 }));
  const realHtmx = globalThis.window.htmx;
  const triggered = [];
  const navLoads = [];
  globalThis.window.htmx = {
    trigger: (target, eventName) => triggered.push([target, eventName]),
    ajax: (_verb, source) => {
      navLoads.push(source);
      return Promise.resolve();
    },
  };
  let changed = 0;
  const probe = () => {
    changed += 1;
  };
  document.addEventListener("wp:voicemail-changed", probe);
  const { row, audio, play } = makePlayerRow("u4");
  try {
    doc.dispatch("click", { target: play });
    audio.listeners.playing[0]();
    await flushAsync();
    assert.ok(
      !row.classList.contains("wp-unread"),
      "the server's confirmation drops the unread styling",
    );
    assert.equal(changed, 1, "the confirmation announces itself on document");
    assert.deepEqual(
      triggered,
      [["#voicemail-panel", "sse:voicemail"]],
      "the panel re-render rides htmx.trigger",
    );
    assert.ok(
      navLoads.some((source) => source.startsWith("/partials/nav")),
      "the change event refreshes the nav badges",
    );
  } finally {
    document.removeEventListener("wp:voicemail-changed", probe);
    globalThis.window.htmx = realHtmx;
    reads.restore();
  }
});

test("a refused read keeps the row unread and toasts the exact failure once", async () => {
  const reads = recordReads(() => ({ ok: false, status: 500 }));
  const { row, audio, play } = makePlayerRow("u5");
  doc.dispatch("click", { target: play });
  const onPlaying = audio.listeners.playing[0];
  onPlaying();
  await flushAsync();
  assert.equal(reads.calls.length, 1);
  assert.ok(
    row.classList.contains("wp-unread"),
    "without the server's yes the unread styling stays",
  );
  assert.equal(failedReadToasts(), 1, "the refusal owns exactly one honest toast");
  assert.equal(
    toasts().children.at(-1).textContent,
    VM_READ_FAILED_TEXT,
    "the toast names the remedy: press play again or use Mark read",
  );
  onPlaying(); // the same play intent again: no new request, no new toast
  await flushAsync();
  assert.equal(reads.calls.length, 1, "the open intent is never re-posted");
  assert.equal(failedReadToasts(), 1);
  reads.restore();
});

test("a new user-initiated play after a refused read posts again, still one toast", async () => {
  // The network dies outright this time: a thrown fetch failure must
  // degrade exactly like an HTTP refusal.
  const networkGone = () => Promise.reject(new TypeError("network gone"));
  const reads = recordReads(networkGone);
  const { audio, play } = makePlayerRow("u6");
  doc.dispatch("click", { target: play });
  audio.listeners.playing[0]();
  await flushAsync();
  assert.equal(reads.calls.length, 1);
  // A fresh play intent: vmTogglePlay spends the WeakSet mark right before
  // play(), so the replay posts again, while the one-warn-toast budget per
  // page keeps the noise down.
  audio.paused = true;
  doc.dispatch("click", { target: play });
  audio.listeners.playing[0]();
  await flushAsync();
  assert.equal(reads.calls.length, 2, "the replay is a new intent and posts the read again");
  assert.equal(failedReadToasts(), 1, "the per-page toast budget holds");
  reads.restore();
});

test("the nav refresh follows voicemail write successes and change nudges only", () => {
  const realHtmx = globalThis.window.htmx;
  const navLoads = [];
  globalThis.window.htmx = {
    trigger: () => {},
    ajax: (_verb, source) => {
      navLoads.push(source);
      return Promise.resolve();
    },
  };
  const navRefreshes = () => navLoads.filter((source) => source.startsWith("/partials/nav")).length;
  try {
    const before = navRefreshes();
    doc.dispatch("htmx:afterRequest", {
      detail: {
        successful: true,
        pathInfo: { requestPath: "/voicemail/read?uuid=u7&read=1" },
      },
    });
    assert.equal(
      navRefreshes() - before,
      1,
      "a successful voicemail write refreshes the nav badge",
    );
    doc.dispatch("htmx:afterRequest", {
      detail: {
        successful: true,
        pathInfo: { requestPath: "/partials/voicemail?unread=1" },
      },
    });
    assert.equal(navRefreshes() - before, 1, "loading the panel partial is not a voicemail write");
    doc.dispatch("htmx:afterRequest", {
      detail: {
        successful: false,
        pathInfo: { requestPath: "/voicemail/read?uuid=u7&read=1" },
      },
    });
    assert.equal(navRefreshes() - before, 1, "a failed request refreshes nothing");
    doc.dispatch("wp:voicemail-changed", {});
    assert.equal(navRefreshes() - before, 2, "the change nudge refreshes the nav too");
  } finally {
    globalThis.window.htmx = realHtmx;
  }
});

test("a morph-stale speed label heals to the live rate on the next repaint", () => {
  const { audio, play, speed } = makePlayerRow("u8");
  doc.dispatch("click", { target: play });
  audio.playbackRate = 1.5;
  speed.textContent = "1×"; // a panel morph re-rendered the default label
  audio.listeners.timeupdate[0]();
  assert.equal(
    speed.textContent,
    "1.5×",
    "the repaint re-asserts the label from the audio's live rate",
  );
});

test("the speed toggle walks the ladder and writes it back", () => {
  const { audio, speed } = makePlayerRow("u3");
  const labels = [speed.textContent];
  for (let i = 0; i < 5; i++) {
    doc.dispatch("click", { target: speed });
    labels.push(speed.textContent);
  }
  assert.deepEqual(
    labels,
    ["1×", "1.5×", "2×", "0.5×", "1×", "1.5×"],
    "the ladder cycles 1 → 1.5 → 2 → 0.5 → 1",
  );
  assert.equal(audio.playbackRate, 1.5, "the rate lands on the audio element");
});

// 2e. Reply snippets (M21): a chip fills the compose box — REPLACE, the
// data-sms prefill precedent — closes an open picker, and leaves
// strangers untouched.
test("a snippet chip replaces the reply text and focuses the composer", () => {
  const composer = doc.createElement("");
  composer.selector = "textarea.wp-compose-body";
  composer.value = "half-typed answer";
  const details = doc.createElement("");
  details.selector = "details";
  details.open = true;
  const chip = doc.createElement("");
  chip.selector = "[data-snippet]";
  chip.attrs["data-snippet"] = "Thanks, on it!";
  const form = doc.createElement("");
  form.selector = "form.wp-compose";
  form.append(composer, details);
  details.append(chip);

  doc.dispatch("click", { target: chip });
  assert.equal(composer.value, "Thanks, on it!");
  assert.ok(composer.focused, "the composer takes focus for a quick edit");
  assert.equal(details.open, false, "the picker closes after the fill");

  // A click with no snippet context changes nothing.
  const stranger = doc.createElement("");
  stranger.selector = "[data-dial]";
  doc.dispatch("click", { target: stranger });
  assert.equal(composer.value, "Thanks, on it!");
});

test("a snippet outside any compose form is a no-op", () => {
  const orphan = doc.createElement("");
  orphan.selector = "[data-snippet]";
  orphan.attrs["data-snippet"] = "nowhere to land";
  doc.dispatch("click", { target: orphan });
});

// 2f. Attachment lightbox (M21.1): the click opens the singleton dialog
// instead of navigating; a second open reuses it; the close button shuts
// it (ESC and the backdrop are native dialog behavior).
test("an image attachment opens the singleton lightbox, not a navigation", () => {
  const link = doc.createElement("");
  link.selector = "a[data-lightbox]";
  link.attrs.href = "/attachments/Att:first";
  link.attrs["data-lightbox"] = "pic.png";
  let prevented = false;
  doc.dispatch("click", {
    target: link,
    preventDefault() {
      prevented = true;
    },
  });
  assert.ok(prevented, "the download/navigation default is suppressed");

  const dialog = doc.body.children.find((child) => child.id === "wp-lightbox");
  assert.ok(dialog, "the dialog exists");
  assert.ok(dialog.opened, "showModal ran");
  const image = dialog.children.find((child) => child.src === "/attachments/Att:first");
  assert.ok(image, "the full-size blob src landed on the dialog image");
  assert.equal(image.alt, "pic.png");

  // The second open reuses the singleton and swaps the src.
  const second = doc.createElement("");
  second.selector = "a[data-lightbox]";
  second.attrs.href = "/attachments/Att:second";
  second.attrs["data-lightbox"] = "other.png";
  doc.dispatch("click", { target: second, preventDefault() {} });
  assert.equal(
    doc.body.children.filter((child) => child.id === "wp-lightbox").length,
    1,
    "one dialog, not one per image",
  );
  const imageAfter = dialog.children.find((child) => child.src === "/attachments/Att:second");
  assert.ok(imageAfter, "the singleton's image src follows the click");
  assert.equal(imageAfter.alt, "other.png");

  // The close button shuts it; a plain image click does not.
  const closeButton = dialog.children.find(
    (child) => child.type === "button" && child.textContent === "✕ Close",
  );
  closeButton.listeners.click.forEach((fn) => fn());
  assert.equal(dialog.opened, false);
});

// --- data-transcribe-src (server-rendered tabs) ------------------------------
// The delegated handler + the auto-start pass behind every server-rendered
// transcription surface (voicemail rows, MMS audio attachments).

const settle = async (rounds = 10) => {
  while (rounds--) await new Promise((resolve) => setImmediate(resolve));
};

test("a data-transcribe-src click fetches the audio, POSTs the seam, renders the text", async () => {
  const calls = [];
  globalThis.fetch = async (url, options = {}) => {
    calls.push({ url, options });
    if (String(url).startsWith("/vm-audio/")) {
      return {
        ok: true,
        status: 200,
        blob: async () => ({ type: "audio/wav" }),
      };
    }
    return {
      ok: true,
      status: 200,
      json: async () => ({ text: "  hi from voicemail  " }),
    };
  };
  const btn = doc.getElementById("vm-btn-spec");
  btn.selector = "[data-transcribe-src]";
  btn.setAttribute("data-transcribe-src", "/vm-audio/1001/abc.wav");
  btn.setAttribute("data-transcribe-target", "vm-transcript-spec");

  doc.dispatch("click", { target: btn });
  await settle();

  assert.equal(calls.length, 2, "one audio fetch, one seam POST");
  assert.equal(calls[0].url, "/vm-audio/1001/abc.wav");
  assert.match(calls[1].url, /^\/api\/transcribe\?/);
  assert.match(calls[1].url, /filename=abc\.wav/);
  assert.equal(calls[1].options.method, "POST");
  assert.equal(calls[1].options.headers["Content-Type"], "audio/wav");
  const target = doc.getElementById("vm-transcript-spec");
  assert.equal(target.textContent, "hi from voicemail");
  assert.equal(target.hidden, false);
});

test("a failed auto-transcribe renders the honest failure line into the target", async () => {
  // The 2026-10-08 asr-continuation row, pinned: a failed transcribe
  // (audio fetch OR seam POST) must render "Transcription failed (…)"
  // INTO the transcript node — visible, named, once — never a silent
  // empty div beside a button that looks done.
  globalThis.fetch = async (url) => {
    if (String(url).startsWith("/vm-audio/")) {
      return { ok: true, status: 200, blob: async () => ({ type: "audio/wav" }) };
    }
    return { ok: false, status: 503 };
  };
  const btn = doc.getElementById("vm-btn-spec");
  btn.selector = "[data-transcribe-src]";
  btn.setAttribute("data-transcribe-src", "/vm-audio/1001/dead.wav");
  btn.setAttribute("data-transcribe-target", "vm-transcript-spec");
  const target = doc.getElementById("vm-transcript-spec");

  doc.dispatch("click", { target: btn });
  await settle();

  assert.equal(target.hidden, false, "the transcript node stays visible");
  assert.match(target.textContent, /^Transcription failed \(HTTP 503\)$/);
});

test("auto-start transcribes rendered audio once per src+target, only with the seam on", async () => {
  const calls = [];
  globalThis.fetch = async (url, options = {}) => {
    calls.push({ url, options });
    if (String(url).startsWith("/vm-audio/")) {
      return {
        ok: true,
        status: 200,
        blob: async () => ({ type: "audio/wav" }),
      };
    }
    return { ok: true, status: 200, json: async () => ({ text: "auto text" }) };
  };
  const btn = doc.getElementById("vm-btn-auto");
  btn.selector = "[data-transcribe-src]";
  btn.setAttribute("data-transcribe-src", "/vm-audio/1001/auto.wav");
  btn.setAttribute("data-transcribe-target", "vm-transcript-auto");
  const target = doc.getElementById("vm-transcript-auto");
  const originalQuerySelectorAll = doc.querySelectorAll;
  doc.querySelectorAll = (selector) =>
    selector === "[data-transcribe-src]" ? [btn] : originalQuerySelectorAll(selector);
  const waitDebounce = () => new Promise((resolve) => setTimeout(resolve, 400));

  // Seam off (no PBX_CONFIG.asr): renders never POST on their own.
  doc.dispatch("htmx:afterSwap", {});
  await waitDebounce();
  assert.equal(calls.length, 0, "auto-start is gated on the ASR flag");

  // Seam on: the swap alone drives one transcription.
  globalThis.window.PBX_CONFIG = { asr: true };
  doc.dispatch("htmx:afterSwap", {});
  await waitDebounce();
  const seamPosts = () => calls.filter((c) => String(c.url).startsWith("/api/transcribe"));
  assert.equal(seamPosts().length, 1);
  assert.equal(target.textContent, "auto text");

  // A morph re-render of the SAME row never re-POSTs.
  doc.dispatch("htmx:afterSwap", {});
  await waitDebounce();
  assert.equal(seamPosts().length, 1);

  // A target that already carries text (a prior run preserved by the
  // morph) is never re-run — simulate by resetting the seen key through
  // a NEW src (a different message).
  btn.setAttribute("data-transcribe-src", "/vm-audio/1001/other.wav");
  target.textContent = "already transcribed";
  doc.dispatch("htmx:afterSwap", {});
  await waitDebounce();
  assert.equal(seamPosts().length, 1, "filled targets are left alone");

  delete globalThis.window.PBX_CONFIG;
  doc.querySelectorAll = originalQuerySelectorAll;
});

// M8 F31: a dozen rendered clips must not stampede the seam's flood
// budget — auto-runs ride ONE promise chain, so the second clip's first
// fetch only happens after the first run fully settles.
test("auto-runs serialize: the next clip starts only after the previous run settles", async () => {
  const calls = [];
  let releaseFirst;
  globalThis.fetch = async (url, options = {}) => {
    calls.push(String(url));
    if (String(url).startsWith("/vm-audio/2001/ser-a")) {
      return {
        ok: true,
        status: 200,
        blob: async () => ({ type: "audio/wav" }),
      };
    }
    if (String(url).startsWith("/vm-audio/2001/ser-b")) {
      return {
        ok: true,
        status: 200,
        blob: async () => ({ type: "audio/wav" }),
      };
    }
    if (String(url).includes("filename=ser-a.wav")) {
      // Gated: the first run stays in flight until the test releases it.
      return new Promise((resolve) => {
        releaseFirst = () =>
          resolve({
            ok: true,
            status: 200,
            json: async () => ({ text: "first done" }),
          });
      });
    }
    return {
      ok: true,
      status: 200,
      json: async () => ({ text: "second done" }),
    };
  };

  const btnA = doc.getElementById("vm-btn-ser-a");
  const btnB = doc.getElementById("vm-btn-ser-b");
  for (const [btn, name] of [
    [btnA, "ser-a"],
    [btnB, "ser-b"],
  ]) {
    btn.selector = "[data-transcribe-src]";
    btn.setAttribute("data-transcribe-src", `/vm-audio/2001/${name}.wav`);
    btn.setAttribute("data-transcribe-target", `vm-transcript-${name}`);
  }
  const originalQuerySelectorAll = doc.querySelectorAll;
  doc.querySelectorAll = (selector) =>
    selector === "[data-transcribe-src]" ? [btnA, btnB] : originalQuerySelectorAll(selector);
  globalThis.window.PBX_CONFIG = { asr: true };

  doc.dispatch("htmx:afterSwap", {});
  await new Promise((resolve) => setTimeout(resolve, 400));
  const firstSeamAt = calls.findIndex((url) => url.includes("filename=ser-a.wav"));
  assert.ok(firstSeamAt >= 0, "the first clip's seam POST started");
  await settle();
  assert.equal(
    calls.filter((url) => url.startsWith("/vm-audio/2001/ser-b")).length,
    0,
    "the second clip has not even fetched its audio yet",
  );

  releaseFirst();
  await settle(20);
  const secondAudioAt = calls.findIndex((url) => url.startsWith("/vm-audio/2001/ser-b"));
  assert.ok(secondAudioAt > firstSeamAt, "the second run starts only after the first settles");
  assert.equal(doc.getElementById("vm-transcript-ser-a").textContent, "first done");
  assert.equal(doc.getElementById("vm-transcript-ser-b").textContent, "second done");

  delete globalThis.window.PBX_CONFIG;
  doc.querySelectorAll = originalQuerySelectorAll;
});

// M8 F31: a 429 from the flood budget is retried ONCE after the
// Retry-After delay — and a second 429 stops there (the bound keeps a
// hostile header from freezing the tab in a retry loop).
test("a 429 is retried once after Retry-After; a second 429 fails honestly", async () => {
  const calls = [];
  let ok429Attempts = 0;
  let fail429Attempts = 0;
  globalThis.fetch = async (url) => {
    calls.push(String(url));
    if (String(url).startsWith("/vm-audio/2001/")) {
      return {
        ok: true,
        status: 200,
        blob: async () => ({ type: "audio/wav" }),
      };
    }
    if (String(url).includes("filename=retry-ok.wav")) {
      ok429Attempts += 1;
      if (ok429Attempts === 1) {
        return {
          ok: false,
          status: 429,
          headers: new Headers({ "Retry-After": "1" }),
        };
      }
      return {
        ok: true,
        status: 200,
        json: async () => ({ text: "healed text" }),
      };
    }
    fail429Attempts += 1;
    return {
      ok: false,
      status: 429,
      headers: new Headers({ "Retry-After": "1" }),
    };
  };

  const okBtn = doc.getElementById("vm-btn-retry-ok");
  const failBtn = doc.getElementById("vm-btn-retry-fail");
  for (const [btn, name] of [
    [okBtn, "retry-ok"],
    [failBtn, "retry-fail"],
  ]) {
    btn.selector = "[data-transcribe-src]";
    btn.setAttribute("data-transcribe-src", `/vm-audio/2001/${name}.wav`);
    btn.setAttribute("data-transcribe-target", `vm-transcript-${name}`);
  }

  doc.dispatch("click", { target: okBtn });
  doc.dispatch("click", { target: failBtn });
  await settle();
  assert.equal(ok429Attempts, 1, "first attempt answered 429, retry still pending");
  assert.equal(fail429Attempts, 1, "no retry before the Retry-After delay");

  await new Promise((resolve) => setTimeout(resolve, 1300));
  await settle();
  assert.equal(ok429Attempts, 2, "exactly one retry after the delay");
  assert.equal(doc.getElementById("vm-transcript-retry-ok").textContent, "healed text");
  assert.equal(fail429Attempts, 2, "the second 429 also gets exactly one retry");
  assert.match(
    doc.getElementById("vm-transcript-retry-fail").textContent,
    /HTTP 429/,
    "a second 429 surfaces as a failure, never a loop",
  );
});

// M11: the History transcript delete affordance. Confirm-gated (the
// server's localized prompt), owner-scoped DELETE, honest removal — a
// failed delete keeps the row and says so.
test("data-delete-transcript confirms, DELETEs, and removes the row only on success", async () => {
  const calls = [];
  globalThis.fetch = async (url, options = {}) => {
    calls.push({ url: String(url), options });
    return { ok: true, status: 204 };
  };
  const confirmations = [];
  globalThis.window.confirm = (text) => {
    confirmations.push(text);
    return confirmations.length === 1 ? false : true;
  };

  const section = doc.createElement();
  section.className = "wp-transcripts";
  const row = doc.createElement();
  row.className = "wp-transcript-call";
  const btn = doc.createElement();
  btn.selector = "[data-delete-transcript]";
  btn.setAttribute("data-delete-transcript", "call-x");
  btn.setAttribute("data-confirm", "Wirklich löschen?");
  row.append(btn);
  section.append(row);

  // A declined confirm never reaches the network.
  doc.dispatch("click", { target: btn });
  await settle();
  assert.deepEqual(
    confirmations,
    ["Wirklich löschen?"],
    "the server's prompt is what the user sees",
  );
  assert.equal(calls.length, 0, "declined confirm sends nothing");
  assert.equal(section.children.length, 1, "the row stays");

  // A failed delete keeps the row and toasts the truth.
  globalThis.fetch = async (url, options = {}) => {
    calls.push({ url: String(url), options });
    return { ok: false, status: 500 };
  };
  doc.dispatch("click", { target: btn });
  await settle();
  assert.equal(calls.length, 1);
  assert.equal(calls[0].url, "/api/transcripts?call=call-x");
  assert.equal(calls[0].options.method, "DELETE");
  assert.equal(calls[0].options.headers["X-CSRF-Token"], "", "the CSRF header rides the delete");
  assert.equal(section.children.length, 1, "a failed delete keeps the row");
  assert.match(toasts().children.at(-1).textContent, /could not delete/i, "the failure says so");

  // Success: the row goes, and the emptied section goes with it.
  globalThis.fetch = async (url, options = {}) => {
    calls.push({ url: String(url), options });
    return { ok: true, status: 204 };
  };
  doc.dispatch("click", { target: btn });
  await settle();
  assert.equal(calls.length, 2);
  assert.equal(section.children.length, 0, "the row is gone");
  assert.equal(section.parent, null, "the emptied section removed itself");
  assert.match(toasts().children.at(-1).textContent, /transcript deleted/i);

  delete globalThis.window.confirm;
});

// M16: copy affordances. History rows carry data-copy-transcript; the
// on-demand chips (planted by the transcribe flow) carry data-copy-target.
test("data-copy-transcript copies the row's transcript and toasts honestly", async () => {
  const copied = [];
  globalThis.navigator.clipboard = {
    writeText: (text) => {
      copied.push(text);
      return Promise.resolve();
    },
  };
  const row = doc.createElement();
  row.className = "wp-transcript-call";
  const text = doc.createElement();
  text.className = "wp-transcript-text";
  text.textContent = "guten tag wie gehts";
  const btn = doc.createElement();
  btn.selector = "[data-copy-transcript]";
  btn.setAttribute("data-copy-transcript", "call-x");
  row.append(text, btn);

  doc.dispatch("click", { target: btn });
  await settle();
  assert.deepEqual(copied, ["guten tag wie gehts"]);
  assert.match(toasts().children.at(-1).textContent, /copied to clipboard/i);

  // An empty row says so instead of copying nothing.
  text.textContent = "";
  doc.dispatch("click", { target: btn });
  await settle();
  assert.equal(copied.length, 1);
  assert.match(toasts().children.at(-1).textContent, /nothing to copy yet/i);

  // A clipboard failure keeps the text and says so.
  globalThis.navigator.clipboard = {
    writeText: () => Promise.reject(new Error("denied")),
  };
  text.textContent = "real words";
  doc.dispatch("click", { target: btn });
  await settle();
  assert.match(toasts().children.at(-1).textContent, /could not copy/i);

  delete globalThis.navigator.clipboard;
});

// #40: transcript download. History rows carry data-download-transcript;
// shell.js builds a text/plain blob from the rendered row and triggers
// one file save named after the call id.
test("data-download-transcript saves the row's transcript as a text file", async () => {
  const blobs = [];
  const revoked = [];
  globalThis.URL.createObjectURL = (blob) => {
    blobs.push(blob);
    return `blob:${blobs.length}`;
  };
  globalThis.URL.revokeObjectURL = (u) => revoked.push(u);

  const row = doc.createElement();
  row.className = "wp-transcript-call";
  const text = doc.createElement();
  text.className = "wp-transcript-text";
  text.textContent = "guten tag wie gehts";
  const btn = doc.createElement();
  btn.selector = "[data-download-transcript]";
  btn.setAttribute("data-download-transcript", "call-42");
  row.append(text, btn);

  doc.dispatch("click", { target: btn });
  await settle();
  assert.equal(blobs.length, 1, "one blob was offered for object-URLing");
  assert.equal(await blobs[0].text(), "guten tag wie gehts");
  assert.deepEqual(revoked, ["blob:1"], "the object URL is revoked after the save");
  assert.match(toasts().children.at(-1).textContent, /transcript downloaded/i);

  // An empty row says so instead of saving an empty file.
  text.textContent = "";
  doc.dispatch("click", { target: btn });
  await settle();
  assert.equal(blobs.length, 1);
  assert.match(toasts().children.at(-1).textContent, /nothing to download yet/i);

  delete globalThis.URL.createObjectURL;
  delete globalThis.URL.revokeObjectURL;
});

test("a real transcription plants a copy chip; empty results plant nothing", async () => {
  const copied = [];
  globalThis.navigator.clipboard = {
    writeText: (text) => {
      copied.push(text);
      return Promise.resolve();
    },
  };
  let reply = { text: "" };
  globalThis.fetch = async (url) => {
    if (String(url).startsWith("/vm-audio/")) {
      return {
        ok: true,
        status: 200,
        blob: async () => ({ type: "audio/wav" }),
      };
    }
    return { ok: true, status: 200, json: async () => reply };
  };
  const holder = doc.createElement();
  const target = doc.getElementById("vm-transcript-chip-spec");
  holder.append(target);
  doc.body.append(holder);
  const btn = doc.getElementById("vm-btn-chip-spec");
  btn.selector = "[data-transcribe-src]";
  btn.setAttribute("data-transcribe-src", "/vm-audio/1001/chip.wav");
  btn.setAttribute("data-transcribe-target", "vm-transcript-chip-spec");
  // The chip guard probes document level; route the attribute selector
  // into the stub tree.
  const realQS = doc.querySelector;
  doc.querySelector = (selector) => {
    const match = /^\[data-copy-target="(.+)"\]$/.exec(selector);
    if (!match) return realQS(selector);
    const walk = (node) => {
      for (const kid of node.children) {
        if (kid.getAttribute && kid.getAttribute("data-copy-target") === match[1]) {
          return kid;
        }
        const found = walk(kid);
        if (found) return found;
      }
      return null;
    };
    return walk(doc.body);
  };
  const chips = () => holder.children.filter((c) => c.hasAttribute("data-copy-target"));

  // "No speech detected" is honest feedback, not text: no chip.
  reply = { text: "" };
  doc.dispatch("click", { target: btn });
  await settle();
  assert.equal(target.textContent, "No speech detected");
  assert.equal(chips().length, 0, "empty result plants no copy chip");

  // Real text plants exactly one chip, once per DOM lifetime.
  reply = { text: "  hi from voicemail  " };
  doc.dispatch("click", { target: btn });
  await settle();
  assert.equal(target.textContent, "hi from voicemail");
  assert.equal(chips().length, 1, "a chip follows the text");
  assert.equal(chips()[0].textContent, "Copy");

  // Clicking the chip copies the target's text.
  const chip = chips()[0];
  chip.selector = "[data-copy-target]";
  doc.dispatch("click", { target: chip });
  await settle();
  assert.deepEqual(copied, ["hi from voicemail"]);
  assert.match(toasts().children.at(-1).textContent, /copied to clipboard/i);

  doc.querySelector = realQS;
  delete globalThis.navigator.clipboard;
});

// M13: the agent-mode pill. The island forwards the session identity's
// agent fields on wp:session-opened; the shell renders the pill beside
// the header badges — hidden without a mode, cycle-on-click, reset chip
// only while a runtime pin exists.
const pillHeader = () => {
  const actions = doc.createElement();
  doc.body.append(actions);
  const realQS = doc.querySelector;
  doc.querySelector = (selector) =>
    selector === ".wp-header-actions" ? actions : realQS(selector);
  return { actions, restore: () => (doc.querySelector = realQS) };
};

test("the agent pill stays hidden when the seam is off or the probe saw nothing", () => {
  const { actions, restore } = pillHeader();
  try {
    doc.dispatch("wp:session-opened", { detail: { did: "1001" } });
    assert.equal(
      actions.children.some((el) => el.id === "agent-mode-pill"),
      false,
      "no agentMode field: no pill",
    );
  } finally {
    restore();
  }
});

test("the agent pill shows the mode, cycles on click, and resets a pin", async () => {
  const { actions, restore } = pillHeader();
  const posts = [];
  const realFetch = globalThis.fetch;
  globalThis.fetch = async (url, options = {}) => {
    if (url === "/messages/drafts/mode") {
      posts.push(options.body);
      return { ok: true, status: 200 };
    }
    return realFetch(url, options);
  };
  const live = doc.getElementById("wp-live");
  try {
    doc.dispatch("wp:session-opened", {
      detail: {
        agentMode: "drafts",
        agentModeSource: "config",
        agentDefaultMode: "drafts",
        agentModes: ["off", "drafts", "after-hours", "full"],
      },
    });
    const pill = actions.children.find((el) => el.id === "agent-mode-pill");
    assert.ok(pill, "idle mode shows the pill");
    assert.equal(pill.textContent, "AI drafts: drafts");
    assert.equal(pill.classList.contains("pinned"), false, "config mode is not pinned");
    assert.equal(
      actions.children.some((el) => el.id === "agent-mode-reset"),
      false,
      "no reset chip without a runtime pin",
    );

    // Click cycles to the NEXT mode in the agent's list. The body is
    // the URLSearchParams OBJECT, never its string: fetch then sets
    // application/x-www-form-urlencoded — the only shape the handler's
    // FormValue reads. The old spec pinned the STRING and thereby the
    // 2026-12-10 production defect (a text/plain body arrives as an
    // empty mode and the agent refuses it).
    pill.click();
    await settle();
    assert.equal(posts.length, 1);
    assert.ok(
      posts[0] instanceof URLSearchParams,
      "the pill must post the URLSearchParams object so the browser sends a form body",
    );
    assert.equal(String(posts[0]), "mode=after-hours");
    assert.match(pill.textContent, /AI drafts: after-hours · pinned/);
    assert.ok(pill.classList.contains("pinned"), "a non-default mode pins");
    assert.ok(
      actions.children.some((el) => el.id === "agent-mode-reset"),
      "a runtime pin grows the reset chip",
    );
    assert.match(live.textContent, /AI drafts set to after-hours/);

    // The reset chip returns to the default and disappears.
    actions.children.find((el) => el.id === "agent-mode-reset").click();
    await settle();
    assert.ok(posts[1] instanceof URLSearchParams, "reset posts a form body too");
    assert.equal(String(posts[1]), "mode=reset");
    assert.match(pill.textContent, /AI drafts: drafts$/);
    assert.equal(pill.classList.contains("pinned"), false);
    assert.equal(
      actions.children.some((el) => el.id === "agent-mode-reset"),
      false,
      "the reset chip goes with the pin",
    );
    assert.match(live.textContent, /AI drafts back to drafts/);
  } finally {
    globalThis.fetch = realFetch;
    restore();
  }
});

test("a failed mode change keeps the pill honest (state unchanged, toasted)", async () => {
  const { actions, restore } = pillHeader();
  const realFetch = globalThis.fetch;
  globalThis.fetch = async () => ({ ok: false, status: 503 });
  try {
    // The pill is page-lifetime state: clear the previous test's pill
    // (seam off) before this header claims a fresh one.
    doc.dispatch("wp:session-opened", { detail: {} });
    doc.dispatch("wp:session-opened", {
      detail: {
        agentMode: "drafts",
        agentModeSource: "config",
        agentDefaultMode: "drafts",
        agentModes: ["off", "drafts"],
      },
    });
    const pill = actions.children.find((el) => el.id === "agent-mode-pill");
    pill.click();
    await settle();
    assert.match(pill.textContent, /AI drafts: drafts$/, "the mode did not move");
    // A refusal without a server sentence still shows a VISIBLE toast
    // (the live region alone is screen-reader only — a sighted operator
    // saw nothing for the whole 2026-12-10 production episode).
    assert.match(
      toasts().children.at(-1).textContent,
      /Could not change the AI drafts mode/,
    );
  } finally {
    globalThis.fetch = realFetch;
    restore();
  }
});

test("a refused mode change shows the server's own reason", async () => {
  const { actions, restore } = pillHeader();
  const realFetch = globalThis.fetch;
  const reason =
    "Auto-reply mode: unknown mode 'yolo' — one of off, drafts, after-hours, full";
  globalThis.fetch = async () => ({
    ok: false,
    status: 400,
    headers: {
      get: (name) =>
        name === "HX-Trigger"
          ? JSON.stringify({ showMessage: { Message: reason, Kind: "error" } })
          : null,
    },
  });
  try {
    doc.dispatch("wp:session-opened", { detail: {} });
    doc.dispatch("wp:session-opened", {
      detail: {
        agentMode: "drafts",
        agentModeSource: "config",
        agentDefaultMode: "drafts",
        agentModes: ["off", "drafts"],
      },
    });
    actions.children.find((el) => el.id === "agent-mode-pill").click();
    await settle();
    assert.equal(
      toasts().children.at(-1).textContent,
      reason,
      "the panel-error contract's sentence is the toast, not a generic line",
    );
  } finally {
    globalThis.fetch = realFetch;
    restore();
  }
});

// M16: the post-call note handlers. [data-note-save] PUTs the row's
// textarea; [data-note-draft] inserts the summarize draft's text for a
// HUMAN edit — the AI never writes the note itself.
const noteRow = (callId, note) => {
  const row = doc.createElement();
  doc.body.append(row);
  // noteBodyFor/noteStatusFor route through document.querySelector; route
  // attribute lookups into this row's tree (the stub's default answers
  // null — it interprets only class/id selectors).
  const realQS = doc.querySelector;
  doc.querySelector = (selector) => {
    const match = /^\[data-note-(body|status)="(.+)"\]$/.exec(selector);
    if (!match) return realQS(selector);
    const attr = "data-note-" + match[1];
    const walk = (node) => {
      for (const kid of node.children) {
        if (kid.getAttribute && kid.getAttribute(attr) === match[2]) {
          return kid;
        }
        const found = walk(kid);
        if (found) return found;
      }
      return null;
    };
    return walk(doc.body);
  };
  const box = doc.createElement();
  box.id = "wp-note-body-" + callId;
  box.setAttribute("data-note-body", callId);
  box.value = note || "";
  box.parent = row;
  row.children.push(box);
  const status = doc.createElement();
  status.setAttribute("data-note-status", callId);
  status.parent = row;
  row.children.push(status);
  const save = doc.createElement();
  save.selector = "[data-note-save]";
  save.setAttribute("data-note-save", callId);
  save.parent = row;
  row.children.push(save);
  const draft = doc.createElement();
  draft.selector = "[data-note-draft]";
  draft.setAttribute("data-note-draft", callId);
  draft.parent = row;
  row.children.push(draft);
  return { row, box, status, save, draft };
};

test("data-note-save PUTs the textarea body and toasts the verdict", async () => {
  const { box, save } = noteRow("call-x1", "old text");
  const puts = [];
  const realFetch = globalThis.fetch;
  globalThis.fetch = async (url, options = {}) => {
    if (options.method === "PUT") {
      puts.push({ url, body: options.body });
      return { status: 204, text: async () => "" };
    }
    return realFetch(url, options);
  };
  try {
    box.value = "rueckruf am freitag";
    doc.dispatch("click", { target: save });
    await settle();
    assert.equal(save.disabled, false, "the row unsets its busy state");
    assert.equal(puts.length, 1);
    assert.match(puts[0].url, /\/api\/calls\/call-x1\/note$/);
    assert.deepEqual(JSON.parse(puts[0].body), { body: "rueckruf am freitag" });
    assert.match(toasts().children.at(-1).textContent, /Note saved/);
  } finally {
    globalThis.fetch = realFetch;
  }
});

test("data-note-draft inserts the draft text for a human edit; duplicate announces", async () => {
  const first = noteRow("call-x2", "");
  const second = noteRow("call-x3", "");
  const posts = [];
  const realFetch = globalThis.fetch;
  let answer = {
    status: 200,
    body: { id: "d-1", text: "Danke fuer das Gespraech!" },
  };
  globalThis.fetch = async (url, options = {}) => {
    if (options.method === "POST" && String(url).includes("/summary-draft")) {
      posts.push(String(url));
      return {
        status: answer.status,
        json: async () => answer.body,
        text: async () => "",
      };
    }
    return realFetch(url, options);
  };
  try {
    doc.dispatch("click", { target: first.draft });
    await settle();
    assert.equal(posts.length, 1);
    assert.equal(first.box.value, "Danke fuer das Gespraech!");
    assert.match(toasts().children.at(-1).textContent, /edit before saving/);

    answer = { status: 200, body: { duplicate: true } };
    doc.dispatch("click", { target: second.draft });
    await settle();
    assert.equal(second.box.value, "", "a duplicate inserts nothing");
    assert.match(toasts().children.at(-1).textContent, /Already drafted/);
  } finally {
    globalThis.fetch = realFetch;
  }
});

test("a failed note save relays the server's human phrasing", async () => {
  const { save } = noteRow("call-x4", "");
  const realFetch = globalThis.fetch;
  globalThis.fetch = async () => ({
    status: 409,
    text: async () => "the note list is full — delete another note first",
  });
  try {
    doc.dispatch("click", { target: save });
    await settle();
    assert.match(toasts().children.at(-1).textContent, /note list is full/);
    assert.equal(save.disabled, false, "the busy state always clears");
  } finally {
    globalThis.fetch = realFetch;
  }
});

// The 2026-11-18 autosave train: the History note box saves itself as
// the owner types (250ms trailing debounce), blur flushes immediately,
// pagehide carries the tail out with keepalive, and a failing server
// must NEVER retry-loop — the terminating invariant is "re-dispatch
// only when input is NEWER than the flight's body" (comparing against
// `saved`, which a failure never moves, was the infinite-PUT bug).
// The noteAutosave export is the tuning seam these specs shrink.
const withFastNotes = async (fn) => {
  const real = shellApi.noteAutosave.delayMs;
  shellApi.noteAutosave.delayMs = 5;
  try {
    await fn();
  } finally {
    shellApi.noteAutosave.delayMs = real;
  }
};
const notesSettle = () => new Promise((resolve) => setTimeout(resolve, 25));
const notePutsRecorder = () => {
  const puts = [];
  const realFetch = globalThis.fetch;
  const install = (answer) => {
    globalThis.fetch = async (url, options = {}) => {
      if (options.method === "PUT" && String(url).includes("/note")) {
        puts.push({ url: String(url), options });
        return answer();
      }
      return realFetch(url, options);
    };
    return puts;
  };
  return { install, restore: () => (globalThis.fetch = realFetch) };
};

test("typing a note autosaves after the debounce through the quiet status line", async () => {
  await withFastNotes(async () => {
    const { box, status } = noteRow("call-s1", "");
    const rec = notePutsRecorder();
    const puts = rec.install(() => ({ status: 204, text: async () => "" }));
    try {
      const toastsBefore = toasts().children.length;
      box.value = "rueckruf am freitag";
      doc.dispatch("input", { target: box });
      await notesSettle();
      assert.equal(puts.length, 1, "one debounced PUT");
      assert.match(puts[0].url, /\/api\/calls\/call-s1\/note$/);
      assert.deepEqual(JSON.parse(puts[0].options.body), { body: "rueckruf am freitag" });
      assert.equal(status.textContent, "Saved", "the quiet line carries the verdict");
      assert.equal(toasts().children.length, toastsBefore, "autosave success never toasts");

      box.value = "rueckruf am freitag, nachmittag";
      doc.dispatch("input", { target: box });
      await notesSettle();
      assert.equal(puts.length, 2, "the next pause saves again");
    } finally {
      rec.restore();
    }
  });
});

test("a note typing burst coalesces into ONE save carrying the final body", async () => {
  await withFastNotes(async () => {
    const { box } = noteRow("call-s2", "");
    const rec = notePutsRecorder();
    const puts = rec.install(() => ({ status: 204, text: async () => "" }));
    try {
      box.value = "a";
      doc.dispatch("input", { target: box });
      box.value = "ab";
      doc.dispatch("input", { target: box });
      box.value = "abc";
      doc.dispatch("input", { target: box });
      await notesSettle();
      assert.equal(puts.length, 1, "the debounce coalesces the burst");
      assert.deepEqual(JSON.parse(puts[0].options.body), { body: "abc" });
    } finally {
      rec.restore();
    }
  });
});

test("blur (change) flushes the note immediately instead of waiting out the debounce", async () => {
  const { box } = noteRow("call-s3", "");
  const rec = notePutsRecorder();
  const puts = rec.install(() => ({ status: 204, text: async () => "" }));
  try {
    // delayMs stays at the real 250: the change flush must not need it.
    box.value = "typed then tabbed away";
    doc.dispatch("input", { target: box });
    doc.dispatch("change", { target: box });
    await settle();
    const mine = puts.filter((p) => p.url.includes("/call-s3/"));
    assert.equal(mine.length, 1, "the flush flew without the debounce");
  } finally {
    rec.restore();
  }
});

test("a failing note autosave marks the line, toasts once, and never retry-loops", async () => {
  await withFastNotes(async () => {
    const { box, status } = noteRow("call-s4", "");
    const rec = notePutsRecorder();
    const puts = rec.install(() => ({ status: 503, text: async () => "upstream gone" }));
    try {
      box.value = "loop guard";
      doc.dispatch("input", { target: box });
      // Three debounce windows of silence. The pre-fix completion hook
      // compared the live value against `saved` — which a failure never
      // moves — and re-dispatched the PUT immediately, forever. The
      // carried-body comparison must leave the failed flight as the
      // ONLY PUT until newer input arrives.
      await new Promise((resolve) => setTimeout(resolve, 75));
      const mine = () => puts.filter((p) => p.url.includes("/call-s4/"));
      assert.equal(mine().length, 1, "no retry without newer input");
      assert.equal(status.textContent, "Not saved", "the line tells the truth");
      const announced = toasts().children.length;
      assert.ok(announced >= 1, "the first failure announces");

      box.value = "loop guard, typed again";
      doc.dispatch("input", { target: box });
      await notesSettle();
      assert.equal(mine().length, 2, "newer input retries");
      assert.equal(
        toasts().children.length,
        announced,
        "the same failure episode does not re-announce",
      );
    } finally {
      rec.restore();
    }
  });
});

test("pagehide flushes the pending note tail with keepalive", async () => {
  const { box } = noteRow("call-s5", "");
  const rec = notePutsRecorder();
  const puts = rec.install(() => ({ status: 204, text: async () => "" }));
  try {
    box.value = "typed right before leaving";
    doc.dispatch("input", { target: box });
    // No wait: the flush is the point.
    doc.dispatch("pagehide");
    await settle();
    const mine = puts.filter((p) => p.url.includes("/call-s5/"));
    assert.equal(mine.length, 1, "the tail flew without the debounce");
    assert.equal(mine[0].options.keepalive, true, "the PUT outlives the page");
  } finally {
    rec.restore();
  }
});

test("the explicit note save toasts without a second PUT once autosave settled", async () => {
  await withFastNotes(async () => {
    const { box, save } = noteRow("call-s6", "");
    const rec = notePutsRecorder();
    const puts = rec.install(() => ({ status: 204, text: async () => "" }));
    try {
      box.value = "all typed, all saved";
      doc.dispatch("input", { target: box });
      await notesSettle();
      assert.equal(puts.length, 1);

      doc.dispatch("click", { target: save });
      await settle();
      assert.equal(puts.length, 1, "no second PUT for a settled body");
      assert.match(toasts().children.at(-1).textContent, /Note saved/);
    } finally {
      rec.restore();
    }
  });
});

test("input landing during an explicit note save is carried when the flight completes", async () => {
  await withFastNotes(async () => {
    const { box, save } = noteRow("call-s7", "");
    const puts = [];
    const realFetch = globalThis.fetch;
    let release;
    globalThis.fetch = async (url, options = {}) => {
      if (options.method === "PUT" && String(url).includes("/note")) {
        puts.push({ url: String(url), options });
        await new Promise((resolve) => (release = resolve));
        return { status: 204, text: async () => "" };
      }
      return realFetch(url, options);
    };
    try {
      box.value = "first body";
      doc.dispatch("click", { target: save });
      await settle();
      box.value = "first body, plus a late word";
      doc.dispatch("input", { target: box });
      // The debounce fires mid-flight and is dropped by the inflight
      // guard: without the completion-hook carry this tail would sit
      // unsaved until the next keystroke. (A debounce still PENDING at
      // completion correctly suppresses the hook — the timer carries
      // that tail — so this spec waits the debounce out first.)
      await new Promise((resolve) => setTimeout(resolve, 25));
      release();
      await settle();
      const mine = puts.filter((p) => p.url.includes("/call-s7/"));
      assert.equal(mine.length, 2, "the completion hook carries the newer body");
      assert.deepEqual(JSON.parse(mine[1].options.body), {
        body: "first body, plus a late word",
      });
      if (release) release();
    } finally {
      globalThis.fetch = realFetch;
    }
  });
});
// The collapsible phone panel (P2). The class lives on <html> because
// theme-preload.js applies the stored state before first paint; shell.js
// re-asserts it on load so the button's aria-expanded describes what is
// actually on screen, and flips the persisted preference on click.
test("the island toggle flips the root class, the stored preference and aria-expanded", () => {
  const html = doc.documentElement;
  const toggle = doc.getElementById("wp-island-toggle");
  assert.equal(toggle.getAttribute("aria-expanded"), "true", "expanded on load");

  toggle.click();
  assert.equal(html.classList.contains("wp-island-collapsed"), true);
  assert.equal(localStorage.getItem("wp-island-collapsed"), "1");
  assert.equal(toggle.getAttribute("aria-expanded"), "false");

  toggle.click();
  assert.equal(html.classList.contains("wp-island-collapsed"), false);
  assert.equal(localStorage.getItem("wp-island-collapsed"), "0");
  assert.equal(toggle.getAttribute("aria-expanded"), "true");
});

// The rail's Phone entry (desktop sidebar): opens the island column and
// focuses the dial field; the live call count rides it as a badge.
test("the rail's Phone entry expands a collapsed island and focuses the dial field", () => {
  const html = doc.documentElement;
  const toggle = doc.getElementById("wp-island-toggle");
  html.classList.add("wp-island-collapsed");
  try {
    shellApi.openPhoneFromRail();
    assert.equal(html.classList.contains("wp-island-collapsed"), false, "the island returns");
    assert.equal(localStorage.getItem("wp-island-collapsed"), "0", "the preference follows");
    assert.equal(toggle.getAttribute("aria-expanded"), "true");
    assert.equal(doc.getElementById("dest").focused, true, "the caret lands in the dial field");
  } finally {
    html.classList.remove("wp-island-collapsed");
    localStorage.removeItem("wp-island-collapsed");
  }
});

test("the rail's Phone entry carries the live call count", () => {
  const { restore } = pillHeader();
  try {
    const calls = doc.getElementById("calls");
    calls.replaceChildren();
    doc.dispatch("wp:calls-changed", {});
    const card = () => {
      const node = doc.createElement("div");
      node.className = "call-card";
      node.selector = ".call-card";
      return node;
    };
    calls.append(card(), card());
    doc.dispatch("wp:calls-changed", {});
    const badge = doc.getElementById("wp-nav-phone-calls");
    assert.equal(badge.textContent, "2");
    assert.equal(badge.hidden, false);
    assert.equal(badge.getAttribute("aria-label"), "2 live calls");
    calls.replaceChildren();
    doc.dispatch("wp:calls-changed", {});
    assert.equal(badge.hidden, true, "the badge clears with the last call");
  } finally {
    restore();
  }
});

// Train 3 (mobile dialer): the Phone tab is a JS-created VIEW toggle in
// the strip — it focuses the island (root class) and clears on a real
// tab click. The spec passes the strip to the install seam because the
// stub's document.querySelector walks registry-root subtrees only (the
// strip itself can never match); the fakes carry `selector` set to the
// full delegated selector (the stub's exact-hit convention) so the
// document-level cleanup listener finds the server tab.
test("the Phone tab toggles the dialer focus and a real tab click leaves it", () => {
  const nav = doc.getElementById("wp-nav");
  nav.className = "wp-nav";
  const serverTab = doc.createElement("");
  serverTab.className = "wp-nav-link";
  serverTab.selector = ".wp-nav-link[data-tab]";
  serverTab.dataset = { tab: "messages" };
  nav.append(serverTab);

  const phone = shellApi.installPhoneTab(nav);
  assert.ok(phone, "the tab installs into the strip");
  assert.match(phone.className, /wp-nav-phone/);
  assert.equal(phone.getAttribute("aria-pressed"), "false");

  phone.listeners.click[0]();
  assert.equal(
    doc.documentElement.classList.contains("wp-phone-focus"),
    true,
    "tapping Phone focuses the dialer",
  );
  assert.equal(phone.getAttribute("aria-pressed"), "true");
  assert.equal(
    serverTab.classList.contains("wp-active"),
    false,
    "the server tab yields the active pill",
  );

  phone.listeners.click[0]();
  assert.equal(
    doc.documentElement.classList.contains("wp-phone-focus"),
    false,
    "tapping Phone again returns to the content",
  );
  assert.equal(phone.getAttribute("aria-pressed"), "false");

  phone.listeners.click[0]();
  doc.dispatch("click", { target: serverTab });
  assert.equal(
    doc.documentElement.classList.contains("wp-phone-focus"),
    false,
    "a real tab tap leaves the dialer focus",
  );
});

test("installPhoneTab is idempotent and restores the focus state on recreate", () => {
  const nav = doc.getElementById("wp-nav");
  const before = nav.querySelectorAll(".wp-nav-phone").length;
  shellApi.setPhonePressed(true);
  shellApi.installPhoneTab(nav);
  assert.equal(nav.querySelectorAll(".wp-nav-phone").length, before, "no duplicate tab");
  const recreated = shellApi.installPhoneTab(nav);
  assert.equal(recreated, undefined, "an existing tab blocks the install");
  shellApi.setPhonePressed(false);
});

test("the pill carries per-mode semantics in its tooltip and aria-label", () => {
  const { actions, restore } = pillHeader();
  try {
    doc.dispatch("wp:session-opened", { detail: {} });
    doc.dispatch("wp:session-opened", {
      detail: {
        agentMode: "drafts",
        agentModeSource: "config",
        agentDefaultMode: "drafts",
        agentModes: ["off", "drafts"],
      },
    });
    const pill = actions.children.find((el) => el.id === "agent-mode-pill");
    assert.match(
      String(pill.title),
      /suggestions are drafted, nothing sends itself/,
      "the tooltip decodes the mode's jargon",
    );
    assert.match(String(pill.title), /press D to cycle/);
    assert.match(
      String(pill.getAttribute("aria-label")),
      /AI drafts mode: drafts — suggestions are drafted/,
      "the aria-label names the mode and what it means",
    );
    assert.match(String(pill.getAttribute("aria-label")), /Activate to cycle/);

    // An unknown future mode still renders a sane label (never undefined).
    doc.dispatch("wp:session-opened", {
      detail: {
        agentMode: "wild-future-mode",
        agentModeSource: "config",
        agentDefaultMode: "drafts",
        agentModes: ["wild-future-mode"],
      },
    });
    assert.match(
      String(actions.children.find((el) => el.id === "agent-mode-pill").title),
      /draft autonomy mode/,
    );
  } finally {
    restore();
  }
});

test("wp:drafts-changed refreshes the pill from the live identity", async () => {
  const { actions, restore } = pillHeader();
  const realFetch = globalThis.fetch;
  const gets = [];
  globalThis.fetch = async (url, options = {}) => {
    if (url === "/api/session") {
      gets.push(options.method || "GET");
      return {
        ok: true,
        status: 200,
        json: async () => ({
          agent_mode: "full",
          agent_mode_source: "runtime",
          agent_default_mode: "drafts",
          agent_modes: ["off", "drafts", "after-hours", "full"],
        }),
      };
    }
    return { ok: false, status: 404 };
  };
  try {
    doc.dispatch("wp:session-opened", { detail: {} });
    doc.dispatch("wp:session-opened", {
      detail: {
        agentMode: "drafts",
        agentModeSource: "config",
        agentDefaultMode: "drafts",
        agentModes: ["off", "drafts", "after-hours", "full"],
      },
    });
    await settle();
    assert.match(
      actions.children.find((el) => el.id === "agent-mode-pill").textContent,
      /AI drafts: drafts/,
      "boot state before the nudge",
    );

    // Another tab pinned "full": the nudge re-reads the identity and the
    // pill follows (pin + reset chip included).
    doc.dispatch("wp:drafts-changed", {});
    await settle();
    const pill = actions.children.find((el) => el.id === "agent-mode-pill");
    assert.match(pill.textContent, /AI drafts: full · pinned/);
    assert.ok(
      gets.every((m) => m === "GET"),
      "the refresh is read-only",
    );

    // A failed refresh keeps the current pill (stale beats gone).
    globalThis.fetch = async () => ({ ok: false, status: 503 });
    doc.dispatch("wp:drafts-changed", {});
    await settle();
    assert.match(
      actions.children.find((el) => el.id === "agent-mode-pill").textContent,
      /AI drafts: full · pinned/,
      "a failed refresh must not blank the pill",
    );
  } finally {
    globalThis.fetch = realFetch;
    restore();
  }
});

test("D cycles the AI drafts mode; typing in a field is inert", async () => {
  const { actions, restore } = pillHeader();
  const posts = [];
  const realFetch = globalThis.fetch;
  globalThis.fetch = async (url, options = {}) => {
    if (url === "/messages/drafts/mode") {
      posts.push(options.body);
      return { ok: true, status: 200 };
    }
    return { ok: false, status: 404 };
  };
  try {
    doc.dispatch("wp:session-opened", { detail: {} });
    doc.dispatch("wp:session-opened", {
      detail: {
        agentMode: "drafts",
        agentModeSource: "config",
        agentDefaultMode: "drafts",
        agentModes: ["off", "drafts", "after-hours"],
      },
    });

    doc.dispatch("keydown", { key: "d", preventDefault() {} });
    await settle();
    assert.deepEqual(posts.map(String), ["mode=after-hours"], "lowercase d cycles");
    assert.ok(
      posts.every((body) => body instanceof URLSearchParams),
      "the shortcut posts the same form body as the click (never a text/plain string)",
    );

    doc.dispatch("keydown", { key: "D", preventDefault() {} });
    await settle();
    assert.deepEqual(posts.map(String), ["mode=after-hours", "mode=off"], "shifted D cycles too");

    // Typing guard: a keydown from inside a composer does nothing.
    const typingEl = { closest: () => ({}) };
    doc.dispatch("keydown", {
      key: "d",
      target: typingEl,
      preventDefault() {},
    });
    await settle();
    assert.equal(posts.length, 2, "typing target swallows the shortcut");

    // No pill, no cycle: the shortcut is inert without the seam.
    doc.dispatch("wp:session-opened", { detail: {} });
    doc.dispatch("keydown", { key: "d", preventDefault() {} });
    await settle();
    assert.equal(posts.length, 2, "no pill: no ask");
  } finally {
    globalThis.fetch = realFetch;
    restore();
  }
});
