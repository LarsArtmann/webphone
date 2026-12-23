# Unified dial pad train — status

> ARCHIVED 2026-12-21 (docs-health sweep): pre-drain verified (check-rows --strict + bare-rows green), harvested (the open forward rows live in TODO_LIST.md and ROADMAP.md), drained for cadence (82 unarchived vs the 76 pin)

> **Snapshot-rot header: claims verified as of 2026-12-20 16:58 CET.** Push/CI/test
> statements rot fastest; every "verified" below was re-run or re-read at that
> timestamp unless explicitly marked with an earlier time.

**Scope — what this report VERIFIED (16:58, HEAD `c03e7a3a`):**
`git rev-parse`/`git log`/`git status` (tree clean); rail test
`go test -run TestRailLeadsWithThePhoneEntry ./internal/web/views/` → **green now**
(was red ~04:50, issue #332); `node --check` on island `main.js` → OK;
keypad island specs → 8/8 on the current tree; my train files' diff since my
commit `906f26fb` re-read (the concurrent session refactored my backspace SVG
onto their new `templ drawnGlyph` helper — semantics intact);
`gh issue view 332` → **OPEN** although its root cause healed.
Earlier-in-session verification (03:00–04:15 window, binary
`~/.cache/webphone-unified-pad/webphone-bin`): island suite 443/443, Go suite
green, tsc green, island-lint/js/typecheck checks green, format authority green,
smoke battery all scenarios, workflow E2E 51/51, live chromium probe 7/7,
desktop ui-capture 44/44 pins — all re-runnable, not re-run at 16:58.

**Scope — what this report did NOT verify and why:** the mobile ui-capture run
(aborted 04:1x at `call-dock` on the then-red tree; not re-run — the shots dir
is wiped per run and the desktop evidence re-capture consumed the window);
`nix flake check` (heavy, skipped all session); the stack browser E2E (needs
the FreeSWITCH lab, owned by the stack repo — the AGENTS.md obligation for
served-markup changes is therefore UNDISCHARGED); buildflow's `nix-build` step
failure attribution beyond "package builds clean via `nix build .#webphone`";
tw.css/login.css freshness against the 23:17 app.css commit (advisory lane's
job, not re-run).

---

## a) FULLY DONE

1. **Diagnosis with live proof, not vibes** — pre-call the pad shipped `hidden`
   and its keys' only pre-call behavior was a "no active call" toast
   (chromium probe: `dest` empty after tap, toast observed). The critique that
   survived: the mode split. The critique I retracted: the `✱` glyph (2026-10-12
   ratified text-glyph set — it stays).
2. **One pad, two modes** — `#keypad` served visible; at home its keys compose
   `#dest` (input event dispatched → typeahead + dial hint re-render); moved
   into a focused call's sheet the same keys send DTMF. Mode is read from the
   DOM position (`keypadMode()` in the new `island/app/keypad.js`) — no second
   state flag to drift. `calls.js` renderCalls owns placement; the DTMF trail
   fades when the pad returns home.
3. **Honest keys** — long-press `0` (500 ms, pointer events) inserts `+` and
   suppresses the follow-up click; a released long-press that never clicked
   cannot swallow the next tap (fresh press clears the flag); `+` sublabel
   hidden in DTMF mode only; `contextmenu` prevented on all keys;
   `user-select: none; touch-action: manipulation`.
4. **Backspace** — `.wp-dial-back` in the dial row deletes one digit, no-ops
   honestly on an empty field (no input event fired), en/de aria-label parity
   (`dialBackspace`), hand-drawn feather-grammar SVG (no such icon ships in
   templ-components) — since refactored by the other session onto their
   `drawnGlyph` one-home helper.
5. **Typeahead click-away guard** — pad taps keep the suggestion list open
   (`typeahead.js` now treats `#keypad` as inside the dial-form's keep-open set).
6. **Test coverage** — new `island-tests/keypad.test.mjs` (8 specs: mode
   reading, compose+input-event, accumulation, backspace incl. empty no-op,
   long-press+suppress, cancelled-press, sheet-mode DTMF, renderCalls
   home-visible + trail fade). Full island suite 443/443 at train time.
7. **Contract + docs** — dom-contract.md § Notes (E2E placement rules for the
   two-mode pad), AGENTS.md DTMF + call-surface bullets, CHANGELOG
   `[Unreleased]` entry, narrative commit `906f26fb`.
8. **Gate battery** — tsc, island-lint/js/typecheck checks, format authority
   (`scripts/format-check.sh`), smoke battery, workflow E2E 51/51 (blocking CI
   job), templ regenerate + tw/login.css rebuild, all green at train time.
9. **Attribution done properly** — the mobile capture red and the Go-suite red
   were both proven NOT mine via a pre-train baseline binary (failed earlier
   and differently on the same surfaces); fix-forward protocol followed;
   tracker issue #332 filed with failing-surface inventory.
10. **The concurrent session raised my work** — my inline SVG became their
    `drawnGlyph` templ helper (one home for the stroke grammar), my test
    import was oxfmt'd; my semantics survived; 8/8 specs pass on their tree.

## b) PARTIALLY DONE

1. ~~**Mobile visual evidence** — the mobile run proved my island surfaces' pins~~ done — 2026-12-21 frame train, mobile 390x844 EN 46 and DE 44 shots rc 0 with the overflow pin and the lost-declaration probe on every surface
   ~~pass (it aborted at `call-dock`, i.e. after the phone-tab shots) but never~~
   ~~COMPLETED on any tree; the one completed capture is desktop-only.~~
2. **Buildflow** — full run 59/60; the two red steps (`test-race`, `nix-build`,
   transient family) were the since-healed rail break; `nix build .#webphone`
   clean. A full green buildflow on the current tree has NOT been produced.
3. **The pad's discoverability on desktop** — shipped always-visible (pillar 4,
   "the phone is an object"); the collapsed-behind-toggle alternative was
   designed, deferred as an owner call (§g Q1).
4. **Pre-call pinning** — the behavior is covered by unit specs + one-off live
   probes, but NONE of the three durable pin lanes (Go tests, smoke script,
   stack browser E2E) gained a pad-compose pin yet.

## c) NOT STARTED

1. Stack browser E2E re-run (the AGENTS.md obligation for served-markup
   changes) — blocked on the FS lab, never attempted.
2. Smoke scenario for pad compose (e.g. a `padcompose scenario`).
3. Screen-reader announcement of pad-composed digits (the input is deliberately
   not focused on tap; SR users hear nothing from pad taps).
4. Mouse-tap focus refinement (pointerType mouse → focus `#dest`, caret at end
   — seamless keyboard continuation on desktop).
5. `wp-tones` trail styling at home (only the in-sheet margin exists).
6. ~~Harvest of this report's §f into TODO_LIST (docs-health HARVEST, pre-flight~~ done — harvested 2026-12-21 into TODO_LIST (the dial pad train residue section) and ROADMAP (the 2026-12-21 raw ideas)
   ~~required) — pending per the skill's post-loop rule.~~
