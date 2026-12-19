import { readFileSync } from "node:fs";
import { runInThisContext } from "node:vm";
import test from "node:test";
import assert from "node:assert/strict";

// theme-preload.js is a plain IIFE (no imports/exports): running its
// source through runInThisContext evaluates it against these globals,
// exactly like a browser script tag — and unlike import(), it can be
// re-run per case without module-cache games.
const source = readFileSync(new URL("../theme-preload.js", import.meta.url), "utf8");
const preloadWith = (storage) => {
  const applied = [];
  const classes = new Set();
  globalThis.localStorage = storage;
  globalThis.document = {
    documentElement: {
      setAttribute: (name, value) => applied.push([name, value]),
      classList: {
        add: (name) => classes.add(name),
        contains: (name) => classes.has(name),
      },
    },
  };
  runInThisContext(source);
  return { applied, classes: [...classes] };
};

const localStorageReturning = (value) => ({ getItem: () => value });
// The icon rail is the DEFAULT (2026-12-19): only a stored expand ("0")
// keeps the labelled rail, so every storage that answers anything else
// lands this class.
const ICON_RAIL = "wp-rail-collapsed";
const localStorageThrowing = () => ({
  getItem() {
    throw new Error("storage denied");
  },
});

test("forced themes apply before paint; anything else leaves the OS theme", () => {
  assert.deepEqual(preloadWith(localStorageReturning("light")).applied, [["data-theme", "light"]]);
  assert.deepEqual(preloadWith(localStorageReturning("dark")).applied, [["data-theme", "dark"]]);
});

test("auto, absent and denied storage never set data-theme", () => {
  assert.deepEqual(preloadWith(localStorageReturning("auto")).applied, []);
  assert.deepEqual(preloadWith(localStorageReturning(null)).applied, []);
  assert.deepEqual(preloadWith(localStorageThrowing()).applied, []);
});

test("a dismissed welcome collapses before first paint", () => {
  assert.deepEqual(
    preloadWith({ getItem: (key) => (key === "wp-welcome-dismissed" ? "1" : null) }).classes,
    ["wp-welcome-dismissed", ICON_RAIL],
  );
});

test("an undismissed or garbage welcome flag never sets the class", () => {
  assert.deepEqual(
    preloadWith({ getItem: (key) => (key === "wp-welcome-dismissed" ? "0" : null) }).classes,
    [ICON_RAIL],
  );
  assert.deepEqual(preloadWith(localStorageReturning(null)).classes, [ICON_RAIL]);
  assert.deepEqual(preloadWith(localStorageThrowing()).classes, [ICON_RAIL]);
});

// The collapsible island (P2): the grid column count changes with this
// class, so it must land before first paint or the wide grid flashes.
test("a collapsed island collapses before first paint", () => {
  assert.deepEqual(
    preloadWith({ getItem: (key) => (key === "wp-island-collapsed" ? "1" : null) }).classes,
    ["wp-island-collapsed", ICON_RAIL],
  );
});

test("an expanded or garbage island flag never sets the class", () => {
  assert.deepEqual(
    preloadWith({ getItem: (key) => (key === "wp-island-collapsed" ? "0" : null) }).classes,
    [ICON_RAIL],
  );
  assert.deepEqual(preloadWith(localStorageReturning(null)).classes, [ICON_RAIL]);
  assert.deepEqual(preloadWith(localStorageThrowing()).classes, [ICON_RAIL]);
});

// The icon rail is the default shape (the Google-Voice rail): only the
// owner's stored "I widened it" keeps the labelled rail before first paint.
test("the icon rail lands before first paint unless the owner widened it", () => {
  assert.deepEqual(preloadWith({ getItem: (key) => (key === ICON_RAIL ? "1" : null) }).classes, [
    ICON_RAIL,
  ]);
  assert.deepEqual(
    preloadWith({ getItem: (key) => (key === ICON_RAIL ? "garbage" : null) }).classes,
    [ICON_RAIL],
  );
  assert.deepEqual(preloadWith({ getItem: (key) => (key === ICON_RAIL ? "0" : null) }).classes, []);
});

test("theme, welcome and island preferences survive together", () => {
  const flags = {
    "wp-theme": "dark",
    "wp-welcome-dismissed": "1",
    "wp-island-collapsed": "1",
  };
  const result = preloadWith({ getItem: (key) => flags[key] ?? null });
  assert.deepEqual(result.applied, [["data-theme", "dark"]]);
  assert.deepEqual(result.classes, ["wp-welcome-dismissed", "wp-island-collapsed", ICON_RAIL]);
});
