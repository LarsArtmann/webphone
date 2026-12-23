# UI/UX destination — "CCAI + Google Voice, but really good"

**Status:** DESTINATION (owner-ratified direction, 2026-11-11) · **Amended same day ~15:25:** the accent is GREEN (owner veto 15:15 — "my app is green, not Tailwind default"; indigo read as default-SaaS and is wrong for this product). Wherever an earlier draft of this file said indigo, green is the ruling. · **Amended 2026-11-15:** the shell's navigation is a grouped LEFT SIDEBAR RAIL (Workspace / Calls / People / System) with the phone island as a right-hand call dock — Train 2's shared-shell layout started early, because the owner's five "multipage + sidebar" asks were being answered with the no-document-reload constraint instead of navigation IA. See `docs/planning/2026-11-15_11-30_SUPERB-gv-ccaas-workspace-rail.md`; document reloads remain excluded (the SIP island must stay mounted). · **Author:** session with owner direction calls · **Execution:** Train 1 begins this session; Trains 2–3 are queued.

The bar is the OWNER'S EYES (owner ruling 2026-11-11): a train that leaves the look unchanged is a failed train, no matter what a compliance review says. Every shipped train on this file must pass one test — _side-by-side screenshots where anyone can point at the difference in under five seconds._

---

## 1. Owner direction calls (2026-11-11, this session)

| Call                       | Ruling                                                                                                                                                                                                                                                                                                              |
| -------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Product character          | **Hybrid with an operator-desk lean** — everyday surfaces (Messages, island) stay Google-Voice-clean; power surfaces (History, Reports, Admin, live-call context) get CCAI-grade density and information richness. When in doubt, density wins over airiness on power surfaces, calm wins on conversation surfaces. |
| Typography                 | **System stack only.** The CSP stays untouched (no webfonts, no CDN, ruling stands). The premium feel is manufactured from weight/size/tracking rhythm, tabular numerals, and spacing — not from a distinct typeface.                                                                                               |
| First train                | **Full visual pass** — every surface visibly restyled in one train, NO layout restructuring. Judgment rule: the owner must SEE the difference.                                                                                                                                                                      |
| Desktop layout destination | **Per-surface layouts under one shell** — Messages keeps master–detail, History becomes a scannable table, Reports becomes a dashboard, contacts/settings get their fitting layouts (Trains 2+).                                                                                                                    |

## 2. Reference DNA — what we actually take

**Google Voice** (consumer-clean half): conversation-first; quiet chrome that recedes behind content; list rows with a clear primary line, muted preview, right-aligned timestamp; owner-side bubbles in the accent, inbound bubbles neutral; pill-shaped navigation affordances; search as a first-class surface.

