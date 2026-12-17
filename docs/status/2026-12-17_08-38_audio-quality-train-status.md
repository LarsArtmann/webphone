# Audio-quality train (HD voice, quality panel, device check, tones) — session status

> **Scope.** Claims verified as of 08:38–08:55 CET 2026-12-17, HEAD `dbff3deb`
> (clean tree at report time). **Created:** 2026-12-17 08:38 CET · Crush
> session, the audio-quality train · backlog basis: this session's own gate
> runs and what it noticed on the way. The owner's ask was "Are there any
> ways we can improve Audio Quality?", run as research → implement → verify,
> one step at a time; this report covers that train and nothing else.
> VERIFIED, with the artifact: the Chromium 159 loopback probe (table in
> §a-1, numbers read from `getStats` on a real pair); the island node suite
> (`node --test --test-force-exit internal/web/assets/island-tests/*.test.mjs`
> → 434 pass / 0 fail, re-run at HEAD 08:43); the four island flake checks
> `format`, `island-lint`, `island-typecheck`, `island-js` (`nix build …
> --no-link`, exit 0 at HEAD); `go test -count=1 ./internal/web/...
> ./internal/arch/...` (ok at HEAD, store go1.27.4 because the dev shell is
> broken, §d-1); on the train's final tree `f38eade3` (01:19): the smoke
> ("smoke: 93 passed, 0 failed", every scenario line green), the workflow E2E
> ("workflow e2e: 50 passed, 0 failed"), art-dupl v0.7.2 ("No new clones
> detected (baseline: 113 groups)"), a full no-cache buildflow (33m56s, two
> steps red on states that no longer existed, each green on its scoped
> re-run: `test-race`, `nix-build`, `oxlint`, `oxfmt`,
> `go-structure-linter`) and the docs battery (all gates green). NOT
> verified: CI (nothing is pushed; `scripts/ci-verdict.sh HEAD` → NO-RUNS);
> the dev shell at HEAD (a foreign lock bump broke it at 02:09, repaired by
> nobody); the vendorHash after that same foreign `go.sum` delta; a second
> full buildflow after the fixes (scoped re-runs stand in); Firefox and
> Safari; a lossy network; the sound by ear; the stack repos; anything
> outside this train.

## a) FULLY DONE

1. **Measured before changing anything.** A headless Chromium 159 loopback
   pair (fake file microphone, real RTCP through `getStats`) measured what
   the sender applies against what is on the wire; libopus 1.6.1 was
   measured directly; the FreeSWITCH facts were read from source (`mod_opus`:
   offers carry `maxaveragebitrate=30000`, answers carry no cap, the encoder
   runs `OPUS_AUTO`, no receive jitter buffer, audio is never retransmitted,
   RTCP every 1000 ms on WebRTC legs). Evidence:
   `docs/research/2026-12-16_audio-quality-research.md` and its row in
   `docs/research/README.md`.

   | What the sender applied as its remote description     | `targetBitrate` | on the wire |
   | ----------------------------------------------------- | --------------: | ----------: |
   | Chrome default fmtp                                   |           32000 |  43–44 kbps |
   | FreeSWITCH offer fmtp (`maxaveragebitrate=30000`)     |           30000 |     42 kbps |
   | same offer after the shipped `hdvoice.js` modifier    |           64000 |     76 kbps |
   | Chrome default + `setParameters` `maxBitrate: 64000`  |           64000 |     76 kbps |
   | Chrome default + `setParameters` `maxBitrate: 128000` |          128000 |    140 kbps |

2. **HD voice.** `internal/web/assets/island/app/hdvoice.js` (new leaf
   module, 125 lines: `tuneOpusFmtp`, `hdVoiceModifier`) pins
   `maxaveragebitrate` on every Opus fmtp line; `calls.js`
   `sessionMediaOptions()` is the one media-ask home, used by `new
   SIP.Inviter` and by `invitation.accept`, so the modifier survives every
   re-INVITE sip.js answers. Effect: the uplink budget moves from 32 000 to
   64 000 and the wire from 43 to 76 kbps. Evidence: `hdvoice.test.mjs` (12
   tests), `calls.test.mjs`, the import-closure and type gates.
