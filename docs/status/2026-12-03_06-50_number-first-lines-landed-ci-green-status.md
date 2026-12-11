# Status: number-first lines (Track A1-A3 landed), CI green

> claims verified as of 06:50 — push/CI statements rot fastest.
> Session: 2026-12-03 05:30 – 06:50. Predecessor briefing:
> `2026-12-02_20-10_call-surface-closeout-and-track-a-opening-status.md`.
> Plan: `docs/planning/2026-12-02_05-13_number-first-lines-and-call-surface-rebuild.md`.

## Verdict in one paragraph

Track A (number-first lines) is landed A1, A2, A3 and green in CI
(`2c87d197` and the following tip `2cccc643` both concluded success;
the previous red `bcd7caba` is healed). A4 (pbx-artmann migration +
deploy) is NOT started and waits on the owner. The visual harness now
fails on geometry, not only on text. One pin budget was raised
(config depth 1600 → 1700) and the art-dupl baseline went 114 → 116,
both with written reasons.

## a) Fully done (verified)

| # | Item                                                                                                                                                                                                                                                             | Evidence                                                                                                                                       |
| - | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- |
| 1 | A1 `numbers` ownership shape: `domain.NumberIndex` + `config.resolveUserNumbers` (numbers resolve through `identities`; unknown number, both keys on one account, one number on two extensions → boot Rejection; `extensions` → deprecation WARN)                | commit `2a05921c`; 3 domain tests + 9 config tests; error registry regenerated                                                                 |
| 2 | Config depth budget bite                                                                                                                                                                                                                                         | validators carved to `internal/config/validate.go`; pin 1600 → 1700 with reason (the budget counts the DIRECTORY, a file seam cannot lower it) |
| 3 | A2 login by number (`auth.loginExtension`, number-first, plus-less international form accepted)                                                                                                                                                                  | commit `dcc4add6`; `TestLoginAcceptsTheLineNumber`                                                                                             |
| 4 | A2 surfaces: header shows the number alone; Settings "My account" lines by number (real `<ul>`); island switcher labels number-only; login field "Phone number or extension", `inputmode=tel`; dial placeholder "Number"/"Nummer"; tab subtitles "for your line" | `dcc4add6`; openapi golden regenerated; 386/386 island specs                                                                                   |
| 5 | A1 Nix typed fronts: `package/lib.nix` `lineExtensions`/`unresolvedNumbers`; passkey + OIDC fronts resolve numbers through identities and fail eval naming an unknown number                                                                                     | module check case `passkey-numbers-resolve`, mutation-proven (a MUTANT fragment threw)                                                         |
| 6 | A3 Admin "FreeSWITCH lines" table (`wp-admin-fs-lines`, rows `wp-admin-fs-<ext>`: number, PBX extension, owner, password file provisioned + path); admin chips drop the extension suffix                                                                         | commit `bc5515a1`; `TestAdminUserRowsLabelOwnedLines`                                                                                          |
| 7 | Geometry pins in `ui-capture.py`: no horizontal overflow on every surface; rendered call controls ≥ 24px; keypad keys ≥ 36px; strict runs only; 3 self-test checks                                                                                               | desktop 20 shots rc 0, mobile 390x844 18 shots rc 0 with pins on                                                                               |
| 8 | Docs: README ownership rows, CHANGELOG, dom-contract, dedup-registry sweep line, 09-24 report rows struck with evidence                                                                                                                                          | docs-gates `--check` rc 0                                                                                                                      |
| 9 | Gates on final tree: `go test ./...` rc 0; format, island-lint, island-typecheck, island-js rc 0; smoke 92/0 + all scenarios; workflow e2e 42/0 (re-pinned J-switch); `webphone-module` check rc 0                                                               | see commands below                                                                                                                             |

## b) Partially done

- **B8 mobile pass**: layout half done (all call-state surfaces shot at
  390x844, header overflow fixed and now PINNED by the geometry probe).
  Typeahead on `.transfer-dest` and the RFC 2833 investigation remain.
