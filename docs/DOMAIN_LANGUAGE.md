# Domain language — webphone's ubiquitous vocabulary

> STATUS: LIVING. Drafted 2026-09-23; ratified by owner order
> 2026-12-04 (the docs-health sweep that lists this file among the
> living docs to keep superb and up to date — this closes the
> ratify-vs-delete question in favour of keeping the glossary); last
> refreshed 2026-12-07 against the tree. History: since the 2026-10-14
> declarative trains (SUPERB E2.1) the core terms are Go-stable machine
> names, not prose.

One term, one meaning, everywhere (code, docs, UI copy, commits).
Terms the SERVER owns are Go-stable names; terms the USER sees are the
en/de UI strings' English anchors.

## The product and its surfaces

- **webphone** — the single binary: SIP call island + server-rendered
  tabs (Messages, Fax, Voicemail, History, Contacts, Settings) on one
  page.
- **the island** — the always-loaded SIP.js call surface OUTSIDE the
  tab region; it never unloads, so calls survive tab switches.
- **tab region** (`#tab-content`) — the swapped area; navigation
  morphs partials in place, never a full page load after boot.
- **shell** — the page frame around both: nav, badges, toasts, error
  banner. shell.js works even when island scripts fail.

## Identity and sessions

- **line** — one telephony identity: a PBX **extension** plus the
  **DID** it presents to the outside world. The owned unit of the
  product (`authmap.Line`, 2026-11-18): users OWN lines, sessions ACT
  on one line at a time (the **active line**), and the first owned
  line is a login's default. The switcher, whoami, Settings' "My
  account" group and the Admin inventory render from this one model —
  labeled by the number alone (number-first, 2026-12-02); the
  extension shows only in /admin and on a line that presents no number.
