> [!NOTE]
> This filing was drafted by GLM-5.3-flash via Crush from an AI-run investigation, not at my request. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

## Problem

On 2026-12-26 a `buildflow --fix` run against LarsArtmann/webphone left `nix/packages.nix` with a BLANK templ source hash (`sha256-AAAA…=`) committed at HEAD, and the refill passes wrote WEBPHONE's vendorHash value into the TEMPL pin — both `vendorHash` attributes in the file ended carrying the identical `sha256-Yu9vc…`, which is impossible for two different dependency trees. The correct pre-run state was: templ source `4ARBfwLD…` + templ vendor `SI3Y7eqw…` (unchanged by that day's nixpkgs bump; both still build). The auto-commit daemon captured every intermediate state, so the whole sequence is preserved as evidence.

webphone's `nix/packages.nix` carries TWO `buildGoModule` packages in one file (`templ` at line ~32, `webphone` at ~line 165), each with its own `hash`/`vendorHash`.

## Evidence

Commit chain on LarsArtmann/webphone main (2026-12-26, times CET; all daemon commits):

| commit           | change to `nix/packages.nix` (templ block unless noted)                                    |
| ---------------- | ------------------------------------------------------------------------------------------ |
| `9952939b` 18:59 | both `hash` AND `vendorHash` blanked to `sha256-AAAA…=`                                    |
| `e15476ad` 18:59 | `vendorHash := 4ARBfwLD…` — the SOURCE hash's value, wrong field                           |
| `19da62b2` 18:59 | `hash := 4ARBfwLD…` (source hash restored)                                                 |
| `8aa80521` 18:59 | `vendorHash := SI3Y7eqw…` (correct templ vendor hash restored)                             |
| `51878b26` 19:36 | `hash` blanked AGAIN, and `vendorHash := Yu9vc…` — WEBPHONE's vendor hash (line 190 value) |
| `06237a18` 19:39 | `hash := 4ARBfwLD…` (source hash restored)                                                 |

End state after the run: templ `vendorHash = sha256-Yu9vc…` (wrong — it is webphone's), source hash restored. Verified correct pins empirically:

```console
$ nix build .#templ --no-link            # exit 0 with SI3Y7eqw restored
$ nix build .#webphone.goModules --no-link  # exit 0 with Yu9vc
```

Two attributes with different dependency trees cannot share one vendor hash, so the refill pass attributed a `got:` value to the wrong package (or copied the sibling's value). The run summary named the sub-steps that rewrote the file: `nix-hash-fix:fix-gomod-stale`, `fix-hash-mismatch`, `fix-stale-hash-drift`, `fix-stale-module`, `fix-vendor-inconsistency`.

## Repro gap

BuildFlow's own tests pass at HEAD (binary `e23ff3d` == HEAD for these files; no nix-hash-fix commits since):

```console
$ cd tools && GOCACHE=/tmp/bf-gocache go test ./providers/ -run 'Multipackage|Sibling|Canary' -count=1
ok  	github.com/larsartmann/buildflow/tools/providers	17.148s
```

So the observed sequence evades the existing multipackage/sibling/canary coverage. Variables I could not isolate: two packages in ONE file, a nixpkgs bump that changed NEITHER hash (both were stale-correct), and the daemon committing between repair sub-steps.

## What would have caught it

A final-state canary over the repaired file: (a) no `sha256-AAAA…=` placeholder survives, and (b) no two `vendorHash` values inside one file are equal. Both invariants were violated at committed HEADs (`51878b26` alone violates both) and the run still reported "nix-hash-fix: 1 fixed".

💘 Generated with Crush
