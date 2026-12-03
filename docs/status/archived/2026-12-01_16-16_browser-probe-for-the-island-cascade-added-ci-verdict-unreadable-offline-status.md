# Status — island cascade now pinned in a browser probe; the dot fix is on remote; nothing of this train has been seen rendered

> ARCHIVED 2026-12-03 (docs-health v10 sweep): pre-drain verified (check-rows --strict + bare-rows green), drained for cadence

**Snapshot:** 2026-12-01 16:16 CET · claims verified as of 16:16 · local = remote = `6e4a1035` (`git log origin/main..HEAD` empty, `git status` clean) · supersedes the 14:55 report (its f1, f2, f3, f7, f18 are DONE below; its g3 is moot: the daemon pushed).

**Verified here** (command + result):

- `git log origin/main..HEAD | wc -l` → 0. `scripts/ci-verdict.sh HEAD` → `rc=3`, `gh api failed: error connecting to api.github.com`. The CI verdict for `5e5c57dc` (dot fix) through `6e4a1035` is UNKNOWN, not green.
- `go test -count=1 ./internal/web/... ./internal/server/ ./internal/arch/` → all `ok` (server 36 s).
- `tsc -p . --noEmit` → rc 0. `node --test …/island-tests/*.test.mjs` → 370 pass, 0 fail.
- `scripts/build-tw-css.sh` (rebuilt `login.css` after the `app.css` comment edit) then `--check` → "artifacts in sync". `nix build .#checks.x86_64-linux.format` → rc 0.
- `python3 scripts/workflow-e2e.py --self-test` → 11 passed, 0 failed.
- `dprint check AGENTS.md TODO_LIST.md` clean; `strike-safety.py rows TODO_LIST.md` safe.

**NOT verified here:**

- The new J12 browser check has never run in a browser. Store: chromium 155/156, chromedriver 158 only ("only supports Chrome version 158"); chromium 158 exists as a `.drv` only and the network is down. CI's `workflow-e2e` job is the first run.
- No screenshot of anything. Still.
- `docs-gates` battery not run this train (network down for its toolchain pieces is unverified; it was green at 14:55 by someone else).

---

## a) FULLY DONE

- **J12 computed-style probe** in `scripts/workflow-e2e.py`: `ISLAND_SCOPE_PROBE` now reads `#wp-sse-live` (position, width, radius, parent tag, inside-`.island`); pure `dot_verdict` requires `fixed`, non-`auto` width, non-zero radius, parent `BODY`, outside `.island`; the journey waits for the dot (15 s) and files `J12 live dot is styled though it sits outside .island`. Self-test grew 7 → 11 (accept, missing, mis-scoped, moved-inside cases).
- **PHONE ISLAND header** in `app.css` names the one body-level element and why its rule must stay id-keyed.
- **AGENTS.md**: the templ CLI line now defers to go.mod ("v0.3.1118 at this writing; the number here rots, go.mod does not"); the workflow-E2E command line describes J11/J12.
- **`TODO_LIST.md:22`**: depth-pin row notes `app.css` ~5 040 lines since the merge and `island/style.css` deleted.
- **Dot fix on remote** (`5e5c57dc`, pushed by the daemon before this train started).
- `login.css` rebuilt; all commits are daemon `chore: auto-commit` ones (`2d848b5f`…`6e4a1035`).

## b) PARTIALLY DONE

- **Browser-level pinning of the island cascade**: J11 (generic classes) + J12 (the dot) exist; the other fixed chrome (`#toasts`, `#keypad`, `#log`, `#dial-form`) is not probed. All of it unexecuted locally.
- **Version-pin hygiene**: fixed for templ. AGENTS.md still states version values elsewhere (go 1.27.3, sip.js 0.21.2, templ-components pins); none checked against go.mod this train.
- **Verification on this host**: the store DOES hold a selenium env and chromium (the 07:01/14:55 reports said it did not, that was wrong about the env, right about the version mismatch). What is missing is a matching chromedriver.

## c) NOT STARTED

- Visual pass (ui-capture), stack browser E2E re-run, lessons.md line for the dot regression, control-grammar ruling, `wp-` rename decision, `app.css` split, items f4-f6 and f8-f22 of the 14:55 report.
- CHANGELOG: no entry for this train (test + docs + a CSS comment only; silent by the bar).

## d) TOTALLY FUCKED UP

- **A first `dot_verdict` draft asserted `radius == width`**; computed `border-radius` returns the specified `9999px`, not the clamped value. Caught by reading, before any run. Shows the probe was written without a browser to confirm it.
- **Two script slips in a row on the E2E run**: a `sort | tail -1` over a glob matched a `.patch` file (ls error), then the real run died on the chromedriver/chromium version mismatch. ~5 minutes lost; the pre-flight (`ls` the paths, compare versions) should have come first.
- **Syntax error** (`insideIsland=True`, Python not JS) in the self-test fixture; found by the self-test, not by reading.
- **The two earlier reports understated the host**: "selenium not in store" was false (three envs present). The real blocker is one unmatched chromedriver.
- Nothing broken was committed; CI state for the last 5 commits is unread.

## e) WHAT WE SHOULD IMPROVE