3. **Connection-quality panel.** `ice.js` rewritten: a 10 s window (loss in
   and out, synthesized share, jitter, buffer), the negotiated codec read
   through the stream's `codecId`, bitrate both ways, RTT, and hint lines
   with English and German copy (`iceLossIn`, `iceLossOut`, `iceConcealed`,
   `iceRtt`, `iceCodec` in `i18n.js`). The shipped module was then run over
   the live pair; 13 s into a clean call it rendered `ice: connected  path:
   host → host`, `audio: opus 48 kHz  out 76 kbps  in 76 kbps  rtt 1 ms`,
   `quality (10 s):  loss 0.0% in · 0.0% out · synthesized 0.0% · jitter
   1 ms · buffer 32 ms`, `· direct local-network path`. That run found and
   fixed a real defect: the PBX's receiver report arrives seconds into the
   call, and its absence in the window's first sample voided the out-loss
   rate for the whole window; the rate is now measured from the oldest
   retained sample that carries it. Evidence: `ice.test.mjs` (10 tests, the
   last one pins the late report).
4. **Device check.** `selftest.js` opens the microphone a call will actually
   use (`micConstraints()` from `mic.js`) and reports the settings the
   browser applied (`appliedSettings`), with an honest hint when the picked
   microphone is gone (`acquisitionHint`). Evidence: `selftest.test.mjs`.
5. **Ring tones.** `audio.js`: 15 ms gain envelopes on every tone
   (`TONE_RAMP_SECONDS`, `canAutomate`, `playTone`), and a suspended page
   queues ONE burst instead of stacking them (`toneTicker`). Evidence:
   `audio.test.mjs`.
6. **Types and counts.** `types/island.d.ts`, `types/sip.d.ts`,
   `types/globals.d.ts` carry the new shapes; `island-typecheck` is green;
   the file counts in AGENTS.md and FEATURES.md moved to 32 served files, 27
   under `island/app/`.
7. **Gates.** Every gate this repo owns was run on the train's final tree
   and every finding in a file this train touched was fixed: three buildflow
   findings (an unused destructure in `selftest.test.mjs`, oxfmt on four test
   files, the AGENTS.md line ceiling) went green on their scoped re-runs.
   The numbers are in the scope block.
8. **Docs.** CHANGELOG `[Unreleased]` (two Fixed, two Added, one Changed);
   FEATURES.md (a "HD voice (Opus 64 kbps uplink)" row, three rows
   rewritten); README.md (two capability rows); AGENTS.md (the audio rule
   and the pre-flight lesson); the research note and its index row; two
   lessons sections in `docs/lessons.md`; four pre-flighted TODO_LIST rows;
   two dprint repairs on the 2026-12-16 status report. AGENTS.md was at
   162,782 bytes against a 160,000 ceiling, so three evidence passages moved
   VERBATIM to `docs/evidence/2026-12-17_agents-md-carve-audio-quality-train.md`
   and `scripts/agents-md-carve-check.sh` proved no token lost against both
   `7afb3e5f` and `3cc8da67`; the file is now 159,098 bytes and 219 lines.
   Train size against its base `3cc8da67`: 26 files, +1873 / −177.

## b) PARTIALLY DONE

1. **Audio quality end to end.** The browser leg is widened and proven on a
   loopback pair. The call path is not: the PBX still offers 30 000, answers
   without a cap, prefers narrowband codecs on external trunks
   (`outbound_codec_prefs=PCMU,PCMA,G722,OPUS`), conceals late packets
   instead of buffering, and nobody has listened to the result. Open: the
   three stack levers (other repo) and the listening test. No blocker;
   effort S each, M with a carrier check.
2. **The CI verdict.** Everything is green locally and nothing is pushed: 47
   commits sit unpushed since 18:13 yesterday, the queue head is another
   session's `3cc8da67`, and the own-commits-only rule forbids this session
   to push. Blocker: the owner (§g-1). Effort S once decided.
3. **Buildflow on the final tree.** The full no-cache run pre-dates the last
   fixes; each formerly red step was re-run scoped and is green, but no
   second full run certifies the final tree in one piece. Open: one 34-minute
   run on a quiet host. Blocker today: the broken dev shell (§d-1). Effort S
   (mostly waiting).
4. **A reproducible measurement.** The probe that produced every number in
   this report lives in session cache
   (`~/.cache/audio-quality-research/`), not in the repo; the research note
   carries the recipe. Open: the owner call whether it becomes a script
   (§f-13). Effort M.

