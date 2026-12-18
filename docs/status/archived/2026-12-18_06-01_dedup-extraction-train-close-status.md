# Dedup-extraction train — closing status report

> ARCHIVED 2026-12-18 (docs-health sweep): pre-drain verified (check-rows --strict + bare-rows green), drained for cadence (77 unarchived vs the 76 pin)

> STATUS: point-in-time snapshot. Claims verified as of **2026-12-18 06:01
> CET** at HEAD `6963ad11` (the pushed tip; the tree was clean at report
> time). This report closes the dedup-extraction train that began as the
> 2026-12-17 13:32 report (now archived at
> `docs/status/archived/2026-12-17_13-32_dedup-extraction-train-status.md`)
> and picks up its story: the closing battery, the size carve, the push
> and the CI verdict. Push/CI statements rot fastest — re-read
> `git ls-remote` and `scripts/ci-verdict.sh` before acting on them.

**Scope — verified here.** Every claim below was re-verified this session
with the named command or artifact: buildflow re-confirm **rc=0** with the
findings gate green (`/tmp/buildflow-confirm2.txt`, "findings gate green:
all remaining findings accepted via baseline suppressed=1"); the push
`dda71ca2..6963ad11 main -> main` with the pre-push hook's six-gate battery
green (docs-gates matrix all PASS inside the hook output);
`scripts/ci-verdict.sh 6963ad11` → **GREEN: CI (1 run(s)) concluded
success** at poll 5 (workflow-name-verified, pending classified apart from
red); `git ls-remote origin main` = `6963ad1130f3...` = `git rev-parse
HEAD`; `wc -c AGENTS.md` = 159,925 (ceiling 160,000), `wc -l` = 219
(linter count 220 ≤ 220);
`bash scripts/agents-md-carve-check.sh 2cdb2511 --evidence docs/evidence`
→ "carve-check: OK (old 21555 tokens, new+evidence 23221 tokens, evidence
files 3)"; `scripts/docs-gates.sh` fmt mode rc=0 AND `--check` mode rc=0,
matrix all PASS (twice this session: after the strikes, after the carve);
`go test ./internal/arch -run TestAgentsMdStaysReadable` ok; `erraudit lint
. --max` rc=0; the evidence file's dprint idempotence (fmt run twice,
byte-identical).

**Scope — NOT verified here.** (1) The extraction batch itself
(`e3b3ed80..da12675b`, the eleven scope helpers + joinederr + the two
templ row extractions) was verified by the earlier session's per-helper
contract tests and by this session's buildflow go-tests step, not
re-run individually. (2) The stack's browser E2E re-run for the templ
rows 39/61 served-markup change — the standing "served-markup changes
owe a fresh stack browser E2E" obligation is NOT re-verified in this
session's battery; the extraction was byte-preserving per the views
tests, but whether the train report adjudicated the obligation was not
re-read here (see b4). (3) CI internals beyond the workflow verdict —
read through `ci-verdict.sh`, not the run's job logs. (4) vulnix /
nix-build-verify — buildflow's rc=0 covers their verdict, their outputs
were not read. (5) The concurrent session's views growth / depthbudget
pin (3318 > 3313 healed on their side) — not re-measured. (6) The
buildflow timing-regression lines (+55–61% across six steps) — observed,
not adjudicated (`buildflow timings --regressions` not run).

---

## a) FULLY DONE

**The train's closing battery (the continuation of the 2026-12-17
report's §f):**

