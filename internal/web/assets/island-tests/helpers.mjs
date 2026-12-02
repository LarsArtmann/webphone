// Browser-global stubs so the island modules import under node:test.
// ui.js resolves every DOM-contract id at import time; i18n.js reads
// localStorage + navigator.language at import time. Keep the stubs as
// small as the tests demand — they are not a DOM implementation.
//
// DELIBERATE ASYMMETRY, do not "fix" it: the stubs are plain objects, and
// some answer matches()/closest() while others do not. The shell's
// `hasMethod(el, name)` guard exists because of exactly that — a real
// HTMLElement always answers both, so `if (el.closest)` reads as dead code
// to the type checker while remaining load-bearing here. If a stub gains
// every method, the guard's tests stop proving anything.
// makeCallCard mirrors the card calls.js addCallCard builds (2026-12-02
// vocabulary): head, state line, the five wp-call-key controls (each a
// face + label pair, the hook classes the specs and the ended-card morph
// read), the sheet slot, the volume foot and the transcript node. Specs
// plant it as an entry's `dom`; bare object literals crash the key
// wiring (relabelKey/setPressed need setAttribute/classList).
export function makeCallCard(doc) {
  const el = (tag, cls, parent) => {
    const node = doc.createElement(tag);
    node.className = cls;
    if (parent) parent.append(node);
    return node;
  };
  const card = el("div", "call-card");
  const head = el("div", "wp-call-head", card);
  el("span", "wp-call-name wp-call-target", el("div", "wp-call-ident", head));
  el("div", "wp-call-state", card).append(el("span", "call-state-text"));
  const controls = el("div", "wp-call-controls", card);
  for (const cls of [
    "mute-btn",
    "keypad-btn",
    "transfer-btn",
    "hold-btn",
    "hangup-btn wp-call-end",
  ]) {
    const key = el("button", `wp-call-key ${cls}`, controls);
    key.setAttribute("aria-pressed", "false");
    el("span", "wp-call-key-face", key);
    el("span", "wp-call-key-label", key);
  }
  el("div", "wp-call-sheet", card);
  el("div", "wp-call-foot", card).append(el("input", "volume-slider"));
  el("div", "call-transcript", card);
  return card;
}