- **Run CI-verdict reading as a required step**: this train ends with 5 commits whose CI status is unknown because the host is offline. Re-run `scripts/ci-verdict.sh` when the network returns, before any further CSS work.
- **Make the browser probe runnable offline**: one `nix build nixpkgs#chromedriver` matching the newest built chromium (or pin both to one nixpkgs in the devshell) closes the gap permanently; the PYSEL dance depends on the cache.
- **Probe more fixed chrome in J11/J12**: `#toasts` fixed, `#keypad` grid, `#log` monospace; each is one line in the probe and one clause in the verdict.
- **Do not write computed-style assertions from memory**: derive the expected value from the CSS source (`9999px`), or run once in a browser before committing the fixture.
- **Pre-flight lists for shell one-liners**: when a command chains glob → sort → PATH, print the resolved paths first.
- **AGENTS.md version literals**: a sweep converting each "vX.Y.Z" claim into "read go.mod / flake.nix" would end this rot class.
- **Narrative commits**: still none of this work carries a message a reader can find (`git log --grep css` finds nothing from today).

## f) Up to 50 things we should get done next

<!-- check-rows:ledger -->

1. **Read the CI verdict for `6e4a1035`** once the network returns; confirm `workflow-e2e` ran J12 green. Impact: High · Effort: S · Category: Verification.
2. **Build a matching chromedriver** (nixpkgs#chromedriver for chromium 156 or 158) so the workflow E2E and ui-capture run on this host without the cache. Impact: High · Effort: S · Category: Tooling.
3. **Extend the probe to the other fixed chrome**: `#toasts`, `#keypad`, `#log`, `#dial-form` computed-style checks in `scope_verdict`. Impact: Medium · Effort: S · Category: Test.
4. **ui-capture pass** (desktop + 390x844, light + dark) over the merged stylesheet. Impact: High · Effort: S · Category: Verification.
5. **lessons.md line** for the dot regression (scope sweep, body-level element, green CI, textual pins blind). Impact: Medium · Effort: S · Category: Docs.
6. **Stack browser E2E re-run** on the tip. Impact: Medium · Effort: M · Category: Verification.
7. **Control-grammar ruling** (keycaps vs `wp-primary`), then the train or the written non-goal. Impact: Medium · Effort: S · Category: Design.
8. **`wp-` rename decision** for island markup classes; record either way in AGENTS.md. Impact: Low · Effort: L · Category: Hygiene.
9. **Review the follow-up sweep's light theme**: keycap face visibility, 40% scrim, 22px oklch avatar contrast. Impact: Medium · Effort: S · Category: Verification.
10. **`app.css` split or depth-pin raise** with a written reason (~5 040 lines). Impact: Low · Effort: M · Category: Architecture.
11. **One skip link**: fold the hidden library link into the shell's `.wp-skip`; confirm first tab stop. Impact: Low · Effort: S · Category: A11y.
12. **`#toasts` on mobile** over the sticky header: phone shot. Impact: Low · Effort: S · Category: UX.
13. **2px island shift** (top 78 → 76): desktop shot. Impact: Low · Effort: S · Category: UX.
14. **Reduced-motion on the enroll page** (now on `app.css`): banner pulse and key press scale off. Impact: Low · Effort: S · Category: A11y.
15. **Compact-rail block duplicated twice** in `app.css`: accept with a comment or restructure. Impact: Low · Effort: S · Category: Hygiene.
16. **`typecheck_pin_test.go:516`** stale `assets/style.css` test string. Impact: Low · Effort: S · Category: Hygiene.
17. **AGENTS.md version-literal sweep**: templ-components, go floor, sip.js lines point at their source of truth. Impact: Low · Effort: S · Category: Docs.
18. **CHANGELOG**: merge the two 2026-12-01 entries into one at release cut. Impact: Low · Effort: S · Category: Docs.
19. **`@scope (.island)` evaluation** for the next rewrite vs the prefix convention. Impact: Low · Effort: M · Category: Architecture.
20. **Pin chromium + chromedriver to one nixpkgs** in the devshell so the mismatch class cannot recur. Impact: Medium · Effort: S · Category: Tooling.
21. **Pre-flight TODO/CHANGELOG lines** with docs-gates `--pre-flight` while the `audit-all` ratchet is fresh. Impact: Low · Effort: S · Category: Docs.
22. **Run the docs-gates battery** (`--check`) on the tip; it was not run this train. Impact: Medium · Effort: S · Category: Docs.

## g) Up to three questions I cannot answer myself

1. **Keycaps or pills?** Is the island's keycap button look a deliberate second hardware idiom that stays, or should it converge on the shell's `button.wp-primary`/`.wp-mini`? (Same question as 14:55 g1, unanswered.)
2. **Rename island markup classes to `wp-`?** It touches templ, island JS, node tests and the stack browser E2E pins; or is "generic under `.island`, pinned by test and by J11" the final ruling? (14:55 g2, unanswered.)
3. **Do you want me to spend a train on offline tooling** (pin chromium + chromedriver in the devshell, items f2/f20), or is a browser-check that only runs in CI acceptable and the host stays "CI is the verifier"?
