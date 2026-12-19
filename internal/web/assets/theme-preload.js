// Pre-paint shell state: applies the stored theme, the collapsed phone
// island and the rail's shape to <html> BEFORE first paint, so a forced
// layout never flashes the default one. Same-origin file — the strict CSP allows no inline scripts at
// all. shell.js §4 owns the theme toggle cycle and re-applies after load;
// "auto" needs nothing here (the stylesheets' prefers-color-scheme blocks
// apply while no data-theme attribute is set).
(function () {
  // Storage may be denied (private mode): every read then answers null,
  // which is the same as "nothing stored" — the OS theme, and the DEFAULT
  // rail. The default must still land before first paint in that mode, so
  // a denial never skips the rest.
  var read = function (/** @type {string} */ key) {
    try {
      return localStorage.getItem(key);
    } catch {
      return null;
    }
  };
  var theme = read("wp-theme");
  var welcomeDismissed = read("wp-welcome-dismissed") === "1";
  var islandCollapsed = read("wp-island-collapsed") === "1";
  // The icon rail is the default: only an explicit "0" (the owner widened
  // the rail and that was stored) keeps the labelled one.
  var railCollapsed = read("wp-rail-collapsed") !== "0";
  if (theme === "light" || theme === "dark") {
    document.documentElement.setAttribute("data-theme", theme);
  }
  // M18: a dismissed welcome intro collapses before first paint. The
  // class lives on the root ("wp-welcome-dismissed" in app.css) so
  // this head script can set it before the panel's DOM exists.
  if (welcomeDismissed) {
    document.documentElement.classList.add("wp-welcome-dismissed");
  }
  // The collapsible island (P2): same reasoning one layout level up —
  // collapsing changes the grid's column count, so a late class would
  // flash the wide grid and then snap. shell.js §4b owns the toggle and
  // keeps this class in step; the class always lives on <html>.
  if (islandCollapsed) {
    document.documentElement.classList.add("wp-island-collapsed");
  }
  // The sidebar rail (same contract one layout level out: the rail's
  // width is a grid column, so its state must land before first paint or
  // the other rail flashes and snaps). "wp-rail-collapsed" is the icon
  // rail: glyph over caption, the default shape.
  if (railCollapsed) {
    document.documentElement.classList.add("wp-rail-collapsed");
  }
})();
