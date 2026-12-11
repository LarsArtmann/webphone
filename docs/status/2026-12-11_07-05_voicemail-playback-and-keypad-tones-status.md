# 2026-12-11 07:05 — Voicemail playback + keypad tones: status

**Session shape:** 2026-12-10 ~23:30 → 2026-12-11 07:05 CET. ONE owner
report ("not possible to listen to voicemails even though the robot says
press 1"), diagnosed on prod through the read-only lane, fixed in the
webphone tree, NOT released.

> **Claims verified as of 07:05 CET.** Push and CI statements rot
> fastest: the tip was `8d24c53d` and `scripts/ci-verdict.sh` answered
> `NO-RUNS` for it at that minute.

## What was actually wrong (two independent defects)

| # | Symptom                                                         | Cause                                                                                                                                                                                                                                             | Where fixed                   |
| - | --------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------- |
| 1 | A voicemail in the Voicemail tab starts and goes silent at once | The phone API signs a fresh recording URL on every message-list read; the panel morph wrote the new URL onto the audio element's `src`, which re-runs the media load. The player's own read receipt fires that morph about 20 ms after `playing`. | `voicemail.templ`, `shell.js` |
| 2 | "Press 1" during a call did nothing                             | The island sent tones from ONE door, the on-screen keypad. No handler existed for the physical keyboard's digit keys, although two comments claimed keyboard-triggered tones.                                                                     | `shortcuts.js`, `calls.js`    |

Evidence, defect 1 (prod, read-only): on 2026-12-10 21:41:46–21:42:01 the
webphone journal shows eight `GET …/audio` requests (206) and, within
milliseconds of each, a `/partials/voicemail` re-fetch. The source is
`packages/telephony-operator/api.py` in the stack (`audio_url` carries
`?t=<hmac>&e=<expiry>`, `expiry = now + 3600`, minted per response).

Evidence, defect 2 (prod, read-only): the FreeSWITCH journal shows
exactly two `RECV DTMF` lines in its retained range: a `1` on 2026-12-09
12:49:57 and a `*` on 2026-12-10 21:39:11. The 21:38 call (1000 → 1001,
42 s in voicemail leave mode) received no `1` at all.

Measured, not assumed: in Chromium 158 (headless, real clock) removing
`src` from a playing audio element leaves it playing (t=0.39 s and
running); setting `src` restarts it. That is why the fix is "render the
URL to a data attribute, let the script own `src`".

## a) FULLY DONE

1. Prod diagnosis for both symptoms, through the one assistant-allowed
   read-only lane. Five new legs live in pbx-artmann
   `scripts/review/voice.sh` under the banner "voicemail retrieval
   triage" (parts 1–5: `*98` calls + journal + mailbox inventory, an
   unfiltered window, internal-extension legs only, browser playback
   evidence, a DTMF census). Committed there by its daemon.
2. **Defect 1 fix.** The served element is
   `<audio class="wp-audio" preload="none" data-vm-src=… id=…>`. The
   shell assigns `src` on first play, remembers what it loaded in a
   `WeakMap`, re-sources after a failure only from a URL it has not
   tried, and nudges the panel on a load error so a fresher token
   arrives.
3. **Defect 1 pins, three layers.** Served markup
   (`TestVoicemailRowsCarryStableMorphIds` now feeds a tokenized URL,
   requires `data-vm-src` and rejects `src=` on any `<audio>`); two
   shell unit tests (a morph's fresh token never re-loads a sourced
   element; a failed load re-sources only from an untried URL); the
   browser E2E.
4. **The E2E fake now echoes the wire's variance.** `workflow-e2e.py`'s
   fake phone API mints `?t=tok&e=<n>` per message-list response and
   resolves the signed query to the recording. Red on the old code
   (`J-vm live recording plays`: `played=0 … 723:abort 723:emptied`),
   green on the fix. Final full run on the complete change set:
   `workflow e2e: 50 passed, 0 failed`.
5. **Defect 2 fix.** `0`–`9`, `*`, `#` on the physical keyboard call
   `sendDtmf` while the focused call is established, behind the
   existing typing and modifier gates; with no live call they stay the
   browser's keys. Both doors ask one predicate (`focusedCallIsUp`).
6. **Defect 2 pins.** `shortcuts.test.mjs`: the INFO bodies
   (`Signal=1`, `Signal=*`, `Signal=#`), and the no-call pass-through.
   The existing "unmapped key `1`" assertion still holds. Shortcut help
   row in Settings, English and German; the hand-written row-count pin
   moved 11 → 12.