**CCAI Platform agent desktop** (operator-desk half; structure verified from Google's docs — visual presentation is our synthesis): a panel workspace where the active interaction, the customer context, and assistive knowledge are all visible at once; session tabs; transcripts as first-class artifacts; density that stays scannable. We take the _posture_ — context-at-a-glance, disciplined panels, information-dense power surfaces — not a clone of any specific screenshot.

**Material Design 3** (craft vocabulary; from working knowledge of the public spec): surface-container tiers instead of border-heavy boxes; state layers (hover ≈ 8%, focus/pressed ≈ 10–12% overlays) instead of color swaps; a shape scale from pill (chips/badges) through medium (controls) to large (cards); elevation as a shadow ladder, not one shadow everywhere; an emphasized easing curve for motion; a type ramp where every step pairs a size with a weight and tracking.

## 3. Current-state gap list (measured on the 2026-11-11 14:12 capture set)

1. **Type has no hierarchy.** Everything sits in one weight band; headings are just bigger; timestamps and counts use proportional numerals; the all-caps eyebrow ("CALL TRANSCRIPTS") reads as template chrome.
2. **Mobile thread rows strangle their own content.** Four icon buttons per row leave the preview a two-character stub at 390px.
3. **The island card is a foreign object** inside the shell: native selects, mismatched control styles, a hard red-bordered alert, floating EN/reconnecting pills above it.
4. **Empty states are dashed boxes** — a Bootstrap-era idiom, no icon, no action, no hierarchy.
5. **Buttons and rows lack state layers.** Hover/press/focus are flat color flips; focus rings are browser defaults.
6. **One shadow for everything** (panels, popovers, cards all share `--shadow`), so elevation carries no meaning.
7. **The header has no identity** — brand mark, two pills and a text-button theme toggle on a bare strip; the nav is plain underlined text.

## 4. Design pillars (permanent rules for every future train)

1. **Quiet chrome, loud content.** The shell (header, nav, island frame) recedes: neutral surfaces, hairlines, no decoration. Color belongs to content: bubbles, badges, state.
2. **One accent, tonal depth.** GREEN is the accent (the brand — owner veto 2026-11-11 15:15, same-day against the restyle's first indigo draft; indigo/blue reads as default-SaaS). Depth comes from surface tiers (`--surface` → `--surface-2` → `--surface-3`) and translucent state layers, never from new hues.
3. **Type is the hierarchy.** A real ramp (see §5); every heading pairs size with weight AND tracking; all data that ticks (timestamps, counts, durations) renders in tabular numerals; sentence case everywhere. The tiny small-caps section labels (CALL TRANSCRIPTS, Settings group heads) are functional dividers in the Google idiom and stay — the ban is on decorative eyebrows above content headings.
4. **The phone is an object.** The island is the product's hero: a crafted device card with a status identity (registration dot, live-call state), consistent controls, its own header strip — recognizably "the phone", not "another form panel".
5. **Density where the pro lives.** History, Reports, Admin and live-call context optimize for scanning: tighter rows, tabular numbers, aligned columns, more information per pixel — while Messages, Voicemail playback and the island stay calm.
6. **Motion answers action.** Transitions confirm state changes (tab cross-fades exist; control state layers get 150ms; panels get 250ms emphasized easing). Nothing moves that the user didn't cause; `prefers-reduced-motion` stays honored globally.

## 5. Token architecture destination

The token block stays mirrored between `app.css` and `island/style.css` (standing rule). Train 1 upgrades it in place:

- **Type ramp** (roles, not raw sizes at call sites): `--text-xs 12 / 13` caption+meta (muted, 400), `--text-sm 14` secondary, `--text-md 15` body, `--text-lg 17` emphasized body, `--text-xl 20 / 600 / -0.01em` panel titles, `--text-2xl 24 / 600 / -0.02em` page headings. Weights used: 400 body, 500 emphasis/controls, 600 headings — never lighter than 400, never bolder than 600 (system faces synthesize poorly beyond that; `font-synthesis: none` already guards).
- **Numerals**: `--numeric: font-variant-numeric: tabular-nums` applied to every timestamp, count, badge and metric — digits stop dancing as values tick.
- **Elevation ladder**: `--shadow-1` (resting cards: faint contact + tight ambient), `--shadow-2` (raised: nav, island, popovers), `--shadow-3` (overlays: palette, lightbox, toasts). Dark theme deepens spreads; light theme warms the umbra.
- **State layers**: `--state-hover: 8%`, `--state-focus: 10%`, `--state-pressed: 12%` (accent or ink alpha overlays on controls — M3 state-layer idiom, replacing flat color flips).
- **Shape scale**: `--radius-sm 8` (chips, inputs), `--radius 12` (controls, rows-cards), `--radius-lg 16` (panels, island), pill `999px` (badges, nav active pill). Bubbles get their own asymmetric scheme (§6).
- **Motion tokens**: `--dur-fast: 150ms`, `--dur: 250ms`, `--ease: cubic-bezier(0.2, 0, 0, 1)` (M3 emphasized easing); all component transitions reference the tokens.
- **Focus ring**: `--focus-ring` (2px accent, 2px offset) on every interactive element — visible, consistent, never the browser default.
- **Spacing rhythm**: keep `--panel-pad`/`--row-pad`; tighten row internals to a 4px grid so lists scan (8/12/16/24 steps only).

## 6. Per-surface destination

- **Shell header**: a slim elevated bar; refined brand lockup (mark + wordmark, tighter); identity pill with the DID; theme toggle restyled as a compact control with state icon; island toggle keeps its label. (Markup-light: CSS-first.)
- **Navigation (desktop)**: Google-apps-style pill tabs — active tab gets the tonal accent pill + 500 weight; hover gets the state layer; the underline idiom retires. Mobile bottom bar: elevated surface + blur backdrop, active item as accent pill, icon+label legible at 390px.
- **Island (the phone object)**: header strip with registration status dot + line identity; sections separated by hairlines, not nested boxes; selects and buttons rebuilt to match shell controls (no native select look); the offline banner becomes a tonal container (danger-soft fill, danger text, no hard border); EN + connection pills dock into the strip.
- **Messages**: rail rows get breathing room (14px pad, 3-line clamp preview, tabular timestamps, per-row actions as ghost icon buttons that solidify on hover/focus and shrink to the two essentials on mobile via CSS only); bubbles get the asymmetric radius scheme (owner: accent fill, 16px with 4px tail corner; inbound: `--surface-2` fill + hairline, mirrored tail) and grouped spacing (tight within a burst, airy between turns); composer becomes a single elevated field row with the send control as a filled accent pill.
- **History**: (Train 1 visual) rows densify with tabular numerals and aligned meta columns; (Train 2) full table layout with column heads.
- **Reports**: (Train 2) dashboard-grade cards; (Train 1) stat cards and meters get the tonal card treatment.
- **Voicemail / Fax**: rows adopt the unified list-row craft; voicemail player keeps its custom chrome but inherits the new tokens; fax timeline steps get the pill treatment.
- **Contacts / Settings**: grouped rows with hairline separators and 500-weight labels; destructive actions stay quiet until hovered.
- **Empty states**: retire dashed boxes — tonal circle with a content glyph, one sentence of "what lives here", and the action that fills it, all left-aligned in the list's own rhythm.
- **Login**: library-owned page; token flow-through via `login.css` only (grays stay Tailwind stock per the standing rule).

## 7. Trains

| Train                                                                                                                                                                                                                          | Scope                                                                                                                                                | Acceptance                                                                                                                                                                                                                                                                                                       |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **1 — Full visual pass** — SHIPPED 2026-11-11 (capture evidence: `ui-shots/` desktop 1280x900 + mobile 390x844 runs, both themes; status report `docs/status/2026-11-11_16-44_ui-ux-destination-train1-visual-pass-status.md`) | §5 tokens + §6 chrome, island, list rows, bubbles, empty states, dark-mode parity. CSS-first; markup edits only where a pin-safe win justifies them. | 26-shot capture set before/after where every surface shows a pointable difference; all gates green (fmt, tw/login.css rebuild, tsc, island tests, view pins, smoke, buildflow); ink discipline WCAG note still holds.                                                                                            |
| **2 — Per-surface desktop IA**                                                                                                                                                                                                 | History table, Reports dashboard, contacts/settings layouts under the shared shell.                                                                  | Each tab's layout fits its content type; screenshots show restructures, not just paint.                                                                                                                                                                                                                          |
| **3 — Mobile dialer surface**                                                                                                                                                                                                  | Island-as-dialer on mobile (ring/dial reachable like an app tab), bottom-bar integration.                                                            | Navigation-focus parity: the dialer is reachable like an app tab (the bottom-bar Phone tab, shipped 2026-11-11); ring-while-closed itself stays the PWA-lite/native push seam, not this train's acceptance. (Wording corrected 2026-11-12, §f-29: "Ring-while-closed UX parity" overclaimed what the tab ships.) |

## 8. Fences (unchanged, restated because they bound every train)

CSP: same-origin only, no webfonts, no CDN, no inline `style`, no inline scripts. GREEN is the baseline accent (owner veto 2026-11-11 15:15; values in app.css/island style.css token blocks). Island modules serve verbatim inside main.js's import closure. The DOM contract (`docs/dom-contract.md`) governs ids. Before touching served markup: grep the three pin sites (Go tests, `scripts/webphone-smoke.py`, stack `tests/browser-e2e.py`). The 2026-11-11 green restyle is the floor — trains evolve it.

## 9. Addendum 2026-12-19 — the Google-Voice frame, and the road to "many numbers + CRM insight"

This addendum is the ONE home for the Google-Voice frame: what the first
build shipped, the rule every next surface follows, the build order, and the
distance to the owner's product sentence. The limits in §8 and the owner bar
(a difference anyone can point at in five seconds) are unchanged.

### 9.1 The owner's three asks

Verbatim, 2026-12-19:

1. "I really just want Google Voice but with multiple phonenumbers and CRM
   aka Customer Relationship Center/Managment/Lifecycle insights!!!!!!!!!"
2. "Can we make this project look more like Google Voice?"
3. "I think another BIG problem I have is: we do to much of our OWN CSS!
   Like FUCKING leveradge: ~/projects/templ-\
   components/** to the MAX! and TailwindCSS!!!!!!!!!1"

Ask 3 is the method, asks 1 and 2 the destination. The frame build answers
2 and 3; ask 1 is open and is measured in §9.5.

### 9.2 What shipped (the frame build)

| Part               | State                                                                                                                                                                                                                                                                                          |
| ------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Frame              | One grid: icon rail · workspace column · phone column. Rendered by `internal/web/views/layout.templ`; its class names are full literals in `internal/web/views/shell_classes.go` (`frameClass`). The root-state column template ("app frame state") is the one hand-written piece that stayed. |
| Icon rail          | Default from 901px up: `--rail-w-icon` 104px, icon over caption.                                                                                                                                                                                                                               |
| Rail toggle        | Widens to labels beside icons from 1200px up (`--rail-w` 216px); the stored preference is applied before first paint.                                                                                                                                                                          |
| Top bar            | The mark and wordmark, a search field (`#wp-palette-open`, the command palette's trigger), the session's pills, and a round accent "+" (`#wp-new`) that opens a native popover (`#wp-new-menu`: new call, new message).                                                                        |
| Phone column       | Docked at the END of its track: pinned to the bottom of the column, height capped to the space under the bar.                                                                                                                                                                                  |
| Mobile             | ONE `<nav id="wp-nav">` with two shapes: the bottom bar on phones, the rail on desk.                                                                                                                                                                                                           |
| Tokens             | `internal/web/assets/tw.css.input`: semantic `@theme inline` aliases of the runtime tokens the hand-written CSS defines, the `desk` (901px) and `wide` (1200px) viewport edges, and the root-state variants `island-collapsed`, `rail-icon`, `rail-wide`.                                      |
| Layers             | `app.css` declares the layer order ahead of its first rule (Tailwind's five names, in Tailwind's order) and holds the app's rules in `@layer components`, so any class in markup wins over any of them. One deliberate exception: the bottom bar's Phone-slot show/hide stays unlayered.       |
| Deleted            | 693 lines of legacy shell CSS (84 rule blocks) removed in the build's first commit.                                                                                                                                                                                                            |
| Component restyles | The component replacement block at the tail of the hand-written CSS, in the last and strongest layer of that order: the home for restyling adopted library components, which carry the library's own class names.                                                                              |
| Probe              | `scripts/ui-capture.py` runs the lost-declaration probe (`JS_LOST_LEGACY_DECLARATIONS`) on every captured surface: a class that outranks a hand-written declaration fails the capture.                                                                                                         |

### 9.3 The method from here (rules for every next surface)

1. A new surface gets its Tailwind class names in the templ file that renders it — not rules in `app.css`.
2. A surface migrates by GAINING class names and LOSING its legacy rules in the same change. Layering both gains nothing: the class wins silently and the rule it beat becomes a false statement of the look.
3. Class lists are full literals (`views/shell_classes.go` is the pattern). Tailwind reads sources as plain text: a class assembled at runtime never compiles, and a class that does not exist styles nothing.
4. A restyle of an adopted library component goes to the component replacement block (the last and strongest layer of the declared order, at the tail of the hand-written CSS — one specificity step above a one-class selector) — never back to source order: `tw.css` is the later file.
5. Acceptance per surface: the capture matrix green including the lost-declaration probe, plus before/after screenshots where the difference is visible in five seconds (the owner bar).

### 9.4 Migration ladder (the next builds, in order)

Checked against `internal/web/views/`: the shared list-row rules (`.wp-row…`)
serve History, Contacts, Settings, Fax, Voicemail and Admin — Messages' thread
rows carry their own rules — so they are deleted in Admin's build, the last
consumer, and never earlier.

| Order | Surface                                                            | What changes                                                                                                                                                                                                                                                                         | Acceptance                                                                                                                       |
| ----- | ------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------- |
| 1     | Messages — rail + thread view (`messages.templ`)                   | The everyday surface: thread rows, bubbles, composer and the master–detail split become class names in the templ file; the thread-view and bubble rules go.                                                                                                                          | Matrix green incl. the probe; before/after of a rail row, an open thread and the composer at 390 and 1280.                       |
| 2     | History (`history.templ`)                                          | Transcript section and CDR rows take class names; the transcript-row rules go (`.wp-row` itself waits for build 8).                                                                                                                                                                  | Matrix green; before/after of a transcript row with its disposition, note and review.                                            |
| 3     | Contacts (`contacts.templ`)                                        | Smallest panel (117 lines): rows and the export link take class names (`.wp-row` waits for build 8).                                                                                                                                                                                 | Matrix green; before/after of the list and its empty state.                                                                      |
| 4     | Settings (`settings.templ`)                                        | Sections, the account grid and the snippet editor take class names; the account grid's restyle shrinks to the part the library's fixed `dt`/`dd` class names force (§9.6).                                                                                                           | Matrix green; before/after of the account group and one open section, both themes.                                               |
| 5     | Fax (`fax.templ`)                                                  | List rows and the three-step timeline take class names (`.wp-row` waits for build 8).                                                                                                                                                                                                | Matrix green; before/after of a row with its timeline.                                                                           |
| 6     | Voicemail (`voicemail.templ`)                                      | Rows take class names (`.wp-row` waits for build 8); the player keeps its custom chrome on the tokens.                                                                                                                                                                               | Matrix green; before/after of a row and the open player.                                                                         |
| 7     | Reports (`reports.templ`)                                          | Stat cards, meters and the week and day grids take class names.                                                                                                                                                                                                                      | Matrix green; before/after of the stat cards and the busiest-hours ladder.                                                       |
| 8     | Admin (`admin.templ`)                                              | The last `.wp-row` consumer: its inventories (users, lines, threads, faxes, transcripts, merged CDR) take class names and the shared list-row rules are deleted here.                                                                                                                | Matrix green; before/after of the users and CDR tables.                                                                          |
| 9     | The island's call surface (`phone.templ` + `island/app/callui.js`) | LAST: the product's phone object and the most pinned surface (60 island specs, `docs/dom-contract.md`, the island scoping contract, eight call-state captures). The live-call context panel (`livecontext.templ`) rides along: it renders into the island's `#wp-live-context` slot. | Matrix green incl. the eight call-state captures and the keypad sizing pin; before/after of the idle, live and ended-call cards. |

Not on the ladder: Routing (`RoutingPanel` is a ten-line box around a page the
deployment renders and styles itself), the signed-out door (`enroll.templ`,
`error.templ`) and the library-owned login page.

### 9.5 The gap to "Google Voice with many numbers and CRM insight"

Every candidate in the last column is a **proposal — owner call**, not a
decision. "Today" cites only names confirmed in `internal/` or `AGENTS.md`.

| Capability                         | Today                                                                                                                                                                                                                                                                                                                                               | Gap                                                                                                                                                                 | Candidate build                                                                                                    |
| ---------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------ |
| Many numbers, one person           | `authmap.Line{Extension, DID}` is the one owned-identity type; a session is minted for ONE line, and the island switcher `#wp-ext-switch` → `POST /api/session/switch` re-mints for another owned line and boots the page again (a live call blocks it). Settings "My account" (`wp-settings-account`) and the Admin line inventory list the lines. | Switching is a re-mint plus a fresh boot, not a view change; a live call pins the line; apart from the Admin inventory, no surface shows more than the active line. | A line chip with a per-line filter that reads across the owned lines without re-minting. **proposal — owner call** |
| Threads per line                   | Threads are keyed per owner line (`cqrs.ThreadStreamKey`); Messages lists the session line's threads.                                                                                                                                                                                                                                               | No all-inboxes view; the line chip today rides only on Admin's merged call rows (`AdminCDRRowView`).                                                                | A line chip on thread rows and call cards, with per-line filters. **proposal — owner call**                        |
| CRM insight while a thread is open | A data mesh, not a replica (`AGENTS.md`): `internal/crm` resolves names through TTL-cached resolvers; the context strip `#wp-crm-context` on the one open thread; the live-call slot `#wp-live-context`. No CRM record is stored and no contact is created here.                                                                                    | Context shows inside one open thread or one live call at a time; nothing sums a contact up.                                                                         | A per-contact timeline: calls, messages, faxes and notes for one number. **proposal — owner call**                 |
| CRM insight after a call           | Calls journal to the CRM idempotently (`crm.CallFact`); per-call notes (`call_notes`) and the automatic call review (`call_reviews`, born from the textagent draft seam) are shown on History's transcript rows, and notes are also written from the ended-call card; the phone call-log ingest (`internal/calllog`) is the second journal lane.    | Notes and reviews sit on single rows; CDR rows carry no call id to join them to; there is no contact-centred view.                                                  | The same per-contact timeline. **proposal — owner call**                                                           |
| What needs attention               | Reports is a pure projection of the PBX's CDR page (`internal/reports`); History is deliberately hybrid (local transcript log + CDR).                                                                                                                                                                                                               | No list combines unanswered inbound, missed calls and stale threads.                                                                                                | A "needs attention" list on Reports. **proposal — owner call**                                                     |
| Many items at once                 | No panel has multi-select.                                                                                                                                                                                                                                                                                                                          | Threads, faxes and voicemail are handled one row at a time.                                                                                                         | Bulk handling: select, mark read, file, delete. **proposal — owner call**                                          |

### 9.6 Upstream asks (the component library)

Three asks for the component library (pinned at v1.28.0). Each one shrinks the
component replacement block:

- **`display.Popover`: a trigger slot.** The trigger is `TriggerText` on a fixed button with the library's class names; `display.Dropdown` already has `Trigger templ.Component` (a functionally wired button with no visual class names). With the same slot the round "+" could be the library's `Popover` and keep its own class names.
- **`display.DefinitionList`: class props on `dt` and `dd`.** Only the `<dl>` takes a class today; the term and detail class names are fixed, which is why the Settings grid is restyled through `dl.wp-settings` in the replacement block.
- **`display.EmptyState`: a class prop on the inner wrapper** (`<div class="mx-auto max-w-md">`). Today its margin and width and the icon tile are restyled through child selectors (`.wp-empty-state > div`).
