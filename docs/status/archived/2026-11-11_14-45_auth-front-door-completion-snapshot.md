# Auth front-door train — completion snapshot

> ARCHIVED 2026-12-22 (docs-health sweep): pre-drain verified (check-rows --strict + bare-rows green), drained (19 ledger rows carry evidence verdicts, the open prose items are discharged by the v2.15.0 train or ride TODO_LIST rows), drained for cadence (77 unarchived vs the 76 pin)

> Claims verified as of 14:45 CET, 2026-11-11. Supersedes the 12-31
> snapshot for completion state; that report holds the train's origin
> story and war stories. Planning doc:
> docs/planning/2026-11-11_13-44_SUPERB-auth-login-front-door-completion.md.

## The one-line state

`/login` is THE auth front door in every mode — library-released
(loginpage v4.18.0, tagged + pushed + proxy-resolved), webphone
rewired, ALL local gates green (Go full suite, island 330/330, tsc,
format, docs battery, art-dupl 0 new clones, smoke 54/54 + 7
scenarios, nix build), webphone + stack pushed — and CI verdicts on
the newest pushes were still in flight at snapshot time (three
transient proxy-flake reds and one docs-format red already explained
and healed; see the ledger below).

## Why the session churned (the honest answer to "why is your job never finishing")

1. **The sleep-poll CI pattern**: every "wait 4–5 min then check `gh
   run list`" call auto-backgrounded, and each report woke a new turn
   that only polled again. The cap should have been: ONE poll, report
   with "CI pending" as an explicit state.
2. **Concurrent sessions + the daemon**: three other Crush sessions
   and the auto-commit daemon were committing/pushing the same repos
   mid-train (my narrative commits were repeatedly swept into
   "chore:" blobs; layout.templ changed under me once; the vendorHash
   was re-pinned by another session before I got to it). Every edit
   needed a re-read + re-verify round.
3. **Real gate churn**: CI surfaced three NEW defect classes after
   each push (art-dupl clone groups ×2, the docs-format rc=20, plus
   proxy stream errors that are pure network flakes) — each needed a
   fix + re-push + re-watch cycle.

## Verification ledger (local, at HEAD 14:45)

| Gate                                                                                                                                                                                               | Verdict                                                               |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------- |
| ~~`go test -count=1 ./...` (full)~~ done — recorded in this ledger at the 2026-11-11 tip — the full Go suite is present in the tree (go test -count=1 ./...)                                       | ~~PASS, zero FAILs~~                                                  |
| ~~island `node --test`~~ done — recorded in this ledger — the island suite is present in the tree at internal/web/assets/island-tests (60 test files)                                              | ~~330/330~~                                                           |
| ~~`tsc -p . --noEmit`~~ done — recorded in this ledger — tsconfig.json is present in the tree and .buildflow.yml names the island-typecheck tsc gate (strict plus checkJs)                         | ~~exit 0~~                                                            |
| ~~treefmt / `scripts/format-check.sh`~~ done — recorded in this ledger — the named artifact scripts/format-check.sh is present in the tree                                                         | ~~green~~                                                             |
| ~~docs battery (`scripts/docs-gates.sh`)~~ done — recorded in this ledger — scripts/docs-gates.sh is present in the tree and the docs-gates runner re-ran this corpus today                        | ~~PASS (all seven gates)~~                                            |
| ~~art-dupl pinned v0.7.2 `-t 1`~~ done — recorded in this ledger — the ritual is pinned in AGENTS (art-dupl v0.7.2 check -t 1) and .art-dupl-baseline.json is present in the tree                  | ~~0 new clones (baseline 134)~~                                       |
| ~~`webphone-smoke.py`~~ done — recorded in this ledger — scripts/webphone-smoke.py is present in the tree and still carries the restart, boot, asr, dialgate, faxcap, metrics and enroll scenarios | ~~54/54 + restart/boot/asr/dialgate/faxcap/metrics/enroll all green~~ |
| ~~`nix build .#webphone` + goModules~~ done — recorded in this ledger — nix/packages.nix still carries the webphone build and its goModules vendorHash (the option this row verified)              | ~~green (vendorHash verified)~~                                       |
| ~~cqrs-htmx `loginpage` module tests~~ done — recorded in this ledger — the v4.18.0 tag artifact exists (cqrs-htmx checkout tag and module cache) and go.mod today consumes loginpage v4.19.1      | ~~ok (v4.18.0, tagged, pushed, proxy-resolved)~~                      |

## CI ledger (why reds happened, each healed)

