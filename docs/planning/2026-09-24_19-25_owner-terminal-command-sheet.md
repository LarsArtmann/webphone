# Owner-terminal command sheet (2026-09-24, v2.8.0 cycle — updated 2026-09-30)

> HISTORICAL SNAPSHOT (docs-health v11 sweep, 2026-12-04): the owner-terminal command sheet of the v2.8.0 cycle; v2.8.0 shipped 2026-09-30 (CHANGELOG § [2.8.0], tag `v2.8.0`). Kept for evidence; the commands were not re-verified, and the current release ritual lives in `docs/release-runbook.md`.

Everything an assistant cannot run itself: pbx-artmann AGENTS forbids
assistant ssh/deploy, and host-root operations are owner-only. Commands
are copy-paste ready; run in order. Item 0 was URGENT — the host's nix
is down until it runs (as of 2026-09-26 it is healed, see the STATUS
note in §0).

## 0. URGENT: restore host nix (binfmt directory vanished; UPDATED 2026-09-25 with the verified root cause)

> STATUS 2026-09-26: healed on this host — `/run/binfmt/aarch64-linux`
> symlink in place (planted 2026-09-25 05:32) and `nix build
> nixpkgs#hello` verified green 2026-09-26; skip to §1. The DURABLE fix
> below stays open: the hand-rolled store-path pin in `nix.conf` rots
> on the next GC of that path or a reboot without tmpfiles rules.

`/run/binfmt` disappeared (~19:10 on 2026-09-24) while the kernel
still has aarch64 emulation registered; EVERY nix build on this host —
`nix develop`, `nix build`, VM tests, release gates — fails with
`getting attributes of path "/run/binfmt": No such file or directory`.
Client-side options (extra-platforms, sandbox) are restricted for
untrusted users, so only root heals it.