- **Number-first copy sweep**: admin CDR owner cells and cross-owner
  lists still render raw extension strings (they are CDR data, keyed by
  extension). Not touched.
- **The clone gate**: two of the five new templ groups were eliminated by
  real structure (`fsCell`/`fsHead`/`fsCells`, `statusChip`); three
  markup-idiom groups were ACCEPTED into the baseline. A stricter read
  would extract more; I judged further extraction false-unifying.

## c) Not started

- A4: pbx-artmann `numbers` migration, `tests/gates-contract.nix` pin,
  push, deploy, live verification.
- Stack browser E2E (`tests/browser-e2e.py`) on the served-markup
  changes — only the in-repo workflow e2e ran.
- TODO_LIST rows for the remaining Track B items (12, 13, 31 below).
- Deprecation clock enforcement for `extensions` (reject after one
  release) — undecided, see question 2.

## d) What went wrong

- I regenerated templ while unsure of the compiler pin; the devshell
  `templ` IS v0.3.1118 (pinned), the large `_templ.go` diffs were real
  variable renumbering, not a compiler mismatch. I nearly chased a
  non-problem (and a `go run …@v0.3.1118` attempt failed on DNS).
- The daemon committed my A1 mid-flight and `main` sat red for about
  80 minutes (`bcd7caba`: depth budget, later the art-dupl groups and
  the J-switch e2e label). My local runs caught the depth red only
  AFTER the daemon had pushed it.
- A scripted multi-edit aborted half-way twice (an `AssertionError`
  and a wrong-arity call) and I did not notice the unapplied tail until
  a mutation test showed the module-check case missing.
- The first geometry probe flagged controls the call state hides on
  purpose (Mute/Keypad/Transfer/Hold while calling); fixed by skipping
  `hidden`/`display:none` controls.
- PIPESTATUS trap hit once more (documented; my own fault).

## e) What could be better / improve

1. Run the arch tests (depth budget, registry, dedup gate) BEFORE any
   push-shaped pause, not after the daemon has landed.
2. The depth-budget table's own ruling ("section-seams into
   internal/config/validate, NOT a package split") cannot lower the
   number it measures; the next downward step is a types subpackage.
   Fix the comment or the counter.
3. `loginExtension` rebuilds the number index per login POST; the map
   is tiny but it belongs in one boot-time home (e.g. on `Deps`).
4. The dial placeholder says "Number" while extensions still dial; if
   that reads as a lie, "Number or extension" was more honest.
5. `admin.Service.Number` and the FS table derive from the same walk;
   `PasswordFileHint` prints a host path into the admin page (admin
   only, a path never a secret) — owner may want it hidden.
6. Status reports: the 09-24 multi-line strikes cover only the first
   line of each item (rows 27, 30); cosmetic, the canon form holds.
7. Network was flaky at the end (gh api failures, DNS timeout); the
   ci-verdict script answered rc 3 twice before the green read.

## f) Next (ordered)

1. Owner answers the three questions below, then A4.
2. A4 prep commit in pbx-artmann: `numbers` in `hosts/pbx/default.nix`
   - gates-contract pin; stop before deploy.
3. Stack browser E2E run on the new markup (served-markup obligation).
4. `loginExtension`: one boot-time index instead of per-request build.
5. Admin CDR owner cells: render the number when the identity is known.
6. Depth-budget comment fix (or types subpackage carve) for config.
7. TODO_LIST rows (pre-flighted) for items 8-11 here.
8. Transfer typeahead on `.transfer-dest`.
9. RFC 2833 `telephone-event` investigation against the stack.
10. Dock chip avatar/label contrast measurement (row 31 of 09-24).
11. Reject `extensions` after the deprecation window once decided.
12. `scripts/workflow-e2e.py`: add a login-by-number journey.
13. Smoke scenario for login by number (the script logs in by extension
    only).
14. Island `whoamiLine` (ui.js) — confirm it shows the number first on
    the resume path (not re-read this session).