7. ~~lessons.md line for the /tmp-wipe recurrence (2026-12-20 ~04:07, second~~ done — docs/lessons.md, A scratch directory under /tmp is gone by morning (2026-12-20)
   ~~occurrence; docs/lessons.md was mid-flight dirty during my window).~~

## d) TOTALLY FUCKED UP

1. **Nothing in the shipped pad is fucked up** — all pins green, no known
   defect in the landed code. The fucked-up list is process damage:
2. **Evidence destroyed by my own tooling** — running the mobile capture after
   the desktop capture WIPED `ui-shots/` (the harness cleans the dir per run);
   a completed 44-shot evidence set was lost and had to be re-produced. Fully
   self-inflicted, fully avoidable (copy aside / run desktop last).
3. **Staged in /tmp after knowing the wipe class** — binaries, probe script and
   datadir all lived in /tmp; the 2026-12-20 ~04:07 wipe (second occurrence,
   first documented 2026-12-11) ate them mid-train and cost a 19-minute
   rebuild under host load. The ~/.cache rule existed; I applied it late.
4. **History fragmentation** — the auto-commit daemon split the implementation
   across ~8 `chore: auto-commit` commits; the code never got one narrative
   commit. I could have beaten the daemon with stage+commit-in-one-call per
   verified phase and didn't. History quality loss, not code loss.
