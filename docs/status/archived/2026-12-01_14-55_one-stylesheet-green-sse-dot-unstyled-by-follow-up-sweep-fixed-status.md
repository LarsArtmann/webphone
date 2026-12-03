# Status — one stylesheet shipped and CI-green; a follow-up sweep unstyled the SSE dot (fixed); visual proof still missing

> ARCHIVED 2026-12-03 (docs-health v10 sweep): pre-drain verified (check-rows --strict + bare-rows green), drained for cadence

**Snapshot:** 2026-12-01 14:55 CET · claims verified as of 14:55 · **webphone remote = `b969a2bd` (CI GREEN, run `46654289006`), local = `cb07c311`** (2 unpushed daemon commits, 14 min old, under the 60-min bar; plus one uncommitted fix by me, see d) · Mode: concurrent — at least one other session ran a CSS follow-up sweep on top of my merge between 09:02 and 14:43 (commits `0e7e79d6`…`cb07c311`), plus a `scripts/workflow-e2e.py` train and a lessons/docs train.

**Verified here** (command + artifact for each):

- `scripts/ci-verdict.sh b969a2bd` → `GREEN: CI (1 run(s)) concluded success`; `0f99399e` GREEN too. The merge commit `8d9cece8` itself has no run (the tip moved before CI sampled it); its content is an ancestor of the green tip.
- `git log origin/main..HEAD` → 2 unpushed, oldest 14:41; `push-stall-watch.sh` → under the bar.
- `git diff 8d9cece8..HEAD -- internal/web/assets/app.css` read in full: the other session's follow-ups are all in the same direction as this session's report items (see a).
- `go test ./internal/web/assets/ ./internal/server/ -run 'Scoped|IslandRules|StaticAssets|ThemeBlocks'` → `ok` after my fix.

**NOT verified here:**

- Still no visual proof of any of the island CSS work (ui-capture cannot build on this host: `cache.nixos.org` unresolvable, selenium env not in the store). The SSE-dot regression in d) is exactly the class of defect a visual pass would have caught and the test suite did not.
- The other session's edits (keycap tokens, avatar grammar, light scrim, skip-link hide) were read in the diff, not judged for look.
- My one-line fix is uncommitted and unpushed; CI has not seen it.

---

## a) FULLY DONE

- **The island stylesheet is merged into `app.css`** (`8d9cece8`): `island/style.css` deleted (1 319 lines), its rules live in a `PHONE ISLAND` section; the four island-only tokens (`--led`, `--key`, `--key-down`, `--danger-strong`) joined the one token block in all three theme blocks; the island's reduced-motion bits joined the one guard. `layout.templ` and `enroll.templ` link `app.css` only. `login.css` rebuilt, `tw-freshness` in sync.
- **Pins rewritten for the one-file world**: `TestCSSThemeBlocksCarryTheFullSet` (both light blocks identical; every theme block has the full set incl. the island tokens) replaces the mirror test; `TestIslandGenericSelectorsAreScoped` runs over `app.css`; `TestAppStylesheetCarriesTheIslandRules` pins the served bytes and the old path's 404. AGENTS.md token bullet + CHANGELOG `Changed` entry.
- **The owner's follow-up direction is already landing** (other session, on top of my merge): every `wp-` island rule scoped under `.island` too and the pin test tightened to the section; keycap literals tokenised (`--key-face`, `--key-hi`, `--key-shadow`, `--key-shadow-press`); micro sizes folded into `--text-2xs`/`--text-3xs`; light `--scrim` added (`rgb(16 24 32 / 40%)`); `--accent-soft`/`--danger-soft` now `color-mix` over their accents; the chip avatar moved to the shell's `oklch` grammar; the library's dead `#main-content` skip link hidden; the duplicate `.wp-mini` 44px rule removed. These were items f8, f9, f18, f19, f20, f22, f23, f6 of my 07:01 report.
- **The CI red on `audit-all` was cleared by someone else**: the tip is green.
- **The SSE live dot restored** (uncommitted, this snapshot): the follow-up sweep rewrote `#wp-sse-live {` as `.island /* comment */ #wp-sse-live {`. The dot is appended to `<body>` by `session.js`, outside `.island`, so the scoped rule matched nothing: no fixed position, no size, the live indicator was gone. Prefix removed, comment moved above the rule, with a written reason why the dot must stay id-keyed and unscoped. Pins still `ok`.

## b) PARTIALLY DONE

