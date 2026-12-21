# 2026-12-19 — Buildflow-green train: templ vendorHash, format drift, scoping test, docs-gates provider

> ARCHIVED 2026-12-21 (docs-health sweep): pre-drain verified (check-rows --strict + bare-rows green), harvested (the open forward rows live in TODO_LIST.md and ROADMAP.md), drained for cadence (82 unarchived vs the 76 pin)

> **Claims verified as of 21:25 CET 2026-12-19.** Tip-state and push claims rot fastest: a
> concurrent rail/UI train committed throughout the day, and the newest unpushed commit
> (`7d35935b`, 19:49) re-blanked templ's hashes AFTER this session's green verdict — see §c1/§g1.
> This report covers ONE session's work (`buildflow --fix --build-mode=full` on webphone, 16:28–18:34)
> plus what that session noticed. The rail train's own work is summarized where it intersected.

## TL;DR

The session started from `buildflow --fix --build-mode=full` failing **65/92 (exit 69)** with five
failed steps and ended **green (exit 0, 78/92)** at 18:34. Root causes, in order of discovery:
a daemon mid-recipe hash dance left templ's vendorHash wrong (same hash pasted into both lines),
three files with non-canonical bytes, ruff `S110` firing inside two justified bare `except` blocks,
and — behind the first run's skip cascade — a depth-budget pin the rail train raised mid-run,
a stray `./result` symlink (created by THIS session, own goal) feeding vulnix a foreign closure,
an island-scoping test contract broken by the rail train's deliberate unlayered shell rules,
and buildflow's docs-gates provider reading the corpus with the WRONG binary vintage (system vs
flake pin). All fixed and verified; the green verdict is a snapshot and the tip has since moved.

## a) FULLY DONE

1. **templ vendorHash restored** — `nix/packages.nix:41` back to
   `sha256-SI3Y7eqw+sLvBmRi7r4Oc30ovIKvFRGxdXF8fyKog9g=` (the value that was in the file before
   the 14:53 blanking; matches the `got:` from the failed derivation). Verified: `nix build
   .#templ --no-link` → EXIT 0. My own edit attempt lost a race ("file modified since read") —
   the concurrent session landed the identical fix at 16:29 (`a9c4e261`); I verified it instead.
2. **webphone vendorHash proven correct** — `nix build .#webphone.goModules --rebuild` → EXIT 0
   (`Yu9vc…` is genuinely webphone's hash; the daemon's fill had pasted it into templ's line too,
   which is why two identical lines existed and nix-hash-fix refused to auto-fix).
3. **templ↔go.mod pin parity re-verified** (21:25): go.mod `github.com/a-h/templ v0.3.1118` ==
   packages.nix `version = "0.3.1118"` — the AGENTS.md match-the-CLI-to-go.mod rule holds.
