# TODO_LIST

Short- and mid-term improvement tasks. Done work is STRUCK with evidence, never
deleted (owner ruling 2026-11-11; the row form lives in AGENTS.md § Conventions);
shipped work still moves to CHANGELOG / FEATURES. Only obsolete rows go
outright, the removing commit naming why. Long-shot ideas and owner calls live
in ROADMAP.md; every row cites its source report in Evidence.

Last sweep: 2026-11-06 (docs-health v8, assistant): harvested the GitHub-issue
train's residue (§ below), re-verified every living doc against HEAD `54c8bb17`,
archived the August/September cohort's resolved snapshots, and adopted the
`docs-gates` battery (`scripts/docs-gates.sh` + `.docs-gates.json`) as the
standing docs health gate. Prior sweeps live in CHANGELOG + docs/status — this
front matter does not carry their history (one home per fact, per the rule above).

## Open tasks

### 2026-12-22 status snapshot residue (harvested from the 06-35 §f: docs/status/2026-12-22_06-35_google-voice-frame-and-docs-battery-repair-status.md)

- [ ] **Push main, then poll CI**: the 22 revs heal the docs battery; poll the tip until the CI run concludes; effort S; source: §f 1.
- [ ] **Drain BLOCKED status snapshots oldest first**: the pre-drain sweep lists 76 with untouched tables; the oldest reaches the 45-day bar around 2026-12-25; effort L; source: §f 3.
- [ ] **Whole-token counting in the docs pre-flight**: substring matching bars exact names whenever a longer common word contains them; change it in the docs-gates project, then restore the elided identifiers of the harvest rows; effort M; source: §f 8.
- [ ] **Near-bar token list**: make the pre-flight print tokens at 24 living lines or more before rows are written; effort S; source: §f 9.
- [ ] **Own-snapshot loop script**: one command that writes a status snapshot, pre-flights it and lands its section f rows; effort S; source: §f 11.
- [ ] **Settle the citation suffix form**: four harvest sections cite one form, the T1 section another (source: §f N.); the corpus bar now refuses the longer form in new lines, so pick the short one; effort S; source: §f 12.
- [ ] **Repair the mangled row**: the table-damage dry-run flags one row in the 2026-12-04 health followup snapshot; effort S; source: §f 13.
- [ ] **Prove the full Go suite at the current tip**: two runs under load disagreed (three FAIL flags, then none); rerun on an idle box before the push; effort M; source: §f 7 of the 18-00 snapshot.
- [ ] **Visible deferred commits in the daemon**: a rename inside the 30-minute deletion guard waits for the next file event with no signal in the tree; a marker or a shorter window for renames (the daemon project); effort M; source: §f 17 of the 18-00 snapshot.
- [ ] **Why a bannered rename passes the guard**: six archives bannered seconds before their move went straight through while a separately written file was deferred; establish the event rule; effort S; source: §f 18 of the 18-00 snapshot.

### 2026-12-19 Google-Voice frame build residue (plan: docs/planning/2026-11-11_15-11_ui-ux-destination.md § 9)

- [ ] **Stack browser E2E for the frame**: the served bytes changed (`layout.templ` rail, top bar, "+" popover, theme control; `phone.templ` icon store and dial backspace); run the consuming stack's `browser-e2e.py` (its VM check) against a boot of this build at the stack's next lock bump and record the verdict here. The same obligation is named by the 16-58 dial pad report §f 4 and the 23-50 dedup sweep report §f 3 (their key table, backspace and one-home extractions changed served bytes too); and by the 2026-12-21 00-57 dedup sweep report §f 3.
- [ ] **Frame parity in states the matrix does not shoot**: admin, the lightbox and toasts under the component-replacement block; probe each once by hand or widen the capture matrix; make the German `--lang de` capture a standing lane (it caught the 81px "Einstellungen" caption).
- [ ] **Panels to Tailwind, one surface per build** (the ladder in § 9.4 of the plan): Messages rail + thread, History, Contacts, the account tab, Fax, Voicemail, Reports, Admin, then the island's call surface; acceptance per surface: capture matrix green with the lost-declaration probe plus before/after shots.
- [ ] **Upstream asks, component library** (file each with the verify-before-filing gate; § 9.6 of the plan): a trigger slot for `Popover` (it also carries an inline script, which the page's script rule forbids); class props on `DefinitionList` dt/dd; a class prop on `EmptyState`'s inner wrapper; each one shrinks the component-replacement block in `app.css`.
- [ ] **Owner call — product direction**: "Google Voice with many numbers and CRM insight" (gap table in § 9.5 of the plan); pick the first build from the proposals (contact timeline, needs-attention list, line chips, bulk handling).
- [ ] **Owner call — phone navigation**: the bottom bar carries nine entries ("Dial pad" and "Phone" both lead to the island); decide whether "Phone" hides on phones or short captions replace the icon-only slots.
- [ ] **Island call surface in German on a phone (390px)**: call keys ellipsize ("Weiter…", "Aufleg…") and a dock row wraps its number before the closing bracket; let key labels wrap or widen the keys (evidence: `ui-shots/gv-frame-2026-12-21/after-mobile-390-de/19-call-dock-light.png`).

### 2026-12-19 red-main repair residue (harvested from the 23-17 report §f: docs/status/2026-12-19_23-17_red-main-repair-four-causes-and-train-residue-status.md)

- [ ] **close the red-window issues #326 to #331**: each closes on the first green CI run on a main tip; the closing comment names the run and the sha Also #333 to #335 and #340 (the 2026-12-22 06-35 snapshot §f 2).
- [ ] **unit pin for the cascade layer order**: a Go test asserts `app.css` declares the layer order ahead of its first rule and `tw.css` comes after `app.css` in `layout.templ` (the J11 guard, report §e4).
- [ ] **decide whether BuildFlow `nix-hash-fix` stays on for webphone**: switch it off or run it scratch-only until the placeholder-hash defect is fixed upstream (the 2026-12-03 section's row carries the evidence).

### 2026-12-19 buildflow train residue (harvested from the 21-25 report §f: the 2026-12-19 21-25 buildflow train status report under docs/status/)

- [ ] **Hash recipe clauses**: fold --no-link into the documented hash-fetch command plus the per-derivation fill rule (a fill must be per-derivation when two hash entries share one value), weighing the audit-flip risk; effort S; source: report §f 6 (also §e 1, §b 2).
- [ ] **Island two-zone contract**: fold the scoping doctrine's two-zone contract (the @layer components bound + the wp- end guard) into ONE place - the CSS bullet still describes one zone; effort S; source: report §f 7 (also §e 7, §b 2).
- [ ] **.buildflow-baseline.json ruling reconcile**: the memory bullet still says RETIRED 2026-10-28 while the sanctioned-visible-baseline decision re-established it (ba6e189, counts freshly pinned 2026-11-22) - amend the stale ruling; effort S; source: report §f 8 (also §c 9).
- [ ] **docs/lessons.md incident entries**: record the result-poisoning (stray ./result symlink fed vulnix a foreign closure) and the fill-both failure shape (one hash pasted into both); keep the hash-fix evidence cache dir until closed; effort S; source: report §f 9 (also §c 8, §f 32).
- [ ] **docs-gates provider prefers the pinned binary**: make buildflow's docs-gates provider prefer the repo's pinned binary instead of the per-invocation PATH prefix (BuildFlow-side change or a repo-side wrapper, per §g 3); effort M; source: report §f 11 (also §c 3).
- [ ] **io-history-ratchet preflight warn**: chase the io-history-ratchet preflight warn (36 files hashed vs median 3) via --profile-io; effort S; source: report §f 13.
- [ ] **vulnix steady state**: settle vulnix's steady state - runtime-closure mode (BUILDFLOW_VULNIX_RUNTIME_CLOSURE), a versioned vulnix-whitelist.toml, or NA-when-no-result enshrined in .buildflow.yml; effort S; source: report §f 14 (also §b 3).
- [ ] **GO-2026-7052 call-site assessment**: name the affected call sites (httputil middleware / platform proxy surfaces) for the ReverseProxy excessive-CPU-with-many-trailers advisory, whether the pinned Go clears it, and open the verdict row; effort S; source: report §f 15 (also §f 22, §c 5).
- [ ] **Automate .docs-gates-preflight.json cleanup**: automate the artifact cleanup or relocate it out of the repo so the manual trash ritual stops being per-invocation; effort S; source: report §f 17 (also §c 10).
- [ ] **web/views depth re-measure**: the rail train raised the depth-budget pin 3350 to 3370 (+14 for the extraction); schedule the next re-measure per the MEASURE-FIRST protocol; effort S; source: report §f 21.
- [ ] **Detect-only escalation entry**: detect-only findings should escalate once they gate - a summary entry naming "errors present in detect-only tools" would have surfaced docs-gates' 3 errors four runs earlier; effort S; source: report §e 5.
- [ ] **Corpus-aware pre-flight for AGENTS/lessons prose**: AGENTS/lessons prose edits have no safe pre-flight (the tool judges TODO rows only); a corpus-aware pre-flight would unblock the memory protocol - several worthwhile edits went unwritten for exactly this; effort M; source: report §e 6.

### 2026-12-21 dedup sweep T1 residue (harvested from the 00-57 report §f: the 2026-12-21 00-57 dedup sweep status report under docs/status/)

- [ ] **pinned gate after follow-ups**: after any follow-up edit, repeat the pinned v0.7.2 `check . -t 1 --baseline-path .art-dupl-baseline.json` (expect 0 new vs 101); effort S; source: §f 11.
- [ ] **scan/filter body pin**: focused pin for the scan/filter body shared by the two list handlers (active-vs-rest split, pinned vs activity ordering preserved); effort S; source: §f 20.
- [ ] **fold-arm decode pin**: focused pin for the decode+wrap helper of the five state-apply arms (corruption `…_fold` and the "decode <Name>" message preserved); effort S; source: §f 21.
- [ ] **AdminPanel fax-row pin**: panel-level assertion that `AdminPanel` renders the fax row's status meta + document link through `faxStatusMeta`/`faxDocumentLink` (only direct-component pins today); effort S; source: §f 22.
- [ ] **row/rail shared pieces**: assert both surfaces (row + rail) render the avatar, when, remote-name pieces; effort S; source: §f 23.
- [ ] **settings anchor via downloadLink**: settings rendered-output pins (no `TestDownloads` anywhere) so the shared anchor goes through `downloadLink`; effort S; source: §f 24.
- [ ] **crmDealList candidate**: `crm.templ:139-146` deal loops — a `crmDealList(deals, lang, won bool)` component or data table; effort M; source: §f 28.
- [ ] **docIcon candidate**: `messages.templ` Document icon pair — a `docIcon()` helper (call-site shadow class); effort S; source: §f 29.
- [ ] **optional-field guard**: `textagent/client.go:204,227` optional `payload[...]` fields — a small `setIf…Empty` helper if re-litigated; effort S; source: §f 30.
- [ ] **sentinel 409-arm writer**: the paired list-full sentinel arms in the api package — a writer helper (the one-home sentinel mapping already present); effort S; source: §f 33.
- [ ] **CDR degraded-tail helper**: `admin.go:313/321` CDR blocks — a helper for the append+degraded-section+`continue` tail; effort S; source: §f 34.
- [ ] **disclosureSummary candidate**: `messages.templ` `<summary>` tags — a `disclosureSummary` component; effort S; source: §f 35.
- [ ] **suppressed-groups inspection**: inspect the 2045 suppressed groups (dev detector's suppressed view or the deeper `--no-actionability` lane) before the 2027-01-11 quarterly pass; effort L; source: §f 39.
- [ ] **re-derivation hash list**: add the 3 new baseline hashes (`20223fff`, `625acc6d`, `cee0bd8a`) to the next quarterly re-derivation list; confirm they still exist or are dissolved; effort S; source: §f 40.
- [ ] **dedup-snapshot.sh wrapper**: a `scripts/dedup-snapshot.sh` wrapper building the overlay harness from cache and running before/after against a named git ref, so the harness is one command; effort M; source: §f 44.

### 2026-12-21 resume-gap train residue (harvested from the 00-18 report §f: docs/status/2026-12-21_00-18_resume-gap-templ-hash-jswitch-flake-and-current-reds-status.md)

- [ ] **Scoped step's binary**: determine WHICH gates binary the buildflow scoped step resolved (a PATH prefix did not flip its outcomes); upstream ask candidate: log the resolved binary path; effort M; source: report §f 11 (also §b 2, §e 5).
- [ ] **Upstream: verb vs run**: file upstream: standalone annotate exits 1 despite CLEAN output, standalone cadence green while the provider called it red -- the verb-vs-run contract divergence; effort S; source: report §f 12.
- [ ] **J-switch confirmation**: confirm the fix with the first clean browser-E2E pass (one clean pass is one data point; the race was timing-shaped); effort S; source: report §f 13.
- [ ] **One-shot DOM sweep**: sweep the browser-journey script for sibling one-shot DOM lookups after polls (exactly one site found; second pass once a full pass goes clean); effort M; source: report §f 14.
- [ ] **Advisory promote-or-retire**: promote or retire the tw.css/login.css freshness advisory once the rework train lands (it caught the 12-19 break only as advisory); effort S; source: report §f 16 (also §e 8).
- [ ] **Per-package pin one-liner**: document a per-package hash re-stamp one-liner beside the FOD-pin recipe once the carve frees bytes (today the recipe covers only the app package.s pin); effort S; source: report §f 18 (also §e 6).
- [ ] **Origin 17:05 whodunit**: establish who moved origin at 2026-12-20 17:05 (a session's manual leg or a recovered auto-commit leg) -- pma unit state plus reflog; effort S; source: report §f 19.
- [ ] **stale-prod lane stance**: verify the stale-prod lane's stance against prod v2.15.0 and its tolerance windows (the old windows were tuned for the 2.14 era); effort S; source: report §f 21.
- [ ] **Standing resume rule**: make session-resume discipline a standing rule: date plus the battery after any resume, before any claim; effort S; source: report §f 23 (also §e 1).
- [ ] **Class-pin landing gate**: candidate pre-landing gate diffing shell_classes.go constants against tw.css at dev time (the 12-19 class-pin break was caught only by CI); effort M; source: report §f 29.
- [ ] **Watcher blame bodies**: teach the red-window watcher's issue body to carry the failing-test blame (ci-verdict.sh already derives it; the issues name only run ids); effort S; source: report §f 30.
- [ ] **Bucket-design audit**: audit the red-window lane's bucket design (nine issues for one continuous window looks like comments-per-bucket misconfigured into issues); fix the lane if defective; effort M; source: report §f 31 (also §e 7).
- [ ] **Predecessor rows afresh**: adjudicate my predecessor report's §f 2-5 post-resume (the interim trains may have landed them); effort S; source: report §f 32 (also §b 4).
- [ ] **Name the paste class**: name the wrong-package-paste class in the templ adoption bullet once headroom allows; effort S; source: report §f 35 (also §e 6).
- [ ] **Module-adding lesson**: a module-ADDING go.mod change without a hash re-stamp reds the build (the query/v4 case was lucky: present in the graph as an indirect); pin it in lessons.md; effort S; source: report §f 39.
- [ ] **Canon-shape renames**: two canon-shape §f heading WARNs in the 12-03/12-09 reports (routing gate) -- rename candidates for a future train; effort S; source: report §f 42.
- [ ] **#335 the live window**: issue #335 is the LIVE window; it closes on the first clean pass -- right after the landing and the outcome poll; effort S; source: report §f 44.

### 2026-12-20 dedup sweep residue (harvested from the 23-50 report §f: docs/status/2026-12-20_23-50_dedup-sweep-markup-one-homes-status.md)

- [ ] **nix flake check**: Execute `nix flake check` (templ, treefmt, island-lint, island-typecheck, module checks); effort M; source: report §f 4.
- [ ] **Owner detector command**: Run the owner's exact pasted dev detector command once more; record the post-extraction "shown" count beside the pre-edit 60 (evidence under `~/.cache/dedup-2026-12-20/`); effort S; source: report §f 10.
- [ ] **Attribution appendix**: Add a compact attribution appendix for the 60 pasted groups to docs/dedup-registry.md (or link the sweep write-up) so the "52 re-sightings" count is auditable; effort M; source: report §f 13 Also the 2026-12-21 00-57 dedup sweep report §f 16 (the 107 pasted `-t 1` rows).
- [ ] **Head-arm tests**: Add direct tests for `adminSectionHead`'s error and empty branches plus `sectionHead`'s id-less branch; effort S; source: report §f 15.
- [ ] **Record overlay + detector recipes**: Record the overlay snapshot-harness recipe and the `go run ...@v0.7.2` detector recipe in docs/lessons.md (or a script) so they survive /tmp wipes; effort S; source: report §f 17.
- [ ] **Revisit 3 added hashes**: Revisit the new baseline's 3 added hashes versus current admin.templ lines (sanity pass at the quarterly audit); effort S; source: report §f 20.
- [ ] **crmDealItems candidate**: `crm.templ:139-150` `crm.Deals`/`crm.WonDeals` loops still present, no `crmDealItems` home; extract `crmDealItems(deals, lang, labelKey, withStage)` or a Go-built item slice; effort M; source: report §f 21.
- [ ] **docIcon candidate**: `icons.Icon(icons.Document, "wp-icon wp-icon-text")` pair survives at messages.templ:160/735 (drifted from 150/729); a one-line `docIcon()` helper, currently accepted as call-site class; effort S; source: report §f 22.
- [ ] **payload-field helper**: `if text != ""` / `if hint != ""` optional-field idiom persists at textagent/client.go:204-207,227-230; a small payload-field helper if the pair grows; effort S; source: report §f 23.
- [ ] **filtered-summaries helper**: `ownerSummaries` call+err pair remains at :79/:115 (helper :65); a filtered-summaries helper — `ListThreads`/`ListArchivedThreads`/`CountArchived` share the base; effort M; source: report §f 24.
- [ ] **ntfy marshal helper**: `mustMarshalRing`/`mustMarshalDraft` twins remain at push/ntfy.go:186-201; a generic/typed marshal helper with per-fact fallback (10-27 ruling says no; owner's call); effort M; source: report §f 26.
- [ ] **Name validateCRMCreateURL**: config/validate.go trio (CreateURL/ContactURL/CAFile) still present; extend the standing registry row to name `validateCRMCreateURL` explicitly; effort S; source: report §f 27.
- [ ] **adminExt helper**: `wp-admin-ext` owner spans sit at admin.templ:221/244/272/298 (now 4); a one-line `adminExt(text)` helper if re-litigated; effort S; source: report §f 29.
- [ ] **summaryHead constant**: settings.templ's `<summary class="wp-settings-head">` server group sits at settings.templ line 169; share a `summaryHead` class constant with `sectionHead`; effort S; source: report §f 30.
- [ ] **singleflight home revisit**: The four single-flight fragments remain in push/fcm.go ↔ sso/sso.go; revisit only with a generic singleflight home — extraction would false-unify an OIDC cache and an OAuth2 grant cache; effort L; source: report §f 31.
- [ ] **theme-preload.js component**: `theme-preload.js` script tag pair still present (enroll.templ:69 + layout.templ:509); a one-line component if desired; effort S; source: report §f 32.
- [ ] **Supersede registry row-49**: `wp-segcount` pair now lives inside `composerFooter` (messages.templ:374); mark the old row-49 composer item superseded in the registry if the next sweep touches that table; effort S; source: report §f 33.
- [ ] **Hidden-groups confirmation**: Local detector with `--no-actionability` and `--include-tests` at `-t 3` (the 12-17 lane) to confirm the 293 + 279 hidden groups are known all-test/noise classes; effort M; source: report §f 35.
- [ ] **Threshold-gap comparison**: Low-threshold `-t 1` scan with `--no-actionability`; compare its group set versus the pinned baseline (the 12-17 sweep documented that gap); effort M; source: report §f 36.
- [ ] **Tree hash in sweep-log evidence**: Confirm pinned-v0.7.2 `art-dupl check` once more after every markdown edit (it ignores md, but sweep-log evidence should state the tree hash); effort S; source: report §f 37.
- [ ] **Stale baseline hashes**: Sweep the baseline for stale hashes referencing no existing files (deleted-file hygiene class); effort M; source: report §f 38.
- [ ] **templ-render-diff script**: Route the templ render-diff step through a cached `scripts/templ-render-diff.sh` using the overlay trick, so /tmp is only scratch; effort M; source: report §f 40.
- [ ] **GOBIN install probe**: Investigate why `GOBIN=... go install ...@v0.7.2` is blocked as a dangerous command in yolo mode; document the sanctioned install recipe next to the pinned-detector instructions; effort M; source: report §f 41.
- [ ] **Pin art-dupl binary**: Add the pinned v0.7.2 binary path at `~/.cache/art-dupl-pinned/` once installable (absent today) so each check is not a 30 s `go run` build; effort S; source: report §f 42.
- [ ] **treefmt on generated files**: Verify the treefmt gate on freshly generated `*_templ.go` files (excluded from treefmt per AGENTS, but `scripts/format-check.sh` settles it); effort S; source: report §f 45.
- [ ] **Quarterly audit re-derivation**: At the quarterly baseline audit (2027-01-11) re-derive the accepted-re-keyed admin spans and the `@sectionHead` call pair; retire them if the next rail/nav train rewrites those heads; effort M; source: report §f 50.

### 2026-12-20 dial pad train residue (harvested from the 16-58 report §f: docs/status/2026-12-20_16-58_unified-dialpad-train-status.md)

- [ ] **padcompose smoke scenario**: add a smoke scenario pinning pre-call compose (a `padcompose` scenario; the behavior today lives only in unit spec files); effort S; source: report §f 5 (also §c 2).
- [ ] **workflow-e2e pad leg**: add an E2E leg: tap pad keys, then submit dials the composed value (today the journey only submits); effort S; source: report §f 6.
- [ ] **Go byte pin for #keypad**: pin in the Go views package that the served page carries `#keypad` WITHOUT `hidden`, so the two-mode split cannot silently regress; effort S; source: report §f 7.
- [ ] **aria-live for composed digits**: aria-live (polite) announcement of the composed number for SR users (pad taps are silent to them today); effort S; source: report §f 8 (also §c 3).
- [ ] **Mouse-tap focus refinement**: `pointerType === "mouse"` then focus `#dest`, caret to end (touch keeps the OS keyboard shut); effort S; source: report §f 9 (also §c 4).
- [ ] **caret-aware plus insertion**: insert `+` at the field's beginning (caret-aware) instead of append-at-end; effort S; source: report §f 10.
- [ ] **wp-tones trail at home**: style the `wp-tones` trail at home (today only the margin inside the call surface is styled) or suppress creation outside it; effort S; source: report §f 11 (also §c 5).
- [ ] **Backspace long-press clear-all**: decide whether backspace long-press = clear-all (iOS-standard gesture), then pin it; effort S; source: report §f 12.
- [ ] **initDialWarm pad interplay**: confirm the `initDialWarm` x pad-compose interplay (warm-filled value + append); effort S; source: report §f 13.
- [ ] **Incoming-ring takeover shots**: confirm pad behavior during the incoming-ring takeover visually (ui-capture `incoming` shots on mobile); effort S; source: report §f 14.
- [ ] **Dark-mode keycap audit**: audit dark-mode keycap tokens after the shell rework (key-face gradient tokens vs their accent work); effort S; source: report §f 15.
- [ ] **DE aria-label wording audit**: audit the DE wording for the new aria labels ("Letzte Ziffer löschen" length); effort S; source: report §f 16.
- [ ] **Composing interrupted by call**: unit spec: a call begins while composing (value preserved, mode flips); effort S; source: report §f 17.
- [ ] **ci-flake row for #332**: a ci-flake row for the #332 red window (the red-main episode, 23:00 to 04:50); effort S; source: report §f 24.
- [ ] **AGENTS.md ui-shots bullet**: an AGENTS.md ui-capture bullet: runs wipe ui-shots, set the shots aside before a second viewport run (the loss class); effort S; source: report §f 26.
- [ ] **Mode-flip fuzz spec**: keypad suite: fuzz rapid moves between home and the call view while tapping (the moved element keeps listeners, assert no double-send); effort M; source: report §f 49.
- [ ] **Depth/width budget again**: measure the island depth/width budget again with the always-visible pad (contain: inline-size stress at 320px); effort M; source: report §f 50.
- [ ] **ui-capture keep-last-N**: capture runs that wipe their output dir need a "keep last N runs" mode (the --track/--prune lane is for history; the flat-dir overwrite bit me anyway); effort M; source: report §e 3.
- [ ] **lessons.md probe-first entry**: a lessons.md row: probe-first discipline is cheap and always right (the two live probes each upended or firmed a reasoned conclusion within minutes); effort S; source: report §e 1.
- [ ] **lessons.md GOCACHE entry**: a lessons.md row: attribution builds share GOCACHE; the scratch-GOCACHE hygiene rule targets concurrent mutation races, not read-only builds (24 cold-cache minutes paid); effort S; source: report §e 2.

### 2026-12-16 audio-quality train residue (research: docs/research/2026-12-16_audio-quality-research.md)

- [ ] (repo: nix-international-telephony) **Trunk codec order**: `outbound_codec_prefs` offers G.711 first, so external legs are narrowband however good the browser leg is; verify what the carrier negotiates (G.722, Opus), then put wideband first.
- [ ] (repo: nix-international-telephony) **PBX-side Opus budget**: `opus.conf.xml` `maxaveragebitrate=64000` makes FreeSWITCH advertise 64 kbps itself — the spec-clean form of the island's HD-voice modifier.
- [ ] (repo: nix-international-telephony) **Receive jitter buffer**: `auto-jitterbuffer-msec` (60–100) on the internal profile; FreeSWITCH conceals a late packet instead of waiting. Owes a listening test.
- [ ] **Hear it live**: one internal and one external call on the deployment, quality panel open (`audio: opus 48 kHz  out 64 kbps`); the loopback probe proves the budget, not the sound.

### 2026-12-17 audio-quality status harvest (from the 08-38 report §f)

- ~~[ ] **Dev shell broken by the nixpkgs bump**: the unattended landing `8442f774` (2026-12-17 02:09) moved the lock and upstream `go-licenses` no longer takes the `go` argument that `nix/devshell.nix` overrides, so `nix develop` exits 1 and every gate that enters the shell is blocked; adapt the override or revert the lock.~~ → done 2026-12-19 — the override was adapted in `1229b66e` (2026-12-17 09:40); every `nix develop -c` gate ran green on 2026-12-19 (docs battery, pre-push battery)
- ~~[ ] **Module hash check after the foreign go.sum delta**: `8442f774` dropped 35 `go.sum` lines beside the lock bump; run the dependency-hash recipe from AGENTS and restate the hash before the next release.~~ → done 2026-12-19 — CI's clean-sandbox `nix build .#webphone` is green on `ba01cb3f` (run 50470484442), so the pinned module hashes match the graph
- [ ] **Audio probe as a repo script**: the Chromium pair that measured the Opus budget lives in session cache only; decide on `scripts/audio-probe.py` (local-only, like the screenshot harness) or keep the recipe in the research note.
- [ ] **Quality panel on a lossy path**: the hint thresholds (2 % loss, 300 ms round trip) have only ever seen a clean loopback pair; one run under network emulation owes the hint lines a real-data check.
- [ ] **Firefox HD-voice probe**: the 64 kbps proof is Chromium 159 only; repeat the pair measurement on Firefox before calling HD voice engine-independent.
- [ ] **HD voice across hold and transfer**: the re-INVITE path re-applies the Opus modifier (unit-pinned only); one stack browser E2E run with hold and transfer is owed.
- ~~[ ] **Stray status entry and result links**: a tracked zero-byte `docs/status/r` (since 2026-11-21) and eight `result*` symlinks in the repo root (the vulnix-poison class); trash both.~~ → done 2026-12-19 — both trashed 2026-12-19 (the tracked file through the daemon's commit; the eight symlinks were untracked)
- ~~[ ] **Island test lint warnings**: about 20 unused-variable and useless-spread warnings in untouched `island-tests` specs; one sweep so the island lint output means something again.~~ → done 2026-12-19 — the 18 `no-unused-vars` findings across 10 specs are gone (one subagent per file, each spec green alone); `oxlint -c internal/web/assets/island/oxlint.json internal/web/assets/island-tests/` reports 0

### 2026-12-10 harness-honesty + docs-gate residue (from the 17-45 status report §f)

- [ ] **Standing audit-all drains** (11-11_15-18 §f 18; 11-18_19-23 §f 12; 12-02_10-45 §f 25; 12-03_06-50 §f 20): the runbook archive-recipe row home in a report head; the pbx-artmann bridge endpoint (bearer-gated, loopback ACL, beside telnyx-webhooks.py); write `scripts/repin-vendorhash.sh` with a self-test; add `numbers` to the NixOS module option docs in the stack repo.
- [ ] **fast-flake flake-input fetch resilience** (17-45 §f): the docs-gates/treefmt-nix inputs ride api.github.com tarballs — one transient 503/504 reds the whole fast flake job (run 48584783766, 2026-12-10; healed only by a manual rerun); add a retry or a vendored/pinned input lane.
- [ ] **Adjudicate the open daemon-audit flags** (11 open: #237–#261 minus the closed set): each names a daemon commit that touched guarded paths; the lane's contract keeps verdicts human — batch-decide accept-as-sweep or revert-and-guard.
- [ ] **File the docs-gates --pre-flight false positive upstream** (17-45 §f): the additions-only model refuses genuinely-new lines as "ALREADY on disk" via fuzzy collisions (two sightings 2026-12-10: the E023 harvest row and the audit-drain row; `--duplicates` works around both).
- [ ] **The e.2 cadence-structure owner call** (threshold/age rule for the docs-gates archive pin: unarchived-report count and oldest-age ratchets in `.docs-gates.json`; whether the pin structure itself changes).
- ~~[ ] **Inline the facesDrive test helper** (superb-closeout §f 16, 11-09_03-40): pointless indirection in `internal/cqrs/faxes_test.go` — inline it and delete the helper.~~ → done 2026-12-19 — inlined at its one call site in `internal/cqrs/faxes_test.go`, helper deleted; `go test ./internal/cqrs/` green
- [ ] **Owner: /health dashboard deploy verify on the host** (whole-list 10-29 items 36/27, ✋): confirm the deployed vhost serves `/health` + the SSE aliases loopback-fenced; needs host access (the ui-track lane's creds).
- [ ] (repo: nix-international-telephony) **Stack push-seam deploy docs**: `docs/deploy.md` carries no push section while the options exist (modules/telephony/options/webphone.nix push block); document `services.telephony.webphone.push.*` + the secret column (the 10-23 native-app train's item 4).
- [ ] (repo: docs-gates, nix-config) **Reconcile the docs-gates instruments** (12-11 drain train): the flake pins `unstable-2026-11-06` (no upstream routed-verdict marker, landed upstream 2026-11-22) while PATH resolves the host `36c8a7c` whose audit-all parser disagrees (410 vs 0 findings, identical tree) — the buildflow docs-gates provider (PATH lookup) reds spuriously; bump both to one rev.
- ~~[ ] **Templ go-modules hash re-pin** (12-11): the go_1_27 toolchain bump changed templ-0.3.1118's module FOD hash (specified `Wc3BV76`, got `SI3Y7eqw`) — every `nix develop` build fails since 16:15; apply the mechanical re-pin in nix/packages.nix or file the tracker naming the session that owns the flake edit.~~ → done 2026-12-19 — re-pinned in `7b933507` (2026-12-12; `SI3Y7eqw` is the pinned value); `nix develop` builds green
- ~~[ ] **Stuck push queue + the 08:18 CI red on `803c6f49`** (12-12): 17+ unpushed local revs since 08:18 (daemon push leg stalled; the queue head is the other session's templ revs, so the own-commits-only bar says push nothing); ci-verdict reads the red as non-test (no `FAIL:` lines — format/lint/build class) — diagnose the failing job, then heal.~~ → done 2026-12-19 — CI concluded success on `8bf3801a` (run 49024259347, 2026-12-12); the queue drained; issue #309 closed 2026-12-19
- [ ] **Deep-dive re-audit pair** (go-cqrs-lite + cqrs-htmx) after the next adoption train — the 2026-11-22 fleet re-audit pattern, one report per family.

### 2026-12-09 Python-to-Go scripts conversion (plan: docs/planning/2026-12-09_00-24_SUPERB-python-to-go-scripts.md)

- ~~[ ] **Pre-push docs gate runs the HOST toolchain when host go is on PATH** (2026-12-09 sighting): `pre-push-gates.sh` only re-enters `nix develop` when go is OFF PATH, so on this host the hook judged the battery with the host `docs-gates` binary + host go — which reded freshness/audit-all on corpus state (the 2026-12-08 voicemail report's unharvested §f 11) that CI's devshell binary passes; three hook reds vs three direct devshell greens on the identical tree. Fix: run the docs gate in the devshell unconditionally (or scrub PATH in the hook). Also harvest the voicemail report's §f 11 (owner eye check, the voicemail session's own row).~~ → done 2026-12-19 — the docs gate judges through `nix develop` whenever nix is on PATH (2026-12-19, pre-push-guard selftest 16 passed); the voicemail section f was harvested 2026-12-18 and its eye-check row lives at the read-state residue
- [ ] **Train 0**: chromedp pin + vendorHash re-pin; `cmd/webphone-smoke` harness seam (plan T0.1-T0.2).
- [ ] **Train 1, the 1%**: port `webphone-smoke.py` (13 scenarios) to `cmd/webphone-smoke`, parity-gated cutover of the CI + release lanes; ci-shell python3 out (plan T1.1-T1.7).
- [ ] **Train 2, the 4%**: port `workflow-e2e.py` (16 journeys) to chromedp; selenium + chromedriver out of the flake; blocking CI job cutover (plan T2.0-T2.4).
- [ ] **Train 3, the 20%**: port the six wired utilities with self-test parity (strike-safety, citation-sweep, error-context, status-index, catalog-contract, backup-drill); bandit + python3 leave the devshell (plan T3.1-T3.7).
- [ ] **Train 4, to 100%**: port `ui-capture.py`; adjudicate the unwired four (delete md-table-shape + render-diff, park perf-baseline, port prod-cdr-read); python-free gate + decommission (plan T4.1-T4.7).

### 2026-12-07 bug-rate halving (plan: docs/planning/2026-12-07_04-05_SUPERB-bug-rate-halving-plan.md)

- ~~[ ] **Fix-commit census script** (plan T01): per-week fix commits split tooling vs product, with a self-test; the plan's metric.~~ → done 2026-12-07 — `scripts/bug-census.sh` (`7c0ee385`), self-test 14 passed; the census at the plan commit reads 211 / 157 / 54
- ~~[ ] **Wire the pre-push hook** (plan T02-T03): `.githooks/pre-push` runs `scripts/pre-push-gates.sh` on the pushed tree; warn when `core.hooksPath` is unset.~~ → done 2026-12-07 — `.githooks/pre-push` (`2fcb12af`), worktree mode (`98350797`, `d4c4f5d4`), `scripts/pre-push-guard-selftest.sh` 16 passed (`9d99b2b4`)
- [ ] **Owner: daemon push gate** (plan T04): pma runs the repo gate before pushing; arm the webphone push-heat canary. Drafted 2026-12-07: `docs/drafts/pma-asks/push-leg-gate.md` (`294ac033`) awaits the owner; arming the canary is the owner's act.
- [ ] **Seam matrix as data** (plan T05): every config toggle has a boot-test row; a new seam without one fails.
- [ ] **All-seams boot suite** (plan T06-T10): one boot with every seam on against fakes, then one failing fake per seam; health flips name the seam.
- [ ] **One regeneration command** (plan T11-T12): every committed generated artifact rebuilt or checked by one script; the battery calls its check.
- [ ] **AGENTS.md carve pass 1** (plan T13-T15): move evidence out verbatim behind a no-loss proof; cap the file by bytes.
- [ ] **Negative E2E journeys** (plan T16-T17): a dead provider per seam shows its honest surface; registration loss recovers without reload.
- [ ] **Bug-to-pin ledger** (plan T18): every closed bug in lessons has a test that fails on the pre-fix code.
- [ ] **Blocking freshness gates** (plan T19, gated on the daemon push gate): flip `tw-freshness` and `reproduce-first` from advisory.
- [ ] **AGENTS.md rewrite pass 2** (plan T20-T21): one short line per rule or a test; owner reads it.
- [ ] **Artifacts built, not committed** (plan T22): spike tw.css and login.css from the nix build; go or no-go.
- [ ] **One formatter owner per file type** (plan T23): table of owners; remove the choice points.
- [ ] **Weekly bug ritual** (plan T24): census, triage new fixes, add missing pins; Fridays.
- [ ] **Decisions recorded** (plan T26): no TypeScript or Elm rewrite, no wider BDD, reopen triggers in ROADMAP.

### 2026-12-03 fix-all-errors residue (status: docs/status/archived/2026-12-03_17-45_fix-all-errors-red-main-healed-to-one-red-job-status.md)

- [ ] **File the BuildFlow nix-hash-fix placeholder-hash defect upstream**: `1cda9405` wrote `sha256-AAAA…` into `nix/packages.nix`, its repair pasted a foreign hash. Recurred 2026-12-19 (`bb77aa7c` to `39a256c7`): three FOD hashes blanked, all three repaired with webphone's own module hash, so templ's module hash was wrong and every devshell job went red (runs 50494790974, 50498831676) until `a9c4e261` restored it. Again 2026-12-19 at 19:49 (`7d35935b`): an interrupted repair kept both templ hashes at the placeholder, and the daemon's push stayed blocked behind it while main sat red.
- [ ] **Find the formatter that re-indents `docs/contracts/**`** (13 files; dprint excludes the dir) and pin or exclude it.
- [ ] **Owner: go-appkit re-rule** once a tag contains `7adc8f3` (asks #59/#60/#61 closed 2026-11-29, untagged). Gate met: tag cqrs/v0.11.0 contains `7adc8f3` (checked 2026-12-04) — the re-rule is due; the ruling itself is not recorded.

### 2026-12-02 samber/do + health review harvest (review: docs/architecture-understanding/2026-12-02_17-50_samber-do-health-architecture.md; plan: docs/planning/2026-12-02_20-10_SUPERB-samber-do-health-honest-probes-pareto-plan.md)

- ~~**P0 journal gates no probe**: add a `cqrs` readiness leg + `WithCriticalServices`; delete the stale advisory comment (app.go) — the promotion gate in the cqrs composition contract § 6 fired 2026-11-09. ENGINE + `WorkerFailed` ONLY: the lag clause is idle-blind (`WorkerState.Lag` = time since the last processed event) and would 503 every quiet phone; execute via plan T01 + T05.~~ → done 2026-12-03 — `c498e15e` (lag clause gone, engine + `WorkerFailed` only, `cqrs` CRITICAL leg on `/healthz`; plan T01 + T05 + T06)
- ~~**P0 zero-config `readyz` is warn**: register the CRM pair only when the seam is on; pin overall `pass` (plan T03 + T04).~~ → done 2026-12-03 — `7e188b83` (the CRM pair registers only when the seam is on; `TestZeroConfigProbeIsPassAndCarriesNoCrmlLeg`, `TestCRMSeamIsOneProbeRow`)
- ~~**P1 injector-path health**: per-service probe timeout in `newInjector` (plan T02); `Shutdown` on the `app.New` error path; close `sys` in `newCqrs` failures (plan T09 + T10).~~ → done 2026-12-03 — `ffe10c80` (2 s bound, `TestInjectorHealthIsBounded`) and `e6e04fae` (`TestNewFailureShutsThePartialContainer`, `TestCqrsFailureReleasesItsHandles`)
- ~~**P1 arm the samber-linter health baseline** (7/19 probed) and rule each unprobed service~~ → DECLINED 2026-12-02: its floor counts resource-less services, so it can only be held by fake probes or re-baselining (plan §2.3); **P2** loops under a `Shutdowner` + probe leg (~~DEFERRED: app depth pin~~ → done 2026-12-03: `chatloop.Supervisor`, `chat-loops` leg, after the `authwiring` carve), drop the dead `*push.Fanout` provider (plan T03), fix the `App.Shutdown` comment (plan T11); ~~readiness-endpoint limiter~~ → DECLINED 2026-12-02: an app limiter shares one bucket with the loopback scraper behind the proxy (plan §2.3).
- ~~**P1 CRM probe cadence + recorder (plan T07, T08)**: the dashboard probes the CRM three times per second today; success memo 10 s and one row; DI audit plugin as go-health recorder.~~ → done 2026-12-03 — `ffe10c80` (10 s success memo, one probe row; live: 1 CRM hit over 12 s with the dashboard on) and `e6e04fae` (`TestHealthRecorderIsTheAuditPlugin`); cost: a revoked token surfaces within 10 s
- [ ] **P2 cross-repo + upstream (plan T12, T13)**: the stack's nginx serves the probes publicly — `limit_req` + 503-body scrub or a loopback fence (owner call); TWO go-cqrs-lite ask drafts await the owner: backlog-aware projection staleness (docs/drafts/cqrs-lite-asks/2026-12-03_backlog-aware-projection-staleness.md) and trim-through-schema-decorator (docs/drafts/cqrs-lite-asks/2026-12-02_trim-through-schema-decorator.md); filing them is the owner's. Stack runbook sync rides the same edit: a FAILED projection worker now holds `/healthz` at 503 naming the worker, so `telephony-health` pages on it.
- [ ] **Owner: the 10 s CRM success-memo window**: accept or shorten (self-review §f 13).
- ~~**T09 gap**: close a built flight recorder in the failed-build defer, or write the site ruling (self-review §f 16).~~ → done 2026-12-03 — `TestNewFailureReleasesTheFlightRecorder` (`internal/app/failed_build_test.go:135`) pins the failed-build defer releasing the built flight recorder
- [ ] **Table-driven probe-status matrix** (09-19 item 47): one test over livez/startupz/healthz × healthy/degraded/closed to lock the triple's semantics in one place (today single-case tests in app_test.go and readiness_test.go) (docs-health v11 harvest: 2026-09-19_22-29_self-health-superb-execution-status.md L165)

### 2026-12-03 number-first lines residue (status: docs/status/2026-12-03_06-50_number-first-lines-landed-ci-green-status.md)

- [ ] **A4 pbx-artmann `numbers` migration**: prepare the `hosts/pbx/default.nix` edit + gates-contract pin; deploy only on owner go.
- [ ] **Stack browser E2E** on the number-first markup (served-markup obligation).
- [ ] **Deprecation clock for `auth.users.extensions`**: owner names the release that starts rejecting it and whether the boot WARN names that version.
- [ ] **Track B leftovers**: transfer typeahead, RFC 2833 investigation, dock chip contrast measure.
- [ ] **Plan §5 owner answers**: the number-first plan (`docs/planning/2026-12-02_05-13_number-first-lines-and-call-surface-rebuild.md`) asks three owner questions (log in by number without a DID, mobile incoming takeover sheet or banner, admin FreeSWITCH visibility); mark the answers in the plan once the owner rules.

### 2026-12-02 leverage train owner rulings (harvested from the 19-09 execution status §f)

- [ ] **T17 derived catalog**: owner rules whether `systemcatalog.DeriveInto` renders a second, internal EventCatalog export; until then one derived catalog ships.
- [ ] **OTLP exporter**: owner rules the `otel/otlp` module + `observability.otel.endpoint` config key; stdout tracing is the only wired mode.
- [ ] **T22 authz route-posture suite**: `authztest.Suite` needs a route-posture registry first; pair with the `DispatchGate` audit-only row. Re-check 2026-12-04: both prereqs landed in cqrs-htmx (`route_posture.go` `RoutePosture` + `Bundle.RoutePostures()`, CHANGELOG 2026-11-03; `NewDispatchGate` + `authztest.CommandSuite`, CHANGELOG 2026-11-06 / ADR 0063) and webphone uses neither — remaining work is wiring the suite into the seam suites.
- **Owner-stream reload cost per command** (status §f next-25 root cause, measured 2026-12-02): the call-notes aggregate declares no snapshot, so every `note.save` reloads and JSON-decodes the WHOLE owner stream before deciding — 2 000 dispatches took 94 s plain and over 10 min under `-race`; check transcripts and dial windows for the same shape; fix is a snapshot strategy (T24) — ~~call-notes half~~ done 2026-12-03: `notesSnapshotStrategy` (boundedSnapshotStrategy, shared with threads), pinned by `TestNoteStreamSnapshotsBoundTheFold`; the call-note snapshot train (T24 S3) is closed for notes. Remaining: check transcripts and dial windows for the same shape.

### 2026-12-01 cqrs-lint owner-policy alignment (status report docs/status/2026-12-01_16-57_scoped-cqrs-lint-triage.md; rulings in `.cqrs-lint.json` + `.buildflow.yml`)

- [ ] **Owner ruling on the locked four: F003 OTel, F004 Prometheus, F007 dispatcher idempotency, F005 upcasters** (ADR-0170): adopt each, or record a `policy.owner-waivers` row naming the accepted fallback; the config deliberately carries none. Effort M.
- [ ] **Declare every event schema, then derive the catalog** (ADR-0170 "schema declarations everywhere"): `DomainConfig.Schema` / `system.SchemaEvent` per event type; `systemcatalog` derivation replaces the hand-built `webphone catalog` list. Effort M.
- [ ] **Event signing + payload encryption** (scorecard RECOMMENDATIONS; owner policy: no deployment is exempt): `signing/` on journal write and read, `encryption/` payload AEAD keyed from a provisioned secret file (NixOS `LoadCredential` lane). Effort L.
- [ ] **Durable at-least-once dispatch + command lifecycle** (the queue/ and commandlifecycle/ modules, `middleware.CommandIdempotency`): gated on `system.New` composing them upstream; re-check at each go-cqrs-lite bump. Re-check 2026-12-04: go-cqrs-lite's system/v4 `WithCommandLifecycle` now composes the commandlifecycle/v4 module (webphone touches it only in `internal/app/lifecycle_spike_test.go`), the queue module is still not composed there, and webphone already wires `middleware.CommandIdempotency` (`internal/app/dispatchresilience.go:97`, pinned by `TestCommandIdempotencySurvivesRestart`). Effort L.
- [ ] **`systemscenario` for the seam suites**: Given/When/Then over the same DomainConfig/DeploymentConfig the binary boots (ADR-0153). Effort M.
- [ ] **Stale-suppression gate in BuildFlow's embedded cqrs-lint path** (repo: BuildFlow): the toolspec takes no flags, so `--fail-on-stale-suppressions` runs only standalone. Effort S.
- [ ] **Rule-by-count pin instead of a prose sum** (repo: BuildFlow): EXPECTED SCOPED COUNTS is a comment; a constant sum hid the F031 directive loss. Effort S.

### 2026-11-24 architecture review #7 harvest (docs/architecture-understanding/2026-11-24_22-51_architecture-review.html)

- [ ] **Server pin full: decide the third raise** (F6): `internal/server` measures 5300/5300 at HEAD `c592dd22`; ledger 5200 → 5250 → 5300, four raises, zero lowers. The snapshot is stale: the ledger went 5330 (2026-12-02) → 5380 (2026-12-02) → 5390 (2026-12-04, measured 5389); `internal/arch/depthbudget_test.go` is the live ledger. Owner ruling first: carve a `contracts` package under `internal/server` (apidocs + wirecontracts + wirefixtures, 742 LOC, zero references into the hub, one in) as a fifth surface carve, or ride with the runway note naming the seam. Effort M.
- [ ] **Depth ratchet: first click down + the platform pin** (F6): lower `store` 1900 → 650 (measured 595); promote `server/platform` (1434) to the named pin the runway note ruled. Effort S.
- [ ] **Client-side depth pins** (F7): measurement-only pins in the `templBudgetPins` shape for island/app (6955 non-blank), shell.js (3328), app.css (3860; ~5040 since the island rules merged in 2026-12-01, `island/style.css` deleted). No split; the shell.js split stays DECLINED. Effort S.
- [ ] **Readiness-only DB rule: close the violation and pin it** (F8): `platform/metrics.go` reads `store.CountSessions` through `platform.Deps.DB`; move the count behind `session.Store`, drop `DB` from platform.Deps, add the arch pin. `auth:` convention applies. Effort S.
- ~~**One home for the journal boot recipe** (F9): six `system.DeploymentConfig` literals (app + five cqrs helpers) → one helper; one full domain list consumed by `app.NewCqrs` (11 decls) and `cqrs.NewCoreSystem` (10); two CLI one-shots compose through app-owned builders; the two lists stay apart on purpose (`FullDomain` has Enroll, the test helper `NewCoreSystem` cannot boot it).~~ → done 2026-12-02 — `cqrs.SQLiteDeployment(dsn)` is the only `system.DeploymentConfig` literal (`internal/cqrs/domain.go:94`; the domain-list test neighbors)
- [ ] **Name the journal kernel** (F11): move the eight shared helpers out of aggregate files (`dispatchOwnerCommand` in dialwindows.go, `humanScaleVolume` in threadsviews.go) and `NewCoreSystem` into one file; in-package motion. Effort S.
- [ ] **Test-drain row precedent is half right** (F10): `server/auth` has 0 test files; the carves that moved tests are api (5), hooks (7) and platform (5). Reword the standing-policy row; the next carve carries its tests. Effort S.
- [ ] **Refresh the architecture D2 pair again** (archreview-status §f 29): the `2026-11-19_07-41` pair predates two edges (147 → 149 at `c592dd22`); new dated files, old generations stay. Effort S.
- [ ] **Persist the review tooling in-repo** (archreview-status §f 30): the AST in-package coupling tool, the `-coverpkg` profile merge (maximum count per block) and the recount harness lived only under `/tmp/archreview`, which the 2026-11-25 reboot wiped; series #8 re-derives them and lands them as repo scripts. Effort M.
- [ ] **Generate `docs/architecture-understanding/INDEX.md`** (archreview-status §f 31): the series table of contents is hand-maintained; `scripts/status-index.py` covers `docs/status` only. Effort S.
- [ ] **`scripts/docs-gates.sh` vouches for the report `report_glob` names** (archreview-status §f 32): `status_f_gate` sorts every `docs/status/*.md`; the battery and `status-index.py` read `2*.md`; a non-conforming report name splits them. Effort S.
- [ ] **CI leg for `scripts/status-index.py --check`** (07-23 report §f 45; archreview-status §f 33): a fast-checks job, so a report the generated table omits reds main the day it lands. Effort S.
- [ ] **SKILLS: editorial template at phone width** (archreview-status §f 34) (repo: SKILLS): the two-column stat cards need a 390px viewport (six-character values at 2.6rem) and `.where` does not wrap long paths; report #7 carries a `<wbr>` patch for one line. Effort S.
- [ ] **SKILLS: architecture-review method notes** (archreview-status §f 35) (repo: SKILLS): recount before the first splice; the profile-merge note; a kept home for render slices or drop that step from the checklist. Effort S.
- [ ] **SKILLS: status-report Output section** (archreview-status §f 36) (repo: SKILLS): four HTML steps sit under the `.md` default. Effort S.
- [ ] **Landing script with parity by construction** (self-review status §f 36): rehearse in a shared clone, take the file list from the clone's `git diff --name-only`, refuse a dirty or moved base, pre-flight on the pristine tree, land in one call, prove byte parity; the 2026-11-25 landing forgot one file until its parity check caught it. Effort S.
- [ ] **CI leg for `scripts/ci-verdict.sh --self-test`** (self-review status §f 37): no CI job runs the script; the zero-run crash of 2026-11-24 shipped without a red. Effort S.
- [ ] **Six-width overflow probe as a repo script** (self-review status §f 38): the text-level probe that found report #7's phone-width overflow lived under `/tmp/archreview`, which the 2026-11-25 reboot wiped; rewrite it (an iframe for widths under 500px, text-node ranges) as a mechanical gate for `docs/` HTML reports and run it over the series' earlier reports. Effort S.
- [ ] **Lessons batch: the review-7 landing** (self-review status §f 39): a zero-row case in every self-test; a report cannot carry its own landing; the file list from the rehearsal diff; an iframe for viewports under 500px (headless Chromium clamps the window); the freshness gate's accidental token overlap; a typed backslash-n from the edit tool. Effort S.

### 2026-11-24 fleet-libs re-audit harvest (from the 2026-11-23_00-52 status report §f; ledger: docs/planning/2026-11-24_01-24_SUPERB-post-deploy-pareto-replan.md §6)

- ~~**Vulnerability id fix** (00-52 §f 2; plan T07): `GO-2026-97054` is wrong — the source says `GO-2026-6859` / `CVE-2026-97054` (`httputil/CHANGELOG.md:12`); fix `AGENTS.md:12`, `docs/review/libs/index.html:1023` and `:1082`.~~ → done 2026-11-24 — AGENTS:12 landed with the living-doc batch (`586ff894`), both index.html sites with the T07 index reconciliation (`9546b9e5`: vuln id corrected ×2, plus the go-health→go-error-family RegisterStdlibDefaults move, the 14-limit/14-Query Strengths counts, the metaengine/v4/cap.go path, the templ FULLY-RULED + etag v0.6.2 card updates); `rg GO-2026-97054` now matches only historical task text (the plan + the 00-52 report).
- ~~**`scripts/ci-verdict.sh` pages past the watch lane** (00-52 §f 3; T04): the `head_sha` query reads one page; the 15-minute `watch` lane pushed the CI run off it, so the red tip `10327ed8` answered "no CI-WORKFLOW run" for 31 h.~~ → done 2026-11-24 (`362956ab`): both query sites paginate until `total_count` is covered; PAGE_CAP 20 answers greppable `PAGE-CAP-EXCEEDED` rc 3; self-test 11/11 (page-2 fixtures proven failing pre-fix); live rc verified `10327ed8`→2 RED, `94157138`→0.
- ~~**Fleet-libs index reconciliation** (00-52 §f 4–6; T07): the appendix block (stale date label; dead metaengine/cap.go path), Strengths ("8 keyed rate limiters", "11 Query declarations"), Findings cards 3/4/5, and the go-health row's misplaced `RegisterStdlibDefaults`.~~ → duplicate — the Vulnerability id fix row above: the same T07 reconciliation landed in `9546b9e5` (index.html now reads 14 keyed rate limiters / 14 Query declarations; no metaengine/cap.go or `RegisterStdlibDefaults` left)
- [ ] **Read-through of the 22 subagent-written report bodies** (00-52 §f 9, 22, 29; T11, T12): prose claims, score inputs, the dprint reflow, one provenance header line each.
- ~~[ ] **Dependency train** (00-52 §f 10; T08): cqrs-htmx root v4.19.0, usermgmt v4.21.0, loginpage v4.19.0, identity-model v4.18.0, plus one zero-API floor bump named in the plan; bump-preflight, tidy, vendorHash in ONE command, `auth:` commit, CI watch.~~
  → done 2026-11-27 — landed b95db765 (CI GREEN, `auth:` prefix per convention): all four family tags + templ v0.3.1118 + templ-components v1.27.2 (the accent-* remap mirrored into both artifacts) + datastar indirect; vendorHash re-pinned via the goModules rebuild; full suite + session suite + buildflow + flake eval green; the gate's crypto/sha1 arrival is handled by a reasoned library-policy skip (coturn TURN REST protocol), upstream ask filed as library-policy#80; the config.js android-key fixture (wire fixture b) landed with the train.
- [ ] **Go 1.27.4 toolchain roll — gated on nixpkgs** (00-52 §f 11; T27): GO-2026-6859 (a net/http `MaxBytesReader` crash); `nix eval nixpkgs#go_1_27.version` read 1.27.3 on 2026-11-24 and 1.27.4 on 2026-12-04 (gate met), while `go.mod:3` still says `go 1.27.3` — the roll can proceed; watch row in `docs/watches/2026-11-08_standing-watch-calendar.md`.
- ~~**`scripts/fleet-tags.sh`: heading without `v` + swept and skipped counts + re-sweep** (00-52 §f 13, 25; T09): the `v`-prefixed-heading regex skipped 20 of 24 fleet repos on 2026-11-22.~~ → done 2026-11-24 (`78a10215`): no-v CHANGELOG headings accepted, `vendor/` excluded, sweeps end with the tally line (`swept 24/24 repos (53 CHANGELOGs checked, 0 skipped)`); self-test 6/6; re-sweep: ZERO missing tags fleet-wide (the one UNTAGGED finding is go-cqrs-lite root v4.14.1, a release-train heading artifact — tag exists as `cmd/cqrs-lint/v4.14.1`).
- ~~**`scripts/citation-sweep.py` + cite hygiene** (00-52 §f 14, 16–18; T10): the stale cite `templ-components.md:19`, four ambiguous cites, the library-side cites; baseline 168 resolvable, 160 in range.~~ → done 2026-11-24 (`e81781fb`): the ported sweep + an advisory tail in `scripts/audit-verify.sh`; 16 bad cites → `182 cite(s): OK 182`; rot fixed: five `blob.Save` call sites (fifth `internal/fax/service.go:222`), `.wp-error` pins server_test.go 391→422, messages_test 206→208, textagent 251→173; self-test 9 sabotage-proven.
- ~~**`scripts/audit-verify.sh` in the watch lane + tip-unchanged skip** (00-52 §f 15, 37; T05): a rotted verify line is caught the day it breaks.~~ → done 2026-12-03 — `scripts/audit-red-watch.sh` replays `scripts/audit-verify.sh` in the watch lane (`.github/workflows/watch.yml:52`) with the tip-unchanged skip (`SKIP same-tip-verified`); last touched `42dca561`
- [ ] **Fleet-libs index polish** (00-52 §f 19–21, 30, 31; T13): one-line verdict cells, a real pin/latest pair on the go-cqrs-lite row, summary split, a trace stylesheet, `index-render.jpg` with all 25 rows, a vision-model check.
- ~~**Evaluate `RegisterStdlibDefaults`** (00-52 §f 24; T14): zero call sites beside 9 `RegisterClassifications` prod sites — adopt or write the decline in `docs/review/libs/go-error-family.md` row 6.~~ → decided 2026-11-27 (pareto T14) — the decline is written: row 6 of `docs/review/libs/go-error-family.md` ("RULED 2026-11-27 (pareto T14): `RegisterStdlibDefaults` stays UNREGISTERED by decline"); 0 call sites in `internal` + `cmd`
- [ ] **Lessons batch** (00-52 §f 23, 36; T15): `docs/lessons.md` for ~~the awk-mangle tag query, the fleet-tags heading hole, the ci-verdict page-one blind spot, relay identifiers~~ → done 2026-11-27 (4 of 5; `docs/lessons.md` § Fleet-audit tooling blind spots); the clone-not-worktree rehearsal (the fifth) is still missing.
- [ ] **Library-deep-dive fleet runbook** (00-52 §f 27; T15) (repo: SKILLS): relay means re-derive; a narrative commit per group; the vision `model` override; ratchet headroom.
- ~~**go-sse `[0.7.0]` heading** (00-52 §f 35; T27) (repo: go-sse): the release's notes sit under Unreleased (`docs/review/libs/go-sse.md`).~~ → done in go-sse — its `CHANGELOG.md:40` reads `## [0.7.0] - 2026-11-04`, tag `v0.7.0` exists; the bump landed 2026-11-05 (`docs/review/libs/go-sse.md`, `go.mod` pins v0.7.0)
- [ ] **Owner: four scope calls** (00-52 §f 26, 28, 32, 38; T01): the `idemtest` companion-rule exemption; submodule-exhaustive scoring for the `**` families; an on-disk AuditLog read projection; a separate `httputil-endpoints.md` or not.

### 2026-11-24 report-harvest batch (from the 2026-11-22 14-09, 15-59 and 17-39 status reports' §f; ledger in the 2026-11-24_01-24 pareto plan §6)

- ~~**06-50 §f 22 (c-6): the faxCopyKeys extraction deferred the full `go test -count=1 ./...` + island gates to a later run** (scoped suites only: fax + views + server green, `nix fmt` 0 changed)~~ → done 2026-11-24 (harvested + discharged by the pareto session): the full suite ran green at the extraction-bearing tree (sole non-ok line the no-test-files notice; island node specs 0 failed/skipped; `tsc -p . --noEmit` clean); the report item is annotated resolved in place.

- [ ] **go-structure-linter #13** (14-09 §f; T27) (repo: go-structure-linter): skip `*_test.go` in `isTestDataFile`.
- [ ] **docs-health `annotate.go`: per-cell table strikes** (14-09 §f) (repo: SKILLS): a 120-minute change to the skill; rides the next docs-health visit.
- [ ] **Red-main watcher: fourth missed red window** (14-09 §f; T05) (repo: projects-management-automation): 2026-11-22 17:12Z → 2026-11-24 01:04Z, `10327ed8`, format rc=20; interim: `gh run list --workflow ci.yml`.
- ~~**Owner: Android v0.2.3 release decision** (14-09 §f; T01) (repo: webphone-android): the `lines[]` train rides it.~~ → done in webphone-android — tags `v0.2.3`, `v0.2.4` and `v0.2.5` exist (`git tag -l --sort=-creatordate`, checked 2026-12-04); the release decision is made
- [ ] **Full `BUILDFLOW_NO_RESULT_CACHE=1 buildflow` run** (15-59 §f 2): certify the 2026-11-22 train; settle the 220-item baseline question; gated on a quiet host window. Also the 16-58 dial pad report §f 19-21 and the 23-50 dedup sweep report §f 5 (the first fully-green full run, the buildflow `nix-build` step's exact invocation); and the 2026-12-21 00-18 resume-gap report §f 40 (the full pass at the next train start).
- [ ] **cqrs-lint P012 upstream ask** (15-59 §f 6; T27): the WAL suggestion is unsatisfiable on a query_only DSN; verify-then-file.
- [ ] **`docs/lessons.md`: the `go test -overlay` negative-proof pattern** (15-59 §f 9; T15).
- [ ] **AGENTS.md Buildflow-health one-liner** (17-39 §f 7; T15): the binary-freshness-on-shared-checkouts class, the PATH-shadow check.

### 2026-11-21 release-v2150-chain harvest (from the 07-44 release-train report §f)

- ~~**release: wait for quiet, then re-run v2.15.0** (07-44 report §f 1-2): load
  < 30 trending down, webphone commit cadence < 5/8min, clean tree; before the
  re-run `nix flake check --no-build` is the eval authority; the re-run needs
  `WEBPHONE_RELEASE_SKIP_VERSION_GUARD=1` (the half-release bump `2be14b73` is
  already on main — step 3 answers "already 2.15.0").~~ → done 2026-11-21: the
  firing session cut the tag at the 14:42 quiet window (`75913f1a`, signed);
  after their 2h20m stall the whole-list session resumed per this row's own
  clause — marker `bc73dd30`, clean-clone resume at the 18:09 window with steps
  1-6 all green (the new step-1 eval precondition included, no override needed
  on resume: tag==flake version), then the manual tail at the 19:0x window.
- ~~**release: step 5-9 chain** (07-44 report §f 5-6): tag push + ls-remote verify,
  gh release notes eyeball ([2.15.0] section non-empty, the sidebar-rail bullet
  present — verify the fold kept it), lychee, stack relock (telephony
  webphone→v2.15.0), aarch64 cross-builds + ELF b700 guard.~~ → done
  2026-11-21: tag `v2.15.0` signed + verified on origin (`48e01294` → commit
  `75913f1a`); lychee 667 links / 0 errors; stack relocked to the TAG commit
  (attribution `b543560`, the pre-staged sha corrected to the actual tag
  target) with browser E2E + webphone VM builds + FULL stack `nix flake check`
  ALL GREEN on the pushed tip (`9703f3f`, after the doc-counts 52→53 heal);
  aarch64 cross-builds green with the ELF guard reading real `b700` bytes;
  gh release published with the full [2.15.0] section (rail bullet included):
  github.com/LarsArtmann/webphone/releases/tag/v2.15.0.
- ~~**watch: telephony CI at 508c789** (07-44 report §f 8): the lens vendorHash fix
  (0b83c4f) is what greens the serialized VM suites that have been red since
  2026-11-19; if the fe6eb88 run completes red on the PRE-fix pin, annotate it
  superseded.~~ → closed by supersession 2026-11-21: the release's step-7
  full stack `nix flake check` (all 53 checks, green at `9703f3f`) re-verifies
  every VM suite the Forgejo run at that sha would have — a stronger proof than
  the pending run's verdict, and the stack tip has since moved twice. The lens
  pin's own proof: the suite list includes `telephony-lens` green.
- ~~**pbx-artmann relock + staging** (07-44 report §f 9-11): one
  `nix flake update telephony` covers the lens fix + the webphone tag once step 7
  lands; lock-drift-probe requires webphone pin MATCH + ALREADY-LATEST; restage
  over a settled tree only; baseline block at the CHANGELOG tail, root read in
  the same breath.~~ → done 2026-11-22 — the stack CHANGELOG's `## 2026-11-22 (15:37 cet — deployed)` ledger row: hold `ccd3249` → `e880465`, webphone pin = the v2.15.0 tag commit, lock-guard green (T06 verified 2026-11-24).
- [ ] **owner handover + post-deploy probes** (07-44 report §f 12-15): switch command
      + paste-backs (unit states, /version=v2.15.0, rail screenshot), rollback ladder
      in the handover, post-switch ui-track vs the pre-rail captures, verify-live
      arms; ~~CHANGELOG deploy ledger + FEATURES closure stamp, webphone-smoke --base~~
      → done 2026-11-22 — `CHANGELOG.md` "Deployed 2026-11-22 14:37:11Z — live on
      pbx.artmann.tech", `FEATURES.md` "Re-verified against" closure stamp,, and
      `scripts/webphone-smoke.py` documents `--base`.
- [ ] **owner calls: mobile bottom bar + T2-vs-T3** (07-44 report §f 16-17): all-8
      slots vs 5+More; per-page layouts vs presence workspace ordering — both
      retracted-fabrication questions, genuinely open.
- ~~**update-vendor-hash entry-refusal** (07-44 report §f 19): refuse when
  vendorHash.nix already holds the sentinel fake — today the EXIT trap restores
  the poison; selftest-pin the refusal.~~ → done 2026-11-21 (whole-list
  session): the pbx-lens flake app refuses at entry when vendorHash.nix holds
  a sentinel (`sha256-[A0]{20,}=`); the deliberate-repair override
  `UPDATE_VENDOR_HASH_ALLOW_SENTINEL=1` skips backup/restore entirely (a
  poisoned pin has nothing worth restoring). Pinned END-TO-END by pbx-lens
  `scripts/check-vendor-hash-refusal.sh` (the REAL app via nix run against a
  poisoned fixture repo; asserts the message, the nonzero exit, and that the
  refusal path creates no .bak), wired into verify-all beside the doc gates.
  Landed pbx-lens `aa4c830`+`c775eb6` (pushed).
- ~~**daemon sentinel denylist proposal** (07-44 report §f 20): the auto-commit
  daemon must never commit `sha256-AAAA…`/`sha256-0000…` sentinel content —
  three poisoning occurrences now (2026-11-02 + two in pbx-lens).~~ →
  proposed 2026-11-21 (whole-list session): pma
  `docs/decisions/2026-11-21_sentinel-denylist-proposal.md` (commit
  `52322091`) + the pma TODO "SD" row — pre-commit scan refuses the sweep,
  WARNs one greppable line, nil=ON default, explicit-false escape, pbx-lens
  canary. OWNER-GATED (the daemon runs live); a fourth occurrence is the
  trigger to decide.
- ~~**release.sh step-0 eval precondition** (07-44 report §f 21): the dry-run checks
  preconditions, not tree health — an eval-red main passed and cost a full
  buildflow cycle; `nix flake check --no-build` belongs in step 1.~~ → done
  2026-11-21 (whole-list session): step 1 gained `run nix flake check
      --no-build` right after the version-binding guard (dry-run-aware via the
  `run` wrapper); an eval-red tree now dies at step 1 instead of after a
  full buildflow cycle.
- ~~**release-window convention** (07-44 report §f 30-31): a release needs a quiet
  window (assert_clean_tree cannot beat the daemon; step 7 raced it too — commit
  became "ahead by 1" mid-commit); sessions pause commits or the release locks
  the tree; also identify the 985-commits/8min churn loop and propose the daemon
  mtime-debounce.~~ → done 2026-11-21 (whole-list session): the runbook's
  hard-won rules gained "The release window is exclusive" — marker row
  BEFORE firing (13:04 §e-4 discipline, practiced on the v2.15.0
  resume), the firing session runs NOTHING heavy in parallel (the
  step-7 load gate fired at 22.5 beside the resuming session's own
  go-test gates — live evidence), concurrent sessions keep the STACK
  repo untouched for the release's duration, and the daemon churn half
  is CLOSED by code: the pma push-heat gate's `push_defer_seconds`
  mtime-debounce (landed `1bf82129`, owner canary pending) is the
  durable fix for the commit-storm class.
- ~~**docs-gates v0.3.1 upgrade parity** (07-44 report §f 26): the pbx-artmann
  daemon sweep to 67d7d27b is CI-green, but the documented bar is a fresh parity
  diff against the frozen oracle + battery; also record the upgrade in that
  repo's CHANGELOG or pin back to the tag form.~~ → verified done in-tree
  2026-11-21 (whole-list session): pbx-artmann's flake pins the TAG form
  (`github:Artmann-Technologies/docs-gates/v0.3.1`), and its own
  CHANGELOG's 2026-11-21 night entry records the v0.3.0→v0.3.1 bump with
  the battery evidence ("ci green at the tag, relocked, the four
  docs-gates-fed checks built green at the new pin") — the unstable
  67d7d27b sweep was superseded by the tag re-pin the same night. The
  repo's CI is Forgejo-side (GitHub 404s on the private repo), so the
  CHANGELOG's recorded verdict stands as the evidence home.
- ~~**small residue** (07-44 report §f 22-25, 27-29, 32-36): delete the local
  release-line branch post-merge; island node suite's 2 base failures (drafts
  pill state) — repair train or recorded acceptance; INDEX.md row for the 07-44
  report; CHANGELOG "Fixed" entries for the eval-red main heal, the lens hash,
  the tag ancestry merge; stale-prod-watch tolerance for source-2.15.0 vs
  prod-2.14.0; lens CI verdict on 0b83c4f; rail report §f rows 47-50 harvest
  check; closing pbx-artmann battery; trash the scratch logs.~~ → done
  2026-11-21 (whole-list session), item by item: `release-line` deleted
  (merged); the island node suite is 370/370 ZERO failures (the 2
  drafts-pill base failures healed with the consolidation train); the
  07-44 report rides INDEX.md; the eval-red heal (81b52f3b, vm-tests
  import path) and the tag-ancestry merge are test-infra/git-surgery —
  changelog-SILENT per the bar's test-only exemption — and the lens
  vendorHash fix belongs to pbx-lens's own CHANGELOG; the
  stale-prod tolerance is the watch's existing 24h young-release grace
  (`STALE_PROD_THRESHOLD_HOURS` — a fresh v2.15.0 release never files
  against prod-2.14.0 inside a day); lens CI was red TWICE on the
  styles-guard tailwind pin lagging the nixpkgs lock (4.3.4 vs 4.3.5,
  one banner line) — healed `f907d26` per the guard comment's own
  rule; the rail report's §f 47/48 are owner-parked (T2 scheduling +
  the deployed-rail review both gate on the owner deploy) and 49's
  rollback ladder lives in the owner-handover row above; the
  pbx-artmann battery rides row "docs-gates v0.3.1 upgrade parity"
  below; work/{new,old}-list.txt trashed (work/lint stays — the
  `-plain` CI lane's output home).

### 2026-11-21 report-harvest batch (from the 02-15 and 02-28 status reports' §f)

- ~~**v2.15.0 concurrent-train end-state watch** (harvested 2026-11-21
  from the 02-28 report §f): re-check the concurrent v2.15.0 train's
  end state (tag cut? pushed? gh release?) — do NOT double-fire
  `release.sh`; if their train stalls, run `scripts/release.sh 2.15.0`
  from a clean clone per the preflight rule (battery + race + lychee
  - docs battery green at the fold first).~~ → COMPLETE 2026-11-21
    ~19:30 CET: the firing session stalled >2h after cutting the tag
    (`75913f1a`, 14:42); the whole-list session resumed per this row's own
    stall clause (marker `bc73dd30` at 17:05), drove the script's resume
    path (steps 1-6 green at the 18:09 window incl. buildflow no-cache,
    go tests, flake check, smoke 200 checks, vulnix triaged, lychee
    667/0), then the runbook-sanctioned manual tail for the load-gated
    remainder (stack relock+attribution+E2E+VM+full flake check green and
    pushed `9703f3f`; aarch64 ELF `b700`; gh release published). Two
    heals rode the tail: the pre-staged lock-guard attribution named the
    13:04 tip instead of the actual tag commit (`b543560`), and FEATURES'
    check count was 52 vs the derived 53 (`9703f3f`).
- ~~**Owner: host switch on pbx.artmann** (harvested 2026-11-21 from
  the 02-28 report §f): the deploy authorization is ssh-owner-only —
  the 00-51 §g Q2 sequence stands.~~ → done 2026-11-22 — the switch EXECUTED by the owner (activation 2026-11-22 14:37:11Z; live `/version` v2.15.0 @ `75913f1a`; pbx-artmann deploy ledger).
- [ ] **Owner: first real outbound fax (E6)** ("Owner: first real
      outbound fax (E6).", harvested 2026-11-21 from the 02-28 report
      §f): the fax lane's first REAL outbound send on production is the
      owner's acceptance moment — the e2e and fixture arms already cover
      the machine half.
- ~~**Pin the failed auto-transcribe render** (harvested from the
  archived 2026-10-08 SUPERB-asr-continuation report's open row:
  "Check what the attachment transcript div renders after a failed
  auto-transcribe; pin it")~~ → done 2026-11-21 (pareto T18 follow-up):
  the render IS the honest line — `Transcription failed (HTTP <n>)`
  lands IN the transcript node (shell.js `runTranscribe`'s catch),
  visible and named, never a silent empty div; now pinned by the
  "a failed auto-transcribe renders the honest failure line into the
  target" spec in island-tests/shell.test.mjs (suite green,
  fail 0).

### Line-ownership model residue (2026-11-18 — harvested from the 19-21 status report §f)

- ~~**webphone-android adopts the `lines[]` wire** (§f-5): the JVM
  suite stays green on the typed session identity (credential arms
  only), but the shell should render its line picker from
  `lines[{extension,did}]` (DID-first labels) and re-vendor the
  `docs/contracts/wire/` fixtures via its sync script.~~ → done
  2026-11-21 (the concurrent android train + this session's tail):
  `SessionApi` decodes `lines[{extension,did}]` (active first; a
  key-less answer degrades to the single top-level line), the
  wake-detail sheet lists the owned lines ("Your lines", DID-first
  labels, active marked) and switches via `POST
      /api/session/switch` over the CSRF dance with a pure verdict
  classifier (live call blocks); `WireContractTest` pins lines[]
  AND the parallel `numbers`/`extensions` lists' absence;
  fixtures re-vendored (sync gate green); android CHANGELOG entry
  landed, ktlint/dprint canonicalized, the FULL verify-gate green
  (assemble + JVM suite + ktlint + KGP parity + 16 KB zipalign +
  abi + contrast + dprint), pushed to BOTH remotes.
- ~~**SSO-only identity resolution verified end-to-end in the stack
  fixture** (§f-6): the app-level pin
  (`TestSSOOnlySessionResolvesIdentity`, ssoStub) landed 2026-11-18;
  the remaining leg is an OIDC-lane-with-passkey-off deployment
  check in the consuming stack's fixture (fake IdP or the Pocket ID
  VM lane).~~ → done 2026-11-21 (pareto T21, ROOT-FIXED not
  fixture-papered): the suite's first run found the stack's typed
  OIDC lane UNBOOTABLE with passkey off — the app folds the shared
  `auth.users` map into its passkey shape, which then demands
  rp_id/rp_origins the module rendered only under `passkey.enable`,
  and `telephony-eval`'s oauth2Check had pinned that unbootable
  shape as its PASS condition. Fix: `shared.nix` derives ONE
  `webphoneIdentityOn` (passkey OR SSO) + `webphoneRelyingParty`;
  `web.nix` renders `auth.passkey.{rp_id,rp_origins}` whenever the
  identity layer is on; `default.nix` keys the usermgmt.db backup
  inventory + the rpOrigins assertion on the same predicate (the
  identity DB carries every SSO login's audit journal). Verified:
  `telephony-webphone-sso-only` GREEN end-to-end (boot + rendered
  config + SSO door + begin→authorize→callback→`/api/session`
  resolves 1000/Lars, anonymous 401), the passkey-on
  `telephony-webphone` suite GREEN (lane render unchanged), the
  flipped `oauth2Check` proven to bite (pre-fix tree + new eval.nix
  FAILs), telephony-eval green. Stack commits 790a438..HEAD.
- ~~**Ownership hot-reload** (§f-16): design sketch:
  docs/planning/2026-11-18_ownership-hot-reload-sketch.md — SIGHUP
  vs file-watch re-join is an owner call; do not implement without
  it.~~ → design DONE 2026-11-18 (follow-up train) — the sketch
  landed (MapSource atomic-swap seam, boot-equal validation
  doctrine, live-session semantics, SIGHUP-vs-file-watch table
  with a non-binding SIGHUP recommendation). The IMPLEMENT arm
  stays owner-gated on the trigger call (19-21 §g q2 / 20-03 §g
  q3); a ruling spawns a fresh row.
- ~~**pma daemon push heuristic** (§f-8): don't push while test
  files are seconds old (the 19-21 §d/§e commit-race class) — the
  push lives in pma/go-commit's `WithAutoPush`/`pushProject`
  (projects-management-automation, operations.go), a fleet-wide
  LIVE daemon, so this is a cross-repo pma train (age heuristic +
  rollback story + one-repo canary), NEVER a webphone-side edit.
  Webphone-side mitigations already shipped: one-call stage+commit
  discipline per unit (20-03 report). IN FLIGHT 2026-11-21 ~08:15
  by the concurrent whole-list session (pma-daemon/pushheat.go +
  committer/operations edits uncommitted in the pma repo) — not
  double-fired; re-check their landing before touching pma.
  **Priority:** Low ·
  **Effort:** M (pma repo). Mirror row in pma's own TODO_LIST when
  picked up.~~ → code half done 2026-11-21 (pma `1bf82129`): the push-heat gate landed in pma — `CommitSettings.PushDeferSeconds` (default 0 = off, so the deployed daemon is byte-neutral until armed), `commitWithPushHeatGate` (a hot tree commits WITHOUT the immediate push; a per-repo cool-down timer owns it), the `pushProject` gate, and the `CommitWithoutPush` seam, pinned by pushheat/commitwithoutpush tests; the mirror row (PD) lives in pma's TODO_LIST. REMAINS owner/deployment: rebuild+redeploy the daemon, arm the one-repo canary (webphone — its 60-min push-stall bar backstops a stuck deferral), watch a day, then fleet; rollback = the knob back to 0.

### UI/UX destination trains (ratified 2026-11-11 — plan: docs/planning/2026-11-11_15-11_ui-ux-destination.md)

- ~~**Train 3 tap-through proof** (§f-13 of the 04-09 report): a driver script taps
  Phone → island full-screen → a real tab returns, capturing the three states —
  the tab's LOOK is captured (bar fits 8 slots after the `min-width: 0` fix,
  probe-verified `scrollW 358 ≤ nav 360` at 375px) but the FLOW is unproven.~~ →
  done 2026-11-12 — `ui-capture.py --tap-through` (390x844, asserts all 3 states in DOM, aborts non-zero) ran GREEN 3/3; and it caught a REAL shipped defect: the phone-focus rule hid `.wp-main-col` (nav inside it — the only return affordance), fixed to hide `#tab-content` + `#wp-tab-error` only, re-proven green (app.css `@media (max-width:900px)` block)
- ~~**Stack E2E strip assumption** (§f-14): the strip gained a JS-created button child;
  `refreshNav`'s `[data-tab]` walk is safe by construction — confirm the stack's
  `tests/browser-e2e.py` never assumes a strip child count.~~ →
  done 2026-11-12 — verified: the stack E2E touches the nav ONLY via `[data-tab='{tab}']` exact selectors (line 680), no child-count walks; the JS-created Phone tab carries NO data-tab attribute — safe by construction
- ~~**German stacked-table lane** (§f-12): the mobile History stack renders
  `td[data-label]` copy from markup — verify the longest DE labels ("Zeit"/"Dauer")
  fit their cells at 390px (the lane was verified EN-only).~~ →
  done 2026-11-12 — measured GREEN at a TRUE 390px viewport (WebDriver `set_window_size`; the `--window-size` flag silently clamps at 500): a fake PBX (`/phone-api/history` + the voicemail-summary credential verify) served 3 CDR rows and every Zeit/Dauer stacked cell fits (scrollW == clientW, no lane-wrapper overflow); gotcha recorded — a harness `--window-size 390x844` boot measures 500px wide unless the WebDriver API resizes
- ~~**Phone label i18n** (§f-15): the label is English-only by the D3 shell rule while
  the localized tabs sit beside it — owner eyes or an owner exception.~~ →
  done 2026-11-12 — batched as Q1 of docs/planning/2026-11-12_07-05_owner-calls-batch.md (default stands: D3 keeps the label English)
- ~~**Destination-doc wording** (§f-29): Train 3's acceptance line says
  "ring-while-closed parity"; the shipped tab is navigation focus, not push —
  align the plan wording with what shipped.~~ →
  done 2026-11-12 — the acceptance line now reads navigation-focus parity (wording-only diff in docs/planning/2026-11-11_15-11_ui-ux-destination.md)

### UI token/craft + Train 2/3 residue (2026-11-12, harvested from the 04-09 report §f)

- ~~**Hover matrix per surface** (§f-18): `--hover SURFACE=SELECTOR` pairs so the
  hover lane can vary per shot instead of one global selector.~~ →
  done 2026-11-12 — `--hover-map` shipped (repeatable SURFACE=SELECTOR, last-wins parse) and proven live: messages/history/settings × light/dark at 390x844 = exactly 6 shots
- ~~**Fixed-element caveat print** (§f-19): full-page CDP captures render
  `position: fixed` at the original viewport's bottom — one harness print
  prevents the next "the bar is mid-image" misread (cost a §d scare once).~~ →
  done 2026-11-12 — main() prints the caveat once on every full-page run (ruff + self-test green)
- ~~**helpers.mjs registry-root doc** (§f-20): the stub's querySelector walks
  registry-root SUBTREES only (a root can never match itself; `body` is not a
  root) — write it where the next spec author will read it (cost a debug session).~~ →
  done 2026-11-12 — doc line landed at the document.querySelector stub in island-tests/helpers.mjs
- ~~**`.wp-day-head` dual context** (§f-21): one class, two display semantics
  (flex in transcripts, table-cell in the CDR table) — split the classes at the
  next touch of either.~~ →
  done 2026-11-12 — split landed: CDR rows now `wp-table-day-head` (app.css counter-rule block + 2 container-query sites, history.templ + regenerated `_templ.go`, 3 history_test.go pins renamed); transcripts keep `.wp-day-head`; both suites green
- ~~**Table region focus ring** (§f-22): the scroll wrapper's `tabindex="0"` needs a
  focus-visible check INSIDE the container — sticky heads clip the ring.~~ →
  done 2026-11-12 — `.wp-table-wrap:focus-visible` ring added (outline-offset −2px)
- ~~**Empty-state action buttons** (§f-23, owner eyes): rows point at the composer
  ("add one above") but carry no button — the library supports ActionText;
  ruled out as a duplicate affordance, owner may disagree.~~ →
  done 2026-11-12 — batched as Q2 of docs/planning/2026-11-12_07-05_owner-calls-batch.md (the decline stands by default)
- ~~**Island state-layer mirror** (§f-25): `island/style.css` took the token
  additions but not the hover state-layer sweep — deliberate (island buttons
  use :active scale) or a gap? Decide, write the ruling.~~ →
  done 2026-11-12 — ruled DELIBERATE: island buttons own color-shift hovers (accent-strong/danger-strong/surface-2) + press-scale (reduced-motion-neutralized); the shell's 6% overlay sweep is a dense-row idiom, not an island obligation
- ~~**art-dupl sweep** (§f-30): the table stack lane / reports grid / contacts grid
  share grid idioms — adjudicate fresh clones against the pinned baseline.~~ →
  done 2026-11-12 — pinned v0.7.2 `-t 1` sweep: the three grid lanes carry ZERO clone groups (CSS/templ idiom, not Go duplication); baseline 110 holds; the run's one new group is another session's in-flight VoicemailSummary twin (fix-forward; sweep-log row in docs/dedup-registry.md)
- ~~**whitespace-drift CSS-indent verification** (§f-31): confirm the formatter
  adjudication would catch a 1-space-indent CSS commit (the §d-3 incident class).~~ →
  done 2026-11-12 — planted probe: treefmt re-indents the 1-space CSS ("1 changed") and `--ci` mode exits 1 on the non-canonical bytes; canonical file passes
- ~~**`wp-phone-focus` seeded capture** (§f-32): a 390-wide pass with the focus class
  pre-seeded via script — the dialer-focus LAYOUT is captureable without taps.~~ →
  done 2026-11-12 — `--seed-class html=wp-phone-focus` run captured the dialer-focus layout (2 shots, 390x844) without taps
- ~~**Sticky-head stacking** (§f-35): table thead z-index (1, inside the wrapper)
  vs palette (200) and toasts (100) — confirm no bleed when a toast crosses a
  scrolled table.~~ →
  done 2026-11-12 — census + ladder commented in app.css above `.wp-table thead th` (thead 1 < header 10 < snippet picker 30 < mobile island 50 < mobile nav 90 < skip links + #toasts 100 < palette 200); `.wp-table-wrap` is overflow-only (NOT a stacking context), so no overlay bleeds under the sticky head
- **`text-wrap: pretty` on `.wp-welcome-body` / `.wp-welcome-hint`**: typography train task 22 (Low, S); still absent in `internal/web/assets/login.css` at HEAD (2026-12-05) (docs-health v11 harvest: 2026-09-30_12-08_typography-font-design-train.md L256)
- **Dark-mode +50 weight trial**: typography train task 23 (Low, S) — run on a VF-capable machine, adopt only if visibly better (docs-health v11 harvest: 2026-09-30_12-08_typography-font-design-train.md L257)
- **Keypad `✱` (U+2731) glyph rendering sweep**: typography train task 24 (Low, S) — check the keypad star (`internal/web/views/phone.templ:100`) across platforms (docs-health v11 harvest: 2026-09-30_12-08_typography-font-design-train.md L258)
- **CSS-level test harness beyond token parity** (typography train task 27, Medium, M): gate "no px font-size" and "uppercase ⇒ letter-spacing" at the CSS level, not only the token files (docs-health v11 harvest: 2026-09-30_12-08_typography-font-design-train.md L266)
- **Cross-font rendering check of the `·` separator in `.wp-signed-in-did`** (`internal/web/views/layout.templ:175`): typography train task 33 (Low, S) (docs-health v11 harvest: 2026-09-30_12-08_typography-font-design-train.md L272)
- **Evaluate `font-variant-numeric: slashed-zero` for mono diagnostics**: typography train task 34 (Low, S); no adoption anywhere in the stylesheet assets at HEAD (docs-health v11 harvest: 2026-09-30_12-08_typography-font-design-train.md L273)
- **German panel golden renders (f.25)**: extend the shared-node panel golden test (`internal/web/views/panels_test.go` TestPanelsRenderTheSharedErrorAndIdentityNodes) to LangDE — component-level de pins exist, the panel render is en-only (docs-health v11 harvest: 2026-09-24_18-05_art-dupl-sweep2-comprehensive-self-review.md L120)

### 2026-11-12/13 file-size split train residue (harvested from the 22-50 report §f)

The five-file split train closed 2026-11-12; the sixth file
(`internal/matrix/receiver.go`, #248) was split 2026-11-13 (`sync.go`
wire-surface carve, byte-pure motion, package + arch suites green) and
`buildflow -s file-size-check` reads exit 0 — SCOPED-ONLY truth
(2026-11-14 correction): a FULL-tree scoped run with
`BUILDFLOW_NO_RESULT_CACHE=1` flags 44 Go files over the 350-line
default cap (config.go 1354, server.go 1060, i18n.go 730, … mostly the
depth-budget NAMED-pin packages), reproduced on the pre-train tree
b09f70c5 — the §D10 posture call (split-on-sight vs raise-cap vs
warn-only) is what decides whether the full `buildflow` findings_gate
can ever go green; the CLI gate (not the tool step, which exits 0 with
findings) is the thing that fails the run. SUPERSEDED 2026-11-21:
§D10 landed (`max_file_size: 1500` in `.buildflow.yml`); the owner
ratify is tracked at the §G6 row ("BuildFlow file-size-check
disposition" below), and the 2026-11-14 counts are historical (32
non-test Go files over 350 lines on 2026-12-05; config.go 1198). This
section holds the report's still-open §f rows.

- [x] **Raceprobe fix decision** (#249, High): ~~await-poll vs
      product-semantics ruling (owner question §g3 of the 22-50
      report)~~ → DECIDED + SHIPPED 2026-11-13 (pareto T14): await-poll,
      not semantics — the probe's exact-count `svc.Threads` reads raced
      the async projection fold; `awaitThreadFold` polls to convergence
      (5s deadline, the `awaitTranscriptCount` pattern), both reads
      route through it (`c46b9666`). Pre-fix reproduction at current
      HEAD: NONE (the ladder retirement shifted fold timing), post-fix
      gauntlet green; #249 CLOSED with the evidence comment. The
      semantics question stays closed with it — a refused message never
      folds; only the PROBE's read timing was wrong.
- [x] **Branching-flow baseline refresh** (Medium): ~~at the next
      governance sweep~~ → done 2026-11-13 (pareto T23, pulled forward):
      `buildflow -s branching-flow --save-baseline` re-run from this
      checkout with the result cache disabled — 220 findings
      re-recorded at current paths (COMPOSITION_mixin re-homed, the
      stale old-path DUPLICATE_TYPE entries gone), all under the
      severity cap (non-gating per the config).
- [x] **ci-flake-ledger row** (Low, conditional): → resolved 2026-11-13
      — the condition never fired (#249 closed with the await-poll fix
      before CI ever red; local-repetition class only, `c46b9666`
      carries the gauntlet). No ledger row; reopen only if a repetition
      red ever lands on CI.
- ~~**AGENTS.md one-liner** (Low): the error-registry regen fires on
  MOVE, not only on NEW codes (proved 2026-11-12 on the asr split);
  add it at the next legitimate AGENTS touch (cap has room).~~ →
  done 2026-11-13 — already in: AGENTS.md carries the full fact
  (MOVES/RENAMES regen + the `-update` command + the asr-split
  proof + the same-push reading for two live sessions); nothing
  left to add.
- ~~§D10 (split-on-sight vs raise-cap vs warn-only) stays with its
  existing 2026-11-08 pack above — no duplicate row. The corpus cadence
  drain beyond the one CI-greening archive stays with the T24
  release-tails train.~~ → decided 2026-11-21: §D10 landed
  (`max_file_size: 1500`, `.buildflow.yml`); the owner ratify lives in
  the §G6 row below. Corpus cadence drain → duplicate — the "18-08
  report drain train" row (T06 re-home 2026-11-24).

### 2026-11-02 cue-assessment residue (harvested 2026-11-13 — the report's own §f-5 ask)

- ~~**Stack drift audit**: read the stack repo's webphone module
  assertions and diff every rule against `internal/config` — the
  CUE-era verification task, still valid under the typed NixOS
  lane (rides the next stack module touch).~~ → done 2026-11-21 (pareto T17): see the R04 strike below — no drift, permanently pinned by `TestModuleGoldenSettingsAreKnownConfig`.
- ~~**Record the CUE ruling durably** (REJECTED; schema-export
  deferred with a named trigger) as an owner decision line, and
  park the cuelang.org/go cost measurement next to it.
  ~~- [ ] **Schema-export spike**: settings schema GENERATED from the
  config structs (the openapi.json doctrine applied to settings).~~ → done 2026-11-14 — verdict: reflection walk over internal/config into JSON Schema draft 2020-12 rendered by extending `webphone contracts` + the existing contracts-fresh gate (pointer-bools = `default: true` + `x-unset-means-on`; time.Duration → string; pinned enums); deliverable `docs/contracts/config.schema.json`, NOT an HTTP route (a route would publish internal shape incl. secret field names for no consumer). One home: docs/planning/2026-11-14_t12-settings-schema-spike.md.~~ → done 2026-11-21 (whole-list session, T22) — AGENTS.md § Owner decisions (2026-11-02, recorded durably 2026-11-21): CUE REJECTED, schema-export deferred with its named trigger, the cuelang cost-measurement parking instruction beside the line.

### OIDC lane residuals (routed 2026-11-13 from the archived 2026-10-25 15-16 report)

~~- [ ] **NixOS VM test for the OIDC lane** (`webphone-oauth2`-style:
systemd `LoadCredential` lands, mode 0400, the app actually
reads the credential at login) — the eval-time assertions +
`module-check-oauth2` cases are the current fence.~~ → done 2026-11-18 (plan T09): `webphone-oauth2` KVM VM test GREEN end-to-end. The honest shape found by iteration: (1) the credential copy lands at **0440** (systemd installs LoadCredential snapshots owner+group-read — pinned empirically; the row's 0400 guess was the encrypted-credential mental model); (2) discovery is boot-lazy but BEGIN-EAGER (`sso.Challenge` fetches the well-known doc per door push), so the VM runs a REAL stub IdP — a loopback https server on :443 with a self-signed cert the VM's system trust store adopts, the issuer name resolved via /etc/hosts, serving the discovery doc; begin then genuinely 302s to the DISCOVERED authorization endpoint with client_id + PKCE S256 + nonce over real TLS; (3) the positive discovery cache (15 min TTL, successes only) means a DYING IdP is invisible to the cached door (still composes the redirect — the failure would surface at the callback's token exchange) — pinned as its own arm, and a FRESH process with a dead IdP fails the ATTEMPT to `/login?sso_error=unavailable` while boot survives; (4) the fail-closed arm drops the source file: the unit CYCLES on Restart=always (~100ms failed windows — steady-state probes race the cycle), so the assert is the essence: NRestarts climbs, the journal names `Failed with result 'exit-code'`, healthz stays down; restore → healthy. CADDY-FREE by ruling (port 443 belongs to the stub; the caddy-keyed derivations stay covered by the module-output golden, explicit `redirectUrl` + explicit passkey rp in the fixture — which also forced the ONE-auth-attrset shape, the statix repeated-keys red the first push taught).
~~- [ ] **Second module-check golden with `oauth2.enable`** (exact
rendered JSON, mirroring the zero-config golden).~~ → done 2026-11-15 (plan T10): `nix/module-output-oauth2.nix` is the single source (same recipe as the zero-config golden), `nix/module-output-oauth2.golden` pins the full three-section rendering of one bootable SSO config — the settings JSON carries the callback (`https://phone.example.org/api/auth/oauth2/callback`) and passkey `rp_id`/`rp_origins` derived from `caddy.hostName`, so the F48 derivation assertion IS the fixture's own bytes; the `oauth2-enabled-output-golden` case diffs it (35 check cases green).
~~- [ ] **Typed passkey options** in the module (passkey-only configs
get derived rp the same way the OIDC lane derives them).~~ → done 2026-11-15 (plan T11): package/passkey.nix — `services.webphone.passkey.enable` derives `settings.auth.passkey.{rp_id,rp_origins}` from `caddy.hostName` (mkDefault; an operator pin wins), and the OIDC lane's assertion set mirrors over (shared users map, per-extension password files, rp resolution). nix/module-check-passkey.nix pins 3 cases (typed render incl. no-credential, fail-closed halves, raw lane + pin-beats-derivation); AGENTS options bullet + CHANGELOG line.

### Voicemail playback train residue (2026-11-10 — the fix is pushed; production legs open)

The two product defects are fixed and CI-green (`fc352e66`: honest toast +
Range forwarding; `shell.js` one-honest-toast split-brain repair). The LIVE
root cause of the original "play does nothing" report is still unconfirmed —
no credentials on the deployment. Discriminating evidence: the next failure
now names itself via the toast (silence = fixed; text = live trigger named).

- ~~**Stack redeploy** riding webphone `main` so the fixes reach
  `pbx.artmann.tech`; then click play and RECORD the verdict (the new
  toast text is the live trigger's name).~~ → done 2026-11-22 — `git merge-base --is-ancestor fc352e66 75913f1a` true (the voicemail fixes ride the deployed v2.15.0; verify-live 97/0/10/12 incl. the vm-audio arm). RESIDUAL: the human click-play verdict stays unrecorded → T24.7's owner capture window.
- [ ] **Host-side diagnostics** (needs deployment access):
      `journalctl -u telephony-operator | grep -E "send_file|audio not found"`
      + `systemctl status telephony-fs-state-acl` — the stack runbook's
      audio-404 class (`nix-international-telephony` `docs/ops-runbook.md`
      § Operator window and phone API).
- ~~**Stack coverage arms**: browser E2E voicemail playback (zero
  voicemail surface in `tests/browser-e2e.py` today);
  `verify-live.sh` authenticated audio fetch; `operator.nix` pin for
  206-through-the-proxy.~~ → verified landed 2026-11-21 (pareto T17 audit sweep): `voicemail_playback_arm` in the stack's tests/browser-e2e.py (asserts the honest-toast contract), verify-live.sh's authenticated `vm audio fetch` leg, and operator.nix's Range 206 + through-vhost seek arms are all in the stack tree at HEAD.
- ~~**Local freshness replay** before push (rebuild `tw.css` + `git diff`
  inside the battery)~~ → done 2026-11-11 — `scripts/build-tw-css.sh --check`: the same staged pipeline, then byte-compare against the committed artifacts, restore + exit 1 on drift (verified in-sync at HEAD; the sibling's docs-gates `--check` CI leg covers the docs half)

### Voicemail read-state and player train residue (harvested 2026-12-18)

Open items of two live reports: `docs/status/2026-12-09_02-15_voicemail-row-layout-fixed-and-measured-selector-bug-committed-push-stall-root-caused.md` (A) and `docs/status/2026-12-11_07-05_voicemail-playback-and-keypad-tones-status.md` (B). Landed the same day, so not re-rowed: the caller wrap selector, the E2E nudge and caller checks, the CHANGELOG lines, the repo rulebook's daemon-push correction, the README digit-tone line.

- [ ] **Release the voicemail fixes and check them on prod** (report B f1-f3, f20): last release is 2.15.0 (2026-11-21); `release.sh`, re-pin the stack, relock pbx-artmann (docs/release-runbook.md), re-run `scripts/webphone-smoke.py` on the release binary, then play a voicemail end to end on prod and press `1` on the keyboard in a voicemail menu (`RECV DTMF 1` in the FreeSWITCH journal).
- [ ] **Browser E2E: a digit keydown in a LIVE call sends a DTMF INFO** (report B f8): the keyboard tone door is unit-tested only; stub the SIP layer in a browser journey.
- [ ] **Make the play read receipt a targetless POST** (report B e2, f9): `vmMarkRead` in `shell.js` still fires a panel morph at play; answer 204 without a nudge, or swap the row only.
- [ ] **Auto-retry playback once after the error-triggered refresh** (report B e3, f10): the one-hour streaming token makes a stale tab's first press fail and the second work.
- [ ] **Specific "link expired, refreshing" toast** (report B f25): `vmPlaybackFailed` shows the generic failure when `audio.error.code === 4` follows a token refresh.
- [ ] **Upstream proposal: a stable recording URL contract in the phone API** (repo: nix-international-telephony, report B e1, f11): the per-response signed token is what `data-vm-src` works around.
- [ ] **Check the `Duration=` header parsing** (repo: nix-international-telephony, report B e7, f12): FreeSWITCH logged `RECV DTMF *:2000` where a parsed line would read 16000; it decides whether tones are 250 ms or 2 s.
- [ ] **DTMF debug beacon or log mirror behind the metrics flag** (report B e6, f13): the island `#log` holds `dtmf <digit>` and nothing reaches the server.
- [ ] **Audit the other E2E fakes for wire variance** (report B e4, f15): CDR history, contacts and hooks stand-ins in `scripts/workflow-e2e.py` against the real wire, the voicemail phantom `old` key class.
- [ ] **Write down that idiomorph has no CSP-legal config hook** (report B e5, f16): a note in the repo rulebook or docs/type-gate.md, or a tiny wrapper around `Idiomorph.morph`.
- [ ] **Scanner INVITEs: a rate limit or a quieter reject log** (repo: nix-international-telephony, report B e8, f17): one host sends a rejected INVITE every 12 s.
- [ ] **Quiet leg part 2 in `scripts/review/voice.sh`** (repo: pbx-artmann, report B f14): internal legs only.
- [ ] **Check whether an urgent message reads as unread forever** (report B f23): the 2026-12-10 row stayed urgent and the panel re-fetched on every play.
- [ ] **Decide whether `vmMarkRead`'s optimistic class drop can disagree with the server re-render for longer than one frame** (report B f24).
- [x] ~~**Extend the extension pin to `hx-trigger="sse:..."`** (report A f17): `internal/server/swap_extensions_test.go` must find `sse` enabled on an ancestor too, the silent-fallback class.~~ → done 2026-12-18 — `TestEveryPrefixedSwapStyleHasItsExtensionEnabled` now scans every view's `hx-trigger` tokens (htmx's own modifiers excluded) against both enable sites.
- [ ] **`scripts/webphone-smoke.py` voicemail lane** (report A f18): read toggle, mark all, the terse fetch answer.
- [ ] **Read-route capability probe, or a 404-specific copy for a stack older than 2026-09-24** (report A f19): declare, never discover.
- [ ] **"Download recording" action on the voicemail row** (report A f20): same-origin WAV; judge the row's crowding first.
- [ ] **Unread-first filter for large mailboxes** (report A f21): the stack lists newest first only.
- [ ] **Voicemail nudge content-hash guard** (report A f22): a re-render with no change still costs a swap.
- [ ] **Chip parity for the island's own voicemail list** (report A f24): it styles `unread`, it has no "New" chip.
- [ ] **Decide whether `ackVoicemailWrite` nudges on failure** (report A f25): a refused write still re-renders the row the user listens to.
- [ ] **`m:ss` review of the History tab's durations** (report A f26): the Voicemail lists changed, History still prints seconds.
- [ ] **Carve the voicemail write lanes out of `internal/server`** (report A f23, f34): the directory rides its 5530-line size pin (raised for the routing tab); a split buys nothing while the count stays.
- [ ] **Owner eye check of the two-line voicemail row** (report A f37, f38; report B f21): the wrapped caller is in the E2E `--shots`, the `call-keypad` surface wants a re-shoot, and `nix run .#ui-track -- --base-url <host> --track` has not seen prod.
- [ ] **Re-run the stack's `tests/browser-e2e.py`** (repo: nix-international-telephony, report A f14, report B f5): after the `data-vm-src` markup change and the `hx-ext` switch the voicemail arm's `currentSrc` observable holds by reading only.
- [ ] **Re-point the daemon's commit-message provider at a live LLM** (repo: SystemNix, report A f29): every commit in the fleet is a heuristic `chore:` since 2026-11-05.
- [ ] **Decide the daemon's push policy** (repo: SystemNix, report A f30): `auto_push` on, or the manual-push bar rewritten around "sessions push" (the repo rulebook states the daemon never pushes, since 2026-12-18).
- [ ] **Add the voicemail wire fixture to the fleet sweep's refresh list** (report A f33): `internal/pbx/testdata/phone_api_voicemail.json`, the phantom `old` key survived eleven weeks.
- [ ] **Check the dedup baseline's templ group at the quarterly audit** (report A f32): the registry row and the baseline disagreed on `contacts.templ` and `voicemail.templ`.

### Reports tab quality train (2026-11-10, owner triage of the live panel — plan: docs/planning/2026-11-10_10-15_SUPERB-reports-tab-quality-plan.html)

DONE 2026-11-10 (trains cabdeeb8 / abed8247 / 3d1c1ba2 / 12cee0b3): C1 is the one-line root fix
(73/73 CDR rows undated because FreeSWITCH writes `start_stamp` with seconds,
`%Y-%m-%d %T`, and `reports.startLayout` accepts none):

- [x] C1: `startLayout` "2006-01-02 15:04" → "2006-01-02 15:04:05" +
      real-format fixtures in `reports_test.go` (restores This-week, By-day,
      Hours — the 1%). Minute-only timestamps now pin as Undated
      (counted, never dropped).
- [x] C2: honest unknown rendering — all-undated ⇒ EmptyState instead of
      "This week — 0"; guard the By-day heading; move the undated caveat next
      to the temporal block; new i18n keys in BOTH maps.
- [x] C3: resolve top-contact names through the contacts store first, CRM
      fallback, at the shared `crmDirectory` seam (extended into
      `directoryFor` — the SSE push lane merges through the SAME home, so a
      morph can never rename a row a full render named differently);
      muted mono for non-dialable remotes ("pifo42h1" class).
- [x] C4: `Totals.NoAnswer` (unanswered outbound) as a seventh stat card when
      > 0; `.wp-reports-totals` checked — auto-fit takes any card count,
      no CSS change. Card renders NEUTRAL (deviation from the plan's
      "alert tone": the alert red is the inbound-miss tone by contract).
- [x] C5: pins + gates + live verification (reports/view suites, nix fmt,
      buildflow, CHANGELOG line, prod ui-capture of the reports surface).

### Prod screenshot-tracking train residue (2026-11-10 14:42 report, §f-24 — harvested by the cadence-sweep session)

- [ ] **T05 — the authenticated prod capture** (owner-gated: needs
      `WEBPHONE_CAPTURE_EXTENSION` / `WEBPHONE_CAPTURE_PASSWORD` env
      creds, asked twice). The command is staged:
      `nix run .#ui-track -- --base-url https://pbx.artmann.tech --track`.
      Unblocks in order: owner gallery walkthrough → ranked ugliness
      inventory (T05 act 2) → first fix with before/after proof (T06) →
      second run / first real prod compare chain (T07) → calibration
      values (T09/T10) → mobile pass (T08). Also rides that session:
      the real-display `--open` pass and the ring-guard positive path
      (row below).

- [x] **ui-capture `--open` flag**: launch the gallery/compare in a browser
      after a run — LANDED 2026-11-10 (harness v2; opens compare.html on
      a display, prints a headless note otherwise; not yet exercised live
      — first authenticated prod session should pass it once).

- [ ] **Night-run stability pair**: a quiet-window (overnight)
      ui-capture run pair on real prod data to set the diff noise floor
      (badge bar / threshold calibration values; the 0.5% default is
      optimistic — identical-seed local runs peaked at 2.5% on relative
      timestamps). Home: the tracking plan's T25; pair the runs ≥8h
      apart so relative times settle. SUPPORT PACK LANDED 2026-11-13
      (pareto T18/F61): `scripts/ui-night-pair.sh` schedules both runs
      as transient systemd user units (run 1 now, run 2 +8h) with the
      env credentials — the wall-clock half stays a scheduled item until
      the first pair actually runs. The pair's verdict is MECHANICAL
      since 2026-11-17 (tracking-plan ledger, T25 row): STABLE = same
      pass count × ±25% duration band × ring-clean × noise floor (bar =
      floor+1pp rounded UP, never down).

- [x] **Self-test pins for the dormant paths** (tracking plan T28's
      second half + §f-3 partial): the EMPTY-run discard guard
      (empty crashed dir removed, shots-bearing run kept) and the
      `--open` decision (`open_target`: produced artifact wins,
      out-dir fallback, headless refusal) are pinned in
      `--self-test` (35 checks, both envs) — LANDED 2026-11-10.
      The real-display `--open` pass stays with the first prod session.

- [ ] **Ring-guard positive path**: exercise the
      `#incoming-call:not([hidden])` re-shoot during a REAL inbound
      call in a tracked run (first prod session + a caller; the
      selector is verified against the served markup 2026-11-10 —
      phone.templ renders `hidden`, the island toggles the attribute).
      Home: the tracking plan's T13 live half. The night pair's verdict
      rule (2026-11-17, tracking-plan ledger) treats a fired ring-guard
      as pair-invalidating, so both prod asks can ride ONE window.

### BuildFlow tool-disposition residue (harvested 2026-11-08 from the 2026-10-11 findings-zeroing plan — one home now)

Six tool dispositions the 2026-10-11 plan owned but TODO_LIST never carried;
each verified still-open at harvest time (the plan doc keeps its detail):

- ~~go-auto-upgrade: add the `warnings_budget` marker + rationale comment to
  `.buildflow.yml` (lo/jsonv1 declined per doctrine; plan T6 µ20).~~ → done 2026-11-11 — VERIFIED HEALED, no marker owed: `buildflow -s go-auto-upgrade` runs clean at the current tip (the lo/jsonv1 warning premise the marker was drafted for no longer fires — upstream healed it), so a rationale comment would document a warning that does not exist
- ~~jscpd: attribute the 6 island-test clone rows in docs/dedup-registry.md
  (test-fixture class; plan T6 µ22).~~ → done 2026-11-11 — attributed: `buildflow -s jscpd` = 15 findings, ALL island-test bootstrap harnesses; standing-ruling row + sweep-log line landed in docs/dedup-registry.md (13:4x)
- ~~lychee: rerun `-v` and reconcile the 5-vs-0 delta; the standing
  authenticate-vs-exclude policy waits on sitting pack §F9.~~ → verification half done 2026-11-11 — rerun: 579 OK, 0 errors, 3 redirects (`nix run nixpkgs#lychee -- . --no-progress`, lychee.toml config). The reconcile found an UPSTREAM display gap: lychee 0.24.2 names redirect URLs in NO local mode (-v/-vv/--json/detailed carry only the count), so the 5-vs-0 delta cannot be decomposed locally — no URL guessing. The §F9 policy call stays owner-gated; the upstream gap question rides §g of the 14-02 report
- [x] ~~nix: add `meta.description` to the vulnix app (nix/apps.nix; plan T6 µ23).~~ → done — VERIFIED ALREADY-SHIPPED (meta.description present at both app sites in nix/apps.nix; landed with the sibling session's sweep)
- ~~**Hardening-parity pin** (harvested 2026-11-18 from the 2026-10-28 nix-review report's own §e, at the cadence drain): the backup oneshot's systemd directive list is comment-tied to the main unit's ("sandbox parity with the main unit") — no shared definition, no pin, and docs/dedup-registry.md carries no row for it. Decide: a shared `commonHardening` attrset (parity structural) vs extending the unit-hardening-pins fixture; then the dedup-registry ruling row.~~ → done 2026-11-21 (whole-list session, T17) — decided STRUCTURAL: `commonHardening` attrset in package/nixos-module.nix; both the service and the backup oneshot read the same ~20-directive spine (`//` merge), deltas stay at their units (service: INET/INET6 + restart policy; backup: AF_UNIX-only + ReadWritePaths). Chosen over the fixture extension (the fixture verifies two values; the attrset makes all-twenty parity un-driftable — a directive added lands on BOTH units). Verified: webphone-module check green + both module-output goldens byte-identical (behavior-preserving); dedup-registry sweep-log row landed.
- ~~File the drafted BuildFlow bandit-provider issue
  (docs/drafts/2026-10-11_buildflow-bandit-stdout-findings.md; owner banner
  still unchecked).~~ → done 2026-11-21 (pareto T26): FILED as
  LarsArtmann/BuildFlow#113 after the verify-before-filing gates —
  provider re-verified bare at BuildFlow `ceb25caa1` (python_tools.go:45,
  output_parser.go:111-120), fresh reproduction 339 furniture findings /
  one shared id at webphone HEAD, no existing issue (only the closed #64
  statix class, which does not cover bandit); body passed the
  check-draft voice gate (body-issue, ai-drafted, unsolicited) and the
  provenance banner ships UNCHECKED for owner review (the appkit-asks
  precedent). Final text: docs/drafts/2026-11-21_bandit-issue-final.md.
- [x] **DONE 2026-11-08 (P4-7): file-size-check configurable cap** — ALREADY
      SHIPPED upstream: buildflow #91 (closed COMPLETED 2026-11-06) fixed the
      inert `max_file_size` override at the root (the CLI clobbered the
      materialized value; now flag-Changed-gated) with a regression test;
      #66/#75 were the same defect family. No filing owed. The webphone-side
      posture call (raise the cap vs keep the 46 per-finding accepts) stays
      with sitting pack §D10 — untouched by this closure.
- [ ] **Pin the erraudit tool version** (09-29 row 29): decide whether the pin lives in the devShell or in BuildFlow's toolspec, so binary-freshness warnings stop reappearing every run (docs-health v11 harvest: 2026-09-29_02-26_erraudit-tree-investigation-and-vendorhash-repair.md L97)

### 2026-11-09 cross-repo session residue (harvested from the 00-49 report)

New open items from the legs session, not homed elsewhere yet.

- [x] **Re-record the art-dupl baseline for the Phase-6 fax-journal
      groups** (adjudicate-before-write, pinned v0.7.2 detector — the
      same repair shape as the 2026-11-08 threads-aggregate gate fix);
      run 42538856915 red on it after the A39–A40 landing. Then read
      run 42539029787's failing legs (the second red was unnamed at
      snapshot time). Their train may own both — the 03-38 report's
      §g-3 asks the owner.
      DONE 2026-11-09 (SUPERB closeout train): the baseline re-record
      rides that commit (131 → 137, all six groups adjudicated in
      docs/dedup-registry.md — the readmodels fax twins, the
      ProjectionHostOptions registration idiom, the sweep trivia);
      run 42539029787's unnamed second leg was TWO: dprint format rc=20
      (the honest report's wrap points, reworded) and strike-safety on
      a 6-cell FEATURES row (healed by 4788bc52). The owner's execute
      mandate gave the train to the SUPERB session.
- [x] **Finish the v2.12.0 release train (legs 6–9)** — the train died
      at 6/9 on release.sh's mis-quoted lychee `--exclude` (a
      double-backslash inside single quotes reaches lychee as a
      literal backslash and matches nothing); fix the quoting and
      verify by running exactly that script line, then the lychee link
      check → stack relock to v2.12.0 (plus its CHANGELOG lock-move
      record, browser E2E, telephony-VM check, flake check, push with
      exit codes captured — no pipe-swallowing) → aarch64 cross-build
      + ELF b700 guard → `gh release create v2.12.0`. Every push owes
      the `gh run watch` to green.
      DONE 2026-11-09 (closeout train, report 04-50): quoting fixed +
      fixture-verified; the relock surfaced the ENROLL CLI SPLIT-BRAIN
      (fixed at efb0ff1a, E2E-proven 200/503) and two stale stack VM
      tests (fax-feed + messaging, modernized to the journal world);
      tag re-pointed onto the green fix commit; aarch64 b700 PASS; gh
      release published 04:20Z as Latest.
- ~~**Delete the prod-dead readmodels faxes store** — the
  engine-backed `Faxes` in internal/readmodels/faxes.go lost its
  prod wiring at P7 (app.go wires only `cqrs.NewFaxes`); it
  survives as the fax service's test double
  (internal/fax/teststore_test.go, archiver_test.go). Move those
  tests to the cqrs backend, keep `FaxesProjection`/
  `FaxJobOfView`/`FaxGate` (faxesgate.go, the shared fold builder
  both DBs ride), then delete the store — dissolves 3 of the 6
  clone groups baselined 2026-11-09 (the registry's post-P7 fax
  twins row). **RIDER (2026-11-11 doctrine sweep): the same train
  deletes the prod-dead `readmodels.EnrollTokens`** (the
  composition root wires `CqrsService.EnrollSvc()`; the
  engine-backed store has zero non-test callers — same
  test-double pattern; readmodels/enroll.go + the engine field in
  readmodels.go).~~ → done 2026-11-11 — faxes.go DELETED (FaxView/faxInput moved into faxesgate.go; FaxesProjection/FaxJobOfView/FaxGate kept); enroll.go slimmed to EnrollGate + EnrollTokenView (the live cqrs seams); Engine lost the faxes/enroll fields + accessors + Plan entries. Tests moved: fax/teststore_test.go boots the journal backend (`cqrs.FaxesDomainDecl` + `NewFaxes`), userauth/session_switch/passkey_api tests boot `cqrs.NewEnrollSystem`+`NewEnrollTokens`; the dying readmodels coverage PORTED (ListAll newest-first + ref guards + the 11-row faxMoves mirror + idempotent-second-key, now cqrs tests); admin_reads fax pins moved to cqrs/faxes_test.go (transcripts pin stays). Registry regen'd (-14 codes); art-dupl scan: 0 clones reference readmodels/faxes.go (3 twin groups dissolved — registry row updated); full `go test -count=1 ./...` green.
- [x] ~~**Storage-ladder train A: delete the prod-dead readmodels
      transcripts store** (the SUPERB 80/20 plan's M02; the faxes+enroll
      recipe verbatim — prod has answered transcripts from the cqrs
      journal since A27; the engine-backed `Transcripts` had zero
      non-test callers)~~ → done 2026-11-11 — transcripts.go DELETED;
      the surviving surface moved to transcriptsgate.go (TranscriptGate,
      TranscriptSegmentView, both cap constants, ReassembleTranscripts —
      the gate+view home the doctrine keeps); Engine lost the
      calls field/accessor/Plan entry. The server test harness rides
      `cqrs.NewTranscripts(coreSys)` (NewCoreSystem already carried the
      decl; the gate's Append awaits its own projection fold, so the
      harness stays deterministic). The admin RecentAll pin + the
      window/caps table (2230-segment flood via direct projection
      folds), the owner-cap trim (5010→5000 through EnforceCaps), the
      metacharacter-literal search pin, and the 8×25 concurrent-append
      no-loss test all PORTED to cqrs/transcripts_test.go; the per-call
      floor stays decision-pinned (TestTranscriptPerCallFloorEvictsOldest).
      Registry regen'd (−8 `readmodels.transcript_*` codes); art-dupl:
      0 clones reference the deleted file.
- [x] ~~**Storage-ladder train B: delete the prod-dead readmodels
      notes + reviews stores** (the plan's M03; prod has answered both
      from the cqrs journal since Phase 4 — the engine-backed twins had
      zero non-test callers beyond the server harness)~~ → done
      2026-11-11 — callnotes.go/callreviews.go DELETED; the surviving
      surface moved to notesgate.go/reviewsgate.go (NotesGate/
      CallNoteView, ReviewsGate/CallReviewView, the 2000-cap constants
      and sentinels with their family classifications); Engine lost the
      notes/reviews fields/accessors/Plan entries. The server test
      harness rides `cqrs.NewNotes(coreSys)`/`cqrs.NewReviews(coreSys)`
      (NewCoreSystem grew the two decls per its one-journal charter).
      The two missing slot-shape pins ported (verdict-first slot
      creation, empty-body-clears-still-a-slot — cqrs
      TestNoteVerdictFirstAndClearedBody); the cap/merge/scoping/
      restart pins already lived at the cqrs decision. BOTH backends'
      write doors now carry the D7 awaitOwnWrite beat (the engine
      store's synchronous fold used to provide it; the History panel
      re-fetches right behind the SSE nudge — the aggregate header's
      old "no D7 await" premise retired with the twin). Registry regen'd
      (−7 note/review/disposition codes).
- [x] ~~**Storage-ladder train C: delete the prod-dead readmodels
      contacts + snippets + dialwindows stores** (the plan's M04; all
      three answered from the cqrs journal since the SUPERB swaps —
      the engine twins had zero non-test callers beyond the server
      harness and the fuzz/cap pins)~~ → done 2026-11-12 —
      contacts.go/snippets.go/dialwindows.go DELETED (plus the
      engine-store dial_bench and the now-userless notFound envelope +
      its test); the gate/view surface moved to contactsgate.go/
      snippetsgate.go/dialwindowsgate.go (gates, views, cap constants,
      sentinels); Engine lost the contacts/snippets/dials fields/
      accessors/Plan entries and the aggregate-reader assertion (its
      last consumer was the contacts metrics count). The server harness
      rides `cqrs.NewContacts`/`NewSnippets`/`NewDialWindows` over the
      core journal (NewCoreSystem grew the three decls); the fuzz spec,
      the API cap pin, and the store-failure lanes boot the journal
      through one newCoreSystem helper; the 500-contact API cap test
      seeds through the backend (dispatch+await, ~2s). The live-engine
      delete-miss envelope pins retired with the stores — the cqrs
      delete tests carry the contract. Registry regen'd (readmodels
      contact/snippet/dial codes out; the regen also caught the
      concurrent train's uncommitted codes). Engine = push devices +
      agent audit ONLY (M05 empties it).
- [x] ~~**Storage-ladder closeout (the plan's M05): delete the last
      two prod-dead readmodels stores (push devices + agent audit)**
      (both answered from the cqrs journal since the SUPERB Phase 3
      swaps; zero prod callers)~~ → done 2026-11-12 —
      push.go/agentaudit.go + their tests + export.go + readmodels.go
      (the Engine itself) DELETED; the gate/view surface moved to
      pushgate.go/agentauditgate.go (gates, views, cap constants) and
      doc.go now carries the doctrine-complete package header. A new
      arch test (`TestReadmodelsStaysGatesAndViewsOnly`) pins the
      purity: no sqliteengine import, no `func Open(` — the
      second storage brain can never grow back. The five consumer test
      sites (hooks ring + idempotency contract, auth-audit, push-api,
      summary-push) boot the journal backends through the core system;
      both write doors carry the D7 `awaitOwnWrite` (the engine folded
      synchronously; the ring prune flaked 1/5 without the await).
      LOAD-BEARING SIDE-FIND: readmodels.go silently carried the
      sqlite engine-driver registration for every boot —
      internal/cqrs is now the ONE home (blank import in
      threadsregister.go; without it every `system.New`, prod
      included, dies unknown-driver). NewCoreSystem grew the two decls;
      registry regen'd (10 `readmodels.push_*`/`agent_audit_*` codes
      out); art-dupl 0 new (baseline holds 117); full suite + race
      green.
- **Storage-ladder §5 DROP migration: owner date + precondition proof**
  (F35, the deepening plan's T11). The frozen families
  (threads/messages/attachments/fax_jobs/contacts/snippets/call_transcripts)
  are reader-less in production (the legacy readers are test-only
  since v2.12.0; the dead `*store.Messages` injector registration
  deleted 2026-11-12); the retention sweep empties them at
  `retention_days`. The precondition is provable per deployment with
  ONE sqlite3 query against `webphone.db`:
  `SELECT 'threads',COUNT(*) FROM threads UNION ALL SELECT
      'messages',COUNT(*) FROM messages UNION ALL SELECT 'attachments',
      COUNT(*) FROM attachments UNION ALL SELECT 'fax_jobs',COUNT(*) FROM
      fax_jobs UNION ALL SELECT 'contacts',COUNT(*) FROM contacts UNION
      ALL SELECT 'snippets',COUNT(*) FROM snippets UNION ALL SELECT
      'call_transcripts',COUNT(*) FROM call_transcripts;` — all zeros ⇒
  §5 is safe. **Owner proposal: schedule the DROP migration for the
  first 2.15.x maintenance window after 2027-01-01** (gives every
  deployment ≥30 days of default-retention sweep time past the
  2026-11/12 releases). app_flags is NOT inert — the matrix/signal
  sync cursors live there (doc corrected 2026-11-12); their move to
  system.db (or their stated home) is §5's own precondition, listed
  in the retirement doc now.
- [x] **fleet-libs `go-cqrs-lite.md` re-score (B159) + ROADMAP ES
      annotation (B160)** — the A46 leftovers: SUPERB made webphone the
      library's deepest consumer (threads/faxes aggregates, system
      composition, snapshots, DedupStore); the 83/100 score predates
      the whole train. ROADMAP gains the event-sourcing doctrine
      paragraph (ONE journal world; sessions stay SQL per D2).
      DONE 2026-11-09 (closeout train): re-scored 96/100 on a 14-row
      frame (11 direct modules; EnforceCap NO-GO superseded by
      WithCapPerGroup; audit-verify 8/8), the ROADMAP carries the
      doctrine paragraph, index.html + AGENTS updated (mean 80).
- ~~**cqrs-lint advisory triage over internal/cqrs** — 185
  warnings (C044 ×50, C006 ×20, D014 ×17, C023 ×14, C009 ×16 …;
  C007 time-in-decider is only ×3 — the closeout report's "180
  C007" miscount corrected), ALL severity-warning and non-gating
  under the SDK cap. Adjudicate the real ones (A032 branded-id
  suggestions collide with the JSON-wire raw-string ruling), file
  the noise classes upstream, or baseline with rationale once the
  error_rules-bearing BuildFlow release lands.~~ → done 2026-11-11 — the premise DECAYED: the pinned detector v4.21.0 over ./internal/cqrs reports SIX findings (F032 ERROR, F031 WARNING, F019/F009/F021×2 INFO), not 185 — the older count came from a different linter vintage/scope. Adjudicated ALL six: FIXED the two real ones (F031 `SearchThreads`' messages scan rode the engine's silent 100-row ceiling — a thread search over >100 messages MISSED hits; now `WithLimit(0)`, the package's lifted-ceiling contract, the legacy LIKE walk is the whole corpus; F019 all 13 hand-built cqrs query decls lacked the `Volume(humanScaleVolume)` hint the readmodels side carries — one const + 13 options); ADJUDICATED NOISE with rationale the remaining four (F032 catalog-not-wired — the wiring lives in internal/domain/catalog.go, invisible to a package-scoped scan; F031 `fetchSegments` variadic forwarder — all FOUR callers pass explicit WithLimit, the detector cannot see through the helper; F021×2 fold-count heuristics on the deliberate threads/messages projection models; F009 the visibility await's `time.After` is best-effort read-your-write, journal-durable by construction — not the durable-deadline class the scheduling module owns). Package green after the fixes; the noise classes are recorded HERE, not filed upstream — the F031-through-variadic and F032-scope classes are detector-limitation reports to go-cqrs-lite ONLY if they recur in practice (verify-before-filing bar: one live false-positive sighting each, no noise-issue spray). RE-RUN 2026-11-12 post-ladder-closeout (pinned cqrs-lint v4.20.1 over ./internal/cqrs): 5 findings, ALL recorded adjudications (F032 catalog-scope, F031 the fetchSegments variadic forwarder, F009 the visibility await's time.After, F021×2 fold-count heuristics) — the M05 push/agent-audit backends added ZERO new classes and one F019 healed; delta negative, no action
- ~~**CI-verdict instrument fixes (the 2026-11-09 misread-green
  class)**~~ → done 2026-11-11 — (a) `scripts/ci-verdict.sh <sha>` names the workflow and answers ONLY the CI run's conclusion (5-case self-test; exit 0/1/2 = green/no-run/red); (b) the watch lane's `run-name` now says "NOT a CI verdict"; (c) the workflowName-verified rule sits beside the check-CI rule in AGENTS. Live proof the day it landed: the tool exposed a real CI red (vendorHash mismatch) hiding under green watch rows
- ~~**Mechanical ride-along probes for code trains**~~ → done 2026-11-11 — `scripts/pre-push-gates.sh` runs the six push-critical gates in ONE command (registry freshness, art-dupl pinned check, changelog-guard, templ-generate --check, build-tw-css --check, docs-gates --check); `--only=`/`--skip=` per gate
- ~~**Smoke scenario for `-enroll-passkey`**~~ → done 2026-11-11 — `enroll_scenario` in webphone-smoke.py: CLI one-shot + server under ONE config file (the shared-journal contract), fresh token verifies 200, replay answers 503, /enroll page renders; full suite 8/8 scenarios green (the split-brain class is now webphone-caught)
- ~~**Doctrine-doc sweep after the enroll CLI journal swap**~~ → done 2026-11-11 — AGENTS' ONE-journal-world bullet and README § Passkey were already current; the one stale artifact (userauth's `readmodels.enroll_*` code reference) fixed to `cqrs.enroll_*`; `readmodels.EnrollTokens` confirmed PROD-DEAD (composition root wires `CqrsService.EnrollSvc()`; zero non-test callers) — its deletion JOINS the readmodels faxes-store row below
- ~~**Clone the transport-isolation fix into pbx, asr, matrix,
  paperless**~~ → done 2026-11-11 — the crm Clone pattern extracted into the ONE home `internal/httpclient.Isolated` (stdlib-only leaf + micro-test) and migrated: pbx ×2 (incl. the HTTPClient fallback), asr ×2, matrix, push ×2 (unnamed in this row but the same bare-literal class), crm's plain branch; paperless rides the go-paperless SDK (no local client — the row's title overcounted). Production-neutral
- ~~**Hub runner durable fix** — ExecStartPre provisioning (or a
  static uid / group-write) for the build-state roots, so the next
  DynamicUser renumber cannot red every hub build~~ → durable half
  LANDED 2026-11-13 (SystemNix forgejo.nix: `UMask=002` + setgid
  `2770` cache roots + a root ExecStartPre repair leg) and the
  strike condition is MET 2026-11-21: real switches + green CI runs
  with the leg live (the hub's 2026-11-14 "three green runs"
  report; live runner activity today). The hub's own TODO row owns
  the mechanical strike (its session was mid-docs-train); nothing
  webphone-side remains.
- ~~**Hub ALERT_WEBHOOK_URL decision** — the failure log says
  channel decision pending (ntfy / email / Forgejo webhook); pick
  the channel and set the secret so hub failures alert.~~ → the
  decision was made long ago (ntfy, owner 2026-10-12, per the hub's
  own TODO) and the wiring is DONE + proven in both workflows; the
  only remaining act is the owner setting the forge repo secret,
  whose exact steps live in the hub's
  docs/runbooks/arm-failure-alerting.md (2026-11-19). Owner-side;
  nothing agent-convertible remains.
- ~~**Verify catalog.home.lan serves run #240's publish** (the
  hourly sync half) and the site freshness WARN cleared.~~ → done 2026-11-11 (the observable half) — the site serves a coherent publish: root 200 with generation stamp 2026-11-10T22:59:53 (run #240's window), and `/docs/domains/telephony/1.0.0` server-renders webphone's CURRENT event vocabulary (Fax Advanced / Message Received / Thread Flag Changed, 34 webphone mentions) — the freshness proof that does not need hub access. The hub-side WARN log line itself stays deployment-access territory (forgejo.home.lan host); if a newer publish lands and the WARN recurs, that read belongs to the hub session
- ~~**Ringhook operator docs + typed mirror**: the stack's deploy
  docs gain the enable recipe (config keys, secret slot, expected
  dialplan arms); consider a typed ringhook front in webphone's own
  NixOS module for non-stack hosts; a ringhook health leg joining
  telephony-health; the operator command sheet recipe.~~ → done 2026-11-21 (pareto T18): the enable recipe was ALREADY the ops-runbook's "Ringhook surfaces" section (config keys, secret slot derivation, dialplan arms, verify commands, off posture); the health leg LANDED in the stack (`telephony-health` curls the shim's `/ringhook/health` per tick when enabled — two new needles in `telephony-eval`'s `ringhookCheck`, fixture enables monitoring, check built green; stack commit fe6eb88). The typed webphone-side mirror is DECLINED with reasoning: the shim exists BECAUSE the dialplan is store-rendered and cannot hold a secret — its arms and the secret-forwarding are intrinsically stack-side (FreeSWITCH-owned); webphone's own module already exposes the receiver's complete surface (the shared `gateway.webhook_secret*` the shim signs with + the `/hooks/ring` lane), so a webphone-module `ringhook.*` front would re-own a dialplan webphone does not manage.
- ~~**Confirm crm's own gates on the vendorHash repair** (`37a1957`):
  the hub build proves the build; crm's treefmt/buildflow verdicts
  were not read this session.~~ → done 2026-11-11 — crm's full test suite green (`nix develop -c env -u GOEXPERIMENT go test -count=1 ./...` EXIT=0, all internal packages ok at e383ba9); treefmt step is not_applicable there (no treefmt.toml — the tool answers REJECTION honestly, not a red); the vendorHash repair never touched crm's tree (webphone-side pin only)
- [ ] **Fleet sentinel-pattern sweep** (09-29 row 34; repo: fleet): apply the `errors.New` sentinel fix to sibling repos that still build sentinels with `fmt.Errorf` (docs-health v11 harvest: 2026-09-29_02-26_erraudit-tree-investigation-and-vendorhash-repair.md L102)
- [ ] **cqrs-htmx `setup` Bundle: readiness timeout default** (09-19 item 33; repo: cqrs-htmx): mirror the `LivePath` precedent so setup consumers inherit per-check `Timeout` without wiring it per check (docs-health v11 harvest: 2026-09-19_22-29_self-health-superb-execution-status.md L149)
- [ ] **go-health: aarch64 CI sanity** (09-19 item 36; repo: go-health): its CI runs only on ubuntu-latest and its flake check omits aarch64 — same lesson as webphone's (docs-health v11 harvest: 2026-09-19_22-29_self-health-superb-execution-status.md L152)
- [ ] **go-health: release-automation workflow** (09-19 item 37; repo: go-health): auto `gh release` per tag — none of its three workflows publishes release objects today (docs-health v11 harvest: 2026-09-19_22-29_self-health-superb-execution-status.md L153)
- [ ] **go-health: fuzz `runNamedChecks` / `runBoundedCheck`** (09-19 item 40; repo: go-health): new concurrency surface in checks.go; existing fuzz targets do not know it (docs-health v11 harvest: 2026-09-19_22-29_self-health-superb-execution-status.md L156)

### 2026-11-08 SUPERB Phase-5 mid-flight residue (harvested from the 22:46 report)

All three rows CLOSED by the 2026-11-09 execution session (A38-A47
complete; the plan doc's Phase-5/6/7 as-built errata carry the
evidence):

- [x] **A38 phase-gate: stack browser E2E** — ran green against the
      v2.10.0 pin in the stack leg (319 s, under the 445 s budget);
      telephony-webphone VM check green in the same train.
- [x] **A43 dedup unification: hooksIdem/CallsIdem → sys.Dedup()** —
      done: the dedup window resolves from the system (ONE CAS home in
      system.db), the readmodels engine left the composition root, the
      backup set, and the drill; readmodels.db is an inert orphan.
- [x] **The metrics-count decision** — executed as the SUM posture
      during the import window (`legacy + gate`, marker-gated by
      `threads_journal_imported`; the importer flips the legacy
      contribution to zero — no double count, no undercount), then the
      journal is the one count.

### 2026-11-07 Frontend UX fix-train (one home: the SUPERB plan)

The 2026-11-07 design review
(docs/review/2026-11-07_01-51_frontend-design-ux-review.html) produced 20
carded findings + a 47-item agent matrix + 8 flow GAPs. The task inventory
lives in the plan, NOT here:
docs/planning/2026-11-07_04-09_SUPERB-frontend-ux-fix-train.md (Pareto
tiers, 24 comprehensive tasks, 119 micro-tasks, execution graph, gate
contracts). Harvest rows here only as trains close them. Owner calls open:
F1 ink direction, F19 signed-out shape.

Residue harvested 2026-11-07 (the execution train's open items):

- [x] M20 (report §f item 37) DONE 2026-11-07 (commit 5c368085): voicemail
      reload failure got its own copy (`vmLoadFailed` — 401 keeps the auth
      line), and the history/contacts loads announce a warn toast on both
      the `!res.ok` and thrown-fetch arms (`historyLoadFailed`/
      `contactsLoadFailed`, en+de). Pinned by
      panels-load-failures.test.mjs (6 specs, suite 318/318, tsc green).
- [x] Gate evidence closed 2026-11-07: train-start buildflow 74/74 (run
      20261107-032044), train-end 74/74 (run 20261107-084827), `nix flake
  check` all-checks-passed; run ids filed in the status report.

Residue harvested 2026-11-08 (the §f rows audit-all flagged; each verified
against the tree at harvest time):

- ~~Drafts-poll skip-if-dirty guard (F11)~~ → done 2026-11-11 — the dirty flag (WeakSet keyed by the textarea node) gates the poll alongside the existing `[open]` guard; folded-shut-but-typed edits no longer lose text; 3-case spec in drafts-guard.test.mjs
- ~~Localize island-built aria-labels (F9)~~ → done 2026-11-11 — the last hardcode (typeahead's listbox) rides `t("typeaheadLabel")` (both i18n maps carried the key; main.js already re-labels on switch); the other seven were localized by later trains; shell.js copy stays English by the D3 ruling
- ~~Chip-X 24px hit area (F14)~~ → verified LANDED at HEAD before this sweep — the glyph stays 18px and the invisible `::after` (`inset: -3px`) extends the hit to 24px with the F14 comment at the site (app.css)
- ~~History empty state rewording (F15)~~ → verified LANDED 2026-11-07 (T16) — the review card itself carries the FIXED banner; `history.needsAPI.pre/post` carries the three-beat shape (en+de)
- ~~Radius/spacing token adoption (F17)~~ → done 2026-11-11 — the stragglers swept: voicemail waveform, mono input, admin-ext chip → `--radius-sm` byte-identical; island `#lang`/small buttons/audio-out selects (8px literals between the tokens) normalized onto `--radius`; tw.css/login.css rebuilt; the 2px fax-step bar stays (a 4px-tall shape no token describes)
- ~~[ ] **Add-to-CRM view pin test** (routed 2026-11-21 from the archived
  2026-11-08_12-55 report §b-2/§f-11): the `crm.create_url` affordance
  landed 2026-11-08 (config + views + server plumbing `809c24ad`) but
  the plan's done-when pin never shipped — a dedicated view test with
  the three arms (CRM-miss renders the affordance / matched number
  does not / absent config renders nothing, byte-identical). The
  existing suites cover keys and plumbing, not the conditional.~~ →
  struck STALE same hour (2026-11-21): the 12-55 report predates the
  17-19 session by five hours — `TestCRMCreateLinkArms`
  (internal/web/views/crm_test.go:69) pins all three arms and landed
  via `69e0acfb` that evening. The 2026-11-21 drain session routed
  before reading the same day's later report; the archived 12-55
  arrows resolve HERE and the verdict is done-at `69e0acfb`.
- ~~Phase-4 release preflight (harvested 2026-11-08 from the 17-22
  SUPERB report §f-2 residue): the KVM/local-only flake legs —
  `nix build .#checks.x86_64-linux.webphone-module`, the
  `webphone-backup` + `webphone-backup-drill` VM tests — before the
  SUPERB release train; CI cannot exercise them.~~ → done 2026-11-11 — all three named legs green on KVM at the 6d2306ed tree: `webphone-module` (eval check, ad03g91w), `webphone-backup-drill` (8d1f8sw), `webphone-backup` (the full VM run, 24bnbx00). Side finding from the same sweep: the FULL buildflow run's go step flaked on `TestAutoReviewDispatchRoundTrip` (`sql: statement is closed` — the detached review goroutine racing the fixture engine's cleanup under sandbox timing; the test passes plain AND `-race` locally including the whole server package at 137s) — a shutdown-race flake class, not a regression; the CI `-race` legs that reached test execution passed

### 2026-11-07 Datastar deep-dive residue (one home: the report)

The full client-side adoption question is CLOSED (NO-GO, posture 78/100,
docs/research/2026-11-07_datastar-deep-dive.html — supersedes the 2026-11-04
go-datastar adjacent ruling's trigger paragraph). One actionable item fell out:

- ~~Retire `/health` `'unsafe-eval'`: go-health-dashboard upstream adopts the
  embedded Datastar v1.0.3 nonce + Trusted Types lane (emit `data-nonce` on its
  page, grant `'nonce-…'` instead of `'unsafe-eval'` in its csp.go), then
  re-pin `TestAppDashboardMountsHealthSubtree` (app_test.go:135) to assert the
  nonce form. Evidence: report F4.~~ →
  adjudicated 2026-11-12 — the "nonce INSTEAD OF unsafe-eval" premise is unsatisfiable: the shipped csp.go (v0.13.1, commit 449aeb3) adds the nonce BESIDE `'unsafe-eval'` because the Datastar SDK compiles its data-* expressions with the Function constructor regardless of nonces (library comment + webphone dashboard.go + deep-dive F4 agree). The ACHIEVABLE half already landed and is pinned: per-request nonce'd inline scripts + the nonce'd CSP are asserted by TestAppDashboardMountsHealthSubtree (both tokens + rotation). The eval-free re-open trigger lives with Datastar upstream (expression compilation without eval) or a dashboard drop of Datastar — not this repo. ~~2026-11-13: dashboard v0.13.3 shipped the SDK-side half (the `data-nonce` root bridge, upstream issue #23 — the SDK reads the page nonce to evaluate "without the new Function path"); when the v0.13.3 bump rides, re-check whether csp.go can finally drop `'unsafe-eval'` on a nonce'd host.~~ → done 2026-11-13 — the v0.13.3 bump LANDED and the eval retirement SHIPPED WITH IT: the runtime can already avoid the Function path under the root nonce (upstream browser-verifies the exact no-eval policy in TestBrowser_StrictCSPNoEvalConnects), so webphone's `dashboardCSP` now strips the `'unsafe-eval'` token from RecommendedCSP (one line; the library stays the single source for every other directive); /health serves `script-src 'self' 'nonce-…'` with NO eval, pinned by the app tests (inverted assertions) + the smoke `dashboard nonce csp` check; full smoke 54 + all scenarios green; vendorHash re-pinned.
- ~~**Implement the dashboard lane in the library repo** (go-health-dashboard):
  the nonce emit + CSP grant above, then run ITS gates there — this repo cannot
  ship the change and must not fake it locally.~~ →
  done (by train) — the library shipped cspPolicy(nonce, hardened) + strict variant (go-health-dashboard 449aeb3, first released v0.13.1); local checkout verified 2026-11-12
- ~~**Release the dashboard version** (tag) once the lane lands — owner call per
  the report's §g1; only then can webphone bump and re-pin the CSP assertion.~~ →
  done — v0.13.1/2/3 tagged; webphone pins v0.13.2 and the CSP assertion already asserts the nonce form (app_test.go TestAppDashboardMountsHealthSubtree)

### 2026-11-06 GitHub-issue train residue (harvest from the 10:45 report)

The 2026-11-06 train closed 4 of 5 open GitHub issues (Reports tab #12, live-call
context + ring routing #10, two stale red-CI flags) and shipped `crm.ca_file`.
What remains, each with its ONE home:

1. ~~**Push the 14 local commits** and watch CI. Manual-push bar MET (first unpushed commit `216ed28e`, 2026-11-06 09:30; ~75 min at 10:45). Nothing else here is cheaper until remote `main` carries the train.~~ → done — `216ed28e` is on origin/main (T06 verified 2026-11-24).
2. ~~**Merge PR #234** (ginkgo 2.33.1→2.34.0, green on `a2ad2815`, vendored-module hash already re-pinned). Owner call; the tidy → re-pin → watch tail is done.~~ → done — `go.mod:49` pins ginkgo v2.34.0 (T06 verified 2026-11-24).
3. ~~**Stack `crm.caFile` pass-through** — `nix-international-telephony`'s typed CRM front renders only `crm.url` + the env-file token, so the option cannot reach the PBX host. Cross-repo; the standing home is the Cross-repo obligations section.~~ → done — the stack shipped it 2026-11-06 (stack CHANGELOG:1253; `modules/telephony/web.nix:134`; `tests/eval.nix:192`; T06 verified 2026-11-24).
4. ~~**Issue #9 acceptance criteria 1–2** — needs `/run/secrets/crm_api_token` (root/unit-scoped by design) and the PBX host: an inbound call must render the Kith name and `call_logged` must land on the journal. The webphone slice is complete; the residue is pbx-artmann-side.~~ → TWIN deduped (T06 2026-11-24): the ONE home is the "Kith CRM live e2e (#9 — OWNER-GATED, `blocked`)" row (the issue-#9 tails section below carries the owner steps + acceptance bar).
5. [x] **Anchor `.gitignore` against package shadows — DONE 2026-11-07 (P1-2)**:
       `/result`, `/result-*`, `/.devenv`, `/.direnv` are root-anchored, and
       `internal/arch/gitignore_test.go` now walks `go list ./...` and fails when any
       package directory resolves to an ignore rule. `--no-index` is load-bearing:
       without it the index silently excuses already-tracked packages, which made the
       planted-rule canary pass until the flag was added. The rules inside the
       buildflow-managed block (`build/`, `dist/`, `vendor/` …) cannot be edited —
       `buildflow --fix` re-generates them — so THIS test is their guard.
6. ~~**Decide the `crm` health leg's criticality** — a CRM outage reds `/healthz`
   readiness although the phone keeps working, while the library treats crm as
   non-critical. Nothing routes traffic on it today (unit `Type=simple`, Caddy
   fences the probes), so it stays an alarm channel until made explicit.~~ → moot (struck 2026-11-21) — the decision landed 2026-11-07 and lives in AGENTS' middleware bullet: criticality is PER SURFACE (`/healthz` fails when any configured check fails — the revoked-CRM-token alarm; the go-health probe grades the same leg non-critical), pinned by `internal/app/health_crm_test.go`. The row outlived its verdict by two weeks.
7. ~~**Findings-gate posture** — `buildflow` cannot exit 0 while 50 pre-existing tier-3 findings stand, which trains readers to ignore its exit code (the retired-baseline failure mode one layer up). Decide: elevate and fix, or a sanctioned, visible baseline.~~ → decided — the SANCTIONED-VISIBLE-BASELINE posture stands: `.buildflow.yml` pins `baseline: .buildflow-baseline.json` (re-established `ba6e189`, counts re-pinned 2026-11-22; the §D10 `max_file_size` ruling landed 2026-11-21); tiers 1+2 stay exit-0 enforced, tier 3 stays owner-only (ratify arm = the file-size residue row).
8. **Re-run the hub fan-out benchmark on a quiet host** — the 2026-11-06 attempt was
   inconclusive (load ~22 on 32 cores; spreads ~2×). Its trigger (cqrs-htmx v4.16.0 +
   go-sse v0.7.0) has been fired for two trains — go.mod now pins cqrs-htmx at
   v4.18.0–v4.21.0 across modules (go-sse still v0.7.0), so it is more overdue
   than first written.
9. [x] **Store test train — DONE 2026-11-07 (P1-1)**: `internal/store` reads
       **82.4%** (was 64.8%, and 75.3% on 2026-09-20). The gain came from the block
       nobody had pinned at all — the transitional reads of the retired SQL tables
       plus the `app_flags` helpers, all four readers and four translators at 0.0%
       (`internal/store/legacy_import_test.go`). The admin read seams were already
       pinned both ways by `store/admin_reads_test.go` and are now measured
       (77–86%; the rest is the infrastructure-error branch), and one assertion is
       mutation-proved. Delta recorded in
       `docs/reviews/2026-09-20_coverage-baseline.md` § 2026-11-07.
10. ~~**Wire the `docs-gates` battery into CI**~~ — done 2026-11-11 (the sibling's CI leg): `ci.yml` fast-checks runs `scripts/docs-gates.sh --check` (line ~115), the non-mutating mode; the ratchets hold
11. **Bulk verdict pass over the archive residue** — after the v8 sweep archived 68
    reports, the live status-report set is blocked by un-inventoried §a/§b table rows
    (~1 600 measured 2026-11-06; those reports use a Verdict COLUMN instead of the
    strike canon). PROGRESS 2026-11-07 (v9 sweep): the four executed September plans
    (error-excellence 95, 20-year-durability 217, pareto-v260 118, stack-adoption 123
    rows) were per-row verified, struck with evidence and ARCHIVED (gates held before
    each move; citation repoints incl. archived citers). Remaining: the live status
    reports (~1 600 rows). Plan: per-file `repair` strikes for §a/§b shipped tables
    (Verdict-column evidence transcribed + hash-resolved), routed strikes for §f rows,
    then `check-rows`/`bare-rows` BEFORE each `git mv`. The cadence ratchet holds the
    residency and may only move DOWN. **Dedupe (T06 2026-11-24):** the drain cluster's
    ONE home is the "18-08 report drain train" row below (T18/T26 own the live-corpus
    adjudication); this row keeps the §a/§b Verdict-column recipe.
12. ~~**`/context` contract snapshot test**~~ — done 2026-11-11: the producer's RENDERED bytes captured from the CRM's own machine API (crm@85c7f2e, throwaway dumper deleted, tree verified clean) pinned in `internal/crm/testdata/kith_context_snapshot.json`; one test parses those exact bytes into the mapped Context, a second keeps fixture↔snapshot honest both directions (every producer-emitted key must exist in the fixture with the same JSON type; the fixture may not invent keys)
13. [x] **History nudge for the notes save path — DONE 2026-11-07 (P2-3)**: a
        successful `call_notes` PUT publishes the payload-less `notes` SSE event
        (`NotifyCallNotesChanged` on the api Server seam, same shape as the contacts
        nudge, fired only on success), the History panel subscribes with
        `hx-trigger="sse:review, sse:notes"`, and the generated wire contract now
        declares BOTH `review` (F89 shipped it undeclared) and `notes`. Pinned by
        `TestCallNoteSaveNudgesHistory` (exactly one payload-less nudge to the
        owner's hub).
14. ~~**`scripts/templ-generate.sh` wrapper**~~ — done (landed 2026-11-07 by the sibling session; verified in-sync at templ v0.3.1100 today) — reads the pin from go.mod, warns on a disagreeing PATH templ, `--check` snapshots + regenerates + restores
    ~~15. **Attended-transfer UI vs the NO-GO ruling** — `FEATURES.md` claimed the row
    FULLY_FUNCTIONAL while `docs/research/2026-10-27_attended-transfer-spike.md` says
    the bridge is UNVERIFIED (the stack has no Replaces dialplan handling); the status
    is now PARTIALLY_FUNCTIONAL. Decide whether the dock's "Attended" button should be
    hidden until a FreeSWITCH lab proves `Replaces`~~ → ALREADY HONEST (verified 2026-11-14) — FEATURES carries the PARTIALLY_FUNCTIONAL row with the NO-GO spike link; the hide-the-button owner call lives in the owner-gated register (the GO sketch waits on a FreeSWITCH lab). — the island's honesty contract
    forbids a 200-OK that silently does nothing.
15. [x] **`reverseLines` → `slices.Reverse` — DONE 2026-11-07 (P2-5)**: the
        hand-rolled two-pointer helper in `internal/readmodels/transcripts.go` is
        gone; its only caller now uses `slices.Reverse`, which also retires the
        `//nolint:branching-flow` the helper's own arithmetic needed. Behavior is
        identical (newest-first per call) and the readmodels suite is green.

~~17. **Make freshness WARN on a §f-less newest report** — the gate PASSED on the
2026-11-06 10:45 report because it carried no §f at all ("nothing to check"),
so the ritual certified nothing (the vacuous-PASS class). A newest report
without §f should be a finding, not a green.~~ → SHIPPED — the wrapper's `status_f_gate` (the vacuous-pass kill): a newest status report without an §f section is itself the finding; verified in the 2026-11-14 sweep.
18. ~~**Enforce CHANGELOG coverage for code-path commits**~~ — done (landed by the sibling session): `scripts/changelog-guard.sh` (+ selftest) — product-code deltas without a CHANGELOG.md change exit 1, tooling/tests/docs exempt per the ratified bar
19. **Record the DF-brittleness + standalone-verb gotchas UPSTREAM** (docs-gates
repo, Artmann-Technologies): `audit_max` shifts with living-doc growth because
"generic" is a document-frequency threshold (observed 330 → 331 from one
CHANGELOG paragraph, then 354 → 360 in one session); **LOCAL CALIBRATION
2026-11-07 (P1-4 tail)**: `generic_df` was pinned 16 in `.docs-gates.json`
(22 → 27 since, per `git log -G generic_df -- .docs-gates.json`; AGENTS.md:59
carries the current value and the re-derive-per-sweep rule;
the rule for the pin: a token on more than ~0.5 % of the living corpus's lines is too
common to prove a harvest**, so it is re-derived from the line count each
sweep) instead of the upstream default 8, which alone dropped the residue
360 → 71 — the sweep of values (8→360, 12→181, 16→101, 20→76, 22→71, 30→40)
is the evidence, and a planted nonsense §f item is still flagged. Upstream should scale the default with corpus size
and expose it on the CLI (it is config-file-only today). Also: a standalone
verb ignores `.docs-gates.json`'s ratchets while `run` honors them.
20. [x] **Frontend-UX verification tail — DONE 2026-11-07 (P1-4)**: three pins
landed in `internal/web/views/settings_structure_test.go`. (a) the admin
line-count copy is pinned in BOTH languages (it must name the transcript,
keep its leading space, and stay one unbreakable German compound — so there
is no wrap point inside "Transkriptzeilen"); (b) the F20 three-audience
Settings structure is pinned as an ORDER (prefs < data < collapsed server
`<details>` between them) plus a per-section dl-count pin (the 10
hand-written shortcut rows, which no helper generates); (c)
`#wp-palette-open` is now a real disclosure —
`aria-controls="wp-palette"` + `aria-expanded`, kept in step by `shell.js`
at runtime, documented in docs/dom-contract.md § Notes.
21. **annotate.go/docs-gates tooling nits** (found by the docs-health v9 sweep
2026-11-07, upstream Artmann-Technologies repos): (a) escaped pipes inside a
code span (`\|`) defeat the table cell splitter, so a per-cell strike
silently crosses a cell boundary — hand-fixed one in the durability
archive; **LOCAL MITIGATION SHIPPED 2026-11-07 (P1-3)**:
`scripts/strike-safety.py rows` refuses the shape before a sweep writes and
is a wrapper gate (13-case self-test); still worth the upstream scanner
fix; (b) spec verdict values are not shape-validated — a literal "UNMAPPED"
verdict passes the banned-words check and would strike as garbage;
**LOCAL MITIGATION SHIPPED 2026-11-07 (P1-3)**:
`scripts/strike-safety.py verdict` enforces the canonical heads; upstream
should hard-error the same way;
(c) "live reports" has three disagreeing counters (INDEX regen count, raw
ls count, cadence gate count read 76/75/70 in one moment) — derive one
from the other or name the differences;
(d) ~~the documented `<!-- fresh:skip -->` exemption does NOT actually exempt
an item (tried directly above the item and above the §f heading; the gate
still reported 2 unharvested). What DID work was a distinctive token in the
item text (`go-health-dashboard`) — so the marker is either undocumented in
its real placement or broken; verify upstream and fix the doc or the code.~~
→ resolved — docs-gates (upstream repo, not a webphone commit) made its
SkipMarker const a prefix (docs-gates internal/docsfreshness/check.go), so both the bare
`<!-- fresh:skip -->` and the documented `<!-- fresh:skip: reason -->`
(docs-gates README, annotate section) exempt an item; its run_test.go in the
same package pins the suffixed form.

### 2026-11-05 hygiene train (assistant sweep — tests + docs + repo hygiene)

Executed: the destructive sweeper `internal/retention` (zero pins since plan T25)
got its test package — a deterministic `sweepOnce` seam plus race-green pins for the
expired-tenant sweep with REAL file unlinks, the corrupt-path containment, the
disabled default, and the immediate-first-sweep loop contract (both containment pins
mutation-proven: they FAIL when the rule is broken). One semantic discovery pinned in
place: a transcript's retention clock is its ARRIVAL time (`Seq = now` at Append), not
`StartedAt`. Repo hygiene: the tracked regenerable artifacts untracked
(`buildflow-fsprobe-2193036538`, `ui-shots-before/` — the same doctrine as the
/ui-shots/ budget decision). TODO_LIST surgery: executed sections deleted, the
E2E-mention sprawl collapsed to ONE home (Cross-repo obligations), contradictions
fixed at their rows.

Deferred engineering findings (each verified at HEAD 2026-11-05; none urgent):

~~1. **CSP has no violation reporting** (`report-uri`/`report-to` absent from the
server.go CSP const) — a live XSS-class event is unobservable. Needs an owner
decision on where reports land (a `/csp-report` endpoint + Caddy wiring) before
anything is wired.~~ → SHIPPED 2026-11-08 — `report-uri /csp-report` + `report-to csp-endpoint` + `Reporting-Endpoints` on every response; the session-free `POST /csp-report` intake journals one greppable `csp_report` line (bucket 30/min burst 10, 4 KiB cap, malformed best-effort 204), pinned by `TestCspReportFences` (AGENTS CSP bullet).
~~2. **`/metrics`, `/version`, `/openapi.json` are fenced only by the module's vhost** —
with `caddy.enable = false` they are open to anyone who can reach the port (the
server.go comment says "fenced per-location by the module's vhost"; nothing
enforces it). A module-level eval-time warning (or a bind-interface default)~~ → SHIPPED 2026-11-08 — the `metrics-fencing` eval-time WARNING case: a non-loopback `settings.addr` with `caddy.enable = false` names `/metrics`+`/version`+`/openapi.json`+probes and the two closes at eval (pinned by the module-check case; AGENTS metrics-fencing bullet).
closes the silent-exposure class.
~~3. **The NixOS module's secret-leak guard misses freeform secrets**: it asserts the
three typed secret files but not `gateway.webhook_secret` or a TURN secret inside
freeform `settings` (those still land in the world-readable store if an operator
writes them as literals).~~ → SHIPPED 2026-11-08 — `inlineSecretLeaks` eval walk refuses a secret-shaped key carrying an INLINE value (`*secret*`/`*token*`/`*password*`/…); sanctioned lanes are `*_file`/`*_files`/`_path`, `/run/…` values, `environmentFile`; pinned by `nix/module-check-secrets.nix` (AGENTS secrets bullet).
~~4. **The templ form-POST surface has no rate bucket**: `/messages/send`, `/fax/send`,
contacts import, snippets, flags are unlimited — only the `/api/*` lanes are
bucketed. Decide: bucket them or document the session gate as the bound.~~ → SHIPPED 2026-11-08 — the templ form-POST lanes are BUCKETED by cost class: `composeLimiter` 20/min burst 10 (send/fax/ai-draft/approve), `contactsTemplLimiter` contacts-grade, `stateTemplLimiter` hook-grade (flags/read/snippets/voicemail/draft mode); rejections carry `Retry-After` + the `.wp-error` element, pinned by `TestTemplFormPostBucketsFenceTheLanes` (AGENTS bucketing bullet).
5. ~~**`server.Deps` grows a field per read model** (seven read-model fields, each with
a nil-means-503 convention riding every test composition) — DESIGNED 2026-11-08:
docs/planning/2026-11-08_server-deps-accessor-collapse-design.md owns the shape,
the migration order, and the test-composition impact. EXECUTE only when the
eighth read model lands (the note's trigger).~~ →
closed 2026-11-14 — post-ladder audit pins the surface DELIBERATE: the trigger fired
twice over (Messages/Faxes re-typed journal-backed + PushDevices; 10 readmodels.*
gates now) and the collapse has no target — readmodels.Handle was to wrap the
readmodels.db engine the 2026-11-11 ladder retirement (A43) deleted. One home for
the ruling: docs/planning/2026-11-14_t19-deps-post-ladder-audit.md (residue: two
missing `var _` gate pins and the Contacts/Snippets nil-doc drift)

### Fleet-libs closeout residue (2026-11-04, the SUPERB closeout train)

The 2026-11-04 fleet-libs audit's 26-task closeout plan
(`docs/planning/2026-11-04_18-41_SUPERB-fleet-libs-closeout.md`) executed T01–T15 the same
day; the residue below is what remains OPEN, with its reopen triggers. The landed work
(blob durability, MaxBodySize mounts, go-health/dashboard wave, Conflict family, entitytag
swap, fax badge, 2 empty states) lives in CHANGELOG + the per-library reports — not here
(one home per fact).

1. ~~**go-sse v0.7.0 bump train — TRIGGER FIRED, TRAIN LANDED 2026-11-05**: loginpage
   v4.16.0 (with cqrs-htmx v4.16.0, usermgmt v4.19.0, go-health v0.10.0) accepts
   templ ≥ v0.3.1100; go.mod carries go-sse v0.7.0 + templ v0.3.1100 +
   templ-components v1.27.0, the views were regenerated, and the vendorHash tail was
   re-pinned (`T2Q64uGG…`) after the named-hash red. Full local suite green AND CI GREEN on the re-pin commit (run
   42075231935, 2026-11-05) — the train is fully landed.
   Residual, no consumer today: the ssetest `WithLastEventID(sse.EventID)` branding
   ride — schedule it only when a Last-Event-ID replay surface exists (the
   `/events` heartbeat row below is NO-GO until drop-class evidence).~~ → done 2026-11-05 — go.mod pins go-sse v0.7.0 (`go.mod:48`; templ has since rolled to v0.3.1118); CI run 42075231935 green on the re-pin commit.
   Remains conditional, not landed: the ssetest `WithLastEventID` typed-id ride (no consumer today).
2. **templ-components taste calls** — owner decisions, not adoption gaps: the ✓ delivered
   chip (or a Badge prefix/icon slot) and whether section subtitles should render as muted
   empty-states. Re-litigate only if the owner asks.
3. ~~**go-idempotency upstream ask (2026-11-07)**: the contract suite's NoopOnExistingKey red-ed CI (run 42407471289) when a -race scheduling stall outlasted the scaled shortTTL — the second Record legitimately re-claims the expired window and the wall-sleep assertion reads it as an extension. Webphone's band-aid is TimingScale 5 (stall budget 60 → 100 ms); the durable fix is upstream: an injectable clock instead of wall sleeps. **2026-11-08 (P4-7): the filing draft is committed** — docs/drafts/2026-11-08_go-idempotency_contract-clock-race.md (all five verify-before-filing gates run at go-idempotency HEAD 9a82577; check-draft 0 FAIL). Filing awaits the owner's review tick (the pack's D-slot is unanswered, so the unsolicited banner stands and posting is not the agent's call). Evidence: docs/ci-flake-ledger.md row 42407471289.~~ → done — FILED as go-idempotency#15 (the train-4 receipt: the v0.6.0 re-verification proved `WithClock` is a MemoryStoreOption and the contract package still wall-sleeps, so the ask posted with the corrected premise — see the struck dependency-train row below; reopen trigger: #15 ships a contract-suite clock seam).

### go-appkit module candidate (2026-11-12 re-review — docs/review/libs/go-appkit.md)

- [x] ~~**File the webphone walls UPSTREAM as appkit asks (fleet frame, owner ruling
      2026-11-12: the walls are extraction backlog, not waiting conditions — the owner
      owns both repos)**: (1) appkit/health per-SURFACE criticality grading (the same
      check leg 503s a strict readiness route but WARNs the dashboard — health_crm_test.go
      is the spec); (2) an aggregates-only metrics mode (no `route`/`method` labels — the
      /metrics leak-test privacy line); (3) httpx success-status override (202-class
      lanes) + per-route family→status tables.~~ **DONE 2026-11-12 — filed as
      LarsArtmann/go-appkit#59 (strict readiness), #60 (aggregates-only metrics), #61
      (httpx success-status; the ask NARROWED during source verification — error-side
      statuses were already expressible via errorfamily's `HTTPStatuser`, so the
      per-route-tables half was withdrawn as unnecessary). All three carry the
      provenance banner for owner review; drafts in docs/drafts/appkit-asks/.** Adoption
      order stands: simpler apps ride preset first (appkit's own battery-swap recipes);
      webphone migrates last. Evidence: docs/review/libs/go-appkit.md § the open-mind
      pass (issue links inline).
- [ ] **Adopt `appkit/flightrecorderhealth` (first go-appkit MODULE adoption; framework stays NO-GO)** —
      wire `frhealth.NewTrigger(rec, WithCooldown(30s), WithTriggerFunc(trace.trigger))` into
      `health.New` via go-health's `WithHealthRecorder` (options.go:127 in the pinned
      v0.10.0) — order-flip app.go so the recorder builds before the probe. Surface VERIFIED
      2026-11-15 (flightrecorderhealth@v0.1.7 adapter.go: the Trigger runs the batch itself,
      cooldown-gated, non-blocking `SnapshotIfAsync`, nil-rec = pass-through; standalone
      constructor, no injector-doctrine conflict; go-health v0.10.0 honors the recorder on
      the injector path only — webphone's path). NOT dedup: webphone has no health-batch→snapshot
      glue today (request-trigger arm + manual endpoint only), so this is NEW capability.
      Sharpened demand: the always-on wedge detector exists only when the dashboard is ON
      (probeRefreshIf = 1s loop, default-OFF) — dashboard-off, the lane fires only on an actual
      /healthz poll. Cooldown correction: it hardens the NEW lane only, not the un-cooled 5xx arm.
      Demand-gated: the first wedge incident the request-trigger misses (dashboard-on wedge, or
      any /healthz poll during an incident), or the next flight-recorder train. Evidence:
      docs/review/libs/go-appkit.md § module table (2026-11-12) +
      docs/planning/2026-11-14_t23-appkit-flightrecorderhealth.md (2026-11-15 verification).
      DEMAND CHECK 2026-11-21 (pareto T27): gate HOLDS, adoption stays deferred — (a) zero
      webphone health-batch wedge sightings in docs/status + docs/lessons since the gate armed
      2026-11-12 (the corpus's "wedge" stories are CI-runner and dev-machine go-get classes,
      not app incidents); (b) the request-trigger arm is STRONGER than the row assumed where
      monitoring is on: the stack's `telephony-health` curls webphone `/healthz` per tick
      (monitoring.nix), and a failing leg makes that poll itself a 5xx/slow traced request —
      the snapshot fires WITHOUT the module. The remaining gap is the narrow "background loop
      dies while every HTTP answer stays fast-200" class; reopen per the registry trigger.

### Fleet-libs reopen-trigger registry (2026-11-04, T25 — the ONE table)

Every NO-GO/declined/keep-as-is ruling carries a written trigger in its report
(`docs/review/libs/*.md` § Ruling — the one home). This table consolidates them so a
sweep answers "is any trigger fired?" in one read; re-litigate a ruling ONLY when its
trigger fires, never on a schedule.

| Fires when                                                                                                          | Library                | Then                                                                                                                                                                                          |
| ------------------------------------------------------------------------------------------------------------------- | ---------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| metaengine grows NESTED group addressing (a per-call floor inside a per-owner group)                                | go-cqrs-lite           | `trimCall` is gone (`WithCapPerGroup` made the per-owner caps declarative, metaengine v4.21.0); the per-CALL transcript floor (1500) is the last hand loop — adopt it for the declarative cap |
| usermgmt major bump, or a second identity consumer                                                                  | cqrs-htmx              | re-run the family audit (adminui re-check)                                                                                                                                                    |
| `internal/domain` gains a second Go consumer                                                                        | go-branded-id          | ratified modularization trigger — brands need their own module                                                                                                                                |
| A client-facing `Idempotency-Key` contract appears on a public API                                                  | go-idempotency         | re-run the adoption ruling (metaengine DedupStore vs the SDK)                                                                                                                                 |
| A self-managed versioned blob format or event signing requirement                                                   | go-codec               | `DeterministicCodec` is the entry point                                                                                                                                                       |
| A drop-folder/intake feature, or live-config-reload demand                                                          | go-filewatcher         | re-run the NO-GO ruling                                                                                                                                                                       |
| A `Type=notify` conversion, or a unix-socket machine surface                                                        | go-daemon, go-appkit   | re-run both rulings together                                                                                                                                                                  |
| An appkit tag beyond v0.12.0 ships a new battery/module (httpx B6/B8, preset legs, W4 worker/polite)                | go-appkit              | sweep the module table in docs/review/libs/go-appkit.md — the 2026-11-12 re-review proved the inventory drifts in days                                                                        |
| A wedge incident the request-triggered trace snapshots miss (loop failure with no traced request)                   | go-appkit              | adopt `flightrecorderhealth` (the module-level candidate row above)                                                                                                                           |
| A CLI subcommand outputs structured data                                                                            | go-output              | adopt the renderer                                                                                                                                                                            |
| A non-systemd target, credential-compliance rule, mutable secrets                                                   | go-credentials-store   | re-run the NO-GO ruling                                                                                                                                                                       |
| A new file-persisting feature (export, backup, rotation)                                                            | go-atomic-write        | ride `WriteWithPerm`/`WriteIfChanged`                                                                                                                                                         |
| A latency investigation the histogram aggregates cannot localize                                                    | httputil/server_timing | instrument 2–3 named spans behind the same env gate                                                                                                                                           |
| User-visible missed-update reports on flaky mobile links                                                            | go-sse                 | ssetest-pinned Last-Event-ID replay                                                                                                                                                           |
| A second retry-shaped loop (e.g. ASR uploads)                                                                       | go-retry               | `retry.Do` is the natural home                                                                                                                                                                |
| A dashboard deployment without the Caddy front                                                                      | go-health-dashboard    | re-decide the fence (see the 2026-11-04 fence memo)                                                                                                                                           |
| A read model crossing ~10k rows/owner, or a second engine                                                           | go-cqrs-lite           | keyset pagination / failover audit                                                                                                                                                            |
| A second readiness consumer or multi-instance deployment                                                            | go-health              | re-run the probe-topology ruling                                                                                                                                                              |
| A templ-components release with a new status/toast component; the subtitle/✓-chip taste rulings                     | templ-components       | owner-taste re-litigation, not adoption gaps                                                                                                                                                  |
| The dashboard library swaps its embedded SDK version                                                                | go-datastar            | re-verify the /health CSP scope                                                                                                                                                               |
| A product surface wants server-pushed reactive state (live Reports-shaped, not fragment morphs)                     | go-datastar            | re-run the client-side NO-GO (2026-11-07 deep-dive, posture 78/100)                                                                                                                           |
| The library ships a parse-with-rules hook or a new linter rule                                                      | go-branded-id          | migrate the invariant INTO the seam / adopt the rule                                                                                                                                          |
| A second binary in this repo, or an interactive operator CLI beyond the three ritual one-shots                      | cmdguard               | re-run as an adoption audit (docs/review/libs/cmdguard.md, 2026-11-11)                                                                                                                        |
| `usermgmt`/`auditlog` ships an on-disk AuditLog projection                                                          | cqrs-htmx              | wire it as the auth-audit read surface; the bounded-ring trigger fired 2026-11-22 and stays declined                                                                                          |
| The dashboard library tags its native OIDC login (`WithOIDC`, in its `[Unreleased]` on 2026-11-22)                  | go-health-dashboard    | evaluate it as the first in-process alternative to the Caddy fence (the 2026-11-04 proxy-blind decision)                                                                                      |
| go-cqrs-lite cuts the core/v5 train (its `[Unreleased]` carries the pre-tag finalization and the `--to-v5` codemod) | go-cqrs-lite           | repeat the family audit against the codemod output across all 11 direct pins                                                                                                                  |

Sweep log (dated lines, newest last):

- 2026-11-21 (whole-list session, T25's m25.2): ZERO triggers fired. Machine-checked arms: go-appkit remote tags top out at `v0.12.0` (the beyond-v0.12.0-new-battery trigger not fired); templ-components `v1.27.2` sits 2 patches above the v1.27.0 pin but that trigger is component-shaped (new status/toast component), not version-shaped — the delta rides the small-SDK bump train's `bump-preflight.sh` diff read. Event-shaped arms: no second Go consumer of `internal/domain`, no public `Idempotency-Key` contract, no self-managed blob format/event signing, no drop-folder or live-reload demand, no `Type=notify`/unix-socket surface, no structured CLI output, no non-systemd target, no new file-persisting feature (export-legacy rode `WriteIfChanged` already), no latency investigation, no missed-update reports, no second retry loop, no dashboard-without-Caddy deployment, no ~10k-rows read model, no second readiness consumer, no reactive-state surface, no dashboard SDK swap (v0.13.3 pinned 11-13). The wedge-incident arm = the flightrecorderhealth demand check (DONE 2026-11-21, gate HOLDS — see the row above). Journey arms: dial-gate + voicemail browser journeys DONE 2026-11-20; the admin surface has no open journey row (module-output goldens + the ui-capture `admin` surface are the standing covers). Wire-fixture runtime half's trigger (first real server/app version-skew incident) not fired.
- 2026-11-24 (fleet-libs re-audit of 2026-11-22): ZERO triggers fired in substance — appkit v0.13.0 is seams, not a battery; every behind-pin adjudicated in `docs/review/libs/*.md` and the 2026-11-24_01-24 pareto plan §6. Scope of that ZERO: it excludes the two tag-shaped reopen-trigger rows above, which were ARMED on unreleased text, not fired — the dashboard library's native OIDC login (`WithOIDC`) and the CQRS library's core/v5 train both fire only on TAG/RELEASE. Re-check 2026-12-06: go-cqrs-lite still has no `core/v5*` tag (ARMED, not fired); the dashboard library cut tag `v0.14.0` on 2026-12-05 with `WithOIDC` under its `## [0.14.0]` heading, so that arm has since FIRED and the evaluation is due.
- 2026-11-24 (T09 fleet-tags heading fix + re-sweep): ZERO triggers fired — and this sweep is the first complete one: the 2026-11-22 sweep silently skipped 20 of the 24 fleet checkouts (heading-without-v blind spot); after the fix it covered all 24 checkouts and 53 CHANGELOGs (appkit x13, cmdguard x3, cqrs-htmx x11 sub-CHANGELOGs now checked via exact refspecs), every newest version heading matches its remote tag, and the one UNTAGGED finding (go-cqrs-lite root v4.14.1) is a release-train heading artifact (its tag exists as cmd/cqrs-lint/v4.14.1) — no missing tags fleet-wide.

### Fax enablement (owner + carrier action, 2026-10-30)

The app now DECLARES the fax lanes instead of offering a form that can
only fail (`fax.send` / `fax.receive`; the stack derives them: receive
follows the fax feed, send is off). Turning fax ON is not a flag flip —
it is two carrier facts, one per direction:

1. **Inbound**: buy/port a fax-capable DID and set
   `services.telephony.gateways.<gw>.faxDid` on the stack (the module
   asserts it differs from the voice DID), plus
   `services.telephony.fax.feed.enable` + `feed.secretFile` so rxfax
   TIFFs reach `/hooks/fax`. Then `fax.receive` turns on by derivation.
2. **Outbound**: nothing in the stack transmits faxes (the messaging
   bridge answers `/gateway/fax` with an honest 503). Needs either a
   Telnyx Programmable Fax application + fax-enabled number (a number
   binds to ONE connection, so that DID cannot also carry the voice
   trunk) or a bridge that implements `/fax`; then set
   `services.webphone.settings.fax.send = true` in the host.

Verifying the UI after either step: `python3 scripts/webphone-smoke.py
--bin <binary>` prints the `faxcap scenario` verdicts.

**DECISION (2026-10-30, owner): fax stays as-is — declared off.** No DID
purchase, no outbound path, no deletion. Record + consequences:
`docs/planning/2026-10-30_04-15_fax-decision.md`. This section remains
the re-open recipe; nothing here is scheduled.

### Paperless: the invisible seam (capability audit T31, 2026-10-30)

The fax audit's one real gap: `paperless.url`/`token` build the fax
archiver with NO Settings row and NO per-job archive marker — a
deployment that believes it archives learns otherwise only from the
journal. Suggested shape + the other three seams' clean verdicts:
`docs/planning/2026-10-30_14-05_capability-seam-audit.md`. Owner call
on the shape (Settings row alone vs per-fax archive marker); recorded,
not built. **The shape now has a decision brief** (2026-11-08,
recommending the Settings row, with the per-fax marker's cost and the
correlation machinery it would need):
[docs/planning/2026-11-08_decision-briefs.md](docs/planning/2026-11-08_decision-briefs.md)
§ Brief 1 — answer in the sitting pack.

### CRM data-mesh train (2026-10-29) — deferred tail

Source: [docs/status/archived/2026-10-29_19-44_crm-data-mesh-train-closeout-status.md](docs/status/archived/2026-10-29_19-44_crm-data-mesh-train-closeout-status.md)
§f. The train itself (typed `crm.Person`, deep links, context strip, the
CRM-side `GET /api/contacts/{id}/context`, the outcome-vocabulary bridge) is
SHIPPED and green; these are the deliberately deferred edges.

1. ~~**"Add to CRM" for misses**: today a caller the CRM does not know is a dead end. The affordance is a link into the CRM's create form (still no browser→CRM traffic, no contact creation in the phone).~~ → done — `create_url` ×4 in `internal/config/config.go`, the deep-link arms tested (T06 verified 2026-11-24).
2. ~~**Batch identity (`by-phone?numbers=` on the producer)**: lists ask N times;
   a batch product collapses it to one. Owner-side (Kith) work, worth doing
   when a list ever exceeds ~20 numbers per render.~~ → resolved 2026-12-04 — the producer lane landed in the crm repo (`/api/contacts/{by-phone,calls,context}` route at cmd/crm-server/main.go:533, by-phone index at internal/app/projections.go:842); webphone adopts it only if a list ever needs it; docs/drafts/kith-by-phone-batch-ask.md (owner tick to file) is superseded.
   ~~3. **Contract snapshot test**: pin webphone's exact `/context` request + parse
   against the producer's published shape, so the vocabulary-break class (a
   closed set drifting under a consumer that keeps sending the old value)
   fails in CI instead of on a customer's answered call.~~ → done 2026-11-15 — SHIPPED: `internal/crm/context_request_test.go` pins the request byte-shape (method/path/auth/query/Accept, P2-2) and `internal/crm/context_snapshot_test.go` + `testdata/kith_context_snapshot.json` pin the producer's RENDERED bytes to the mapped chips (captured from the CRM's own serializer, re-record instructions in the header). The batch-ask draft lives at docs/drafts/kith-by-phone-batch-ask.md (owner tick to file; superseded — row 2 above).
3. ~~**Full `nix flake check` as ONE gate**: the KVM-gated `webphone-backup`, `webphone-backup-drill` and `webphone-module` checks were not part of this train's verdict set (each verified individually when it last changed).~~ → done — `ci.yml`'s fast-checks job builds `.#checks.x86_64-linux.webphone-module` (the KVM legs verified 2026-11-11; T06 verified 2026-11-24).
4. ~~**Kith side (`blocked` on Q3, below)**: the endpoint's docs landed (README, FEATURES, CHANGELOG); `/docs` is generated from the EventCatalog and does NOT cover machine-API REST routes, so no generated-wire entry is owed. What remains is the PUSH: the branch is 16 commits ahead of `origin/master` and mixes another session's claim/outreach work, whose `internal/catalog` gate is red.~~ → done — the Kith push LANDED: crm `master` == `origin/master` at `41883f2e` (T06 verified 2026-11-24); the live e2e stays owner-gated in the ONE home below.

**Owner questions (still open):**

- **Q1 — Email/SMS/fax facts into the CRM timeline?** Today only call metadata
  crosses. Sending message bodies would make the phone a producer of the
  CRM's relationship history (privacy + noise decision).
- **Q2 — Actionable strip?** Completing a task or moving a deal from the phone
  would flip the read-only ownership rule this train is built on.
- ~~**Q3 — Who pushes Kith?** Whole branch as-is / cherry-pick the CRM-context commits onto a clean branch / leave it to that session.~~ → MOOT (T06 2026-11-24): the push landed (crm `master` == `origin/master`, `41883f2e`).
- [ ] **CRM client: decode with `json.UnmarshalRead`** (09-23 pareto mid-flight row 24): `internal/crm/client.go` LookupByPhone still uses plain `json.Unmarshal`; switch next time the file is touched (docs-health v11 harvest: 2026-09-23_15-41_pareto-execution-mid-flight.md L253)
- [ ] **Consumer contract table: record the shipped wire shape** (10-29 midtrain row 39): `docs/planning/2026-10-29_17-52_SUPERB-crm-data-mesh.md` §4 still states the planned contract; mark what shipped (`crm.Person` and the context product) (docs-health v11 harvest: 2026-10-29_18-06_crm-data-mesh-midtrain-status.md L214)

### issue #9 + SUPERB execution tails (2026-10-29 closeout train)

Harvested from the SUPERB execution plan (T22-T24 + the owed-debt sweep). The
dial-gate seam (#7) is SHIPPED end-to-end: server gate + island chip + API
tests + smoke scenario + the apidocs/registry landing; the automatic review
(#8) shipped server + History render; the external-claims debt (T19) closed
with the verification comment on #6.

1. **Kith CRM live e2e (#9 — OWNER-GATED, `blocked`)**: the pbx-artmann host
   wiring landed (`5df19b5` — dnsblockd CA into the system trust bundle via
   `security.pki.certificateFiles`, `services.telephony.webphone.crm` at
   https://crm.home.lan, the `webphone_crm_token` secret slot in
   generate.sh; issue #9's `trustedCertificateAuthorities` option name does
   not exist in nixpkgs and is corrected in the #9 comment). Owner steps:
   mint the Kith API token, write it to
   `~/.pbx-prod-secrets/webphone_crm_token`, run `scripts/push-secrets.sh` (the
   pbx-artmann repo's script — webphone has none),
   deploy the pbx-artmann train, then verify the acceptance bar (inbound
   caller name; `call_logged` on the contact journal; a revoked token turns
   the Settings tri-state red).

### ai-phone steal-list (2026-10-29 deep dive — 3 SHIPPED, 4 actions open)

Source + grading: [docs/research/2026-10-29_ai-phone-deep-dive.html](docs/research/2026-10-29_ai-phone-deep-dive.html)
(oxnw/ai-phone read at source; the report carries the ten mechanics and the six declines).
Shipped the same session: the docs-versus-code config pin (`internal/config/docpin_test.go`, which
immediately documented eight previously undocumented keys) and generation-closing for live transcripts
(`closeCallSegments` + the announce guard, two island specs).

~~1. **Config typo strictness (L7, sharpest).** koanf `Unmarshal`
(the koanf `Unmarshal` inside `config.Load`) silently drops unknown keys from the JSON file AND from
`WEBPHONE_*`, so a typo turns a seam off instead of failing the boot. Design is constrained by
the surface itself: strict (error) for the FILE, warn-only for the ENVIRONMENT, because a dozen
`WEBPHONE_*` variables are operational and not config keys (`WEBPHONE_CONFIG`,
`WEBPHONE_DEBUG_TIMING`, `WEBPHONE_RELEASE_MAX_LOAD`, `WEBPHONE_SSE_OOB`, …) and a false reject
is an outage on every deployment. Owner call: the NixOS module writes a freeform `settings` map,
so file-strictness changes boot semantics for a deployment carrying an extra key today. Pairs
with the `docpin_test.go` key tree (same reflection helper can feed the allowed-key set).~~ → SHIPPED — `internal/config/unknown.go` warns at boot on unknown config keys (a config newer than its binary names what the binary ignores — the pin-gap alarm; AGENTS hard-won-rules bullet).
2. **Agent liveness contract for D3 (L6).** Prior art worth borrowing before the agent-token lane is
designed: ai-phone's relay mode answers a stalled client with a filler at 1.5 s, another at 10 s,
a polite goodbye and BYE at 25 s; a dead `listen` client frees the listener slot on socket EOF so
the next call falls back to the autonomous mode; `hangup` waits 30 s + 10 s and then fails with a
named exit code. webphone's textagent has a 3 s probe and a 502 toast (covers unreachable, not
"accepted then silent") and no designed fallback for the human waiting on a draft. Design input
for D3 LANDED 2026-10-29 (M18/F75-F77):
`docs/planning/2026-10-29_16-17_D3-agent-liveness-design.md` — liveness ladder, slot release,
named exit codes, and the webphone seam map; still owner-GO + security-review gated.
3. ~~**Detection column in the error contract (L9).** `docs/error-contract.md` answers "what does the
operator SEE"; ai-phone's failure table also answers "how would anyone KNOW it happened"
(counters, warm-start timings, a logged line-override). Add a detection column for the quiet
classes at the next pass over that document.~~ → done 2026-11-21 (whole-list session) — the
section SHIPPED 2026-10-29 (six quiet classes, docs/error-contract.md § "Detection column"); this
pass closed the section's own ride-along contract, which three post-10-29 classes had violated:
the projection DLQ (2026-11-20 — WARN per landing + boot `warnDLQDepth` re-WARN + the passkey-gated
`/healthz` projections leg), the detached review job (2026-10-28 — the `failed` review state under
the History transcript + the `review: transcript fetch failed` WARN), and the backup oneshot
(systemd journal + the KVM-gated backup-drill check). Rows verified against code at the pass
(dlq.go, review_api.go, push.go); the chat-receiver class was already covered in the main table.
4. ~~**Caller-perceived latency (L3).** The histogram covers HTTP durations by status class; nothing~~ → done 2026-11-21 (struck on verification) — the measure-first instrumentation SHIPPED 2026-11-08 as the island latency beacons (`metrics.island_beacon`): `dial_to_audio` (dial-press → first audible media, t0 = the form submit) and `asr_round_trip` legs answer exactly this question server-owned in `/metrics`; the row predates them and sat unswept.
measures dial press → first audible media, or the ASR segment round trip. ai-phone's rule is the
sharpest phrasing of why that matters: t0 is the last speech, and the silence is INSIDE the
budget. Lowest of the five: needs a reporting home and an island metric, so measure the question
before instrumenting everything.

### Island type gate tails (2026-10-27/28 — gate SHIPPED and CI-WIRED; refinements below)

The gate itself is done and enforced: 680 type errors → 0 over 26 served files, `island-typecheck`
now runs in CI's `fast-checks` job (it was green locally and unwired in CI until 2026-10-28), the
how-to is [docs/type-gate.md](docs/type-gate.md), and the pins from `typecheck_pin_test.go` grew from
5 to 10 assertions (excluded glob reaches the bundle and nothing else, no narrowed include, the
`IslandDomIds` mirror of docs/dom-contract.md, plus a `globMatcher` table test).
Evidence: [docs/status/archived/2026-10-27_22-00_island-type-gate-complete-status.md](docs/status/archived/2026-10-27_22-00_island-type-gate-complete-status.md).

The three refinement rows that sat here (whitespace-drift false positive,
`__wpClock`, branching-flow triage) are SHIPPED 2026-10-28 — the gate now
adjudicates formatter output with the flake's own treefmt over the
materialized staged blobs (`--ref` mode too), the shell reads all time
through one exported clock holder with the global deleted, and the
branching-flow set is fully governed (36 reasoned nolints + a fresh
78-entry baseline wired into `.buildflow.yml`). See CHANGELOG [Unreleased].

- **DECLINED with reason — do not re-litigate without new evidence:**
  - _Split `shell.js` at its seams_ (voicemail player / palette / composer). The gate now makes a
    split SAFE (a broken import is a compile error), but the classic-script load order is a
    served-byte contract the stack E2E greps, and the payoff is readability only. Reopen with an E2E
    budget.
  - _Type-check `island-tests/*.mjs`._ Needs `@types/node` (not in the devshell) plus a third
    tsconfig, and the specs' stubs are deliberately partial duck types — the checker would fight the
    design the `hasMethod` doctrine rests on.
  - _Move the shell's copy into a typed key map._ The shell must work when the island scripts fail
    (that is why it is a classic script); a shared map adds a load-order dependency in the one place
    the shell's independence is the point.
  - _`tsc --explainFiles` in CI._ The coverage pin derives the checked set from the EMBEDDED tree, so
    a file that stops being included fails the pin — proved 2026-10-28 by narrowing the include to a
    single file (both coverage pins failed with an actionable message).

### Error-surface + crash-containment plan (2026-10-27 — P0–P2 SHIPPED, host legs + evidence-gated tails open)

Plan + execution log: [docs/planning/2026-10-27_16-05_SUPERB-error-surface-crash-containment-plan.md](docs/planning/2026-10-27_16-05_SUPERB-error-surface-crash-containment-plan.md).
Shipped same-session (see the plan's execution log + CHANGELOG): recover() guards on ALL
five bare-goroutine sites + containment test, the island catch sweep (1 bug fixed:
summarize network-dead split; justifications at every silent site), the call-failure
reason card + THE SIP-cause mapping (error-contract.md, coordinates with #6 below),
oxlint `no-empty`/`no-unused-vars`/`no-console(allow info·warn·error)` gates + finding
fixes, the shutdown release-count log, push draft wrap-code pins, errors.AsType, the
502-proxy + island-JS error-contract sections (+ stack runbook sync), lessons entries.
**Priority:** High · **Effort:** S remainder.

1. **Host-leg verdicts (OWNER, read-only ssh — banned in the agent shell)**: run
   `ssh root@pbx.artmann.tech 'systemctl show webphone -p NRestarts -p ExecMainStartTimestamp; journalctl -u webphone --since today | grep -iE "panic|fatal"'`
   and paste the output; a panic line reopens P0 forensics on the named seam. Same
   pass covers the Caddy /events flush+logging config check and the dialplan
   `state:end` ring-hook probe (plan M03/M53/M54). Prod `/version` already verified
   REMOTELY: v2.9.0 at `ec5de5e` (deploy fired; `agent:true` live).
2. **`/events` heartbeat + server `retry:` hint — NO-GO until drop-class evidence**
   (plan T19): the heartbeat half ALREADY SHIPS — `internal/server/sse.go` hands
   `/events` to go-sse v0.7.0 `ServeSSE`, which sends the initial "connected"
   frame and a 15 s heartbeat — so the NO-GO now covers only the `retry:` hint.
   Recovery is guaranteed by the upstream recreate loop; no long-idle
   drop has ever been observed. Reopen trigger: a journal/SSE-log pattern showing
   feeds dying while the process stayed up.
3. **Upstream filing (owner + github-voice)**: the htmx SSE ext `console.error("[object
   Event]")` defect — diagnosis source-verified, draft note ready:
   [docs/research/2026-10-27_htmx-sse-ext-object-event-logging-note.md](docs/research/2026-10-27_htmx-sse-ext-object-event-logging-note.md).
4. **Post-deploy deep-verify (plan T18/T22 tail)**: after the next release reaches
   prod, confirm the reason card + offline toast + reconnect pill title render on
   the live deployment (browser E2E owed only if served markup changed — it did
   not: all surfaces are island-JS-created). That release reached prod 2026-11-22
   (v2.15.0 — the stack deploy ledger above records `/version=v2.15.0`), so this
   check is due now; no result is recorded yet.
5. ~~**Flush-announce island spec**~~ — done 2026-11-11: `island-tests/transcribe-announce.test.mjs` (steppable clock) pins both arms — the lag warn announces once per streak and a fast segment re-arms it; the unavailable warn waits for the third consecutive failure and stays quiet while the streak continues (the 60s backoff gate is part of the sequence)

### Language stance: island type gate SHIPPED, Go→JS + full KMP rejected (2026-10-27 plan)

> **Item 1 CLOSED 2026-10-27 21:00** — the gate is enforced and green over all 26 served asset
> files (`tsc -p . --noEmit`, wired as `island-typecheck`), with 680 type errors retired and ten
> real defects fixed on the way. `tsconfig.all.json` is deleted and the debt list was replaced by
> stronger coverage pins. Execution record:
> [docs/planning/2026-10-27_19-20_SUPERB-island-type-gate-execution-pareto-plan.md](docs/planning/2026-10-27_19-20_SUPERB-island-type-gate-execution-pareto-plan.md)
> §9. Item 2 (the error-surface conventions) landed in the same train; items 3–4 stay open.

Plan + evidence: [docs/planning/2026-10-27_16-04_SUPERB-typescript-and-platform-language-pareto-plan.html](docs/planning/2026-10-27_16-04_SUPERB-typescript-and-platform-language-pareto-plan.html)
(the plan owns the task count; this row points at it). **Priority:** High · **Effort:** M.

3. **KMP protocol-layer spike (CONDITIONAL — T26/T27, `~/projects/webphone-android`)**:
   the codec + digest move to `commonMain` cleanly; `SipEngine` needs its okhttp transport behind
   `expect`/`actual` first (re-estimated at 180 min, not 15). Android stays the ONLY target, then
   STOP — no second target without a linuxX64 WebRTC 3-call audio smoke. Gate: a committed second
   target in ROADMAP. **DEFERRED 2026-10-28**: the android repo carried a LIVE concurrent
   call-stack train (daemon commits minutes old, Kotlin files mid-edit) — Gradle surgery on
   settings.gradle.kts + a new shared/ module would collide head-on. Tier-0 by the plan's own
   wording ("may stay unstarted indefinitely"); execute when that repo is quiet.
4. **REJECTED, do not re-propose**: Go server → JavaScript (57,349 LOC plus the
   single-binary/nix deployment premise for zero product gain) · full Kotlin Multiplatform (the
   2026-10-23 platform decision stands: Linux WebRTC is the weak leg) · a Kotlin/Wasm web target
   (rewrites the island + templ/htmx model) · island → `.ts` with emit (deferred behind three
   named triggers: a justified npm dependency, a JSDoc overhead ceiling, framework adoption).

### Dialer-adoption issues #6–#8 + Kith switch-on #9 (2026-10-27 — claims verified; #6 + the #9 config/health slice SHIPPED same evening)

UPDATE 2026-10-27 evening: #6 is SHIPPED — typed `domain.Disposition`
(answered/missed/voicemail/ivr/failed/unknown per the stop-the-lying
ruling, NOT the dialer's seven-value set), legacy outcome demotion,
ended-card confirm, `call_logged` verdict travel, history verdict
filter + badge. #9's typed `crm` NixOS lane, `crm.token_file`, and the
`/healthz` CRM leg are SHIPPED. #7 is SHIPPED 2026-10-28 (row 2); #8 is
MOSTLY SHIPPED (row 3 — the dimensions slice is the open rest). The
per-item rows keep their original wording for the audit trail.

Owner-filed adoption candidates from the dialer postmortem
(matthewdonsemail-lab/dialer PRs #20/#54); every gap claim verified against
HEAD, corrections posted as issue comments. Separate trains, none started.

1. ~~**Call dispositions** (#6): operator-confirmed taxonomy
   (`connected`/`voicemail`/`ivr`/`no_answer`/`wrong_number`/`dnc`/`disconnected`)
   in `internal/domain`, default `connected` on Established, confirm through
   the CallNote UI; ONE total CDR-status→disposition mapping (unknown ⇒
   failure class, never answered); awaited write with surfaced failure; carry
   the disposition in the Kith `call_logged` payload. Correction recorded:
   `Outcome` IS filled today — the island sends
   `established ? "answered" : "missed"` (the island's `recordCrmCall` → `api.Handlers.LogCall`),
   so a voicemail call journals as "answered" in Kith right now.~~ → done 2026-10-27 — typed `domain.Disposition` (`internal/domain/disposition.go:13`); the heading note above reads "#6 is SHIPPED".
2. ~~**Per-remote redial cooldown** (#7) — SHIPPED 2026-10-28 (seam by the
   morning dialer train, island + tests + docs completed by the
   whole-list evening session): `dial.cooldown` (off = byte-identical),
   readmodels `dial_windows`/`dial_overrides` (restart-proof, backed
   up), `POST /api/dials` check+record gate (denied asks record
   NOTHING — a retry loop cannot extend its own window; the verdict
   carries `last_at` + `window`), one consult in `placeCall` covering
   EVERY dial path (form submit, redial, click-to-dial), the inline
   state line + one-shot "Dial anyway" chip under the dial form (never
   a modal), 404/unreachable dial anyway with the off verdict latched.
   Pins: dialgate_test.go (3 e2e cases) + dialgate.test.mjs (6).
   DECLINED for now: a pre-dial cooldown badge in the typeahead ROW
   would need a peek (read-only) endpoint — the gate's check RECORDS,
   so typing must never consult it; reopen when an operator asks.
   (Was: no cooldown exists today — true at the 2026-10-27
   verification; the morning train landed the seam.)~~ → done 2026-10-28 — commit `973535db`; pins `TestDialGateAdvisesAndRecords` and `TestDialGateOverrideSpendsOnce` (`internal/server/dialgate_test.go`).
3. **AI call review artifact** (#8): UPDATE 2026-10-28 (multi-actor train
   read at HEAD): MOSTLY SHIPPED by the concurrent dialer train — the
   post-call review is AUTOMATIC (`settleEndedCall` dispatches
   `POST /api/calls/{id}/review`, 202 detached, idempotent with the manual
   button; island calls.js), the artifact IS persisted
   (`domain.ReviewState` pending/present/failed via readmodels
   `call_reviews`, rendered in History — `TestHistoryTranscriptReviewStates`
   pins the four renderings incl. the not-configured chip). Remaining
   open slice: the summary/points/score DIMENSIONS the plan named (today
   the artifact stores the draft text + confidence only) — reopen only if
   the operator asks for richer artifacts.
4. ~~**Kith CRM switch-on, webphone slice** (#9) — WEBPHONE SIDE FULLY
   SHIPPED (2026-10-27/28; verified at HEAD 2026-10-28 evening): typed
   `crm` module lane + `crm.token_file` (LoadCredential), the `/healthz`
   CRM leg (a revoked token reddens healthz naming "crm" on the very
   next request — pinned in healthz_test.go), and the Settings
   auth-failed surface (`crmDetail` renders FOUR states: unset /
   configured / connected / AUTH-FAILED via `crm.HealthCodeUnauthorized`
   on the bounded per-render probe — panels.go settingsCRMAuthFailed).
   The issue's steps 1/2/4 (PKI trust, token provisioning, e2e verify)
   remain pbx-artmann-side cross-repo work; the cited diagnosis doc
   lives there too. (The row's earlier "no auth-failed surfacing"
   wording was stale — the T7 four-state work had landed it.)~~ → done 2026-10-28 (webphone side) — `crm.token_file` (`internal/config/config.go:389`), `settingsCRMAuthFailed` (`internal/server/panels.go:594`), `TestHealthzProbesTheCRMSeam`. Steps 1/2/4 stay pbx-artmann-side.

### Multi-actor HITL (2026-10-28 — substrate SHIPPED same evening; escalation tiers below)

Plan + HITL ladder + actor model:
[docs/planning/2026-10-28_21-54_SUPERB-multi-actor-hitl-pareto-plan.html](docs/planning/2026-10-28_21-54_SUPERB-multi-actor-hitl-pareto-plan.html).
SHIPPED in the same train: session `LoginEmail` (passkey/OIDC mint,
guarded migration, byte-parity for extension logins), audit lines naming
the human actor (`agent *` + logout; `TestAgentAuditNamesTheHumanActor`
pins both shapes), `authmap.MappedByLogin` whoami preference +
deterministic shared-extension lookup, drafts-panel pending age
(`draftAge`, foreign-wire tolerant). **Priority:** per-row · **Effort:**
per-row.

1. ~~**Extension switcher (D1)** — SHIPPED 2026-10-28 (whole-list
   execution session): `POST /api/session/switch` re-mints the session
   for another extension mapped to the SAME login email (fresh
   password-file read + directory verify + CSRF rotation + old row
   deleted after the mint; tight PBX-bound rate bucket; `auth switch`
   audit line names the human move; extension logins refused, own-line
   switch an idempotent no-op, 404 with the identity layer off). The
   session identity carries `extensions`; more than one renders a
   JS-created select by the whoami line (no served-markup delta, no DOM
   contract change); selecting a line POSTs + reloads through the ONE
   boot path (re-REGISTER, hub resubscribe, panels — the no-reload
   sequence stays future polish), and a LIVE CALL blocks the switch.
   Pinned: session_switch_test.go (6 cases) + session-switch.test.mjs
   (5 cases).~~ → done 2026-10-28 — `internal/server/server.go:600` registers `POST /api/session/switch`; pinned by `session_switch_test.go` + `session-switch.test.mjs`.
2. **Veto-window mode / HITL L2 (D2)**: draft auto-sends after T unless a
   human vetoes; the missing rung between approve-everything (L1) and
   confidence-gated autopilot (L3, shipped agent-side). Lives in the
   stack's textagent (send policy) — webphone side only surfaces age +
   countdown (the age substrate landed). Owner GO + stack train.
   DESIGN 2026-11-14: docs/planning/2026-11-14_t21-d2-veto-window.md — 5th stack
   mode `veto`; held draft = stack-side `Status:"held"` + absolute `send_after`
   deadline + `sent_by` (stack owns the timer; the draft rides the existing review
   queue, no new webphone store); webphone renders a per-draft countdown chip in
   `#wp-drafts` (poll tightens to 5s while a hold is live) + `veto · n held` on
   the mode pill; Veto (no confirm) returns the draft to `pending`; the human veto
   rides the unchanged `textAgentPanelAction`/agentAudit shapes as `agent veto`,
   expiry journals `agent expire` observed-once per draft; after-hours supersedes
   veto. Stack asks: `veto` in the /mode vocabulary, held status + `send_after` +
   `sent_by` on Draft JSON, `POST /reviews/{id}/veto`, stack-side deadline
   persistence + send-time audit. Owner questions parked in the memo: T default,
   veto→pending vs discard, read-activity veto, after-hours interaction,
   expiry-audit transport.
3. **Agent registry + scoped machine tokens (D3)**: today ONE machine
   actor (the textagent bearer secret, loopback). Named agents with
   scopes (draft/read/send) + per-agent audit prefixes + an API-token
   lane for agents-as-users. Owner GO; security review first. V1
   DESIGN (ready for that review — nothing below is implemented):
   config `auth.agents: [{name, token_file, scopes: [read|draft|send]}]`
   (LoadCredential like oauth2/crm — never a raw token in config);
   a `RequireAgent(scope)` middleware answering `Authorization: Bearer`
   with constant-time compares, initially LOOPBACK-ONLY (the textagent
   posture — widen only with the stack's mTLS/TLS front); audit lines
   carry `actor=agent:<name>` through the EXISTING agentAudit
   vocabulary (the D5 durable rows inherit it for free); scope classes
   map to route families (read → GET /api/*, draft → review/draft ops,
   send → approve/send). NO second machine consumer exists yet (the
   textagent is the only one) — the registry's value materializes when
   one does, so the security review can also rule "defer until the
   second agent is real".
   STACK-CONTRACT DESIGN 2026-11-14: docs/planning/2026-11-14_t21-d3-agent-registry.md
   — the registry lives STACK-side; tokens are opaque per-agent bearers
   (`wat_v1_<agent-id>_<random>`, secret FILE per agent, never rendered config),
   scopes `draft-only | send-allowed | audit-read` (scope is a ceiling — mode gates
   still decide send policy), revocation via a registry allowlist under a ≤60s
   verification cache, per-request contract = constant-time hash compare +
   server-side scope→route-family enforcement + `X-Agent-Name` stamped for the
   existing `actor=agent:<name>` audit lines. Webphone enforcement UNCHANGED from
   the V1 DESIGN above; hand the memo to the security review, which may still rule
   defer-until-second-agent.
4. **Delegation + roles (D4)**: approve-on-behalf-of, per-contact scopes,
   admin/member split — needs the actor substrate (shipped) AND a second
   real user first. Owner call. UPDATE 2026-11-04: the READ-ONLY half of
   the admin split SHIPPED (the Admin tab: all messages/faxes/calls/
   users/numbers across lines for `admin: true` accounts, resolved per
   request — see FEATURES § Contacts & sessions); what remains open is
   delegation (approve-on-behalf-of) and any WRITE-shaped admin surface,
   both still gated on a second real user.
5. ~~**Durable audit read model (D5, F107 reopen trigger)** — SHIPPED
   2026-10-28 (whole-list execution session): readmodels `agent_audit`
   (append-only, owner-scoped, 500/extension oldest-first trim) +
   `agentAudit` DUAL-WRITE (the greppable line stays; a store failure
   WARNs, never blocks the action) + the Settings "Recent agent
   actions" section (`wp-agent-audit-*`, rows-or-seam conditional,
   actor resolved to the login email). Pins: agentaudit_test.go (store)
   - TestAgentAuditDualWritesTheDurableRow + TestSettingsAgentAuditSection.
     The LOGIN-event durable journal stays usermgmt's (identity seam
     untouched); an in-UI login-history surface would need an upstream
     read API — reopen on an operator ask.~~ → done 2026-10-28 — `agent_audit` readmodel (`internal/cqrs/agentaudit.go:33`); pins `TestAgentAuditAppendRecent` (`internal/cqrs/agentaudit_test.go:58`) + `TestSettingsAgentAuditSection`.
6. ~~**Branching-flow baseline staleness (observed 2026-10-28 train-start buildflow)** — VERIFIED HEALTHY at HEAD (2026-10-28 evening, whole-list session): the 11:20 re-establishment (`ba6e189`, 78 entries) is LIVE — 74/78 ids match current findings exactly; the earlier "matched nothing in 3 runs" observation described the PRE-re-establishment state and is retired. Current drift (expected cadence work, findings are non-gating warnings under the SDK severity cap): 4 baseline entries healed away, 7 live findings are new since 11:20 (the day's trains: D1's `session_api.go` DUPLICATE_TYPE + Deps-grown `server.go` large-struct, the chat trains' `matrix/receiver.go` + `chatloop.go` sites). The next governance triage sweep (per-site rationale or fix for the 7, then `buildflow -s branching-flow --save-baseline` from THIS checkout) owns absorbing them — not re-baselined unilaterally here.~~ → ABSORBED — the sites ride the 2026-11-21 baseline re-pin (`.buildflow-baseline.json`, 440 branching-flow entries incl. the day's sites; the file-size class joined via the same day's §D10 `max_file_size` pin); the quarterly baseline audit owns the next re-derive.

### Daemon push-stall forensics (2026-10-27 T10 — root cause found, fleet fix landed upstream 2026-11-01, fleet release pending)

The evening's push stalls are the daemon's push leg dying with its
PROCESS, and fleet deploys bounce that process: the 20:19:41
`switch-to-configuration test` (SystemNix) terminated
`projects-management-automation.service`; pushes stopped 20:09:15,
resumed 20:40:36 (webphone's oldest unpushed commit waited 30m37s;
follow-on gaps hit 54m and 70m). The journal logs NOTHING about pushes
(the T21 LOCAL-timer verdict stands), and the commit-message LLM
provider (127.0.0.1:52625) refused connections 13:06→20:59 — ~8h of
heuristic-only messages fleet-wide, though the commit leg itself stayed
fast (177 ms fails). FLEET ASK FILED 2026-10-28 as
projects-management-automation#348 (verified at source first: Stop()
drops pending batches with no drain, Start() has no unpushed sweep,
per-push logging already exists — so the ask is the SIGTERM flush, the
startup sweep, and a shutdown-completion line; draft in
docs/drafts/pma-push-leg-durability-issue-2026-10-28.md). The ask LANDED
upstream 2026-11-01 (projects-management-automation repo, commit `f335bb0a`;
its CHANGELOG `[Unreleased]`: "Daemon flushes pending batches on SIGTERM and
sweeps stranded work at startup" (issue #348)) but no pma release carries it
yet — until one reaches the fleet unit, a fleet deploy window predicts a push
stall — run
`scripts/push-stall-watch.sh` after every `switch-to-configuration`.

### Multi-call dock + agent-UX train (2026-10-26/27 SUPERB plan — SHIPPED, two tails)

Pareto plan: [docs/planning/2026-10-26_08-11_SUPERB-multicall-dock-agent-ux.md](docs/planning/2026-10-26_08-11_SUPERB-multicall-dock-agent-ux.md)
(20 medium / 120 micro tasks; round-two errata in the plan doc: M15 search
already shipped, notes home = readmodels not the store ladder, M18 durable
journal NO-GO, M19 NO-GO on this host). M1–M14 + M16–M18 shipped across
2026-10-26/27 (ring queue, dock, captions, ended-card summarize chain,
agent-mode pill, draft-ready push, call notes with AI prefill, locality
labels, audit lines). Open tails:

1. **M19 re-open trigger — attended transfer**: the stack grows an FS
   lab with an attended-REFER-with-Replaces VM scenario; the island
   delta is small (sketch in
   `docs/research/2026-10-27_attended-transfer-spike.md`).

### Error-agents tooling train (2026-10-26 — SHIPPED; owner calls remain)

Pareto plan: [docs/planning/2026-10-26_10-33_SUPERB-error-agents.md](docs/planning/2026-10-26_10-33_SUPERB-error-agents.md)
— all 20 M-tasks shipped the same day (error-code router, reproduce-first
check + advisory CI job, the two watch.yml observers, bump-preflight,
incident-bundle, the KVM-gated error-drill VM test, the two gated
sketches; evidence in the plan + CHANGELOG). REMAINING owner calls: the
reproduce-first blocking flip (after N clean advisory trains) and the
two gated GOs (LLM prose gate, agent dispatch — trigger criteria
recorded in `docs/drafts/gated-sketches/`).

### Chat networks follow-ups (2026-10-23 train — matrix + signal shipped, session deferred)

Foundation (network axis + sender registry + receivers) and both shippable lanes
landed (`internal/matrix`, `internal/signal`, store v5, config gates, Settings rows;
plan + research evidence:
[docs/planning/2026-10-23_15-40_SUPERB-chat-networks-pareto-plan.html](docs/planning/2026-10-23_15-40_SUPERB-chat-networks-pareto-plan.html)).
Remaining, unscheduled:

- **Session messenger: NO-GO** (researched at source: no Go library anywhere, no
  official headless daemon/bot API; `libsession-util` is C++ config-layer only;
  the community `session.js` is Bun + bus-factor 1). Reopen ONLY on a named
  trigger: (a) an official/foundation headless API, (b) a maintained Go
  implementation, (c) an owner call accepting a research-grade `session.js`
  sidecar (then the stack repo owns the service first). **Priority:** parked ·
  **Effort:** n/a until a trigger fires.
- **Stack deployment work** (nix-international-telephony repo, NOT this one):
  signal-cli systemd unit (nixpkgs 0.14.9, `daemon --socket`, linked-device QR
  bootstrap ritual, 3-month freshness watch) + matrix homeserver choice/config;
  both feed webphone via `settings`/`environmentFile` — no webphone module
  change required. **Priority:** Medium · **Effort:** M.
- **Lane v2 fences**: read receipts (matrix `m.read` → delivered) and the
  compose-new-DM affordance are SHIPPED 2026-10-28 (`ParseComposedAddress`
  shape routing + `chatloop.Sink.RemoteRead`; CHANGELOG [Unreleased]). Still
  open: matrix group rooms (model spike DONE 2026-10-29 —
  `docs/planning/2026-10-29_12-20_matrix-group-rooms-model-spike.md`
  recommends A1: room-shaped `!…` remotes + nullable `Message.Sender`,
  awaiting the owner ruling before any execution), matrix E2EE (research
  DONE 2026-10-29 — `docs/research/2026-10-29_12-35_matrix-e2ee-go-story.md`:
  mautrix-go goolm is the only pure-Go path, no official rust-sdk Go
  bindings exist (verified at source); recommends P2 OlmMachine-bridge,
  decrypt-first; owner owes P1/P2/P3 + crypto-store-backup + trust-posture
  rulings), signal inbound attachments — **SHIPPED 2026-10-29** (M12/F55-F57:
  `signal.attachments_dir` arms them, per-attachment failures keep the text,
  fence stays byte-identical without the key; the signal-cli side is just a
  directory mount, the consuming stack owes nothing),
  signal groups (inherit the spike's Sender design verbatim once ruled).
  **Priority:** Low · **Effort:** M each.

### /health operator surface (2026-10-23 — stack option shipped, deploy pending)

`services.telephony.webphone.dashboard` now mounts the go-health dashboard at
`/health` with the nginx location UNBUFFERED and fenced (operator SSO in
`forwardAuth` mode, loopback-only otherwise); pbx-artmann sets it. **Shipped
2026-10-23:** webphone and the stack are pushed, pbx-artmann relocked
(`2fed91b`), and the host evaluates — the `pbx.artmann.tech` vhost renders
`= /health` + `/health/` with `auth_request /_telephony_auth_operator` and
`error_page 401 = @telephony_signin_operator`, and
`services.webphone.settings.dashboard = { enable = true; title = "PBX webphone"; }`.
What remains is the HOST REBUILD plus a browser check that logged-out `/health`
redirects to the SSO gate and a signed-in operator sees the cards, plus the
exposure-policy decision (remote_ip vs PublicMode vs basic auth — carried from
the samber/do train follow-ups; everything else in that section shipped).
**Priority:** High · **Effort:** S.

### Catalog adoption (2026-10-24 — SHIPPED + pushed 2026-10-25; the hub re-pin is cross-repo)

webphone is a full federated source of catalog.home.lan: the four seam events
(documented AS change notifications, NO commands declared — nothing fabricates a
CQRS write model), the `catalog` CLI subcommand, export tests, and
`.eventcatalog-hub.json` (the 2026-10-19 inventory-only record is superseded).
`46cc6db` is on origin/main. **The cross-repo leg EXECUTED 2026-11-08 (P4-10):**
the hub rides `branch: main` (no sha pin to bump — the "re-pin" is the
mirror-sync build), the Forgejo webphone mirror was force-synced to the GitHub tip
(`mirror-sync-sources.sh webphone` → ✓ at tip), and hub run #240 is **GREEN
end-to-end** (export, merge, governance lint, site build, publish) — reached
through three real repairs: the CI host's runner state-root ownership (a
NixOS switch renumbered the DynamicUser; chown + a durable-fix row in the
hub's TODO), the crm source's stale go-modules vendorHash (re-pinned at the
66f37f3 tip in the crm repo, `37a1957`), and a hub workflow step-scoping bug
(`current_contract` derived in the build step but read in the verify step —
`7551d4a`). The site published; the hourly sync pulls it to catalog.home.lan.

### Wire contracts (2026-10-24 — SHIPPED; three open rows)

The three catalog lanes cover the three real vocabularies (eventcatalog federation
= seam events, OpenAPI = browser JSON, AsyncAPI = machine-to-machine; the split
rule lives in [docs/contracts/README.md](docs/contracts/README.md); generation
evidence in the 16-50 plan + its execution status). Open rows:

- ~~**OWNER-GATED: catalog v4.9.0→v4.10.0 bump** — 213 commits
  (architecture-reference + export-selection features webphone does
  not use; the seven upstream candidates are NOT obviously fixed).
  Lean: ride the next natural train. Same notes file. **Priority:**
  Low · **Effort:** S (decision) / M (bump).~~ →
  superseded 2026-11-12 — the pin is ALREADY v4.14.0 (go.mod; later
  natural trains rode it well past v4.10.0), and the plan's M15
  resolvability check (F045) found NO v4.15.0 published upstream —
  the pin is CURRENT, this row is moot; a future bump needs an
  upstream release first.
- [ ] **webphone-android consumes the specs** — REMAINING HALF is the
      runtime digest handshake: fetch a contract digest of exactly the
      paths/shapes the app uses at origin-config time (the 304 ETag
      lane makes it free) and render a named "server older than app"
      surface on mismatch. The BUILD-TIME half LANDED 2026-11-10:
      `webphone contracts` renders byte-pinned consumer fixtures
      (`docs/contracts/wire/` — push facts both transports, both
      sessionIdentity arms, the registration request), freshness-gated
      with the asyncapi document; the android repo vendors them and
      its JVM tests decode them through its real parsers
      (`scripts/sync-wire-fixtures.sh` there; the runbook carries the
      re-vendor leg). Trigger for the runtime half: first real
      server/app version-skew incident. RE-CHECKED 2026-12-05: still
      UNFIRED — tag v2.15.0 shipped 2026-11-21 (deployed 2026-11-22 per
      the struck B5 row), so the first-candidate window (v2.15 against
      an app older than the lines[] train) is LIVE and no skew incident
      is recorded in this repo; that train's
      degrade-to-single-line parse already covers the label loss.
      **Priority:** Low ·
      **Effort:** M→S (build-time half done).
- ~~**Wire-fixture follow-ups (deferred, with triggers)** — (a) the
  android-side loopback live-check script: boot a loopback webphone
  and drive the app's real decoders against its LIVE `/api/session`
  - `/config.js` answers (fixtures pin the shape, this would pin a
    deployment; trigger: device-train prep wanting deployment-level
    proof); (b) CONSIDER a `/config.js` key fixture pinning
    `sipDomain`/`websocketPath` in the same sync (trigger: the first
    config.js key drift or a second config consumer — the android
    repo owns the regex reads). BOTH TRIGGERS RE-CHECKED UNFIRED
    2026-11-13 (pareto T20; config.js keys stable, no second
    consumer, first device train still operator-blocked) — the
    handover pack (docs/planning/2026-11-13_16-40_android-handover-pack.md)
    carries the check + the line-picking/CallStyle contracts. Rows mirrored in webphone-android's
    TODO_LIST; the KMP spike stays deferred per the 2026-11-08
    preflight (quiet-repo gate). TRIGGER (b) RE-EVALUATED 2026-11-21
    (T20): the `contacts` key DID leave the served `/config.js`
    (2026-11-13, `a3e9c4d2` — shared contacts moved to the
    session-gated lane), but android regex-reads exactly
    `sipDomain`/`websocketPath`, which are stable — consumer-neutral
    drift. Verdict: pin those two keys at the next
    config.js-touching train, or let the runtime digest handshake
    (the row above) subsume the fixture; trigger (a) stays unfired
    (device train still operator-blocked). **Priority:** Low · **Effort:** S each.~~
    → done 2026-11-27 (pareto T16) — BOTH triggers fired and answered: leg (a) landed
    in webphone-android `e8ab38c` (CI green: the env-gated Robolectric suite drives
    the real decoders against a live loopback boot — nosurf CSRF dance, 201 mint,
    resume — plus `scripts/loopback-live-check.sh` with a config.js self-check;
    verify-gate nine steps green); leg (b) landed `3dd89c70`
    (`TestConfigJSPinsTheAndroidReadKeys` pins `sipDomain`+`websocketPath`).
- [x] ~~**DONE 2026-11-04 (ETag half): /openapi.json conditional GET** —
      the go-etag/server middleware serves bodyless 304 revalidation on
      `/openapi.json` + `/manifest.webmanifest` (mount is the skip set;
      `TestConditionalGETRootDocuments` pins it).~~ → done 2026-11-04 —
      the remaining OWNER CALL (the golden fixture, byte-pinned generated
      spec) closed too: `internal/server/testdata/openapi.golden.json` is byte-pinned at HEAD (80 KB; T06 verified 2026-11-24). **Priority:** Low
      · **Effort:** S.

### Declarative/DDD model train (2026-10-14 — EXECUTED; owner calls remain)

Trains A/B/C/E DONE 2026-10-14, D DONE 2026-10-18 (island CALL_TRANSITIONS +
table-gated hold machine, `ef29ea9`; delivery machine, typed events +
`Notifier.Project`, `AppendToThread`/`faxMoves` invariants — evidence in the plan:
[docs/planning/2026-10-14_17-15_SUPERB-declarative-ddd-model.md](docs/planning/2026-10-14_17-15_SUPERB-declarative-ddd-model.md)).
Remaining OWNER CALLS: A1.7 out-of-order verdict tightening (recommend: keep
today's overwrite); ~~E2 ratify-vs-delete DOMAIN_LANGUAGE.md (memo in the file,
ROADMAP cross-linked)~~ → decided 2026-12-04 — ratified by owner order: the
`docs/DOMAIN_LANGUAGE.md` header records "ratified by owner order 2026-12-04"
and "closes the ratify-vs-delete question in favour of keeping the glossary"
(refreshed the same day); g3 sequencing (lean: own fresh session).

### SUPERB unified-auth train tails: owner-gated cutover + hardening remainder (2026-10-12 13:45 harvest)

**Status:** 🟡 `PARTIALLY DONE` (T08/T11/T12/T14 closed 2026-10-12; the same-day harvest session executed the 10-52 report's non-gated items — VM suites green with the new asserts; only the rows below remain) · **Priority:** High (cutover cluster) / Medium (tail) · **Effort:** M

- **OWNER-GATED — T13/T15 cutover cluster (do not self-answer; questions in ROADMAP § Open questions):** pbx-artmann relock to stack HEAD (clean tree — narHash covers all; release-runbook dance) → staged prod cutover `telephony.directory.mode = "xml_curl"` + explicit `staticFallbackExtensions` (operator + ring groups; members that cannot webphone-login MUST be listed) → pre-cutover backup + the <2-min rollback drill rehearsed → verify the derivation secret file lands with correct owner/mode for BOTH webphone (DynamicUser read) and the bridge LoadCredential → post-cutover CI + journal watch (`auth logout`, `directory query` lines prove the seam live) → T15 live proofs (derived-credential REGISTER browser+one softphone, logout-revocation live, static extensions unaffected, rollback drill ONCE on prod) → pbx-artmann CHANGELOG entry written IN the cutover commit.
- **Stack hardening tail:** port the bridge answer-count journal + seam-content-assert pattern into the OTHER webphone suites (shared helper in `tests/common.nix`) · shared `secretFile` fixture helper (`user = <service>` pattern) in `tests/common.nix` · consider merging telephony-webphone-dynamic-directory INTO telephony-webphone (one machine, halved CI cost; keep assertions readable) · wire `fs-directory.service` into `operatorWatchedUnits` under xml_curl + consider a health leg joining telephony-health (verified open 2026-10-12, pbx.nix `operatorWatchedUnits` lacks it) · pin the sipcred wire vector into the stack fixture (the VM proves behavior; the cross-repo HMAC vector is untested there) · xml_curl × fail2ban interplay check (digest-failure bans still apply?) · fs-directory journal noise under REGISTER storms (proxy-side rate limit?) · stack-repo one-liner at next touch: name the single-go-mod re-open trigger in the stack's consuming docs (routed from the 10-14 go-modularize §f item 40, 2026-10-18). RE-CHECKED 2026-12-05 at the stack HEAD: every leg still open — `operatorWatchedUnits` in the stack's modules/telephony/pbx.nix lists no fs-directory.service, telephony-webphone-dynamic-directory is still its own VM, and the stack's tests/common.nix carries no secretFile helper.
- **Webphone/infra tail:** daemon push-stall watchdog LANDED 2026-10-12 (`scripts/push-stall-watch.sh`, exit 1 when the oldest unpushed commit exceeds the 60-min ratified anchor; `--threshold-minutes`/`--no-fetch`; 4 arms self-tested in a scratch repo) · daemon-enforcement hook LANDED 2026-10-12 (`.githooks/commit-msg` blocks daemon-pattern commits touching `go.mod`/`go.sum`/`go.work*`/`flake.lock`/`.buildflow.yml`; `core.hooksPath` now RESOLVES — it had dangled since repo birth; `--no-verify` bypasses for real tool bumps) · **GUARD HOLE triaged 2026-10-15 (M10 μ44, evidence `89cf3b9`): the hook NEVER binds daemon commits** — the pma unit exports `GIT_CONFIG core.hooksPath=/var/empty` (env config overrides repo + global config), so daemon git runs hookless; hook logic itself VERIFIED (temp-index repro refuses exit 1; `scripts/commit-msg-guard-selftest.sh` pins 3 cases). FIX = owner edit of the nix-config pma module (drop the GIT_CONFIG_* override; fleet-wide call — hooks then bind the daemon in ALL projects). Interim exposure: daemon can still land go.mod/.buildflow.yml — watch daemon commits touching guarded files. · smoke-harness vacuous-pass guard: VERIFIED CLEAN 2026-10-12 (bool() guards at every wire compare in webphone-smoke.py; no double-extraction compares shipped — apply the rule when a credential-equality leg lands).
- ~~Closed 2026-10-12 by the harvest session (rows deliberately NOT minted): VM suites value-pins (`sipCredential:true`, auth-logout audit assert, static auth-register leg), `apps.check-vm` sequential VM driver, FS module-mirror eval check + ONE-home list, ci-posture ledger, CI-registration investigation (`25cf08d` HAS run 38211100788 — the 10-52 claim was stale; `c2caead` was simply unpushed), README/error-contract/lessons/runbook docs, wsprobe exit-code docs, AGENTS tri-repo FS line. The /tmp passkey smoke script evaporated with /tmp — its arms live in the VM suite + go tests now; recreate only on demand.~~ → done 2026-10-12 — closure record: nothing here was minted as a row; the arms live in the VM suite + go tests.

**Evidence:** `docs/status/archived/2026-10-12_10-52_SUPERB-train-completion-status.md` (f)+§g; stack runbook § Dynamic SIP directory; session VM run log (telephony-webphone + dynamic-directory green with the new asserts, 2026-10-12 ~13:35).

### Dedup/branching-flow sitting (2026-10-11 ratifications — execution tail)

**Status:** 🟡 `PARTIALLY DONE` (all five owner calls answered + recorded in registry/AGENTS; executions below) · **Priority:** Medium · **Effort:** M

1. **settingsRow ADOPTION** (owner: BUILD → resolved to ADOPT) — EXECUTED 2026-10-12: settings.templ renders `display.DefinitionList` (Class `wp-settings`), tw.css `@source` rebuilt, old-vs-new render diff 6/7 panels byte-identical (radius literals synced to the redesign train's 9/12px), registry ruling #2 annotated EXECUTED. templ-components ALREADY ships the component, so no new one anywhere.
2. **branching-flow upstream filings** (owner: file): (a) phantom-analysis class scoping/config — 13/14 rows this session were non-identity plumbing, per-finding nolint + baseline exist but no class-level knob; (b) panic-analysis FP precision — 3 guard shapes (closure nil-guard, map-to-slice invariant, i<j two-pointer) produced 6/8 false rows. Drafts land in `docs/drafts/`, evidence: docs/status/2026-10-11_02-19 triage doc.
3. **Re-triage the branching-flow skip** — EXECUTED 2026-10-11 (stale premise retired): the tool runs UNSKIPPED (19 baselined findings with in-source rationales; the SDK severity cap keeps new findings non-gating until the error_rules-bearing BuildFlow release); `skip_steps` now holds only pytest-test (verified 2026-10-25).
4. **art-dupl `-t 1` + baseline ritual** — EXECUTED 2026-10-12: first deep sweep 867→58 actionable groups, ZERO harmful; `.art-dupl-baseline.json` recorded (tool v0.7.2) and CI gained the new-only `dup-gate` job; sweep-log line in the registry. Unfixable detector FPs: none surfaced this sweep (upstream-filing duty stays with future sweeps).
5. **Daemon dep-lane move** (owner: MOVE): configure pma to stop bumping go.mod/go.sum (owner-side daemon config); bumps ride `buildflow update`/Dependabot with the tidy → re-pin → CI-watch tail (AGENTS Conventions row added).
6. **Quarterly baseline/suppressed-set audit** — first 2027-01-11 (registry Protocol step 1).

**Evidence:** registry 2026-10-11 entries + ratified-rulings section; status docs `2026-10-11_02-19` (triage) + `2026-10-11_02-48` (session report); AGENTS.md dedup/nolint/dep-lane/INTERIM edits

### brandid-lint enforcement posture (2026-10-16 scan train — unanswered policy call, harvested at the 2026-11-08 archive)

**Status:** 🟡 `OPEN DECISION` (owner call: fleet-policy precedent) · **Priority:** Low · **Effort:** S (decide) / M (a BuildFlow step)

The BD003 directives (72 sites at HEAD, grep 2026-12-05) are policed only when someone hand-runs `brandid-lint -rules all` — last clean run 2026-10-25 (AGENTS strong-id bullet). The 2026-10-16 train's proposal (BuildFlow step / CI job / flake version pin) was never answered; the report's g2 asked exactly this and waits. Decide: gate it (every train keeps it green) or ratify ad-hoc (directives rot only if an edit touches a directive site without a re-run; AGENTS's strong-id bullet is the convention home).

### ASR/SUPERB train follow-ups (2026-10-08 harvest: 16-54/18-15 §f + plan remainder)

**Status:** 🟡 `PARTIALLY DONE — hardening + polish + test debt CLOSED 2026-10-18; #13 affordance + #21 whisper.cpp variant SHIPPED 2026-10-25; remains: #48 privacy call, owner gates` · **Priority:** Medium · **Effort:** S-M

SHIPPED by the train (see CHANGELOG `[Unreleased]`): transcript persistence with per-extension + per-call caps and the near-silence RMS guard (M12), History transcript search + hint (M15), copy-to-clipboard on card/History/chips (M16), export-zip transcripts leg (M17), Settings provider kind·model row (M18), queued-hold + concurrency + cap-speedup specs (M19/M20), single-pass `Recent` (M21), confidence marker REJECTED on provider evidence (M22, decisions doc), ui-capture ASR-on surfaces (M13, 18-shot matrix), buildflow-at-train-start lesson + AGENTS rule + `.buildflow.yml` load-bearing warning (M14). REMAINING, grouped:

- **OWNER-gated (14-08 report §g — do not self-answer):** M1 first-live provider + retention/autoplay ratification; M2 Speaches deployment on the consuming stack (stack-repo work); M4 live-reality transcription (throwaway GCP key or Speaches instance); M6 stack browser E2E re-run (served markup changed twice on 10-08); 429 cooldown Retry-After vs fixed 10 s; ship `SILENCE_RMS` 0.004 as-is.
- ~~**Provider hardening (16-54 §f):** CLOSED 2026-10-18 — retry/backoff + "transcription unavailable" toast (#43/#44) VERIFIED ALREADY-SHIPPED; provider latency metric (#23) landed as the rolling outcomes tracker + debug line; optional non-critical ASR health leg (#22) landed (recent-outcomes verdict, never probes); memory ceiling (#47) landed as the /api/transcribe concurrency ceiling (4 in flight, 503 past a short queue wait). #21 `/inference` whisper.cpp native variant SHIPPED 2026-10-25 (`asr.provider = "whispercpp"`: same multipart + {"text"} wire, /inference path, kind-aware Settings row).~~ → done 2026-10-25 — every listed item shipped (#21 last, 2026-10-25); symbols re-verified 2026-12-05: `asr.provider = "whispercpp"` in internal/asr/asr.go.
- ~~**Client polish (16-54 §f):** CLOSED except #48 — language hint (#11/#12), DOM cap (#41), per-call clear affordance (#39), transcript download (#40) landed (round-5 E16); "saved to History" discoverability (18-15 #13) SHIPPED 2026-10-25: the first server-confirmed segment save reveals a persistent saved-count line on the call card (en/de), announced once per call; ~~ → done 2026-10-25 (all but #48) — REMAINS: remote-leg-only transcription default — privacy call (#48, owner).
- ~~**Test debt (16-54 §f):** ALL CLOSED — 2026-10-12 batch (#32/#33/#36/#38/#34) plus 2026-10-18: voicemail panels transcribe-button test (#37) VERIFIED PRE-SHIPPED · 429 combined live+auto load (18-15 #5) pinned by the flood spec (transcribe + transcripts share one bucket).~~ → done 2026-10-18 — all five 2026-10-12 items plus #37 closed per the struck text.
- ~~**Docs/smoke:** CLOSED 2026-10-12: NixOS module README `asr.*` options (#26 — already shipped by the google-wire train; all 7 rows verified against `config.ASR` fields) · error-contract ASR freshness (VERIFIED: all 8 `asr.*` codes in code match the table; `TestErrorCodeRegistryIsFresh` enforces it continuously) · smoke ASR leg with a fake provider (already shipped as `asr_scenario` in webphone-smoke.py — openai + google wires, wired into main) · "audio leaves the box" flag note (#49, README § Live transcription) · near-live segmented-design note (#50, same section).~~ → done 2026-10-12 — re-verified 2026-12-05: `asr_scenario` in scripts/webphone-smoke.py, `TestErrorCodeRegistryIsFresh` in internal/arch/errorregistry_test.go.

**Evidence:** plan `docs/planning/2026-10-08_07-36_SUPERB-asr-provider-rollout.md`; decisions `docs/planning/2026-10-08_14-05_SUPERB-asr-decisions-and-spikes.md`; pause report `docs/status/archived/2026-10-08_14-08_SUPERB-asr-train-m12-m25-execution-report.md` §g; source §f lists in `docs/status/2026-10-07_16-54_*` and `2026-10-07_18-15_*`

### Passkey tail: deploy proof (owner terminal)

**Status:** IN_PROGRESS (code + the 3-repo deploy train DONE 2026-10-04; owner legs remain) · **Priority:** High · **Effort:** S

Remaining: the OWNER switch + post-switch ritual (rotate `/tmp/pbx-toplevel-current`, record the fresh diff-closures baseline) and the LIVE passkey proof with the fail-closed password-file drill (pbx-artmann TODO §1). OWNER CALLS outstanding: ratify runbook-only enroll + Lars-only v1 mapping; the enroll-begin ULID-secrecy verdict (bind the ceremony to a token-verified server-side session — a usermgmt upstream change — or ratify ULID unguessability as the standing posture; audit 2026-10-06); switch-now-vs-CI-first (VERDICT 2026-10-05: every recent stack `main` CI run cancels at the 1h ceiling inside `nix flake check` — the mod_enum/timeout diagnosis precedes any lock bump); installer release republish timing.

**Evidence:** status `docs/status/archived/2026-10-04_17-28_passkey-train-resumed-session-brutal-status.md`; plan `docs/planning/2026-10-04_12-17_SUPERB-passkey-users.md`; the 2026-10-06 audits (HTTP surface, slog-leak sweep, island audit) live in that report + CHANGELOG.

### Boot-contract tail: D3 retry-loop owner call + stack runbook patch

**Status:** 🟡 `PLANNED` (owner call + stack dispatch) · **Priority:** Medium · **Effort:** S

The boot-error contract SHIPPED 2026-10-02 (5-part render on every boot failure, exit 1 designed / 2 panic, EN-only, class-tagged; `App.Start` de-panicked; arch test confines samber/do; smoke `boot failure scenario` green). The stack runbook patch APPLIED 2026-10-04 (stack `9a21893`: boot-surface + passkey error-contract rows; the parked patch doc is spent). Remaining: (1) OWNER CALL (D3 follow-up) — cap systemd's boot-failure retry loop (`StartLimitBurst`/`StartLimitIntervalSec`) or ratify the 5s `Restart=on-failure` retry as desirable liveness (module deliberately unchanged this train). The boot-surface re-grade landed EARLY 2026-10-05 (contract table vs code: 7 classes + drift pins intact; see the erraudit line in Standing watches)

**Evidence:** plan `docs/planning/2026-10-02_10-23_SUPERB-operator-boot-contract.md`; ruling `docs/error-contract.md` § "Boot surface"; pins `cmd/webphone/bootreport_test.go`; runbook patch = stack `nix-international-telephony@9a21893`

### Outbound SMS bridge failure on prod: `POST /messages/send` answered 422 (gateway error)

**Status:** 🔴 `TODO` (owner journal leg) · **Priority:** High · **Effort:** S

Outbound SMS bridge failure on prod: `POST /messages/send` answered 422 (gateway error) when probed 2026-09-19 — webphone-side classification is 502 + provider-rejection detail since `1d53f44`, refusals answer 422 since `6ac8962` (`1d53f44` live on prod since the 2.6.0 deploy; `6ac8962` rides the untagged release), but the ROOT cause is stack-side (telnyx-webhooks bridge down/rejecting or Telnyx creds). OWNER (assistant ssh is forbidden by pbx-artmann AGENTS): journal the telnyx-webhooks unit, grep for sms/422/error lines, restart or fix creds per findings, send a test SMS; record the root cause here + in the stack runbook. Also still unproven live: the 2.6.0 post-deploy sign-in rejection-banner (self-send) browser check — narrows to a journal-only confirmation if a human test SMS worked since 2026-09-25

**Evidence:** 2026-09-19 probe; webphone-side fix `1d53f44`; refusal-422 `6ac8962`; OWNER TRIAGE PACK ready 2026-10-01: command sheet §4 decision tree (unit status → journal grep → the bridge's own actionable cred strings → restart → test SMS; self-send 422 = expected, not a failure)

### Scheduled sends (M21.6): NO-GO on the current gateway seam

**Status:** ⛔ `DECIDED-AGAINST` (gateway-seam dependency; revisit only with a deferred-send seam) · **Priority:** Low · **Effort:** M

Deferred/scheduled message sending was cut from T18 (M21.6): the gateway seam has NO deferred-send concept (loopback sends immediately; the webhook bridge is fire-and-forget to the provider), so a scheduled-send UI would show a state the transport cannot honor — violating the island-honesty contract. Revisit only if the provider/stack grows a deferred-send lane; the snippets seam (M21) already covers the "reply faster" problem it was meant to solve.

**Evidence:** design note `docs/planning/2026-10-02_10-02_T18-m21-m22-seam-design.md` (M21.6 cut); owner ratification pending (2026-10-02 §g) — answer surface: the sitting pack §F-side wording. **Audited 2026-11-08** (nothing lost; the NO-GO premise re-verified at HEAD: [docs/planning/2026-11-08_parked-decisions-audit.md](docs/planning/2026-11-08_parked-decisions-audit.md)).

### OWNER-calls batch session

**Status:** 🟡 `PLANNED` (sitting pack ready, sitting owed) · **Priority:** High · **Effort:** S

**THE ONE ANSWER SURFACE (2026-11-08): [docs/planning/2026-11-07_21-30_owner-sitting-pack.md](docs/planning/2026-11-07_21-30_owner-sitting-pack.md)** — 58 rulings (A product/UX, B privacy/data, C infra, D tooling, E cross-repo) + the F bulk table that folds the briefing's 38 rows, each with a recommendation, the other branch's cost, and a payoff map. Every surface below (the 2026-10-29 packet, the briefing, the ROADMAP open questions) is consolidated INTO it; answer THERE and this row closes.

Superseded surfaces kept for evidence only: the 2026-10-29 packet (six cards, folded into pack rows B1/B2/B3/C1/C2/D17), the briefing (38 rows, folded into pack §F), the ROADMAP §Open questions (prune in the same sitting per the pack's already-resolved section).

OWNER-calls batch session (decisions, one sitting — briefing at `docs/planning/2026-09-22_13-50_owner-calls-briefing.md`): the original ~15 + CRM policy trio + self-send train-C semantics + templ-components history-blemish + tail items g1 force-push ratification / release.sh load-gate default / g2 KVM-timeout / art-dupl `-t 3` baseline (FIFTH surfacing) + registry ratification (`docs/dedup-registry.md` as THE home) + `settingsRow` build-or-retire (FOURTH surfacing) + suppression-bucket doc + dedup suppression-SCOPE ruling (shown-only vs periodic suppressed-set audit; 12:59 report g3, unrouted until v6) + webhook 400 body-text dependents + `msg/`→`message/` idem-key rename + helper micro-test bar + missed-call REJECT semantics + search `?q=` URL semantics + store `Must*` panic-on-corrupt policy. NEW since 2026-10-06 (briefing rows 36–38): the `auth:`-prefix × daemon-sweep interface (manual `auth:` commit before the sweep window vs accept a daemon `chore:` commit when the pinned session-behavior suite provably ran — 23:22 g2) · devShells.default tool additions (dprint/prettier/ruff/lychee, silences 4 buildflow warnings) + lychee authenticate-vs-exclude policy (22:08 f13/f14) · docs-only express-push ratification (23:22 g3). NEW since 2026-10-05 (briefing rows 29–32, addendum in the briefing doc): mixin/dupe detector-policy home (registry sweep-log only vs AGENTS promotion) · `config.CRM`/`Paperless` URL+Token twin standing ruling (resurfaced by TWO detectors) · `vcard.Card`/`SharedContact`/`apiSharedContact` triad boundary-layer rejection ratification · `errorfamily.Join` gap (add upstream constructor vs keep 4 nolint aggregate sites). NEW since 2026-10-02 (docs-health v6 sweep): ratify "routed-as-resolved → archive" for the four live owner-gated plans (error-excellence, 20-year-durability, 04-29 pareto, 13-33 stack-adoption — v4's g1); ratify train-level `v` verdict markers as the standing annotation hash bar (v3's g3, six sweeps running); the check-rows marker-cell baseline for the 37 pre-2026-09-18 archived files (restyle or accept). NEW since 2026-09-26: push-lag threshold policy (when is a silent daemon push stall BROKEN — 10 min? 1 h) + session push ratification (phase-boundary hand-pushes) · is the next webphone release 2.8.0 (making the bridge's ">= 2.8" claims true) or reword them · `gateway.attachment_limit` knob vs bridge-422-teaches design as final · sniff-fallback lifespan (keep forever vs delete-after-deploy-confirmed) · tier-2 family-adoption intent (dep swept-but-unused?) · report erraudit `tree` same-name-dedupe upstream? (owner's own tool) · AGENTS restructure permission · existing-prod-data chmod/re-backup for the UMask tightening · destDir nesting legality · stack verification now-vs-train-close

**Evidence:** briefing at 38 rows (15–28 added 2026-10-01; 29–32 on 10-05; 33–35 on 10-06 by the round-2 sessions; 36–38 on 10-06 by docs-health v7) + a closed-since section (go-cqrs-lite wontfix etc.)

### Post the release announcements

**Status:** 🟡 `PLANNED` (owner posts) · **Priority:** Low · **Effort:** S · **Gate:** the next release train (v2.9.x+) is the trigger — drafts refresh to cover it before posting

Post the release announcements (drafts for v2.1.0–v2.3.0, v2.5.0, v2.6.0 AND v2.7.0 at `docs/announcements/`; owner picks channel(s), approves wording, decides the disclosure posture — fix-acknowledged, no exploit detail)

**Evidence:** v2.8.0 drafts A/B/C = `docs/announcements/2026-09-30_v2-8-0_drafts.md` (covers the merged 2.7.0+2.8.0 story); v2.7.0 drafts annotated superseded, links repointed; gh object for v2.8.0 verified published 2026-10-01. The v2.9.x+ trigger FIRED, refresh leg ANSWERED 2026-11-27 (pareto T20): consolidated drafts A/B for v2.9.0→v2.15.0 at `docs/announcements/2026-11-27_v2-9-0_v2-15-0_drafts.md`; posting, channels and tone stay the owner's.

### Standing watches

**Status:** 🟢 `ONE CALENDAR` (refreshed 2026-11-24) · **Priority:** Low · **Effort:** S

Standing watches live in ONE dated calendar now: [docs/watches/2026-11-08_standing-watch-calendar.md](docs/watches/2026-11-08_standing-watch-calendar.md) — every row carries cadence, next due, the named trigger, the evidence home, and the on-fire action. The refresh re-MEASURED the lapsed erraudit monthly check same-session (2026-11-08: `check --max --no-suppress` = 0 violations, `nolint-audit` 68/68 directives needed, 0 stale) instead of silently moving the date; next erraudit due **2026-12-08**, quarterly buildflow **2026-12-20**, credentials **2026-12-30**, modularize **~2027-01**, dedup **2027-01-11**. The Fleet-libs reopen-trigger registry (T25) stays the ONE home for ruling reopen triggers — the calendar references it, never duplicates it.

**Evidence:** the calendar file itself (every date derived from a verified prior entry); prior prose list re-checked 2026-09-23/24 during the pareto cycle (C22/M22)

### ~~internal/server auth-package carve~~ → EXECUTED 2026-11-12, extended to platform; html carve RULED OUT with evidence

The trigger fired (the 2026-11-11 login-page front-door train) and the carve
LANDED as `internal/server/auth` — both login modes, the ceremonies, the OIDC
dance, the library /login page and the session spine, behind a narrow
`auth.Shell` seam (the 2026-10-17 api/hooks pattern). Step 2 landed the same
day: `internal/server/platform` — assets, /metrics + recorders, CSP intake,
flight-recorder seam (+ TraceRecorder's new home), /phone-api proxy (its
own package, `internal/server/phoneapi`, and native since 2026-12-19),
directory bridge (+ machineSurface), /config.js, export. **The planned html
carve (pages/panels/actions/notifier/sse) is RULED OUT structurally**:
pages.go holds the `handlers` hub itself and panels/actions reference
admin/crm/unread/auth-audit in both directions — moving them renames the
package rather than splitting it. The god-package's honest end state is the
four surface carves (api/hooks/auth/platform) + the depth-budget arch test
(landed beside this row), with the html hub as the measured, named residual.
Reopen the html question ONLY on a real architecture change (per-tab render
packages over a shared kernel), never as a mechanical move. The 2026-10-17
adjudication lives in git history (the 2026-10-12 + 2026-10-17 entries).

### Mic pre-warm live verification + gates

**Status:** 🟡 `PARTIALLY DONE` (code + gates green; live ritual owner) · **Priority:** Medium · **Effort:** S

`mic.js` pre-warm (speak ASAP after accept) shipped with T07 (2026-10-01, code + island pins) and the T11 perf train added the mic-indicator timing baseline; suite/smoke green. Remaining: ONE live-call ritual on the stack (accept→speak sub-second, indicator at ring, warm release on reject/missed) — owner terminal.

**Evidence:** `docs/status/archived/2026-10-01_04-07_mic-prewarm-accept-latency-train-status.md` §b/§f; T11 timing baseline `scripts/perf-baseline.py`.

### Visual harness: shot disposition + optional vision cross-check

**Status:** 🟡 `PARTIALLY DONE` (harness shipped; disposition is owner) · **Priority:** Low · **Effort:** S

`scripts/ui-capture.py` is the persisted harness (T23): config-file boot with the fronted CSRF shape, HTTP seeding (multipart sends incl. an audio attachment, meta-CSRF → `/api/session` → rotated token, transcript seed via `/api/transcripts`), session-cookie INJECTION into chromium (the island's login gates on the SIP WS a bare boot cannot serve), per-surface DOM assertions (marker + optional rendered-copy pin) before every shot, and the ASR-ON 20-shot matrix (10 surfaces × light/dark — M13 extension 2026-10-08, styled 404 added 2026-10-23) into `ui-shots/`. LOCAL-ONLY by budget decision — see the AGENTS command entry. Remaining (owner §g1): eyeball the current matrix; decide per-release vs per-train persistence (default: per release); the optional vision-CLI cross-check needs a provider/key decision.

**Evidence:** T23 in `docs/status/archived/2026-10-02_11-41_t18-t23-train-session7-status.md` §a/§b; run recipe in AGENTS § Commands.

### Cross-repo obligations (stack / pbx-artmann)

**Status:** MOSTLY EXECUTED (2026-11-08 legs train) · **Priority:** Medium — THE ONE HOME for the standing stack-E2E obligation. The four standing legs have a verified step-by-step runbook: [docs/planning/2026-11-08_cross-repo-handover-pack.md](docs/planning/2026-11-08_cross-repo-handover-pack.md) (stack `crm.caFile` pass-through · `/hooks/ring` dialplan leg · `mod_enum` CI-ceiling repair · the #9 owner sequence). **Per-leg verdicts (2026-11-08):** Leg 1 `crm.caFile` — RESOLVED (already landed in the stack: options + threading + eval render pin); Leg 2 `/hooks/ring` — SHIPPED as-built (loopback shim `ringhook.py` + `services.telephony.ringhook.*` unit + conditional dialplan arms, off = byte-identical; `ringhookCheck` eval arm + 7-spec unittest; the RING-GROUP path uncovered — owner question §g-1); Leg 3 `mod_enum` — EXCLUDED with the ruling comment (zero call sites grep-verified), telephony-eval green, pbx toplevel builds; run 42529951959 finished the flake leg in 46m40s (under the old ceiling) with every suite green EXCEPT the sibling session-2's own named-open `telephony-voicemail` quota red — the twice-green acceptance is blocked on THAT train, not on these legs; Leg 4 — owner-gated (unchanged). Remaining open: the voicemail quota red (sibling's), the ring-group boundary ruling, and the residues below.

Owner/stack legs that block or derive from webphone work: repair the stack
FreeSWITCH `mod_enum` build (it produces the stack CI 1h ceiling that cancels every
`nix flake check` run and gates each relock) → relock to webphone main +
pbx-artmann re-pin. The standing stack browser E2E obligation was DISCHARGED
2026-10-29 16:05 (green with the full owed markup set in the tree, VM test green);
a FUTURE served-markup change re-owes it per the release-runbook standing rule
(M03/F16). Also: stack `services.webphone.paperless` module option + smoke arm;
the WebTransport-not-adopted verdict doc; telephony `deploy.md` secret PATH column;
ops-runbook demo-call recipe (`originate user/1000 &playback(local_stream://moh)` +
the `/var/lib/telephony-secrets/` password path); MOH audibility + `/recordings/` +
CDR check; the gateway stack-side bits (`ftypqt`→`video/quicktime` sniff, E2E
MMS-outbound, pbx-artmann FEATURES:87 stale text); the 2026-10-23 404-health
stack residues (a dashboard-on VM test leg — boots the stack with
`webphone.dashboard.enable = true` and asserts the page renders through the
vhost fence — and the app's styled-404 shape rule in `tests/browser-e2e.py`,
grep-verified absent 2026-11-08 → both 404-health legs DONE 2026-11-27
(stack `aaf3df1`: the `telephony-webphone-dashboard` VM suite + the
styled-404 arm first in the E2E main(); both suites rc=0 on the landed
tree). No assistant ssh — verified
handovers only. Evidence: owner command sheet
`docs/planning/2026-09-24_19-25_owner-terminal-command-sheet.md`.

- ~~**Stack drift audit R04** (harvested 2026-11-19 evening from docs/status/2026-11-19_00-51_pareto-plan-interrupted-session-status.md §f row 20): read the consuming stack's webphone module-option assertions against `internal/config`'s current keys~~ → done 2026-11-21 (pareto T17), verdict NO DRIFT both directions that matter: `TestModuleGoldenSettingsAreKnownConfig` (internal/config/moduledrift_test.go) feeds both module-output goldens' rendered settings through the SAME `unknownConfigPaths` walk the boot WARN uses — a module write of a dropped key now reds at the repo owning both halves; the stack-side writes were greped in context (`sip.credential_secret_file`, `textagent.secret_file`, `asr.provider`, gateway/csrf/timezone/ice_servers/identities — all known; the `nix.settings.*`/`telnyx-webhooks` matches were foreign attrspaces). The R08 coverage arms (browser voicemail playback, verify-live vm audio fetch, operator.nix 206-through-the-proxy) were verified ALREADY LANDED in the stack repo — struck here with the audit.
- **Stack contract test for the probe triple** (09-19 item 43; repo: nix-international-telephony): decide whether the `/healthz` JSON shape and `/livez`//`/startupz` deserve a contract test in the stack VM test (docs-health v11 harvest: 2026-09-19_22-29_self-health-superb-execution-status.md L161)

### Round-5 plan tail (2026-10-17 harvest — d2 + markdownlint posture remain)

2026-10-18 closed F75/F76/F79–F84; 2026-10-25 row-hygiene sweep closed F74/F85/F86
(evidence re-verified at HEAD; the closed-work paragraphs were deleted with the
2026-11-05 sweep — history lives in the plan + its status reports).
REMAINS: d2 cheat-sheet upstream fix (`style.stroke-dash` on v0.9.0; blocked on the
sitting's Q3) + the human eyeball of the 2026-10-17 D2 pair (image-blind assistant
ceiling) + markdownlint posture execution (post-sitting row-18 verdict). Plan:
[docs/planning/2026-10-17_20-55_SUPERB-round5-pareto-plan.md](docs/planning/2026-10-17_20-55_SUPERB-round5-pareto-plan.md).

### Native-app train: ring-while-closed legs (2026-10-23 ship, webphone side closed)

**Status:** 🟡 `P2 SHIPPED server-side; P1 shell scaffolded (webphone-android v0.1, BUILD GREEN + 16KB-aligned); the two remaining legs live OUTSIDE this repo` · **Priority:** High · **Effort:** M (each leg) · **Preflight 2026-11-08:** the android repo is QUIET (clean tree, last commit 11-05, 2 commits/7d — half the KMP gate met, so the spike STAYS deferred; the go/no-go note + the first-device-train checklist: [docs/planning/2026-11-08_native-app-preflight.md](docs/planning/2026-11-08_native-app-preflight.md))

- **Stack leg (nix-international-telephony) — LANDED 2026-11-08:** the FS dialplan now POSTs the ring facts (`{owner, from, call_id, state: ring|end}`) to the `ringhook.py` loopback shim, which Bearer-signs the forward to `webphone:/hooks/ring` (`services.telephony.ringhook.*`; dialplan arms only when enabled — off = byte-identical; eval arm + 7-spec unittest). REMAINS: the end-to-end ring proof (needs a push device registered + the shim enabled in a VM or the live host) and the ring-group-path ruling (§g-1). The seam is no longer inert stack-side; it is OFF by default until an deployment sets `ringhook.enable`.
- **Shell leg (webphone-android):** first device train — exercise the SIP UA against the live WSS gateway (REGISTER/INVITE/BYE/DTMF/hold + incoming INVITE + REFER/NOTIFY are implemented but UNTESTED against FreeSWITCH), compose the real CallStyle notification (v0.1 posts the FSI heads-up), and the origin-picker settings UI (App.origin is a constant today). The `/api/session` field-name check LANDED 2026-11-10: the wire-contract sync train fixed the android `resumeSession` drift (it read `sip_domain`/`sip_password`/`websocket_url`, keys the server never sends — REGISTER ran on empty credentials) and now pins both sessionIdentity arms + the push payloads + the registration DTO via byte-pinned fixtures (`docs/contracts/wire/` here, vendored + decoded by `WireContractTest` there; re-vendor ritual in the release runbook).

**Evidence:** decision doc `docs/planning/2026-10-23_16-13_native-app-platform-decision.md` (status: DECIDED + SHIPPING); `~/projects/webphone-android` README honesty markers; `internal/push` + `internal/server/hooks/ring_test.go` + `internal/server/push_api_test.go` for the shipped server contract.

### Trunk truth + v2.13.0 release train — open rows (2026-11-10 harvest)

**Status:** 🔴 the rows below are the OPEN tail of the 19:14 report's §f (the satisfied half is struck in the report itself) · **Priority:** see each row · **Effort:** S each unless noted

- **OWNER legs (a sitting, not a script):** A3.4 — send the assembled Telnyx reply into ticket #832080 (paste-ready at pbx-artmann `docs/evidence/2026-11-10-trunk-siptrace/FINDINGS.md`, attach the capture, reply INSIDE the thread); C3.2 — one real inbound mobile call to the DID (closes the six-week zero-inbound ruling only when a `context=public` CDR lands); E3 — pick the `reports.weekly_talk_budget` number and set it in the host config; E5.2–E5.4 — hikaru's passkey one-time link + enroll + the Super Admin 3-surface check; E6 — the first real outbound fax (owner picks the destination, watch webhooks → delivered); row-33/34/35 confirmations — listen to the `pifo42h1` recording once, say what 9100 is, decide whether internal test destinations get contact-store names.
- **R-URI `+` dialplan train (8):** if Telnyx engineering confirms the leading-`+` R-URI question, the dialplan fix is OURS — same-day train, `trunk-lift-watch` watches for the answer.
- **C5 lift day (15):** probe rc=3 twice → capture the LIFTED wire beside the screened one (re-run `trunk-debug-matrix.sh` with `PBX_MATRIX_KEEP=1` into a durable path — the 2026-11-10 /tmp cell logs rotted) → first real PSTN dial + CDR + recording → inbound green → strike `trunk-lift-watch` with the evidence lines.
- **Watcher fire-drill (13):** deliberately trip one alert class (canary against a deliberately-wrong host in a scratch run) to prove the GitHub-issue filing + suppression path works inside the systemd user environment — the alert leg has never fired in earnest.
- **api-dial tripwire (14): FIRED 2026-11-18** — the revisit date passed with the trunk still screened: the dev-box watcher is DEGRADED (pbx-artmann issues #45/#46 open — ssh to pbx.artmann.tech failing since 11-15, so trunk-lift-watch cannot even probe) and no Telnyx answer landed on #832080. Per the memo's own logic the recommendation flips DEFER → GO (wire the bridge), BUT the decision is spend-bearing (Telnyx per-minute from the +1 DID) and the newer pbx-artmann plan (`docs/planning/2026-11-15_07-17_SUPERB-full-board-pareto-v2.md` N6) routes it to OWNER+ASST — the wiring is a cross-repo train (bridge endpoint + island labeling + caller-id honesty) that starts at the owner sitting, not autonomously. Memo: pbx-artmann `docs/planning/2026-11-10_17-30_api-dial-stopgap-decision-memo.md`.
- **Release hygiene on a quiet host (22/30/31):** owner call on `.buildflow.yml`'s stale baseline file (157 accepted entries match nothing — delete or refresh deliberately); re-run `buildflow timings --regressions` on a quiet host before rebaselining the +200% race-step timing; correlate the one SQLITE_BUSY warning from attempt 2's tail if it recurs.
- ~~**lychee redirect hints (32):**~~ partially — 0 errors at today's run (579 OK, the 5-vs-0 delta reconciles as green); the 3 redirecting URLs are UNNAMED by lychee 0.24.2 in every local output mode (-v/-vv/json/detailed carry only the count — an upstream display gap worth filing, owner-gated); no URL guessing

### 2026-11-10 report-archive routes (harvested 2026-12-26 from the 16-03, 19-14 and 23-44 reports — the cross-repo open tails)

- **pstn-denied-surface** (repo: pbx-artmann): the spoken denial-reason line at the next dialplan touch — memo docs/planning/2026-11-10_17-30_swiss-inbound-and-pstn-denied-memos.md; the 2026-11-30 gateway-password rewrite landed without it; no `pstn_denied` handling anywhere in webphone `internal/`
- **inbound-health-ruling** (repo: pbx-artmann): owner ruling on six weeks of zero inbound CDR rows — coin `inbound-health-ruling` in pbx-artmann TODO_LIST
- **stopgap-tripwire-decision** (repo: pbx-artmann): api-dial stopgap defer-until-fix vs promote now; its 2026-11-17 tripwire FIRED 2026-11-18 — see the trunk section's api-dial tripwire row above
- **swiss-did-reqgroup** (repo: pbx-artmann): order the CH 0800 via advanced order with the DE papers, or drop the Swiss presence ask; memo docs/planning/2026-11-10_17-30_swiss-inbound-and-pstn-denied-memos.md
- **buildflow-binary-refresh** (repo: BuildFlow): decide the binary lifecycle (assistant-routine reinstall vs owner cadence); installed e23ff3d4 vs a moving HEAD; the deliberate-non-fix record lives only in docs/status/2026-11-10_23-44
- lychee-redirect-display (owner-gated): recheck newer lychee for local redirect-URL naming, then file the display-gap issue (0.24.2 names none locally)
- synctest-bubble-hazard: lessons.md row — the fax archiver spec boots a cqrs projection host inside synctest.Test; a real-timer loop hangs the bubble forever (2026-11-11 15-18 §e)
- nix-build-verify-stat: triage and own the chronic nix-build-verify failure stat (86% at the 2026-11-05 read; the 2026-12-26 starvation run re-flagged it — gates serially on a quiet host)

### Release-green + B5-staged — open rows (2026-11-11 harvest)

- ~~**Answer the 00-45 report's §g Q1–Q3:** (1) B5 prod-switch authority + timing, (2) main's treefmt red — heal over the other session's refactor files or let them self-heal, (3) the E3 budget number.~~ → PARTLY MOOT (T06 2026-11-24): Q1 answered by events — B5 executed 2026-11-22 (v2.15.0 live @ `75913f1a`); Q2 struck below (CI green verified 2026-11-14). Q3 (the E3 budget number) stays OPEN for the owner pack.
  ~~- **Verify webphone CI green on the treefmt-healed tip:** the daemon-swept refactor files owe a formatter pass; main sat red across four consecutive tips (`a3832e4a` → `346cad88`), treefmt-check failing on gofmt alignment around `cqrs-lint:ignore` comments.~~ → GREEN — `8f3520bb` ci-verdict rc=0 (verified 2026-11-14 morning) and the 2026-11-14/15 pushes (`26014b9b`, `375fe473`, `5bd34dc0`) landed on a treefmt-clean tree (nix fmt 0-changed before every push).
- ~~**Post-switch verification battery** once B5 executes: prod `/version` = `v2.13.0`, journal quiet (no unknown-config-key WARNs), `ui-capture --track` Reports causes subline + voicemail honest-toast verdict on real data, pbx-artmann deploy-ledger row.~~ → SUPERSEDED (T06 2026-11-24): B5 executed as v2.15.0 (activation 2026-11-22; verify-live 97/0/10/12; the deploy ledger + closure stamp landed `a4efbfc3` 2026-11-24); the ui-track-on-real-data arm rides T24's owner capture window.
- ~~**Release-log archival:** the `/tmp/release-2.13.0-{5..11}.log` evidence was LOST to a tmpfiles purge before it reached the docs evidence home — row 32's rot warning materialized. The runbook addition below is the fix; the raw logs are unrecoverable (the verdicts live in the CHANGELOG + the status docs).~~ → done — release-runbook.md § "Train-hygiene rules from the v2.13.0 seven-attempt war" carries the logs-home-at-creation rule (F60; raw logs stay out of git, verdict tails go into the filing report).
- **aarch64 toplevel ruling:** the `pbx-aarch64` toplevel is EVAL-proven (it evaluated and reached building) but its full build is QEMU-bound on `stalwart` (a Rust mail server compiled from source for aarch64 — hours, silent). Prod is x86_64. Revisit only with an aarch64 host, or via a remote aarch64 builder.
- ~~**Runbook additions:** `--check`-mode docs battery as the pre-push verdict (the mutating battery hid the rule-F glue that red-ed CI); verify the HEAD sha is unchanged in the same call as the push (the daemon swept 28 files between verify and push); archive one gate-clean report in the same push that files a new one; copy release attempt logs into the evidence home AT attempt completion — never "later" (tmpfiles purges faster than a session idles).~~ → done 2026-11-11 — all four landed as release-runbook.md § "Train-hygiene rules from the v2.13.0 seven-attempt war" (check-mode pre-push, HEAD-assert-in-push-call, archive-when-filing, logs-home-at-creation), plus the entangled-red-train rule the day surfaced
- **18-08 report drain train** — the 18-08 leg itself is ARCHIVED (the 2026-10-23 18-08 report sits under docs/status/archived/; `docs/status/INDEX.md` records "the 18-08 drain executing — ten reports archived gates-first" in the 2026-11-21 23-30 drain report). Its origin: before the 45-day cadence age threshold (~2026-12-07) there were 102 bare rows across 13 tables, zero adjudication — then the oldest live report. PROGRESS 2026-11-21 (whole-list evening session): the drain is EXECUTING — the entire 2026-11-08 cluster (7 reports: 08-15, 12-55, 15-48, 16-25, 17-19, 17-22, 21-48) plus three 2026-11-10 reports (15-57 android-wire, 17-03 voicemail, 19-14 reports-tab) archived gates-first, ~510 rows adjudicated with evidence (done-at hashes, routed-to-TODO arrows, NOT-DO/won't-implement rulings with reopen triggers); live corpus 55 → 45; RE-COUNTED 2026-12-05: 69 unarchived reports. PROGRESS 2026-12-26/27 (the nixpkgs-fallout repair train): the two big 2026-11-10 reports (16-03 trunk-screened 38 rows, 19-14 trunk-wire 27 rows) + the 23-44 buildflow triage (20 rows) + the five 2026-11-11 reports (~117 rows) archived gates-first — 222 rows adjudicated inline (done-at citations, routed arrows to TODO rows incl. four new cross-repo rows with repo: tags, NOT-DO supersessions); cadence back inside its pins (67/76, oldest 45d = the pin). LESSON (repair-partial + per-cell): status-items' whole-line strikes in TABLES do NOT survive dprint — the fmt pass mangles them into | ~~ | partials and strips verdicts (the whole annotated tranche had to be restored from HEAD and re-written per-cell with `repair`); RESTORATION ORDER: HEAD first, re-annotate, re-verify. REMAINS: the 2026-11-12 cluster onward (67 live reports, 8 at the 45d edge); drive with `scripts/status-predrain.sh` (the per-report recipe: read §a-§g, batched evidence greps, per-cell `repair` spec — check-rows --strict + bare-rows rc-gated BEFORE git mv, tranche commits + INDEX regen).
- ~~**cadence-candidates script:** turn the archive-candidate scan (check-rows + bare-rows over every live report, oldest-first CLEAN list) into `scripts/cadence-candidates.sh`.~~ → done 2026-11-11 — script landed; first run: 9 clean candidates / 57 dirty (INDEX.md excluded); builds the session-fresh annotate tool into /tmp/annotool when missing
- ~~**Runbook additions (dup):** `--check`-mode docs battery as the pre-push verdict (the mutating battery hid the rule-F glue that red-ed CI); verify the HEAD sha is unchanged in the same call as the push (the daemon swept 28 files between verify and push); archive one gate-clean report in the same push that files a new one.~~ → done 2026-11-11 — duplicate of the row above; the canonical row carries the verdict
- ~~**erraudit tier re-measure** (overdue since 2026-11-05): tier 1 exit 0, tier 2 must stay 0.~~ → done 2026-11-11 — BuildFlow erraudit step 1/1 green (RC=0, detect 3.2s); the raw CLI's 119 unconfigured findings are the bypass-suppression class, not tree regressions; next calendar due 2026-12-08
- ~~**Red-main watcher visibility:** no tracker issue visible through four red tips — verify the LIST-API title-dedup still matches when every sweep changes the commit subject. UPDATE 2026-11-11: the 09:47 island-js red (tip `9b47bc78`, fixed only inside another session's unpushed train) has NO tracker issue either, 4h+ red — the watcher's red-detection needs a live look, not just the title-dedup theory.~~ → done 2026-11-11 — the live look FOUND the defect the theory missed, two layers deep: (1) the dedup lane rode `gh issue list --search` (the lagging search index — the exact 2026-11-04 class), and (2) `--label ci-red --limit 1` picked ANY ci-red issue — six open daemon-audit flags share that label BY DESIGN, so the next red-main would have commented its evidence onto a daemon-audit flag and then spammed it every 15 min (CREATE was unreachable). Fixed: `red_main_issues()` = LIST api over ci-red filtered by the `red-main run` title prefix (daemon-audit's exact-title dedup untouched — its own lane already used the LIST api); decide() core unchanged; self-test 11/11 with a lane-fixture case; live dry-run answers CREATE against the real red tip (run 43027836672, the sibling train's art-dupl leg) — correct on both inputs.
- [ ] **release.sh pure-function test harness** (09-25 hardening report row 29, Low): extract `load_gate` and the version extractor into sourced pure functions and pin them with a tiny bash test — the guard exists, no automated test does (docs-health v11 harvest: 2026-09-25_05-08_hardening-catches-under-binfmt-hostage.md L229)

### 18-08 report drain harvest — open rows (2026-11-11, the archive-drain routes)

~~- **Flight-recorder + metrics hardening cluster** (routed from the 18-08 report's f26/f38/f39/f40/f41/f42/f47/f49, e6/e8/e10): trace observation vs the `/metrics` exclusion alignment; a NixOS-module declared surface for the env-only recorder; a rate limit on `/internal/flightrecorder`; a snapshots-taken metric (count + bytes); a startup log line when the recorder is on; disk-aware `maxBytes`; an arch test pinning `h.notFound` as the only HTML-router 404 writer; a quarterly re-rule of the remaining `http.NotFound` sites; the `ResponseRecorder` sendfile cost on downloads; an IPv6-loopback (`::1`) pinned case; the route-family test's say-so where it lives.~~ → adjudicated 2026-11-14 (docs/planning/2026-11-14_t22-obs-cluster-audit.md): 6 of 11 legs landed — the module's `debug.flightrecorder.enable` env surface (f38, module-check `flightrecorder-env`), the `traceLimiter` 4/min burst 2 fence on `/internal/flightrecorder` (f39), the `webphone_flightrecorder_snapshots_total{outcome}` + snapshot-bytes counters rendered only when the seam is on (f40), the boot Info line naming dir + capture policy (f41), the 1 GiB `diskHasRoom` Statfs floor composing into trigger and manual snapshot paths (f42), and the route-family test's say-so comment (e10). The five open legs keep their own rows below.
~~- **Traces-in-backup ruling (owner)** (routed from f22/f23, d4, g1): should `<dataDir>/traces` ride the backup set or be excluded from the module's backup unit + documented. The 2026-11-09 journal swap moved the db backup set to system.db; the traces directory question was left unanswered by it.~~ → ANSWERED 2026-11-13 — traces RIDE the whole-data-dir backup tar (count-bounded, size-unbounded; scripts/webphone-backup-drill.py and docs/lessons.md carry the ruling). Obsolete, not scheduled.
~~- **Observability docs rows** (routed from f32/f33, c5): FEATURES.md owes the `/metrics` histogram wording (the row still says "build info, uptime, table counts") and flight-recorder rows; ROADMAP.md owes an observability-depth entry. Grep-verified absent 2026-11-11.~~ → done 2026-11-14 — FEATURES.md carries the histogram wording + flight-recorder rows (FEATURES.md ~202-203) and ROADMAP.md the observability-depth entry (~24-28). Verified by the T22 cluster audit.

- ~~**Lessons candidates** (routed from f35, e3, e4): the "plan says X, the code pins Y — amend the plan in the same turn" lesson; the "check the backup/test-path consequence of every new on-disk artifact under dataDir" process lesson; the phase-gate `-race` lesson (run `go test -race ./<touched-pkg>/` at every task commit, not only at train end — docs/status/2026-10-27_13-56 §e1, where a timing-dependent fan-out spec survived ~12 h); the synchronize-before-assert + fixture-first craft lessons (same report §e2/§e4). Grep-verified absent from docs/lessons.md 2026-11-11; the daemon-attribution lesson (f34) ALREADY landed (lessons line ~1062) and is not part of this row.~~ → done 2026-11-21 (whole-list session) — two of the four already lived in lessons.md (plan-vs-pin 2026-11-13, dataDir-artifact-backup-adjudication 2026-11-13); the two missing ones landed: § phase gate runs `-race` per task commit (2026-10-27 §e1) and § synchronize-before-assert / fixtures-before-parsers (§e2/§e4).
- ~~**Trace observation vs the `/metrics` exclusion alignment** (T22 open leg f26): `TraceMiddleware` observes every request including `/metrics` self-scrapes while only the latency histogram excludes them — rule it: skip `/metrics` in the trace middleware or strike wont-implement (a fast 200 scrape can never fire the 2s/5xx trigger, so the observation is dead weight at most); it needs a recorded verdict, not silence.~~ → done 2026-11-21 (whole-list session) — ALIGNED, not wont-implement: `TraceMiddleware` skips /metrics self-scrapes exactly like the latency histogram (pinned by `TestTraceMiddlewareSkipsMetricsScrapes`); a skipped scrape also skips the ResponseRecorder wrap. The two observers share one exclusion; the dead-weight observation is gone.
- ~~**Arch test: `h.notFound` the only HTML-router 404 writer** (T22 open leg f47): one arch test asserting every HTML-router miss routes through `h.notFound` (the rule currently lives only in prose at notfound.go/actions.go; the route-family test covers known families, not new ones).~~ → done 2026-11-21 (whole-list session) — `TestHTMLRouterFortyFoursRouteThroughTheStyledHome` (internal/arch/notfoundhome_test.go): the registration files (server.go/pages.go) must carry zero bare `http.NotFound(` and the protected catch-all must register on `h.notFoundPage`; actions.go's two stream-lane sites stay in the terse-answer doctrine's quarterly re-rule row (byte-stream lanes, not HTML misses).
- **Quarterly re-rule of the remaining `http.NotFound` sites** (T22 open leg f49): ~16 sites remain, all JSON/machine lanes by design (`api/contacts_api.go`, `api/transcribe.go`, `api/transcripts_api.go`, `api/latency_api.go`, `api/push_api.go`, `hooks/webhooks.go`, `actions.go`, `auth/sso_api.go`, `platform/assets.go`, `platform/internal_directory.go`) — standing cadence row to re-enumerate and re-rule them quarterly. RE-ENUMERATED 2026-12-05: 21 non-test `http.NotFound` sites across 12 files — the ten above (actions.go now 4) plus two files outside the old list: `internal/server/auth/sso_handoff.go` (2) and `internal/server/platform/endpoints.go` (1), both also machine lanes.
- **`ResponseRecorder` sendfile cost on downloads** (T22 open leg e6): `httputil@v1.8.0`'s recorder forwards Flusher/Hijacker but not `ReaderFrom` (RE-CHECKED 2026-12-05 at the go.mod pin v1.9.0: its recorder.go forwards Flush/Hijack/Push, still no `ReadFrom`), so downloads ride `io.Copy` under the always-on latency wrapper; owner-gated measure-or-wont-implement (the fix would be a `ReadFrom` forward upstream, not a webphone fork).
- ~~**IPv6-loopback (`::1`) pinned case** (T22 open leg e8): one pinned case with `RemoteAddr = "[::1]:x"` through `machineSurface` — the positive loopback path is only ever exercised on implicit 127.0.0.1 today; `loopbackPeer`'s `net.IP.IsLoopback` handles `::1` but no test proves it.~~ → done 2026-11-21 (whole-list session) — `TestMachineSurfaceAcceptsIPv6Loopback` (internal/server/platform/internal_directory_test.go): [::1] and 127.0.0.1 both read as loopback peers through `loopbackPeer`, a remote address does not.
- ~~**go-appkit report refresh trigger fired** (routed from f37): the report's flight-recorder fact says "indirect dep"; the seam is a DIRECT dep since the 2026-10-23 train (AGENTS flight-recorder bullet). Re-scoring rides the report's own refresh trigger, not a re-litigation.~~ → done 2026-12-05 — `docs/review/libs/go-appkit.md` RE-RULED 2026-11-12 + re-verified 2026-11-22 and 2026-12-03 (NO-GO stands); it records go-flightrecorder v0.2.1 as a CONSUMED direct dep; no "indirect dep" text remains.
- ~~**Cadence drain continuation + ratchet re-measure** (the 2026-11-11 13-54 report's §f): re-measure the annotate_max pin at the next sweep (the 18-08 + two-candidate archives moved corpus counts; ratchets move DOWN only, so a lower measured count is the expected direction); drain-train the next-oldest DIRTY candidates from `scripts/cadence-candidates.sh` output before their 45-day age thresholds; decide heal-or-wait for the active login-page train's docs-gate reds (the 12-31 report's missing §f + dprint format) if that session idles. That train LANDED 2026-11-11: the island suite (330/330) + smoke pins (54/54) healed, the art-dupl templ clones dissolved at the sites (baseline untouched, registry sweep log appended), and the fold shipped in 2.14.0.~~ → DEDUPED (T06 2026-11-24): the drain has ONE home — the "18-08 report drain train" row (T18/T26 carry the execution; the ratchet re-measure rides their close); the heal-or-wait arm landed 2026-11-11 (evidence in the struck text).

### cqrs-lint triage follow-ups — open rows (2026-11-11 harvest, the 01-58 report's §f)

- **File the suppression state-machine draft upstream** (`~/projects/BuildFlow/docs/drafts/cqrs-lint-suppression-block-comment-state-machine.md`; owner review tick first) — and the **D005 draft** beside it (same gate, older).
- **Track the upstream `/*` lexer fix** — RE-CHECKED 2026-12-05: the actions.go hedge comment no longer exists (no `/*` in `internal/server/actions.go`; the prose was reworded per the AGENTS.md landmine rule) and the fix has NOT shipped (the BuildFlow repo has no lexer commit). Watch: on the next cqrs-lint/BuildFlow bump, check whether the block-comment state-machine fix shipped before re-allowing `/*` in `//` prose; until then any directive below a one-`/*` line comment in the six swept files is dead on arrival.
- **Confirm the enroll.go S001 heuristic change upstream** (the wirefixtures twin still fires — intentional change or drift?).
  ~~- **Train-specific decay pass: `erraudit nolint-audit`** after the C007/At-command train (the calendar's quarterly re-measure is separate, next due 2026-12-08).~~ → done 2026-11-15 — `erraudit nolint-audit`: 69 directives, 69 needed, 0 stale (no decay since C007); calendar intact (next tier re-measure 2026-12-08); bonus tier scan today: `erraudit check --max --no-suppress` = 0 violations.
- ~~**Pin the D014 tags with a replay test**~~ → done 2026-11-11 — `internal/cqrs/tombstone_wire_test.go`: untagged old-shape witnesses replay through `DecodePayloadAuto` and must re-encode byte-identically; JSON wire keys pinned to the Go field names with byte goldens; MUTATION-PROVEN (a planted `json:"reason"` drift fails both legs)
- ~~**`cqrs-lint scorecard` before/after** and **`cqrs-lint doctor` render check**~~ → done 2026-11-11 — scorecard: adoption 11/36 relevant modules (30%, Grade Sparse) and the score counts MODULE adoption, so the 11 disabled LINT rules could not distort it; doctor renders all 11 disable-reasons (217 rules total, 206 active, 11 disabled, each `why` verbatim)
- ~~**Write the triage decision table**; move three lessons~~ → done 2026-11-11 — the 4-way table (config-disable / directive / keep-visible / fix) is the standing rule beside the CHANGELOG bar in AGENTS (cites the 00-36 report); docs/lessons.md § Tooling traps gains the result-cache war story, the scoped-verifier near-miss, and the vendorHash-tail red (CI's own-hash repair)
- ~~**Pin the B007 ruling**; consider feeding the stream-vocab vars to the catalog (B010)~~ → done/ruled 2026-11-11 — the ruling comment sits at server.New's registration block (explicit rows ARE the route table); B010 DECLINED: the catalog's scope is the four SSE seam events by ruling (nothing fabricates a CQRS write model into the federation), the stream vocab is the internal write model, and the seam events do not map 1:1 onto streams
- **Owner decisions pending**: cqrs-lint gating posture (answer or TODO row), C044 prefixed-key permanence (answer or priced TODO row), BuildFlow rebuild + reinstall (freshness only), dprint-remote-plugins advisory, `buildflow format` fingerprint drift, test-race +202% on a quiet host.
- [ ] **cqrs-lint E023 owner call** (00-40 §f 23): keep visible or move to `rules.disable` with the D2 ruling as reason.
- ~~**Cosmetic**: the AGENTS.md erraudit bullet's stale inline "next 2026-11-05" date~~ → done 2026-11-11 — the bullet now defers to the watch calendar (next 2026-12-08, last measured 2026-11-08)

### Full-code-review open rows (2026-11-11 harvest, the 18-23 report's verified findings)

- ~~**Hold/resume must settle on the re-INVITE verdict, not the send**~~ → done 2026-11-12 — `sipverdict.js` (`inviteVerdict`) wraps the re-INVITE in a requestDelegate whose onAccept/onReject settle the promise; `holdSession` (calls.js:117) commits only the far-end verdict (accepted/rejected/send-failed/timeout, 30s cap) and failed toggles return the SETTLED prior state. The verdict-arm UI pins landed the same day (`hold-verdicts.test.mjs`: TIMEOUT arm under mock timers, refused arm, settled-truth restoration + en/de copy pinned verbatim; island suite 336/336).
- ~~**Detach the /hooks/ring fan-out from the request**~~ → done 2026-11-12 — `push.Fanout.Fan(ctx, owner, fact)` (push.go:197) is the ONE delivery policy (WithoutCancel detach + 15s budget + prune-on-unregistered); the ring hook hands off at `internal/server/hooks/ring.go:58` and answers 202 without waiting on transports (pinned by `TestHookRingFansOutToRegisteredDevices`).
- ~~**Probe the concurrent first-sight thread-split race**~~ → probed 2026-11-12, **NOT REPRODUCIBLE — no guard needed** — `TestConcurrentFirstSightYieldsOneThread` (internal/messaging/raceprobe_test.go, race-detector clean): two barrier-started Receives for one unseen remote both miss FindThread's projection scan, but both appends target the SAME journal stream (ThreadStreamKey = owner|network|remote, threads.go:33), the first adopter wins the thread identity, and the decider's `cqrs.thread_identity` rejection (threads.go:103) refuses the loser. Exactly one thread exists after the race; the loser's append fails `store.message_append` and is recovered by re-delivery (the retried Receive resolves the winner's thread, unread counts both) — the webhook lane's provider retry / the receiver loops' retry ladder own that. No uniqueness guard to add. ~~REOPENED 2026-11-12 by #249: the single-run probe missed the repetition class — `-count>1` and full-suite parallelism red the final assertion ("unread 3", pre-existing at `b1b01b87`); the await-poll-vs-semantics decision is parked with the file-size split train residue row above.~~ → CLOSED 2026-11-13 (#249) — decision: await-poll, not semantics: the probe's exact-count `svc.Threads` reads raced the async projection fold; `awaitThreadFold` polls to convergence (5s deadline, the `awaitTranscriptCount` pattern) and both reads route through it. Pre-fix reproduction at current HEAD: NONE (`-count=20`, `-count=10 -race`, package `-count=2` all green — the ladder retirement shifted the fold timing since the b1b01b87 observations); post-fix gauntlet green again. Never red CI (no ledger row — local-repetition class only). Hardened again 2026-11-14 — the probe's remaining premise ("BOTH lanes miss the scan") is itself an unguaranteed interleaving: under `buildflow`'s `-shuffle` go runs, the projection fold can land BETWEEN the two FindThread scans, the second lane then RESOLVES the first lane's thread and appends to it (zero refusals, "unread 2" at the first await), and the probe red on a correct system (1 of 3 shuffled full-suite runs, `internal/messaging`). Fix: the probe now asserts the interleaving-independent invariant — ONE thread carrying exactly `len(winners)` messages, refusal-family pinned only when a loser exists, re-delivery recovery + final count both derived from `len(winners)`; 12× `-race -shuffle` + shuffled full-suite green (fe7f5a0b).
- ~~**Compensating blob delete on persist failure**~~ → landed 2026-11-12 (cheap half) — both messaging lanes (Send/Receive save loops, incl. the mid-loop save failure) and both fax lanes (Send/Receive spool) now remove every saved blob when the persist fails (`rollbackSaved`/`unspool`, best-effort — the persist error stays the verdict); pinned by `TestFailed{Send,Receive}LeavesNoOrphaned{Blobs,Spool}` in both packages. **Owner question stands:** the crash window (file durable, row lost, process dies before compensation) still orphans files — an orphan sweep decision rides the owner-calls batch.

### SUPERB deepening plan — remaining trains (2026-11-12; plan + evidence: docs/planning/2026-11-12_05-25_SUPERB-deepening-and-integrity-plan.md)

T01–T16 are done (strikes live in the plan file + the 2026-11-12 status reports); T17–T23 landed the same day:

1. ~~**T17** — admin CDR party fallback over `views.CDREntry` (F48)~~ → done 2026-11-12 — `cdrParty` (name → number → unknown) leads the admin row; the CDROff/Failed/None ladder is pinned by a structural view test (`e897efe8`).
2. ~~**T18 receiver hardening** (F49–F52)~~ → done 2026-11-12 — matrix answerCap 16 MiB + `matrix.too_large` verdict; poisoned-cursor (400 M_UNKNOWN) + oversized arms self-heal via `resetCursor` with receiver tests; FCM drops the cached grant on 401/403 (cache test); CRM read/context capped 1 MiB via `io.LimitReader` with `crm.too_large` at both sites (family pins + registry rows landed in the same commit set; tail `d15dcc89`).
3. ~~**T19** — postcall.js extraction (F53)~~ → done 2026-11-12 — the ended-reason/note/disposition/AI-draft family moved to `postcall.js` (calls.js 2 025 → 1 693; q850CauseOf's one home moved with it); three specs re-pointed; closure pin + island 336/336 + tsc green (`e5fcccfc`; one dead import caught by island-lint and removed — lesson: run the flake lint gate before pushing island moves).
4. ~~**T20** — glyph→SVG sweep (F54)~~ → done 2026-11-12 — redial/save/call/remove carry the island's `wp-icon` SVG vocabulary (`b1b01b87`); the shell's pinned "✕ Close" label and the OS-notification titles stay deliberately out of scope.
5. ~~**T21** — owner-calls prep doc (F55/F62)~~ → done 2026-11-12 — Q7–Q17 fill the owner batch's stub section with evidence links + defaults (`e9dfc02e`); F62's posture verification: 1 brandid-lint displacement fixed, #48 + ASR gates confirmed still owner-held.
6. ~~**T22** — erraudit nolint-audit + calendar sweep (F56/F61)~~ → done 2026-11-12 — `erraudit nolint-audit`: 69 directives, 69 needed, 0 stale (the carve trains moved none into decay); the calendar's dated obligations (erraudit/buildflow re-measure 2026-12-08, docs-gates cadence 65/45d) re-verified true.
7. ~~**T23** — cqrs-lint upstream drafts (F57)~~ → verified complete 2026-11-12 — both drafts already exist in BuildFlow `docs/drafts/` (suppression block-comment state machine + D005 first-token misattribution), each with released-binary repro evidence; the owner tick gates the filing.
8. **T24 release tails** (F58–F60) — PARTIALLY done 2026-11-12: the cadence gate FORCED the first drain tranche (3 reports archived gates-first, the residue harvested into TODO_LIST; live corpus 67 → 64); F59's FEATURES `/metrics` row now names the latency + beacon vocabulary (the traces-backup half is owner Q13); F60's release-log POLICY landed in the runbook (raw logs stay out of git; verdict tails go into the filing report). ~~REMAINS: the full 18-08 archived-corpus drain (the annotate pin 260's way back DOWN) before the ~2026-12-07 cadence window.~~ → deduped (T06 2026-11-24): the drain's ONE home is the 18-08 report drain train row (T18/T26 carry it).
9. ~~**Island small-hardening residue** (harvested from the 05-22 trains report): note-textarea bytes-vs-chars cap alignment for multibyte; login-page.js localStorage try/catch; dial-form double-submit guard; `htmx.ajax` unhandled-rejection catches in restoreLastTab/live-context paths.~~ → done 2026-11-13 — all four: the note cap aligns at the SERVER (rune count = the wire doc's "chars" and the editors' maxLength; multibyte 4000-accept/4001-reject pins in `TestCallNoteGuards`); login-page.js + i18n.js storage accesses degrade under blocked site data (throwing-storage specs); the dial form's pending flag kills the double-INVITE race (double-submit spec, one consult under a hung gate); restoreLastTab catches → throttled toast, live-context catches → doctrine-silent empty slot (rejection specs assert no unhandled rejections). Island suite 340/340, tsc + island-lint green.

### Gate-setup hardening residue (2026-11-12 five-scoped-run triage — plan: docs/planning/2026-11-12_16-14_SUPERB-gate-setup-hardening.md; status report: docs/status/2026-11-12_15-57_five-scoped-buildflow-triage.md)

1. ~~**Canonical bandit runner**~~ → done 2026-11-13 — `python312Packages.bandit` rides the devshell (locked-nixpkgs pin; 1.9.4 = BuildFlow's runner); fresh full-tree scan green: 0 issues, only the decided-dead B105 nosec furniture warnings (row 4's verify-only class).
2. ~~**`buildflow format` in a quiet window**~~ → done 2026-11-13 — format lane + full battery re-ran green on the quiet tree (23/23, findings gate green); ROOT CAUSE found and fixed UPSTREAM: the drift check returned early without persisting, so a stale record warned forever (webphone's sat frozen 2026-10-23 → three weeks of re-warns) — BuildFlow fix landed `c3eaec3a7` (one-shot semantics, test-pinned; doctor suite green); webphone-side store re-baselined (13 lanes @ templ v0.3.1100, zero warns on re-run). The `~/.nix-profile` buildflow (7e4ca72) picks the fix up at its next fleet profile rebuild.
3. ~~**templ-fmt devshell pin alignment**~~ → done 2026-11-13 — both devshells now carry a source-built templ at go.mod's exact version (`config.packages.templ` in nix/packages.nix, buildGoModule rev v0.3.1100, nixpkgs' lagging 0.3.1020 retired from the shells); `templ generate` with the new pin produced ZERO delta, proving the committed codegen already matches; format gate green (`5186a657`).
4. **Stale `# nosec B105` audit (verify-only, decided)** — bandit warns "nosec encountered, but no failed test" at `render-diff.py:76,77,78,146` + `webphone-smoke.py:1771–1778`; deleting documented suppressions to silence cosmetic warnings is churn (the upstream `-f json` lane removes the whole furniture class anyway) — re-check only when touching those lines. Evidence: BuildFlow bandit stdout, 2026-11-12 runs.
5. ~~**File the bandit upstream ask (owner-tick gated)**~~ → done 2026-11-21 (pareto T26) — filed as LarsArtmann/BuildFlow#113 (banner unchecked for owner review; verify gates + voice checker green; the 2026-11-12 reobservation's content rode the body). The gate-setup residue's "human act" reading is superseded by the appkit-asks banner precedent the filing follows.
6. ~~**AGENTS.md b5 one-liner (owner call)** — one sentence on the per-site cqrs-lint directive convention in the strong-id bullet (2026-11-11 triage report §b5; the 203/377 line cap has room).~~ → REDUNDANT (T06 2026-11-24): the AGENTS strong-id bullet already names the `//cqrs-lint:ignore(<code>) <reason>` convention and its placement rules (one physical line, last line of the comment group), the linter-finding triage table carries the four-way call, and the 00-36 triage report is cited there.

- ~~**Delete the dead sibling legacy readers** (Medium): `legacy_faxes.go` / `legacy_snippets.go` / `legacy_threads.go` / `legacy_transcripts.go` are the same prod-dead class as the contacts reader deleted in `4fb24b61` — zero production callers, and the retention sweep only deletes legacy threads/messages. One deletion pass + FEATURES/docs sync; KEEP the app-flag helpers (matrix/signal sync cursors live there). Evidence: the death-map correction addendum in `docs/planning/2026-11-09_storage-ladder-retirement.md`.~~ → done (verified at the 2026-11-19 pareto plan, errata E1): the readers are GONE — commit `8d20562a` (2026-11-15) shows `legacy_contacts.go` RENAMED to `appflags.go` (the kept helper half) and `--diff-filter=D` confirms the sibling deletions with it; no `legacy*` source remains under `internal/`. The row sat past-tense for four days.
  ~~- [ ] **Design the §5 export-or-confirm tooling before any DROP window** (Medium): the legacy contacts table DROP (§5, operator-gated migration) would delete rows that NO retention sweep covers — the death-map correction pins this; the migration window needs export-or-confirm tooling first (dump the table, or record explicit owner confirmation per row class). Evidence: `docs/planning/2026-11-09_storage-ladder-retirement.md` correction addendum; contacts-plan follow-up 23.~~ → done 2026-11-14 — design memo docs/planning/2026-11-14_t14-export-or-confirm-design.md: pre-server one-shot `webphone export-legacy -table contacts -format json|csv` (raw read-only sqlite, sha256+count archive) + `-check` row classification by `domain.DigitsOf(phone)` under (owner, …) + the DROP-window checklist (archived dump, per-owner written loss confirmations, new-world ≥ legacy − confirmed-losses).

### 2026-11-14 September-corpus sweep residue (docs-health AUDIT over every live 2026-09 report; harvest ledger in the session log — the sweep report is now docs/status/archived/2026-11-14_11-29_docs-health-september-corpus-sweep.md, and the live 2026-09 report set has since collapsed to zero)

- ~~**pbx-lens: integrate read-only, never merge** (harvested 2026-11-15 from the concurrent session's decision analysis, docs/status/2026-11-15_11-17_pbx-lens-merge-vs-common-data-layer-decision-analysis.md — its open §f asks 2+3): the verdict is do-not-merge (the go-modularize Unix gate fails at gate 2 — webphone has no call model to share; the only real duplicate is the OIDC engine, which is an upstream-extraction ask), integrate READ-ONLY (lens.url deep links, the CRM-seam pattern). Reopen triggers: a second real consumer for a shared call model, or the owner ratifying the one-repo/two-binaries middle path. ~~Companion debt from the same analysis: confirm `usermgmt.db` is covered by the stack/host backup (package/backup-script.nix covers webphone.db/system.db/files only, unverified §d3) and extend backup-script.nix + the restore drill if not — passkey identities and the auth-audit journal are the payload.~~ → done 2026-11-19 — `usermgmt.db` rides BOTH backup branches (guarded-if, package/backup-script.nix), the backup VM test boots WITH passkey and asserts presence + `pragma integrity_check` in the single-snapshot AND dated-snapshot arms, `webphone-module` + both module-output goldens re-pinned green; the sandbox drill keeps its no-identity loopback boot (its restore posture is unchanged — restoring a data dir without an identity layer stays honest).~~ → integration half done 2026-11-21 (whole-list session, T26 executed beyond the note): `lens.url` config (CRM-seam pattern, fail-closed on non-absolute/credential/loopback — the loopback refusal is the browser-facing distinction, `TestLensURLValidation`), CDR uuid decoded through `pbx.CDR` → `views.CDREntry` (the two 'CDR rows carry no call uuid' comments rewritten: the wire carries one, the lens link uses it, the transcript join keeps its own id space), the server-built link (`lensCallURL`, uuid path-escaped — hostile-uuid pinned) rendered as a new-tab anchor on History rows only when both base and uuid exist (`TestHistoryRendersLensDeepLinks`: off-arm byte-parity, escaped hostile uuid, exactly the uuid rows link), README config row added (docpin). REMAINS cross-repo/gated: T12 stack typed option (row above), the Reports→lens-backed spike (owner), the revisit date.
- [ ] **lens: Owner ticks the 5-question register in the plan** (harvested 2026-11-19 from docs/status/archived/2026-11-19_13-37_pbx-lens-plan-review-session-self-audit.md §f item 2): the pbx-lens plan doc's (docs/planning/2026-11-15_15-06_SUPERB-pbx-lens-readonly-integration-and-decision-closeout.md, `## Owner-gated register`) 5-question owner register is unticked — an owner prompt, not agent work.
- ~~**lens T12 — stack repo: typed services.telephony.webphone.lens.url option + eval case** (harvested 2026-11-19 from docs/status/archived/2026-11-19_13-37_pbx-lens-plan-review-session-self-audit.md §f item 15): consuming-stack work (nix-international-telephony), not this repo.~~ → done 2026-11-21 (whole-list session): `services.telephony.webphone.lens.url` (+ `lensContextDays`) typed options in the stack's modules/telephony/options.nix, the off-arm-omitted `lens.url` settings write in web.nix (`lib.optionalAttrs`, byte-identical when unset), and `webphoneLensCheck`/`webphoneLensNegativeCheck` eval arms wired into telephony-eval — verified at stack HEAD `53ab2cc` (pushed), the `telephony-eval` check built green 2026-11-21 03:1x.
- [ ] **lens T23 — Reports-tab-becomes-lens-backed spike** (harvested 2026-11-19 from docs/status/archived/2026-11-19_13-37_pbx-lens-plan-review-session-self-audit.md §f item 27): the future-shape spike; only after the read-only integration lands and proves the link traffic.
- [x] **Implement the §5 export-or-confirm tool** (Medium): ~~a pre-server one-shot in `cmd/webphone` — `webphone export-legacy -table contacts -format json|csv` (raw read-only sqlite SELECT, sha256 + count header, archived per deployment) plus `-check` (classifies legacy rows against the journal projection by digit-string key; in-both / legacy-only / unparseable / new-world totals; nonzero exit while unconfirmed legacy-only rows exist). Gates the §5 DROP per the checklist in docs/planning/2026-11-14_t14-export-or-confirm-design.md (§4 per-owner written confirmations, §5 counts invariant). Contacts first; `-table` extends to the same-class snippets/transcripts.~~ → done 2026-11-20 (pareto T10) — `cmd/webphone/exportlegacy.go`: dump rides a `?_pragma=query_only(1)` handle (inert at any schema version; missing db = zero-row proof of absence), JSON envelope carries count + sha256-over-rows + timestamp (CSV the same as `#` header lines); `-check` boots `cqrs.NewContactsSystem` over system.db (persisted-projection read, quiesced-server posture) and classifies by `domain.DigitsOf` under (owner) — exit nonzero while legacy-only/unparseable rows lack a confirmation-file record (digit-string match, the aggregate's own upsert axis; the trunk-vs-country-code boundary is honored, test-pinned). Pinned by `cmd/webphone/exportlegacy_test.go` (sha self-verification, CSV header, missing-db zero dump, nonzero-exit contract, full-coverage pass, fresh-install clean); error code `webphone.cli.export_legacy` registered (error-contract regen). The §5 DROP window's checklist unchanged — the tool is the gate, not the window.
      ~~- [ ] **Sessions at-rest re-review** (owed by the 2026-09-30 sessions at-rest review in docs/reviews/ — its own trigger is "the next session-storage change", and the `login_email` column plus the identity-layer session rows landed 2026-10-28, after its snapshot): re-verify the at-rest table shape, the sweep-on-read invariants and the residual-risk paragraph against current HEAD; the calendar date 2026-12-30 is the fallback.~~ → done 2026-11-14 — re-review appended to docs/reviews/2026-09-30_sessions-credentials-at-rest-review.md: every 09-30 claim re-verified (table shape + login_email ALTER sqlite.go:29-71, sweep invariants 85-89/129-139), identity-layer rows = ONE birth path with login_email persisted (passkey/OIDC) and NO agent_mode at rest; residual risk LOW, posture accepted unchanged. Next re-review: next session-storage change or 2026-12-30.
      ~~- [ ] **Agent-pill UX trio** (docs/status/archived/2026-10-27_13-56_multicall-agent-ux-train-final-status.md §f25/26/46): per-mode aria/tooltip semantics (off/drafts/after-hours/full are jargon today), pill refresh on `wp:drafts-changed` (another tab can change the mode; the pill goes stale), a keyboard shortcut to cycle the mode.~~ → done 2026-11-15 (plan T03, commit 26014b9b) — shell.js AGENT_MODE_HELP per-mode tooltip/aria (unknown-mode fallback), refreshAgentMode on `wp:drafts-changed` only (the session-opened refresh raced the boot detail — removed), D shortcut + ?-help row; three island specs pin each arm.
- ~~**Notes: note bodies in the transcript search corpus** (same report §f22 residue; the delete/chip/Settings halves are DONE — see the strike below): a note's prose should surface in the transcript search like segment text does; the search corpus builder skips call_notes today.~~ → done 2026-11-21 (whole-list session, T14) — `NotesGate.SearchBodies` (the transcript Search's case-insensitive contains contract, owner-scoped, newest first) + the panels.go note-only join: a query matching only a note body surfaces the call in the History transcript section with an honest "Noted call (no transcript)" label, the note editor carrying the prose, and NO transcript affordances (copy/download/delete are gated on lines existing — a note-only row has no transcript to address); the merged set stays newest-first, the disposition filter keeps ruling the join, and a deleted slot leaves the corpus. Pins: cqrs `TestNoteSearchBodiesJoinsNoteProseIntoTheCorpus` + `TestNoteSearchBodiesDeleteRemovesFromCorpus`, server `TestHistoryQuerySurfacesNoteOnlyCalls`.
  ~~- [ ] **Notes micro-cluster** (same report §f21/22/23/24): explicit note-slot delete API (only an empty-body clear exists today; the 409 remedy names a delete that is not there), a glanceable "noted" chip on History rows, note bodies in the transcript search corpus, Settings visibility for the 2000-cap count.~~ → done 2026-11-15 (plan T02, commit ddce7a24) EXCEPT the search-corpus half (rowed above): DELETE /api/calls/{id}/note (204/404/503, cqrs.note_missing + api.note_delete, delete frees the 2000-cap slot — pressure test pins it), the wp-noted-chip on History rows (en/de), Settings noted-calls row; smoke 13c round-trips PUT/GET/DELETE live.
  ~~- [ ] **Summarize micro-cluster** (same report §f18/33/34/45/47 + the ring_test shape): hide the ended-card Summarize button when ASR is off (no transcript can exist; today the button 404s into an announce); `agentAudit` vocabulary for the summarize producer lane (the api package logs plain warns); pin that a transcript deleted mid-idem-window leaves the key unrecorded (retryability after deletion); error-context.py --self-test + docs/error-contract.md prose for the `push.draft_*` / `readmodels.note_*` / `agent.summarize` verdict-passthrough families; ring_test's fakeTransport records drafts natively instead of mapping them onto Ring; pin the duplicate-replay → no-second-push implication; extract the server test harness (fakeProvider/stubReviewAPI/asrClientFor/recordingTransport) into one helpers file; FCM `SendDraft` wire test (ntfy has one, FCM's draft shape is untested).~~ → done 2026-11-15 (plan T01 commits 48f5b1f7/3fd06ed4 + T04 commit 3fd06ed4): the button gate rides agentEnabled && asrEnabled (island spec pins the failing shape), the producer audits ok/refused/failed with the draft id (duplicate audits nothing), TestSummaryDraftFailedAttemptNeverRecordsIdem + TestSummaryDraftReplayFansNoSecondPush, self-test pins agent.summarize + push.fcm_send + cqrs.note_list_full (67 checks — the push.draft_* codes the row named no longer exist; the fanout wraps under push.transport/push.*_send), error-contract § "The summarize chain's two error lanes", hooks fakeTransport drafts lane, TestFcmSendDraftFullWire, agentharness_test.go is the ONE harness home.
  ~~- [ ] **Smoke boot probes + lychee excludes** (same report §f8/9/15): smoke greps the `window.PBX_CONFIG.agent` flag at boot and round-trips the notes API on a fresh binary; lychee excludes for docs/architecture-understanding/archived + docs/research/archived (the preflight warn).~~ → done 2026-11-15 (plan T05): the agent scenario (6 checks: off ⇒ config.js silent + disabled-seam 404; on ⇒ "agent":true + the route reaches the transcript gate) + smoke 13c notes PUT/GET/DELETE roundtrip (58 passed, 0 failed); lychee excludes already carried the two plan paths — docs/status/archived joined them (the T16 drain's archive dir).
  ~~- [ ] **Typed `settings.textagent.*` module lane** (same report §f36): the summarize chain made the textagent seam first-class; the NixOS module has no typed option for it (raw `settings` only).~~ → done 2026-11-15 (plan T06): package/textagent.nix (`enable`/`url`/`secretFile`, LoadCredential, eval-time both-or-neither + absolute-http(s) mirror + the store-leak guard joins the secretFile), nix/module-check-textagent.nix pins 4 cases (typed render incl. the sanctioned-file secrets pass, fail-closed halves, raw lane untouched, typed/raw conflict); AGENTS options bullet + CHANGELOG line.
  ~~- [ ] **`buildflow -coverpkg` union coverage step** (docs/status/archived/2026-09-18_16-52_tests-and-architecture-status.html §f7; ROADMAP carries the policy question, this row the mechanical half): add the union pass to the buildflow test-coverage step so the reported number is the cross-package one the coverage baseline records by hand each release.~~ → done 2026-11-15 (plan T08) with an upstream caveat: the installed BuildFlow's test-coverage step CANNOT carry -coverpkg (binary verified — argv carries -coverprofile only, no config key reaches it), so the mechanical half landed as the FIRST recorded union run — **75.8%** cross-package at b9fdcaa0, appended as a dated section in docs/reviews/2026-09-20_coverage-baseline.md (views 1.3% direct vs 27.0% in ./... terms is the structural-undershoot proof) — and the knob ask is drafted for the owner (docs/drafts/2026-11-15_buildflow-test-coverage-coverpkg.md); future re-runs run the union command by hand per the doc's rule until BuildFlow grows the key.
  ~~- [ ] **Refresh the architecture-understanding diagrams** (Low): the 2026-09-30 D2/SVG pair predates the storage-ladder retirement, the push/chat-network packages and the server carve — the "16 packages" graph is two platform generations stale vs the ~38-package reality; regenerate via the architecture-visualization skill, keeping the dated-snapshot convention (new files, old ones stay).~~ → done 2026-11-17: a NEW dated pair (`2026-11-17_10-03-webphone-architecture{,-improved}.d2/.svg`, old generations kept) derived from the REAL `go list` import-graph dump (per-package ImportPath vs Imports) — 38 production packages, 146 internal edges (internal/arch stays un drawn: test-only, zero non-test files). Current-state fixes over the 11-11 generation: server/auth + config + httpclient + pbx + web/assets nodes added, views→reports and session→pbx and platform→hooks edges made honest, volatile file-count labels dropped. Improved/target updated for what LANDED since 11-11 (readmodels purity + views typed props are no longer deltas — the edge list proves views imports only domain/readmodels/reports/assets): the ONE live delta left is the server/html carve. INDEX.md row added. d2 v0.9.0 (system path), both renders exit 0.

### SUPERB E2E test-expansion — deferred rows (2026-11-18; plan + evidence: docs/planning/2026-11-18_18-21_SUPERB-e2e-workflow-test-expansion.md)

- [x] **Admin + line-switcher black-box scenario** (plan B19-B27, deliberately not landed): ~~both surfaces require a MAPPED login (`isAdminSession` reads `sess.LoginEmail`; extension logins carry none; `/api/session/switch` 403s them) and no black-box lane can drive WebAuthn ceremonies or a full RS256 OIDC IdP (discovery + PKCE + JWKS) from Python. The Go coverage that exists: TestAdminAttachmentAndFaxDocumentFallback + the admin suite; the missing half is the JOURNEY shape (login → admin view → switch → isolation) which needs either a deterministic WebAuthn stub exposed for the smoke or an OIDC fake with a static RSA keypair the smoke can ship. Reopen trigger: a passkey test seam exposed via config, or the smoke growing a crypto dep.~~ → done 2026-11-20 (pareto T07) — the reopen trigger fired differently: the browser lane IS the deterministic ceremony. `scripts/workflow-e2e.py` drives REAL WebAuthn through chromedriver's virtual authenticator (CTAP2/INTERNAL/resident-key/UV) on a `webphone.test` domain origin (`--host-resolver-rules` + `--unsafely-treat-insecure-origin-as-secure`, rp_origins carrying the real port), seeded by a CLI-minted enroll token (`-enroll-passkey` one-shot under the same config file + journal). J-passkey: enroll → login → whoami names the mapped user; J-admin: nav link, /admin panel, seeded-thread inventory, deep link; J-switch: one option per owned line ("DID · extension"), switch to 1002 → reload lands with whoami on the second line + `#wp-sse-live` resubscribed. Twice-consecutive 40/40 green locally.
- [x] **Dial-gate chip browser journey** (plan E29): ~~the island's placeCall asks `/api/dials` before the INVITE, but the dial form's flow sits behind the SIP island boot a browser harness cannot complete without a PBX websocket. Reopen when the workflow harness gains a fake SIP websocket lane (or the stack's browser E2E grows the gate assert — it has the real PBX).~~ → done 2026-11-20 (pareto T08) — no fake websocket needed: the gate check runs pre-INVITE in `placeCall`, so driving the real dial form through `requestSubmit()` exercises the whole advisory lane without a PBX. J-dial asserts the full arc — allowed dial records the window, second dial denies with the inline state line + JS-created `wp-dial-cooldown` chip, `gate(True)` override leg re-allows — plus form-fill via `execute_script` (the input is not interactable under the harness viewport). Twice-consecutive 40/40 green locally; the stack-side real-PBX assert stays a stack concern.
- [x] **Voicemail browser journey** (plan backlog): ~~needs the fake PBX mailbox inside the browser boot (the Go chain covers the proxy path; the browser would prove the panel's sse:voicemail re-fetch morph). Cheap once the harness has a `--phone-api` flag that boots the fakeMailbox equivalent.~~ → done 2026-11-20 (pareto T09) — the reopen trigger fired: the harness boots its `FakePhoneAPI` stand-in beside the app (`WEBPHONE_PHONE_API_URL`) serving summary/messages/WAV/DELETE behind the app's `/phone-api`-prefixed upstream paths. J-vm asserts rows render, the LIVE recording plays through the session-gated same-origin proxy (relative `audio_url` — CSP-clean, Range forwarded), the DEAD recording toasts exactly once (peak-count over a settle window vs pre-click baseline), both deletes, and the empty state. Twice-consecutive 40/40 green locally.
- ~~**Flip the `workflow-e2e` CI job to blocking** (plan F04 note): delete `continue-on-error` after N clean advisory trains (the reproduce-first/tw-freshness precedent); watch the GitHub annotations for browser-lane flake first.~~ → done 2026-11-19 — eight consecutive green runs across red-and-green trains (runs 44540865097 → 44604487826, the lane green even where other jobs failed), zero browser-lane flakes in the annotations: `continue-on-error` deleted, job renamed "workflow e2e (browser)"; no branch-protection contexts existed to re-pin. A red e2e is now a red main.

<!-- 2026-11-19 review-train harvest (the 20-skill session's findings) -->

- ~~**fax: Resend x retention document integrity (fcr-02 M1, HIGH)**~~ → done 2026-11-19 (verification session) — Resend now COPIES the document into the retry's own blob (each row owns its path; the original stays on its own retention schedule, so the sweep can never unlink under a live retry; one extra disk write per retry, bounded by MaxPDFSize) and the ownership invariant is service-pinned by `TestResendOwnsItsBlobCopy` (internal/fax/resend_test.go: both paths readable, distinct). The shared-path sweep test asked for here became moot: a shared path is no longer creatable.
- ~~**catalog: ReviewSaved never joined the event catalog (fcr-02 M2)**~~ → done 2026-11-19 (verification session) — `CatalogReviewSavedSchema` + the `review.saved` event row + the parity pair landed, and `TestCatalogSchemaParity` gained a pairs↔catalog count cross-check (the two hand lists must agree or the test fails — the silent-miss class this finding named). Full implementer enumeration stays impossible via reflection (unexported marker method); the count cross-check is the mechanically enforceable half.
- ~~**naming adjudication train** (harvested 2026-11-19 from docs/reviews/2026-11-19_naming-review.md): FindThread -> ResolveThreadID, VoicemailItem split brain, authmap.Map -> Ownership, Shell x2~~ → all four done: ~~FindThread -> ResolveThreadID~~ (pareto T12), ~~VoicemailItem -> VoicemailMessage~~ + ~~authmap.Map -> authmap.Ownership~~ + ~~Shell x2 -> auth.Server / platform.Server~~ → done 2026-11-20 (battery continuation session) — the vocabulary debt of the growth spurt is paid: the view type pairs with `views.VoicemailSummary` (no wire bytes; templ regen'd), the config join carries DOMAIN_LANGUAGE's ownership term (fields `ownership` in userauth/sso, `authmap.New` unchanged), and the two carved wiring seams stop stealing the RATIFIED page-frame word (the `*handlers` implementer is unchanged — structural interfaces; `views.Shell`/`ShellProps` keep the domain word). Full suite green (37 packages); no wire bytes anywhere. ~~FindThread -> ResolveThreadID~~ → done 2026-11-20 (pareto T12) — renamed across the gate iface (readmodels/threads.go), both impls (store/messages.go, cqrs/threadsstore.go), the two messaging call sites and every test/comment site (51 occurrences, zero stragglers); messaging/store/readmodels/retention/server/cqrs suites green, `go build ./...` clean. ~~Mast* -> Last*~~ → done 2026-11-19 (verification session) — the unexported threadState fields renamed to the Last* vocabulary they already fed (threadsstate.go only, the naming review's smallest blast radius), alongside the other tiny fixes (chatloop `max` param -> `ceiling`, reports `MaxDayTalk` local -> `peak`, `extensionIds` -> `extensionIDs`).
- ~~**type tails from data-model review #6** (harvested 2026-11-19 from docs/reviews/2026-11-19_data-model-review.md)~~ → done 2026-11-20 (overnight trains + battery continuation session): `asr.Locality` typed constants LANDED overnight and now flow typed through app → server.Deps → configjs → views (no bare "local" strings anywhere); `config.ASRProvider` closed enum landed overnight — BOTH were unpinned, so this session added `TestLocalityOfClassifiesTheTrustTable` (16 cases: loopback/RFC1918 incl. the 172.16–31 range edges, .lan/.home.arpa/dotless, unparseable→remote) and `TestASRProviderVocabularyIsClosed`; `LoginPageExtra(showPrimary, showSSO bool)` → `LoginPageExtra(LoginLanes{PasskeyOn, SSOOn})` — callers state facts, the section derives its presentation (primary = passkey off), pinned by the updated `TestLoginPageExtraAdaptsToPasskeyMode`.
- ~~**apidocs.go header comment lies about response headers**~~ → done 2026-11-19 (verification session) — the header now describes the belt-and-braces shape (typed `WithResponseHeader` since the v4.15.0 pin + the description-text clause consumers read), and the AGENTS.md machine-contract bullet matches.
- ~~**favicon green split brain** (2026-11-19): auth.go literal #17a467 vs --accent tokens — derive from one source.~~ → done 2026-11-20 (battery continuation session) — the auth.go literal was already consolidated into `views.AccentColor` (overnight train, `server/auth/auth.go:158` reads the const); the REMAINING half healed: `favicon.svg` painted `#0f766e` (Tailwind teal-600) — now the brand green with the dark `--on-accent` ink, and `TestAccentColorIsTheOneBrandGreen` pins favicon.svg + manifest `theme_color` + app.css `--accent` to the constant.
- ~~**cadence pre-drain automation** (2026-11-19)~~ → done 2026-11-21 (pareto T16): `scripts/status-predrain.sh` classifies every unarchived report READY/BLOCKED through the REAL archive gates (annotate `check-rows --strict` + `bare-rows`, tool auto-built to /tmp per session), oldest first, pins read from `.docs-gates.json`, `--self-test` fixture-pinned (READY=1/BLOCKED=1), wired into `scripts/docs-gates.sh` as the advisory `predrain` WARN lane (never fails the battery; SKIPs in CI like table-damage — the cadence battery stays enforcement). First run: 66/66 at pin, 14 READY — drained the 8 oldest gates-green reports same train (66→58), battery green.
- ~~**fcr small-findings batch (2026-11-19, from the four-part full-code-review)**~~ → all items done by 2026-11-20 (battery continuation session + overnight trains): FCM token-mint single-flight (`fcm.go` `tokenResult` handoff, the sso single-flight shape, pinned by `TestFcmTokenMintIsSingleFlight` — which also caught + fixed the joiner zero-value trap 2026-11-20: a joiner that missed the direct handoff shipped an empty Bearer; `sso.providerFor` carried the same latent shape and got the same loop-back fix; `TestSaveMalformedExtensionLeavesNoOrphanedFile` pins the blob reorder's no-orphan edge); blob brand-before-write (`store.go` brands via `domain.ParseRelPath` BEFORE the write, review L4); the Seq-as-retention-clock comment (SweepBefore doc: Seq IS the append wall-clock, re-pin on any stamping change); the Fan panic-containment pin (`TestFanContainsAPanickingTransport`, mutation-verified: removing the recover crashes the test process). ~~the dead zero-predicate sweep~~ → done 2026-11-19 (verification session) — `Address.IsZero`/`Phone.IsZero`/`Token.IsZero`/`RelPath.IsZero` deleted (zero callers incl. tests + generated; `Extension.IsZero` stays — live via `authmap.Line`; `RelPath.Empty()` is the one name). ~~the fax inbound byte cap at the service seam~~ → done 2026-11-19 (verification session) — resolved via the finding's second option: the deliberate-trust justification is written at `Receive` (webhook-secret-gated machine lane, hooks 40 MiB body cap is the transport bound; a heuristic refusal would silently drop inbound faxes).

### 2026-11-19 evening skills harvest (architecture review #6 + data-model #7 + modularization gates #7)

- ~~**Depth-pin runway design note — five packages, no code** (harvested 2026-11-19 evening from docs/architecture-understanding/2026-11-19_20-35_architecture-review.html, F1 extended by F4/F5): one design note sketching the next split for `app` (adapters extraction from app.go), `server/api` (resource-family subpackages, conditional), `config` (validate-lane seams per section) and `server/platform` (assets/metrics/trace families are already file-shaped); ratify pin-riding-with-reason as the standing valve for the server html hub; annotate domain's exports axis (162/180 — "what the 181st export means" is unpinned). Measured at HEAD `859904c2`: server 5217/5250, app 1610/1650, server/api 1841/1900, config 1459/1500 (default, unpinned), platform 1430/1500 (default, unpinned). Do this BEFORE a red budget forces the split-or-pin decision mid-train.~~ → done 2026-11-21 (whole-list session, T06) — docs/planning/2026-11-21_01-48_depth-pin-runway-design.md: fresh measurements at HEAD 752dd1cc (app 1681/1700 = 19 headroom, config 1487/1500 default = 13, server 5271/5300, server/api 1844/1900, platform 1424/1500 default, domain exports 162/180), the next split per package (app adapters extraction = nearest bite; config validate-lane subpackage ruling; server/api conditional per-family; platform named-pin promotion; domain exports-axis annotation), and pin-riding-with-reason RATIFIED as the standing valve for the html hub (rides WITH the feature, reason in the exemption table, ratchet stays DOWN).
- ~~**Bring .templ under the depth ratchet** (harvested 2026-11-19 evening, carried from the 07:53 review's F2): one-commit registry act — measureDepth gains a templ column (or a views-only templ pin, reason in-commit). Measured tonight: 16 `*.templ` files, 4421 raw / 4203 non-blank / 3136 non-blank-non-comment lines; the ratchet's count covers none of it (views measures 1205 Go LOC while its real hand-written mass is the largest presentation artifact in the repo).~~ → done 2026-11-21 (whole-list session, T15) — `TestTemplDepthBudget` in depthbudget_test.go: every internal/ .templ tree measured in non-blank non-comment lines against `templBudgetPins` (views-only pin 3300 at the measured 3150 — the honest shape, .templ has no package boundary for a per-package number; a second templ home gets its own row); unpinned trees default to 1000; mutation-proven (a planted 3000 pin reds). The server-root test-drain policy note rides the same registry act: tests move with their surfaces in the carve commits only, never a standalone reorganization train (the standing-policy row above).
- [ ] **Server-root test drain rides carves only** (standing-policy row, harvested 2026-11-19 evening from arch review F3): tests move with their surfaces in the same commit (the auth/platform carve pattern); 15,495 test LOC at the server root tonight, 37% of repo test mass — NO standalone "reorganize tests" train (the motion is free only when it rides a real carve; pairs with the tracked union-coverage ask).
- ~~**Data-model #6 remainder — the F7 typed-feed-maps tail** (harvested 2026-11-19 evening from docs/reviews/2026-11-19_20-35_data-model-review.html): widen the typed feed maps to ALL THREE owner lanes (identities + matrix.owner config.go:1219 + signal.owner :1243) at the next config-struct train.~~ → done 2026-11-21 (whole-list session, the config-struct train itself): `domain.Extension` gained `MarshalText`/`UnmarshalText` — the STRICT parse-at-decode door (a sanitizable-but-unnormalized spelling is REJECTED at LOAD; koanf's default mapstructure hook invokes it for map keys AND fields, verified against koanf v2.4.1's own `textUnmarshalerHookFunc`) — and all three lanes ride it: `Identities map[domain.Extension]string`, `matrix.Owner`/`signal.Owner` typed. The validate-loop key re-checks and admin.New's re-validation are DELETED (dead weight; `admin.identities` code left the registry, regen'd), `mappedUsers`'s DID lookup rides the PARSED value (no raw-vs-parsed spelling can disagree), `gateway.SelfSendRejection` + messaging/fax take the typed map. Pins: `TestExtensionTextDoorsAreStrict` (strictness + json map-key marshaling), config decode-door cases, `TestNewPassesTheTypedFeedThrough`; the arch model-API test's implicit-interface set gained Text(Un)Marshaler (framework-invoked, the MarshalJSON class); docpin's leaf-walk learned VALUE structs (a typed field with no koanf-tagged fields is a leaf, not a section — matrix.owner had vanished from the key inventory). ~~`push.Transport` through `PushDevices.Upsert` + `SavePushDevice`~~ → done 2026-11-20 (battery continuation session) — the gate, the command, the projection row and the app adapter share `push.Transport` (stored/wire bytes unchanged; the adapter's parse stays as the pre-door-row guard); pinned by the reworked ring/summary test calls. ~~the disposition echo guard + `SetDisposition` changed-bool~~ → done 2026-11-20 — the echo guard landed overnight (decideSaveDisposition's same-verdict guard, journal-silent re-clicks); this session added the changed-bool symmetry (`SetDisposition` now answers Set's `(bool, error)` verdict — the pre-read skips echo dispatches, the decider stays the race authority; handler consumes only the error half; Ginkgo specs strengthened with `Expect(changed).To(BeFalse())`).

### 2026-11-19 catalog/CQRS assessment harvest (the 20:23 session; plan: docs/planning/2026-11-19_20-51_SUPERB-catalog-integrity-verification-ring.md)

- ~~**Catalog T11 delta — version bump decision + seam-only ruling**~~ → done 2026-11-19 (verification session, completing its own M2 fix): `CatalogVersion` 1.0.0 → 1.1.0 landed with the bump-policy sentence extended to set-gain/loss, the seam-only ruling codified in BuildCatalog's doc comment (five seam events, never the ~30 journal events), AND the mechanical gap the row didn't know about closed: message versions default to "1.0.0" regardless of the builder's version — each event now stamps `catalog.WithVersion(CatalogVersion)` (the bump caught it: all five events carried stale 1.0.0 stamps until the option was added). Render verified: review.saved/index.mdx at version 1.1.0.
- ~~**Verification ring — prove compliance against the REAL hub** (harvested 2026-11-19; the assessment ran check-catalog-contract.py only against a stand-in schema): one live v2-contract run over a fresh export, one cross-repo read confirming the hub lints the `-plain` tree, one CI step exporting + contract-checking the `-plain` tree beside the render tree.~~ → done 2026-11-20 (verification-ring session) — all three legs: (1) LIVE oracle run clean over BOTH fresh exports (`--contract` defaults to `catalog.home.lan/.../catalog-frontmatter.v2.schema.json` (the live v2 schema URL; see scripts/check-catalog-contract.py) from this LAN host; verdict "clean", exit 0; the vendored copy is sha256-identical to live, so CI's pinned schema has no drift); (2) hub consumption CONFIRMED by cross-repo read at eventcatalog-hub@84fcada `scripts/lint-sources.sh:272` — it reads each source's `lint.export`/`lint.tree` (the `-plain` recipe), drops a full-severity `.eventcatalogrc.js` into the tree, runs @eventcatalog/linter; sources without a lint block are skipped, so webphone's block is load-bearing; (3) CI `catalog-contract` job now exports + validates BOTH trees (a plain-lane-only regression was previously a hub-build-only red class).
- ~~**DLQ operator visibility** (harvested 2026-11-19; the ES core's only unobservable failure mode): poisoned projections land in the projectionhost dead-letter store (cqrs.go:203, cqrsDLQThreshold) — inspect what surface exists today (logs/metrics/healthz), then add a depth surface (aggregates-only-compliant metric or WARN log line) + one ops note.~~ → done 2026-11-20 (verification-ring session): inspection confirmed the blind spot exactly (the library's sendToDLQ stores SILENTLY; /healthz only sees failed/draining workers — a worker that dead-letters moves on; /metrics had nothing). Surface shipped BOTH halves: `internal/app/dlq.go` wraps the host's store in a logging decorator (poison landing ⇒ one greppable WARN naming projection/event_type/event_id/error/code + replay hint) and `warnDLQDepth` at CqrsService.Start re-WARNs every boot while durable entries remain (count + oldest_age via `DeadLetterStoreAdmin`; non-admin stores skip silently). WARN-line chosen over a metric: aggregates-only label discipline + /metrics is fenced behind the stack anyway, and the journal is the operator's actual read surface. Pinned by `internal/app/dlq_test.go` (unit + seeded/empty/non-admin) + the REAL-path WARN assertion added to `TestCqrsPoisonEventDeadLetters`; ops copy in README §Troubleshooting + AGENTS invariant bullet.
- ~~**Metrics off the frozen webphone.db ladder** (harvested 2026-11-19): `ReadCounts`/`FlagPresent` still read the legacy tables the retention sweep empties — assess what they measure post-retention, then reroute through journal-side gate counts or retire them.~~ → done 2026-11-20 (verification-ring session), RETIRED not rerouted: the assessment found the legacy contribution reads ZERO on every reachable deployment (the A35 importer stamped `threads_journal_imported` on every deployment that has legacy rows — the upgrade chain forces v2.10/v2.11 passage where the boot-time importer ran; fresh v2.12+ boots never wrote legacy rows), so `ReadCounts`' legacy halves + the `FlagPresent` imported-marker check were permanently-zero per-scrape cost — and a "no such table" 500 for the WHOLE metrics surface once the §5 DROP migration lands. `/metrics` threads/messages totals now read the journal counts directly (metric names + values unchanged on live deployments — the pin test survived byte-identical); `ReadCounts` shrank to `CountSessions` (sessions stay SQL by the D2 ruling); `FlagPresent` deleted with its last reader (the app-flag helpers' remaining surface is the matrix-cursor `FlagValue`/`SetFlag`).
- ~~**systemscenario ruling for the cqrs Ginkgo boots** (harvested 2026-11-19; owner-taste): spike `systemscenario.System` against the notes suite in a scratch branch, write the adopt-or-why-not ruling into this row, delete the branch. No blind migration.~~ → ruled 2026-11-20 (verification-ring session): ADOPT-LATER, not now. Spike ran HANDS-ON in a throwaway /tmp module (no repo dep churn) against webphone's EXACT pins (system v4.18.0, metaengine v4.23.0, sqliteengine v4.8.0, systemscenario v4.3.0): a notes-slot-shaped toy domain (decider + one command + OnRecord projection, the NotesDomainDecl shape at minimum size) booted and drove `When(cmd).Then(eventType).ThenQueryFunc(...)` — journal-diff event assertion + polled read-model assertion both work, boot 23ms / chain 2ms vs the hand lane's 0.01–0.05s (runtime a wash; both are real sqlite boots). What the harness GENUINELY adds: synchronous event-SET assertions (the hand suite infers events only through read models) and Given-seeded journal fixtures. Why not migrate now: (1) the write-side event sets are already pinned by the machine-table decider tests — no behavior gap; (2) adopting means a NEW direct dependency (the 2026-10-11 protocol tail: tidy → vendorHash re-pin → CI watch) plus a docs/review/libs report row for a green, pinned suite's churn; (3) "fixture-from-production-config" is only as true as the passed config — production's DeploymentConfig (DLQ, logger, WAL) lives in newCqrs and differs from any test boot by necessity, so the harness does not close the boot-drift gap by itself. REOPEN TRIGGERS: a NEW aggregate whose specs want event-set assertions or Given-seeded fixtures from day one (write it in systemscenario from the start, never port the pinned lanes); or the first real boot-drift incident the harness's baseline-diff would have caught.
- ~~**Snapshot assessment for long-lived streams** (harvested 2026-11-19; long horizon): thread streams grow versions unbounded per owner; measure realistic growth, check metaengine's snapshot surface, write the adopt-later trigger (measured versions > N) into this row.~~ → assessed 2026-11-20 (verification-ring session): the premise was HALF-STALE — the ONE unbounded per-thread aggregate (threads, one stream per remote) is ALREADY snapshotted by D8 (`threadsregister.go`: EveryNEvents(200) + ReadPressure(50) via `system.WithSnapshotStrategy`, numbers resolved by the A38 perf data). The REMAINING exposure is the per-OWNER streams (transcripts, agent_audit, call_notes, contacts, snippets, dial_windows, push_devices — `dispatchOwnerCommand` keys every stream on the extension): their collections are capped but trim TOMBSTONES keep appending, so stream VERSIONS grow unbounded under sustained use even where row counts do not. Cost model from the library's read path: the system's CachedEventStore serves warm loads from decoded events (no disk), but every command still folds O(versions); worst realistic shape is transcripts for a heavy ASR user (~1.5–3k segments/day + trims ⇒ ~300–500k versions after 6 months ⇒ tens-to-hundreds of ms per warm append, worse cold after restart). Today's deployment exposure is LOW (asr is optional, OFF by default; the owner streams besides transcripts append at human rates). ADOPT-LATER TRIGGER, operational: when any owner stream's max version crosses ~50k (≈25× the threads interval; measurable with one query over the journal's events table: max(version) grouped by stream_id) OR the transcript append path shows measurable latency — adopt the threads pattern for that aggregate (one `WithSnapshotStrategy(EveryNEvents(N)+ReadPressure)` line at its RegisterDecider; the engine's SnapshotBackend is already proven in-prod by threads). No snapshots added now: blind per-aggregate snapshotting without measured pressure is the verschlimmbesser the plan's §6 bars.
- ~~**readmodels.db orphan operator note + test-only store/messages.go deletion** (harvested 2026-11-19): README upgrade note that readmodels.db is inert post-v2.12 (safe to delete), and delete `internal/store/messages.go` after re-verifying its importers are test-only (the injector registration died 2026-11-12; the file remained).~~ → done 2026-11-20 (verification-ring session): README §Backups note extended ("safe to delete — nothing reads it, on any version since v2.12"); messages.go (696 lines) deleted with SEVEN dead-surface test files (store_test, threads_flags_test, threads_bench_test, admin_reads_test, owner_scoping_test, scan_panic_test, threadsdual_test — the importers-are-test-only verification held, but the blast radius was six packages' seeding, not the row's 8-minute estimate). `ErrNotFound` moved to db.go (the journal-backed seams' absence sentinel — production dependents in cqrs). The PRODUCTION-behavior pins kept, rewired to raw SQL seeding against the frozen tables: store sweep_test + retention's four sweep pins (the §5 DROP migration deletes those seeders with the tables — noted in each file's header). Error-code registry regenerated (store.query/count_archived codes gone with the file); the app depth-budget pin raised 1650→1700 in the same train (the DLQ decorator is composition-root-owned; reason recorded at the table).

### 2026-11-19 ~21:00 verification-session harvest (the second 20-skill battery: gates, fixes, handoffs — report: docs/status/2026-11-19_21-20_skill-battery-verification.md)

- [ ] **F005 upcaster trigger** (harvested 2026-11-19 ~21:30 from the cqrs-lint triage's longer-lived watchers #31, at the audit-all flare routing): register the first upcaster when the FIRST v2 journal event is born — the ADR-0170 policy note in `.cqrs-lint.json` records F005 simply enabled (zero findings since the WithSchemaVersion(1) train; no disable reason exists anymore); nothing to do until an event version moves.
- [ ] **BuildFlow file-size-check disposition — the §D10 owner call now bites the RELEASE gate** (refreshed 2026-11-19 ~21:00; base section: "2026-11-12/13 file-size split train residue" above): the full `BUILDFLOW_NO_RESULT_CACHE=1 buildflow` findings_gate fails on **47 error-severity go-file-too-large findings** (350-line default; was 44 on 2026-11-14) — provenance PROVEN: the provider registration changed in BuildFlow on 2026-11-16 (`registration_2.go`, `89a2abf96`), four days AFTER v2.14.0's green preflight (2026-11-11), so the gate class arrived from the BuildFlow side, not the corpus. `release.sh` gates on this step → **v2.15.0 cannot cut until the §D10 posture call lands** (split-on-sight vs raise-cap via buildflow #91's now-working `max_file_size` vs warn-only). REFRESHED 2026-11-21: the reversible default LANDED (`max_file_size: 1500` in `.buildflow.yml` with the §D10 rationale comment, 2026-11-21 02:28) — the RELEASE gate is unblocked; the owner ratify (pack §G6) stays the open act, and the depth-budget pins keep the ratchet direction DOWN. The 2026-12-09 buildflow-failure-triage report's ask — run `buildflow --build-mode=full` once, no `--fix`, and read the verdict — rides this row (same full no-cache run).
- ~~**vm-tests.nix split** (harvested 2026-11-19 from the nix-review skill run; 535 lines ≈ 2× the ~300-line guideline module-check.nix cites for its own split)~~ → done 2026-11-20 (battery continuation session) — `nix/vm-tests/` carries one file per test (`webphone-backup.nix`, `webphone-error-drill.nix`, `webphone-oauth2.nix`, `backup-drill.nix` — the drill keeps the top-level `self` arg its `${self}` script path needs, the three VM tests dropped the vestigial one), a `default.nix` aggregator keeps flake.nix's single import, and the checks.nix header comment moved with the tree; all four checks + webphone-module eval clean at the new paths.
- ~~**erraudit JS `.catch` directive-form triage** (found 2026-11-19; 10 findings, one class — `calls.js` ×4, `main.js` ×2, `transcribe.js` ×2, `shell.js` ×2)~~ → done 2026-11-20 (battery continuation session) — the intent comments moved INSIDE the catch bodies (the house format the JS analyzer reads): all 10 sites now block-bodied with the reasoning carried in; `erraudit lint ./internal/web/assets/...` answers 0 findings; island tests 369/369 + the type gate green (still NOT gating in buildflow — Go scope only — but the class is clean for the day the scope grows).
- [ ] **Deepening brief candidates await the owner pick** (the 08:10 brief's step-4 question, still open): five ranked candidates — top = "Collapse the messaging read surface onto the ThreadGate" (Strong; design already sketched at docs/architecture-understanding/2026-11-19_08-10_messaging-read-surface-design.html), then httpclient roundtrip skeleton, island call module, OIDC identity unweld, small-package question. The architecture-deepening skill stops at the pick; grilling/design is gated on the owner's choice.
- ~~**Dependency bump trains are ARMED but unexecuted** (the 08:22 sweep's Phase 0-3 done; execution is per-train pushes with CI-watch — NOT this audit session): Train 1 go-cqrs-lite engine wave v4.19.0/v4.26.0/v4.9.1 (the RawQuery crash-loop fix motivator), Train 2 templ v0.3.1118 (CLI-paired regen), Train 3 modernc sqlite v1.62.0 (+ aarch64 + backup-drill), Train 4 small SDKs ×5 (incl. `idempotency.WithClock` — retire the TimingScale band-aid + do NOT file the 2026-11-08 draft). Full plans: docs/research/2026-11-19_dependency-currency-sweep.md.~~ → trains 1-3 done 2026-11-21 (each CI GREEN; see CHANGELOG); train 4 done 2026-11-21 — httputil v1.9.0 (additive Pusher capability field) + go-paperless v0.5.3 + go-idempotency v0.3.2→v0.6.0 + nanoid v1.67.0 (+prng-chacha/aes-ctr-drbg rides) + oauth2 v0.38.0, full suite 37/37, contract suite 3× green under -race, vendorHash re-pinned + package build green. PREMISE FAILURE recorded: the WithClock migration is INEXECUTABLE as written — v0.6.0's `WithClock` is a MemoryStoreOption and the contract package still wall-sleeps its TTL subtests (`contract.Options` carries only TimingScale), so the webphone band-aid (TimingScale 5 over the metaengine window) CANNOT be retired consumer-side; the sweep doc's "do NOT file the 2026-11-08 draft" was premised on WithClock retiring it, so the ask was re-verified against v0.6.0 source and FILED as go-idempotency#15 (bannered, voice-checked 0 FAIL). Reopen trigger: #15 ships a contract-suite clock seam.
- ~~**Fold the `--save-baseline` remainder-write footgun into the docs-gates issue draft, then post** (routed 2026-11-20 from the archived 2026-11-08 06-17 report's §f row 1; owner-gated posting)~~ → folded 2026-11-21, RE-ROUTED: the `--save-baseline` flag is BuildFlow's (docs-gates has none — the 06-17 report's §b-1 conflated the two tools), so the draft lives at `docs/drafts/2026-11-21_buildflow-save-baseline-remainder-write.md` and the docs-gates draft keeps its four defects. All five verify gates passed: source traced at BuildFlow `ceb25caa1` (`stampBaselineSuppression` → `applyBaselineVanish` mutates `Report.Original` in place BEFORE `handleBaselineComparison` saves `BuildReport()`), LIVE reproduction at `cb5471ee8` (23-entry baseline → re-save writes only the new remainder; the webphone incident's 124→0 explained), GOTCHAS #200's documented "superset" contract quoted as the contradiction; voice checker 0 FAIL 0 WARN. The POST stays owner-gated (banner unchecked).

- ~~**go-structure-linter info tail** (noted 2026-11-19; non-gating)~~ → done 2026-11-20 (battery continuation session) — the two NixOS-module eval goldens moved to `nix/testdata/` (`git mv`, every `${./…}` path literal + comment updated; webphone-module + oauth2 checks eval clean), README gained the missing `## Install` section (nix run / nix build / NixOS module / plain go build lanes), and the last finding is a CONFIRMED FALSE POSITIVE: the linter flags the `openapi_golden_test.go` FILE NAME, but its fixture already lives in `internal/server/testdata/openapi.golden.json` (moving the test there would break the build — testdata/ is excluded from compilation). 4 findings → 1 known-FP.
- ~~**Stack lock bump, T01 cycle-1** (harvested 2026-11-19 ~21:35 from the pareto-execution train's newest report §f row 7 — docs/status/2026-11-20_00-05_pareto-execution-train-status.md): `nix flake lock --update-input webphone` in ~/projects/nix-international-telephony, commit the lock — the release-train stack leg (release-runbook step 6); rides the v2.15.0 train once the §D10 file-size disposition unblocks it.~~ → done 2026-11-21 (the v2.15.0 train): the stack's webphone input pins the TAG commit `75913f1a9a31` (`github:LarsArtmann/webphone/v2.15.0` override, idempotent over the pre-stage), the CHANGELOG attribution row carries the rev (lock-guard green), and the full stack flake check passed on the pushed tip `9703f3f`.
- ~~**T18 FCM invalidateToken on 401/403** (harvested 2026-11-19 ~21:40 from the gates-ladder report's §f row 5, F51, at the audit-all flare routing)~~ → done 2026-11-20 (battery continuation session) with the resource-scope nuance the row's wording missed: 401 is the SERVER credential (an ntfy token-rotation outage answers 401 everywhere — pruning there would mass-delete the registry), so 401 keeps its no-prune verdict; 403 is RESOURCE-scoped and NOW prunes — ntfy's ACL refuses THIS topic (the topic IS the device identity), and FCM's two documented device-scoped 403 codes (`SENDER_ID_MISMATCH`, `THIRD_PARTY_PERMISSION_DENIED`, verified against the Firebase error-code reference) mark a registration unreachable from this sender; any other FCM 403 (IAM scope, API-disabled) stays credential-classified. Pinned by the reworked `TestNtfySendClassifiesFailures` (3 cases) + two new `TestFcmSendClassifiesDeadTokenAndRejectedCredential` subtests; the fan's existing prune lane consumes the sentinel unchanged.

### 2026-12-05 docs-health v11 residue (September corpus closed; report: docs/status/2026-12-05_21-40_docs-health-v11-september-closed-living-docs-refreshed.md)

1. **October hidden-bare rows**: give the 7 queued archived 2026-10-01 reports (79 rows) and the 8 NO-HOME rows of the island-honesty report (rows 17, 27, 28, 30, 31, 32, 37, 43) their verdicts, one file per annotator (report §f row 2 and rows 6-12).
2. **Unharvested archived items (73)**: harvest or annotate the 73 open items the audit-all gate lists across about 45 archived October-to-December reports, one file per annotator (report §f row 14).
3. **Living-doc residual re-checks**: run the five missing re-checks (FEATURES, ROADMAP, CHANGELOG, AGENTS, DOMAIN_LANGUAGE), then apply every owed edit, the 3 TODO_LIST edits first, and close the sweep with the final inline Documentation Health Report (report §f rows 3-5 and 18).
4. **Ratchet the docs-gate pins**: `annotate_max` 260 → 0 and `audit_max` 82 → the measured count, with the AGENTS.md sentence that documents the pins (report §f rows 15-16).
5. **Scoped buildflow run** over the doc steps (`nix develop -c buildflow -s …`), or record why it was skipped (report §f row 17).
6. **Owner calls from the sweep**: ratify or delete `docs/DOMAIN_LANGUAGE.md` (the sweep assumed ratified); confirm F17 accept-as-is for marker-cell rows; decide the unstruck narrative prose in the 16 non-September reports and the `r:`/`v:`/`w:` verdict prefixes; start the `projects-management-automation` unit again once the automount is up, its build gate fails on a read-only Go build cache (report §f rows 23-25, questions g1-g3).
7. **Sweep tooling follow-ups**: fix the brief generator's closure-note detection, add the verdict audit and named searches to the annotator instructions, teach the annotate writer a line-number target, refresh the lessons record line, trash the foreign `go.mod` and `go.sum` scratch files under `/tmp` (report §f rows 20-22 and 26-27).
8. ~~**The 21:59 health-followup report**: it stays live with 16 of its 34 items open (2 table rows, 11 §f rows, 3 owner questions) after the 2026-12-06 pass gave the other 18 a verdict; harvest and route them, then archive it gates-first (report §f row 28).~~ → done 2026-12-06 — all 16 open items resolved or routed (TODO_LIST rows 10 and 12; five ROADMAP open-questions entries), archived gates-first at `docs/status/archived/2026-12-04_21-59_health-followup-resumed-red-main-healed-ci-green-two-reports-archived-status.md`
9. **Stack runbook cross-sync for the transcripts delete lane** (repo: nix-international-telephony) — decide whether DELETE /api/transcripts (204/400/404/503, shipped in [2.9.0]) belongs in the stack ops-runbook § Webphone error contract; the keep-in-sync rule is docs/error-contract.md (docs-health v11 harvest: 2026-10-08_13-33_SUPERB-asr-train-resume-m8-m12.md L218)
10. **Formatter guard for daemon commits (f26)** — extend daemon-audit's drift flag to dprint-canonical markdown (the class a sweep left behind); the refusal needs the nix-config pma edit (2026-12-04_21-59_health-followup-resumed-red-main-healed-ci-green-two-reports-archived-status.md § f row 7)
11. **MMS attachment DOM ids without the id prefix** — render the transcribe ids from the raw attachment id (drop the prefix that String() adds) in the MMS thread view, and pin the raw id shape in the pairing test (2026-10-07_16-54_live-transcription-all-audio-streams-status.md § f row 34)
12. **Stack browser E2E re-run** (repo: nix-international-telephony) — owed after the health train, never run; release-runbook step 7b has the technique; rides the next release train (2026-12-04_21-59_health-followup-resumed-red-main-healed-ci-green-two-reports-archived-status.md § f row 6)
13. **buildflow timing-regression rebaseline on an idle host** — run buildflow timings --regressions on an idle host to check the load attribution (the 2026-10-28 verdict was self-inflicted KVM-VM load, never re-measured) and rebaseline (2026-10-28_01-00_nix-review-train-status.md § b row 2)
14. **Island spec gaps from the honesty train** — a test for the window offline event, one function for the Registered pill and its notice-off pair in `connection.js` (it sits twice), and a test that dials while every call is held (2026-10-01_05-26_island-honesty report § f rows 27, 30, 32)
15. **Add `TestEveryComposerCanTrim`** — a boot-level contract test that boots via `Domain` and calls `TrimStream` through every composer shape so a trim regression names its cause (2026-12-02_10-45_leverage-train-mid-flight-status.md § f row 24)

### 2026-12-06 CI deduplication train harvest (report: docs/status/2026-12-06_04-26_ci-deduplication-train-and-the-statix-regression-it-caused.md)

1. **Single-job-family CI trigger** (the report's §f row 30; its other open rows are that session's to harvest): add a `workflow_dispatch` input that runs only one job family (build, smoke, e2e, tests) for debugging without a full run.

### 2026-12-04 cqrs-lint session residue (report: docs/status/archived/2026-12-04_21-10_cqrs-lint-triage-blank-hash-main-red-receiver-ladder-status.md)

1. **House two lessons** in `docs/lessons.md`: the half-placeholder hash a prefix-only `sed` left behind plus the piped exit status that hid it, and the ratchet raised where a two-report drain was the honest path (report §f rows 3-4).
2. **Standalone cqrs-lint oracle**: measure `cqrs-lint --fail-on-stale-suppressions` with the standalone binary and diff it against the embedded analyzer; the count of 10 is derived, never measured (report §f row 6).
3. **Full gates on a settled tip**: one `BUILDFLOW_NO_RESULT_CACHE=1 buildflow` run and one `nix flake check`, the pass and fail counts recorded against the run id; confirm the pasted regression verdict (nix-build +344 %, test-race +98 %) is the host-load class before anyone fixes it (report §f rows 7-8 and 19).
4. **Name `chatloop.Ladder`** in the AGENTS.md chat-network bullet next to the `Backoff` sentence, so the next reader finds the method home (report §f row 12).
5. **Disk-floor test stability**: get `/tmp` below 70 % or move the test tmpdir off the tmpfs, then prove `TestTraceRecorderCapturesAndCloses` stable over 5 runs (report §f row 16).
6. **Release-runbook line**: after a hash pin changes, read the committed diff, not the stat (report §f row 21).

### 2026-12-09 audit-verify wave heal + the appkit re-rule trigger

1. **Appkit re-rule (owner-grade)** — the sharpened trigger FIRED 2026-12-07: root v0.14.0 carries 7adc8f3 (asks #59/#60/#61 are TAGGED); adjudicate per-surface health grading vs WithStrictReadiness, AggregatesOnly vs the /metrics doctrine, and httpx.WithStatus vs the 202 lane (docs/review/libs/go-appkit.md, 2026-12-09 re-verify section).

### 2026-12-09 sidebar-phone-area report harvest (docs-gates freshness/audit)

1. **Run "`nix flake check` once, full `go test ./...` once"** (sidebar-phone-area report §f 3): the session's whole-suite verification debt; run at the next quiescent tree.
2. **Run `scripts/whitespace-drift.sh --ref 90123132` on the landed commits** (sidebar-phone-area report §f 19): adjudicate the swept mid-train bytes.
3. **Full `buildflow` (not run this session — sidebar-phone-area report §f 33)**: the train's full-gate verdict; the §D10 file-size row above governs the expected findings.

### 2026-12-18 phone call-log ingest: the steps that stay the owner's

1. **Install the sync app and point it at the lane** (docs/calllog-sync.md "Setup order"): the server half is built (`POST /hooks/calllog`); the phone's token is born on the phone, so the app comes first and the token file second.
2. **Deploy the ingest** (owner-held by his word, 2026-12-18): the stack re-pin and the `webphone-calllog-token` credential (`services.webphone.calllog.{enable,device,tokenFile}`); confirm from outside that `https://<host>/hooks/calllog` answers 401, never a proxy page.
3. **Run the backfill** (owner-held): after 2, the CRM repo's `scripts/calllog-backfill.py` (`plan` for the counts, `execute --yes`, `verify`) under the CRM's machine-surface rules (projection lag 0 before and after; docs/calllog-sync.md "The history before the install"). The plan's step 4 (a paging fork of the app) is NOT NEEDED (2026-12-19): the script reads the history over ADB, and 503 plus the app's resends already settle a log of any size.
4. **Owner: the order that works in the app** (read from the app's source at v1.0.4 on 2026-12-23): set `name` to `motorola-edge-60` FIRST, because the app saves nothing until the name changes and every read of an unsaved config mints a new random token; only then copy the token (it stays until `reset`), then set the endpoint, then switch sync on. The token was replaced on the PBX three times for this reason before the cause was read. Done 2026-12-23: name set to `motorola-edge-60`, the token shown after that placed on the PBX by the owner, the endpoint test answered 200, the first real sync journaled 42 calls.
5. **Answer a wrong token with the next step** (assistant): the 401 body is the bare sentence `invalid device token`, and the app shows a body verbatim in its dialog, so the lane should name the device and say that the phone's name field must be set first and its token copied again (code, tests, a switch). Impact Medium, effort S.
6. **File the app bug upstream** (assistant, after the owner's yes; MarkoBL/AndroidCallLogSync): `Config.load` hands back an unsaved new config with a fresh random token on every read, and the endpoint-200 path saves a second read's token, not the one it tested. Impact Low, effort S. Done 2026-12-23: MarkoBL/AndroidCallLogSync#4.

### 2026-12-23 call-log token follow-ups (the app's token bug, MarkoBL/AndroidCallLogSync#4)

- [ ] **Name both cursor first values in the fact table** — `docs/calllog-sync.md` says the cursor begins at -1 and history from before the install is never sent; that was read on `main`, while the release the phone runs (v1.0.4) begins at 0 and sent its WHOLE call log (236 entries) on the first real run. (S, docs.)
- [ ] **Write the rotation recipe beside the setup order** — replace the local secret file, push it, relaunch the service; the order that cost an evening is a short recipe and belongs in `docs/calllog-sync.md`. (S, docs.)
- [ ] **A token set for the device** — the lane takes one value, so a rotation has a gap (the old value had to die first); take two lines in the token file or a set in the unit's config so old and new answer alike for a while. (S, capability.)
