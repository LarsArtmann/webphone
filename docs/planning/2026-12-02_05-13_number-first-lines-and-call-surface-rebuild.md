# Number-first lines and the call-surface rebuild

**Status:** PLAN (owner direction 2026-12-02, ~05:00; nothing executed yet) · **Author:** session with the owner's two rulings below · **Scope:** webphone (both tracks) + pbx-artmann (track A's config migration)

## 0. Owner rulings this plan executes

| Ruling (2026-12-02)                                                                                                              | Consequence                                                                                                                          |
| -------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| "Get rid of extensions as much as possible; map it internally and in some small part of the admin dashboard to FreeSWITCH."      | Track A: the phone number becomes the declared and displayed identity; the extension survives as an opaque handle plus one admin table. |
| "Ownership should be declared as phone numbers" (`auth.users` carries numbers, not extension strings).                            | Track A changes the config shape, not just the copy.                                                                                  |
| Call surface: unhappy with look, ring experience, in-call controls, audio handling, "especially the disconnected feel of sip.js from the rest of the app". | Track B: the call surface is rebuilt as a first-class shell citizen, not restyled.                                                  |

Standing fences that bound both tracks: the green accent, the system type stack, the strict CSP, the never-unloaded island, the DOM contract, the owner's-eyes acceptance test (`2026-11-11_15-11_ui-ux-destination.md`).

## 1. What is true today (measured 2026-12-02, HEAD `9ed31c23`)

### 1.1 Extensions

- The owned-identity type already exists: `authmap.Line{Extension, DID}` with ONE fallback rule (`Line.Display()`: DID when declared, else the bare extension). There is NO number-to-extension lookup anywhere; the only direction is `identities: extension -> DID`.
- The extension is still PRIMARY on the header whoami (`1001 · +49…`) and rides along on: Settings "My account" (` · 1001`), the admin line chips, admin CDR owner cells and the cross-owner lists, the island switcher labels (`DID · extension`), the login form ("Extension"), the dial placeholder ("Number or extension"), three tab subtitles, the export filename.
- The wire carries it as a typed field (`lines[{extension, did}]`, `SwitchRequest.extension`, `LoginRequest.extension`), pinned by the openapi golden, the two session wire fixtures, `types/island.d.ts`, and roughly ten Go test files.
- Every store, hub, service and session row is keyed on the extension. That is plumbing and it stays.

### 1.2 Call surface

- The island SHARES the token palette with the tabs but not the vocabulary. The call card is built by `document.createElement` in `calls.js:606-730` from island-only generic classes (`.call-card`, `.controls`, `button.ghost/.danger/.small`); it reuses none of the shell's components (`.wp-panel-head`, `.wp-icon-btn`, `.wp-chip`, `.wp-avatar`). Every control is a text-only pill.
- Defects found while mapping: the transfer row and the ended-call reason line have no CSS at all; `html.wp-incoming-focus` is set and tested but no rule selects it, so the documented "shell dims while ringing" does nothing; the incoming-call box sits BELOW the call list and the keypad in DOM order; a single-call card shows a raw number string with no name, avatar or direction.
- Audio: speaker picker only (no microphone picker anywhere), a bare `input[type=range]` volume slider inside the controls row, ring tone from oscillators with a known Chrome autoplay gesture trap (the 2026-11-19 missed call).
- Protocol: DTMF rides SIP INFO; hold is a hand-rolled re-INVITE because `invite()` resolves on send, not on 200 OK; 180 Ringing is not surfaced ("ringing" covers the whole setup window).
- sip.js itself: every complaint recorded in the tree (hanging `reconnect()`, hanging `stop()`, `invite()` resolving early, no INVITE timeout, no `stateChange` on re-register) is already worked around by the bounded watchdog. The library is not what looks or feels wrong; the surface built on it is.

## 2. Track A: number-first lines

### 2.1 Design

