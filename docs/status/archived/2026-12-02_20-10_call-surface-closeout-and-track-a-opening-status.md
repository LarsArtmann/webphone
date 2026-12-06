# Call-surface closeout + Track A opening: status (snapshot 2026-12-02 20:10)

> ARCHIVED 2026-12-03 (docs-health v10 sweep): pre-drain verified (check-rows --strict + bare-rows green), drained for cadence

> Claims verified as of 20:10 local. HEAD `254277db` (auto-commit daemon);
> working tree carries four UNCOMMITTED Track A files (see §c). Plan:
> `docs/planning/2026-12-02_05-13_number-first-lines-and-call-surface-rebuild.md`.
> Prior snapshot: `2026-12-02_09-24_call-surface-heal-status.md`.

## Verdict in one paragraph

Track B's visual evidence now lives in the harness for good: eight
call-state surfaces (`call-ringing`, `call-established`, `call-keypad`,
`call-transfer`, `call-dock`, `call-ended`, `incoming`,
`incoming-queue`) are real `scripts/ui-capture.py` surfaces with DOM
pins, desktop and mobile, both themes. The first run of those surfaces
caught two defects no spec could see — with the ASR seam on, the three
transcript buttons starved the five call keys to **zero width**, and on a
390px viewport the header's identity pill pushed every signed-in mobile
page into a sideways scroll. Both are fixed and pinned. The full matrix
is 44 shots rc 0, the smoke is 92/0 with every scenario green, and the
island + Go web/arch gates are green. Track A (number-first lines) is
opened: the number→extension reverse index exists in `domain` with
tests, and the config resolution is written but the tree is RED right
now on two small compile/test defects (one missing import, one
over-strict test vector).

## a) Fully done (verified this session)

1. **Call-state surfaces in `scripts/ui-capture.py`**: `CALL_STEPS`,
   `CALL_STEP_TEMPLATE`, `run_island_step`, `CALL_CLEANUP`, the markers
   in `SURFACE_MARKERS`, the capture-loop wiring (reload `/`, build,
   viewport shot, no ring guard, clear the session table after), the
   local-only fence (remote runs never fabricate a call), and six
   self-test checks. Steps drive the island's own modules through public
   seams (`bindSession`, `settleEndedCall`, `renderIncomingSlots`); a
   swallowed step error is a hard abort, proven live (three wrong
   drafts each failed loudly before the right one passed).
2. **ASR-on call card defect** (`calls.js`): Transcribe / Copy / Clear
   moved out of `.wp-call-controls` into `.wp-captions-actions` on the
   captions strip's head; `.wp-captions-actions` styled. Pinned in
   `calls-transcribe.test.mjs` (key row is exactly the five icon keys);
   mutation-proven (old `calls.js` → 1 fail).
3. **Mobile header overflow**: `.wp-signed-in` truncates (min-width 0,
   ellipsis), `.wp-header-actions` min-width 0, `.wp-brand-h1` no
   shrink, and a ≤700px header block (12px inline padding, 8px/6px
   gaps). Measured: document width 491 → 375 = viewport, on a 390x844
   run. Dead empty `@media (max-width: 700px) {}` removed.
4. **Gates**: island suite 386/386; `nix build` of `format`,
   `island-lint`, `island-typecheck`, `island-js` rc 0; `go test
   ./internal/web/... ./internal/arch/...` rc 0; `build-tw-css.sh`
   rebuilt `tw.css` + `login.css`.
5. **Evidence runs**: full desktop matrix 44 shots rc 0; mobile 390x844
   sets for established / keypad / ended / incoming-queue shot and
   LOOKED at (keys at full width with labels, takeover above the bottom
   bar, keypad sheet inside the card).
6. **Smoke**: `scripts/webphone-smoke.py --bin /tmp/webphone-bin`:
   `smoke: 92 passed, 0 failed`; restart 4/0, boot failure 8/0, asr
   9/0, dialgate 9/0, agent 6/0, faxcap 8/0, metrics 11/0, enroll 5/0,
   msglifecycle 17/0, ratelimit 7/0, drafts 11/0, push 13/0.
7. **Docs**: AGENTS.md harness comment (26 tab + 8 call-state shots and
   why they exist); `docs/dom-contract.md` card vocabulary
   (`.wp-captions-actions`, tools never in the key row); CHANGELOG
   entry extended; `ui-capture.py` module docstring section.

## b) Partially done

