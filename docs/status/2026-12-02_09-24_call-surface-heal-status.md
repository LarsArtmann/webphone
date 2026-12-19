# Call-surface rebuild: heal-the-tip status (snapshot 2026-12-02 09:24)

> Claims verified as of 09:24 local. HEAD `d3410c7f` (auto-commit daemon);
> `origin/main` at `1bd382d9`: nothing of this session is pushed yet, so the
> pushed tip is unchanged from the mid-flight report (JS/markup without CSS).
> Plan: `docs/planning/2026-12-02_05-13_number-first-lines-and-call-surface-rebuild.md`.
> Prior snapshot: `2026-12-02_06-26_call-surface-rebuild-mid-flight-status.md`.

## Verdict in one paragraph

Track B's CSS now EXISTS and renders in a real headless Chromium (desktop
card shot taken with the real `callui.js` builders; the ringing card shows
End alone as designed, 354px wide inside the island column). The island spec
suite went 26 red -> 17 red; every remaining red is a stale fixture in five
call-card spec files. The Go suite cannot be judged right now: a concurrent
session's `internal/cqrs/domain.go` rewrite (committed 07:02, in flight)
panics in `reflect.Append` for every test that boots the journal world.
Track A was not touched this session.

## a) Fully done (this session, 09:24)

| Item                                                                                                                                                                                                                                                                                                                                                 | Evidence                                                                                              |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------- |
| `play` + `pause` glyphs added to `#wp-call-icons` (phone.templ), regenerate done                                                                                                                                                                                                                                                                     | `phone_templ.go` rebuilt with CLI v0.3.1118                                                           |
| Island CSS for the whole call vocabulary in `app.css`: head/ident/name/number/dir, state, keys (`.wp-call-key/-face/-label/.wp-on/.wp-call-end`, hangup rotation), setup-states show End only, sheet, transfer row, `.wp-mini`/`wp-primary` overrides inside `.island`, footer, `.call-reason-text`, devices popover (anchor + `@supports` fallback) | `TestIslandGenericSelectorsAreScoped` green; splice script kept at `/tmp/splice_css.py` (NOT in repo) |
| Dead `.wp-chip-av*` family replaced by `.island .wp-call-dock .wp-call-avatar`; old `.controls/.call-state/.target/.incoming` rules deleted; reduced-motion selector fixed                                                                                                                                                                           | grep clean                                                                                            |
| `wp-incoming` takeover banner (fixed, z 95, safe-area, 56px avatar, filled accept, quiet reject, queue slots) + `html.wp-incoming-focus` dim rule (header, rail, tabs, nav, island chrome) + toasts shifted                                                                                                                                          | B0 "documented behaviours now exist"                                                                  |
| `types/island.d.ts`: 6 new ids; `docs/dom-contract.md`: ids fenced + "Call-surface class vocabulary" section                                                                                                                                                                                                                                         | tsc clean (per subagent run)                                                                          |
| CHANGELOG `[Unreleased]` Added + Changed entries                                                                                                                                                                                                                                                                                                     | committed by daemon                                                                                   |
| mic.js REAL DEFECT fixed (subagent B): factory replaced the whole constraints object (flipped `video:true` to false, passed null with no stored pick) -> now spreads caller constraints and overrides only `audio`                                                                                                                                   | `mic.test.mjs` 5 new specs green                                                                      |
| ring-names / ring-queue re-pinned; audioout 3 new specs for `initMicrophoneInput`                                                                                                                                                                                                                                                                    | green                                                                                                 |

## b) Partially done

- **Island specs: 379 tests, 362 pass, 17 fail** (all in `calls.test.mjs` 2,
  `calls-title.test.mjs` 3, `dock.test.mjs` 5, `calls-transcribe.test.mjs` 6,
  `transfer-row.test.mjs` 1). Root cause for all but one: specs build a FAKE
  card by hand whose nodes lack `setAttribute`, so `callKey` throws. The
  assigned subagent hit the z.ai 5-hour usage limit (resets 17:16) before
  writing anything; `callui.test.mjs` does not exist yet.
- **Visual verification**: only `desktop-cards.png` exists (`/tmp/shots`, not
  in the repo). The incoming/devices/mobile shots did not run: my throwaway
  driver script `/tmp/call-surface-shot.py` has a wrong `execute_script`
  wrapper for the async incoming step ("Unexpected token 'const'"). One-line
  fix, not done.