1. **Declaration is a number.** `auth.users.<email>` grows `numbers: ["+49 …"]`; `extensions` is accepted with a deprecation WARN for one release, then rejected (the unknown-key WARN lane owns the alarm afterwards).
2. **ONE reverse lookup.** `authmap.Ownership` gains `LineByDID(did) (Line, bool)`, built from `identities` at `authmap.New`. A declared number with no identity row, or one DID on two extensions, refuses the boot (`authmap.identity.*` codes, registered in the same commit).
3. **The wire does not change shape.** `extension` stays on `SessionLine`, `SwitchRequest` and `LoginRequest` as an opaque handle the client passes back unread. Renaming it buys nothing and breaks the Android shell's vendored fixtures. The extension is no longer RENDERED anywhere outside admin.
4. **User-facing surfaces show the number.** Header whoami, Settings "My account", the island switcher, admin line chips, admin CDR owner cells and the cross-owner lists all render `Line.Display()` with the extension suffix removed; lines with no DID keep the ONE fallback (bare extension) because FreeSWITCH-only lines exist.
5. **Login lane.** The break-glass form field becomes "Phone number" and accepts a number OR an extension, resolved through `LineByDID` before the directory check. The id stays `extension` (DOM contract + library pins), only the label and the resolver change.
6. **Admin gets the one mapping table.** A small "FreeSWITCH lines" section on `/admin`: number, PBX extension, owner, password file present. Nothing else in the product names an extension.
7. **Copy.** Dial placeholder "Number"; the three "for your extension" subtitles become "for your line"; export filename uses the number (slugged) with the extension fallback.
8. **pbx-artmann** moves `hosts/pbx/default.nix` to `numbers` and the webphone NixOS module's typed fronts (`passkey.nix`, `oauth2.nix`) iterate `numbers` and resolve through the identities map at eval time; `tests/gates-contract.nix` pins the owner row by number.

### 2.2 Phases

| Phase | Scope                                                                                                                                                                                                                                                                                                                  | Acceptance                                                                                                                                                                                       |
| ----- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| A1    | `authmap`: `numbers` config shape, `LineByDID`, duplicate/missing-DID rejection, deprecation WARN for `extensions`. Config + NixOS module typed fronts.                                                                                                                                                                 | Unit pins for the lookup and both refusals; `config.auth.users` validation messages name numbers; module eval still byte-equal for the migrated config.                                        |
| A2    | Surfaces: whoami, Settings, switcher, admin chips and lists, login label, dial placeholder, i18n, export name. Regenerate the openapi golden and the two wire fixtures ONLY for changed `doc:` descriptions.                                                                                                           | `rg` over served HTML and island strings shows no bare-extension rendering outside `/admin` for a DID-bearing line; `account_test`, `admin_test`, `session-switch.test.mjs` re-pinned to numbers. |
| A3    | Admin "FreeSWITCH lines" table.                                                                                                                                                                                                                                                                                        | Admin test pins the table; non-admins and admin-off deployments stay byte-identical.                                                                                                            |
| A4    | pbx-artmann train: `numbers` in the host config, gates-contract pin, push, deploy, verify the two logins land on the same extensions as before.                                                                                                                                                                        | Live `/admin` mapping shows `+49… -> 1000 (lars)` and `1001 (hikaru)`; whoami shows numbers only.                                                                                                 |

Order fence (AGENTS "Tri-repo integration rules"): A1-A3 land and ship in webphone first (the old `extensions` shape still boots); pbx-artmann migrates on the next stack lock bump; A4 closes it.

### 2.3 Explicitly NOT in scope

Re-keying stores, hubs, session rows or SSE on the number. The extension is FreeSWITCH's registration identity; making it invisible is the goal, deleting it is impossible.

## 3. Track B: the call surface

### 3.1 The diagnosis behind "disconnected"

The island feels foreign because it speaks a different component language and lives by different rules: its own class vocabulary, text-pill buttons where the tabs use icon buttons and chips, an incoming-call box that is just another block in the column, and a dead dim-the-shell hook. sip.js is invisible to that; swapping the library would change none of it. Recommendation: keep sip.js 0.21.2, rebuild the presentation. The JsSIP fallback stays where it is, behind its named triggers.

### 3.2 Destination

