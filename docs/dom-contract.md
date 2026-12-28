# The island DOM contract

The element ids every served full shell MUST carry. The consuming
stack's browser E2E (`tests/browser-e2e.py` in
nix-international-telephony) drives the island through them, and
`TestServedPageHoldsTheDomContract` (internal/server) parses THIS
file — the block between the marker comments below is the single
source of truth, so the test can never drift from the documented
list. Change the page and this list in the same commit; the test
fails otherwise.

Two ids are deliberately NOT mirrored in `types/island.d.ts`
(`wp-live`, `wp-tab-skeleton`) and one is markup-only (`call-btn`):
the first two are shell-owned affordances (shell.js must work when the
island scripts fail), and the last is driven by the shell's delegated
`data-dial` handler, never by a typed `getElementById`. The mirror
rule is one-directional — every id the island's type declarations
carry must appear here, not the reverse — and
`TestIslandDomIdsMirrorTheDomContract` (internal/web/assets) pins it.

Beyond the ids, the contract (asserted in the same test): the script
references (`/config.js`, `/assets/vendor/sip.min.js`,
`/assets/island/app/main.js`, `/htmx.min.js`), the `WebPhone` brand,
the toast host's live-region attributes (`#toasts` carries
`role="status" aria-live="polite"`), the durable error slot
`#wp-tab-error`, and the `htmx-config` meta. Unknown paths answer the
styled 404 (`section.wp-panel.wp-notfound`: the literal 404 in the
heading, the requested path echoed back, one link home, no
`data-reload`) while the status stays 404. The E2E also greps served
island sources verbatim — see AGENTS.md "The DOM + bundle contract".

<!-- dom-contract:begin -->

reg-status
phone-view
offline-banner
whoami-ext
logout
dial-form
dest
call-btn
dial-error
wp-dial-hint
calls
keypad
incoming-call
incoming-from
incoming-queue
accept-btn
reject-btn
contacts-wrap
contacts-list
history-wrap
history-list
vm-wrap
vm-badge
vm-list
vm-refresh
vm-status
wp-adv-toggle
wp-advanced
wp-devtest-btn
ice-wrap
ice-panel
log
toasts
remote-audio
audio-out-wrap
audio-output
wp-devices-btn
wp-devices
wp-mic-wrap
wp-mic-input
wp-devices-note
wp-call-icons
lang
wp-live
wp-tab-skeleton

<!-- dom-contract:end -->

## Conditional ids

Rendered only under the named seam; the always-on block above stays
complete without them. The fenced list below is the machine-readable
counterpart (the type-declaration mirror in `types/island.d.ts` is
checked against BOTH blocks) — keep it in step with the prose sections
that follow.

<!-- dom-contract-conditional:begin -->

<!-- dom-contract-conditional:end -->

## The login page (a separate surface, every mode)

The login page at `/login` is THE auth front door in every deployment
mode (the island card carries no login form; an anonymous root
navigation redirects there). It is hosted by the cqrs-htmx loginpage
library — its `lp-*` ids are library-owned contract (presence checks
only, pinned in login_page_test.go) — and carries webphone's own
section (views.LoginPageExtra + /assets/login-page.js):

<!-- login-page-contract:begin -->

login-form
ext
pass
remember
login-error
sso-login

<!-- login-page-contract:end -->

`sso-login` (the Pocket ID door, `/api/auth/oauth2/begin`) renders only
when the OIDC seam is configured; the extension form renders in EVERY
mode — bare when the passkey ceremony is off (the primary method),
inside the "Use extension and password instead" disclosure when it is
on (the break-glass lifeline). The old island-side ids (`login-view`,
`passkey-login`, `sso-error`) are RETIRED with the card; the SSO
failure line moved to the library page's `?error=` alert.

## Conditional ids (SSO lane)

Rendered when the deployment configures the OIDC lane
(`auth.oauth2.*`): `sso-login` — the Pocket ID front-door button — now
lives on the LOGIN PAGE (see the login-page block above), not on the
island. The old island-side failure line (`sso-error`) is retired: the
OIDC callback redirects a failure to `/login?sso_error=<code>`, which
the login page translates into the library alert's text.

