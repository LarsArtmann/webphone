# Status — full CSS review landed (island selectors scoped, dead rules gone); visual proof missing; push stalled

> ARCHIVED 2026-12-03 (docs-health v10 sweep): pre-drain verified (check-rows --strict + bare-rows green), drained for cadence

**Snapshot:** 2026-12-01 07:01 CET · claims verified as of 07:01 · **webphone local = `5d130c3c`, remote = `91ba5c7d`** (the session's three commits are UNPUSHED; oldest unpushed `b14bed29` at 05:31, 90 min past the 60-min manual-push anchor at snapshot time — not pushed, awaiting the owner's word) · **CI on `91ba5c7d` is RED on the pre-existing `docs-gates audit-all` gate** (run `46226485943`, 2026-11-29); no CI run exists yet for the session's commits · Mode: solo-serial; one task ("Review ALL CSS").

**Verified here** (command + artifact for each):

- All hand-written CSS read end to end: `internal/web/assets/app.css` (3 860 lines before), `internal/web/assets/island/style.css` (1 335), the three Tailwind inputs (`tw`, `login`, `health` `.css.input`); generated artifacts (`tw.css`, `login.css`, `health.css`) covered through their build gates, not read line by line.
- Mechanical audit (ad-hoc `/tmp/cssreview/audit.py`, `dead.py`): dead selectors, undefined and unused custom properties, raw colors outside token blocks, em dashes, `@media` vs `@container` census, hardcoded shell geometry.
- `go test -count=1 ./internal/web/... ./internal/server/ ./internal/app/ ./internal/arch/` → all `ok`.
- `node --test internal/web/assets/island-tests/*.test.mjs` → 370 pass, 0 fail.
- `nix build --no-link .#checks.x86_64-linux.format` → rc 0.
- `scripts/build-tw-css.sh --check` → "artifacts in sync with locked nixpkgs e713fda5" after a rebuild (the first check reported `login.css` STALE because it inlines the edited `app.css`).
- `docs-gates.sh --check` on the working tree: `dprint` PASS, `audit-all` FAIL at 75 unharvested; the SAME command on a clean clone at the pre-change commit `91ba5c7d` → 75 unharvested, identical gate table. The red is pre-existing, not this session's.

**NOT verified here:**

- **No visual proof of the island rescoping.** `scripts/ui-capture.py` could not run: the selenium env is not in the local store and `cache.nixos.org` did not resolve, so the harness build fell through to a bootstrap chain and failed. The rescoping (96 selectors) rests on static reasoning only: every generic class in the island stylesheet is used only inside the `.island` root (`phone.templ:19`, `enroll.templ:37`), shell toasts mount into `#toasts`, which sits inside that root (`phone.templ:115`).
- No stack browser E2E, no `webphone-smoke.py`, no full `nix flake check`, no buildflow ran. No markup changed, so the E2E obligation for served-markup changes was not triggered, but the CSS cascade changed.
- No CI run for `b14bed29`, `ef615f0e`, `5d130c3c`: unpushed.

---

## a) FULLY DONE