1. **Report §f strikes** — items 1–42 and 45 struck `~~text~~ → done
   2026-12-17 — evidence` via a python line-splice of the whole §f
   block; items 43/44 (stretch, owner's call) left open. This resolved
   the four freshness-flagged items (8, 11, 28, 39). Evidence: the
   archived report's struck rows; `annotate check-rows --strict` rc=0.
2. **Registry closing sweep append** — `docs/dedup-registry.md` sweep-log
   line (now line 322, 4,882 chars): the -t 3 numbers (owner's command
   75/0 vs the pinned run's 77/0; the v0.7.2 260/18 all-standing
   classes), CHANGELOG/INDEX/archive state, the buildflow verdict, the
   arch-red attribution, and the push+ci-verdict follow-up. Committed in
   `2cdb2511`, dprint-realigned (74+/83−).
3. **Archive ritual** — webphone has NO `docs/status/archived/MANIFEST.md`
   and NO `docs/status/README.md` (those are the crush-config-repo
   ritual; both steps are webphone N/A). The actual ritual ran: the
   stale prebuilt annotate binary rebuilt
   (`GOTOOLCHAIN=local GO111MODULE=off go build -o /tmp/annotool/annotate
   ~/.config/crush/skills/docs-health/assets/annotate.go`), check-rows
   --strict + bare-rows green, the ARCHIVED banner inserted after the
   title, `git mv` to `docs/status/archived/`, `scripts/status-index.py`
   regen ("wrote docs/status/INDEX.md (76 reports)") + `--check` rc=0.
   `docs/status/*.md` = 77 files (76 reports + INDEX).
4. **Battery commit `2cdb2511`** — "Dedup: the extraction train's closing
   battery", 3 files (registry, INDEX, report rename 99%), full narrative
   message with the repo's `💘 Generated with Crush` footer precedent
   (`14f0e1b1`). Staged+committed in one call (daemon-adversarial).
5. **docs-gates green in BOTH modes** — fmt mode rc=0 (dprint repaired
   the registry table) and `--check` mode rc=0 (matrix all PASS
   including `format`; a CI run must never certify a tree it just
   repaired). Cadence: 76 ≤ 76 ARCHIVE-HEALTHY, oldest 38d < 45d pin;
   the BLOCKED 76 list is the NEXT drain's candidates, not this
   train's.
6. **erraudit** — `nix develop -c erraudit lint . --max` rc=0 clean (the
   "no Go files"/"promoting directory" lines are informational).
7. **AGENTS.md line cap** — 221 → 219 wc lines (the linter counts
   wc+1, so its reading went 221 → 220 ≤ 220): the "2026-09-20 Stack
   input policy" and "Sanitization" owner-decision bullets merged into
   one line.
8. **AGENTS.md one-home helpers list** — the nine train helpers appended
   after `push.statusOK` (`api.noteCallScope`, `api.agentCallScope`,
   `api.transcriptScope`, `api.dialGateScope`, `server.faxIDScope`,
   `server.toastPartial`, `server.requireAdminThread`,
   `push.FcmSender.send`, `views.SettingsSection`), packages verified
   against the receiver types.
9. **lessons.md branded-IDs section** — "Branded IDs are structs, not
   strings — the emptiness check needs `.String()`" appended (the
   `domain.Extension` struct-wrapping-go-branded-id lesson; three
   compile errors in the train; never `.String() == "1001"` because
   String() renders `"Brand:value"`).
10. **Manual-push bar adjudication** — fired honestly: oldest unpushed
    commit `c3674be4` at 2026-12-17T17:48:23+01:00 (~6h > the 60-min
    bar); all 36 unpushed commits author "Lars Artmann"; the chain is
    all this train (the daemon's auto-commits of this session's own
    work); OWN COMMITS ONLY satisfied in content.