- **number-first** — identity is DECLARED as a phone number
  (owner ruling 2026-12-02): every human-facing surface names a line by
  its number, and the extension is an opaque handle that only `/admin`
  and the config surface show. **`domain.NumberIndex`** is the ONE
  number→extension reverse (built once at boot from `identities`; keys
  are the numbers' dialable form): the login door, the config validator
  and the NixOS module all resolve a typed number to the extension that
  registers it through it. A number two lines present is a split
  identity and refuses the boot.
- **extension** — the PBX phone identity ("1001"): the internal half
  of a line. No user table exists by design (split-brain refusal of
  the cqrs-htmx `setup` bundle — reinforced 2026-09-30 by the measured
  footprint refusal: +10.40 MB / +68.2% for the shell-only adoption).
- **directory password** — the PBX FreeSWITCH directory credential;
  proven by the island's SIP REGISTER, stored in the session row for
  the `/phone-api` proxy.
- **session** — the cookie-backed tab session; slides on activity,
  capped absolutely. `requireSession` self-gates handlers.
- **identity / DID** — the operator-configured `identities` map:
  which presented number a line sends as (owner-formatted, rendered
  verbatim; a line without one falls back to the bare extension — the
  ONE fallback rule). Feeds the self-send warning and the line model's
  DID half. **ownership** — the config join of humans to lines
  (`auth.users`); one home in code (`authwiring.mappedUsers`), a config edit
  never a UI flow.

### The ownership model at a glance (2026-11-18)

```
 operator feeds (config files)          ONE join (authwiring.mappedUsers)
 ┌───────────────────────────┐          ┌──────────────────────────────┐
 │ auth.users                │          │ authmap.User                 │
 │   email → extensions[]    │───┐      │   Email, DisplayName, Admin  │
 │ identities                │   ├──join──►Lines: []authmap.Line      │
 │   extension → DID         │───┤      │     Line{Extension, DID}     │
 │ extension_password_files  │   │      └──────────────┬───────────────┘
 │   extension → file        │───┘                     │
 └───────────────────────────┘                         ▼
                                          login mints session ON one line
                                          (the active line; switch moves it
                                          within the SAME owned set)

 surfaces (all render from the one model)
   whoami ………… active line's number, name when mapped
   switcher …… every owned line, by its number
   Settings ……"My account": identity + owned lines, active first
   Admin ……… users inventory (line chips) + numbers inventory
   session wire  lines[{extension, did}] — typed, no parallel lists
```

A human owns ≥1 line; a session acts on exactly one (the active
line); switching re-mints within the owned set and never crosses
owners. The classic extension login owns nothing in the map — its
session still names its one line (synthesized from `identities`).

## Telephony

- **call** — one island call leg. States: ringing/established/ending
  (the `data-state` chip).
- **CDR** — call detail record, served by the PBX's API; History's
  remote source. History is deliberately hybrid (local log + CDR).
- **DTMF** — in-call digits (`application/dtmf-relay`, `Signal=`
  form).
- **REFER / transfer** — server-side executed by FreeSWITCH; the
  browser sends REFER and reads the NOTIFY sipfrag verdict.
- **TURN REST credentials** — short-lived TURN passwords derived from
  the shared `turn_rest.secret` (HMAC); served via `/config.js`.

## Messaging, fax, voicemail

- **network** (`domain.Network`) — the transport a conversation rides:
  sms | signal | session | matrix, fixed at thread birth and deliberately
  distinct from the message's format.
- **address** (`domain.Address`) — the validated remote endpoint of a
  conversation; the network owns the rule and `ParseAddress` is the
  only door (an sms number, a Signal id, a Matrix `@name:server`).
- **channel** (`domain.Channel`) — the message FORMAT: sms (text) or
  mms (attachments). A Signal message with a photo is network=signal,
  channel=mms.
- **thread** — the server's term for one conversation with one remote
  address on one network, keyed (owner, network, remote)
  (`cqrs.ThreadStreamKey`; `domain.AppendToThread` owns the
  unread/lastActivity/auto-unarchive invariants). The UI copy says
  "conversation" (`threads.rail`, `threads.empty`).
- **bubble** — one message row in a thread; a **failed bubble** keeps
  the persisted provider reason + kind (`domain.FailureKind`:
  transient | rejected | provider) and retries only where
  `FailureKind.IsRetryable` says so.
- **verdict hook** — the provider's post-send verdict
  (`/hooks/{message,fax}/status`): `domain.Verdict` delivered | failed
  - reason, keyed by **provider_ref**; `domain.DeliveryAdvance` walks
    the `deliveryMoves` table with it (out-of-order verdicts legal).
- **fax job** — one outbound fax attempt with pages, PDF document,
  provider status (transmitted/failed); `faxMoves` + `FaxAdvance`
  own its lifecycle (inbound `received` is a fact, not a move).
- **voicemail summary / messages** — the PBX's mailbox views
  (`pbx.VoicemailSummary`, `pbx.VoicemailMessage`) over
  `/voicemail/{ext}/summary|messages` via the `/phone-api` proxy. The
  counts spell `new` (unread) and `saved` (read), the telephony stack's
  only spelling (a phantom `old` key, decoded 2026-09-18 to 2026-12-07,
  showed "0 saved" against every real PBX). The `voicemail` nudge fires
  for the message-list read and every write; the summary probe and the
  audio stream stay silent.
- **voicemail read state** — a message is unread or read; PLAYING it
  marks it read on the PBX through the desired-state route
  `POST /voicemail/read?uuid=…&read=1` (the thread flags' `on=N`
  convention: a retry re-asserts instead of toggling past its goal).
  The per-row toggle ("Mark read" / "Mark unread") reuses the route
  with `read=0|1`; "Mark all read" (`POST /voicemail/read-all`) marks
  every unread message of the mailbox. The UI shows a message read only
  after the PBX confirmed the write.

## The gateway seam

- **gateway** — the outbound transport: **loopback** (dev; everything
  "succeeds") or **webhook** (multipart POST + Bearer secret to a
  bridge; `{"provider_ref"}` receipt). One seam, two modes: the receipt's
  `gateway.Resolution` is `immediate` (the receipt IS the verdict) or
  `deferred` (the verdict hook follows).
- **bridge** — the stack-side `telnyx-webhooks` service that stands
  between webphone's webhook gateway and Telnyx. Its error strings are
  a wire contract (rendered verbatim).
- **refusal vs outage** — a provider 4xx ANSWER is user feedback (422
  with the provider's reason); transport failures and provider 5xx
  answers are system-side (502, retryable).

## Stores and their invariants

- **one-home helpers** — dedup-train extractions with exactly one
  definition and one contract test (listRows, makeSession,
  requireMultipartTo, applyStatusWebhook, hooks `decodeJSON`, …).
- **owner scoping** — every store row belongs to an extension; every
  query is extension-scoped.
- **domain event** — the journal's closed typed event set
  (`internal/domain/events.go`): `MessageReceived`, `MessageDeliveryAdvanced`,
  `ThreadFlagChanged`, `FaxAdvanced`. Deciders emit, projections read;
  no event exists outside the set.
- **personal contacts** — ONE home: the contacts aggregate in the
  journal world (system.db via `cqrs.Contacts`, owner-scoped); mutations
  answer bare 204 and the LIST is the only id source (the store mints
  ids, the island re-fetches).
- **shared contacts** — operator config, read-only for users.
- **idem key** — the 1h dedupe windows over one durable CAS home
  (`sys.Dedup()` in system.db, collection `webphone.idem`; plus
  `command_idem` for client keys). The hook window keys
  `<kind>/<provider_ref>`; the call lanes (the same `hooks.Gate` contract,
  `deps.CallsIdem`) key extension-first: `<ext>:summary:<callID>`
  (summary, review), `<ext>:<callID>:<disposition>`,
  `<ext>:<client key>` (calls); only successes are recorded — failures
  stay retryable. The in-memory map is the nil-window fallback and the
  test/rollback seam.
- **claim** — the call-log ingest's memory that a row is settled
  (journaled, unmatched or refused). A claim lives FOR GOOD on the same
  CAS home (collection `webphone.calllog`, `idempotency.Forever`), unlike
  the 1h idem keys: the sync app resends its whole tail until a request
  answers 200, so "already settled" must outlive every window.

## Live updates

- **hub / SSE events** — per-extension server-sent events
  (`/events`): `threads`, `thread`, `fax`, `voicemail`, `contacts`,
  `notes` (a **call note** — the per-owner, per-call note slot — was
  saved), `review` (a **call review** changed), `connected`. Payload-less
  events are **nudges**: consumers re-fetch
  with their own credentials.
- **morph surface** — any live-updated region swaps via
  `hx-swap="morph:innerHTML"`; stateful nodes inside must carry
  stable ids (idiomorph persists by id).

## Integrations

- **CRM seam** — optional read-only enrichment (`crm.url`/`crm.token`)
  - idempotent post-call journaling; a dead CRM never breaks a page.
- **call fact** (`crm.CallFact`) — one call as its reporter states it:
  who placed it, the number (verbatim), the seconds, the phone's
  disposition, and its provenance: the reporting seam (`webphone` or
  `calllog`), the call's ref at that seam, and when it happened. A
  complete provenance pair is idempotent at the CRM's journal: the same
  ref with the same facts journals once.
- **call-log ingest** — the seam that brings a phone's cellular call
  history into the CRM: the Android call-log sync app posts its unsynced
  rows to `POST /hooks/calllog` under its own device token; each row that
  names a CRM contact becomes one call fact on that contact, a number
  without a contact is settled unmatched, and nothing is ever created.
- **consuming stack** — nix-international-telephony: fronts the
  binary with TLS, proxies `/sip`, `/events`, `/phone-api`; pbx
  -artmann consumes the stack via a rev pin. Tri-repo chain.
