<!-- check-rows:ledger -->

# Call-surface rebuild, mid-flight: what landed, what is broken, what is next

**Status:** STATUS (snapshot, claims verified as of 06:26) · **Author:** session executing the 2026-12-02 two-ruling plan (`docs/planning/2026-12-02_05-13_number-first-lines-and-call-surface-rebuild.md`) · **Scope:** webphone only (Track B, phases B0-B8); Track A (number-first) untouched; pbx-artmann untouched.

> READ THIS FIRST: the working tree is CLEAN because the auto-commit daemon
> committed every in-flight edit of this session as it was written. The
> call surface is on `main` in a HALF-REBUILT state: JS and markup moved to
> the new vocabulary, the stylesheet did not follow, and the island specs are
> RED. Details in §d. Nothing in this report was verified by a green gate.

## a) Fully done

Nothing is fully done in the sense of "shipped and verified". The following
pieces are WRITTEN and committed, and are complete in themselves (they do
what they say; nothing downstream of them is verified yet):

| Piece                    | Where                                                                                                                                                           | What it is                                                                                                                                                                                                                                                                        |
| ------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Plan document            | `docs/planning/2026-12-02_05-13_number-first-lines-and-call-surface-rebuild.md`                                                                                 | The two-track plan (committed at session start)                                                                                                                                                                                                                                   |
| Component module         | `internal/web/assets/island/app/callui.js` (NEW)                                                                                                                | `callIcon` (clones glyphs from a server-rendered sheet), `avatarHueClass` + `avatarLabel` (ports of `views/helpers.go`), `callerIdentity`, `callerAvatar` (shell `.wp-avatar wp-av-h<N>`), `callKey` (icon key with label), `setPressed`, `relabelKey`                            |
| Icon sheet               | `views/phone.templ` `#wp-call-icons`                                                                                                                            | One hidden sheet: `icons.Phone`, `icons.Microphone`, `icons.Close`, `icons.ArrowRight` from templ-components; `keypad` + `speaker` drawn by hand in the same stroke grammar                                                                                                       |
| Incoming takeover markup | `views/phone.templ` `#incoming-call`                                                                                                                            | `wp-incoming`, avatar slot `.wp-incoming-avatar`, icon Accept/Reject keys (pinned ids `incoming-call`, `incoming-from`, `accept-btn`, `reject-btn`, `incoming-queue` unchanged)                                                                                                   |
| Devices popover markup   | `views/phone.templ` `#wp-devices`                                                                                                                               | Native Popover API (`popovertarget` + `popover="auto"`, the templ-components Popover idiom, without its inline positioning script); holds `#audio-out-wrap`/`#audio-output` (moved), new `#wp-mic-wrap`/`#wp-mic-input`, note `#wp-devices-note`, and the moved `#wp-devtest-btn` |
| i18n keys                | `island/app/i18n.js`                                                                                                                                            | en + de: `keypad`, `devicesLabel`, `microphone`, `callDialing`, `callProgress`, `directionOut`, `directionIn`, `micAppliesNext`                                                                                                                                                   |
| Calling vs Ringing       | `calls.js` (`liveStateLine`, `onProgress` delegate, `entry.direction`, `entry.progress`), `types/island.d.ts` (`"calling"` dock state, `direction`, `progress`) | Outbound setup reads "Calling" until a 180 arrives, then "Ringing"; an accepted inbound call reads "Ringing" until media                                                                                                                                                          |
| Call card builder        | `calls.js` `addCallCard`                                                                                                                                        | Rebuilt: head (avatar, name over number, direction glyph), state line, five `callKey`s (mute, keypad, transfer, hold, end), sheet slot `.wp-call-sheet`, footer `.wp-call-foot` with the volume slider, captions strip and transcript hooks unchanged                             |
| Keypad as sheet          | `calls.js` (`keypadOpen`, `sheetOf`, `toggleKeypad`, `renderCalls`)                                                                                             | `#keypad` is MOVED into the focused card while open and returned to `#calls` hidden otherwise; one tool at a time with the transfer row                                                                                                                                           |
| Transfer row             | `calls.js` `toggleTransferRow`                                                                                                                                  | Labelled input, `wp-mini wp-primary` blind, `wp-mini` attended, rendered into the sheet                                                                                                                                                                                           |
| Ringing queue chips      | `ui.js` `renderIncomingSlots`                                                                                                                                   | Slots carry avatar + caller + icon answer/reject keys                                                                                                                                                                                                                             |
| Takeover avatar          | `ui.js` `renderIncomingAvatar`                                                                                                                                  | Slot 1 avatar filled from the same identity rule as the card                                                                                                                                                                                                                      |
| Microphone picker        | `audioout.js` `initMicrophoneInput`, `mic.js` `micConstraints`, `main.js`                                                                                       | Persisted pick (`wp-mic`) rides every acquisition; applies from the next call; warm stream released on change; the note shows only while a call is live                                                                                                                           |
| Inventories              | (session notes, not files)                                                                                                                                      | extension-visibility map, island current-state map, templ-components v1.27.2 surface, island pin sites                                                                                                                                                                            |

