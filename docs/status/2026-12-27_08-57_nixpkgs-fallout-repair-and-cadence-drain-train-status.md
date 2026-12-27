# nixpkgs-bump fallout repair + cadence drain — the 2026-12-26/27 train

**Scope line — verified here:** the buildflow exit-69 root cause and its repair
(commits `30b73bee`, `317b301a`, `1ced9c0a`, verified by `nix build .#templ` +
`nix build .#webphone.goModules` + `nix build .#checks.x86_64-linux.webphone-oauth2`
exit 0 and a full `nix flake check` "all checks passed"); BuildFlow#150 and #151
filed and confirmed through the GitHub web ack, drafts at
`docs/drafts/2026-12-26_buildflow-issue-*.md`; the docs-gates cadence drain —
eight reports archived gates-first (222 open rows adjudicated via two read-only
adjudication subagents, per-row evidence spot-checked by me before writing),
`docs-gates --check` exit 0 with cadence 67/76 and oldest 45d = the pin; six
DF-drift audit items resolved inline (audit-all 0 unharvested); AGENTS.md
carved to 159,948 bytes under the 160,000 pin (`TestAgentsMdStaysReadable` green);
two pushes under the bar (`1a27ddbb..3b632a65`, then `3b632a65..c3dd571a`),
both pre-push batteries green, and `scripts/ci-verdict.sh` answered GREEN
(concluded success) on BOTH tips, polled to terminal.