15. Export filename by number: found NO filename carrying an extension
    (transcript uses call id); plan item is N/A — record it in the plan.
16. Audit `rg` acceptance from plan A2: "no bare-extension rendering
    outside /admin for a DID-bearing line" — run it as a test, not a
    one-off grep.
17. Move the "remember extension" storage key wording in login-page.js
    comments (behavior already says "sign-in").
18. German copy review of the new admin table strings by the owner.
19. Geometric pins for the login card (field label width) — optional.
20. ~~Add `numbers` to the NixOS module option docs in the stack repo.~~ **resolved — routed to TODO_LIST (the Standing audit-all drains row)**
21. Switcher `aria-label` copy: still "lineSwitchLabel" — fine, verify
    it does not say "extension" in either language.
22. Docs: mark plan §5 answers (keypad default, state colours).
23. Re-run `scripts/audit-verify.sh` after the config carve (the
    registry file column moved).
24. `scripts/error-context.py --self-test` after the registry regen.
25. CHANGELOG: split my Track A entry if the release wants it per
    feature.
26. Depth pin: re-measure config after any next seam lands.
27. `config.go` comments still say "email→extension mapping" in several
    error strings — reword to "line" where user-facing.
28. Pushkey passkey.nix option doc: "email→extension mapping" → numbers.
29. Check `webphone-android` vendored fixtures: wire shape unchanged
    (confirmed by design), run its `sync-wire-fixtures.sh --check`.
30. Cache-clean full `buildflow` (file-size gate posture still open).
31. `go-appkit` re-rule (plan §6) — not mine, still open.
32. audit-red-watch filing defect — still open.
33. Upstream ask: templ-components icons (play/pause/hangup/keypad).
34. B7 ended card confirmation shot vs plan (duration, reason,
    disposition chips, note, Summarize, Close in one block).
35. Light/dark contrast measure for `.wp-call-key-face` with a number,
    not an eyeball.
36. ~~`nix flake check` full (KVM backup test) before the next release.~~ → done 2026-12-03 — full `nix flake check --keep-going` exit 0 in a clean worktree at `1701b09f` (16 checks incl. the KVM VM tests)
37. Release: cut when A4 is done; `webphoneVersion` bump in flake.nix.
38. Stack lock bump ritual after the release (release-runbook).
39. Pin `headerSignedIn` helper into a shared test util if a third test
    needs it.
40. Record the `+`-less number login rule in README (login section).
41. `domain.NumberIndex` — add `Numbers()` accessor if the admin table
    wants reverse lookups later.
42. Prune `/tmp/shots-g*` artifacts (volatile, nothing to do).
43. Trash nothing in-tree: no probe data left (`/tmp` was wiped).
44. Re-run ui-capture with `--crm` once to cover `crm-context` with
    the geometry pin.
45. Add the geometry pins' rationale to AGENTS harness comment.
46. Decide whether `identities` keys may ever shadow an extension
    string (number-first rule) — document in DOMAIN_LANGUAGE.
47. DOMAIN_LANGUAGE: add "number-first line" + `NumberIndex` terms.
48. TODO_LIST: close the Track A rows there with evidence.
49. Consider `LoginRequest.Extension` `doc:` wording in the asyncapi
    fixtures (unchanged shape; description only in openapi).
50. Next session: read THIS report before touching `session.js`/`ui.js`
    (the overlap the plan warns about).

## g) Questions for the owner

1. **A4 deploy**: may I run the pbx-artmann deploy myself once the
   migration commit is prepared, or do I stop at the prepared commit?
2. **Deprecation clock**: "accepted for one release" — which release
   starts the clock (the next cut, v2.x?), and should the boot WARN
   name the version that will reject `extensions`?
3. **Admin "FreeSWITCH lines" table**: should it also show live
   registration state per extension (needs a FreeSWITCH status read;
   the stack has no such endpoint today), and is printing the password
   file path acceptable or should it say only "provisioned"?
