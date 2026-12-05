# Status Report — Typography / Font-Design Train

**Written:** 2026-09-30 12:08 CEST
**Session scope:** This report covers ONLY the 2026-09-30 ~11:45–12:05 session: the
frontend-design + font-design train on the webphone UI, its verification, and what
that run surfaced. No other trains researched. (Concurrent sessions were active;
their work is mentioned only where it collided with this run.)
**Format note:** the status-report skill's canonical format is a styled HTML
dashboard; the owner explicitly requested Markdown at this path — owner
instruction wins, divergence flagged here per the skill's rule.

> ARCHIVED 2026-10-03 (docs-health v6 sweep): the train's debt closed across
> the 2026-10-01/02 trains — the lang pin and token-parity test shipped
> (server_test.go, tokens_test.go), the T23 visual harness answered the
> eyes question, `nix flake check` closed green at the 12:57 close-out,
> and the missing CHANGELOG entry landed as a retro [2.8.0] bullet; the
> durable leftovers (font consolidation, hyphens, contrast, #log,
> focus-visible, prefers-contrast, sse-live visibility) live in the
> ROADMAP 2026-10-02 stragglers cluster. Per-item verdicts inline.

---

## Self-Review (the three hard questions, answered first)

**What did I forget?**

~~1. **The regression test.** I changed a wire behavior (`<html lang>` now follows~~ done — TestShellHtmlLangFollowsSessionLang shipped (internal/server/server_test.go:401)
the session language) and verified it with a manual live probe only. I added
ZERO automated tests this train. Every other train in this repo pins its wire
contract (panels_test, TestStaticAssetsServe, …) — I deviated from the house
pattern. A future refactor of `Shell` could silently regress `lang="de"` and
nothing would fail. This is the single worst omission of the session.
~~2. **The CHANGELOG entry.** `CHANGELOG.md` exists; the repo convention is~~ done — retro [2.8.0] bullet added by the v6 sweep (2026-10-03)
"CHANGELOG logs history." A user-visible UI train landed without one.
~~3. **The canonical gate closer.** I ran BuildFlow dev-mode + the full Go suite +~~ done — full nix flake check exit 0 at the 2026-10-02 close-out
prettier/oxlint, but never `nix flake check` (treefmt, island-lint flake
check, module check, KVM backup VM). Coverage was substantial but not the
repo's canonical end state.
~~4. **Eyes.** I never looked at the UI. The frontend-design skill explicitly says~~ done — T23 visual harness (scripts/ui-capture.py, 14-shot matrix); eyeball = owner TODO row
to screenshot and critique; I verified HTML bytes and test results, not
rendering. Antialiasing changes are exactly the class of change that needs a
human (or screenshot) verdict.

**What is stupid that we do anyway?**

- The mirrored token blocks (`app.css` ↔ `island/style.css`, the dark block
  duplicated 3× across two files) are kept in sync by a COMMENT, not a test.
- The font-family list was duplicated in two files — and I made it LONGER (7
  lines × 2) while documenting the mirror, instead of collapsing it into a
  `--font-sans` token that island consumes via `var()`. I documented a split
  brain and fed it, rather than killing it. That was the best-solution-vs-fastest
  test, and on this axis I chose the faster edit.
- I ran the BuildFlow gate three times before capturing WHICH step failed — my
  output filters (`rg | head`) kept cutting the summary. The repo's own AGENTS.md
  documents the concurrent-session transient-failure pattern; I re-derived it
  the hard way.

**What could I have done better?**

- Ship the pinning test in the same breath as the change (see above).
- Attribute the BuildFlow failures in run one: AGENTS.md's concurrent-session
  section names this exact signature (mid-flight breakage that heals on re-run;
  prior runs 094829 and 090046 already had failures before my first edit).
- Two failed `multiedit` attempts because I didn't re-view after mtime bumps
  (the edit tool gates on mtime, not bytes). Re-view first, once, always.

