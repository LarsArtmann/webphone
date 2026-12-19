# AGENTS.md carve evidence: the red-CI triage train (2026-12-19)

**What this is.** Text moved VERBATIM out of `AGENTS.md` on 2026-12-19, when the file had passed its 160 000-byte readability ceiling (`TestAgentsMdStaysReadable`): the 2026-12-18 call-log train and the voicemail train each added rules over a file that was already at the ceiling. Every paragraph below once stood in `AGENTS.md` at the named place; nothing was reworded. The no-loss proof is `scripts/agents-md-carve-check.sh cf3827a3 --evidence docs/evidence` (cf3827a3 is the last revision before this carve touched the file). Each section names the rule that stayed behind and the paragraph's one home.

## The docs-gates ratchet history (from the `scripts/docs-gates.sh` command comment)

Rule that stayed in `AGENTS.md`: `.docs-gates.json` carries the ratchets, `audit_max` is a SNAPSHOT of a measurement and never a claim about the corpus, and a ratchet is lowered, not raised, without evidence. The values live in `.docs-gates.json` (76 unarchived reports / 45 days at this carve). The comment read `cadence 77/45d` until this carve; the file has pinned 76 since 2026-12-17 (`4850f581`), and the comment now carries the file's value.

— the CURRENT pins are the 2026-12-12 re-measure (the 47-finding drain + the rule-F fix left both counts at ZERO: 260→0/82→0; 75→76→77 as the voicemail and 02-25 reports landed — nothing archivable, the eight oldest live reports all fail check-rows --strict/bare-rows, the way back is the archive drain); before that the 2026-12-09 re-measure (`max_unarchived` 69 → 74: the corpus grew +5 net since the 2026-12-04 pin, reports landed 12-05..12-09 without a drain and only one live report is archivable — the 12-04 pattern repeated; → 75 the same evening for the session's own report; the way back down is the archive drain); before that the 2026-12-04 re-measure (`max_unarchived` 71, ratcheted back to 69 the same day, `19b3219f`: the two 2026-12-04 status reports landed without a drain; way back down is the archive drain; before that the 2026-12-02 re-measure (`audit_max` 83, `max_unarchived` 69; `audit_max` ratcheted DOWN to 82 on 2026-12-03 after seven READY reports were archived gates-first and four resolved rows struck (66/69 unarchived); the history below is provenance, not the value — the way back down is the archive drain); earlier: `max_unarchived` lowered from 70 by the v10 drain of ten live reports, then 65 → 66 on 2026-11-19 (`15a3b401`); `audit_max` 72 → 74 on 2026-11-22 (`7d554d33`); re-measured 2026-12-02 to `audit_max` 83 / `max_unarchived` 69 (commit "Re-measure the docs-gate ratchets": the pins were ALREADY exceeded at `e78d7a8c`, 82/69, after three status reports landed without a drain — the way back down is the archive drain); annotate_max RAISED 203 → 260 on 2026-11-12 (`5e4dc514`, evidence carried in that commit: the carve trains' ledger prose re-flagged 49 old archived §f rows over the generic-token boundary — the documented DF-brittle class; measured 249 at the sweep; the way back DOWN is the F58 drain train, not silent pin growth; a later daemon commit stripped the evidence key from the config — this sentence is the surviving record); audit_max moved 71 → 72 on 2026-11-07 when corpus growth flipped one landed train's row over the generic_df boundary)

## Fleet-libs audit: the per-library scores (2026-11-04, re-scored 2026-11-09)

Rule that stayed: nine direct families are scored, the mean is 80/100. One home for the scores: `docs/review/libs/index.html`.

(76 at audit, 80 since the 2026-11-09 re-score; cqrs-htmx 100 affirmed; go-health-dashboard 88; httputil 95 — the MaxBodySize adoption lifted it from 85; go-health 100 — the CoerceValidUTF8 wave lifted it from 83; go-cqrs-lite 96 — SUPERB re-score 2026-11-09 (ONE journal world; 14-row frame, mean 80); go-sse + server_timing 67; go-error-family 64; templ-components 50)

## The go-sse v0.7.0 landing train (2026-11-05)

Rule that stayed: every open finding's Ruling section is the one home and is re-litigated only via its refresh trigger. One home: `docs/review/libs/go-sse.md`.