## c) NOT STARTED (noticed this session, deliberately not entered)

1. The three stack-side levers; they are rows in TODO_LIST with a
   `repo: nix-international-telephony` tag and were never this repo's work.
2. The listening test on the deployment ("Hear it live" row).
3. Pushing, and therefore CI: not this session's to do (§b-2).
4. The dev shell repair after the foreign lock bump `8442f774` (§d-1): it
   is another session's landing, it has a two-minute fix, and I did not
   touch it without a word from the owner (§g-2).
5. The vendorHash check after the same landing dropped 35 `go.sum` lines
   (§d-2).
6. The cadence drain that landing this report makes necessary (§d-7): the
   pre-drain names two READY reports, but "READY" only means the row gates
   pass; the 2026-12-12 candidate still carries 50 unstruck §f items and
   needs a real ANNOTATE pass before it may be archived.
7. Pre-existing noise seen in the buildflow run, none of it this train's:
   about 20 oxlint unused-variable warnings in untouched island test files,
   jscpd groups in test files, 38 govulncheck findings, `nix-build-verify`
   failing 30 of its last 34 runs, a 1.37 GB buildflow state DB.
8. Repo-root litter: eight `result*` symlinks (dated 2026-12-06 and
   2026-12-16) and a tracked zero-byte `docs/status/r` (since 2026-11-21).

## d) TOTALLY FUCKED UP (ownership marked per item)

