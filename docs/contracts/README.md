# Wire contracts

The machine-to-machine contracts of the webphone binary live here as a
committed, regenerated artifact:

- `asyncapi.yaml` — the AsyncAPI 3.0 document declaring every lane the
  consuming stack and the native shells build against: the five
  secret-gated `/hooks/*` ingest lanes (ring, message, fax, fax/status,
  message/status), the phone call-log lane (`/hooks/calllog`, under the
  phone's own Device-Token, never the gateway secret), the gateway
  acceptance receipt (`{"provider_ref"}`),
  and the per-extension SSE stream kinds.

## One source of truth

The document is **generated from the handler wire types** (via
`go-cqrs-lite/catalog`) — the same Go structs the handlers decode. It is
never hand-edited; a payload change is a code change plus a regen:

```console
nix develop -c go run ./cmd/webphone contracts   # writes docs/contracts/asyncapi.yaml
```

The freshness gate in `nix flake check` regenerates and diffs — a dirty
tree means the committed contract rotted against the code.

## Consumers

- **pbx-artmann's `telnyx-webhooks.py` bridge** — the Telnyx webhook
  lanes and the receipt envelope it answers with.
- **The FreeSWITCH dialplan** — the `/hooks/ring` wake lane
  (ring-while-closed; the dialplan must never depend on push health, the
  lane answers 202 inertly when push is unconfigured).
- **The Android call-log sync app** (MarkoBL/AndroidCallLogSync) — the
  `/hooks/calllog` ingest lane: a JSON array of call rows under its own
  Device-Token; 200 only once every row is settled, which is the only
  answer the app advances its cursor on.
- **webphone-android** — the push-device registry and the ring contract
  its CallStyle notification rides, plus the `draft_ready` push fact
  (M14): an internal-only device payload riding the SAME transports and
  registry (no HTTP surface of its own, hence nothing in either
  document — the payload shape is pinned by `internal/push` tests).

## The split rule

Browser-facing JSON belongs in the served **OpenAPI** document
(`/openapi.json`, `internal/server/apidocs.go`); machine-to-machine
lanes (`/hooks/*`, gateway receipt, SSE) belong in **this** AsyncAPI
document. One seam, one document, never both — a lane documented in the
wrong file is a bug, not redundancy. Related: the passkey/SSO surfaces
are **conditional** (registered only when `auth.passkey.*` / SSO is
configured, styled 404 otherwise) and therefore deliberately absent from
both documents — a disabled deployment must not promise a surface it
does not mount.

## Consumer wire fixtures (`wire/`)

`wire/*.json` are byte-pinned payload EXAMPLES rendered by the same
`webphone contracts` command, from the same pure payload builders and
wire structs the senders/handlers marshal
(`internal/push/fixtures.go`, `internal/server/wirefixtures.go`) — the
keys are the contract, the values are fixed fakes. They cover what the
documents structurally describe but the consumers byte-verify:

- the ring/ring_end/draft_ready facts on BOTH transports (FCM data
  envelope incl. android priority; ntfy publish body incl. the
  compact-JSON `message` field, title, priority, tags) — pinned
  nowhere else, since they are transport-internal (no HTTP surface);
- the two `sessionIdentity` credential arms (`password` legacy vs
  `sip_credential` brokered — the exactly-one rule; the brokered
  fixture also pins the typed `lines[{extension,did}]` ownership list,
  2026-11-18 — the uncorrelatable `numbers`/`extensions` pair is gone);
- the push-device registration request the shell ENCODES.

`webphone-android` vendors these into its JVM tests
(`scripts/sync-wire-fixtures.sh` there; `WEBPHONE_DIR` overridable) so
field drift reds a local test on either side — the server side rides
the same `contracts-fresh` gate as this document. Change a mirrored
wire shape ⇒ regenerate here AND re-vendor there (see the release
runbook's android leg). The push-device LIST response stays
intentionally unfixed (the shell never reads it; its shape lives in
the served OpenAPI document).

## Conditional GET on the served document

`/openapi.json` is generated (stable bytes per build) and fetched with
`Cache-Control: no-cache`, so every consumer revalidation used to cost
the full document body. It now carries an ETag (go-etag/server
middleware) and answers a matching `If-None-Match` with a bodyless
`304 Not Modified` — send the served ETag (weak candidates accepted,
RFC 7232 weak comparison) and revalidation is free. The middleware
mounts on exactly two routes — this document and
`/manifest.webmanifest` — so the mount IS the skip set: the no-store
fences on session/credential surfaces are untouched by construction
(pinned by `TestConditionalGETRootDocuments`, which also asserts
`/config.js` carries no ETag). `/version` deliberately has no ETag: a
one-line string is not a revalidation cost worth the mechanism.

## One home each: why there are THREE catalog builders

webphone declares three catalogs and that is the ruling, not an
accident (2026-10-24): `internal/domain.BuildCatalog` (the EventCatalog
federation — domain-seam events; domain cannot import server, and the
hub consumes it), `internal/server/apidocs.go` (the served OpenAPI —
references session/api handler DTOs, so it MUST live in server), and
`internal/server/wirecontracts.go` (this document's AsyncAPI source —
references hooks + gateway wire types, likewise server-owned). A merge
would either invert an import edge or split-brain a lane; the shared
parts (title/version consts, the split rule) stay documented here.

## The vendored catalog frontmatter contract

`catalog-frontmatter.v2.schema.json` in this directory is the
BYTE-IDENTICAL dist artifact of the hub's merge-gate schema, vendored
because the hub publishes at `https://catalog.home.lan/contracts/…` —
a LAN name GitHub runners cannot resolve. The first CI run of the
`catalog-contract` job failed on exactly that DNS (2026-11-19), so CI
validates the export against this pinned copy while local runs may
still pass `--contract <live URL>` to probe hub drift (this host
resolves the hub). Refresh ritual when the hub bumps its contract
version: fetch the new `v<N>` artifact into this directory, update the
CI `--contract` path, and keep the old copy until no exporter targets
it. Provenance of the current copy: fetched 2026-11-19, sha256
`d626ab6a14d0e607605c34743d03769380ebee9a0e1623a0dad203c6dc9baf14`.

## The hub lint tree is the RESOURCE ROOT (one level too high breaks refs)

The hub's `lint-sources.sh` scans the lint tree a source declares, and
that tree must be the RESOURCE ROOT exactly as the exporter writes it
(webphone: `work/lint/webphone/eventcatalog`). A lint.tree pointing one
level too high (the export dir instead of the resource root) breaks the
linter's owner-ref resolution for trees that declare user resources:
every message page fails `refs/owner-exists` though the page sits right
there (hub-side find 2026-10-19; user-less trees pass vacuously, which
is why a month of green nightlies never saw the class).