Root cause (verified 2026-09-25 ~04:30, cross-checked with the stack
session's forensics): the kernel binfmt entry `aarch64-linux` names
`/run/binfmt/aarch64-linux` as its interpreter, `/etc/nix/nix.conf`
pins `extra-sandbox-paths = /run/binfmt /nix/store/31rksc1wkr54dadg615g1qd0rxk9gnk6-qemu-aarch64-binfmt-P`
— but this generation's tmpfiles.d carries NO binfmt rules, and
`systemd-binfmt.service` "finished OK" at the 22:35 reboot without
creating anything. **A service restart heals nothing.** Plant the
interpreter symlink by hand (paths verified live on this host):

```console
sudo mkdir -p /run/binfmt
sudo ln -s /nix/store/31rksc1wkr54dadg615g1qd0rxk9gnk6-qemu-aarch64-binfmt-P/bin/qemu-aarch64-binfmt-P /run/binfmt/aarch64-linux
ls -la /run/binfmt        # must show aarch64-linux -> the qemu binary
nix build nixpkgs#hello  # sanity: any nix build must work again
```

Durable fix (pick one, host config): switch the host to
`boot.binfmt.emulatedSystems = [ "aarch64-linux" ]` so nixpkgs owns
the tmpfiles rules (survives reboots), or drop aarch64 emulation and
remove `/run/binfmt` from `extra-sandbox-paths`. Rot risk while the
hand-rolled pin stays: the hard store path in nix.conf breaks builds
again whenever a GC collects it.

## 1. Deploy the released chain to prod (M1, TODO row "Deploy the released chain")

STATUS 2026-11-06 (docs-health v8 re-verification): **DISCHARGED — prod runs
v2.9.0.** `GET https://pbx.artmann.tech/version` answers
`{"version":"v2.9.0","commit":"2d25c3f7…","commitDate":"2026-11-02T04:50:42Z",
"goVersion":"go1.27.3"}`. The commands below are the v2.8.0-era shape, kept
because the ritual they encode (test → smoke → switch) is still the one the
release runbook prescribes; the CURRENT step list is
[docs/release-runbook.md](../release-runbook.md).

UPDATE 2026-09-30: **v2.8.0 is CUT and the stack is relocked** (webphone
signed tag pushed, stack `3afcf57` carries the lock bump + caddy guard
fix, browser E2E + webphone VM test + stack flake check green). The
chain is READY — deploy straight to v2.8.0 (prod was v2.6.0 on that date):

```console
cd ~/projects/pbx-artmann && nixos-rebuild test --flake .#pbx --target-host root@pbx.artmann.tech
# then, if the smoke below is green:
nixos-rebuild switch --flake .#pbx --target-host root@pbx.artmann.tech
```

## 2. pbx-artmann relock ritual (AFTER the v2.8.0 stack bump landed — stack `3afcf57` is pushed and ready)

Per docs/release-runbook.md — ALWAYS `git rev-parse`, never typed:

```console
cd ~/projects/nix-international-telephony && git rev-parse HEAD   # <- new stack rev
cd ~/projects/pbx-artmann
# swap the rev in flake.nix's telephony URL, then:
nix flake update telephony
nix run .#lock-drift-probe
nix build .#nixosConfigurations.pbx.config.system.build.toplevel
nix build .#nixosConfigurations.pbx-aarch64.config.system.build.toplevel  # NOT --system
# verify the webphone unit's ExecStart store path MOVED vs the last build, then commit
```

## 3. Post-deploy verification (M1 tail, from the webphone repo)

STATUS 2026-11-06: the version assertion below targets v2.8.0 because that was
the release in flight; the LIVE chain is v2.9.0, so run it as
`--expect-version 2.9.0`.

```console
python3 scripts/webphone-smoke.py --base https://pbx.artmann.tech --expect-version 2.9.0
```

Then the live self-send check (needs a real extension session):
sign in, self-send an SMS to the PBX DID — with 2.8.0 (as with the
staged 2.7.0 content) the send is refused LOCALLY (train C): expect
the 422 banner "messages cannot be sent to your own number" AND the
failed bubble in the thread (evidence row).

One more 2.8.0-visible check: type a shared-directory contact's name
into the dial destination — the typeahead must offer it (the
capitalized-wire bug silently hid every shared contact; fixed by
`e43fea8`). NEW in 2.8.0: `curl https://pbx.artmann.tech/version` now
reports `commit` + `commitDate` — the store-path chain-verification
dance is retired.

## 4. Outbound SMS bridge failure on prod (M3, TODO row "Outbound SMS bridge failure on prod")

webphone-side classification is correct since `1d53f44`/`6ac8962`; the
root cause is stack-side. Triage pack (assembled 2026-09-30 from the
stack's `modules/telephony/messaging.nix` + `telnyx-webhooks.py`; the
bridge prints its OWN actionable fix strings — read them first):

```console
# 1. Is the unit even up? (Restart=on-failure, so a crash-loop shows here)
systemctl status telnyx-webhooks.service

# 2. The evidence grep (bridge logs "telnyx-webhooks: <event> <details>")
journalctl -u telnyx-webhooks.service --since today | grep -Ei 'sms|422|error'

# 3. Restart after any cred fix
sudo systemctl restart telnyx-webhooks.service
```

Decision tree — match what you saw:

| Observation                                                                                         | Meaning                                                   | Fix                                                                                                                                                      |
| --------------------------------------------------------------------------------------------------- | --------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Unit `failed`/crash-looping, log says `telnyx_api_key is not configured`                            | Telnyx V2 API key file empty/placeholder                  | Create a key at portal.telnyx.com, write to `/var/lib/telephony-secrets/telnyx_api_key` (root, 0600), restart                                            |
| Log says `webphone_secret credential is missing`                                                    | Shared gateway secret missing/mismatched                  | Write it to `/var/lib/telephony-secrets/webphone_gateway_secret` — must EQUAL `WEBPHONE_GATEWAY__WEBHOOK_SECRET` in the webphone env file — then restart |
| Unit up, but webphone send gets 502 "gateway" fast, bridge log shows connection refused to webphone | Bridge cannot reach `WEBPHONE_URL`                        | Check `webphone.service` is up and `messaging.webphoneUrl` points at it                                                                                  |
| Bridge log shows Telnyx 401/403 on the outbound POST                                                | Telnyx rejecting the key                                  | Rotate the API key, update the cred file, restart                                                                                                        |
| 422 "messages cannot be sent to your own number" on a self-send                                     | NOT a failure — train-C local refusal (expected ≥ v2.7.0) | None; this also closes the self-send banner browser check                                                                                                |
| Provider text `40310`/self-DID rejection on v2.6.0                                                  | Known pre-2.7.0 self-send lane                            | None; disappears with the release-tail deploy                                                                                                            |

After any fix: send a test SMS from the web UI to a REAL external
number (not the PBX DID — that is the self-send lane above). Then
record the root cause in the TODO_LIST SMS-bridge row + the stack
runbook § "Webphone error contract" side.

## 5. OWNER-calls batch session (M16, TODO row "OWNER-calls batch session")

One sitting, briefing ready at
`docs/planning/2026-09-22_13-50_owner-calls-briefing.md` (~15 original

[Pointer 2026-11-14: the briefing is superseded — answer in the sitting
pack `docs/planning/2026-11-07_21-30_owner-sitting-pack.md` (58 rulings,
the briefing folded into its §F).]

- 3 CRM + the newer g1/g2/g3/art-dupl/webhook/idem additions).
  Decisions land back into TODO_LIST.

## 6. Release announcements (M17, TODO row "Post the release announcements")

Drafts for v2.1.0–v2.3.0, v2.5.0, v2.6.0 AND v2.7.0 live at
`docs/announcements/` (v2.7.0 = `2026-09-24_v2-7-0_drafts.md`, `357ffec`).
Owner picks channels, approves wording, decides the disclosure posture.