- **Verification of all island CSS**: test-pinned textually, CI-green, never seen in a browser. The regression in a) proves the gap is real, not theoretical.
- **"One control grammar"**: the files are one, the tokens are one, but the island still carries its own button/input idiom (`button.primary`, `.island button` keycaps) beside the shell's `button.wp-primary`. Not unified; the two grammars share tokens only.
- **Island class names**: still generic in markup (`.card`, `.badge`, `.hint`…), safe only through the `.island` scope. The `wp-` rename of markup + JS selectors (stack E2E pins) was deliberately not done.
- **Docs**: AGENTS.md's "templ pinned CLI v0.3.1100" line is stale — `go.mod` is at v0.3.1118 and a `@v0.3.1100` regeneration rewrites 15 unrelated `*_templ.go` headers (caught and redone with the go.mod version). Not corrected in AGENTS.md.

## c) NOT STARTED

- Visual pass (ui-capture, desktop + 390x844 mobile) over the merged stylesheet and the follow-up sweep.
- Stack browser E2E re-run.
- Computed-style assertion in `workflow-e2e.py` for the island scoping (my 07:01 item f5) — would not have caught the dot (id-keyed), a dedicated "fixed chrome of the island resolves to position: fixed" check would.
- Split of `app.css` (now ~5 000 lines) by section.
- Naming the control-grammar unification (keycaps vs `wp-primary`) as a train with a decision.

## d) TOTALLY FUCKED UP

- **The SSE live dot was unstyled on green CI** (follow-up sweep, `4d824008`…`cb07c311` range): a mechanical `.island` prefix landed in front of a comment that precedes `#wp-sse-live`, scoping a `<body>`-level element out of existence. Nothing failed: the scoping test accepts id-only selectors, the served-bytes test greps `#wp-sse-live` (still present), CI concluded success. Fixed by me in the working tree; the lesson is "a scope-everything rewrite must list its body-level exceptions first" and "a green suite is not a rendered page".
- **Regenerated templ with the AGENTS.md-named compiler, not the go.mod one**: `@v0.3.1100` rewrote 15 unrelated generated files' version headers. Caught on `git status`, redone with v0.3.1118; no wrong bytes committed.
- **Two compile errors in the rewritten tests** (`declared and not used: manual`, unused `path/filepath` import), found by the test run instead of `go vet` before it. Fixed in one round trip each.
- **Duplicate map key in `server_test.go`** when I added a second `/assets/app.css` entry to the served-assets table; caught by reading the diff before compiling, replaced by a dedicated test.
- **Script slip-ups from the first half of the session stand** (dropped bodies on the first rescoping pass, stray `.vm-transcript` file from a variable clash).
- **No narrative commit** for either the sweep or the merge: both landed as `chore: auto-commit N changed file(s)`, the merge one sharing its commit with another session's `workflow-e2e.py` edits.

## e) WHAT WE SHOULD IMPROVE

- **Make the visual gate runnable on this host.** Every defect class that matters here (scoping, fixed chrome, theme flips) is invisible to the textual pins and obvious in one screenshot. A pre-built ui-capture closure (or a lighter "computed style of N selectors" check in the Selenium workflow E2E, which CI already runs) closes the gap without the full harness.
- **Body-level exceptions list before any scope sweep.** `#wp-sse-live` is the only island-owned element outside `.island`; it should be named in the PHONE ISLAND section header and asserted (`position: fixed` resolves) in the workflow E2E.
- **Mechanical rewrites get a dry-run diff review against a checklist**, not just a diff stat: "does any selector now require an ancestor the element does not have?"
- **AGENTS.md pins rot**: the templ compiler version line is one example (the file says 1100, go.mod says 1118). Pin lines that name a version should name where to read the truth (`go.mod`) instead of the value.
- **Narrative commits before the daemon sweeps**: one `git add … && git commit` call per finished step.
- **The control-grammar decision** is an owner call, not a refactor: keycaps (round, hardware) versus shell pills. Worth one written ruling before anyone "unifies" them by accident.

## f) Up to 50 things we should get done next

<!-- check-rows:ledger -->