export function installBrowserGlobals() {
  const registry = new Map();
  const docListeners = new Map();
  // matchesSelector is the stub's selector interpreter: an exact
  // .selector convention hit, or a className match against a class
  // selector (".wp-chip" matches className "wp-chip", including one
  // class of a space-separated list).
  const matchesSelector = (node, selector) =>
    node.selector === selector ||
    node.className === selector ||
    (selector.startsWith(".") && node.className.split(" ").includes(selector.slice(1))) ||
    (selector.startsWith("#") && node.id === selector.slice(1));
  const makeEl = (id) => {
    const el = {
      id,
      textContent: "",
      className: "",
      hidden: true,
      placeholder: "",
      title: "",
      lang: "",
      value: "",
      type: "",
      children: [],
      listeners: {},
      parent: null,
      get parentElement() {
        return this.parent;
      },
      // selector is the stub's stand-in for a CSS selector match: closest
      // and querySelector compare it (or an exact className) instead of
      // interpreting selectors. Tests set .selector on the fakes they
      // route through delegated listeners.
      selector: null,
      closest(selector) {
        let node = this;
        while (node) {
          if (matchesSelector(node, selector)) return node;
          node = node.parent;
        }
        return null;
      },
      querySelector(selector) {
        const walk = (node) => {
          for (const kid of node.children) {
            if (matchesSelector(kid, selector)) return kid;
            const found = walk(kid);
            if (found) return found;
          }
          return null;
        };
        return walk(this);
      },
      querySelectorAll(selector) {
        const found = [];
        const walk = (node) => {
          for (const kid of node.children) {
            if (matchesSelector(kid, selector)) found.push(kid);
            walk(kid);
          }
        };
        walk(this);
        return found;
      },
      get firstChild() {
        return this.children[0] ?? null;
      },
      append(...kids) {
        for (const kid of kids) {
          // Text nodes (shell.js attachment chips) have no element tree
          // under this stub: their text merges into the parent, which is
          // what textContent assertions observe.
          if (kid && kid.textNode) {
            this.textContent = String(this.textContent) + kid.textContent;
            continue;
          }
          kid.parent = this;
          this.children.push(kid);
        }
      },
      prepend(child) {
        child.parent = this;
        this.children.unshift(child);
      },
      replaceChildren(...kids) {
        for (const kid of kids) kid.parent = this;
        this.children = [...kids];
      },
      remove() {
        if (this.parent) {
          this.parent.children = this.parent.children.filter((c) => c !== this);
          this.parent = null;
        }
      },
      // insertAdjacentElement covers the "afterend" position (the copy
      // chip plants itself next to a filled transcript node); other
      // positions throw like the real DOM would.
      insertAdjacentElement(position, node) {
        if (position !== "afterend" || !this.parent) {
          throw new Error(`unsupported insertAdjacentElement(${position})`);
        }
        node.parent = this.parent;
        const at = this.parent.children.indexOf(this);
        this.parent.children.splice(at + 1, 0, node);
        return node;
      },
      addEventListener(type, fn) {
        (this.listeners[type] ??= []).push(fn);
      },
      focus() {
        this.focused = true;
      },
      // contains backs the island's focus-on-replace helper: it needs the
      // real "is the focused node inside the departing subtree" walk.
      contains(node) {
        if (!node) return false;
        const walk = (el) => {
          for (const kid of el.children) {
            if (kid === node || walk(kid)) return true;
          }
          return false;
        };
        return node === this || walk(this);
      },
      // Native <dialog> surface (the lightbox + the palette overlay):
      // showModal/close are observable as BOTH flags — `opened` is the
      // lightbox tests' legacy name, `open` is the real DOM property.
      showModal() {
        this.opened = true;
        this.open = true;
      },
      close() {
        this.opened = false;
        this.open = false;
      },
      style: {},
      dataset: {},
      attrs: {},
      setAttribute(k, v) {
        this.attrs[k] = String(v);
      },
      removeAttribute(k) {
        delete this.attrs[k];
      },
      getAttribute(k) {
        return k in this.attrs ? this.attrs[k] : null;
      },
      hasAttribute(k) {
        return k in this.attrs;
      },
      // Synthetic click (shell.js download anchors): fires the click
      // listeners like the browser would; no-op without any.
      click() {
        (this.listeners.click ?? []).forEach((fn) => fn({}));
      },
      removeChild(kid) {
        const i = this.children.indexOf(kid);
        if (i >= 0) this.children.splice(i, 1);
        return kid;
      },
      appendChild(kid) {
        this.append(kid);
        return kid;
      },
      insertBefore(kid, ref) {
        const i = ref ? this.children.indexOf(ref) : -1;
        if (i >= 0) this.children.splice(i, 0, kid);
        else this.append(kid);
        return kid;
      },
    };
    // classList with real-DOM semantics: add/remove/toggle mutate the
    // element's className string (reads always derive from it), so code
    // like `option.classList.toggle("active", …)` is observable via
    // className assertions.
    const setClasses = (mutate) => {
      const classes = new Set(String(el.className).split(" ").filter(Boolean));
      mutate(classes);
      el.className = [...classes].join(" ");
    };
    el.classList = {
      add: (...names) => setClasses((set) => names.forEach((n) => set.add(n))),
      remove: (...names) => setClasses((set) => names.forEach((n) => set.delete(n))),
      toggle: (name, force) => {
        let want;
        setClasses((set) => {
          want = force === undefined ? !set.has(name) : Boolean(force);
          if (want) set.add(name);
          else set.delete(name);
        });
        return want;
      },
      contains: (name) => String(el.className).split(" ").includes(name),
    };
    return el;
  };
  globalThis.document = {
    getElementById: (id) => {
      if (!registry.has(id)) registry.set(id, makeEl(id));
      return registry.get(id);
    },
    createElement: () => makeEl(""),
    // Minimal text node: only append() consumes it (merging the text into
    // the target element's textContent).
    createTextNode: (text) => ({ textNode: true, textContent: String(text) }),
    querySelectorAll(selector) {
      const found = [];
      for (const root of registry.values()) {
        const sub = root.querySelectorAll(selector);
        for (const node of sub) found.push(node);
      }
      return found;
    },
    // Scans the registered roots' SUBTREES (makeEl.querySelector answers
    // exact-selector hits), so tests that plant nodes under registry
    // elements can exercise document-level lookups like the drafts
    // panel's open-edit guard. Registry-root semantics (cost a debug
    // session once, §f-20): a root NEVER matches itself — only its
    // descendants do; `html` and `body` are ordinary roots here, so a
    // selector aimed at the body element itself answers null, and a node
    // planted directly on a root still counts as "under" it only when the
    // root's own subtree walk reaches it.
    querySelector(selector) {
      for (const root of registry.values()) {
        const found = root.querySelector(selector);
        if (found) return found;
      }
      return null;
    },
    // Tests assign this to simulate where keyboard focus sits; the island's
    // focus-on-replace helper reads it.
    activeElement: null,
    documentElement: makeEl("html"),
    body: makeEl("body"),
    addEventListener(type, fn) {
      if (!docListeners.has(type)) docListeners.set(type, []);
      docListeners.get(type).push(fn);
    },
    removeEventListener(type, fn) {
      const list = docListeners.get(type);
      if (!list) return;
      const i = list.indexOf(fn);
      if (i >= 0) list.splice(i, 1);
    },
    // dispatch hands a plain event object to every listener registered
    // for the type; tests pass target/detail through props.
    dispatch(type, props = {}) {
      const event = { target: null, detail: {}, preventDefault() {}, ...props };
      for (const fn of docListeners.get(type) ?? []) fn(event);
      return event;
    },
    // dispatchEvent is the REAL DOM API the island code calls (session.js
    // dispatches CustomEvents); it forwards the event object itself.
    dispatchEvent(event) {
      for (const fn of docListeners.get(event.type) ?? []) fn(event);
      return event;
    },
    cookieSet: "",
    set cookie(v) {
      this.cookieSet = v;
    },
    get cookie() {
      return this.cookieSet;
    },
  };
  globalThis.window = {
    // gesture-level listeners (transcribe.js arms one-shot pointerdown/
    // keydown retries, audio.js the shared-context gesture unlock) ride
    // here, mirroring the document pattern below.
    listeners: {},
    addEventListener(type, fn) {
      (this.listeners[type] ??= []).push(fn);
    },
    removeEventListener(type, fn) {
      const list = this.listeners[type];
      if (!list) return;
      const i = list.indexOf(fn);
      if (i >= 0) list.splice(i, 1);
    },
    // The gesture tests fire the armed listeners directly: a plain
    // event object (the unlock reads no event fields). Snapshot like
    // the real DOM — a listener that removes itself during dispatch
    // must not skip its neighbors.
    dispatchWindow(type, event = {}) {
      for (const fn of [...(this.listeners[type] ?? [])]) fn(event);
    },
  };
  // Older node lacks CustomEvent; the island dispatches wp:* events with it.
  globalThis.CustomEvent =
    globalThis.CustomEvent ||
    class CustomEvent {
      constructor(type, opts) {
        this.type = type;
        this.detail = opts?.detail;
      }
    };
  globalThis.location = {
    hostname: "pbx.example.org",
    host: "pbx.example.org",
    pathname: "/",
    reload() {
      throw new Error("location.reload is banned in tests; assert the toast instead");
    },
  };
  // The shell reads window.location/history like a browser provides them.
  globalThis.window.location = globalThis.location;
  // node >= 21 ships a getter-only global navigator — defineProperty, not
  // assignment.
  Object.defineProperty(globalThis, "navigator", {
    value: { language: "en-US" },
    configurable: true,
  });
  globalThis.localStorage = {
    store: new Map(),
    getItem(k) {
      return this.store.has(k) ? this.store.get(k) : null;
    },
    setItem(k, v) {
      this.store.set(k, String(v));
    },
    removeItem(k) {
      this.store.delete(k);
    },
  };
  // Attachment-chip removal rebuilds FileLists through DataTransfer;
  // node ships none, so here is the minimum surface shell.js touches.
  globalThis.DataTransfer =
    globalThis.DataTransfer ||
    class DataTransfer {
      constructor() {
        this.files = [];
        this.items = { add: (file) => this.files.push(file) };
      }
    };
  return globalThis.document;
}