1. **The dev shell does not evaluate at HEAD — NOT MINE, blocks everyone.**
   `nix develop -c true` exits 1 at `dbff3deb`: `error: function 'anonymous
   lambda' called with unexpected argument 'go'` at nixpkgs
   `pkgs/by-name/go/go-licenses/package.nix`. Root cause: the daemon
   committed a nixpkgs bump at 02:09 (`8442f774`, lock `lastModified`
   1796840808 → 1797333387) and the new nixpkgs no longer accepts the `go`
   argument that `nix/devshell.nix:83` overrides. Severity: every gate that
   enters the shell (go tests, buildflow, the docs battery wrapper, smoke,
   workflow E2E, release.sh, the pre-push battery's re-entry path) is
   blocked for every session, and CI will be red the moment the queue
   moves. Mitigation used today: store toolchains (`/nix/store/*-go-1.27.4`,
   store dprint, the flake's docs-gates binary). Unpushed, so invisible to
   CI so far.
2. **A dependency delta rode the daemon — NOT MINE.** The same commit
   dropped 35 `go.sum` lines beside the lock bump. Policy says a bare
   `go.mod`/`go.sum` delta in a daemon commit is a defect: re-pin and
   report. Whether the vendorHash is stale is UNVERIFIED (not run; the
   goModules rebuild takes minutes and the fix is not mine to land).
3. **A wrong claim nearly shipped — MINE.** The first probe spelled the
   budget field `maxBitrateBps` (the native API's name) on the web encodings
   object, where it is a silent no-op, and I wrote "setParameters does not
   move the budget" into the research note and the module header. The
   re-probe with `maxBitrate` moved it (64 000 → 76 kbps, 128 000 →
   140 kbps). Corrected in both places; the lesson is in `docs/lessons.md`.
   Had the re-probe not happened, a documented dead end would have sent the
   next session down the same path.
4. **The unit fixtures hid a real defect — MINE.** Every hand-written stats
   fixture carried the receiver report from sample one, so the out-loss rate
   looked right in 9 tests and was blank on a real call for the first
   seconds. Only running the shipped module over the real platform found it.
   The class (fixtures that model an idealized arrival order) is not fixed
   in the helpers (§f-23).
5. **AGENTS.md went over its ceiling mid-train — MINE.** I appended without
   measuring: 162,782 bytes against 160,000, `test-race` red on the
   intermediate commits for roughly half an hour until the carve. The tree
   is green now; the intermediate commits are red history in the queue.
6. **Living-doc prose flipped an archived item — MINE.** Five lines in
   CHANGELOG, FEATURES and AGENTS.md pushed the token "tick" from 26 to 29
   living lines and turned ARCHIVED item `2026-09-19_22-26… §f 25` into
   UNHARVESTED, because `--pre-flight` judges TODO rows only. Fixed by
   rewording the NEW lines; the archived verdict was not touched. It will
   recur for the next session that edits a living doc (§f-28).
7. **This report breaches the cadence pin — CONSEQUENCE OF THE ASK.** The
   pin is 77 unarchived reports and the corpus held exactly 77; this file is
   number 78, so `docs-gates cadence` fails from the moment it lands. I did
   not raise the pin (a ratchet moves down only) and did not archive
   another session's report with 50 open items on the strength of a
   mechanical READY (§f-27, §g-3).
8. **Main's CI has been blind for 14 hours — NOT MINE.** `origin/main` is
   `14f0e1b1` (15:54 yesterday); 47 commits including a nixpkgs bump and a
   `go.sum` delta sit in front of it, `scripts/push-stall-watch.sh` reports
   STALL past the 60-minute bar, and the queue head belongs to another
   session, so no session may push. Two defects (§d-1, §d-2) landed unseen
   in exactly that window.
9. **Three formatter and lint findings reached the final gates — MINE.** I
   ran the formatter owners after declaring the tree done instead of before;
   buildflow's full run was the first to see them. All three are fixed.
10. **The train has no narrative history — STRUCTURAL.** All 47 commits in
    `3cc8da67..HEAD` are "chore: auto-commit N changed file(s)"; `git log`
    cannot answer "what shipped in the audio-quality train". The harness
    forbids this agent to commit, and the repo's convention asks for one
    narrative commit per phase; the two rules collide on every train. The
    owner call (may a session commit its own phase boundaries, never
    amending, never another session's files?) is §f-31.

## e) WHAT WE SHOULD IMPROVE

1. **Measure AGENTS.md before writing to it.** It has two ceilings (160,000
   bytes, 220 lines) and sits at 159,098 and 219; one more rule without a
   carve is a red `test-race`. Fix: a pre-write check (or a session-reminder
   hook line) that prints both numbers; and a proactive carve, not a
   reactive one (§f-26).
2. **Run the formatter and lint owners at train end, before the gates.**
   `nix fmt` for `island/app`, oxfmt for `island-tests/*.mjs`, then the
   scoped buildflow steps; a 34-minute full run should confirm, not
   discover.
3. **Fixtures should model the platform's arrival order.** Add a
   platform-shaped stats fixture (late receiver reports, gaps between
   reports) beside `makeStats` so the "first sample is incomplete" class
   has a permanent home (§f-23).
4. **The pre-flight should judge every living-doc line.** Four rounds were
   needed today to word eight TODO rows (the near-bar words were `file`,
   `record`, `remove`, `modules`, `build`, `push`, `daemon`), and the same
   bar is not checked at all for CHANGELOG, FEATURES or AGENTS.md lines.
   Two asks for docs-gates: judge all living lines; report near-bar tokens
   before a row is written (§f-28, §f-29).
5. **The dev shell must not be breakable by an unattended lock bump.** A
   lock bump is a dependency change; policy already says dependency changes
   do not ride the daemon. The daemon's hooks are disabled by its unit
   (`core.hooksPath=/var/empty`), so the guard that exists cannot fire.
   Until the unit changes, a scheduled `nix develop -c true` probe with a
   tracker issue is the cheap alarm (§f-35).
6. **A stuck queue needs an actor, not a log line.** `push-stall-watch.sh`
   fires and nothing happens for 14 hours because the own-commits-only rule
   removes every session's right to push. Either the owner pushes on the
   alarm, or the rule gets a stall exception (§g-1).
7. **Reporting should not cost a red gate.** The status-report skill and
   the cadence pin disagree every time a report is written into a full
   corpus; the drain belongs in the skill's process, or the pin should
   count reports older than a threshold (§f-49).
8. **Evidence that matters should leave session cache.** The measurement
   behind a shipped rule (64 kbps) is reproducible only by re-deriving the
   probe; a repo script with a `--self-test` would keep it honest across
   Chromium updates (§f-13).
9. **Probe both levers before writing a conclusion about either.** The
   `maxBitrateBps` misread cost an hour and nearly shipped; the habit that
   caught it (re-probe with the other spelling) is the lesson now in
   `docs/lessons.md`.
10. **Heavier verification stays outside unit reach.** The late-report
    defect proves it again: one run of the shipped module over the real
    platform is worth more than ten more fixtures; budget it per island
    train.

## f) Up to 50 things we should get done next

1. Repair the dev shell: adapt the `go-licenses` override in
   `nix/devshell.nix` to the new nixpkgs, or revert the lock bump
   `8442f774` — every `nix develop -c` gate is blocked at `dbff3deb` (§d-1).
2. Run the dependency-hash recipe after the foreign `go.sum` delta and
   restate the hash before anything reaches origin (§d-2).
3. Get the queue moving: 47 commits unpushed since 18:13, the head is
   another session's `3cc8da67` (owner push or a ruling change, §g-1).
4. After the push: read the CI verdict with `scripts/ci-verdict.sh` for the
   train's tip and for the two foreign landings.
5. Hear the result on the deployment: one internal and one external call
   with the quality panel open. **→ routed to TODO_LIST § 2026-12-16
   audio-quality train residue, the "Hear it live" row**
6. Stack: fix the trunk codec order so external legs are not narrowband.
   **→ routed to TODO_LIST § 2026-12-16 audio-quality train residue, the
   "Trunk codec order" row**
7. Stack: let FreeSWITCH advertise 64 kbps itself.
   **→ routed to TODO_LIST § 2026-12-16 audio-quality train residue, the
   "PBX-side Opus budget" row**
8. Stack: a receive jitter buffer behind a listening test.
   **→ routed to TODO_LIST § 2026-12-16 audio-quality train residue, the
   "Receive jitter buffer" row**
9. Read the panel's `audio:` line on the first real internal call: `opus
   48 kHz  out 64 kbps` against a real PBX answer is the deployment-side
   proof the loopback pair cannot give.
10. Prove the Opus modifier across hold and transfer (re-INVITE path).
    **→ routed to TODO_LIST § 2026-12-17 audio-quality status harvest, the
    "HD voice across hold and transfer" row**
11. Repeat the pair measurement on Firefox.
    **→ routed to TODO_LIST § 2026-12-17 audio-quality status harvest, the
    "Firefox HD-voice probe" row**
12. Exercise the hint lines under real loss and delay.
    **→ routed to TODO_LIST § 2026-12-17 audio-quality status harvest, the
    "Quality panel on a lossy path" row**
13. Decide whether the Chromium pair becomes a repo script.
    **→ routed to TODO_LIST § 2026-12-17 audio-quality status harvest, the
    "Audio probe as a repo script" row**
14. After the stack raises its own budget, re-measure the inbound leg with
    the same pair (`in 64 kbps` expected).
15. Check the island latency beacon (`dial_to_audio`) did not move: the SDP
    modifier adds no round trip, but the beacon on a deployment owes the
    number (`metrics.island_beacon`).
16. Android: confirm the WebView applies `maxaveragebitrate` on a device;
    the P1 shell (`webphone-android`) rides the same served island.
17. Owner call: does the 64 kbps budget become an operator setting through
    `/config.js`, or stay a constant (today a constant on purpose)?
18. Release once CI is green: cut the version with the HD-voice CHANGELOG
    entries (`release.sh`, preflight batch first; the file-size disposition
    in TODO_LIST blocks its buildflow step).
19. Stack runbook: note that the browser leg now asks 64 kbps, so a reader
    of SIP traces is not surprised.
20. Re-run the stack's browser E2E (`tests/browser-e2e.py`) at the next
    release: island code changed, markup did not.
21. Re-pin the stack to the new webphone rev after the release (the
    tri-repo ritual in `docs/release-runbook.md`).
22. Correct the FEATURES.md HD voice row if the listening test disagrees
    with the loopback numbers.
23. Island test helpers: a platform-shaped stats fixture (reports arriving
    seconds late) beside `makeStats`.
24. Sweep the unused-variable warnings in the island test files.
    **→ routed to TODO_LIST § 2026-12-17 audio-quality status harvest, the
    "Island test lint warnings" row**
25. Trash the zero-byte `docs/status/r` and the eight `result*` links.
    **→ routed to TODO_LIST § 2026-12-17 audio-quality status harvest, the
    "Stray status entry and result links" row**
26. Carve AGENTS.md BEFORE the next addition: 219 of 220 lines, 159.1 of
    160 KB (the "AGENTS.md carve pass 1" row owns the method).
27. Cadence: this is unarchived report 78 against a pin of 77 — a real
    ANNOTATE pass on the READY candidates, then the manifest ritual (the
    "The e.2 cadence-structure owner call" row owns the pin's shape).
28. docs-gates ask: let `--pre-flight` judge every living-doc line, not only
    TODO rows (§d-6).
29. docs-gates ask: warn about near-bar tokens before a row is written
    (`--margins` exists; five ordinary words cost four pre-flight rounds
    today).
30. One full no-cache `buildflow` on a quiet host once the dev shell is
    repaired; the scoped re-runs stand in for it today.
31. Give trains a narrative history: one commit per phase boundary, so
    `git log` can answer what shipped; the owner call on who may commit is
    §d-10.
32. Pin the probe's Chromium version whenever it is re-run; the encoder's
    bitrate behaviour is engine-specific.
33. One disposition pass over the buildflow noise that is nobody's: jscpd
    in test files, 38 govulncheck findings, `nix-build-verify` failing 30 of
    34 runs, the 1.37 GB state DB.
34. `work/lint/webphone/eventcatalog/package.json` is rewritten by a lint run
    and then committed by the daemon (`dbff3deb`): ignore it or stop the
    write.
35. A scheduled `nix develop -c true` probe that files a tracker issue, so
    a broken shell pages instead of waiting for the next session (§e-5).
36. Re-run `scripts/docs-gates.sh --check` inside the shell once it is
    repaired: today's battery ran on store binaries (dprint 0.61.1), which
    is not provably CI's pin.
37. The "Go 1.27.4 toolchain roll" row: the lock bump looks like that roll
    landing unattended — close the row or reword it.
38. The "Owner: daemon push gate" row: 47 unpushed commits over 14 hours is
    the case for it.
39. Merge the 12-12 "Stuck push queue" row with today's numbers: the same
    stall pattern recurred.
40. Make `erraudit lint` over island JavaScript gating when BuildFlow's
    JS-scope grows (clean since 2026-11-20, advisory since).
41. Put the Opus measurement table where the PBX side reads it: the stack's
    docs should cite the same numbers as the research note.
42. After the release, one regression call through an IVR with keypad tones
    and one voicemail playback: DTMF and the media element were not touched
    by this train, and that is the cheap proof.
43. Confirm transcription still starts on Established with the new media
    options (`ensureTranscription` shares the call's capture stream).
44. One manual ring on a real output device: the tone envelope and the
    suspended-context guard are unit-tested only.
45. Record the stack-side results beside the loopback table in the research
    note once measured.
46. Revisit the hint thresholds (2 % loss, 300 ms round trip) with the
    distributions the lossy-path run (item 12) produces.
47. Strike the four audio TODO rows with evidence once the stack lands;
    never delete them.
48. Make the status-report skill drain-aware, or let the cadence pin count
    only reports older than a threshold (§e-7).
49. Add the late-report regression to the stack's E2E only if item 20 shows
    the panel on a real PBX: the unit pin is enough until then.
50. Items 1–14 are the actionable core; 15–49 are maintenance and ROADMAP
    fuel — harvest per docs-health's routing rigor, not as one batch.

## g) Questions I cannot figure out myself

1. **The queue.** 47 commits have been unpushed since 18:13 yesterday and
   the head is another session's `3cc8da67`, so the own-commits-only rule
   forbids every session to push; meanwhile two defects (`8442f774`) landed
   unseen and CI has been blind for 14 hours. Do you push now, do you tell
   me to push everything, or should the rule get a stall exception (say,
   any session may push after N hours)?
2. **The broken dev shell.** `8442f774` is another session's landing and
   has a two-minute fix either way: adapt `nix/devshell.nix` to the new
   nixpkgs (repair forward, keeps the Go 1.27.4 roll) or revert the lock
   bump (restores the 02:09 state and the dropped `go.sum` lines). I can do
   either; I did not touch a foreign landing without your word. Which one?
3. **The cadence pin.** This report is unarchived report 78 against a pin
   of 77, so `docs-gates cadence` is red from the moment it lands. The
   pre-drain names two READY reports, but READY only means the row gates
   pass: the 2026-12-12 candidate still carries 50 unstruck §f items. Do
   you want a real ANNOTATE pass on it first (every item struck or routed
   with evidence, then the manifest ritual; its own task), or do you
   accept the red cadence gate until a dedicated drain session?