7. Docs: two `CHANGELOG [Unreleased]` entries (Fixed + Added), two
   `docs/lessons.md` stories, the FEATURES shortcuts row, two AGENTS.md
   rule additions (morph bullet, DTMF bullet).
8. Gates run green on the final tree: full `go test ./...` (one
   unrelated flake, see d6), island tests 404/404, `tsc -p . --noEmit`,
   `scripts/pre-push-gates.sh` (six gates), `scripts/format-check.sh`,
   `dprint check`.

## b) PARTIALLY DONE

1. **Defect 2 is a plausible repair, not a proven one.** That the owner
   typed `1` on the keyboard is inferred from "FreeSWITCH received no
   `1`" plus "no keyboard door existed". Nothing logged which door was
   used. If the on-screen keypad's `1` was pressed and sent nothing,
   the real cause is still open (question 1 below).
2. **Keyboard tones are unit-tested, not browser-tested.** The workflow
   E2E does not press a digit key during a live call.
3. **The stack's browser E2E was not re-run.** Served markup changed
   (`src` → `data-vm-src`); AGENTS.md owes a fresh
   `tests/browser-e2e.py` run after any markup change. Its observable
   (`currentSrc` contains `/audio?t=`) still holds by reading, not by a
   run.
4. **CI verdict unknown.** `NO-RUNS` for tip `8d24c53d` at 07:05. The
   last commit of mine is `83101ca1` (06:08); the 07:02 batch is
   another session's textagent train.
5. **This report's docs ritual.** Written and dprint-formatted; the
   status index regen and the cadence pin are handled after writing
   (see c5).

## c) NOT STARTED

1. **Release.** No `release.sh`, no tag, no stack re-pin, no
   pbx-artmann relock. Prod still runs the broken player.
2. **Prod verification after deploy** (play a voicemail; press `1` on
   the keyboard during a voicemail menu; read the FS journal through
   the new leg).
3. `buildflow` (the full quality gate) and `nix flake check` were not
   run on the final tree; only the batteries listed in a8.
4. The CI-pinned clone detector (`art-dupl … -t 1 --baseline-path`)
   was not run before the daemon's push.
5. Archive drain for cadence (the pre-push battery already reported
   "75 unarchived, pin 75, 1 READY" BEFORE this report landed).
6. TODO_LIST rows for everything in e) and f).

## d) WHAT I GOT WRONG

1. **A treefmt-red window on main, about one hour.** The daemon
   committed my raw edits at ~05:02; `nix fmt` ran only at ~05:40 and
   reformatted `calls.js`, `shortcuts.js` and friends. Between those
   the tip carried non-canonical bytes. Cause: I ran `nix fmt` after
   the tests instead of before the first daemon commit. AGENTS.md says
   "run `nix fmt` BEFORE the gates"; I ran it after.
2. **My first `vmEnsureSource` read the `src` attribute back.** A morph
   strips that attribute, so a dead recording would have been retried
   in a loop. My own second unit test caught it; the fix tracks the
   loaded URL in a `WeakMap`.
3. **Four wrong hypotheses before the evidence.** I spent the first
   stretch on `*98` (never dialled since 2026-09-30), on the voice
   agent's prompt (it honours only digit `0`) and on sofia's INFO
   parser (fine for `1`) before pulling the webphone journal, which
   answered it in one leg. The journal should have been the FIRST pull.
4. **Five SSH round trips where two would do.** Leg part 2 dumped
   scanner noise (`CALL_REJECTED` every 12 s) and hid the signal; part
   3 had to filter to `internal/100[01]@`. Part 2 is still noisy in the
   committed script.
5. **A `find` over all of `/nix/store`** hung for 80 s and had to be
   killed. Wrong tool for "where is `mod_voicemail.c`".
6. **Two broken throwaway probes before the measurement worked:** a
   DataView bounds bug in my WAV writer, then a virtual-time run that
   never reached `playing`. Cost about 15 minutes.
7. **The dev server from the reproduction ran for about four hours**
   (port 18102) before I killed it at the end.
8. **No narrative commit messages.** Every change of mine is a
   `chore: auto-commit` (I do not commit unprompted); the story lives
   only in CHANGELOG and lessons.
9. **Three failed edits** from guessing indentation
   (`workflow-e2e.py`, `voicemail_test.go`, the first CHANGELOG write,
   which also assumed one `### Fixed` block in `[Unreleased]`).

## e) WHAT WE SHOULD IMPROVE

1. **The per-render signed URL is the root cause and it lives in the
   stack.** A recording URL that changes on every list read forces
   every consumer to work around it. The clean contract is a stable
   path plus a session or short-lived cookie grant, or a token that is
   stable for the message's lifetime. Worth an upstream proposal; the
   webphone workaround stays correct either way.
