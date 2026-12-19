# AGENTS.md carve evidence: the 2026-12-18 call-log ingest train's rule

**What this is.** Text moved VERBATIM out of `AGENTS.md` on 2026-12-18:
the call-log ingest train's rule bullet (about 2.7 KB) left the file
within a few hundred bytes of its 160,000-byte readability ceiling
(`TestAgentsMdStaysReadable`), so the bullet keeps the rule and this
file keeps the record. Nothing below was reworded; the passage stands
in a fenced code block, because the text is dense with adjacent inline
code spans and dprint's paragraph reflow eats the spaces around them
(the 2026-12-17 carve's rule-F damage class). The no-loss proof is
`scripts/agents-md-carve-check.sh cf3827a3 --evidence docs/evidence`
(cf3827a3 is the pre-carve revision).

## The call-log ingest's contract record (the integrations bullet)

Rule that stayed (AGENTS.md, the integrations section): the ingest
journals a phone's calls as sourced calls and claims every settled row
for good after the journal write. The status table and the phone recipe
live in `docs/calllog-sync.md`; the rest of the contract is this record.

```text
- **Phone call-log ingest** (2026-12-18, `internal/calllog` + `POST /hooks/calllog`): the Android call-log sync app (MarkoBL/AndroidCallLogSync) on the owner's phone posts its unsynced rows (a JSON array of CallLog.Calls columns; numbers bare or quoted) under its OWN `Device-Token`, never the `/hooks/*` secret (that one could inject SMS and fax callbacks). Every row that names a CRM contact journals ONE call through `crm.CallFact` with its provenance (`source: calllog`, `source_ref: <device>:<row id>:<date>`, `occurred_at`; the date rides in the ref because a cleared or reset call log restarts the ids); every settled row (journaled, unmatched or refused) is claimed FOR GOOD on the CAS home (collection `webphone.calllog`, `idempotency.Forever`) because the app resends its whole tail until a request answers 200; an unreadable row is settled by the same cheap decision on every resend and never claimed. Claim order is Seen, journal, then Record, never CheckAndRecord first (a crash between claim and journal would strand the row; the CRM's ref dedupe is the second fence); one ingest at a time (the Service gate); media that flowed reports `unknown`, never `answered` (the disposition doctrine). Contract: 404 unconfigured (`calllog.device` + `calllog.token`/`calllog.token_file`, all-or-nothing with a configured CRM), 401 wrong token, 400 a `Device-Name` that is not the configured device or a malformed batch, 200 only when EVERY row is settled, 503 + Retry-After past one request's work bound (`calllog.MaxWorkRows` 500 work rows / 12 s, 50 ms between journal writes) and for a call dated more than 5 min ahead of the server clock (held, never refused for good: the CRM's future budget would refuse it and a refusal settles), 202 for a dry run (`Test-Run`), 502 CRM outage, 500 claims-store outage; 200 for a dry run too (`Test-Run`, `dry_run: true` in the body: the app saves an endpoint only when its test of it answers 200, and its worker never sends Test-Run, so no cursor rides on that answer). `crm.Resolver.Lookup` (a miss vs a failure) is the ingest's read and since this train the island lanes' too: a failed lookup answers 502 there instead of passing for an unknown number (before, every call during a CRM outage was dropped silently and its key recorded as delivered); island reports carry `source: webphone` + `source_ref` (the key; a disposition correction `<call id>:<verdict>`), so a retry that outlives the local window journals nothing at the CRM. Recipe for the phone and the backfill: `docs/calllog-sync.md`.
```