**Scope line — NOT verified here:** the race suite
(`go test -race -shuffle=on`) was NOT re-run serially (skipped as optional
pre-push proof; the pushed content is docs-only past the flake-check-green
point, but the suite itself did not run); prod (`pbx.artmann.tech`) was NOT
probed this session (no deployment happened; the trains are CI-green only);
the BuildFlow issue drafts' BANNERS are deliberately UNCHECKED
(`verify-before-filing` was applied to the diagnosis, but the two filed issues
still await the owner's own triage and any upstream fix landing is unverified);
the full `buildflow` verify battery was NOT re-run to the end on a quiet host —
the one full attempt died in five resource-starvation steps (my own parallel
nix builds, load 96.65) and was not repeated. All claims below rest on this
session's own commands and the two subagent evidence reports. HEAD at report
time: `c3dd571a`.

## a) FULLY DONE

1. **Templ vendorHash clobber repaired** — `nix/packages.nix` templ pin
   restored to `sha256-SI3Y7eqw…` (the nix-hash-fix refill had written
   webphone's `Yu9vc…` into it); verified by `nix build .#templ` exit 0 and
   `nix build .#webphone.goModules` exit 0. Committed `30b73bee`.
2. **VM sphinx-docs fallout fixed** — `documentation.enable = false` added to
   all three VM tests (`nix/vm-tests/webphone-{oauth2,error-drill,backup}.nix`);
   the `webphone-oauth2` VM test ran green end-to-end (3m6s, full VM), the
   other two closures verified doc-free. Committed `317b301a`.
3. **Devshell eval blocker fixed** — `pkgs.python312Packages.bandit` →
   top-level `pkgs.bandit` (same 1.9.4 on py3.14) in `nix/devshell.nix`; the
   refusing `python3.12-sphinx-9.2.0` derivation is out of the devshell
   closure; `nix flake check` = "all checks passed" on the committed content.
   Committed `1ced9c0a`.
4. **BuildFlow skip_steps with dated reopen triggers** — `lychee`,
   `pyupgrade` (provisioning shells evaluate the refusing sphinx) and
   `tc-css-check` (cannot see webphone's `.css.input` convention) in
   `.buildflow.yml`. Committed with #151's rationale.
5. **BuildFlow#150 filed** — "nix-hash-fix clobbers sibling vendorHash after
   a lock bump"; evidence = the webphone commit chain `9952939b→06237a18`;
   the repo's own multipackage/sibling/canary tests pass at HEAD, so the
   sequence evades upstream tests. Draft committed.
6. **BuildFlow#151 filed** — lychee/pyupgrade provisioning shells die on the
   sphinx eval refusal. Draft committed.
7. **Cadence drain tranche 1** — the 2026-11-10 trio (16-03 trunk-screened,
   19-14 trunk-wire, 23-44 buildflow triage) archived gates-first: 85 rows
   adjudicated inline (68 done, 2 WONT, 7 routed, 2 routed-new, 5 NOT-DO,
   1 unverifiable-as-NOT-DO); four cross-repo TODO rows minted with
   `repo:` tags. Commit `1b867d56` (strikes rode daemon `7e5ecd2d`).
8. **Cadence drain tranche 2** — the 2026-11-11 quintet (00-36, 00-45, 15-18,
   16-02, 16-44) archived: 117 rows adjudicated (80 DONE, 15 routed,
   2 routed-new, 6 NOT-DO, 2 WONT + 12 §a rows I adjudicated myself after the
   subagent missed that table). Commit `f0e11316`.
9. **Cadence back inside its pins** — 67 unarchived (pin 76), oldest 45d
   (pin 45d); `docs-gates --check` exit 0 after both tranches.
10. **AGENTS.md carved under its ceiling** — my two new rule bullets pushed
    the file to 160,909 bytes (pin 160,000, `TestAgentsMdStaysReadable` red);
    the war-story halves moved to `docs/lessons.md`, rules kept compact:
    159,948 bytes, arch pins green.
11. **CHANGELOG `[Unreleased]` line** for the nix product changes (VM tests +
    devshell), satisfying `changelog-guard` on the pushed range.
12. **Six DF-drift audit items resolved inline** — the SMS 422 trio → the
    landed `gateway.SelfSendRejection` 422 arm; the M9 cap spec → its shipped
    pin; the 2026-12-03 "full buildflow --fix" item → this train's repair;
    the nix-build-verify 86% stat → routed to the new `nix-build-verify-stat`
    TODO row. audit-all: 0 unharvested.
13. **Both pushes CI-green** — `3b632a65` and `c3dd571a` each concluded
    success via `scripts/ci-verdict.sh` (the workflow-verified reader),
    ~6 min conclusion time each.

## b) PARTIALLY DONE

1. **The full buildflow verify on a quiet host** — works: every individual
   gate has passed at least once this train (flake check, docs-gates, arch
   pins, smoke-class gates inside the push battery). Missing: one clean
   end-to-end `BUILDFLOW_NO_RESULT_CACHE=1 buildflow --build-mode=full` on an
   idle machine; the only attempt ran parallel to my own nix builds and died
   in five starvation steps. Blocker: none but machine quietness. Effort: M
   (15 min + an idle window).
2. **The 2026-11-12 cluster drain** — works: the drain method is proven twice
   (tranches 1+2). Missing: the eight 2026-11-12 reports now sit AT the 45d
   edge and will breach it tomorrow; each needs the same adjudicate →
   per-cell write → gate → archive cycle (~70+ rows by the tranche-2
   pattern). Blocker: none. Effort: L (a session-scale tranche).
3. **AGENTS.md headroom** — works: the file is under the ceiling again.
   Missing: only ~52 bytes of headroom remain; the next rule-addition
   re-breaches it. A real carve train (evidence moves per
   `scripts/agents-md-carve-check.sh`) is still owed. Effort: M.
4. **The 18-08 drain-train TODO row** — updated with this train's progress
   and the per-cell-strike lesson; its REMAINS clause now points at the
   2026-11-12 cluster via `scripts/status-predrain.sh`. The row is current,
   but the underlying drain continues tranche by tranche.

## c) NOT STARTED

1. **Upstream FIXES for #150/#151** (as opposed to the filed reports) — a
   nix-hash-fix per-target hash integrity check and a provisioning-shell
   sphinx escape. Not started; waiting on owner triage of the two issues
   (they live in the owner's repo; filing was the sanctioned step).
2. **Serial race-suite proof** (`go test -race -count=1 -shuffle=on`) — not
   run at all this train; CI runs the plain suite, the race lane ran last
   train. Priority: low (docs-only delta), but it is the one unexercised
   pre-push proof the checkpoint listed.
3. **The `table-damage` would-repair row** — `repair-mangle --dry-run`
   reports 1 repairable row in
   `docs/status/2026-12-04_19-20_health-followup-…status.md` (pre-existing
   mangle, gate still green). Not touched this session; S effort.
4. **The daemon-commit narrative split** — the struck reports landed in
   daemon `chore:` commits (e.g. `7e5ecd2d`) before my narrative tranche
   commits; history is correct but the narrative is split. No start made on
   any process fix (see §e-2).

## d) TOTALLY FUCKED UP!

1. **I destroyed my own annotated tranche with the formatter.** Severity:
   cost ~30 min + one restore; no data lost (specs survived in /tmp). Root
   cause: I annotated the 85-row trio with `status-items` WHOLE-LINE strikes
   despite the canon warning that table rows must be struck PER CELL
   ("a formatter pass re-wraps whole-row strikes … can DROP cells") — the
   docs-gates fmt pass then mangled all three files into `| ~~ |` partials
   with verdicts stripped, and the good state existed only in my working
   tree (the daemon had not yet committed it). Recovery: the canon's
   restoration order (HEAD first, re-annotate, re-verify) via an
   `ALLOW_GIT_DESTRUCTIVE` restore + full re-write through the per-cell
   `repair` writer. The lesson is now recorded in the drain-train TODO row
   and `docs/lessons.md`-adjacent notes; the tooling lesson for every future
   drain: **per-cell `repair` + `repair-partial`, never `status-items`, for
   table rows.**
2. **I skipped the TODO pre-flight on a row REWRITE.** Severity: one wasted
   verify cycle + six historical items flipped to DRIFT (audit-all red past
   its 0 pin). I pre-flighted the five NEW rows (SAFE) but rewrote the
   18-08 drain-train row without a pre-flight; the rewrite's new tokens
   crossed the generic-DF bar for six old items. Fix took a full annotate
   round (six inline verdicts). The canon says "pre-flight EVERY new
   TODO_LIST line" — a rewrite is new lines. Recorded here so the next
   session does not repeat it.
3. **I ran a full gate verify under self-inflicted load.** Severity: one
   lost 15-min buildflow run and a phantom-red diagnosis detour. The
   starvation run (5 steps "failed": go-mod-parity, govulncheck, nix-build,
   nix-build-verify, nix-flake-check "waiting for another Nix process") was
   my own parallel nix builds (load 96.65), not the tree. Gates run
   serially on a quiet machine — the rule exists and I paid to re-learn it.
4. **I dispatched a subagent over a table I already knew was unadjudicated.**
   Severity: one extra round-trip. My pre-dispatch sizing pass showed the
   16-44 report's 12-row §a table UNTOUCHED, but my dispatch prompt listed
   only its §b table; the subagent correctly adjudicated exactly what I
   named. I caught it at gate time (bare-rows named lines 23-24) and
   adjudicated the 12 rows myself — but the miss was in my prompt, not the
   subagent.
5. **AGENTS.md ceiling breach was self-inflicted.** My own two additions
   pushed the file 909 bytes over the pin, refusing the first push
   (pre-push `pins` gate). Not damage — the gate worked exactly as
   designed — but I added ~2,500 bytes of rule prose without checking the
   budget first, then carved under time pressure. The carve bought only
   ~52 bytes of headroom (see §b-3).

## e) WHAT WE SHOULD IMPROVE!

1. **Make the per-cell strike rule mechanical.** The canon paragraph exists
   but lives in a wall of text; this train proves sessions rediscover it by
   paying the mangle tax. Suggested fix: `status-items` could refuse (or
   warn) when the resolved line is inside a markdown TABLE and no
   `repair`-style spec was used — the writer knows the line shape. Until
   then: the drain-train TODO row now carries the recipe ("per-cell
   `repair` … `repair-partial` for pre-struck rows"), and this report's §f
   row points at it.
2. **Tranche commits vs the daemon.** The daemon committed the struck
   reports mid-flow (its chore commits are fine content-wise), so my
   narrative tranche commits carried only banners + moves. Suggested fix:
   stage + commit the tranche IMMEDIATELY after `repair` + gate check,
   BEFORE any fmt pass — the fmt pass is what triggers the mangle risk AND
   it is where the daemon's sweep raced me this train.
3. **Pre-flight must cover rewrites.** The pre-flight habit is anchored to
   "new TODO rows"; rewrites of existing rows change living-doc tokens just
   the same. Suggested fix: a one-line addition to the docs-gates section of
   AGENTS.md ("row REWRITES pre-flight too"), or `--pre-flight` could diff
   living-doc lines rather than only model additions (upstream ask).
4. **Subagent dispatch prompts should carry my sizing evidence.** I run a
   sizing pass (check-rows per file) BEFORE dispatching adjudication
   subagents; embedding its full output (every untouched table, not just
   the intended one) into the prompt removes the miss class from §d-4.
5. **Budget-check before AGENTS.md rule prose.** Adding rules without
   checking `wc -c` against the pin turns every rule addition into a carve
   train. Suggested fix: append rules as one-liners with a docs/lessons.md
   pointer (the carve pattern), never as full narrative bullets.
6. **Gate serially, verify once.** The starvation detour suggests a hard
   rule worth keeping visible: before any full battery, `nix jobcontrols`-style
   check that no other nix build of mine is running (in practice: no
   background `nix build` jobs, load < ~4).

## f) Up to 50 things we should get done next

<!-- check-rows:ledger -->

| #  | Task                                                                                                                                                                                        | Impact | Effort | Category      |
| -- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ | ------ | ------------- |
| 1  | Owner triage of BuildFlow#150 (nix-hash-fix sibling clobber) — confirm the ruling and decide fix-vs-wont                                                                                    | High   | S      | Decision      |
| 2  | Owner triage of BuildFlow#151 (provisioning sphinx refusal) — the skip_steps reopen triggers hang on it                                                                                     | High   | S      | Decision      |
| 3  | Drain the 2026-11-12 cluster (8 reports at the 45d edge) with the proven per-cell recipe before they breach the cadence pin                                                                 | High   | L      | Documentation |
| 4  | One clean full `buildflow --build-mode=full` verify on a quiet host (the starvation attempt never produced an end-to-end verdict)                                                           | High   | M      | Quality       |
| 5  | AGENTS.md carve train: move evidence mass out per `scripts/agents-md-carve-check.sh` to buy real headroom (52 bytes left)                                                                   | High   | M      | Documentation |
| 6  | `repair-mangle` the one repairable row in `docs/status/2026-12-04_19-20_…` (the dry-run names it; gate still green)                                                                         | Medium | S      | Cleanup       |
| 7  | Serial race-suite proof (`go test -race -count=1 -shuffle=on -timeout=15m` inside nix develop) — the one unexercised pre-push proof                                                         | Medium | M      | Quality       |
| 8  | nix-build-verify-stat: triage and own the chronic nix-build-verify failure stat (TODO row minted this train; the starvation run re-flagged it)                                              | Medium | M      | Quality       |
| 9  | buildflow-binary-refresh: decide the binary lifecycle (TODO row minted; installed e23ff3d4 vs moving HEAD)                                                                                  | Medium | S      | Decision      |
| 10 | pstn-denied-surface (repo: pbx-artmann): the spoken denial-reason line at the next dialplan touch (TODO row minted)                                                                         | Low    | M      | Feature       |
| 11 | inbound-health-ruling (repo: pbx-artmann): owner ruling on six weeks of zero inbound CDR rows (TODO row minted)                                                                             | Medium | S      | Decision      |
| 12 | stopgap-tripwire-decision (repo: pbx-artmann): api-dial defer-until-fix vs promote — the tripwire FIRED 2026-11-18 (TODO row minted)                                                        | High   | S      | Decision      |
| 13 | swiss-did-reqgroup (repo: pbx-artmann): order the CH 0800 or drop the Swiss presence ask (TODO row minted)                                                                                  | Low    | S      | Decision      |
| 14 | lychee-redirect-display (owner-gated): recheck newer lychee for local redirect-URL naming, file the display-gap issue                                                                       | Low    | S      | Bug           |
| 15 | synctest-bubble-hazard: one docs/lessons.md row for the fax-archiver synctest bubble hang (TODO row minted)                                                                                 | Low    | S      | Documentation |
| 16 | Upstream ask (annotate): warn when a keyed writer resolves a line inside a markdown table without per-cell semantics — the §d-1 mangle class                                                | Medium | S      | Tooling       |
| 17 | Upstream ask (docs-gates): `--pre-flight` that models row REWRITES, not only additions — the §d-2 flip class                                                                                | Medium | S      | Tooling       |
| 18 | OWNER legs pack: A3.4 Telnyx reply send, C3.2 inbound mobile call, E3 weekly_talk_budget number, E5.2–E5.4 hikaru passkey legs, E6 first real fax (all routed to the TODO "OWNER legs" row) | High   | M      | Decision      |
| 19 | Stale-prod lane stance vs prod v2.15.0 (TODO row; the v2.13.0-era checks this train adjudicated are superseded)                                                                             | Medium | S      | Quality       |
| 20 | Re-pin the cadence oldest-age AFTER the 11-12 cluster clears (ratchet direction down; needs the re-measure evidence per the canon)                                                          | Low    | S      | Documentation |
| 21 | Verify the four new `repo:`-tagged TODO rows merge-by-reference habit: when pbx-artmann/BuildFlow history shows the fix landed, tick them with the footer-grep proof                        | Low    | S      | Process       |
| 22 | Consider recording the "gates serially on a quiet host" rule beside the starvation lesson in AGENTS.md § Buildflow (one line; check the ceiling budget first)                               | Low    | S      | Documentation |
| 23 | `docs/status-predrain.sh` output vs the 11-12 cluster: confirm the script's candidate list matches the eight files the cadence gate now names                                               | Low    | S      | Tooling       |
| 24 | Feature-flag audit of the three buildflow skip_steps: each reopen trigger is dated; sweep them at the next BuildFlow release that ships sphinx/provisioning fixes (#151's landing class)    | Low    | S      | Process       |

**HARVEST note:** rows 1-2, 5-9, 11-15 and 18-19 already exist as TODO_LIST
rows minted this train (the `repo:`-tagged routes and the new coins) — HARVEST
should tick merge-by-reference against TODO_LIST rather than duplicate them.
Rows 3-4, 6-7, 16-17, 20-24 are new asks from this session (16-17 are upstream
asks, not webphone work — route to the BuildFlow repo when picked up).

## g) Top 3 questions I cannot answer myself

1. **Should the daemon be allowed to commit `flake.lock` at all?** This
   train's root cause is a daemon-committed lock bump that no gate verified
   (the commit-msg guard cannot see daemon commits — the env-level
   `hooksPath` override). I cannot decide whether to (a) teach the pma
   service config to refuse lock files (re-binding hooks fleet-wide is your
   call), (b) keep daemon lock bumps but add a mandatory post-bump verify
   pass, or (c) accept the risk as the price of automatic freshness. Which?
2. **Cadence grinding vs pin re-measure:** after each tranche the next
   cluster sits exactly AT the 45d edge, so every session inherits a
   must-drain tranche. Once the 2026-11-12 cluster clears, do you want the
   drain to keep grinding to zero live-old reports, or should the pin be
   re-measured (e.g. 45d → 60d) to make the drain a background ritual
   instead of a per-session blocker?
3. **BuildFlow#150/#151: file-only, or should I draft the upstream fixes
   too?** #150's fix is a per-target vendorHash integrity check in
   nix-hash-fix; #151's is a provisioning-shell escape (or a
   `problems.handlers` warning mode) for the sphinx eval refusal. Both are
   in your repo and I hold the evidence; say the word and I'll take them
   as fix branches, or I stay out of the code until you triage.
