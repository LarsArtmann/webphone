# Status: resume across an 8-day gap — templ hash restored, J-switch flake polled, the current reds belong to the active train

> ARCHIVED 2026-12-21 (docs-health sweep): pre-drain verified (check-rows --strict + bare-rows green), harvested (the open forward rows live in TODO_LIST.md and ROADMAP.md), drained for cadence (82 unarchived vs the 76 pin)

> **Claims verified as of 00:18 CET, 2026-12-21.** This session started
> 2026-12-12 03:22 CET, was suspended mid-turn, and resumed 2026-12-20
> ~23:40 CET with the wall clock corrected. Every timestamp I produced
> before the resume is real but the session SPANDED the gap: interim
> trains landed work on 12-16..12-20 (new reports, a `.docs-gates.json`
> re-pin to 76, an AGENTS.md edit, a manual push at 17:05 on 12-20) and
> a concurrent session was still active at 23:52 while I worked.

## Snapshot

Three fixes, all committed and now on origin/main: the templ vendorHash
the 12-11 hash-confusion commit mis-attributed (restored, devshell green,
re-proven after resume), the J-switch browser-E2E race (whoami is now a
landed-state poll; 50/50 twice locally), and a rule-F reword in my
12-12 status report (annotate CLEAN at pin 0 on the 12-12 tree). The
12-12 blocking questions resolved themselves or I resolved them: prod
answers v2.15.0, the templ hash was the real devshell wall and is down,
the push queue drained from 21 revs to 10 (all the other session's).
Main is red AGAIN on the current tip, but every failing job traces to
the active session's 12-19/12-20 UI train, whose unpushed commits heal
the Go red locally; I stayed hands-off by the fix-forward protocol.

## a) FULLY DONE

1. **Templ vendorHash restored** (`7b933507`, pushed): the 2026-12-11
   16:15 commit had pasted the WEBPHONE package's FOD hash into the
   TEMPL line; templ's true hash never changed with the go_1_27 bump —
   nix rebuilds it to exactly the pre-bump `SI3Y7eqw` pin. Verified:
   `nix build .#templ`, `nix build .#webphone`, and
   `nix develop -c true` all green, the last two re-proven after the
   resume.
2. **J-switch E2E flake fixed** (`8bf3801a`, pushed): the journey's
   `switched` poll passes on the user's own optimistic select value
   (the client keeps the choice until the reload re-renders it), so the
   single whoami read raced the reload — CI failed 2026-12-11 with the
   old line's number beside a switcher already on the new one. The
   whoami text is now the landed-state poll. Local suite 50/50 twice.
3. **Status report rule-F reword** (`a0e4f8f0`, pushed): the annotate
   gate re-flagged my 12-12 report because the line describing the
   glued-plural fix carried the glued plural itself; reworded, replay
   CLEAN at pin 0 (on the 12-12 tree).
4. **CI red round 1 diagnosed**: on `803c6f49` the ONLY red was
   J-switch (49/50 journeys; build, race suite, smoke all green).
5. **CI red round 2 diagnosed** (post-resume): the pushed tip fails
   three jobs — `TestShellClassConstantsCompile`, the docs-health
   battery (4 gates), and the tw.css/login.css freshness advisory —
   all rooted in the 12-19/12-20 UI train.
6. **Local-tree healing verified**: the full views package suite passes
   on the current (unpushed) tree, so the active session's commits heal
   the Go red; their diff carries the templ-view rework plus a rebuilt
   tw.css.
7. **Old CI reds adjudicated**: the 12-11 depth-budget red is healed on
   main (green locally, 0.051s); the 12-10 docs-freshness red healed
   the same day; the 12-11 deps-bump red healed by the next commit.
8. **INDEX off-by-one myth-busted**: cadence counts 76 and
   status-index writes 76 — both counters agree; the 77 was ratchet
   slack, since re-pinned to 76 by an interim train.
9. **Prod posture read**: `https://pbx.artmann.tech/version` answers
   v2.15.0 (commit 2026-12-02, go1.27.4) — the standing v2.14.0
   question is stale.
10. **webphone FOD pin validity explained**: the 12-09 go.mod delta
    only promoted `query/v4` from indirect to direct — the module SET
    was unchanged, so the pin stayed valid (the binary builds v2.15.0).
11. **Docs battery 5/5 PASS on the 12-12 tree**, including the annotate
    re-drain above.
12. **Hygiene**: session scratch trashed (`/tmp/webphone-bin`,
    `~/.cache/docs-train`), working tree clean, E2E self-test and
    py_compile green.

## b) PARTIALLY DONE

1. **"Keep going until everything works"**: my lane's reds are all
   fixed and pushed, but main is still red on the current tip — the
   remaining reds belong to the active concurrent session's in-flight
   train (see a5/a6), and touching them would collide.
2. **The buildflow docs-gates step binary**: I proved the step's
   verdicts disagree with the flake binary even under a PATH prefix,
   but did NOT determine which binary it actually resolved (the
   standalone-verb probes were self-contradictory: `annotate` exits 1
   despite CLEAN output; `cadence` is green standalone yet the provider
   reported it red). Diagnosed around, not through.
3. **audit-all on the current tree**: measured on the HOST instrument
   only (422 unharvested, the known 410-class disagreement); the flake
   binary's truth on the current tree is unmeasured.
4. **My predecessor report's §f 2–5**: not re-adjudicated this session;
   the interim trains may have landed them.
5. **The 5/5 battery claim**: true for the 12-12 tree only — the
   current tree's matrix I read but did not repair (not mine tonight).

## c) NOT STARTED

1. **Pushing the current 10 unpushed revs** — every one is the active
   session's (18:18–23:54 daemon commits); the own-commits-only bar
   says push nothing, so I did not.
2. **The archive ritual for the cadence breach** (80 live reports over
   the 76 pin).
3. **The rule-F fixes at AGENTS.md:138 and the 23:50 report line 56** —
   the concurrent session's in-flight surface.
4. **Harvesting the 23:50 report's two unharvested §f items** — same
   surface.
5. **A full buildflow run this session** — scoped steps only
   (todo-check PASS; docs-gates step passed-with-warnings, see b2).
6. **Everything in §f** beyond the items this session itself touched.

## d) TOTALLY FUCKED UP

1. **One wall-clock read ruled the whole session.** I ran `date` once
   at the start and then reasoned from that timestamp for everything:
   "origin 11h stale", "the other session inactive for 11h", the
   ownership call on the templ fix, the push-bar anchor. The clock was
   8+ days behind; the queue, the tree, and the authorship map had all
   changed underneath me by resume. No correctness damage resulted —
   the templ break genuinely sat unfixed, the J-switch fix was genuinely
   mine, and the bar correctly said push nothing — but every
   JUSTIFICATION was built on a false clock, and I only discovered it
   when the host binary quoted reports dated after my "now".
2. **I trusted the handoff's story over git history.** The handoff said
   the go bump changed the hash and the fix was the new value; one
   `git log -L` (30 seconds) would have shown the 16:15 commit pasted
   the WRONG package's hash and the old value was still true. The
   wasted edit round-trip (duplicate match on line 190) was the toll.
3. **Stale certification**: the handoff's train-end step says re-run the
   battery on what CI will use — I never re-ran it after the resume
   until the host binary's contradictory output forced it. I held a
   "5/5 PASS" claim for a tree that had ceased to exist days earlier.
4. **Verdict-reading discipline slipped**: I read `tail -4` of the
   buildflow step output twice (caught only timing lines), then needed
   two more probes to isolate the findings and the binary — re-deriving
   the instrument-split trap that AGENTS.md already documents.
5. **Small but avoidable**: the first edit failed because the hash
   string sat on TWO lines (both packages) — a uniqueness grep before
   editing would have caught it, and the matcher is whitespace-tolerant
   so indent alone does not disambiguate.

## e) WHAT WE SHOULD IMPROVE

1. **Resume discipline**: after any suspension, re-run `date` AND the
   battery before any posture claim; treat every handoff timestamp as
   suspect across a gap.
2. **Handoff premises are hypotheses**: verify against git history
   (`git log -L`, `git show --stat`) before acting on a "the fix is X"
   framing.
3. **Read verdict lines, never tails**: grep for PASS/FAIL explicitly
   in gate output; timing lines are not verdicts.
4. **The instrument split should die**: three docs-gates builds exist
   (flake pin unstable-2026-11-06, host 36c8a7c, upstream HEAD) and the
   reconcile TODO row has carried it for a week; this session added
   fresh evidence (host audit-all 422 vs flake FRESH).
5. **Buildflow step observability**: a scoped step should log WHICH
   binary it resolved; the PATH-prefix gotcha is fragile knowledge that
   this session's evidence partially contradicts.
6. **The vendorHash ritual is fragile**: two adjacent hash lines
   flip-flopped six times in eight days of history and the actual
   outage was a wrong-package paste — a re-pin helper that names the
   package would close the class.
7. **The red-window lane piled nine issues (#327–#335) onto one
   continuous red window** — the bucket design says comment-per-bucket;
   verify the lane does what its marker promises.
8. **Advisory gates that catch real breaks** (tw.css freshness caught
   the 12-19 break only as advisory) deserve a promote-or-retire
   decision once their trains land.

## f) Next things

<!-- check-rows:ledger -->

| #      | Next thing                                                                                                                                                                                                                                                                                |
| ------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| ~~1~~  | ~~Land the active session's 10 unpushed revs (they heal TestShellClassConstantsCompile and likely #332); the push is the owning session's under the own-commits bar~~ done — on main up to a14ca3b3 (2026-12-21), the push stays with the owner                                           |
| 2      | After that push: poll scripts/ci-verdict.sh to green, then close the red-window cascade → TODO_LIST ("close the red-window issues #326 to #331") **→ TODO_LIST, the "close the red-window issues #326 to #331" row**                                                                      |
| 3      | Close #326 (red-main 50494790974) once the jobs it names (fast flake checks, workflow e2e, art-dupl) are green **→ TODO_LIST, the "close the red-window issues #326 to #331" row**                                                                                                        |
| ~~4~~  | ~~Verify #332 (TestRailLeadsWithThePhoneEntry) on the pushed tip — locally green already — and close citing the run~~ done — issue 332 closed 2026-12-21, healed by b6564a8f                                                                                                              |
| ~~5~~  | ~~Harvest the 2026-12-20 23:50 report's two unharvested §f items (freshness DRIFT)~~ done — harvested 2026-12-21, items 18 and 24 of the 23-50 report sit in the TODO_LIST dedup sweep residue                                                                                            |
| ~~6~~  | ~~Fix the rule-F finding at AGENTS.md:138 by rewording (never restore the eaten space)~~ done — AGENTS.md rule-F finding fixed by rewording, annotate clean 2026-12-21                                                                                                                    |
| ~~7~~  | ~~Fix the rule-F finding at the 23:50 report line 56 the same way~~ done — the 23-50 report line 56 reworded, annotate clean 2026-12-21                                                                                                                                                   |
| 8      | Re-run the docs battery after 5–7; re-measure annotate_max/audit_max; ratchets move DOWN only                                                                                                                                                                                             |
| ~~9~~  | ~~Cadence 80 over 76: run the archive ritual on the oldest live reports (check-rows BEFORE git mv; MANIFEST row; Live-remainder banner; INDEX removal)~~ done — archived 2026-12-21 (docs-health sweep, six READY reports)                                                                |
| 10     | Reconcile the docs-gates instruments — fresh evidence this session: host audit-all 422 vs flake FRESH on one tree → TODO_LIST ("(repo: docs-gates, nix-config) reconcile the docs-gates instruments (12-11 drain train)") **→ TODO_LIST, the "Reconcile the docs-gates instruments" row** |
| 11     | Determine WHICH docs-gates binary the buildflow scoped step resolved (PATH prefix did not flip its verdicts); upstream ask candidate: log the resolved binary path                                                                                                                        |
| 12     | File upstream to docs-gates: standalone `annotate` exits 1 despite CLEAN output, standalone `cadence` is green while the provider called it red — verb vs run contract divergence                                                                                                         |
| 13     | Confirm the J-switch fix with the first green browser-E2E run (one clean run is one data point; the race was timing-shaped)                                                                                                                                                               |
| 14     | Sweep scripts/workflow-e2e.py for sibling one-shot DOM reads after polls (exactly one site found; second pass after a full green run)                                                                                                                                                     |
| 15     | Re-measure AGENTS.md against the 160,000-byte ceiling (interim trains edited it 12-20; headroom unknown; the carve rows are load-bearing) → TODO_LIST ("agents.md carve pass 1") **→ TODO_LIST, the "AGENTS.md carve pass 1" row**                                                        |
| 16     | Promote or retire the tw.css/login.css freshness advisory once the rework train lands (it caught the 12-19 break only as advisory)                                                                                                                                                        |
| 17     | Harden the vendorHash re-pin ritual: one helper that re-pins BOTH package hashes after a go.mod or flake.lock touch (the lines flip-flopped six times in eight days) **→ TODO_LIST, the "Standing audit-all drains" row**                                                                 |
| 18     | Document a per-package re-pin one-liner beside the vendorHash recipe in AGENTS.md once headroom exists (see 15)                                                                                                                                                                           |
| 19     | Establish who pushed origin at 2026-12-20 17:05 (a session's manual push or a recovered daemon leg) — pma unit state plus reflog                                                                                                                                                          |
| 20     | Decide the next release train: prod sits at v2.15.0 (2026-12-02) while 18 days of trains are unreleased; runbook preflight batch before any release.sh                                                                                                                                    |
| 21     | Verify the stale-prod-watch lane's posture against prod v2.15.0 and its tolerance windows                                                                                                                                                                                                 |
| 22     | The 12-12 CI-start gap (commit 08:18 local, CI run created 14:57Z) — one glance if it recurs (queue-latency class)                                                                                                                                                                        |
| 23     | Make session-resume discipline a standing rule: `date` plus the battery after any resume, before any claim (see d1/d3)                                                                                                                                                                    |
| 24     | Verify audit-all 422 with the FLAKE binary on the current tree (host-instrument disagreement vs real regression — the host was the only measurement)                                                                                                                                      |
| 25     | The cadence-structure owner call is now urgent at 80 over 76 → TODO_LIST ("the e.2 cadence-structure owner call") **→ TODO_LIST, the "The e.2 cadence-structure owner call" row**                                                                                                         |
| 26     | Ride a newer docs-gates rev for the flake pin (packages.nix carries unstable-2026-11-06, six weeks upstream of the routed-marker fix stream) **→ TODO_LIST, the "Reconcile the docs-gates instruments" row**                                                                              |
| ~~27~~ | ~~After the dedup train lands (extracted_controls_test.go): run the CI-pinned art-dupl detector before push (baseline protocol, v0.7.2)~~ done — the registry sweep-log entry of 2026-12-21 and internal/web/views/extracted_controls_test.go carry it                                    |
| 28     | The served-markup rework owes the stack browser E2E once it lands (release-runbook obligation) **→ TODO_LIST, the "Stack browser E2E for the frame" row**                                                                                                                                 |
| 29     | Pre-push gate candidate: diff shell_classes.go constants against tw.css at dev time (the 12-19 class-pin break was caught only by CI)                                                                                                                                                     |
| 30     | Teach the red-window watcher's issue body to carry the failing-test blame (ci-verdict.sh already derives it; the issues name only run ids)                                                                                                                                                |
| 31     | Verify the red-window lane's bucket design (nine issues for one continuous window looks like comments-per-bucket misconfigured into issues) — fix the lane if defective                                                                                                                   |
| 32     | Re-adjudicate my predecessor report's §f 2–5 post-resume (the interim trains may have landed them)                                                                                                                                                                                        |
| ~~33~~ | ~~Keep the probe-first discipline for harness reds (probe, root cause, then fix — the J-vm lesson held all session)~~ done — AGENTS.md carries PROBE FIRST, THEN FIX (the J-vm lesson)                                                                                                    |
| ~~34~~ | ~~Keep one-call stage-and-commit (it beat the daemon race all session; the 12-12 lineage lost six commits to it)~~ done — docs/lessons.md carries the stage-and-commit rule                                                                                                               |
| 35     | Name the wrong-package-paste class in the AGENTS.md templ bullet once headroom exists (see 15)                                                                                                                                                                                            |
| 36     | `date` before every time-based judgment (push-bar anchors, staleness claims) — the gap invalidated a whole chain of reasoning (see d1)                                                                                                                                                    |
| 37     | Re-verify the push queue's authorship before invoking the own-commits bar (the queue head changed identity across the gap)                                                                                                                                                                |
| ~~38~~ | ~~Keep the dependency-bump tail discipline (tidy, re-pin, push, watch) — the 12-11 deps-bump red healed within hours of the fix commit~~ done — AGENTS.md carries the mandatory bump tail                                                                                                 |
| 39     | A module-ADDING go.mod change without a vendorHash re-pin reds the nix build (this session's query/v4 case was lucky: already in the graph as indirect)                                                                                                                                   |
| 40     | Run a FULL buildflow at the next train start (scoped steps only this session; the 12-10 daemon-truncation class is the reason the full run exists) **→ TODO_LIST, the "Full `BUILDFLOW_NO_RESULT_CACHE=1 buildflow` run" row**                                                            |
| ~~41~~ | ~~Nothing open in the vocabulary/stamps/citations sub-gates (all PASS on the host battery view) — keep them that way~~ done — archived 2026-12-21 (docs-health sweep, six READY reports)                                                                                                  |
| 42     | Two canon-shape §f heading WARNs in 12-03/12-09 reports (routing gate) — rename candidates for a docs train                                                                                                                                                                               |
| ~~43~~ | ~~After the 23:50 dedup train lands: append its sweep-log line to docs/dedup-registry.md per the one-home convention (owning session)~~ done — the registry sweep log carries the 2026-12-20 and 2026-12-21 entries                                                                       |
| 44     | Issue #335 is the LIVE window: it closes on the first green run — do it right after 1–2                                                                                                                                                                                                   |
| ~~45~~ | ~~Re-pin cadence AFTER the archive ritual brings the count back under the pin (ratchet direction: down, with evidence)~~ done — the count is back at the pin (76) after the 2026-12-21 sweep, no re-stamp needed                                                                          |

## g) Questions for the owner

1. **What happened in the 12-12 → 12-20 gap** — machine suspend,
   container migration, something else? And do you want a standing rule
   (AGENTS.md line, needs headroom) that a resumed session re-checks the
   wall clock and re-runs the battery before any posture claim?
2. **The current reds sit in the active session's unpushed train** —
   do you want me to stay hands-off until that session pushes (my
   posture tonight), or take over the docs ritual and the push myself?
3. **The cadence structure call (e.2) has survived three trains and is
   now breached at 80 over 76** — what steady-state do you want (a
   target live-report count and an age rule) so the pin stops moving?

_Arte in Aeternum_