4. **ruff `S110` fixed** — added `S110` to the two existing justified `noqa` directives in
   `scripts/workflow-e2e.py:1519,1535` ("a dead page has no probe to stop" / "cleanup is best
   effort, the resync below owns it"). `ruff check scripts/workflow-e2e.py` → green.
5. **Format drift repaired and gate-verified** — `nix fmt` (TREEFMT_NO_CACHE=1) fixed
   `internal/web/assets/shell.js` (prettier reflow, 2 hunks); the other two drifted files
   (`shell_classes.go`, `i18n.go`) were fixed by the rail session's commit `060ad8ba` while I
   worked. Authoritative `scripts/format-check.sh` → EXIT 0.
6. **go.sum adjudicated** — buildflow's go-mod-tidy/go-mod-update "rewrote: go.sum" produced
   byte-identical output; tree was clean; nothing to revert or keep.
7. **TestTemplDepthBudget resolved** — `web/views` measured 3360 templ lines vs the 3350 pin
   (the rail train's nav growth). The rail session raised the pin 3350 → 3370 at 16:45:58
   (`6aee614f`, measured number + reason in the table comment, per the test's own protocol);
   my rerun had read the old pin at 16:38. Verified green on the raised pin.
8. **vulnix failure root-caused and cleared** — the step's scan target is the `./result` symlink;
   without it the step answers NOT APPLICABLE by design. The stray link (THIS session's own
   creation, see §d1) pointed at the go-modules closure; its bootstrap `binutils-2.46` CVEs made
   vulnix exit 2. Link trashed; step NA. Runtime closure stays owned by `nix run .#vulnix` +
   `webphone-vulnix-triage` (release.sh gate), per the documented policy.
9. **TestIslandGenericSelectorsAreScoped contract repaired (guard strengthened)** — the rail
   train moved `.wp-nav-phone` show/hide rules to app.css's EOF, deliberately unlayered
   (a layered hide rule loses to the utilities the JS-created phone slot copies — their comment
   explains it) and un-scopable under `.island` (shell nav, not island content). The test
   scanned marker→EOF, so their legitimate rules read as island violations. The test now bounds
   the island section at `@layer components`' closing brace and adds a NEW tail guard: post-layer
   rules must name only `wp-` classes (a planted `.card` violation is caught — control proven).
   Rail train bytes untouched; gofmt-clean; full `internal/web/assets` package green.
10. **docs-gates findings-gate resolved** — buildflow's provider ran PATH's `docs-gates` (the
    system binary, `/run/current-system/sw/bin`, vintage `36c8a7c`), which FAILS freshness +
    audit-all on the tree where the flake's pinned binary PASSES all five gates (freshness,
    audit-all, annotate, routing, cadence — full matrix green, measured side by side). This is
    the documented 2026-12-11 provider-path gotcha. Final run launched with the flake binary
    PATH-prefixed.
11. **Final verdict** — `buildflow --fix --build-mode=full --budget 15m --log-level warn --max-time
    15m` → **EXIT 0, 78/92** ("passed with warnings", 18:34 snapshot). All five original failures
    green; nix-build-verify green after four consecutive red runs; nix-flake-check (~136 s) green.
12. **Evidence retained** under `~/.cache/webphone-hash-fix/` (buildflow logs ×4, gomod-rebuild,
    templ-build, format-check ×2, docs-gates flake run).

## b) PARTIALLY DONE

1. **The green verdict is a snapshot, not a standing state.** The rail train (and at least one **→ TODO_LIST, the "Full `BUILDFLOW_NO_RESULT_CACHE=1 buildflow` run" row**
   further session) kept committing: `3e2e6991` (17:36 layout.templ + shell_classes.go),
   `ef461946` (17:41 depth-table comment), `85d0762a` (18:34:59), and post-session commits
   through `b4ce85df` (19:17, pushed) and `7d35935b` (19:49, unpushed — see §c1). No buildflow
   run has covered the tip since 18:34.
2. **Memory maintenance deliberately minimal.** The 14:53 hash incident is durably recorded in **→ TODO_LIST, the "File the BuildFlow nix-hash-fix placeholder-hash defect upstream" row**
   `TODO_LIST.md:80` by the concurrent session (with today's run ids; my planned row would have
   duplicated it — dropped per the no-duplication rule). NOT landed: an AGENTS.md recipe
   sharpening (`--no-link` in the documented goModules command; a fill-discipline clause) and an
   AGENTS.md line for the scoping test's new two-zone contract — both carry the known
   audit-flip risk (AGENTS/lessons prose tips `generic_df` bars after the fact and the
   pre-flight tool judges TODO rows only).
3. **vulnix steady state decided but not enshrined** — NA-when-no-result is today's de-facto
   behavior; neither a runtime-closure opt-in (`BUILDFLOW_VULNIX_RUNTIME_CLOSURE` env, supported
   by the provider) nor a `vulnix-whitelist.toml` waiver convention has been chosen.
4. ~~**Push discipline observed but not closed** — origin/main reached `b4ce85df` (19:17); exactly~~ done — pushed, 7d35935b on origin/main, CI green on f0206006
   ~~one commit sits unpushed (`7d35935b`, 19:49, another session's — the bar's OWN-COMMITS-ONLY~~
   ~~rule says tell the owner, not push).~~

## c) NOT STARTED

1. ~~**The current tip is broken again and nobody has fixed it in ~1.5 h**: `7d35935b` (19:49,~~ done — templ vendorHash filled in nix/packages.nix, CI nix build green on f0206006
   ~~daemon commit, NOT this session) re-blanked templ's `hash` + `vendorHash` to~~
   ~~`sha256-AAAA…` placeholders (the same mid-recipe commit defect, third occurrence today:~~
   ~~14:53 ×2 and 19:49). `git status` is clean, so the recipe's fill step has not landed —~~
   ~~either abandoned or a session is still mid-recipe. Until restored (`SI3Y7…`) every devshell /~~
   ~~prettier / nix-shell-env job on the tip is red.~~
2. **Stale BuildFlow binary** — the preflight advisory fired on every run (built at `0e03d48`, **→ TODO_LIST, the "Owner decisions pending" row**
   BuildFlow HEAD moved to `f6b744d` during the session). The prescribed fix
   (`nix build . && nix run .#reinstall` in the BuildFlow repo) was never run.
3. **Durable fix for the docs-gates provider mismatch** — the PATH prefix is per-invocation
   folklore; nothing makes buildflow prefer the repo's pinned binary.
4. ~~**CI verdict on the tip** — `scripts/ci-verdict.sh` was never run this session; the~~ done — CI run 50703591281 on f0206006 green (2026-12-21)
   ~~"check CI after every push" obligation was never exercised (no push by this session).~~
5. **GO-2026-7052** (govulncheck, symbol-level: net/http/httputil ReverseProxy excessive CPU
   with many trailers) — no affected-call-site assessment (httputil middleware / platform
   proxy surfaces), no fix path (Go toolchain bump?) and no TODO row opened.
6. **Timing-regression verdict unexplained** — ~35 steps +50–740 % vs baseline **→ TODO_LIST, the "buildflow timing-regression rebaseline on an idle host" row**
   (nix-hash-fix 587 ms → 4.9 s, tsconfig-check ×8, nix-flake-check 79 s → 136 s…). Concurrent
   sessions are the obvious confound; nobody profiled or re-baselined
   (`buildflow timings --regressions`).
7. **cadence tip-over** — `.docs-gates.json` cadence sits at exactly **76/76** unarchived **→ TODO_LIST, the "Full `BUILDFLOW_NO_RESULT_CACHE=1 buildflow` run" row**
   reports (oldest 39 d / 45 d). This report makes it 77 → the cadence gate goes RED until the
   next docs-health sweep archives ≥1 report (the ritual: annotate `check-rows --strict` +
   `bare-rows` BEFORE any `git mv`).
8. **docs/lessons.md entries** — the operator-side lessons of this day (result-poisoning by the
   recipe runner; the fill-both-lines failure shape) are recorded nowhere except this report.
9. **`.buildflow-baseline.json` split brain** — AGENTS.md says the baseline file was RETIRED
   2026-10-28 ("suppressed nothing and looked reviewed"); a 310 KB file dated Dec 3 exists and
   the rerun4 summary cites it ("1 accepted-noise finding already in baseline"). Nobody
   reconciled the ruling with the file's resurrection.
10. **`.docs-gates-preflight.json` hygiene rule enforcement** — the artifact was trashed
    manually per the documented rule; nothing automates the cleanup.

## d) TOTALLY FUCKED UP

1. **This session poisoned the vulnix step itself.** Ran `nix build .#webphone.goModules
   --rebuild` WITHOUT the `--no-link` that the surrounding AGENTS.md context prescribes
   ("Build with --no-link, and trash result when it appears" — written for exactly this trap
   on 2026-12-01). The stray `result` symlink made vulnix scan a foreign closure and fail the
   run. Cost: one wasted ~6-minute buildflow cycle plus the diagnosis time. The rule was in
   the file this session had read.
2. **Lost a race on the very file being fixed.** The packages.nix edit failed with "file
   modified since read" — the concurrent session landed the identical fix 77 seconds later.
   Their 14:53–14:56 commits were already in hand; checking fresh activity on that exact file
   before editing (or checking before every edit on a shared flake file, as the
   concurrent-sessions rules demand) would have avoided the collision entirely.
3. **Rerun 2 was partly wasted.** Launched while the rail train was mid-flight; its
   test-coverage failure (depth pin) was healed by their commit 8 minutes after my run's test
   step read the old pin. When a gate fails on a file another session recently touched, that
   file's newest commits should be checked BEFORE running own verification — this session
   diagnosed first and attributed afterwards.
4. **The docs-gates provider gotcha was missed for three runs.** The 3 error findings sat in
   every run's detect-only summary from run 1 onward, and the AGENTS.md gotcha (system binary
   disagrees with the flake pin, the 410-vs-0 class) was documented 2026-12-11. A 10-second
   flake-binary probe at first sighting would have saved a full ~8-minute cycle.
5. **Sloppy byte discipline on a formatter-owned file.** The plant-and-remove control for the
   new tail guard left a stray trailing newline (`}\n\n`) on app.css — which the daemon then
   committed — corrected only after comparing tail bytes against `2d404306`. A plant test
   should restore the exact prior bytes, not approximate them.
6. Cosmetic: a typo'd echo ("prefelight") in the pre-flight cleanup step — the artifact WAS
   trashed; recorded for honesty, not repaired.

## e) WHAT WE SHOULD IMPROVE

1. **The vendorHash recipe as documented is a trap.** It lacks `--no-link` on the rebuild
   command, and nothing says a fill must be per-derivation when two hash lines share a value.
   Both bit today; the AGENTS.md bullet should carry both clauses.
2. **nix-hash-fix / the fill step should refuse identical multi-line hashes loudly** (or **→ TODO_LIST, the "File the BuildFlow nix-hash-fix placeholder-hash defect upstream" row**
   auto-fix per attribute name). The defect recurred three times today (`bb77aa7c`/`fe7cdfd4`/
   `39a256c7` at 14:53–14:56, `7d35935b` at 19:49); TODO_LIST:80 owns the upstream ask.
3. **Session coordination on one tree** — two buildflow runs and a UI train raced all day; a
   lightweight "train in progress" convention (nextd queue claim, or a marker file) would
   prevent both wasted cycles and the 16:29 edit collision.
4. **Verify-then-attribute, not attribute-after-verify** — for any gate failing on a shared
   file, read that file's newest commits first.
5. **Detect-only findings should escalate once they gate.** docs-gates' 3 errors rode in the
   detect-only bucket for four runs before the findings-gate surfaced them; a summary line
   naming "errors present in detect-only tools" would make the mismatch impossible to miss.
6. **AGENTS/lessons prose edits have no safe pre-flight** — the tool judges TODO rows only;
   a corpus-aware pre-flight for AGENTS.md/lessons.md lines would unblock the memory protocol
   (several worthwhile lines went unwritten today for exactly this reason).
7. **The island-scoping doctrine should live in ONE place** — the two-zone contract currently
   lives in the test's comment; AGENTS.md's CSS bullet still describes one zone.
8. **Evidence-log hygiene is ad hoc** — `~/.cache/<topic>/` worked, but the app.css plant
   round-trip shows the tree itself needs the exact-bytes discipline (restore from git, not
   by re-deriving).

## f) NEXT (grouped; ~40, session-scoped, highest-impact first)

**Tip repair + verification (do first)**

1. ~~Restore templ's `hash`/`vendorHash` in `nix/packages.nix` (`SI3Y7…` / confirm `Yu9vc…` for~~ done — templ vendorHash filled in nix/packages.nix, CI nix build green on f0206006 (2026-12-21)
   ~~webphone) — the 19:49 blank broke the devshell on the tip — OR confirm the 19:49 recipe~~
   ~~session is about to fill it (§g1).~~