2. **The read receipt should not re-render the panel at playback
   start.** `vmMarkRead` already drops the unread class locally, then
   triggers a full panel re-fetch. A targetless POST (204, no nudge)
   or a row-only swap would remove the morph from the worst moment.
3. **Token expiry is one hour.** A tab left open longer than that plays
   nothing on the first press ("playback failed"), then works on the
   second because of the error nudge. Auto-retry once after the
   refresh would make it invisible.
4. **Fakes owe variance, and only this one fake got it.** The workflow
   E2E's other stand-ins (CDR history, contacts, hooks) should be
   audited for values that vary per response in the real wire.
5. **Idiomorph cannot be configured under the strict CSP** (callbacks
   are closure-private; the object swap style needs `Function`). Any
   future "keep this node's attribute across morphs" need has no hook.
   A pinned note or a tiny wrapper around `Idiomorph.morph` would save
   the next session the search.
6. **DTMF delivery is not observable server-side.** The island's `#log`
   holds `dtmf <digit>` / `dtmf failed`, but nothing reaches the
   server. A debug beacon (like the latency beacon) would have settled
   defect 2 in one look.
7. **The `Duration=2000` line looks unparsed.** FreeSWITCH logged
   `RECV DTMF *:2000`; sofia's source multiplies `Duration` by 8, so a
   parsed line would log 16000. Either the deployed source differs or
   the line is dropped. Unverified; worth one look, because it decides
   whether tones are 250 ms or 2 s.
8. **Scanner traffic is constant.** One host sends a rejected INVITE
   every 12 s (`680@10.173.69.164` and neighbours) and fills the
   journal; diagnostics grep around it. A fail2ban-style rule or a
   quieter log line would help every future triage.
9. **Run `nix fmt` before the first daemon commit, every time** (d1).

## f) NEXT (most valuable first)

1. Release webphone, re-pin the stack, relock pbx-artmann (runbook).
2. On prod after the deploy: play a voicemail end to end; confirm the
   journal shows no re-fetch storm.
3. On prod: press `1` on the KEYBOARD during a voicemail menu; confirm
   `RECV DTMF 1` in the FreeSWITCH journal (leg part 5).
4. If 3 fails with the on-screen keypad too: take the island `#log`
   line and reopen defect 2.
5. Re-run the stack's `tests/browser-e2e.py` against the new markup.
6. Read the CI verdict for the tip with `scripts/ci-verdict.sh`.
7. Run `buildflow` and `nix flake check` on the final tree.
8. Add a browser E2E step: a digit keydown in a live call produces an
   INFO (stub at the SIP layer).
9. Make the read receipt a targetless POST (no panel morph at play).
10. Auto-retry playback once after the error-triggered refresh.
11. Upstream proposal: stable recording URL contract in the phone API.
12. Verify the `Duration=` parsing (e7) and fix the body if needed.
13. DTMF debug beacon or log mirror, behind the metrics flag.
14. Quiet leg part 2 in `scripts/review/voice.sh` (internal legs only).
15. Audit the other E2E fakes for wire variance (e4).
16. A written note (AGENTS.md or docs/type-gate.md) that idiomorph has
    no CSP-legal config hook (e5).
17. Scanner INVITEs: evaluate a rate limit or a quieter reject log (e8).
18. Harvest this report's e) and f) rows into TODO_LIST.md (pre-flight
    the lines first).
19. Status index regen; archive drain so cadence returns under the pin.
20. Re-run `scripts/webphone-smoke.py` on a release binary.
21. Re-shoot the `call-keypad` surface with `ui-capture.py` after the
    shortcuts change (no visual change expected; confirm).
22. Add the "digits send tones" line to README's shortcut mention.
23. Check whether an urgent message (`A_URGENT`) ever reads as unread
    forever: last night's row stayed urgent and the panel re-fetched on
    every play.
24. Decide whether `vmMarkRead`'s optimistic class drop plus the server
    re-render can disagree for more than one tick.
25. Consider showing "expired link, refreshing" instead of the generic
    playback-failed toast when `audio.error.code === 4` follows a token
    refresh.

## g) QUESTIONS I CANNOT ANSWER MYSELF

1. When the robot said "press 1", did you press `1` on the physical
   keyboard or on the on-screen keypad, and on desktop or phone? This
   decides whether defect 2 is closed or still open.
2. Should I prepare the release now, while another session's textagent
   train landed on `main` at 07:02 and has no CI verdict yet, or wait
   for that train to go green?
3. Is the per-response signed recording URL in the phone API a
   deliberate contract (replay defence) that webphone must keep
   working around, or may I propose a stable-URL grant upstream?