**The size carve (the re-confirm's one red, fixed):**

11. **The diagnosis** — buildflow re-confirm #1 (job 139) rc=69 on
    `test-race`: `TestAgentsMdStaysReadable` — AGENTS.md 160,239 bytes
    vs the 160,000 ceiling. The train base `9caf7585` stood at 159,954
    (46 bytes of headroom after the audio train's carve); the erraudit
    product-list correction plus the one-home addition (+285 net)
    crossed it. Measured across four revisions
    (`git show <rev>:AGENTS.md | wc -c`).
12. **The carve** — four edits to AGENTS.md: the one-home addition's
    redundant parenthetical compacted (the list preamble already carries
    "each with its own micro-test"), and three evidence chunks carved out
    of the erraudit bullet (the `errwrap.Join` retirement details, the
    NOLINT DECAY measurement "41 of 109 directives stale", the
    `authwiring.wrapf` worked example). Result: **159,925 bytes** (75
    bytes of headroom), 219 lines, the size test ok.
13. **The evidence home** —
    `docs/evidence/2026-12-17_agents-md-size-carve-dedup-train.md`:
    four sections, each naming the rule that stayed and the moved
    passage's one home, in the sibling file's proven style. The no-loss
    proof: `agents-md-carve-check.sh 2cdb2511 --evidence docs/evidence`
    → **OK** (old 21,555 tokens ⊆ new+evidence 23,221, 3 evidence
    files). The first run caught ONE dropped token (`contract` — the
    compaction's multiset 52→51); a fourth section recording the
    compaction verbatim restored it.
14. **The dprint rule-F fight** — the moved text is dense with adjacent
    inline code spans, and dprint's paragraph reflow eats the spaces
    around them (the rule-F damage class, reproduced live in-repo).
    Blockquotes and plain paragraphs both damaged it; FENCED code
    blocks survive verbatim (proven: dprint fmt twice, byte-identical —
    STABLE). The evidence file header records the lesson.
15. **buildflow re-confirm #2** — job 15F rc=**0**, findings gate green
    (1 baseline-suppressed finding, the known class).
16. **Push** — `dda71ca2..6963ad11 main -> main`; the pre-push hook's
    six-gate battery green (the hook judges the pushed commit; docs-gates
    matrix all PASS inside the hook's own output).
17. **CI** — `scripts/ci-verdict.sh 6963ad11` → GREEN: CI (1 run(s))
    concluded success (poll 5 ≈ 8 min; workflow-name-verified; the
    script's pending-classification kept the loop honest).
18. **End-state** — `git ls-remote origin main` =
    `6963ad1130f3e7bdbb3cf081013e6f8750726af1` = local HEAD.

---

## b) PARTIALLY DONE

1. **Stretch items 43/44 — left open ON PURPOSE (owner's call).** The
   train report's live remainder: (43) the `failWith(w, err, logMsg,
   userMsg)` helper — the toast/error pair duplication the detector
   still flags after the train; (44) a `scope-test-template` lessons.md
   note. Both adjudicated as owner decisions during the battery; both
   recorded open in the archived report's §f. Effort: S each.
2. **AGENTS.md headroom: 75 bytes.** 159,925 of 160,000. Structural
   fragility, not a defect: ANY future AGENTS edit that grows the file
   needs a same-commit carve or an evidence-backed ceiling raise (the
   test's own comment: "raising one needs its evidence in the same
   commit"). No policy says which. Effort: S to rule, recurring tax
   until ruled.
3. **Cadence: at the pin, one report from crossing.** 76 unarchived =
   the `max_unarchived` 76 pin; oldest 38d < the 45d threshold; READY 0
   / BLOCKED 76. THIS report lands the count at 77 > pin — the next
   sweep re-measures the pin (the documented pattern: "the way back
   down is the archive drain") or drains. The 2026-11-10 batch reaches
   45d on 2026-12-25; that is the natural drain date (~6 reports
   through check-rows --strict + bare-rows, gates-first).
4. **The stack browser E2E obligation for the templ rows 39/61.** The
   train's two templ row extractions (`1c9e78b0`, `3288cfe2`) changed
   served markup; AGENTS's standing rule says served-markup changes
   owe a fresh stack browser E2E. The extraction was byte-preserving
   (the views tests pin the rendered rows; the island-assets diff was
   verified empty in the battery), but this session did NOT re-verify
   that the train report adjudicated the obligation. Not re-read here
   (scope gap named above). Effort: M (the E2E run itself) / S (the
   re-read of the report's adjudication).
5. **The dprint lesson is half-recorded.** The evidence file header
   records the fenced-block rule for code-span-dense carved text. The
   OTHER half — the repro false-negative (see d1) — is durably written
   NOWHERE. Effort: S (one lessons.md line).

---

## c) NOT STARTED

1. **HARVEST of this report's §f** into TODO_LIST.md / ROADMAP.md
   (docs-health HARVEST) — the skill's own loop-closure rule; waiting
   on the owner's instructions (this report says WAIT FOR INSTRUCTIONS).
   Priority: wanted — §f is the harvest ground or it dies in a
   timestamped file.
2. **The dprint repro-discipline lessons line** (b5 above): check exit
   codes in repros; dprint resolves its config from the file's
   directory and exits 1 silently without it; repro in-repo. Not
   written. Priority: wanted — it cost two cycles this session and
   will cost the next person the same two.
3. **A pre-commit markdown damage check** — the daemon commits markdown
   continuously (it committed the damaged evidence bytes twice this
   session, see d2); a staged-blob check (dprint fmt + an F/spacing
   scan) would catch the class before commit. Not built. Priority:
   wanted — the class has now fired twice in two days (the 12-17
   audio train's §f rows, this train's blockquotes).
4. **The file-size gate disposition (§D10, noticed in context, not
   this train's)** — the full no-cache findings_gate fails on ~47
   `go-file-too-large` findings (the 350-line default arrived from
   BuildFlow's 2026-11-16 provider registration); the split-on-sight vs
   raise-cap vs warn-only posture call has sat since 2026-11-08 and
   BLOCKS release.sh's buildflow step. Not started. Priority: Critical
   (it gates the next release).
5. **AuditLog projection wiring** — the cqrs-htmx round-3 audit's last
   unwired projection (the in-memory ring, bounded to 10,000, upstream
   #32 closed shipped); consuming it is an owner call, not an upstream
   gap. Not started by design.
6. **erraudit JS-scope gating** — `erraudit lint` over
   `internal/web/assets/` is clean since 2026-11-20; making it GATING
   rides BuildFlow's JS-scope growth. Not started.
7. **go-cqrs-lite nested cap addressing** — `WithCapPerGroup` (ADR-0164)
   addresses one group; the per-CALL transcript floor (owner+call
   nesting) stays a hand loop. The only remaining reopen trigger in the
   fleet-libs registry. Not started (upstream ask territory).
8. **The registry sweep-log wall** — line 322 is now 4,882 chars of
   single-line sweep history dprint cannot wrap. Per-sweep sections
   would restore scan-ability. Not started.
9. **`ci-verdict.sh` pending-vs-red distinction** — the script answers
   rc=2 for BOTH red and pending (AGENTS documents the workaround:
   poll until it stops saying pending — this session's loop did exactly
   that). A `--pending` exit code or flag would remove the
   footgun. Not started.
10. **The evidence README convention note** —
    `docs/evidence/README.md` should carry the fenced-block rule for
    code-span-dense moved text (the sibling file's header carries it
    inline; the README is the discovery surface). Not started.

---

## d) TOTALLY FUCKED UP

_(Nothing is broken right now — everything is green. This section is the
radical-honesty pass over what went wrong DURING the work.)_

1. **The repro false-negative — two wasted cycles, my own methodology
   failure.** I wrote the evidence file's moved text as blockquotes;
   dprint's fmt step ate the spaces around the code spans; the annotate
   gate's F/spacing rule fired (3 findings). I then "reproduced" the
   damage twice in `/tmp` — `dprint fmt /tmp/dprint-test.md` — and both
   times the file came back unchanged, and I concluded "dprint doesn't
   eat these spaces". WRONG: dprint resolves its config from the file's
   directory; in `/tmp` there is no `dprint.json`, it exits 1 silently,
   and formats NOTHING. I never checked the exit code. The real damage
   was confirmed only when I copied a repaired line into
   `docs/evidence/zz-scratch-test.md` and ran dprint inside the repo —
   it ate the spaces. Severity: cost ~3 file rewrites + 2 docs-gates
   runs (~10 min) and nearly shipped a wrong lesson ("dprint doesn't
   damage this") into the evidence file. Root cause: not checking exit
   codes + not knowing the config-resolution rule. Mitigation: the
   in-repo repro (done); the lesson is recorded in the evidence file's
   header — but ONLY the fenced-block half (see b5).
2. **The evidence file shipped DAMAGED into git history twice.** The
   daemon auto-commits continuously; between my writes it committed the
   blockquote-damaged version AND the plain-paragraph-damaged version
   (the `chore: auto-commit` chain around `47480315`/`d23289d2`). The
   history therefore carries evidence text whose spaces dprint ate —
   the "VERBATIM" claim is false for those intermediate commits.
   Severity: cosmetic (the final version is green and canonical; the
   damage is self-documenting in the header) but it is the rule-F class
   riding a daemon commit, the second time in two days. Root cause:
   code-span-dense text written into markdown prose without knowing
   dprint's reflow behavior, while a committer that never asks was
   watching. Mitigation: the fenced-block final form (dprint-STABLE,
   proven). The systemic fix is f3's pre-commit check.
3. **The size ceiling was foreseeable and I missed it in the battery
   design.** AGENTS.md has a 160,000-byte ceiling test
   (`TestAgentsMdStaysReadable`); the train added ~330 bytes to that
   file (the errwrap correction + the one-home list) without running
   the arch package in the battery. The LINE cap surfaced first (the
   go-structure finding, fixed by the bullet merge); the BYTE cap
   surfaced only in buildflow re-confirm #1. One `go test
   ./internal/arch -run TestAgentsMd` — a sub-second command — would
   have caught it at battery design time. Root cause: the battery's
   item checklist enumerated the findings the earlier run REPORTED
   rather than the gates the changed files TOUCH. Mitigation: none —
   it cost one full buildflow cycle (~5 min) plus the whole carve
   detour.
4. **The carve multiset miss — `contract`.** The one-home compaction
   dropped the token `contract` (52 occurrences → 51, evidence file
   0); carve-check caught it on the first run (MISSING 1 tokens). The
   tool earned its keep, but I had the multiset math in front of me
   (I checked `extraction`, `train's`, `one-homes` — and `contract`,
   52 hits, read as "plentiful, covered") and still missed that
   plentiful-in-AGENTS only covers the OTHER 51. Root cause: treating a
   count as coverage without subtracting the edit's own removals.
5. **The 4,882-char registry sweep line.** The closing-sweep append
   grew the sweep-log line to 4,882 chars on one row — a wall of text
   dprint cannot wrap, in the file whose whole job is scan-able
   rulings. Not harmful; genuinely unread at the tail. Root cause: the
   append-per-run convention with no rotation.
6. **The buildflow timing regressions — observed, unadjudicated.**
   Six steps regressed +53–61% between the two re-confirm runs
   (nix-flake-check 79.6s → 123.6s et al.). One data point, probably
   host load (the concurrent session's VM tests were building), NOT
   proven. `buildflow timings --regressions` was never run. Root
   cause: none — it is the tool telling me something I chose not to
   read. Flagged honestly rather than filed.

---

## e) WHAT WE SHOULD IMPROVE

1. **Repro discipline: check the exit code; repro in-repo.** The
   dprint false-negative (d1) is the fleet-wide shape of a class: a
   repro that fails SILENTLY (missing config, missing binary, wrong
   dir) reads as "the tool agrees with me". Impact: two cycles this
   session, two more per future occurrence. Fix: every repro prints
   its exit code; dprint-family tools get an in-repo scratch file, not
   a /tmp copy. (Harvest ground: lessons.md + the docs-health skill's
   carve guidance.)
2. **AGENTS.md grow=carve policy.** 75 bytes of headroom is a coin
   flip. Impact: every future AGENTS edit pays an unplanned carve tax
   (this session's cost: the whole detour). Fix options: (a) a standing
   rule — an edit that grows the file carves an equal amount in the
   same commit; (b) an evidence-backed ceiling raise at the next
   natural carve; (c) leave the test to force it. Owner's call (g2).
3. **Battery ordering: cheap arch tests first.** `go test
   ./internal/arch` (size, depth budget, registry freshness, DOM
   contract) is sub-second and caught nothing this time — but would
   have caught the byte cap an hour earlier. Impact: a full buildflow
   cycle per miss. Fix: the train-end battery runs the arch package
   before buildflow, always.
4. **A pre-commit markdown damage gate.** The daemon commits markdown
   continuously and F/spacing damage has now fired twice in two days
   (d2 + the 12-17 audio train's §f rows). Impact: damaged bytes ride
   into history and the annotate gate reds a whole battery run over
   them. Fix: a staged-blob check (dprint fmt + F/spacing scan) in
   `.githooks/pre-commit` or a buildflow step the daemon's commits
   pass through.
5. **Carve ritual: a multiset pre-check of dropped tokens.** The
   `contract` miss (d4) is the class: a compaction's dropped tokens
   must each be covered elsewhere. Fix: before a carve commit, list
   the dropped tokens and grep each outside the edit site (or run
   carve-check against a scratch copy first — it is cheap).
6. **The registry sweep log: per-sweep sections.** Line 322 is a wall
   (d5). Fix: each sweep gets its own `###` section under a sweep-log
   heading; the line convention dies.
7. **The evidence convention belongs in the README.** The fenced-block
   rule lives in the sibling file's header; `docs/evidence/README.md`
   is the discovery surface a future carver reads first. Fix: one
   paragraph there.
8. **The HARVEST loop.** This report's §f is the harvest ground; the
   skill's rule says HARVEST after the report unless the session
   continues — this session's instructions say WAIT. The gap is the
   handoff itself: HARVEST now or fold it into the 2026-12-25 drain
   sweep (g3).

---

## f) NEXT — up to 50 things

Ranked by impact. Format: task — Impact/Effort/Category. Items 1–18 are
this train's residue and this session's observations; 19–32 are standing
items noticed in context while working (AGENTS.md, the registry, the
gates) — ROADMAP fuel, HARVEST applies extra routing rigor.

**Train residue and this session's observations:**

1. **HARVEST this report's §f** into TODO_LIST.md / ROADMAP.md
   (docs-health HARVEST; the loop-closure rule). — High/S/Documentation
2. **Stretch 43: the `failWith(w, err, logMsg, userMsg)` helper** — the
   toast/error pair duplication the detector still flags (owner's call:
   do or stay recorded-open). — Medium/S/Quality
3. **Stretch 44: the `scope-test-template` lessons.md note** — the
   scope-helper test shape as a reusable template (owner's call). —
   Low/S/Documentation
4. **lessons.md: the dprint repro false-negative** — exit codes in
   repros; dprint needs the repo config; repro in-repo (the b5 gap). —
   Medium/S/Documentation
5. **AGENTS.md grow=carve policy ruling** — 75 bytes of headroom; rule
   (a), (b) or (c) per e2/g2. — Medium/S/Documentation
6. **Stack browser E2E re-run for the templ rows 39/61** — the
   served-markup obligation (b4): first re-read the train report's
   adjudication, then run the stack E2E if owed. — Medium/M/Quality
7. **Pre-commit markdown damage check** — staged-blob dprint fmt +
   F/spacing scan so the daemon cannot commit rule-F damage (e4). —
   Medium/M/Quality
8. **File-size gate disposition (§D10)** — the 47 `go-file-too-large`
   findings: split-on-sight vs raise-cap vs warn-only; BLOCKS
   release.sh. — High/L/Quality
9. **Cadence drain 2026-12-25** — the 2026-11-10 batch reaches 45d;
   drain ~6 reports gates-first (check-rows --strict + bare-rows
   BEFORE each `git mv`), then the pin ratchets. — Medium/M/Cleanup
10. **Registry sweep-log wall → per-sweep sections** (e6). — Low/S/
    Cleanup
11. **`ci-verdict.sh` pending-vs-red distinction** — a `--pending`
    exit code so poll loops stop conflating the two (c9). — Low/S/
    Quality
12. **Adjudicate the buildflow timing regressions** — run
    `buildflow timings --regressions`, attribute the +55–61% line
    (load vs real) and record the verdict (d6). — Low/S/Quality
13. **`docs/evidence/README.md`: the fenced-block convention** for
    code-span-dense moved text (e7). — Low/S/Documentation
14. **Carve multiset pre-check tooling** — a scratch-copy carve-check
    or a dropped-token grep helper (e5). — Low/S/Quality
15. **The annotate binary staleness class** — the prebuilt
    `~/.config/crush/skills/docs-health/annotate` lacks check-rows/
    bare-rows/repair-mangle; the rebuild ritual is AGENTS-documented
    but manual; a build step in `scripts/docs-gates.sh` would own it.
    — Low/S/Quality
16. **The evidence file's one-home claims** — the four sections name
    one homes (CHANGELOG, lessons.md, git history); spot-verify the
    lessons.md pointers actually carry the facts before the next
    carve references them. — Low/S/Documentation
17. **depthbudget pin honesty check** — web/views 3318 > 3313 healed
    on the concurrent session's side; re-measure and confirm the pin
    still matches reality. — Low/S/Quality
18. **The arch-red attribution's follow-through** — the two pre-existing
    arch failures (depthbudget + TestAppWiresEveryServerDep "Routing
    is not wired") healed on the concurrent session's side; confirm
    `go test ./internal/arch` is green at HEAD as a whole (this
    session ran only the size test). — Low/S/Quality

**Standing items noticed in context (ROADMAP fuel):**

19. **AuditLog projection wiring** — the last unwired cqrs-htmx
    projection (owner's call; the ring is bounded 10,000). —
    Medium/M/Feature
20. **erraudit JS-scope gating** — clean since 2026-11-20; gating
    rides BuildFlow's JS-scope growth. — Medium/M/Quality
21. **go-cqrs-lite nested cap addressing** (owner+call) — the
    per-CALL transcript floor stays a hand loop; the registry's last
    reopen trigger; upstream ask territory. — Medium/L/Feature
22. **The per-call transcript floor loop → WithCapPerGroup nesting** —
    lands with 21. — Medium/M/Feature
23. **The push seam end-to-end** — verifiable only once
    webphone-android (P1 shell) and the stack's FS dialplan ring hook
    both exist. — Medium/L/Feature
24. **The govalid tool rebuild after a floor bump** — the
    stale-toolchain class (BuildFlow #56); standing procedure. —
    Low/S/Quality
25. **The vendorHash re-pin recipe** — `nix build
    .#webphone.goModules --rebuild` after ANY `go get`, blank-hash
    window = main-red window; standing procedure. — Low/S/Cleanup
26. **The clone detector version-pin discipline** — regenerate the
    baseline ONLY with the CI-pinned v0.7.2; the local v0.9/v0.10
    detectors identify different groups. — Low/S/Quality
27. **The GOEXPERIMENT=jsonv2 host leak** — neutralize per-command
    with `env -u GOEXPERIMENT`; a local-only red with that signature
    is the leak, not the code. — Low/S/Quality
28. **The PORT TRAP** — 127.0.0.1:18099 is dnsblockd's on this host;
    manual boots pick a verified-free port. — Low/S/Quality
29. **The markdown formatter ownership** — treefmt does NOT own
    markdown; the CI docs-gates battery DOES (via dprint); a
    TODO-strike edit can treefmt-clean and still red CI format. —
    Low/S/Quality
30. **The `nix fmt` cache caveat** — "0 files changed" is not proof of
    canonical bytes; the authority is the flake's format check. —
    Low/S/Quality
31. **The tw.css/login.css rebuild discipline** — `build-tw-css.sh`
    after EVERY app.css change (login.css inlines app.css); the
    script's TREEFMT_NO_CACHE=1 is load-bearing. — Low/S/Quality
32. **The island type gate authority** — `tsc -p . --noEmit` is the
    ONLY compiler authority; editor language servers report phantom
    errors. — Low/S/Quality

---

## g) QUESTIONS (up to 3 — things I cannot figure out myself)

1. **Stretch 43/44 — do or don't?** The `failWith(w, err, logMsg,
   userMsg)` helper and the `scope-test-template` lessons note were
   adjudicated "owner's call" during the battery and left recorded-open
   in the archived report's §f. Do you want them done (S each), or do
   they stay open as the report's permanent live remainder? I cannot
   answer because the adjudication was explicitly yours — the detector
   numbers say the failWith duplication is small enough to live with.
2. **AGENTS.md headroom policy — which ratchet?** 75 bytes stand
   between the next AGENTS edit and a forced carve. (a) a standing
   grow=carve rule (every growing edit carves an equal amount in the
   same commit), (b) an evidence-backed ceiling raise at the next
   natural carve, or (c) leave the test to force it each time? The
   test's comment says a raise needs its evidence in the same commit —
   but what counts as sufficient evidence for a raise versus carving
   is a judgment call, not a measurement.
3. **HARVEST now or fold into the 2026-12-25 drain?** This report's §f
   is the harvest ground, and the cadence pin crosses with it (77 >
   76). Do you want HARVEST run now (the skill's loop-closure rule),
   or folded into the 2026-12-25 drain sweep so the pin re-measure and
   the TODO routing happen in one pass?

---

_Report written at 2026-12-18 06:01 CET at HEAD `6963ad11`. The
auto-commit daemon picks this file up; the INDEX regen and any HARVEST
wait for the owner's instructions._