2. Re-run `buildflow --fix --build-mode=full` (flake docs-gates PATH-prefixed) on the settled **→ TODO_LIST, the "Full `BUILDFLOW_NO_RESULT_CACHE=1 buildflow` run" row**
   tip to re-certify the green verdict against the rail train's post-18:34 commits.
3. ~~Resolve the push queue: exactly one unpushed commit (`7d35935b`); decide push-vs-hold~~ done — pushed, 7d35935b on origin/main, CI green on f0206006
   ~~(§g2), then `scripts/ci-verdict.sh <sha>` per the push ritual.~~

**Docs-health (cadence is tipped over by this report)**
4. ~~Archive ≥1 docs/status report through the full ritual (annotate `check-rows --strict` +~~ done — six READY reports archived 2026-12-21 (docs-health sweep)
~~`bare-rows` gates FIRST, `> ARCHIVED` banner, `archived/MANIFEST.md` row, live-table~~
~~removal) to bring cadence back under 76.~~
5. ~~`python3 scripts/status-index.py` regen so this report is indexed; then the~~ done — index regenerated by the 2026-12-21 docs-health sweep
~~`scripts/docs-gates.sh` battery (`--check` mode) to certify the corpus.~~
6. Land the AGENTS.md vendorHash recipe clauses (`--no-link`; per-derivation fill) via the
docs route chosen in §g — weighing the audit-flip risk each edit carries.
7. Land the one-line AGENTS.md update for the scoping test's two-zone contract.
8. Reconcile the `.buildflow-baseline.json` split brain (retired 2026-10-28 ruling vs the
Dec 3 file buildflow cites) — retire it properly or amend the ruling.
9. docs/lessons.md: the result-poisoning variant + the fill-both-lines incident shape.