## Conditional ids (admin surface)

These ids render ONLY for a session whose login email carries the admin
flag on the shared `auth.users` mapping (`admin: true`; resolved per
request from the live mapping — a demotion removes the surface on the
next request). Every other session, anonymous included, gets the styled
404 for `/admin*` and no Admin nav entry; the E2E must not assume them:

- `admin-panel` — the Admin tab's panel (`GET /admin`,
  `GET /partials/admin`): read-only cross-line inventory
- `wp-admin-users`, `wp-admin-numbers`, `wp-admin-fs-lines` (the "FreeSWITCH lines" table; rows `wp-admin-fs-<extension>`), `wp-admin-threads`,
  `wp-admin-faxes`, `wp-admin-calls`, `wp-admin-transcripts` — the five
  section heads (accounts with live-session counts, the numbers
  inventory, every line's conversations, faxes, merged per-line CDRs
  and transcribed calls)
- `admin-thread`, `wp-admin-thread-head` — the read-only cross-line
  conversation (`GET /admin/threads/{id}`, partial at
  `GET /partials/admin/threads/{id}`); no composer, no owner actions
- row classes `wp-admin-user-row`, `wp-admin-number-row`,
  `wp-admin-thread-row`, `wp-admin-fax-row`, `wp-admin-cdr-row`,
  `wp-admin-call-row` — the greppable row vocabulary (the SSE-payload
  doctrine; the admin panel is not SSE-swapped, but the classes keep
  the surfaces greppable alike)

Attachment and fax-document links inside the admin views ride the
OWNER-scoped routes (`/attachments/{id}`, `/fax/{id}/document`); the
handlers grant cross-owner reads to admin sessions as a fallback after
the owner-scoped lookup misses.

## Conditional ids (passkey mode)

The passkey ceremony UI lives on the `/login` page (the ONE front
door), rendered by the cqrs-htmx loginpage library when the identity
layer is wired: `lp-login-form`, `lp-email`, `lp-login-btn`, `lp-error`
(plus the `loginpage-config` JSON blob its embedded nonce'd script
reads). That markup is library-owned contract — do not pin it beyond
presence checks. With the ceremony on the page, webphone's extension
form renders inside the break-glass disclosure (see the login-page
block above); the old island-card front-door link (`passkey-login`) is
retired with the card.

Settings passkey management (passkey mode on AND the signed-in
extension has a mapped account) renders `wp-passkeys-head`,
`wp-passkeys-empty` (mapped account, zero enrolled keys) and
`wp-passkeys-list` (the enrolled list with revoke buttons); absent
markup means the mode is off or the extension has no mapped account.

Settings agent-action history (D5; rows exist OR the textagent seam is
on) renders `wp-agent-audit-head` and either `wp-agent-audit-empty`
(no rows yet, seam on) or `wp-agent-audit-list` (the newest audit
rows); absent markup means the seam is off with no recorded history.

With the mode on, the extension login renders on the LOGIN PAGE inside
a `details` disclosure (summary: "Use extension and password instead")
but keeps its own ids and behavior unchanged (see the login-page block
above).

The standalone `/enroll` page (same gate) carries `enroll-view`,
`enroll-form`, `enroll-token`, `enroll-credential-name`,
`enroll-status`, `enroll-error` — a one-purpose surface with NO island
runtime; its module is `/assets/enroll/enroll.js`.

## Conditional ids (textagent seam)

These ids render ONLY when the deployment configures the supervised
text-agent seam (`textagent.url` + `textagent.secret_file`, auto-wired
by the stack's `services.telephony.textagent`); the always-on contract
above stays complete without them, and the E2E must not assume them:

- `wp-drafts` — the review panel section (its own 30 s poll at
  `GET /partials/messages/drafts` swaps it outerHTML)
- `wp-draft-count` — the pending-count badge
- `wp-draft-<id>` — one article per pending AI draft (Approve / Edit /
  Discard ride `POST /messages/drafts/<id>/…`)
- `wp-ai-draft` — the composer's on-demand-draft button class (both
  the new-conversation form and the reply composer)
