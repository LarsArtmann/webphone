<!-- STATUS: point-in-time snapshot. Claims verified as of 17:45 CET, 2026-12-10. -->

# Held tail executed: 34 issues closed, main green twice over, cadence drained — status

> ARCHIVED 2026-12-11 (docs-health v12 cadence drain): pre-drain verified
> (check-rows --strict + bare-rows green before the move); drained for cadence
> (76 unarchived vs the 75 pin after the 07-05 voicemail playback report landed).

> **Claims verified as of 17:45 CET 2026-12-10.** Push/CI statements rot fastest; every
> run id and sha below was read live. Scope: THIS session only — the resume from the
> 2026-12-10 03-40 report's pause ("THEN WAIT FOR INSTRUCTIONS"), executed under the
> owner's execute-until-done instruction, which answered all three parked §g questions
> (close-on-green, the landed J-vm ruling stands, push GO). No other research.

## a) Fully done

1. **The whole held tail in one pass, no second pause.** Gates → push → close → AGENTS,
   exactly the handoff's sequenced plan; every gate verified before the step that needed it.
2. **`workflow-e2e` 50/50 local** — the handoff's one pending gate. All J-vm width checks
   green (desktop/390/360), confirming the session's fix (scoped `.wp-mini` re-assert +
   the probe's 8px line grouping).
3. **`audit-verify` confirming re-replay 127/0/0** (the handoff left it pending after the
   false-SKIP fix) and **citation-sweep 183 OK / 0 bad classes** — the runner advisory is
   silent now (NO-FLEET-ROOT never fires on the host).
4. **`login.css` rebuilt** via `scripts/build-tw-css.sh` — the app.css inline drift the
   handoff flagged as "NOT yet run"; the CI `tw.css/login.css freshness (advisory)` job
   answers green on the pushed tip.
5. **Docs battery repaired from three reds to all-PASS**: (a) the prior session's three
   committed reports were dprint-noncanonical (rc=20) — fmt'd; (b) cadence 77 > pin 75 —
   drained by archiving the 3 READY reports gates-first (check-rows --strict + bare-rows
   green before the move, ARCHIVED banner, git mv, INDEX regen); (c) freshness DRIFT on
   the newly-newest 00-40 report's §f 23 — healed by harvesting the E023 owner call into
   TODO_LIST (pre-flighted SAFE).
6. **Push #1: 34 commits** under the manual-push bar on BOTH arms (origin/main red with
   a verified fix in hand; daemon stall anchor `a56247dd` at 519 min > 60 min bar).
   CI run **48488264313: all 10 jobs success**, including `workflow e2e (browser)` —
   the ~30 h red window closed.
7. **34 tracker issues closed with evidence comments** (github-voice register, one
   posted-then-verified then batched): #268–#290 (the 23 audit-verify reds — the watcher's
   rows were the exact harness holes the honesty overhaul fixed: `got 70` error-text
   extraction, absent fleet checkouts scored FAIL, fleet-root cites scored MISSING),
   #296/#298–#304 (7 red-window issues, healed run cited), #300 (the voicemail train
   tracker — root cause + fix + CI proof), #244/#263/#264 (stale red-main on
   long-superseded tips, #264 as the duplicate of #263).
8. **Watch/audit lanes verified on the new tip**: audit-red-watch's tip-unchanged skip
   ("previous watch run already replayed green at this tip 5638554f") proves the corpus
   replayed green on the runner; no watcher re-filings after the closes (issue list read).
9. **AGENTS.md durable updates** (219/377 lines): the probe-first J-vm lesson with the
   danger-pill leak class and its one-home rule, the harness honesty semantics
   (numbers never read from error text, absent-binary SKIP behind env-assignment
   prefixes), and the citation-sweep NO-FLEET-ROOT runner class.
10. **Push #2 (AGENTS commits) → green**: the fast-flake job first failed on a transient
    GitHub API 503/504 fetching the `docs-gates` flake input (treefmt 0-changed, island
    lints clean — infrastructure, not code); healed by `gh run rerun --failed`.
    Final `ci-verdict` on `40047c8c`: **rc=0**.

## b) Partially done

1. **The flake-input 503/504 class**: healed by a manual rerun this time, but the
   fast-flake job has no retry/fence for it — it WILL recur (TODO row landed: fetch
   resilience).
