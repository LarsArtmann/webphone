# Phone call log into the CRM: the sync app and the ingest

The owner's cellular call history lands in the CRM through two halves:
an existing open-source app on the phone that reads Android's call log
and posts it, and this binary's ingest lane (`POST /hooks/calllog`,
`internal/calllog`), which journals every call on the CRM contact it
names. No new app is written (decision 2026-12-18).

- App: [MarkoBL/AndroidCallLogSync](https://github.com/MarkoBL/AndroidCallLogSync)
  (GPL-3.0, `minSdk 26`).
- Server: this repo. Config `calllog.device` plus `calllog.token` or
  `calllog.token_file` (the README's config table), or the NixOS front
  `services.webphone.calllog.{enable,device,tokenFile}`.

## What the app does

Verified from its source at `HEAD` on 2026-12-18 (`Sync.java`,
`SyncWorker.java`, `Config.java`, `SettingsFragment.java`,
`RandomString.java`, `AndroidManifest.xml`):

| Fact                                                                                                                                                                                                                                                                                                                                                                                       | Source                                                       |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------ |
| It POSTs a JSON array of `CallLog.Calls` rows: `ID`, `NUMBER`, `TYPE`, `DATE` (epoch milliseconds), `DURATION` (seconds), integers written bare.                                                                                                                                                                                                                                           | `Sync.java`                                                  |
| A `+` in a number becomes `00`; only digits, `#` and `*` survive; a number that ends up empty is skipped on the phone.                                                                                                                                                                                                                                                                     | `Sync.java`                                                  |
| Headers: `Device-Name`, `Device-Token`, `Device-Number`, plus `Test-Run: 1` on a test.                                                                                                                                                                                                                                                                                                     | `Sync.java`                                                  |
| The token is generated on the phone at first run: 32 characters from `0-9a-z`. The settings screen's `token` entry copies it. An app reset mints a new one.                                                                                                                                                                                                                                | `Config.java`, `RandomString.java`                           |
| The app saves its config only when `name` is changed, when an endpoint test answers 200, or on reset (v1.0.4, read 2026-12-23). Until then every read of the unsaved config mints a NEW random token, so the token shown changes each time the settings screen opens; and the 200 path saves a token other than the one it tested (it reads the config a second time). Set the name first. | `Config.java` (`load`, `newConfig`), `SettingsFragment.java` |
| The worker runs every 15 minutes while the network is up, and at once on a manual sync.                                                                                                                                                                                                                                                                                                    | `SyncWorker.java`                                            |
| A real run sends the rows with `_id > <cursor>`. The cursor starts at -1, which the first run reads as "the newest row only": history from before the install is never sent.                                                                                                                                                                                                               | `Sync.java`                                                  |
| Only HTTP 200 advances the cursor. Any other answer, and any exception, leaves it. The worker reports success to WorkManager either way, so the retry is the next period or the button.                                                                                                                                                                                                    | `Sync.java`, `SyncWorker.java`                               |
| Changing the endpoint field sends the WHOLE call log (`_id > 0`) as a dry run at once; the endpoint is saved only when that answers 200, and the response body is shown in a dialog. The `test` entry sends the same whole-log dry run. Neither saves the cursor.                                                                                                                          | `SettingsFragment.java`                                      |
| Settings entries, by key: `endpoint`, `sync` (on/off), `name`, `number`, `test`, `token` (copy), `last_id` (read-only), `reset`, `setup`, `lock` (freezes endpoint, name and number).                                                                                                                                                                                                      | `SettingsFragment.java`                                      |
| It trusts the system CAs only: the endpoint needs a publicly trusted certificate.                                                                                                                                                                                                                                                                                                          | `AndroidManifest.xml`                                        |

## What the ingest answers

| Status | Meaning for the app                                                                                                                                                                                                                                           |
| ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 200    | Every row of the batch is settled; the cursor advances. A dry run answers 200 too, with `"dry_run":true` in the body (the app saves a new endpoint only on 200, and its worker never sends a dry run).                                                        |
| 400    | The batch is not a JSON array of rows, or `Device-Name` is not the configured device: the token belongs to another phone's name.                                                                                                                              |
| 401    | `Device-Token` is missing or wrong.                                                                                                                                                                                                                           |
| 404    | No device is configured on the server.                                                                                                                                                                                                                        |
| 502    | The CRM failed mid-batch (down, 5xx). The rows it did not reach stay unsettled.                                                                                                                                                                               |
| 500    | The claims store failed. The rows it did not settle stay unsettled.                                                                                                                                                                                           |
| 503    | The batch exceeded one request's work bound (500 rows asked of the CRM, or 12 seconds), or holds a call dated more than 5 minutes ahead of the server's clock (a phone clock running fast). `Retry-After: 900`. The next request skips what this one settled. |

A settled row is one of four things, and only the first writes to the
CRM:

- **logged**: journaled on the contact that holds the number, with
  `source: calllog` and the ref `<device>:<row id>:<date>`.
- **unmatched**: no CRM contact holds the number. Nothing is created.
- **refused**: the CRM refused the call by one of its own rules (a
  contact marked do-not-contact).
- **unsupported**: a row this server cannot read (an unknown `TYPE`, a
  number without digits, such as a withheld caller). Settled again by
  the same decision on every resend, never stored.

## Setup order

The token is born on the phone, so the phone comes first. Steps 3 and 7
are production changes and stay the owner's call.

1. Install the app on the phone (a GitHub release APK or a build from
   the source) and open it: it asks for the call-log permission.
2. In its settings: set `name` FIRST, then tap `token` to copy the phone's
   token. The order matters: the app saves nothing until the name is
   changed (or an endpoint test answers 200), and every read of an unsaved
   config mints a new random token. A token copied before the name was set
   is dead the next time the screen opens, which reads as "the token
   changes every time". Set `name` to the device slug the server carries
   (`edge60`; lowercase letters, digits, `-`, `_`, at most 32 characters;
   the default is the phone's model with spaces, which the server refuses),
   leave the settings screen and come back: the token shown now stays until
   `reset`.
3. Server: put that token in a runtime file (mode 0600, one line) and
   configure the ingest: NixOS
   `services.webphone.calllog = { enable = true; device = "edge60"; tokenFile = "<that file>"; }`,
   or raw `calllog.device` + `calllog.token_file`. Deploy. The CRM
   server goes FIRST: it must already carry the sourced call event (CRM
   commit `d77fe223`, 2026-12-18) before this webphone is live. An older
   CRM door does not refuse the fields it does not know, so a webphone
   that is live first journals every phone call without its provenance
   and without the journal-level dedupe.
4. From OUTSIDE the server's network, probe the lane:
   `curl -s -o /dev/null -w '%{http_code}\n' -X POST https://<webphone host>/hooks/calllog`
   answers 401 once the token is configured (a request without one).
   A login redirect, an HTML page or a proxy's own 404 means the host
   does not forward `/hooks/calllog` to the webphone yet.
5. In the app: set `endpoint` to `https://<webphone host>/hooks/calllog`.
   The app at once sends its whole call log as a dry run and shows the
   report in a dialog; on 200 it keeps the endpoint.
6. Read the report (below). An empty `logged` with a large `unmatched`
   is normal: the CRM holds only the numbers the owner saved.
7. Switch `sync` on. The first real run sends the newest row only.

## Reading the report

The body is one JSON object (the app shows it verbatim):

```json
{
  "logged": 12,
  "skipped": 0,
  "unmatched": 140,
  "refused": 0,
  "unsupported": 3,
  "remaining": 0,
  "dry_run": true
}
```

- `logged`: rows this request journaled. In a dry run: the rows a real
  run would journal.
- `skipped`: rows an earlier request already settled.
- `unmatched`, `refused`, `unsupported`: settled without a journal
  entry. A dry run cannot see a refusal, so it reports 0 there.
- `remaining`: rows this request did not settle: past its work bound,
  or dated ahead of the server's clock. The app resends them with its
  next request.
- `dry_run`: nothing was written.

The server log carries the same counts per settled batch
(`calllog: batch settled`, `calllog: dry run`).

## The history before the install (the backfill)

The stock app never sends the rows before its first sync (the cursor
rule above). Two ways exist, in the order worth trying:

1. **The backfill script** (the CRM repo's `scripts/calllog-backfill.py`):
   it reads the same call log over ADB (`adb shell content query` on
   `content://call_log/calls`; the phone needs USB debugging and has to
   allow this computer), reduces every number exactly as the app does,
   pages the rows and posts them through this hook with the phone's own
   token, so every row settles under the ref the app would use and the
   phone's later sends skip it. No fork of the app is needed. Order:
   `plan` (the hook's dry run, writes nothing) for the counts, then
   `execute --yes`, then `verify` (the script reads the CRM journal
   read-only and holds it against its ledger). The script refuses to
   start unless the CRM's projection lag is 0, and it resends a page
   after the hook's 503. Whether a given phone lets the shell read the
   call log is inferred from the platform's permissions until the first
   phone answers rows; the script says so when it does not. Without a
   bound the whole call log goes; `--since YYYY-MM-DD` keeps the run to
   the calls of that day and later.
2. **Accept it**: history starts at the install. (A debug build of the
   app plus `run-as` can also reset the cursor to 0; that needs a
   build of the app from source.)

A backfill is a production write to the CRM journal, so it follows the
CRM's machine-surface rules (`docs/agent/MACHINE-SURFACE.md` there):
projection lag 0 before the first request and after the last one, and
a ledger per run. The ingest paces itself (50 ms between two journal
writes, at most 500 rows asked of the CRM or 12 seconds per request),
so a phone with a thousand matching calls takes a few requests.

## What resets and wipes do

- **App reset** mints a new token: the server's token file must follow,
  and the lane answers 401 until it does. It also drops the app's
  cursor, so the next real run sends the newest row only.
- **Clearing the phone's call history** restarts the call-log ids below
  the app's cursor. The stock app then sends nothing until the ids pass
  the old cursor again (its own limit; the fork's backfill action
  repairs it). On this side nothing is doubled and nothing is skipped:
  a settled ref carries the call's date, so a restarted id is a new
  call.
- **A second phone, or a reset phone**, with the same name and token:
  the hook answers 400 unless the app's `name` equals the configured
  device. Give a new phone its own name.