- **Go gates**: `internal/web/...` green; `internal/server` and
  `internal/server/{api,hooks}` red ONLY through the foreign `cqrs.Domain`
  panic (not this session's change, left untouched per fix-forward).

## c) Not started

`nix fmt` on the touched JS/CSS (oxfmt/prettier may reflow my CSS); full
`go test ./...` on a healed tree; smoke script; `ui-capture.py` before/after
sets (1280x900 + 390x844, both themes, ringing shot); `scripts/ci-verdict.sh`;
AGENTS.md rule update (the "Island honesty"/DOM bullets still describe the
old class names); stack browser E2E; B7 ended card; B8 mobile pass; transfer
typeahead; RFC 2833 investigation; Track A1-A4; go-appkit re-rule.

## d) Totally fucked up

- **The subagent split was wrong-footed by the usage limit**: I put the
  largest, hardest spec re-pin (five files, fixture rebuild) on one flash
  subagent and it died with zero output. Two hours of wall clock produced
  nothing on that half. Fallback should have been immediate (do it myself or
  retry on the session model), and I did not notice the failure until the
  report arrived.
- **Pushed tip is still the half-built surface** (`1bd382d9`: markup + JS,
  no CSS). I did not push the heal because the spec suite and the Go suite
  are not green yet. Anyone deploying main right now gets an unstyled call
  card. That state has now lasted ~3 hours longer than necessary.
- **A concurrent session broke the Go suite at 07:02**
  (`internal/cqrs/domain.go`: `reflect.Append(field, reflect.ValueOf(d).FieldByName(name))`
  appends a SLICE as one element; needs `reflect.AppendSlice`). Every test
  that calls `cqrs.NewCoreSystem` panics. Not mine, not fixed (fix-forward
  protocol), but it masks my Go verdict and theirs.

## e) What I forgot / could have done better

1. Forgot to verify the subagent was alive before building my own tooling.
2. Forgot `nix fmt` before any gate claim (CSS formatting unverified).
3. Wrote a bespoke screenshot driver instead of extending the existing
   `ui-capture.py` matrix (the plan's process fence names that harness). It
   also had three wrapper bugs before producing one PNG.
4. Did not check the daemon's commits against my intent: 28 files changed
   since `9fc05fc1`, some from the other session; no narrative commit exists
   for this phase (all `chore: auto-commit`).
5. The dim rule uses `#tab-content` and `.wp-nav` selectors chosen from
   memory of line numbers; not yet proven by a screenshot.
6. The `.wp-incoming` fixed banner sits inside `.wp-main-col` (a size
   container); `#toasts` proves fixed works there, but that is an inference,
   not a measurement.

## f) Next (ordered)

1. ~~Fix `/tmp/call-surface-shot.py` incoming step; shoot desktop+mobile,
   light+dark; LOOK at the four PNGs;~~ → done 2026-12-02 17:40 — four
   viewports/themes shot with the real `callui.js` builders; the shots
   caught three defects (JS `incoming-slot` vs CSS `wp-incoming-slot`,
   a dock row that stretched the island to 470px on mobile, truncated key
   labels), all fixed. Still open: move the driver into
   `scripts/ui-capture.py` as real surfaces (ringing, established, devices).
2. ~~Re-pin the 17 specs (calls, calls-title, dock, calls-transcribe,
   transfer-row): rebuild fake-card fixtures on the helpers' real element
   factory; labels via `.wp-call-key-label`; hold via `aria-pressed`.~~ →
   done 2026-12-02 — `helpers.mjs` `makeCallCard` is the one fixture;
   island suite 386/386.
3. ~~Write `callui.test.mjs` (hash/label parity with `views/helpers_test.go`).~~ →
   done 2026-12-02 — `callui.test.mjs`, 8 specs (hue vectors worked from
   helpers.go's arithmetic, label rules, key structure, pressed, relabel,
   the blank-sheet fallback).
4. ~~`nix fmt`; `nix develop -c tsc -p . --noEmit`; full island suite green.~~ →
   done 2026-12-02 — fmt canonical, tsc clean, 386/386.
5. ~~Re-run `go test ./...` once the foreign `cqrs.Domain` panic is healed;
   if it still stands, file the tracker issue per fix-forward.~~ → done
   2026-12-02 — the concurrent train healed it; `go test ./...` rc=0.
6. `scripts/whitespace-drift.sh`; push; `scripts/ci-verdict.sh <sha>` to green.
7. ~~Smoke (`scripts/webphone-smoke.py --bin /tmp/webphone-bin`).~~ → done 2026-12-03 — `scripts/webphone-smoke.py`: 92 passed, 0 failed, every scenario green.
8. Stack browser E2E on the new markup (pin sites grepped: none in Go/py for
   the renamed classes; `ui-capture.py:302` `#incoming-call` unchanged).
9. ~~AGENTS.md: update the island bullets to the `wp-call-*` vocabulary, the
   icon sheet, the Popover panel, and the real dim rule.~~ → done
   2026-12-02 — the "call surface speaks the shell's grammar" bullet.
10. B7: composed ended card (duration, reason, disposition chips, note,
    Summarize, Close in one summary block).
11. ~~B8: mobile pass at 390x844 (thumbs, island above the bottom bar).~~ → done 2026-12-03 for the layout half (all call-state surfaces shot at 390x844, header overflow fixed); the typeahead and RFC 2833 halves stay open as rows 12 and 13.
12. Transfer destination typeahead on `.transfer-dest`.
13. RFC 2833 `telephone-event` investigation against the stack's FreeSWITCH.
14. Upstream ask: templ-components icons lacks play/pause/hangup/keypad.
15. Upstream ask: cqrs-lint/other? no. Keep to the icons ask.
16. ~~Kill the dev binary on :18102 (background shell `692`).~~ → done
    2026-12-02 — killed after the last shot.
17. TODO_LIST rows for B7/B8/Track A with `docs-gates --pre-flight`.
18. Docs: mark plan §5 answers once the owner rules. **→ routed — TODO_LIST row "Plan §5 owner answers" (number-first plan), harvested 2026-12-19**
19. ~~Track A1: `numbers` config, `authmap.LineByDID`, refusals, deprecation WARN.~~ → done 2026-12-03 — `domain.NumberIndex` + `config.resolveUserNumbers` (commits 2a05921c and later); the reverse index lives in domain because the classic login lane runs with the identity layer off.
20. ~~Track A1: NixOS typed fronts (`passkey.nix`, `oauth2.nix`) iterate numbers.~~ → done 2026-12-03 — `package/lib.nix` `lineExtensions`; the module check case `passkey-numbers-resolve` pins it (mutation-proven).
21. ~~Track A2: whoami/Settings/switcher/admin/login label/dial placeholder/i18n.~~ → done 2026-12-03 — commits dcc4add6 and bc5515a1; `TestLoginAcceptsTheLineNumber` and `TestSettingsAccount…` pin it.
22. ~~Track A2: regen openapi golden + wire fixtures (`webphone contracts`).~~ → done 2026-12-03 — openapi golden regenerated for the login request description; the hooks contract is unchanged, so no wire fixture moved.
23. ~~Track A3: admin "FreeSWITCH lines" table.~~ → done 2026-12-03 — `wp-admin-fs-lines` table, pinned in `TestAdminUserRowsLabelOwnedLines`.
24. Track A4: pbx-artmann migration + gates-contract pin.
25. go-appkit re-rule (`v0.13.1` lowered the go floor; #59-#61 closed).
26. audit-red-watch filing defect (plan §6).
27. ~~Consider making `TestIslandGenericSelectorsAreScoped` also assert the~~ → done 2026-12-03 — the icon-sheet test pins every name `calls.js` asks for.
    icon sheet carries every name `calls.js` asks for (today `play`/`pause`
    were missing and nothing caught it).
28. ~~`island-lint` run inside `nix flake check` (not yet executed).~~ → done 2026-12-03 — `nix build .#checks.x86_64-linux.island-lint` rc 0.
29. ~~Dark-theme contrast check for `.wp-call-key-face` in both themes.~~ → done 2026-12-03 — both themes shot and inspected (call-keypad, light and dark).
30. ~~Verify `.wp-incoming` z-order against the palette (`z-index: 200`) and~~ → done 2026-12-03 — the 390x844 incoming shot shows the takeover above the bottom bar.
    the bottom bar (90) on a real 390px shot.
31. Stop the dock chip from carrying a 22px avatar with two-letter label at
    AA (the old comment warned); measure.

## g) Questions for the owner

1. **Push policy while red**: should I push the CSS heal to `main` now
   (unstyled tip becomes styled, with 17 known-red island specs that CI's
   `island-js` gate will show), or hold until specs are green? Default if
   unanswered: hold.
2. **Keypad default**: closed (current; one tap to open inside the card) or
   open on every established call?
3. **State colours**: the state dot uses `--warn` (amber) for held and
   `--danger` (coral) for End; is that within "green is the brand", or must
   held/End also be green-toned?