2. **The daemon-audit flags**: inventoried (11 open, #237–#261 minus the closed set),
   NOT adjudicated — the lane's contract keeps verdicts human, and that is not mine to
   change (TODO row landed for the batch decision).
3. **Cadence posture**: 75 live reports with this one (exactly AT the 75 pin, healthy),
   but 0 READY / 75 BLOCKED — the next drain needs real check-rows work, and the four
   standing audit-all UNHARVESTED findings (11-11_15-18 §f 18, 11-18_19-23 §f 12,
   12-02_10-45 §f 25, 12-03_06-50 §f 20) are only now HARVESTED into TODO_LIST — the
   actual work (vendorhash script, bridge endpoint, numbers docs, archive-recipe row)
   is unstarted.
4. **The §g parking pattern**: this session's owner instruction answered the three
   questions, but the pattern itself (park on owner asks, burn a pause cycle) is still
   the default contract — §g 1 below asks whether to retire it.

## c) Not started

1. **#238** — the HTTP listener binds only after the app container finishes starting
   (webhook consumers race the boot): a real open bug, untouched this session.
2. **#9** — CRM integration switch-on (PBX pki trust + bearer token provisioning):
   owner decision, untouched.
3. **#258** — stale-prod (prod runs v2.14.0, releases ahead): owner ssh territory.
4. **The E023 owner DECISION** — the TODO row exists (harvested this session); the call
   (keep-visible vs move to `rules.disable` with the D2 ruling as reason) is the owner's.
5. **The four standing audit drains' work** (see b3) — harvested, unexecuted.
6. **flake-input fetch retry** (see b1) — row landed, unimplemented.
7. **The docs-gates `--pre-flight` false-positive upstream filing** — two live sightings
   this session, row landed, not filed.

## d) Totally fucked up

Nothing landed broken — every defect below was caught and repaired before push; these
are the process failures worth recording.

1. **The edit tool refused twice with "modified since read"** because I read AGENTS.md
   via bash `sed`/`grep` between attempts — those do NOT register as reads; only the
   view tool does. Two wasted rounds re-locating identical text. Rule: view-then-edit,
   never sed-then-edit.
2. **My archive-banner insertion produced double blank lines** (the python insert added
   a leading `\n` on top of the reports' own blank line) → dprint rc=20 → a repair
   commit after the drain commit. Should have run `dprint fmt` immediately after the
   python edit, or inserted with the exact one-blank-line budget.
3. **The TODO harvest commit lost its narrative message to the daemon race** — my
   `git add && git commit` ran after the daemon's ~60 s sweep had already committed the
   E023 row as a `chore:`. The one-call discipline (stage+commit+verify in ONE call)
   existed precisely for this and I applied it a step late.
4. **I nearly disbelieved the correct tool**: `ci-verdict.sh` answered GREEN on the
   pushed tip while my `gh run list --commit --limit 30` sample showed ONLY watch/
   red-window runs. Instead of "fixing" the script, I walked the runs API by head_sha:
   the CI run existed — `gh run list` samples by recency and the CI run sat below the
   15 newer watch runs (created_at ordering), while the script page-walks. The script
   was right, my sample was the partial view. The near-miss is the strongest process
   evidence yet for the page-walk authority.
5. **My first CI poll loop broke immediately**: it stopped on rc=2, but PENDING also
   answers rc=2 — a poll-design bug that would have reported a false terminal state on
   every pending run. Fixed with a pending-aware loop (grep the output, sleep while
   pending).
6. **The `--pre-flight` false positive burned rounds twice** (the additions-only model
   refuses genuinely-new lines as "ALREADY on disk" via fuzzy collisions;
   `--duplicates` is the workaround). Landed as a TODO row for the upstream ask rather
   than working around it silently forever.

## e) What we should improve

1. **Probe-first doctrine keeps paying**: the J-vm measurement killed the handoff's
   wrong fix before it shipped; this session executed the verified result cleanly.
   Keep it as the standing UI-bug procedure.
2. **dprint owns markdown bytes in the docs battery** — run `nix develop -c dprint fmt`
   BEFORE staging any md edit (this class has now red'd gates in three consecutive
   sessions: the prior session's committed reports, my banners, my AGENTS bullet).
3. **Archiving reports EXPOSES older reports to the freshness gate** (the newest-report
   pointer moves) — after any drain, immediately run the battery and expect the newly
   newest report to surface its own unharvested §f items (the E023 surprise). Bake the
   "check the new newest" step into the drain ritual.
4. **`gh run list --commit --limit N` is a recency sample, not a verdict** — on a busy
   tip, the CI run can sit below N watch rows. The AGENTS misread-green bullet should
   carry the sampling caveat next time it is touched.
5. **The close-batch pattern (post first, verify it landed, then loop the rest)** worked
   and scales — 34 issues in three batches with zero silent failures.
6. **Transient GitHub-API flake-input failures deserve a retry lane** rather than
   manual reruns (row landed, §f 2).
7. **The §g pause pattern costs a day per ask** — four consecutive reports have parked
   actionable work on owner asks that later turned out to have obvious defaults. §g 1
   proposes the contract change; that decision is the owner's.

## f) Next (ranked)

1. **flake-input fetch resilience** for the fast-flake job (503/504, run 48584783766's class; TODO row landed) — one transient GitHub API hiccup should not red CI.
2. **The four standing audit drains** (TODO row landed): `scripts/repin-vendorhash.sh` with a self-test; the pbx-artmann bridge endpoint (bearer-gated, loopback ACL); `numbers` in the stack's NixOS module option docs; the runbook archive-recipe row home.
3. **Adjudicate the 11 open daemon-audit flags** (#237–#261 minus closed; owner batch per §g 2).
4. **#238** — the webhook-consumer boot race (bind after container start).
5. **The E023 owner call** (keep-visible or `rules.disable` with the D2 ruling as reason; TODO row ready).
6. **#9** — CRM switch-on: PBX pki trust + bearer token provisioning (owner).
7. **#258** — the stale-prod deploy decision (owner ssh; §g 3).
8. **Python-to-Go Trains 0–4** (the 2026-12-09 plan: chromedp pin + vendorHash, `cmd/webphone-smoke` seam, workflow-e2e.py port, six utilities, ui-capture) — the big standing plan.
9. **The pre-flight false-positive upstream filing** (additions-only model vs genuinely-new lines; `--duplicates` workaround).
10. **samber/do + health P2 cross-repo tail** (the stack's nginx probe fencing `limit_req`/scrub owner call; the backlog-aware projection staleness ask draft awaits the owner's filing).
11. **cqrs-lint owner-policy residue**: the gating posture answer, the suppression state-machine draft filing (owner tick first), the D005 draft beside it, the enroll.go S001 heuristic confirmation.
12. **Fleet-libs reopen-trigger registry sweep** (the T25 table — sweep THAT, not the 24 reports).
13. **go-appkit asks re-rule** when a tag carries the closed #59/#60/#61 (master commit `7adc8f3` sits untagged).
14. **templ-components v1.27.x** ride the next templ train (JSON-LD hardening N/A here).
15. **go-health-dashboard native WithOIDC login** when tagged (the first in-process fence alternative).
16. **go-cqrs-lite core/v5** pre-tag finalization watch (the next structural migration).
17. **The file-size §D10 disposition** (`go-file-too-large`, the 350-line default vs depth-budget pinned mass) — blocks release.sh's buildflow step until resolved.
18. **The html hub carve** — the named depth-budget residual (reopen per the TODO row).
19. **metaengine nested cap gap** (owner+call nesting — the one remaining reopen trigger for per-CALL transcript floors).
20. **AuditLog read projection consume** — the owner call (the ring is bounded since usermgmt v4.21.0).
21. **cqrs-htmx CSPBuilder/httperr knob watch** — ruled N/A at the current import sites; re-check on the next family bump.
22. **UI/UX destination Train 2** (per-surface layouts under the shared shell) — the ratified destination's next train.
23. **Mobile bottom bar all-8-slots vs 5+More** owner call (07-44 §f 16).
24. **Reports tab quality owner triage** (the live-panel plan's open rows).
25. **Voicemail production legs** (the playback fix is pushed; the prod-facing legs open).
26. **Prod screenshot tracking cadence** (`ui-track --track` vs on-demand; the owner's evidence-policy call).
27. **Bug-rate census grading** (`scripts/bug-census.sh --since=` against the 2026-12-07 halving plan's numbers).
28. **go1.27.4 toolchain roll** (GO-2026-6859 / MaxBytesReader; webphone builds 1.27.3) — ride the next deps train.
29. **The e.2 cadence-structure owner call** (threshold/age rule).
30. **AGENTS.md is 219/377** — healthy; keep the cap discipline when the next lesson lands.

## g) Three questions I cannot answer myself

1. **Retire the §g pause pattern?** Four consecutive reports parked actionable,
   reversible work on owner asks that later resolved to obvious defaults (this train
   burned a full pause cycle on three questions whose answers were all "execute the
   stated default"). May future sessions of the standing "fix it all!" train treat a
   stated default + a named rollback as authority, reserving the pause for
   irreversible/owner-only calls (deploys, config secrets, product rulings)?
2. **The daemon-audit lane's 11 open flags** (#237–#261 minus closed): keep the
   human-verdict contract and batch-adjudicate them (accept-as-sweep vs revert-and-
   guard), or demote the lane for daemon-sweep-class touches to evidence-only ledger
   rows without issues? The lane's contract says the verdict is human — changing that
   is an owner ruling, not mine.
3. **Prod posture behind #258**: prod runs v2.14.0 while v2.15.0+ sit released. Deploy
   now (ssh), or is prod SUPPOSED to ride an automation I cannot see — in which case
   the stale-prod lane's comparator needs fixing rather than the deployment? I cannot
   observe the deploy automation's intent from this repo.

## Snapshot

- Tip: `40047c8c` (pushed; ci-verdict rc=0; CI run 48584783766 completed/success after
  one transient-GitHub-API rerun; the earlier run 48488264313 green all 10 jobs).
- Local: clean tree; 34 issues closed today (23 audit-verify + 8 red-window/stale
  red-main + #300); docs battery all-PASS; cadence 75/75 (healthy); AGENTS.md 219/377.
- Reports: this is number 76 live; the three drained reports carry the ARCHIVED banner
  and sit in docs/status/archived/ with the INDEX regen'd.