**BuildFlow / tooling**
10. Rebuild + reinstall the BuildFlow binary (`nix build . && nix run .#reinstall` in **→ TODO_LIST, the "Owner decisions pending" row**
`/home/lars/projects/BuildFlow`), then confirm the binary-freshness advisory clears and
`type -a buildflow` resolves the profile binary (BuildFlow#81 shadowing).
11. Make the docs-gates provider prefer the repo's pinned binary (BuildFlow-side change or a
repo-side wrapper) — §g3.
12. Investigate the timing regressions: `buildflow timings --regressions` on a quiet machine, **→ TODO_LIST, the "buildflow timing-regression rebaseline on an idle host" row**
re-baseline, and decide which of the +50–740 % steps are load noise vs real.
13. Chase the `io-history-ratchet` preflight warn (36 files hashed vs median 3; `--profile-io`).
14. Decide vulnix's steady state: runtime-closure mode (`BUILDFLOW_VULNIX_RUNTIME_CLOSURE`),
a committed `vulnix-whitelist.toml`, or NA-today enshrined in `.buildflow.yml`.
15. Assess govulncheck GO-2026-7052 (ReverseProxy trailers CPU): name the affected call sites,
check whether the pinned Go clears it, open a TODO row with the verdict.
16. Consider a session-lock/marker convention for concurrent buildflow runs on one tree.
17.Automate the `.docs-gates-preflight.json` cleanup (or move the artifact out of the repo).