1. **Commit + push the SSE live dot fix** (uncommitted in the working tree at snapshot) and read `scripts/ci-verdict.sh` on the new tip; the dot is dead on `b969a2bd` in production until then. Impact: High · Effort: S · Category: Bug.
2. **Add a computed-style check to `scripts/workflow-e2e.py`**: `#wp-sse-live` resolves `position: fixed` and a non-zero box; `.island .card` background equals the surface token; a `div.card` injected into `#tab-content` gets no background. Impact: High · Effort: S · Category: Test.
3. **Name the body-level exception in the PHONE ISLAND section header** (`#wp-sse-live`, appended to body by session.js) so the next sweep reads it before it prefixes. Impact: High · Effort: S · Category: Docs.
4. **Run ui-capture once the nix cache resolves** (desktop + 390x844): island card, keypad, toasts, dock chips, the SSE dot, the light theme. Impact: High · Effort: S · Category: Verification.
5. **Re-run the stack browser E2E** on the green tip. Impact: Medium · Effort: M · Category: Verification.
6. **Write the control-grammar ruling**: island keycaps stay a hardware idiom, or converge on `button.wp-primary`/`.wp-mini`. Impact: Medium · Effort: S · Category: Design.
7. **Fix AGENTS.md's templ compiler line** to "the go.mod version (v0.3.1118 today)" so nobody regenerates with 1100 again. Impact: Medium · Effort: S · Category: Docs.
8. **Review the follow-up sweep visually and by computed style**: `.wp-chip-av` solid oklch disc at 22px (AA on white initials), the light scrim at 40%, `--key-face` in light (white key on white card: is the keycap still visible?). Impact: Medium · Effort: S · Category: Verification.
9. **Decide the `wp-` rename of island markup classes** (`.card` → `.wp-island-card` etc.) or record "generic names under `.island` are the rule". Impact: Low · Effort: L · Category: Hygiene.
10. **`app.css` at ~5 000 lines**: split by section once a loader that preserves cascade order exists, or raise the depth-budget pin with a written reason. Impact: Low · Effort: M · Category: Architecture.
11. **Fold `.wp-skip` and the hidden library skip link into one skip link** (the library link is now `display: none`; confirm the shell's is the first tab stop). Impact: Low · Effort: S · Category: A11y.
12. **`#toasts` on mobile at `top: 12px`** over the sticky header: confirm on a phone shot. Impact: Low · Effort: S · Category: UX.
13. **The 2px island shift** (sticky top 78 → 76): confirm the dock's top edge on the desktop shot. Impact: Low · Effort: S · Category: UX.
14. **`.island` reduced-motion rules now ride the shell's global guard**: verify the incoming banner stops pulsing and keys lose the press scale with reduced motion on, on the enroll page too (it links `app.css` now). Impact: Low · Effort: S · Category: A11y.
15. **Compact-rail block duplicated twice in `app.css`**: accept with a comment, or restructure under one `(min-width: 901px)` block with a nested `not (min-width: 1200px)`. Impact: Low · Effort: S · Category: Hygiene.
16. **Narrative CHANGELOG check**: the `Changed` entry for the merge and the `Fixed` entry for the sweep are both under `[Unreleased]`; merge them into one entry at release cut. Impact: Low · Effort: S · Category: Docs.
17. **lessons.md line for the SSE dot regression** (scope sweep + body-level element + green CI). Impact: Medium · Effort: S · Category: Docs.
18. **Update `TODO_LIST.md:22`** (client-side depth pins mention `island style.css (1335)`; the file no longer exists, `app.css` grew to ~5 000). Impact: Low · Effort: S · Category: Docs.
19. **`typecheck_pin_test.go:516`** references `internal/web/assets/style.css` in a pattern test string; harmless, rename to `island/style.css` history or drop. Impact: Low · Effort: S · Category: Hygiene.
20. **Keep a ui-capture closure warm** (pre-build the PYSEL env) so the visual gate survives a cache outage. Impact: Medium · Effort: M · Category: Tooling.
21. **Pre-flight CHANGELOG lines with the docs-gates `--pre-flight`** until the `audit-all` ratchet is proven stable after today's green (the count was 75 vs 74 this morning, green by 14:55 without my involvement). Impact: Low · Effort: S · Category: Docs.
22. **Decide on `@scope (.island)` for the next rewrite** (zero specificity bump; one block) versus the prefix convention now pinned twice. Impact: Low · Effort: M · Category: Architecture.

## g) Three questions I cannot answer myself

1. **Keycaps or pills?** Should the island's buttons (`.island button`, `button.primary`, `#keypad button`) converge on the shell's `button.wp-primary`/`.wp-mini` grammar, or is the hardware keycap look a deliberate second idiom that stays? This decides whether "one control grammar" is a train or a non-goal.
2. **Rename the island's markup classes to `wp-`?** It touches `phone.templ`, `enroll.templ`, island JS selectors, the island node tests and the stack's browser E2E greps. Worth the pin churn, or is "generic names under `.island`, pinned by test" the ruling?
3. **The SSE dot fix is uncommitted**: commit it as its own `fix:` (I do not commit without your word), or leave it for the daemon's next sweep?