## b) Partially done

| Piece                       | State                               | What is missing                                                                                                                                                                                                                                         |
| --------------------------- | ----------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| B1 vocabulary               | JS + markup renamed; CSS not        | `app.css` still styles `.island .controls`, `.island .incoming`, `.incoming-slot`, `.call-state`, `.target`, `.wp-chip-av` (now dead) and has NO rules for any `wp-call-*` class. Reduced-motion rule at `app.css:3108` still names `.island .incoming` |
| B2 call card                | Builder done                        | No CSS; `relabelKey` reads label text from `.wp-call-key-label` but ~10 island specs still assert `holdBtn.textContent`                                                                                                                                 |
| B3 incoming takeover        | Markup + JS done                    | No CSS (it is still an inline block in the column, not a fixed banner); `html.wp-incoming-focus` STILL has no rule (B0 not done); `ring-queue.test.mjs:218` asserts `className === "danger"`                                                            |
| B4 devices                  | Both pickers done                   | No CSS for `.wp-call-popover`; anchor positioning not written; `audioout` tests not extended for the mic half                                                                                                                                           |
| B5 keypad sheet             | Logic done                          | No CSS; keypad visibility assertions in `calls.test.mjs` (~line 404) and `dock.test.mjs` not re-pinned                                                                                                                                                  |
| B6 transfer                 | Builder done                        | No CSS; `transfer-row.test.mjs` "Escape closes" fails (the test's escape handler lookup); no typeahead on the transfer input; RFC 2833 not investigated                                                                                                 |
| B7 ended card               | Untouched beyond hook compatibility | The morph works against `.wp-call-controls`; no composed summary, no CSS for note/disposition/summarize rows                                                                                                                                            |
| B8 mobile                   | Not started                         | No 390x844 pass                                                                                                                                                                                                                                         |
| `wp-devtest-btn` relocation | Markup moved                        | Not checked against `selftest.js` or the smoke script                                                                                                                                                                                                   |

## c) Not started

- B0 as its own shippable step (dead-hook CSS). The hooks are identified, the CSS is not written.
- All stylesheet work for B1-B8.
- Every test update: island specs, `server_test.go` pins (`TestAppStylesheetCarriesTheIslandRules` still passes only because `.island .card` was kept), `docs/dom-contract.md` (new ids `wp-call-icons`, `wp-devices`, `wp-devices-btn`, `wp-devices-note`, `wp-mic-wrap`, `wp-mic-input`; renamed classes at lines 258, 295, 325).
- `scripts/build-tw-css.sh` / `nix fmt` / `tsc` / `go test` / smoke / `ui-capture.py` before-after set / stack browser E2E.
- CHANGELOG `[Unreleased]` line; AGENTS.md rule updates (icon sheet, sheet-mounting keypad, popover, `wp-incoming-focus` now real).
- Track A in full: A1 (`numbers` config, `LineByDID`, NixOS typed fronts), A2 (strip extension rendering, golden + fixtures), A3 (admin FreeSWITCH lines table), A4 (pbx-artmann migration).
- The three owner questions in plan §5 (assumed answers in force: DID-less lines keep the fallback; mobile incoming = banner; admin table without live registration state).

## d) Totally fucked up

1. **A half-rebuilt call surface is on `main`.** The daemon committed the in-flight edits in at least six `chore: auto-commit` commits (`ebe925e4` … `4d0f9230`) while I was still editing. At snapshot time `origin/main` was `54c192f7` (three commits behind local HEAD), so the JS/markup half is ALREADY PUSHED. On that tip: the call card, the incoming banner and the transfer row render UNSTYLED (old selectors dead, new ones undefined), `#keypad` is hidden until the Keypad key is tapped, and the island spec suite is red. This is the AGENTS "stage + commit per task in the SAME call as its verification" lesson, violated in the other direction: I edited across ~10 files over an hour without a green checkpoint, so the daemon published the midpoint.
2. **Island specs: 51 failing lines in the run output** (spec-level count not yet distilled; failures cluster in `calls-title`, `calls`, `calls-summary`, `calls-transcribe`, `dock`, `mic`, `ring-names`, `ring-queue`, `transfer-row`). Two causes: (i) expected re-pins (label text moved into `.wp-call-key-label`, `data-state` "calling" before 180, slot row shape, transfer row shape); (ii) possibly REAL defects in my new code that I have not triaged. Example: `transfer-row.test.mjs:44` "Escape closes the transfer row" throws `Cannot read properties of undefined (reading 'forEach')` and I have not yet looked at whether that is the test or `toggleTransferRow`.
3. **CSS was written last, by plan, and the daemon made that plan dangerous.** The correct order for this repo was CSS + JS + tests per phase, checkpointed; I did JS for all phases first.
4. The `mic.js` change alters EVERY audio acquisition path (`micConstraints()` in `warmMic` and in `micMediaStreamFactory` when `constraints.audio === true`). One mic spec fails ("factory falls back to getUserMedia for video and keeps the warm stream"). This is on a pushed tip. It is un-verified against a real call.
5. Process wastes this session: three failed heredoc/python attempts on `phone.templ` (tab-indent mismatches), one scratch file overwritten under a stale read, and `rm -f` blocked by the guard (nothing lost; scratch files `/tmp/phone_templ_edit.py`, `/tmp/phone_templ_edit2.py`, `/tmp/calls_edit.py`, `/tmp/island-tests.txt` remain).

## e) What we should improve

- **Order of work in a daemon-driven repo:** one phase = markup + JS + CSS + test re-pins + green node run, THEN move on. Never a JS sweep across five phases.
- **Keep `.call-card` and the button keys (`primary/ghost/danger/small`)**: I decided mid-session NOT to rename them (15+ pin sites, zero visible change; the keys are the documented phone-hardware idiom). The plan's B1 wording should be narrowed to what was actually renamed (`controls` → `wp-call-controls`, `call-state` → `wp-call-state`, `target` → `wp-call-target`, `incoming` → `wp-incoming`, `incoming-slot` → `wp-incoming-slot`).
- **templ-components integration is thinner than "well integrated" asks for.** What exists: icons cloned from the library's rendered SVGs, the shell avatar grammar, the Popover API idiom. What was declined and why: `display.Popover` itself renders an inline positioning script (no nonce on the shell page) and Tailwind gray classes that fight the green tokens (the `login.css` lesson); `display.Avatar`/`Badge` are server components and cannot be built from island JS. An upstream ask for the missing glyphs (speaker, keypad, hangup, transfer, play, pause) would remove the two hand-drawn icons.
- **Two icon gaps in my own sheet:** I passed `"play"` and `"pause"` to `relabelKey` for the hold key but never added them to `#wp-call-icons`. Until added, the hold key loses its glyph on the first render.
- **Type check never run** on `callui.js` / `calls.js` / `audioout.js` / `mic.js` under `tsc -p . --noEmit`.
- **`announceCallState`** still announces on the "ringing" transition only; with "calling" in front, an outbound call is silent until 180. Decide whether "Calling" should announce.
- **Honest scope statement for the owner:** the visible result so far is ZERO (unstyled, in fact worse than before on the pushed tip). The owner's-eyes test has not been run once.

## f) Next (ordered so the red tip heals first)

1. Triage the 51 failing spec lines: separate expected re-pins from real defects; fix the real ones.
2. Add `play` + `pause` glyphs to `#wp-call-icons` (or drop the hold glyph swap).
3. Write the island CSS for every `wp-call-*` class (card head, keys, sheet, foot, transfer, text tools, dock chip avatar, popover) and DELETE the dead `.wp-chip-av` block, `.island .controls`, `.call-state`, `.target` rules.
4. Write the `wp-incoming` takeover CSS (fixed top banner, safe-area, large avatar, filled Accept, quiet Reject, queue chips) and fix `app.css:3108`.
5. Write the `html.wp-incoming-focus` dim rule (B0) and shift `#toasts` down while ringing.
6. Re-pin island specs: `calls.test.mjs` (hold/mute label reads, `data-state` "calling", keypad visibility), `ring-queue.test.mjs:218`, `ring-names`, `dock.test.mjs` (chip avatar class), `calls-title`, `calls-summary*`, `calls-transcribe`, `captions-off`, `mic` spec, `transfer-row`, `connection.test.mjs` (focus class assertions survive).
7. Add `callui.test.mjs`: hue/label parity with `helpers.go` (same seeds as the Go test), pressed state, relabel.
8. Add a Go parity test in `views` that renders the icon sheet and asserts every `data-icon` name the island requests exists (one list, both sides).
9. `nix develop -c tsc -p . --noEmit`; `nix fmt`; `nix build .#checks.x86_64-linux.format`.
10. `templ generate` with the pinned CLI; `go test ./internal/server/ -run 'TestServedPageHoldsTheDomContract|TestAppStylesheetCarriesTheIslandRules'`, then the full Go suite with `env -u GOEXPERIMENT`.
11. Update `docs/dom-contract.md` (new ids in Notes; renamed classes; `wp-call-key` shape; keypad lives inside the focused card while open).
12. Grep the three pin sites for the moved `#wp-devtest-btn` and `#audio-output` (smoke script, stack `tests/browser-e2e.py`).
13. `scripts/webphone-smoke.py` against a fresh binary; `ui-capture.py` before/after at 1280x900 and 390x844, both themes, including a RINGING shot.
14. CHANGELOG `[Unreleased]`; AGENTS.md rules for the sheet, the popover, the keypad mount.
15. Commit the healed state as ONE narrative commit message reference in the report (the daemon already owns the bytes); read the CI verdict with `scripts/ci-verdict.sh <sha>`.
16. B7: compose the ended card (duration, reason chip, note, disposition, summarize, close) once the base is green.
17. B8: mobile pass on the real capture set.
18. Transfer input typeahead (reuse `typeahead.js` ranking) and the RFC 2833 investigation against the stack.
19. Decide the Calling announcement.
20. File the upstream templ-components ask: phone glyphs (speaker, keypad, hangup, transfer, play, pause).
21. Track A1: `numbers` in `internal/config`, `LineByDID` in `authmap`, refusal codes, unit pins.
22. Track A1: NixOS typed fronts (`package/passkey.nix`, `package/oauth2.nix`) iterate `numbers`.
23. Track A2: strip extension rendering at the listed sites; regen the openapi golden and the two wire fixtures.
24. Track A2: re-pin `account_test`, `admin_test`, `session_switch_test`, `session-switch.test.mjs`.
25. Track A3: admin "FreeSWITCH lines" table.
26. Track A4: pbx-artmann `numbers` migration + `gates-contract.nix` pin (after webphone ships).
27. Re-rule `docs/review/libs/go-appkit.md` against upstream v0.13.1 (the standing `audit-red-watch` red).
28. Investigate why `audit-red-watch` files no tracker issue.
29. Island-lint: confirm `callui.js` adds no `no-unused-vars`/`no-console` findings.
30. Verify `TestIslandModulesMatchImportClosure` (callui.js is imported by calls.js and ui.js, both in the closure) and the `tsconfig` pin (`typecheck_pin_test.go` covers every served file).
31. Verify `.wp-avatar` inside `.island` is not restyled by an island bare-element rule (the scoping test) and reads correctly in dark + light.
32. Check the mobile bottom bar cannot cover the fixed banner at 390x844 (z-index 90 vs 95) and the toasts shift.
33. Check `enroll.templ` (it also uses `.island`) still renders with the renamed classes absent.
34. Confirm the devices popover fallback placement on a browser without CSS anchor positioning (UA default is centered; my fallback line is not written yet).
35. Confirm `micAppliesNext` wording with the owner (it is a UX promise about renegotiation).
36. Decide whether the Keypad should auto-open on establish for operators coming from the old always-visible keypad (persisted preference is the cheap answer).
37. `docs/status/INDEX.md` regen (`python3 scripts/status-index.py`) so this report is indexed.
38. Update the plan doc §3.2/§3.4 with the narrowed B1 scope and the Popover decision.
39. Run `scripts/docs-gates.sh --check` before pushing this report (markdown is dprint-owned in CI).
40. Status-report rot header: re-verify `origin/main` and the CI verdict before any release talk.

## g) Questions for the owner

1. **The pushed tip is mid-rebuild.** Should I heal forward on `main` (finish CSS + tests in the next session, the fix-forward protocol), or do you want the call-surface commits reverted first so production deploys stay on the pre-rebuild look? (I can do either; I did not revert because the commits are mine but already pushed.)
2. **Keypad default:** closed until the Keypad key is tapped (new), or open on connect as before? I picked closed; this is taste, not fact.
3. **Hold and mute tones:** when muted, the key face turns amber (`--warn`); when held, green (the brand). Is a non-green state color acceptable on the phone object, or must every on-state stay green?

## Verification ledger (as of 06:26)

| Gate                                                 | Result                                                                             |
| ---------------------------------------------------- | ---------------------------------------------------------------------------------- |
| Island specs (`node --test island-tests/*.test.mjs`) | RED, 51 failing lines in output, not triaged                                       |
| `tsc -p . --noEmit`                                  | NOT RUN                                                                            |
| Go tests                                             | NOT RUN                                                                            |
| `templ generate`                                     | NOT RUN since the phone.templ edit (committed `*_templ.go` is STALE vs the source) |
| `nix fmt` / format check                             | NOT RUN                                                                            |
| smoke / capture / E2E                                | NOT RUN                                                                            |
| `origin/main` at snapshot                            | `54c192f7` (JS/markup half pushed, CSS absent)                                     |
| Local HEAD                                           | `4d0f9230` (audioout + main wiring)                                                |