**Rail-train follow-through (observed, not owned by this session)**
18. ~~Confirm the rail train ran `templ generate` after its 17:36 layout.templ edit (go-generate~~ done — scripts/templ-generate.sh --check rc 0 on 2026-12-21
~~passed at 18:34; anything committed after needs the regen).~~
19. Fresh stack browser E2E for the rail train's served-markup changes (the DOM-contract **→ TODO_LIST, the "Stack browser E2E for the frame" row**
obligation after markup changes).
20. ~~Visual pass over the phone-slot show/hide relocation (`scripts/ui-capture.py`, LOCAL-ONLY)~~ done — re-seen in the 2026-12-21 frame captures (desktop and mobile, eight call states)
~~— the rules moved layers; the look must be re-seen, not assumed.~~
21. Depth-budget ratchet direction: the rail train raised `web/views` 3350 → 3370 (+14 for the
extraction); schedule the next re-measure per the MEASURE-FIRST protocol.

**Product/security backlogs noticed this session**
22. GO-2026-7052 follow-through (see 15) — same item, security lane.
23. go-auto-upgrade's 89 findings (samber/lo adoption suggestions etc.) — fleet-policy
decision, one ruling in the fleet-libs registry rather than per-site rewrites.
24. ~~go-structure-linter's `openapi_golden_test.go` testdata suggestion — tiny refactor~~ done — a struck TODO_LIST row records the openapi golden suggestion as a confirmed false positive
~~decision (info-level).~~
25. nix-checker's vendorHash/hash-extraction suggestions (the nvfetcher ergonomics ask) — declined
by repo convention; consider a one-line ruling note so the findings stop recurring.
26. ~~cqrs-lint armed keeps (13) — standing owner policy; next monthly re-measure per the~~ done — the watch calendar monthly tier re-measure and the AGENTS.md armed-keeps policy carry it
~~watch calendar.~~
27. ~~art-dupl 222 / branching-flow 103 — known accepted noise; next quarterly baseline audit.~~ done — the watch calendar quarterly buildflow re-check row carries it

