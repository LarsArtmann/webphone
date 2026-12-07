> [!NOTE]
> This draft was written by Crush (glm-5.4) from the webphone bug-rate halving
> plan (task T04, 2026-12-07), for the owner's review. Nothing here is filed
> or coded: the daemon is fleet-wide and live, so every line below waits.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

# pma ask: run the repository's own gate before the push leg

## Summary

The auto-commit daemon (pma) commits every change in a working tree within
minutes and pushes without running any git hook (its unit overrides
`core.hooksPath`). When several AI sessions edit one repository, the daemon
therefore pushes other sessions' half-finished trees, and CI goes red until
the owning session finishes. The ask: before pma pushes a repository, run
that repository's own pre-push gate against the exact commit it is about
to push, and defer the push (never the commit) while that gate is red. No git config and
no pma file were changed for this draft.

## Problem, with evidence

webphone keeps a ledger of every red CI run (`docs/ci-flake-ledger.md`).
Rows a pre-push gate would have stopped, because webphone's gate already
checks exactly these lanes:

| Run         | Date       | What the daemon pushed                            | Gates that reddened                                                     |
| ----------- | ---------- | ------------------------------------------------- | ----------------------------------------------------------------------- |
| 38282396056 | 2026-10-12 | `fbe1c8d`: another session's in-flight text-agent | error registry (a battery gate), i18n keys                              |
| 42209008464 | 2026-11-06 | `58996d95`: a 197-file sweep                      | CSS artifact freshness, 10 new clone groups                             |
| 42306288548 | 2026-11-06 | a dependency bump plus sweeps, no hash re-pin     | the Nix vendor hash (not in the battery today)                          |
| 47811908778 | 2026-12-07 | `53d96bf7`: the voicemail train mid-flight        | docs format, CSS artifact freshness, 2 clone groups, 4 browser journeys |

In the ledger's 19 red rows, 12 are of this class: 6 daemon or concurrent
session sweeps, 6 trains pushed without their regeneration tail. Two CI jobs
are advisory for the same stated reason (`.github/workflows/ci.yml`):

> ADVISORY for the same reason reproduce-first is: the auto-commit daemon
> pushes in-flight view edits before a train's tail rebuilds the artifacts,
> so blocking would red main mid-train

With the gate in front of the push leg, those jobs could become blocking.

## What pma does today on the push leg

Read at pma `520ade0a` (2026-12-07):

- There are two push legs. The commit path pushes inside go-commit right
  after a successful commit: `Committer.Commit` builds its handler with
  `commit.WithAutoPush(autoPush)` (`pma-daemon/committer/committer.go:243`,
  `:545`). The stranded-commit path is `Service.pushProject`
  (`pma-daemon/operations.go:130`), called by the startup sweep
  (`pma-daemon/flush.go:86`), the SIGTERM flush (`pma-daemon/flush.go:287`)
  and the heat timer (`pma-daemon/pushheat.go:143`).
- Both legs sit behind the push-heat gate: `commitWithPushHeatGate`
  (`pma-daemon/pushheat.go:99`, called from `pma-daemon/batch.go:385` and
  `pma-daemon/flush.go:250`) and the heat check at the top of
  `pushProject` (`pma-daemon/operations.go:134`).
- The heat gate measures one thing: the age of the youngest file in the
  working tree (`youngestTreeWrite`, `pushheat.go:29`) against
  `CommitSettings.PushDeferSeconds` (`pma-daemon/config/config.go:54`,
  default 0, off). A quiet tree is not a correct tree. A session that
  stopped for the night, or a train whose last edit is a forgotten
  regeneration tail, leaves a cool tree that is still red.
- pma has no "run a repo-declared command before pushing" hook: a grep over
  its non-test Go code for `pre-push`, `pre_push`, `PrePush` and
  `hooksPath` finds nothing. `CoreGitConfig`
  (`pkg/domain/domain/unified_git_status.go:56`) is a status field that
  reports a repository's git config, not a place to run anything.

## Proposal

Small, opt-in per repository, no new config file:

1. **Trigger.** The project root contains an executable `.githooks/pre-push`
   (webphone has one since 2026-12-07). A repository without that file
   behaves exactly as today. A per-project flag turns the gate off.
2. **Invocation.** pma runs that hook the way git would: cwd is the project
   root, stdin carries one line per ref it is about to push
   (`refs/heads/<branch> <local sha> refs/heads/<branch> <remote sha>`),
   with a bounded timeout (proposed 10 minutes) and a non-zero exit as the
   only verdict. The hook owns its own dirty-tree handling: webphone's
   exports the pushed sha and runs its gates in a detached worktree of that
   commit, because its working tree is dirty by definition.
3. **Verdict.** Exit 0: push as today. Non-zero or timeout: defer the push
   to the next cycle, exactly like a hot tree, and log ONE greppable line
   with the gate's last output lines. Commits are never blocked, altered or
   reordered; the daemon never repairs the tree.
4. **Seam.** One function, `prePushGate(projectPath) error`, consulted
   beside the heat check in `commitWithPushHeatGate` and at the top of
   `pushProject`, so both push legs are covered by one decision.

Measured cost on webphone's machine (load about 50 on 32 cores, 2026-12-07):
49 s for the whole battery in place, 18 s to 2 min inside a detached
worktree, depending on the docs gate.

## Canary: webphone only, one week

1. Enable the gate for webphone only.
2. Watch three numbers each Monday: `scripts/bug-census.sh --since=<date>`
   (fix commits per week, tooling split), new rows in the flake ledger, and
   the daemon's own `pre-push gate deferred` lines.
3. Success: zero new ledger rows of the class "a push left before the tree
   was canonical", and no push stalled longer than a day without an alarm.
4. Only then decide whether other repositories get it, and whether
   `tw-freshness` becomes a blocking CI job.

## Rollback

One flag per project turns the gate off; nothing else changes. A wrongly
red gate shows up as a push stall, and webphone has a local check for
those (`scripts/push-stall-watch.sh` exits 1 when the oldest unpushed
commit is older than 60 minutes), so a blocked push is observable.

## Risks and non-goals

- A wrong gate blocks every push of that repository until someone fixes the
  gate or flips the flag. The stall alarm and the flag are the two exits.
- Gate runtime adds to every push cycle; a 10 minute timeout bounds it.
- The gate sees only what the repository checks. webphone's battery runs
  no test suite today, so a broken island spec still passes it; widening
  the battery is webphone's work, not pma's.
- Not part of this ask: the unit's `core.hooksPath` override (it keeps the
  daemon's commits hook-free on purpose), commit leg changes, and any
  attempt by the daemon to fix what the gate names.

## Decisions the owner makes

1. Opt-in mechanism: the executable `.githooks/pre-push` file, or an
   explicit per-project setting?
2. Timeout: 10 minutes, or something else?
3. Canary date for webphone, and who watches the Monday numbers?
4. What counts as success after the week, and does `tw-freshness` become
   blocking then?
5. Should the daemon also skip its own commit when the gate is red, or is
   deferring only the push the right boundary?