- **The review itself**: every hand-written stylesheet read in full, every generated artifact covered by its freshness gate, findings triaged into fix / leave / note.
- **Island cascade contract closed** (`island/style.css`): 96 generic selectors (`.card`, `.badge`, `.hint`, `.status`, `.toast`, `.history`, `.contacts`, `.vm`, `.incoming`, `button.primary`/`.danger`/`.ghost`/`.small`, the call-card and note-editor classes) now sit under `.island`. The header comment states the rule and the two deliberate exceptions (`wp-` namespaced classes, id-keyed fixed chrome `#toasts` and `#wp-sse-live`).
- **The contract is pinned**: `TestIslandGenericSelectorsAreScoped` in `internal/web/assets/styles_logical_test.go` fails on any class-bearing selector that is neither under `.island` nor anchored by a `wp-` class.
- **Mobile SSE live dot un-hidden**: `#wp-sse-live` was fixed at `bottom: 0.75rem`, z-index 60, under the shell's z-90 bottom tab bar on phones; a `@media (max-width: 900px)` block (the bar's own breakpoint) lifts it to `calc(72px + env(safe-area-inset-bottom, 0px))`.
- **Island dedup and token drift**: dead `.passkey-breakglass` rules removed (the break-glass disclosure lives on the library login page now); `.call-note-saved` + `.call-note-status` share one rule; the two `.toast` rules merged (animation moved into the main rule); literal `outline: 2px solid var(--accent)` on `.island a.primary:focus-visible` and `.wp-dock-chip:focus-visible` → `var(--focus-ring)` + `var(--focus-ring-offset)`; `transition: border-color 120ms ease` → `var(--dur-fast) var(--ease)`; `.island input:focus` removed (the `:focus-visible` rule beside it is the keyboard channel, same policy as the shell's inputs); the reduced-motion `button, input` and `button:active` rules scoped to `.island`.
- **Shell dedup** (`app.css`): `.wp-chip` had two definitions 1 900 lines apart with different padding and color; one rule now carries the cascade result. `.wp-disposition-chip`, `.wp-noted-chip`, `.wp-admin-chip` merged into one metadata-chip rule.
- **Shell dead code**: `.wp-link`, `.wp-fax-dir`, `--grid-door-no-island` removed (zero references in templ, Go, JS, docs).
- **Shell token discipline**: `.wp-island { top: 78px }` → `calc(var(--header-h) + 24px)` (the same 24px the desktop block gives the dock as margin); `.wp-vm-wave:focus-visible` → tokens; `.wp-crm-link:focus-visible` ring rule deleted (the global `a:focus-visible` rule already carries the token ring); `var(--muted, var(--text))` fallbacks collapsed; `.wp-snippet-add textarea` and `.wp-call-note textarea` dropped declarations the base `textarea` rule already provides, and their 1px-offset focus overrides; two `border: 1px solid var(--border)` shorthands → `var(--hairline)`.
- **Comments**: the "faint indigo bloom" comment (stale since the green veto) now says green; a duplicated file-picker comment block collapsed; the `.wp-chip` comment documents the one chip grammar.
- **Artifacts**: `login.css` rebuilt with the pinned pipeline (`tw-freshness` in sync); CHANGELOG `[Unreleased] → Fixed` entry added.

## b) PARTIALLY DONE

- **Verification of the rescoping**: static analysis complete, visual harness not run (see NOT verified). The riskiest change of the session carries the weakest proof.
- **The token mirror** (`app.css` ↔ `island/style.css`, ~60 lines duplicated by design because the enroll page loads the island stylesheet alone): parity is test-pinned (`TestCSSTokenBlocksAreMirrored`), so it was left as is. A shared `tokens.css` linked by all three layouts would remove the duplication; not attempted.
- **Unscoped-but-namespaced island rules** (`.wp-typeahead`, `.wp-dock-chip`, `.wp-call-dock`, `.wp-chip-*`, `.wp-captions-*`, `.wp-tones`, `.wp-dial-*`, `.whoami .wp-ext-switch`): left unscoped on the namespace argument. Uniformity would scope them too; low value, skipped.
- **Compact-rail duplication in `app.css`**: the 22-line glyph-rail block appears twice (`html.wp-rail-collapsed …` under `min-width: 901px`, and the bare selectors under the `901px–1199px` breakpoint). CSS cannot OR two media conditions, so the duplication is structural; left with a note here.

## c) NOT STARTED

- Visual regression pass with `scripts/ui-capture.py` (blocked by the store and network state).
- Stack browser E2E re-run (`~/projects/nix-international-telephony/tests/browser-e2e.py`).
- Full `nix flake check` and buildflow on the session's commits.
- Micro type sizes: `0.72rem`, `0.78rem`, `0.66rem`, `0.875rem` literals sit outside the `--text-*` ramp in about a dozen rules (the token comment itself says "the sub-scale micro sizes catch up as surfaces are touched"). Not touched.
- Light theme has no `--scrim` override: overlays on the light theme dim with the dark theme's 62% near-black. Defensible; an owner taste call.
- `app.css` is 3 860 lines in one file; the depth budget names it. A split by section (shell, rows, messages, settings, reports) was not proposed or attempted.
- `docs/DOMAIN_LANGUAGE.md`, `AGENTS.md`: nothing recorded about the island scoping rule (the test is the record; AGENTS has a 377-line cap).

## d) TOTALLY FUCKED UP

- **A script variable clash wrote the scoped stylesheet to a file named `.vm-transcript`** in the repo root (the output-path variable was reused for the selector text). Caught on the next `git status`, the stray file trashed, the script fixed, the run redone. No wrong bytes landed in a commit.
- **A first rescoping script dropped every declaration body** (treated rule bodies as selectors). Caught by the diff stat (`1190 deletions`), restored from the `/tmp` snapshot before anything else touched the file.
- **Three tool-policy collisions, each self-inflicted**: `xargs` in the first inventory command (blocked), `git checkout` in a scratch clone (blocked; redone with `git switch --detach`), `rm -rf` on the scratch clone (blocked; `trash` is the house rule). Each cost one round trip; the house rules were in AGENTS.md.
- **Edits without a fresh View**: one multiedit on `island/style.css` was refused because the script had rewritten the file after my last read; one CHANGELOG edit was refused for the same reason. Both redone after reading. The daemon committed `app.css` and the finished set mid-session (`b14bed29`, `ef615f0e`, `5d130c3c`), so the work landed as three `chore: auto-commit` commits without the narrative message the release runbook asks for (stage + commit with a message in the same call as the verification).
- **The CI red was not attributed early**: the session opened with a "CI failing" banner and the `watch` lane's failures; I read them as the scheduled observer lane only at the end. The real CI red (`docs-gates audit-all`, 75 vs pin 74) predates the session and matches the local measurement; I confirmed that with the clean-clone baseline rather than assuming.

## e) WHAT WE SHOULD IMPROVE

- **Visual verification must be reachable offline.** The ui-capture harness is "the only way to prove either visually", and it cannot build when `cache.nixos.org` is unreachable and the selenium env is not in the store. Pre-building the PYSEL env into the profile (or a flake `ui-capture` app whose closure is kept warm) would make the visual gate a local one.
- **A computed-style assertion in the workflow E2E** for the island's generic classes (`.island .card` background equals `--surface`, a tab-region element with class `card` would get none) would pin the scoping in a browser, not only textually.
- **The island stylesheet should carry its scope mechanically.** 96 selectors changed by a script; the new test keeps them scoped, but nothing keeps NEW rules from being written unscoped except that test (which does fire). Fine, as long as the test stays in the fast lane.
- **Narrative commits for scripted sweeps.** The daemon turns a multi-step session into `chore: auto-commit` commits; committing in the same call as the verification would have given the CSS sweep one message.
- **Read the CI banner at session start, not at the end.** The attribution cost two minutes when done last; done first it frames every later "is this red mine?" question.
- **CHANGELOG growth is a docs-gates input**: the `audit-all` ratchet is DF-brittle and the corpus grew by one entry here without flipping the count (75 before, 75 after). The pre-flight habit AGENTS.md prescribes for TODO lines applies to CHANGELOG lines too.

## f) Up to 50 things we should get done next

<!-- check-rows:ledger -->

~~1. **Push the three session commits** (or let the daemon push) and read the CI verdict with `scripts/ci-verdict.sh 5d130c3c`; the anchor is the first unpushed commit `b14bed29` at 05:31 CET. Impact: High · Effort: S · Category: Release.~~ → done 2026-12-01 — pushed (`1666e9cf..0f99399e`); the red was the pre-existing `audit-all` 75-vs-74, drained (row 3)
2. **Run `scripts/ui-capture.py` once the nix cache resolves**, fixture boot plus a 390x844 mobile pass, and look at the island, the toasts, the keypad and the SSE dot. Impact: High · Effort: S · Category: Verification.
~~3. **Drain one `audit-all` item** (75 vs pin 74) so the docs battery goes green again; the list is in the `--check` output under `UNHARVESTED`. Impact: High · Effort: S · Category: Docs.~~ → done 2026-12-01 — the CRM cross-doc rows (four reports) harvested by a real runbook paragraph; 75 → 72, pin ratcheted to 72
4. **Run the stack browser E2E** against the session's build (CSS cascade changed; the island is driven through the DOM contract). Impact: Medium · Effort: M · Category: Verification.
~~5. **Add a computed-style check to `scripts/workflow-e2e.py`**: `.island .card` resolves `background-color` to the surface token, and an injected `<div class="card">` inside `#tab-content` resolves to a transparent background. Impact: Medium · Effort: S · Category: Test.~~ → done 2026-12-01 — `J11` (`ISLAND_SCOPE_PROBE` + `scope_verdict`, four self-test cases)
~~6. **Scope the remaining `wp-` island rules under `.island`** for uniformity and tighten `TestIslandGenericSelectorsAreScoped` to "every class-bearing selector sits under `.island`". Impact: Low · Effort: S · Category: Hygiene.~~ → done 2026-12-01 — 48 preludes scoped; the test reads the PHONE ISLAND section only and admits id-keyed selectors alone
~~7. **Extract `tokens.css`** (the `:root` and light-theme blocks) and link it from `layout.templ`, `phone.templ` via `enroll.templ`, and `login.css.input`; retire the mirror test in favour of the single file. Impact: Medium · Effort: M · Category: Architecture.~~ → superseded 2026-12-01 — the concurrent session merged the island stylesheet INTO app.css (one stylesheet, one token block); the mirror test is retired either way
~~8. **Decide the light-theme scrim**: add a `--scrim` light value (a white-ish or lighter black wash) or record "the dark scrim is deliberate on light". Impact: Low · Effort: S · Category: Design.~~ → done 2026-12-01 — light gets `--scrim: rgb(16 24 32 / 40%)`; an owner may still veto the number
~~9. **Fold the micro sizes into the ramp**: `--text-2xs: 0.72em` (and a 0.66em step for the bottom-bar labels), replace the rem literals in `.wp-table thead th`, `.wp-day-head`, `.wp-unread-divider`, `.wp-settings-head`, `.wp-transcripts h3`, `.wp-reports-head`, `.wp-vm-transcript`, `.wp-stat-value`. Impact: Low · Effort: M · Category: Design.~~ → done 2026-12-01 — `--text-2xs`/`--text-3xs` (rem-based), 0.78rem → `--text-xs`, 0.875rem → `--text-sm`
10. **Split `app.css` by section** (tokens and shell, rows and tables, messages, settings and admin, reports) once a stylesheet loader that keeps the cascade order exists; the depth budget already names the file. Impact: Low · Effort: L · Category: Architecture.
11. **Reword the CHANGELOG entry for the daemon-committed sweep** if the release notes want the one-line form; the entry is long for a polish item. Impact: Low · Effort: S · Category: Docs.
~~12. **Add `docs/lessons.md` line** for the two script slip-ups (variable reuse in a one-off rewrite script; a diff stat of pure deletions is the tell). Impact: Low · Effort: S · Category: Docs.~~ → done 2026-12-01 — two sections appended (rewrite scripts; concurrent sessions)
~~13. **Record the island scoping rule in AGENTS.md's cascade-layer bullet** (one sentence: generic classes are scoped, `wp-` namespaced classes exempt, the pin test's name), keeping the 377-line cap. Impact: Medium · Effort: S · Category: Docs.~~ → done 2026-12-01 — the UI token system bullet (merged-stylesheet session)
14. **Keep the ui-capture closure warm**: a `nix run .#ui-track` pre-build in the devshell or a watch lane, so the visual gate survives a cache outage. Impact: Medium · Effort: M · Category: Tooling.
15. **Consider `@scope (.island)` over prefixing** for the next island rewrite (zero specificity bump, one block); not now, the prefix is pinned and consistent with the existing `.island h2` idiom. Impact: Low · Effort: M · Category: Architecture.
16. **`#toasts` on mobile** sits at `top: 12px` over the sticky header; confirm on a phone shot that a toast never covers the header actions. Impact: Low · Effort: S · Category: UX.
17. **The 2px island shift** (`top` 78 → 76 on desktop): confirm on the desktop shot that the dock's top edge still aligns with the main column's 24px breathing room. Impact: Low · Effort: S · Category: UX.
~~18. **`.wp-skip` and `.sr-only:focus`** are two skip-link treatments in one file (the library `layout.Base` emits `sr-only focus:not-sr-only` for its own link; the shell renders `.wp-skip`); decide whether one is dead. Impact: Low · Effort: S · Category: Hygiene.~~ → done 2026-12-01 — the library link targets `#main-content`, an id the shell never renders; hidden, `.wp-skip` is the one skip link
~~19. **`.wp-mini` 44px targets** are declared under both `pointer: coarse` and `max-width: 900px`; collapse into one `(pointer: coarse)` rule plus the existing mobile block, or document why both. Impact: Low · Effort: S · Category: Hygiene.~~ → done 2026-12-01 — the `max-width: 900px` copy removed; `(pointer: coarse)` covers every touch device
~~20. **Light-theme `--accent-soft` and `--danger-soft`** are declared as literal `rgb()` per theme while the dark blocks do the same; a `color-mix(in srgb, var(--accent) 13%, transparent)` definition would make the soft tokens follow the accent automatically. Impact: Low · Effort: S · Category: Design.~~ → done 2026-12-01 — both are `color-mix` over their accent in every theme block
~~21. **`button.wp-danger:hover` uses `--on-accent`** (white in light, near-black in dark) on a danger fill; the contrast is documented for dark, worth a measured line for light. Impact: Low · Effort: S · Category: A11y.~~ → done 2026-12-01 — measured 4.8:1 light / 6.4:1 dark, written into the ink-discipline header
~~22. **Keypad keycap highlight** uses raw `#ffffff` and raw rgb shadows; tokenise as `--key-hi` and `--key-shadow` or write the "hardware literal" rationale beside them. Impact: Low · Effort: S · Category: Hygiene.~~ → done 2026-12-01 — `--key-face`, `--key-hi`, `--key-shadow`, `--key-shadow-press`
~~23. **`.wp-chip-av.h0…h330`** (12 hand-tuned hsl values) versus the shell avatar's `oklch(… var(--av-h))` over 36 buckets: one avatar grammar across island and shell. Impact: Low · Effort: M · Category: Design.~~ → done 2026-12-01 — the twelve rules set `--av-h`; one solid `oklch` disc rule (solid on purpose: 22px of tint cannot carry AA initials)
~~24. **`prefers-reduced-motion` block is duplicated** in both stylesheets (the enroll page loads the island one alone); a shared file would carry it once (rides item 7). Impact: Low · Effort: S · Category: Hygiene.~~ → moot 2026-12-01 — one stylesheet since the merge
~~25. **`.wp-transcript` `scroll-behavior: smooth`** with no reduced-motion opt-out inside the island file; the shell's global `*` guard covers it only when `app.css` is loaded; the enroll page has no transcript, so no live gap, worth a note. Impact: Low · Effort: S · Category: Hygiene.~~ → moot 2026-12-01 — the global reduced-motion guard sits in the same file now

## g) Three questions I cannot answer myself

1. **Push now or wait?** The three session commits are unpushed and 90 minutes old; the ratified manual-push bar (first unpushed commit past 60 min) is met with the anchor `b14bed29` 05:31 CET, but CI on the parent is already red on the pre-existing docs gate, so the push would land red regardless. Do you want the manual push, and should the `audit-all` drain ride first so the push lands green?
2. **The light-theme scrim**: the dark theme's 62% near-black wash is the only `--scrim` value, so the palette and lightbox on the light theme dim very darkly. Deliberate, or should light get its own value (and if so, a lighter black or a white wash)?
3. **The token mirror vs a shared `tokens.css`**: the mirror is test-pinned and the enroll page is the reason it exists. Is the duplication an accepted cost (keep the mirror), or do you want the single-file extraction (item f7) despite the three layouts and the login build having to link it?