**Hygiene**
28. ~~Full local `go test -count=1 ./...` on the settled tip (this session relied on buildflow's~~ done — go test ./... 42 packages ok and CI go test -race success, 2026-12-21
~~shuffled suites — equivalent, but one direct run on the final state is cheap insurance).~~
29. `nix flake check` on the settled tip (covered by buildflow's detect step at 18:34; the tip **→ TODO_LIST, the "Full `BUILDFLOW_NO_RESULT_CACHE=1 buildflow` run" row**
has moved).
30. ~~Island type gate + island JS tests on the settled tip (`tsc -p . --noEmit` is the only~~ done — tsc -p . --noEmit rc 0 and the island specs 443 passed on the 2026-12-21 tip
~~authority).~~
31. Confirm no stray `result` symlinks exist after any future nix build in this repo (the
2026-12-01 rule, violated once today — a `ls result` habit before buildflow runs).
32. Keep `~/.cache/webphone-hash-fix/` evidence until the incident is closed in lessons.md.

**Owner-decision queue (surfaced, not actionable by a session)**
33. ~~The samber-do health-honest-probes P0s (harvested in TODO_LIST per the 2026-12-02 review).~~ done — the samber-do and health review harvest rows are struck done (2026-12-03)
34. The AuditLog READ projection consumption call (bounded ring is in the pin; consuming is **→ TODO_LIST, the "Owner: four scope calls" row**
an owner call per AGENTS.md).
35. D4 admin delegation (write-shaped admin actions remain REJECTED by design). **→ TODO_LIST, the "Delegation + roles (D4)" row**
36. The `.buildflow.yml` file-size gate §D10 disposition (sitting since 11-08; blocks **→ TODO_LIST, the "BuildFlow file-size-check disposition" row**
release.sh's buildflow step in full no-cache mode).
37. The fleet-frame go-appkit asks — re-rule when a tag ships the three closed asks (#59-#61). **→ TODO_LIST, the "Owner: go-appkit re-rule" row**
38. The chat-network v2 fences (signal compose, matrix attachments) — standing plan items. **→ TODO_LIST, the "Lane v2 fences" row**
39. Datastar / PWA / native-shell seams — untouched, listed only because they were visible in
the corpus this session touched.

## g) QUESTIONS (unanswerable from the repo alone)

1. ~~**Is the 19:49 recipe session still alive?** `7d35935b` re-blanked templ's hashes and the~~ done — answered by the 2026-12-21 docs-health sweep, five fresh reports harvested and six READY reports archived
   ~~fill never landed; `git status` is clean. If that session is mid-recipe I must not race it~~
   ~~(that collision already cost a cycle at 16:29). Restore the hashes now, or wait — and if~~
   ~~wait: for how long before I treat it as abandoned and restore myself?~~
2. ~~**Push decision for `7d35935b`:** it is the only unpushed commit, it is 1.5 h old, and it~~ done — answered by events, pushed and CI green on f0206006
   ~~leaves origin's next state with broken templ hashes. Push as-is (red CI is the honest~~
   ~~signal), restore-then-push, or hold for the owning session? (The bar's OWN-COMMITS-ONLY~~
   ~~rule is why this is yours, not mine.)~~
3. **How should the docs-gates provider mismatch be fixed durably?** BuildFlow-side (prefer a
   repo/workspace-pinned tool binary when the project pins one — you own both repos), or
   keep the per-invocation `PATH=` prefix as documented folklore in AGENTS.md?

## Appendix — evidence

- `~/.cache/webphone-hash-fix/gomod-rebuild.log` — webphone goModules `--rebuild` EXIT 0.
- `~/.cache/webphone-hash-fix/templ-build.log` — templ build EXIT 0 (post-hash-fix).
- `~/.cache/webphone-hash-fix/format-check2.log` — authoritative format check EXIT 0.
- `~/.cache/webphone-hash-fix/buildflow-rerun{,2,3}.log` — the three red runs (77/92, 76/92,
  76/92 + findings-gate) with their step failures.
- `~/.cache/webphone-hash-fix/buildflow-rerun4.log` — the green run (EXIT 0, 78/92).
- `~/.cache/webphone-hash-fix/docs-gates-flake.log` — flake binary: all five gates PASS.
- Key commits: `a9c4e261` (templ hash restored), `6aee614f` (depth pin 3370), `060ad8ba`
  (shell_classes/i18n fmt), `2d404306` (wp-nav-phone unlayered move), `7d35935b` (re-blank,
  unpushed), `85d0762a` (this session's test-contract + CSS byte fixes, via daemon).