| #          | Piece                                                                                                                                                                                                                                           | What changes                                                                                                                                                                                                                                                                              |
| ---------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| B1         | Shared vocabulary                                                                                                                                                                                                                               | The call card adopts the shell's components (panel head, icon buttons, chips, avatars); island generic classes rename to `wp-call-*`. The island still never unloads; only the vocabulary unifies. `TestIslandGenericSelectorsAreScoped` is re-pinned to the new names.               |
| B2         | Call card                                                                                                                                                                                                                                       | Header: avatar + contact name (the existing live-context/contact resolution) + formatted number + direction glyph; state line with a real timer. Primary controls as icon buttons with labels: Mute, Keypad, Transfer, Hold, End (filled danger). The volume slider leaves the row. Ringing distinguishes "Calling" from "Ringing" (`onProgress`). |
| B3         | Incoming call                                                                                                                                                                                                                                  | A takeover, not a block: document-level call banner above everything (so mobile's bottom bar cannot cover it), large avatar and name, a big filled Accept and a quiet Reject; the shell dims for real (`wp-incoming-focus` gets its CSS); queued callers become chips. The gesture-unlock trap gets an explicit design answer. |
| B4         | Audio                                                                                                                                                                                                                                           | One "Devices" popover: microphone picker (new), speaker picker, ring output, the existing self-test; choices persist per device.                                                                                                                                                          |
| B5         | Keypad + DTMF                                                                                                                                                                                                                                  | Keypad opens as an in-card sheet whenever a call is up (not a separate block below the list). Investigate RFC 2833 `telephone-event` against the stack's FreeSWITCH; SIP INFO stays the fallback.                                                                                        |
| B6         | Transfer                                                                                                                                                                                                                                      | A styled destination row with the existing typeahead and a Blind/Attended segmented choice; the NOTIFY verdict renders in the state line.                                                                                                                                                |
| B7         | Ended card                                                                                                                                                                                                                                     | One composed summary: duration, reason, disposition chips, the note editor, Summarize, Close.                                                                                                                                                                                            |
| B8         | Mobile                                                                                                                                                                                                                                          | The call surface owns the island area above the bottom bar at 390x844; incoming takeover and controls sized for thumbs.                                                                                                                                                                 |

### 3.3 Process fences

- Before B1: load the frontend-design and design-to-code skills; the 2026-11-11 destination file is the design authority.
- Before/after `ui-capture.py` sets (desktop + mobile, both themes) with the five-second test: a stranger points at the difference.
- Served-markup changes owe a fresh stack browser E2E (`tests/browser-e2e.py`); grep the three pin sites (Go tests, `webphone-smoke.py`, the stack E2E) first. The DOM contract ids stay; new ids join `docs/dom-contract.md`.
- `wp-incoming-focus` is a behavior fix on its own and can ship ahead of the rest.

### 3.4 Phases

| Phase | Scope                                                | Acceptance                                                                                     |
| ----- | ---------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| B0    | Fix the dead hooks: incoming dim CSS, transfer row, reason line. | The documented behaviors exist; capture shows the three fixes.                                  |
| B1-B2 | Vocabulary + call card.                              | Owner's-eyes pass on the card in every state.                                                  |
| B3    | Incoming takeover + gesture-unlock answer.           | A ringing tab is unmistakable on desktop and mobile; no silent-ring regression (island specs). |
| B4-B6 | Devices, keypad, transfer.                           | Each control usable without reading docs; E2E green.                                           |
| B7-B8 | Ended card + mobile pass.                            | 390x844 capture set passes.                                                                    |

## 4. Recommended order and why

Track B first, Track A right behind it. The call surface is the owner's sharpest pain and B0 is shippable in hours; Track A's A1-A3 touch auth config and earn their own train. They overlap only in `session.js` (switcher labels) and `ui.js` (`whoamiLine`): whoever lands second re-reads those files.

## 5. Open questions (owner)

1. Should a line WITHOUT a DID still be able to log in by number? (Plan assumes: no, those lines keep the extension fallback in the ONE place it is still shown.)
2. Incoming takeover on mobile: full-screen sheet over the whole app, or a banner above the bottom bar? (Plan assumes banner; full-screen is the Android-shell answer.)
3. Is the admin mapping table enough FreeSWITCH visibility, or does it want live registration state per extension?

## 6. Out of band, found while writing this plan

`audit-red-watch` has failed every run since 2026-12-01 ~22:28 and filed no tracker issue. The replay is red on exactly one claim: `docs/review/libs/go-appkit.md` asserts upstream latest `v0.13.0`; upstream is at `v0.13.1` (2026-11-24), which lowered the go directive to `go 1.27` (removing the "cannot build on our floor" wall) and whose tree shows issues #59/#60/#61 closed. That report's NO-GO premises moved: it needs a re-rule, not a claim patch. The watcher's failure to file is a second, separate defect.