- `wp-draft-mode` — the drafts panel's auto-reply mode selector
  (`POST /messages/drafts/mode` pins a runtime override; a
  `value="reset"` submit returns to the configured mode)

## Notes

### The dial pad is ONE node with two modes (2026-12-19)

`#keypad` is served VISIBLE (no `hidden` attribute) and lives in the
island between `#calls` and `#incoming-call`. At home its
`button[data-tone]` keys COMPOSE `#dest` (long-press `0` inserts `+`;
`.wp-dial-back` in the dial row deletes one digit — a class hook, not an
id). When `calls.js` moves the node into a focused card's
`.wp-call-sheet` (the keypad tool), the SAME keys send DTMF and the
`+` sublabel is display:none there. The mode is read from the DOM
position (`keypad.js` `keypadMode()`), so an E2E must place the node,
not set a flag: pad at home ⇒ tap composes the field; pad inside a
`.wp-call-sheet` ⇒ tap sends the tone.

### Routing page (served only with `routing.page_dir` — 2026-12-17)

With a page configured the shell carries one more nav link
(`a[data-tab="routing"]`, href `/routing`, group Calls) and the head links
`/routing.css`; the tab region is the deployment's own fragment
(`div.wp-routing`) inside the tab's own `#routing-panel` box, rendered
unescaped from a read-only directory the deployment fills. The
fragment's ids are the deployment's (prefix
`routing-`) and are deliberately NOT part of this contract. Without a page
none of this markup exists and `/routing` answers the styled 404.

### Served, not contracted: the palette disclosure (2026-11-07)

`wp-palette-open` is served on every signed-in page but is NOT in the pinned
block, because it is invisible to a pointer:fine desktop (app.css reveals it
only on `pointer: coarse`). It is a DISCLOSURE, so it carries
`aria-controls="wp-palette"` (the native `<dialog>` the shell builds on first
open) and `aria-expanded`, which `shell.js` keeps in step with the dialog —
`false` while closed, `true` while the palette covers the page. An E2E that
clicks it should assume nothing about the attribute until it has opened the
palette, and the dialog itself is JS-created, so it never appears in served
bytes.

### Optional integration ids (served only when configured — 2026-10-29)

Conditional by construction, so the E2E must not assume them:

- `wp-crm-context` — the CRM's context line under an open conversation's head
  (company, deals in flight, outstanding follow-up, last touch). Present ONLY
  when the optional CRM is configured AND publishes context for the caller;
  absent entirely for a disabled CRM, an unknown number, a CRM without the
  product, or an unreachable CRM. No empty shell is ever rendered.
- `.wp-crm-link` — a resolved caller's name rendered as a link into the CRM's
  own contact page (class, not id; it appears wherever the label is the
  contact name and the container is not itself a link: thread head, fax row,
  CDR row). Present ONLY when `crm.contact_url` is configured.

### Capability-conditional fax nodes (2026-10-30)

The fax panel obeys the deployment's declared lanes (`fax.send` /
`fax.receive`, unset = on), so the E2E must treat these as EITHER/OR, never
assume both:

- `.wp-compose-fax` — the outbound compose form. Present ONLY when
  `fax.send` is on.
- `.wp-fax-off` — the capability notice (`role="note"`, informational
  styling). Present when EITHER lane is off, naming the missing half. The
  smoke's `faxcap` scenario and `ui-capture.py --fax-off` assert the pair:
  notice present, form absent.
- The Settings fax row is UNCONDITIONAL (owner decision 2, 2026-10-30) and
  states both lanes in all deployments; its pill class
  (`wp-service-on`/`wp-service-off`) follows whether any lane is up.

### Live-call context slot (served only with the CRM seam — 2026-11-06)