1. **Track A1 — number-first config** (in flight, tree RED):
   - DONE: `internal/domain/numberindex.go` (`NumberIndex`,
     `IndexIdentities`, `ExtensionForNumber`; dialable-form keys;
     refuses one number on two extensions and an undialable DID, code
     `domain.identities.duplicate_did`).
   - DONE: `internal/config/numbers.go` (`resolveUserNumbers`:
     numbers→extensions, both-keys refusal, unknown-number refusal,
     duplicate refusal, deprecation WARN for `extensions`), wired into
     `Load` after `resolvedAuth`; `PasskeyUser.Numbers` field;
     `validate()` now rides `IndexIdentities` for the DID rules.
   - RED NOW: `internal/config/config.go` uses `slices.Equal` in
     `sameUserMap` without the `slices` import (my edit); and my test
     vector `"+49 (0)30 1234-5678"` does not normalize to the configured
     number (parentheses are stripped, the trunk `(0)` is not — the
     vector is wrong, not the code; delete it or assert it does NOT
     match).
2. **B7 ended card**: already composed by the heal train (duration,
   reason, note row, disposition when CRM is on, Summarize when the agent
   seam is on, Close); now it is a captured surface (`call-ended`). Not
   re-judged against the owner's eyes beyond the shot.
3. **B8 mobile pass**: header overflow fixed; call surfaces shot at
   390x844. NOT done: thumb-size audit of takeover/controls, transfer
   typeahead on `.transfer-dest`, RFC 2833 investigation.

## c) Not started

- A1 remainder: NixOS typed fronts (`passkey.nix`, `oauth2.nix`)
  iterating `numbers`; module-check stand-in; error-code registry regen
  (`domain.identities.duplicate_did` is a NEW code — must land with the
  `-update` regen or CI reds); config unit tests for
  `resolveUserNumbers` (resolve / unknown / both / duplicate /
  deprecation WARN); `authmap.LineByDID` as the plan named it (I put
  the one home in `domain` and did NOT add an `Ownership` method — a
  deliberate deviation, see §e).
- A2: login lane accepting a number (`CreateSession` resolving through
  the index), login label "Phone number", dial placeholder, the two
  "for your extension" subtitles, header whoami for DID-bearing lines
  (`pages.go` + `notfound.go` set `SignedIn = extension`), Settings
  account rows' extension suffix, `session.js` switcher label
  `${did} · ${extension}`, export filename, i18n (en + de), openapi
  golden + wire fixtures regen, re-pins in `account_test`, `admin_test`,
  `session-switch.test.mjs`.
- A3: admin "FreeSWITCH lines" table.
- A4: pbx-artmann migration + gates-contract pin (production deploy —
  not started, needs the owner, see §g).
- Stack browser E2E on the new markup (runbook obligation).
- Upstream icons ask (play/pause/hangup/keypad) — not filed.

## d) Totally fucked up / mistakes this session

1. **I claimed a visual verification last session with the ASR seam
   OFF.** The deployment boots with ASR ON, and in that mode the call
   card's keys were zero-width. The harness run caught it in its first
   minute. Lesson: a visual claim must be made under the DEPLOYMENT's
   config (ASR on, passkey on), not the bare one.
2. **A blind `sed -i` edit of `scripts/ui-capture.py`** (meant as a
   throwaway probe hook) really modified the harness; I caught it by
   `git diff` and restored the line. Never `sed -i` a tracked file to
   probe.
3. A stray `python3` patch with a wrong `assert count` failed silently
   on the harness (count was 3, I assumed 2) and I only noticed from a
   later grep; switched to the edit tool.
4. A throwaway probe server on :18102 was left running until I killed
   it; `/tmp/wp-probe-data` remains.
5. Shell-quoting broke two probe scripts before I rewrote them as clean
   heredocs — wasted two runs.

## e) What we should improve

1. **The harness should assert layout, not only presence**: the marker
   `('.call-card[data-state="established"]', "Hold")` passed only
   because `body.text` included the hidden label; the keys were 0px
   wide. Add a geometric pin to call surfaces (every `.wp-call-key`
   width ≥ 36px, label width > 0) and a "no horizontal overflow" pin
   on every mobile cell (`documentElement.scrollWidth ==
   clientWidth`). That would have caught BOTH defects without eyes.
2. **The 390px mobile matrix is not part of any default run** — the
   header overflow shipped on 2026-11-18 and sat there for two weeks.
   Add a mobile viewport pass to the standing recipe (or a CI lane).
3. `remote tip had NO CI run` at the time of checking and the local tip
   was ahead of origin — the daemon's push lag is unobservable; the
   verdict for my pushed work is still UNKNOWN.
4. **Docs gates are red and partly mine to note**: cadence 70 > 69 and
   freshness (the leverage train's 19-09 report carries one unharvested
   §f item). My own 09-24 report is unarchived with 24 open §f rows —
   several of those rows are DONE now (smoke, B8 header, icon-sheet
   test, z-order verified by shots) and should be struck with evidence,
   which lowers the residue. Not done yet this session.
