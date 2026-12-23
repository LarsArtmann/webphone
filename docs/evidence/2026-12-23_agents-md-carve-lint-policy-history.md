# AGENTS.md carve evidence: the lint-policy history (2026-12-23)

**What this is.** Text moved VERBATIM out of `AGENTS.md` on 2026-12-23 by the pbx-artmann whole-list pass (its row `webphone-routing-followups-1217`), while the file sat 83 bytes under its 160 000-byte readability ceiling (`TestAgentsMdStaysReadable`): the file had no room for the next train's rule. Nothing was reworded here; each passage below once stood in `AGENTS.md` in the erraudit / branching-flow / cqrs-lint bullet, after the lead-in quoted with it. The no-loss proof is `scripts/agents-md-carve-check.sh c530249d --evidence docs/evidence` (c530249d is the last revision before this carve touched the file). Each section names the rule that stayed behind.

## The retired `.buildflow-baseline.json` and the five branching-flow placements (2026-10-11 to 2026-10-28)

Rule that stayed in `AGENTS.md`: branching-flow's `//nolint:branching-flow // reason` scope (statement/field/signature findings, never TypeDecl findings), the tool un-skipped with severity-capped warnings until the error_rules-bearing BuildFlow release, one `branching-flow ... (baselined)` rationale comment per site, host-absolute baseline ids (re-run `buildflow -s branching-flow --save-baseline` from a moved checkout).

branching-flow honors `//nolint:branching-flow // reason` on statement/field/signature findings but NOT on TypeDecl findings (mixin/dupe/large-struct) in v0.6.4 — five placements verified 2026-10-11, routed upstream (#12); those 19 lived in `.buildflow-baseline.json` UNTIL 2026-10-28, when the file was RETIRED: its 47 host-absolute ids matched nothing for three runs while the live scan reported 104 findings, so it suppressed nothing and looked reviewed — the triage row now owns the work (TODO_LIST) and the per-site `(baselined)` comments are the record (tool UNSKIPPED 2026-10-11; the SDK severity cap means new findings stay non-gating warnings until the error_rules-bearing BuildFlow release — the ready-to-paste elevation key is documented in `.buildflow.yml`; baseline IDs carry HOST-ABSOLUTE paths, so from a moved checkout re-run `buildflow -s branching-flow --save-baseline` — CLI IDs differ, upstream #13), each with a `branching-flow ... (baselined)` rationale comment at the site.

## Why gomod-check, cqrs-lint and nix-hash-fix could be un-skipped (2026-10-15)

Rule that stayed: the three tools run un-skipped, finding classifications live in `.buildflow.yml`, and a red nix-hash-fix step IS the stale-pin signal.

cqrs-lint/nix-hash-fix/gomod-check were UNSKIPPED 2026-10-15 (owner): the metaengine train killed their suppression premises (gomod-check's 99 vendor-consistency FPs healed to 1 info row via tidy + direct go-cqrs-lite requires; cqrs-lint's dead-import/dispatcher-skew findings healed once readmodels consumed metaengine DIRECTLY; nix-hash-fix trips only post-bump, so a red step IS the stale-pin signal)

## The 2026-11-08 tier measurement and its early-pass history

Rule that stayed: re-measure tiers 1+2 monthly (the watch calendar owns the due date); tier-2 must STAY 0.

Re-measure tiers 1+2 monthly (the watch calendar owns the due date — next 2026-12-08; last measured 2026-11-08: `check --max --no-suppress` 0 violations; the 2026-10-05 early pass caught + suppressed 7 post-09-30-passkey-train findings: bare errors.New/fmt.Errorf at enroll-boot sites, errors.Join shutdown aggregates [errorfamily has no Join], one bool-blank false positive)

## The cqrs-lint keeps-visible count history (13/12 since 2026-12-09; before it 14/11, and 17/13 at the ADR-0170 lock)

Rule that stayed: the armed keeps-visible rulings live in `.buildflow.yml` (13 under the embedded analyzer, 12 under the standalone binary, since 2026-12-09); a locked rule is disabled only under a `policy.owner-waivers` entry recording the OWNER's accepted fallback; waive or adopt ONLY by owner decision.

the armed keeps-visible rulings in `.buildflow.yml` (13 under the EMBEDDED v4.21.0 analyzer, 12 under the standalone binary, since 2026-12-09 — D006 fixed via errors.New and two dead C009 directives removed; before that 14/11 since 2026-12-04 — three unsuppressed C009 boot-time panics (threadsregister package-var snapshot strategy, routetable fatal pattern) hid behind the count the F003/F004/F007 adoption vacated and now carry per-site directives; before that 17/13 since 2026-12-01: owner policy ADR-0170 LOCKED F003/F004/F005/F007, a locked rule is disabled only under a `policy.owner-waivers` entry recording the OWNER's accepted fallback, a reason citing a refused class (locality, single-user, FDE, "schema v1", synchronous dispatch) fails the lint, and HEAD cqrs-lint exits 1 on the old config — so F005 is enabled (zero findings at HEAD) and F003/F004/F007 are enabled + keep-visible; waive or adopt ONLY by owner decision