- `wp-live-context` — the island aside's slot for the live call's CRM
  context (issue #10). Rendered ONLY when the CRM integration is
  configured; the shell fills it from `GET /partials/live-context?remote=…`
  and empties it when the last call ends. Most answers are EMPTY: the seam
  off, an unknown number, no published context or an unreachable CRM all
  render nothing inside the slot, so the E2E must assert presence-OR-empty,
  never content.
- `.call-card[data-remote]` — the island's live call card publishes its
  remote party as a data attribute; it is the ONE channel the shell reads to
  decide which number to ask about (shell.js must work when island scripts
  fail, so no island import).
- `.wp-live-context-head`, `.wp-live-context .wp-crm-context` — the head
  line naming the caller and the reused context strip inside the slot.

### Reports tab ids (served per tab — 2026-11-06)

The Reports tab (issue #12) is a pure fold of the call records the History
tab lists, so its ids render only for `GET /reports` and
`GET /partials/reports` — the E2E drives it by clicking the nav entry, never
by assuming the nodes on another tab:

- `reports-panel` — the tab's panel
- `.wp-stat`, `.wp-stat-value`, `.wp-stat-label` — the six-cell totals grid
  (calls, talk time, incoming, outgoing, answered, missed); `.wp-stat-alert`
  marks a non-zero missed count, and a zero never carries it
- `.wp-reports-row` — one ladder row (day, busiest hour, or top contact);
  `.wp-reports-row-pair` marks the bar-less rows so they collapse to two
  columns instead of leaving an empty track
- `.wp-budget-meter` (+ `.wp-budget-over` when the week overspends) — the
  optional weekly talk-time bar; present ONLY when
  `reports.weekly_talk_budget` is configured
- `.wp-reports-undated` — the honesty note naming records whose start could
  not be parsed (they still count in the totals)

### Layout ids (served, but NOT required — 2026-10-29)

These are in the served bytes of every signed-in shell but are deliberately
absent from the pinned block above: the block is "ids every served full shell
MUST carry", and a contract that grows every time a surface gains an
affordance stops being a contract. They are documented here so the E2E author
can find them:

- `wp-island` — the phone column (`<aside>`). Its width is the shell's
  `--island-w-*` token range; it is `display: none` while the root carries
  `wp-island-collapsed`, EXCEPT when it holds a live `.call-card` (a call
  always re-expands the column).
- `wp-island-toggle` — the header button that collapses/expands the phone
  column (rendered only when signed in; signed out the island IS the login
  card). `aria-controls="wp-island"`; `aria-expanded` is the state channel and
  is re-asserted on load so it matches the pre-paint class.
- `wp-new` — the top bar's round "+" (signed in only): `popovertarget` of
  `wp-new-menu`, the native popover listing "New call" and "New message"
  (`role="menu"`, one `button[role="menuitem"][data-new=call|message]` each;
  shell.js runs the choice and closes the menu).
- `wp-conversation-rail` — the Messages master pane (`<nav aria-label>`); one
  `a.wp-rail-row` per active conversation, the open one carrying
  `aria-current="page"`. Hidden below the `44rem` container threshold, where
  the conversation's "All messages" link is the way back.
- `wp-msg-detail` — the Messages conversation column (head + transcript +
  composer). The panel keeps its id `messages-panel`, which now names the
  master–detail CONTAINER rather than either pane.

Behaviour/rationale: AGENTS.md § Architecture invariants, first bullet.

### Runtime-created ids (NOT in the served-bytes block above)

The multi-call train (2026-10-26) adds ids the island creates at
runtime — they can never appear in the served bytes, so they stay out
of the pinned block and are documented here for the E2E and future
sessions:

- `wp-call-dock` — the call dock strip (JS-created when a second call
  goes live; removed again below two live calls)
- `wp-dock-chip-<callId>` — one dock chip per live call (stable per
  call, click = hold & take)
- `wp-captions-<callId>` — the caption strip wrapper (aria-hidden) on
  an ASR-enabled call card; the inner `call-transcript-<callId>` node
  carries the bounded line scrollback (`wp-caption-line` children)
- `wp-incoming-slot-<n>` — ringing-queue slots 2..N (rows carry the `wp-incoming-slot` class, the caller line `wp-incoming-slot-from`) inside
  `#incoming-queue` (slot 1 IS the pinned `#incoming-from` /
  `#accept-btn` / `#reject-btn` markup above)
- `wp-devices-btn` / `wp-devices` — the audio-devices trigger and its
  popover (`popover="auto"`, native Popover API; `popovertarget` is the
  implicit anchor). Inside: `audio-output` (speaker), `wp-mic-input`
  (microphone; `wp-mic-wrap` stays hidden until a physical input exists),
  `wp-devices-note` (the pick-applies-next-call note, shown only during a
  call) and `wp-devtest-btn`
- `wp-call-icons` — the hidden, server-rendered icon sheet the island's
  JS-built controls clone from (`span[data-icon=phone|mic|close|forward|
  keypad|speaker|play|pause]` > `svg.wp-icon`; templ-components icons)

### Call-surface class vocabulary (2026-12-02 rebuild)

The island's call card, the incoming takeover and the device popover
share ONE grammar (`callui.js` builds it, the PHONE ISLAND section of
`app.css` styles it): `.wp-call-head` > avatar (`.wp-avatar.wp-call-avatar`)

- `.wp-call-ident` (`.wp-call-name`, `.wp-call-number.wp-call-target`) +
  `.wp-call-dir`; `.wp-call-state > .call-state-text`; `.wp-call-controls`
  holding `button.wp-call-key[.mute-btn|.keypad-btn|.transfer-btn|.hold-btn|
.hangup-btn.wp-call-end]` (each `> .wp-call-key-face > svg` +
  `.wp-call-key-label`; the settled toggle state is `wp-on` + `aria-pressed`);
  `.wp-call-sheet` (one tool at a time: `#keypad` moved in, or
  `.transfer-row`); `.wp-call-foot` (volume); the transcript tools
  (`.transcribe-btn`, `.copy-transcript-btn`, `.clear-transcript-btn`)
  ride the captions strip's head in `.wp-captions-actions`, NEVER the key
  row (their text widths starved the keys to zero width). The takeover is
  `#incoming-call.wp-incoming` (fixed, document-level) and the shell dims
  under it through `html.wp-incoming-focus`. Renamed 2026-12-02, class only:
  `controls` → `wp-call-controls`, `call-state` → `wp-call-state`, `target` →
  `wp-call-target`, `incoming` → `wp-incoming`. `.call-card`, its
  `data-state` values and every id are unchanged. The settled card
  (`.call-card.wp-ended-card`, built by `calls.js` `morphToEndedCard` from
  `postcall.js`) replaces `.wp-call-controls`' children with rows: the
  outcome's action line `.wp-ended-actions` > `button.wp-call-redial` (Call
  again / Call back: first on a card that never connected, last on a card
  that did) + `.close-ended-btn`; `.call-note-row`; `.disposition-row`;
  `.summarize-btn`; the reason line `.call-reason-text` follows the state
  line (2026-12-28).

### Greppable SSE row classes on the templ-components v1.20.1 tree (2026-10-06)

`wp-thread-row` / `wp-bubble` (plus `wp-thread-rowwrap`, `wp-bubble-body`,
`wp-bubble-meta`) are the greppable row/bubble classes the E2E and the
AGENTS contract rely on for SSE fragments. They are authored in
`internal/web/views/messages.templ` and land in the served bytes through
the generated `messages_templ.go`. Verified on the v1.20.1 tree by
booting a fresh loopback binary, logging in, sending an outbound
message, and byte-grepping the SERVED payloads (not the source): the
thread list fragment contains `wp-thread-row` and the transcript page
contains `wp-bubble`. The templ-components v1.20.0 → v1.20.1 ride
therefore does not disturb the fragment contract; this note records the
coverage reasoning so future bumps can re-run the same probe.

### Conditional nav region (F19, 2026-11-07)

`#wp-nav` stays served on every full page (the post-login re-fetch and
the language switch target it), but its LINKS are session-conditional:
a signed-out page renders the region with zero `wp-nav-link` anchors —
the desk's tab row is for sessions that can use it, and the signed-out
main column (`wp-main-col wp-signed-out`) centers the welcome + login
stack instead. Pinned by `TestServedPageHoldsTheDomContract` (anonymous
page must be nav-free; the aria-current contract moved to the authed
page) and the smoke's nav-partial check.

### Train 2/3 structure classes (2026-11-12)

Served classes from the History-table/Reports-grid/Contacts-grid restructure
and the mobile Phone tab — documented, not pinned: the E2E may rely on them
only behind capability checks.

- `wp-table-wrap` (History) — the scroll-region wrapper (`role="region"`,
  `tabindex="0"`) around the CDR `<table class="wp-table">`; day groups are
  `<tbody>` sections headed by `th.wp-day-head` (the same class also styles
  the transcript rows' flex heads — dual display context by design).
  Narrow columns stack each row via `td[data-label]` + `::before content`.
- `wp-reports-grid` (Reports) — the dashboard wrapper; at wide tab columns
  the day/hour ladders sit side by side (`wp-reports-days`/`wp-reports-hours`
  modifiers). `wp-reports-empty` marks the undated EmptyState so auto-flow
  never splits it.
- `wp-contacts-grid` (Contacts) — auto-fill fitted grid (two-up desktop,
  one column narrow).
- `wp-nav-phone-group` / `wp-nav-phone-open` — the
  server-rendered Phone entry that LEADS the desktop rail (session only):
  a `button.wp-nav-link` view control (`aria-controls="wp-island"`, no
  `data-tab`, no `hx-get`) that expands a collapsed island and focuses
  `#dest`; its live-call badge `#wp-nav-phone-calls` is JS-created. Hidden
  at phone widths, where the bottom bar's Phone tab takes over.
- `wp-nav-phone` — the JS-created Phone VIEW-toggle button in the tab strip
  (mobile only; `display: none` at desktop widths). NOT a route: it carries
  `aria-pressed` (not `aria-current`), clears `wp-active` from `[data-tab]`
  links when pressed, and is re-installed after every nav morph swap, so an
  E2E must not assume a stable strip child count.
- `wp-phone-focus` — on `<html>` while the dialer focus is live: the tab
  content region hides (`#tab-content` + `#wp-tab-error`) and the island
  is the one body column; the NAV STAYS VISIBLE — it is the only way
  back, never hidden (the 2026-11-12 trap fix). Cleared by any real
  tab click (the document-level cleanup listener) and on second Phone tap.
- `wp-settings-account` (Settings) — the "My account" group (2026-11-18
  line-ownership model): served on EVERY signed-in Settings render. The
  identity paragraph (class `wp-settings-account`) names the mapped
  login (display name + email, admin chip) or renders bare for the
  classic extension login; the rows (`wp-row wp-account-line`) list the
  session's owned lines by their numbers (number-first, 2026-12-02;
  the bare extension only for a line without one) with the session's active
  line marked — the one place that answers "which numbers are mine".
  The island's line switcher stays JS-created (`#wp-ext-switch`, see
  the conditional notes) and now labels its options from the same
  `lines` wire.

### Voicemail read-state nodes (served per row, not required — 2026-12-07)

The Voicemail tab (`#voicemail-panel`, already contracted) serves per-row
read-state affordances that stay out of the pinned block. The panel re-fetches
on the `sse:voicemail` trigger (`hx-get="/partials/voicemail"`,
`hx-target="#tab-content"`, `hx-swap="morph:innerHTML"`), and idiomorph keeps
each row's audio element and its toggle alive across those morphs, which is
why the toggle gets a stable id. Conditional by construction, so the E2E must
not assume them:

- `vm-read-{uuid}`: the read-state toggle of each row (`vm-{uuid}`); its label
  names the state it will SET ("Mark read" on an unread row, "Mark unread" on
  a read one) and the click posts `POST /voicemail/read?uuid={uuid}&read=1|0`
  (the desired state) with a `morph:innerHTML` swap. Present ONLY when the
  phone API is configured and at least one message exists.
- `.wp-vm-read-all`: the count line's "Mark all read" button (class, no id);
  posts `POST /voicemail/read-all`. Present ONLY while at least one unread row
  exists; unread rows carry the `wp-unread` class and a "New" chip.