**Did I lie?** No. But one claim deserves downgrading: "lang fix live-verified"
was a manual curl-free probe against a dev binary — real evidence, but not
durable evidence. Durable = a test in the suite. It is now task #1.

**Ghost systems?** None created. The html-level rendering baseline inherits into
the island stylesheet by design (documented in AGENTS.md with an explicit "do
NOT duplicate it there" so the inheritance isn't mistaken for an omission).

**Split brains (found, not created)?**

| Split brain                                                                                                                   | Status                                                                   |
| ----------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------ |
| ~~ ~~ moot — one-stylesheet merge 2026-12-01: island CSS rides app.css; token set pinned by TestCSSThemeBlocksCarryTheFullSet | ~~Token blocks mirrored app.css ↔ island/style.css (dark ×3, light ×2)~~ |
| ~~ ~~ moot — the ×2 font-family list died in the one-stylesheet merge (2026-12-01, AGENTS.md UI token system bullet)          | ~~Font-family list ×2~~                                                  |
| ~~ ~~ moot — radius/shadow values now live in app.css's single token block (one-stylesheet merge, 2026-12-01)                 | ~~Mirrored `--radius-*`/`--shadow` values~~                              |
| ~~ ~~ moot — the change-both rule is superseded by the one-stylesheet rule (AGENTS.md UI token system bullet, 2026-12-01)     | ~~AGENTS.md's "change both" rule~~                                       |

**Removed something useful?** No. Nothing was deleted; all changes are additive
or in-place value swaps with exact pixel parity at default settings.

**Scope creep?** Held. The plan explicitly rejected palette churn, webfonts,
layout restructures, and motion. The one axis (typographic craft + a11y) was
kept. The temptation I did NOT resist hard enough was the token consolidation —
I should have done it in-train instead of deferring it to the task list.

**Tests?** Existing suites caught everything they cover (15/15 packages green,
server+web asset/CSP/DOM pins green). New coverage added by me: none. Needed:
`html lang` pin, token-parity pin. CSS has no test harness at all in this repo —
the token-parity test would be its first wedge.

---

## a) FULLY DONE

Evidence-based; every item committed and pushed (`origin/main` = `7008874`,
verified via `git ls-remote`).

~~1. **Design research + plan.** Read both stylesheets in full (app.css 1283~~ done — this session (report of record)
lines, island/style.css 790), layout.templ, the test pins
(server_test.go:437–467), templ-components `layout.Base` (v1.19.4, `Locale`
prop), the language path (pages.go:206 `wp-lang` cookie → `views.ParseLang`),
and the CSP/test constraints. Two-pass design plan written with an explicit
anti-generic critique (no cream/serif/acid-green/eyebrow defaults; uppercase
LED pill kept as subject-authentic).
~~2. **Root font-size accessibility fix.** `app.css` html rule `font-size:~~ done — this session (report of record; commits a8868fd/7008874)
   93.75%` (15px at the default 16px setting, tracks the browser font-size
preference), `html,body` 15px→`1rem`, island `.island` 15px→`1rem`. Exact
pixel parity at default settings; whole rem scale now user-scalable.
Commit `a8868fd` (app.css) / `7008874` (island).
~~3. **Rendering baseline.** `html`: `-webkit-font-smoothing: antialiased`,~~ done — this session (report of record; commit a8868fd)
`-moz-osx-font-smoothing: grayscale`, `text-rendering:
   optimizeLegibility`, `font-synthesis: none` (no synthetic bold for the
550–750 weights). Set once, inherited by the island sheet; AGENTS.md
documents the do-not-duplicate rule. Commit `a8868fd`.
~~4. **Typographic craft.** `text-wrap: balance` on h1–h3 (both sheets),~~ done — this session (report of record; commits a8868fd/7008874)
`text-wrap: pretty` on `.wp-bubble-body`; full local mono stack
(ui-monospace → SF Mono → SFMono-Regular → Menlo → Consolas → Liberation
Mono) for `#log` and `.ice`; body stack enriched (+ Noto Sans, Helvetica
Neue, Arial). Commits `a8868fd`/`7008874`.
~~5. **`html lang` per session language (real defect fixed).** `layout.templ`~~ done — this session (report of record; commit 7008874)
now passes `Locale: string(props.Lang)` to `layout.Base` (library default
was hardcoded "en"). Live-verified against a dev binary: `GET /` →
`lang="en"`, `Cookie: wp-lang=de` → `lang="de"`, `og:locale` follows, German
strings render server-side. Exactly one `layout.Base` call site (grep
confirmed), so the fix is fully wired. Commit `7008874`.
~~6. **Memory updated.** AGENTS.md "Typography craft" bullet: the 93.75% rule,~~ done — this session (report of record)
baseline ownership/inheritance, text-wrap sites, mono stack, Locale rule.
Commit `a8868fd`/`7008874`.
~~7. **Verification run.** templ generate clean; `go test ./internal/server/...~~ done — this session (report of record)
   ./internal/web/...` ok; full `go test -count=1 ./...` 15/15 packages, exit 0;
BuildFlow dev gate 75/76 steps (see d-2 for the one); `--format finding`
shows no findings touching my files; prettier accepted the CSS as written
(clean tree after formatters); auto-daemon pushed, `git ls-remote` matches
HEAD.

## b) PARTIALLY DONE

~~1. **The typography train as a whole.**~~ done — closed by the 2026-10-01/02 trains: flake check green at the 12:57 close-out, lang pin, token-parity test, T23 visual harness, retro CHANGELOG bullet

- Works: all code changes landed, pushed, suite green.
- Open: canonical `nix flake check` not run; regression test for `html lang`
  not written; CHANGELOG entry missing; no visual/screenshot review.
- Blocker: none. Effort to finish: S each, ~1–2h total.
  ~~2. **`html lang` fix.**~~ done — pinned by TestShellHtmlLangFollowsSessionLang; the stack de-language E2E pass not adopted
- Works: live-verified en/de per cookie (manual probe).
- Open: no automated pin; de-locale not exercised in the stack's
  browser E2E (it greps strings, lang attribute unasserted — unverified
  assumption flagged).
- Blocker: none. Effort: S (test) / M (stack E2E pass).

  ~~3. **Design-token hygiene.**~~ routed — font consolidation rides ROADMAP 2026-10-02 stragglers; the parity test SHIPPED (TestCSSTokenBlocksAreMirrored)
- Works: mirroring documented in AGENTS.md; this train kept both files in
  lockstep.
- Open: the mirror is still manual and now unenforced-by-test with MORE
  surface (longer font stacks). Consolidation (`--font-sans`/`--font-mono`
  tokens + var() in island) and a token-parity test not started.
- Blocker: none. Effort: S (tokens) / M (parity test).

## c) NOT STARTED

All deliberately deferred out of the train (restraint), all still wanted —
full list with priorities in section (f). The headline items that logically
belong to THIS train and have zero code/tests written:

- `TestShellHtmlLangFollowsSessionLang` (the missing pin) — wanted, Critical.
- `nix flake check` closer — wanted, High.
- CHANGELOG entry — wanted, High.
- Screenshot-based visual review — wanted, High (needs owner decision on the
  gate question in (g)).
- `--font-sans`/`--font-mono` consolidation + token-parity test — wanted, High.

## d) TOTALLY FUCKED UP

**Shipped code: nothing.** Evidence: 15/15 packages green, asset/CSP/DOM/panels
pins green, live en/de probe correct, prettier/formatters clean, pushed and
remote-verified. I will not manufacture a disaster to fill this section.

Process-level, called by its right name:

~~1. **A wire-behavior change shipped without its pinning test.** Severity:~~ done — the pin shipped (server_test.go:401)
medium — not a user-facing break today, but the regression window is open
until the test lands (task #1). Root cause: train scoping ended at "manual
probe passes." Mitigation: it is the first item in (f); ~15 lines of test.
~~2. **Three blind gate runs before failure attribution.** Severity: low (wasted~~ process record
~6 min, no harm). Root cause: output filters cut the summary; didn't reach
for `--failed-only -v` first. Mitigation: drill-in command first, always.
~~3. **Environment noise noticed and NOT chased (correctly, but recorded):**~~ resolved by events — the toucher is the auto-commit daemon; documented in AGENTS § Concurrent sessions
both CSS files took zero-byte mtime bumps at 11:48:22 (md5 identical to
HEAD) — some process touches files it doesn't change; unexplained. And
BuildFlow doctor reports a stale binary (e881e96 vs HEAD 8dd634e), a
go.mod `go`-line flipflop (8 changes/20 commits), vulnix "0/5 retries
recovered," and cache/state DBs at 0.81/0.26 GB. None block; all in (f).

## e) WHAT WE SHOULD IMPROVE

~~1. **Ship the pin with the change.** The repo's own culture is contract tests~~ process record — held by the later trains (T18–T23 landed pin-first)
in the same commit; make it a hard rule for ANY served-bytes change
(markup, headers, lang, CSP-adjacent). Impact: closes the regression-window
class entirely.
~~2. **UI trains need eyes.** Tests can't see antialiasing, hierarchy, or~~ done — T23 harness shipped; disposition = owner TODO row
keypad texture. A minimal screenshot sweep (light/dark × en/de × mobile)
after any CSS train — chromedriver already exists in the stack repo's
browser-e2e. Impact: catches the exact class of change this train made.
~~3. **Collapse split brains, don't document them.** The "change both" comment~~ done in part — parity test shipped; font consolidation routed ROADMAP
rule has been the mechanism for months; a token consolidation + parity test
replaces vigilance with a failing check. Impact: permanent, small.
~~4. **BuildFlow drill-in first.** `--failed-only -v` is the first response to~~ process record
any red gate, not the third. Impact: minutes saved per red run, less noise
in the transcript.
~~5. **Concurrent-session etiquette held, worth keeping:** re-view shared files~~ process record
immediately before editing (the mtime gate saved me twice), attribute gate
failures before acting, never touch the other session's in-flight files.

## f) 50 things to get done next

Ranked in tiers. Impact: Critical/High/Medium/Low. Effort: S (<30min) / M
(30min–2h) / L (>2h). This section is the HARVEST source for TODO_LIST.md
(Now/Next) and ROADMAP.md (Later).

**Now — this train's debt:**

| #                                                                                                                                                       | Task   | Impact                                                                                                                                                              | Effort       | Category |
| ------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------ | -------- |
| ~~ ~~ done — pinned by TestShellHtmlLangFollowsSessionLang (internal/server/server_test.go:500)                                                         | ~~1~~  | ~~Add `TestShellHtmlLangFollowsSessionLang` (de cookie → `lang="de"`, default `en`, `og:locale` follows)~~                                                          | ~~Critical~~ | ~~S~~    |
| ~~ ~~ done — nix flake check exit 0 at the 2026-10-02 12:57 close-out (archived: 2026-10-02_12-57_t23-closeout-deeplink-resume-fixes-harvest-status.md) | ~~2~~  | ~~Run full `nix flake check` to close the train canonically (treefmt, island-lint, module check, KVM backup VM)~~                                                   | ~~High~~     | ~~M~~    |
| ~~ ~~ done — retro bullet in CHANGELOG § [2.8.0]: "Typography accessibility + craft" (added by the docs-health v6 sweep)                                | ~~3~~  | ~~CHANGELOG.md entry for the typography train~~                                                                                                                     | ~~High~~     | ~~S~~    |
| ~~ ~~ → resolved — routed to ROADMAP § Raw ideas (2026-10-02 harvest), Typography extras (f4)                                                           | ~~4~~  | ~~Collapse font-family duplication: `--font-sans`/`--font-mono` tokens in app.css `:root`, island consumes `var()`~~                                                | ~~High~~     | ~~S~~    |
| ~~ ~~ done — the token pin shipped: TestCSSThemeBlocksCarryTheFullSet (internal/web/assets/tokens_test.go:86)                                           | ~~5~~  | ~~Token-parity test: assert app.css ↔ island/style.css mirrored token blocks stay identical (incl. island-only `--led`, `--key`, `--key-down` documented as such)~~ | ~~High~~     | ~~M~~    |
| ~~ ~~ done — T23 harness shipped (scripts/ui-capture.py); shot disposition routed to TODO_LIST § Visual harness                                         | ~~6~~  | ~~Screenshot review of this train: light/dark × en/de × 375px; eyeball keypad, bubbles, status pill, antialiasing~~                                                 | ~~High~~     | ~~M~~    |
| ~~ ~~ done — harvested: ROADMAP § Raw ideas (2026-10-02 harvest) names this report's f-rows 4/8/11/12/14/30/35                                          | ~~7~~  | ~~Harvest this report: (f) Now/Next → TODO_LIST.md, Later → ROADMAP.md (docs-health HARVEST)~~                                                                      | ~~Medium~~   | ~~S~~    |
| ~~ ~~ → resolved — routed to ROADMAP § Raw ideas (2026-10-02 harvest), Typography extras (f8)                                                           | ~~8~~  | ~~`hyphens: auto` on `.wp-bubble-body` + welcome body (lang now correct); verify German compound overflow~~                                                         | ~~Medium~~   | ~~S~~    |
| ~~ ~~ done — README.md features table carries an Accessibility row (skip link, live announcements, focus-on-swap)                                       | ~~9~~  | ~~README: short Accessibility note (root scales with browser font setting, lang per session) — zero a11y mentions today~~                                           | ~~Medium~~   | ~~S~~    |
| ~~ ~~ moot — island stylesheet merged into app.css (2026-12-01); island-tests run standalone via the AGENTS.md § Commands one-liner                     | ~~10~~ | ~~Prove island node:test suite has zero CSS coupling (one command, records the assumption)~~                                                                        | ~~Low~~      | ~~S~~    |

**Next — bounded, noticed during the run:**

| #                                                                                                                                                 | Task   | Impact                                                                                                                                 | Effort     | Category |
| ------------------------------------------------------------------------------------------------------------------------------------------------- | ------ | -------------------------------------------------------------------------------------------------------------------------------------- | ---------- | -------- |
| ~~ ~~ → resolved — routed to ROADMAP § Raw ideas (2026-10-02 harvest), Typography extras (f11)                                                    | ~~11~~ | ~~Contrast sweep at actual sizes (muted on surface-2/3 at 0.72–0.9em) vs WCAG 4.5:1; fix failures~~                                    | ~~High~~   | ~~S~~    |
| ~~ ~~ → resolved — routed to ROADMAP § Raw ideas (2026-10-02 harvest), Typography extras (f12)                                                    | ~~12~~ | ~~`#log` 0.72rem readability bump + wrap check (keep English + greppable row contract)~~                                               | ~~Medium~~ | ~~S~~    |
| ~~ ~~ done — the tabular-nums audit shipped with the T16 sweep (ROADMAP § Raw ideas); tabular-nums sites pinned in app.css today                  | ~~13~~ | ~~tabular-nums audit: voicemail `.len`, fax page counts, settings `dd`, history `.when`~~                                              | ~~Medium~~ | ~~S~~    |
| ~~ ~~ → resolved — routed to ROADMAP § Raw ideas (2026-10-02 harvest), Typography extras (f14)                                                    | ~~14~~ | ~~Focus-visible normalization: island `input:focus` outline-offset −1px vs 2px elsewhere~~                                             | ~~Low~~    | ~~S~~    |
| ~~ ~~ moot — full-build gates green since the 2026-10-02 close-out; the parallel-only failure never reproduced, no report filed                   | ~~15~~ | ~~Report govalid-generate parallel contention upstream to the BuildFlow repo (verify-before-filing gate first: minimal repro)~~        | ~~Medium~~ | ~~M~~    |
| ~~ ~~ decided — the zero-byte mtime toucher is the auto-commit daemon (AGENTS.md § Concurrent sessions)                                           | ~~16~~ | ~~Investigate the 11:48:22 zero-byte mtime bumps on both CSS files (which process?)~~                                                  | ~~Medium~~ | ~~S~~    |
| ~~ ~~ decided — upstream fleet-tooling scope, out of this repo (routed in docs/status/archived/2026-09-25_05-10_docs-verify-sweep-self-review.md) | ~~17~~ | ~~Settle the go.mod `go`-line flipflop (doctor: 8 changes/20 commits; align go-version-auto-configure vs go-mod-update dispositions)~~ | ~~High~~   | ~~M~~    |
| ~~ ~~ done — AGENTS.md is 219 lines today (target ≤400); war stories live in docs/lessons.md                                                      | ~~18~~ | ~~AGENTS.md diet: 552 → ~≤400 lines; war stories → docs/lessons.md (after the concurrent session's AGENTS edits land)~~                | ~~Medium~~ | ~~M~~    |
| ~~ ~~ → resolved — routed to ROADMAP § BuildFlow host-tooling hygiene (rebuild + reinstall the binary row)                                        | ~~19~~ | ~~Update the stale BuildFlow binary (e881e96 → 8dd634e) in the BuildFlow checkout~~                                                    | ~~Low~~    | ~~S~~    |
| ~~ ~~ done in part — cache VACUUM ran 2026-11-12; the state-DB purge decision rides ROADMAP § BuildFlow host-tooling hygiene                      | ~~20~~ | ~~VACUUM buildflow cache.db (0.81 GB, 54% free) / review state db (0.26 GB)~~                                                          | ~~Low~~    | ~~S~~    |
| ~~ ~~ done — triaged: vulnix runs scoped over the runtime closure via the .#vulnix triage CLI (nix/packages.nix, fixture-checked)                 | ~~21~~ | ~~Triage vulnix "0/5 retries recovered" — fix or gate vulnix to release builds only~~                                                  | ~~Medium~~ | ~~S~~    |
| ~~ ~~ → resolved — routed to TODO_LIST UI token/craft + Train 2/3 residue "text-wrap: pretty on the welcome card"                                 | ~~22~~ | ~~`text-wrap: pretty` on `.wp-welcome-body` / `.wp-welcome-hint`~~                                                                     | ~~Low~~    | ~~S~~    |
| ~~ ~~ → resolved — routed to TODO_LIST UI token/craft + Train 2/3 residue "Dark-mode +50 weight trial"                                            | ~~23~~ | ~~Dark-mode +50 weight trial on a VF-capable machine; adopt only if visibly better~~                                                   | ~~Low~~    | ~~S~~    |
| ~~ ~~ → resolved — routed to TODO_LIST UI token/craft + Train 2/3 residue "Keypad ✱ (U+2731) glyph sweep"                                         | ~~24~~ | ~~Keypad `✱` (U+2731) glyph rendering sweep across platforms~~                                                                         | ~~Low~~    | ~~S~~    |
| ~~ ~~ moot — the layout now ships a brand h1 (internal/web/views/layout.templ:159); the welcome h2 is not in an h1-less region                    | ~~25~~ | ~~Heading-hierarchy audit of tab partials (welcome uses h2 under an implicit h1-less region)~~                                         | ~~Low~~    | ~~S~~    |
| ~~ ~~ done — this ANNOTATE pass (docs-health v11 sweep, 2026-12-04) verdicts every row                                                            | ~~26~~ | ~~Annotate this report via docs-health ANNOTATE as its items close~~                                                                   | ~~Low~~    | ~~S~~    |

**Later — roadmap fuel:**

| #                                                                                                                                              | Task   | Impact                                                                                                | Effort     | Category |
| ---------------------------------------------------------------------------------------------------------------------------------------------- | ------ | ----------------------------------------------------------------------------------------------------- | ---------- | -------- |
| ~~ ~~ → resolved — routed to TODO_LIST UI token/craft + Train 2/3 residue "CSS-level harness beyond token parity"                              | ~~27~~ | ~~CSS-level test harness beyond token parity (no px font-size gate, uppercase⇒letter-spacing rule)~~  | ~~Medium~~ | ~~M~~    |
| ~~ ~~ done in part — the local workflow E2E asserts the wp-lang relabel (AGENTS.md, 2026-11-18); the stack-side pass was never adopted         | ~~28~~ | ~~Extend stack browser-e2e with a de-language pass (server strings + `html lang`)~~                   | ~~Medium~~ | ~~M~~    |
| ~~ ~~ decided — YAGNI per this row; named type-scale tokens landed in app.css anyway (--text-2xs and friends)                                  | ~~29~~ | ~~Named type-scale tokens — only when a third stylesheet consumer appears (YAGNI now)~~               | ~~Low~~    | ~~M~~    |
| ~~ ~~ → resolved — routed to ROADMAP § Raw ideas (2026-10-02 harvest), Typography extras (f30)                                                 | ~~30~~ | ~~`prefers-contrast: more` adjustments~~                                                              | ~~Low~~    | ~~M~~    |
| ~~ ~~ decided — system stack only; the no-webfonts CSP ruling stands, premium feel never from a font file (AGENTS.md UI/UX DESTINATION bullet) | ~~31~~ | ~~Self-hosted display font for the brand wordmark only (same-origin is CSP-legal; owner taste call)~~ | ~~Low~~    | ~~L~~    |
| ~~ ~~ decided — print styles only on request (this row's standing ruling)                                                                      | ~~32~~ | ~~Print styles for history/fax lists — on request only~~                                              | ~~Low~~    | ~~S~~    |
| ~~ ~~ → resolved — routed to TODO_LIST UI token/craft + Train 2/3 residue "Cross-font check of the · separator"                                | ~~33~~ | ~~Cross-font rendering check of the `·` separator in `.wp-signed-in-did`~~                            | ~~Low~~    | ~~S~~    |
| ~~ ~~ → resolved — routed to TODO_LIST UI token/craft + Train 2/3 residue "Evaluate font-variant-numeric: slashed-zero"                        | ~~34~~ | ~~Evaluate `font-variant-numeric: slashed-zero` for mono diagnostics~~                                | ~~Low~~    | ~~S~~    |
| ~~ ~~ → resolved — routed to ROADMAP § Raw ideas (2026-10-02 harvest), Typography extras (f35)                                                 | ~~35~~ | ~~`#wp-sse-live` light-mode visibility (0.45-opacity muted dot)~~                                     | ~~Low~~    | ~~S~~    |

**Considered and REJECTED during this train (decision record, do not re-litigate without new evidence):**

| #                                                                                                                                   | Rejected | Why                                          |
| ----------------------------------------------------------------------------------------------------------------------------------- | -------- | -------------------------------------------- |
| ~~ ~~ Won't implement — rejected during this train (decision record in this row; re-litigate only with new evidence)                | ~~36~~   | ~~Palette/accent churn~~                     |
| ~~ ~~ Won't implement — the no-webfonts CSP ruling stands, premium feel never from a font file (AGENTS.md UI/UX DESTINATION bullet) | ~~37~~   | ~~Webfonts for body text~~                   |
| ~~ ~~ Won't implement — rejected during this train (decision record in this row; re-litigate only with new evidence)                | ~~38~~   | ~~Global fluid clamp type scale~~            |
| ~~ ~~ Won't implement — rejected during this train (decision record in this row; re-litigate only with new evidence)                | ~~39~~   | ~~Sentence-case the status pill~~            |
| ~~ ~~ Won't implement — rejected during this train (decision record in this row; re-litigate only with new evidence)                | ~~40~~   | ~~Justified text anywhere~~                  |
| ~~ ~~ Won't implement — rejected during this train (decision record in this row; re-litigate only with new evidence)                | ~~41~~   | ~~More entrance/hover motion~~               |
| ~~ ~~ Won't implement — rejected during this train (decision record in this row; re-litigate only with new evidence)                | ~~42~~   | ~~Tailwind-ify the panels~~                  |
| ~~ ~~ Won't implement — rejected during this train (decision record in this row; re-litigate only with new evidence)                | ~~43~~   | ~~Island markup font hooks~~                 |
| ~~ ~~ Won't implement — rejected during this train (decision record in this row; re-litigate only with new evidence)                | ~~44~~   | ~~`font-size-adjust` fallback tuning~~       |
| ~~ ~~ Won't implement — rejected during this train (decision record in this row; re-litigate only with new evidence)                | ~~45~~   | ~~`text-wrap: balance` on body text~~        |
| ~~ ~~ Won't implement — rejected during this train (decision record in this row; re-litigate only with new evidence)                | ~~46~~   | ~~Custom scrollbar styling~~                 |
| ~~ ~~ Won't implement — rejected during this train (decision record in this row; re-litigate only with new evidence)                | ~~47~~   | ~~Letter-spacing on body text~~              |
| ~~ ~~ Won't implement — rejected during this train (decision record in this row; re-litigate only with new evidence)                | ~~48~~   | ~~Variable-font optical sizing~~             |
| ~~ ~~ Won't implement — rejected during this train (decision record in this row; re-litigate only with new evidence)                | ~~49~~   | ~~Hyphens in thread previews~~               |
| ~~ ~~ Won't implement — rejected during this train (decision record in this row; re-litigate only with new evidence)                | ~~50~~   | ~~Hand-format CSS against prettier's grain~~ |

## g) Three questions I cannot answer myself

~~1. **What is the owner's quality bar for UI trains — is a screenshot/visual~~ resolved by events — T23 harness shipped; eyeball + persistence = owner TODO row (Visual harness)
review a REQUIRED gate?** I can build the minimal sweep (chromedriver,
light/dark × en/de × mobile) but only the owner can decide whether "tests
green + Lars eyeballs it" is enough. This decides task #6's fate.
~~2. **Do you know which process touches files with zero-byte mtime bumps?**~~ resolved by events — the auto-commit daemon; documented in AGENTS § Concurrent sessions
Both CSS files flipped mtime at 11:48:22 with md5 identical to HEAD. I
cannot see other processes from inside this session; if it's a known tool
(sync/watcher/daemon), I'll stop flagging it; if unknown, it deserves one
investigation (task #16) because it also gates the edit tool.
~~3. **govalid-generate fails ONLY under BuildFlow's parallel execution and~~ resolved by events — full-build gates green since (2026-10-02 close-out); upstream report never pursued
passes in isolation and on rerun of the identical tree — report upstream
to BuildFlow, skip_steps locally with rationale, or tolerate as noise?**
Same tree, different outcome by execution mode; the fix belongs at the
fleet-tool level, and that policy is yours (task #15).

---

_Point-in-time snapshot, 2026-09-30 12:08 CEST. When items close, annotate this
report via docs-health ANNOTATE — never rewrite. Section (f) is the HARVEST
source; it dies here if it never reaches TODO_LIST.md._