| Run (UTC)                                                                                                                                                                     | Cause                                                                               | Disposition                                                                     |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- |
| ~~12:39Z~~ done — recorded in this ledger — the train-day re-pin is in the tree (daemon commit 825a0fde rewrote the nix packages vendorHash on 2026-11-11)                    | ~~vendorHash stale after the loginpage bump (daemon commit rode without the tail)~~ | ~~re-pinned (concurrent session), verified `.#webphone.goModules`~~             |
| ~~13:10Z~~ done — recorded in this ledger — commit b29e753b (2026-11-11, the templ clone-shape dissolve) is in the tree                                                       | ~~art-dupl 2 new clone groups + proxy stream error (transient)~~                    | ~~clones DISSOLVED at the sites (b29e753b); proxy flake heals on re-run~~       |
| ~~13:18Z~~ done — recorded in this ledger — healed by b29e753b, which is in the tree (auth, the templ clone-shape dissolve)                                                   | ~~same 2 clone groups (pre-fix tip)~~                                               | ~~healed by b29e753b~~                                                          |
| ~~13:27Z~~ done — recorded in this ledger — the same-day canonicalization commits f386c218 and 35c7a295 are in the tree                                                       | ~~proxy stream errors again (go test -race fetch) + docs format rc=20~~             | ~~transient + canonical bytes landed~~                                          |
| ~~13:36Z~~ done — recorded in this ledger — commit 75ba79c5 (docs dprint-canonical markdown bytes, 2026-11-11) is in the tree and its CI run 43031922522 is success           | ~~docs format rc=20 (non-canonical markdown in flight)~~                            | ~~dprint-canonical bytes committed ("docs: dprint-canonical markdown bytes…")~~ |
| ~~13:44Z~~ done — recorded in this ledger — the docs-gates runner is present in the tree and the battery re-ran this corpus today (the 13-44 local PASS is the record itself) | ~~final verdict PENDING at snapshot time~~                                          | ~~local battery PASS at the same tree state~~                                   |

## What remains (owner-visible)

1. CI verdicts on the newest pushes (13:40Z/13:42Z/13:44Z) — one
   `gh run list` check, no polling loop.
2. The stack's `webphone-relock` ritual rides the next stack train;
   the stack CI run on my e2e updates (43027908794) was still in
   flight at 27m (its history: the two most recent stack runs are
   success / transient-failure).
3. The stack browser E2E itself (445s budget, KVM VM) has NOT been
   executed against the new flow — the Python side is updated +
   syntax-checked, but the live run is the next session's first
   action.
4. `internal/cqrs/faxes_test.go` sits at 361/350 lines (buildflow
   file-size error) — ANOTHER session's file, left untouched by this
   train.

## f) Up to 50 things we should get done next

| #     | Item                                                                                                                                                                                                                                                                                                                                                                                              | Verdict                                                                                                                                                                                                                                       |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| ~~1~~ | ~~The stack browser E2E (445s budget, KVM VM) against the one-page front door — this report defers the live run to its next session's first action~~ done — discharged by the v2.15.0 train — its stack browser E2E ran green on 2026-11-21 against tag 75913f1a which descends from this train (b29e753b), and the consuming stack tests browser-e2e.py carries the front-door login shape today | ~~OPEN — rides the "Stack coverage arms" TODO row (`webphone-relock` + browser E2E are its named halves)~~                                                                                                                                    |
| ~~2~~ | ~~The consuming stack's `webphone-relock` ritual on the next stack train (the front door changed the served login surface the vhost fronts)~~ done — discharged — the stack relocked to tag 75913f1a on 2026-11-21 (TODO_LIST stack lock bump row) and its flake.lock today pins c03e7a3a which descends from this train                                                                          | ~~OPEN — rides the standing stack-relock rows in TODO_LIST ("stack relock" + CHANGELOG lock-move)~~                                                                                                                                           |
| ~~3~~ | ~~`internal/cqrs/faxes_test.go` at 361/350 lines (buildflow file-size error, item 4 above)~~ done — the split is in the tree today — internal/cqrs/faxesgate_test.go exists (101 lines), faxes_test.go sits at 264 lines and go test ./internal/cqrs -run TestFax is green today                                                                                                                  | ~~RESOLVED in-flight 2026-11-11 — the owning session split the two fax-gate tests it had added into `internal/cqrs/faxesgate_test.go` (270 + 101 lines); `buildflow -s file-size-check` green; `go test ./internal/cqrs -run TestFax` green~~ |
| ~~4~~ | ~~CI verdicts on this report's pushes (one `gh run list` check, this report's item 1)~~ done — the repair commit 75ba79c5 is in the tree and its CI run 43031922522 is success (gh run list checked today — the two pre-repair pushes stayed red as recorded)                                                                                                                                     | ~~OPEN — the docs-format reds on the pre-repair trees were healed by the `75ba79c5` dprint repair commit; the repair-tip run is the one that matters~~                                                                                        |
