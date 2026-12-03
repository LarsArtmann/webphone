# Domain language — webphone's ubiquitous vocabulary

> STATUS: DRAFT created 2026-09-23; RATIFICATION MEMO appended
> 2026-10-14 (SUPERB train E2.1). The owner decision — ratify vs
> delete — is MINTED, not self-answered. If the owner prefers
> absence, delete this file and record the ruling in ROADMAP.

## Ratification memo (drafted 2026-10-14 — owner question, unanswered)

**The decision:** ratify this glossary as the ubiquitous-language
artifact (one term, one meaning, across code/docs/UI copy), or delete
it and record the absence as accepted.

**What changed since the draft was written:** the 2026-10-14
declarative/DDD trains made this vocabulary load-bearing in code.
These terms are now Go-stable machine names, not prose:

- `FailureKind` (`transient`/`rejected`/`provider`) + `IsRetryable`
- `Verdict` (`delivered`/`failed`) and `DeliveryAdvance`
- `AppendToThread` (unread/lastActivity/auto-unarchive invariants)
- `faxMoves`/`FaxAdvance` (outbound lifecycle vs inbound fact)
- `gateway.Resolution` (`immediate`/`deferred`)
- the closed event set (`MessageReceived`,
  `MessageDeliveryAdvanced`, `ThreadFlagChanged`, `FaxAdvanced`)

**If ratified:** one refresh pass aligns the sections below with those
names (several entries predate them), AGENTS links here as the
language home, and future sessions check new domain terms against it.

**If deleted:** the machine vocabulary keeps working unchanged (the
code is the truth either way); what is lost is the single prose anchor
that keeps code, docs, and UI copy using the same words — the 2026-09
review series found three different names for the session-expiry
concept before this file existed.

**Cost either way is small; the value question is owner taste.** The
memo deliberately does not pick.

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

- **thread** — one remote number's message conversation (SMS+MMS).
- **bubble** — one message row in a thread; a **failed bubble** keeps
  the persisted provider reason + kind and retries only where
  retryable.
- **verdict hook** — the provider's post-send verdict
  (`/hooks/{message,fax}/status`): delivered | failed + reason,
  keyed by **provider_ref**.
- **fax job** — one outbound fax attempt with pages, PDF document,
  provider status (transmitted/failed).
- **voicemail summary / messages** — read-only views over the PBX's
  mailbox API (`*97`).

## The gateway seam

- **gateway** — the outbound transport: **loopback** (dev; everything
  "succeeds") or **webhook** (multipart POST + Bearer secret to a
  bridge; `{"provider_ref"}` receipt). One seam, two modes.
- **bridge** — the stack-side `telnyx-webhooks` service that stands
  between webphone's webhook gateway and Telnyx. Its error strings are
  a wire contract (rendered verbatim).
- **refusal vs outage** — a provider 4xx ANSWER is user feedback (422
  with the provider's reason); transport failures and provider 5xx
  answers are system-side (502, retryable).

## Stores and their invariants

- **one-home helpers** — dedup-train extractions with exactly one
  definition and one contract test (listRows, pbx.do, makeSession,
  requireMultipartTo, applyStatusWebhook, …).
- **owner scoping** — every store row belongs to an extension; every
  query is extension-scoped.
- **personal contacts** — ONE home: the per-extension SQLite store;
  mutations answer bare 204 and the LIST is the only id source.
- **shared contacts** — operator config, read-only for users.
- **idem key** — the in-memory 1h dedupe memory: `hooksIdem`
  (`<kind>/<provider_ref>`) and `callsIdem` (`<ext>:<uuid>`); only
  successes are recorded, failures stay retryable.

## Live updates

- **hub / SSE events** — per-extension server-sent events
  (`/events`): `threads`, `thread`, `fax`, `voicemail`, `contacts`,
  `connected`. Payload-less events are **nudges**: consumers re-fetch
  with their own credentials.
- **morph surface** — any live-updated region swaps via
  `hx-swap="morph:innerHTML"`; stateful nodes inside must carry
  stable ids (idiomorph persists by id).

## Integrations

- **CRM seam** — optional read-only enrichment (`crm.url`/`crm.token`)
  - idempotent post-call journaling; a dead CRM never breaks a page.
- **consuming stack** — nix-international-telephony: fronts the
  binary with TLS, proxies `/sip`, `/events`, `/phone-api`; pbx
  -artmann consumes the stack via a rev pin. Tri-repo chain.