5. Plan deviation to ratify: `authmap.LineByDID` vs `domain.NumberIndex`
   — the login lane runs with the identity layer OFF, so the resolver
   must not live behind `authmap.Ownership`. `domain` is the one home;
   `authmap` stays config-free and gets no second index.
6. The art-dupl baseline still needs its regen (2 foreign `internal/cqrs`
   groups + my 2-line phone.templ avatar-span false positive) once the
   leverage train's clones are adjudicated.

## f) Next (ordered)

1. Fix the RED: add the `slices` import to `config.go`; drop the bad
   test vector. Run `go test ./internal/domain/ ./internal/config/`.
2. Regen the error registry (`go test ./internal/arch -run
   TestErrorCodeRegistryIsFresh -update`) for `domain.identities.duplicate_did`.
3. Config unit tests for `resolveUserNumbers` (5 cases incl. the WARN).
4. `CreateSession`: accept a number through `domain.IndexIdentities`
   before the directory check; handler test; `auth:` commit prefix;
   session-behavior suite.
5. Login form label "Extension" → "Phone number" (id stays
   `extension`); dial placeholder "Number" (en/de).
6. Header whoami: DID-bearing extension logins render the number
   (`pages.go`, `notfound.go`); re-pin the header tests.
7. Settings "My account": drop the extension suffix outside the fallback.
8. `session.js` switcher: label = number only; re-pin
   `session-switch.test.mjs`.
9. The two "for your extension" subtitles → "for your line" (en + de).
10. Export filename by number (extension fallback).
11. OpenAPI golden + wire fixtures regen (`doc:` descriptions only).
12. NixOS typed fronts: `numbers` in `passkey.nix` / `oauth2.nix`,
    eval-time resolution through identities, module-check stand-ins.
13. `nix build .#checks.x86_64-linux.webphone-module`.
14. A3: admin "FreeSWITCH lines" table + test.
15. Geometric + no-overflow pins in `ui-capture.py` (§e 1) + self-test.
16. Mobile viewport pass added to the standing recipe (§e 2).
17. Strike the done rows in the 09-24 report with evidence; add this
    report's rows via `docs-gates --pre-flight` to TODO_LIST.
18. CI verdict on the pushed sha once a run exists; attribute reds.
19. art-dupl baseline regen after the leverage train lands.
20. ~~Full `buildflow` + race suite at Track A's end.~~ done 2026-12-03 — full buildflow --build-mode=full 79/85 steps, 0 failed (docs/status/2026-12-03_22-00_fix-all-errors-resumed-ci-green-buildflow-remeasured-status.md headline); race suite green in CI (.github/workflows/ci.yml:167)
21. Stack browser E2E (`tests/browser-e2e.py`) on the new markup.
22. Transfer typeahead on `.transfer-dest`.
23. RFC 2833 `telephone-event` investigation (reads only, writes a note).
24. Dark-theme contrast check for `.wp-call-key-face`.
25. Dock chip avatar AA measurement (09-24 §f 31).
26. Upstream ask: templ-components icons (play/pause/hangup/keypad).
27. go-appkit re-rule at `v0.13.1` (plan §6).
28. audit-red-watch filing defect (plan §6).
29. Track A4 on pbx-artmann (owner-gated).
30. Archive the 09-24 and 06-26 call-surface reports (gates first).
31. Update `docs/DOMAIN_LANGUAGE.md`: "line is declared by number;
    extension = opaque FreeSWITCH handle".
32. Update AGENTS.md "Line ownership model" bullet for `numbers`.
33. CHANGELOG `[Unreleased]` line for Track A (config shape + login by
    number).
34. README config docs: `auth.users.<email>.numbers`.
35. ~~Trash `/tmp/wp-probe-data`, `/tmp/shots*`, `/tmp/calls.*.js`.~~ moot — the /tmp paths no longer exist (ls: No such file for wp-probe-data, shots*, calls.*.js) and nothing in the repo references or recreates them; no later session recorded trashing them

## g) Questions for the owner

1. **A4 deploy**: Track A4 ends in a pbx-artmann production deploy and
   two live-login verification. Do you want me to execute that myself
   (push + deploy + verify on the real host), or stop at the prepared
   commit and hand over?
2. **Deprecation clock**: "`extensions` accepted for one release" — is
   one release = the next version bump (v2.x+1), and should the rejection
   land behind a dated TODO row or a release note only?
3. **Admin mapping table** (plan §5.3): numbers → extension → owner →
   password-file-present only, or also live registration state per
   extension (that needs a FreeSWITCH `sofia status` leg the app does
   not have today)?

## Snapshot-rot header

Claims verified as of 20:10 local. Push/CI statements rot fastest: the
remote tip read `5422382d` with NO CI run at 20:0x; re-read
`scripts/ci-verdict.sh` before trusting any green claim here.