5. **Main sat red for hours on the rail break (#332)** — theirs, not mine, but
   it sat between my two suite runs while I was running green gates; my
   attribution work (baseline binary, issue) was the right response, but a
   red main existed for most of my train's tail.

## e) WHAT WE SHOULD IMPROVE

1. **Probe-first discipline is cheap and always right** — the two live probes
   (pad visibility; baseline attribution) each overturned or hardened a
   reasoned conclusion within minutes. The cascade/`hidden` question alone
   would have produced a wrong design if reasoned instead of probed.
2. **Baseline attribution should share GOCACHE** — I over-applied the
   scratch-GOCACHE hygiene rule (it exists for concurrent WRITE races) to a
   read-only baseline build and paid 24 cold-cache minutes.
3. **Evidence hygiene** — capture runs that wipe their output dir need a
   "keep last N runs" mode (the `--track`/`--prune` lane exists for history;
   the flat-dir overwrite behavior bit me anyway).
4. **Pin lanes beat probes** — every behavior worth a live probe deserves a
   permanent pin in one of the three grep lanes; the pad compose behavior
   currently lives only in island specs + a transcript.
5. **A11y of custom keypads is a design input, not a follow-up** — pad taps
   bypass the OS keyboard by design; the SR announcement hole is a direct
   consequence and should be designed in (aria-live on the entry field),
   not patched later.

## f) NEXT (brainstorm, up to 50 — most are ROADMAP fuel, not commitments)

**Pad residue (verify + polish what shipped)**

1. ~~Close #332 with the healing commit sha (test green, issue still open).~~ done — issue 332 closed 2026-12-21, healed by b6564a8f (the banned pin matched a class token, not an attribute)
2. ~~Re-run the desktop ui-capture on the current tree (the `drawnGlyph`~~ done — 2026-12-21 frame train, desktop 1280x900 --crm 46 shots rc 0, overflow pin and lost-declaration probe on every surface
   ~~refactor changed served bytes after my evidence run).~~
3. ~~Re-run the mobile ui-capture on the current tree; re-adjudicate the~~ done — 2026-12-21 frame train, mobile 390x844 EN 46 and DE 44 shots rc 0, the call-dock overflow is fixed by the theme toggle change
   ~~`call-dock` theme-toggle overflow if it still fires.~~
4. Run the stack browser E2E at the next stack-train window (served-markup **→ TODO_LIST, the "Stack browser E2E for the frame" row**
   obligation from this train).
5. Add a smoke scenario pinning pre-call compose (`padcompose`).
6. Add a workflow-e2e leg: tap pad keys, then `requestSubmit` dials the
   composed value (today the journey only requestSubmits).
7. Go-side pin: served page carries `#keypad` WITHOUT `hidden` (byte pin in
   views tests) so the mode split cannot silently regress.
8. aria-live (polite) announcement of the composed number for SR users.
9. Mouse-tap refinement: `pointerType === "mouse"` → focus `#dest`, caret to
   end; touch keeps the OS keyboard closed.
10. `+` insertion at field start (caret-aware) instead of append-at-end.
11. `wp-tones` trail styling at home (or suppress creation outside the sheet).
12. Backspace long-press = clear-all (iOS-standard gesture) — decide, then pin.
13. Verify `initDialWarm` × pad-compose interplay (warm-filled value + append).
14. Verify pad behavior during the incoming-ring takeover visually (ui-capture
    `incoming` shots on mobile).
15. Dark-mode keycap token audit after the shell rework (key-face gradient
    tokens vs their accent work).
16. DE copy review for the new aria labels ("Letzte Ziffer löschen" length).
17. Unit spec: call starts while composing — value preserved, mode flips.
18. Consider haptics on long-press success (`navigator.vibrate`, feature-guarded).

**Attribution / buildflow residue**
19. Full buildflow re-run on the current tree (first fully-green full run). **→ TODO_LIST, the "Full `BUILDFLOW_NO_RESULT_CACHE=1 buildflow` run" row**
20. Identify buildflow's `nix-build` step's exact command (attribution gap). **→ TODO_LIST, the "Full `BUILDFLOW_NO_RESULT_CACHE=1 buildflow` run" row**
21. One full `nix flake check` (skipped all session). **→ TODO_LIST, the "Full `BUILDFLOW_NO_RESULT_CACHE=1 buildflow` run" row**
22. ~~Go suite + race suite re-run on the current tree (last green run predates~~ done — go test ./... and go test -race ./... green on 60e91d9a, CI run 50703591281 go test -race success
~~the rail healing + drawnGlyph refactor).~~

**Docs / ledger**
23. ~~HARVEST this report's §f into TODO_LIST (pre-flight every row).~~ done — harvested 2026-12-21 into TODO_LIST (the dial pad train residue section) and ROADMAP (the 2026-12-21 raw ideas)
24. ci-flake-ledger row for the #332 red window (red-main episode, 23:00→04:50).
25. ~~lessons.md: /tmp wipe recurrence (2026-12-20), point at the ~/.cache rule.~~ done — docs/lessons.md, A scratch directory under /tmp is gone by morning (2026-12-20)
26. AGENTS.md ui-capture note: "runs wipe ui-shots — copy evidence aside before
a second viewport run" (the loss class).
27. ~~Archive this report at the next docs-health sweep (annotate + manifest).~~ done — archived 2026-12-21 (docs-health sweep)

**Shell-rework observations to verify (their lane, cheap checks)**
28. ~~`phone_templ.go` regenerated on the `drawnGlyph` commit (templ obligation).~~ done — drawnGlyph lives in internal/web/views/phone_templ.go (e87bfdf3)
29. ~~`max-desk:sr-only` arbitrary variant survives tw.css scanning (their new~~ done — max-desk sr-only present in internal/web/assets/tw.css
~~rail label classes).~~
30. ~~New shell search surface (`searchLabel`/`Search` icon in layout.templ) vs~~ done — docs/dom-contract.md documents wp-palette-open, the search trigger, outside the pinned block
~~the DOM contract (new served markup outside the contract blocks?).~~
31. ~~Their rework's mobile bottom bar at 390px (the overflow class).~~ done — 2026-12-21 frame train, the phone bottom bar shows the active caption only, docScroll equals client width at 390 in EN and DE
32. ~~tw.css/login.css freshness vs the 23:17 app.css commit (advisory lane).~~ done — login.css and tw.css rebuilt after the last app.css change (bcec8e51, fb1ba5e0), tw-freshness check in sync 2026-12-21

**Product ideas — the pad as the dialer (ROADMAP)**
33. Pad-first mobile dialer: in `wp-phone-focus`, the pad is the primary
surface, the input becomes a large read-only display (iOS idiom) — Train 3
completion.
34. Large read-only number display above the pad on mobile (mirrors `#dest`).
35. T9-style letter matching while composing via pad (ABC/DEF sublabels become
functional: 2→"A…" matches contacts).
36. Speed-dial keys (1–9 → favorites) as a pad mode.
37. Redial affordance (long-press Call or a dedicated key reading the last CDR).
38. Dial-gate cooldown rendered ON the entry display (inline state, not only
hints/typeahead rows).
39. Desktop: collapse the pad behind the keypad toggle when the operator wants
the compact island (owner call — §g Q1).
40. In-call: show the tones trail inside the sheet header (stable node, morph
safety) instead of under the pad.
41. Pad haptic/audio: short local click sound on keypress (toggleable, CSP-safe
— the ring AudioContext graph exists).
42. Paste affordance on the pad (long-press backspace = paste sanitized number).
43. Keypad physical-key parity pre-call: digit keys with focus outside the
field currently do nothing — consider routing them into compose (documented
edge, decide against or for).
44. Pad zoom (large-key mode) for motor accessibility (a `prefers-contrast`-class
media or a Settings toggle).
45. Long-press duration token (--dur-long-press) shared with the palette/other
hold gestures.
46. `+` key discoverability: first-compose hint bubble ("hold 0 for +"), once.
47. Field `enterkeyhint="call"` on `#dest` (mobile enter button labeling).
48. `autocomplete="tel"` evaluation on `#dest` (currently `off` — decide
against browser autofill or for it).
49. Island specs: mode-flip fuzz (rapid sheet moves while tapping — the moved
node keeps listeners; assert no double-send).
50. Re-measure the island depth/width budget with the always-visible pad
(contain: inline-size stress at 320px).

## g) QUESTIONS I CANNOT FIGURE OUT MYSELF

1. **Desktop pad visibility** — the pad now sits always-visible in the desktop
   island (pillar 4: the phone is an object). Desktop operators mostly type;
   do you want it collapsed-by-default behind the keypad toggle on DESKTOP
   only (mobile keeps it primary), or is always-visible the identity you want?
2. **The rail contract vs the rework** — the rework session styled nav labels
   off `[aria-current=page]` and at one point emitted `aria-current` on the
   Phone VIEW control (banned by the pin, now healed). If it resurfaces: is
   the Phone entry becoming a route-like tab an intentional contract change I
   should re-pin the tests for, or must it stay a pure view control forever?
3. **Mobile dialer end-state** — is the destination the pad-first dialer
   (large display + pad as the primary surface inside `wp-phone-focus`,
   Train 3 completed), or does the current form-first layout remain the
   mobile shape with the pad as a secondary affordance?

---

## What I forgot (direct answer to the session question)

- The **stack browser E2E obligation** for served-markup changes — named,
  never run (needs the FS lab; should have been scheduled/flagged in the
  CHANGELOG line, not just AGENTS.md).
- **No durable pin** for the pad's headline behavior in the three grep lanes.
- **SR announcement** for pad composition (custom-keypad a11y is a design
  input; I deferred it mid-design and then forgot to re-raise).
- The **ui-capture wipe** behavior — I ran two captures back-to-back and
  destroyed the first run's evidence.
- **initDialWarm × pad interplay** — never checked what warm-fill injects.
- The **`wp-tones` trail at home** — styling exists only for the sheet
  context; the at-home rendering is unverified.

## What I could have done better

- **Beat the daemon**: stage+commit each verified phase in one call (the
  repo's own convention) instead of letting heuristic commits fragment the
  train into unreadable history.
- **~/.cache from build #1**: the wipe class was documented; I paid for
  re-learning it.
- **Probe earlier, reason less**: the `hidden`-vs-author-CSS question got
  minutes of cascade reasoning before the 2-minute probe settled it.
- **Shared GOCACHE for the read-only baseline build** (24 min → ~2).
- **Mobile capture before desktop** (or evidence copied aside): last-run-wins
  directories punish running the expensive evidence first.

## What I could still improve (on the shipped work)

- The pad's desktop ergonomics (focus-on-mouse-tap), the SR announcement, the
  trail styling at home — all small, all listed in §f.
- The pad's design has one boldness budget unspent: the mobile pad-first
  dialer (§f 33) is the version of this surface the destination doc actually
  points at; what shipped is the honest unify, not the destination.