go-sse v0.7.0 LANDED 2026-11-05 (the 2026-11-04 BLOCK's reopen trigger FIRED — loginpage v4.16.0 published accepting templ ≥ v0.3.1100; the prescribed ONE train landed go-sse v0.7.0 + templ-components v1.27.0 + loginpage v4.16.0 + cqrs-htmx v4.16.0 + usermgmt v4.19.0 + templ v0.3.1070→v0.3.1100 + go-health v0.10.0 + dashboard v0.13.2; views regenerated with CLI@v0.3.1100, vendorHash re-pinned, full gates + smoke green),

## The go-health v0.9.0 + dashboard v0.13.0 coordinated wave (2026-11-04 and 2026-11-05)

Rule that stayed: the 2026-11-04 closeout train's landings are listed without their release stories. One home: `docs/review/libs/go-health.md` and `go-health-dashboard.md`.

go-health v0.9.0 + go-health-dashboard v0.13.0 (the coordinated wave: the dashboard's release commit was pushed UNTAGGED upstream, the train verified it green in a detached worktree and tagged v0.13.0 to unblock; both bumped again 2026-11-05 — v0.10.0 + v0.13.2 — riding the templ-wave, which dashboard v0.13.2 itself requires alongside templ v0.3.1100 + templ-components v1.27.0; `CoerceValidUTF8` rides the library's own serialization seam — webphone marshals no health.Response itself; /healthz is json-v1-safe);

## The go-etag `entitytag` swap (2026-11-04)

Rule that stayed: the go-etag server-middleware mount paragraph (it names the documents the mount wraps and that `/version` stays bare). One home: `docs/review/libs/go-etag.md`.

go-etag `entitytag` swap LANDED (assets.go's `ifNoneMatch` hand-roll deleted for `entitytag.NewETag` + `MatchesIfNoneMatch` — the RFC-correct weak comparison; entitytag promoted to DIRECT v0.6.1, the repo-root v0.7.0 tag excludes the submodule, drift filed via T20; assets_test 304 round-trip green) AND

## The fleet-libs currency snapshot (2026-11-22 full-fleet re-audit)

Rule that stayed: a bump decision reads the reports' Ruling sections and `scripts/fleet-tags.sh`; the appkit asks' closed-but-untagged state is stated in the go-appkit paragraph of `AGENTS.md`. One home: `docs/review/libs/`.

CURRENCY (2026-11-22 FULL-FLEET re-audit, 25 reports; audit-verify replay 124/124 green; supersedes the 2026-11-13 sweep): go-cqrs-lite ALL 11 pins at remote latest (the 2026-11-20 engine wave: system v4.19.0, metaengine v4.26.0, sqliteengine v4.9.1; the catalog/v4 v4.15.0 tag-shape lesson stands — a release tagged only in a shape Go cannot resolve (catalog/v4/v4.15.0) is inert; fleet-tags.sh checks the one resolvable form). SIX pins behind, every one adjudicated in its report: the cqrs-htmx 2026-11-21 family train is 4 tags ahead (root v4.19.0, usermgmt v4.21.0, loginpage v4.19.0, identity-model v4.18.0) with every new capability N/A or passive (CSPBuilder/FlashErrorHandler/httperr.Retryable ruled against the real import sites; usermgmt v4.21.0's default command-idempotency guard is passive armor — webphone sends no IdempotencyMetadataKey; go-jose already patched in-closure at v4.1.8 and usermgmt/oauth2 is NOT in the graph) — bump on the NEXT deps train, nothing to wire; templ-components v1.27.1/v1.27.2 bump DECLINED standalone (the JSON-LD `</` + `</script>` hardening touch surfaces webphone never renders — 0 ld+json, 0 ScriptComponent; the auto-fit-grid inline style is absent from the tw.css @source set, so the strict-CSP conflict is N/A; ride the next templ train); go-branded-id v0.8.0 is a zero-API go-floor bump — ride the next train; go-datastar (main v0.7.0, static v0.8.0) indirect-riding-consumers; absent-family latests (filewatcher v2.5.0, credentials-store v0.4.3, output v0.38.7, cmdguard v5.1.0, appkit root v0.13.1) leave every NO-GO premise unchanged (appkit v0.13.1, tagged 2026-11-24, lowered the go floor to 1.27; the three asks #59/#60/#61 CLOSED on master commit `7adc8f3` 2026-11-29 but sit in NO tag, so nothing installable carries them — re-rule when a tag contains it; evidence: docs/review/libs/go-appkit.md).

## A stale daemon sentence corrected in place (2026-12-19)

The pre-push battery's line in `AGENTS.md` read "the daemon pushes
without hooks by design" until this carve. The daemon commits but never
pushes (`auto_push: false` in pma's service config, verified 2026-12-18),
so the line now says the daemon runs no hooks and does not push. The old
words stay here for the no-loss proof.
