> [!NOTE]
> This filing was drafted by GLM-5.3-flash via Crush from an AI-run investigation, not at my request. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

## Problem

Since ~2026-12-26 (the host's nixpkgs moving to the revision that added the `problems.handlers` evaluation gate), buildflow's auto-detected `lychee` and `pyupgrade` steps fail at PROVISIONING time in every consumer repo I run: the tools' `nix-shell` dies evaluating `python3.12-sphinx-9.2.0`, which current nixpkgs marks `unsupportedPython` and — with the new problems handler — REFUSES to evaluate outright:

```console
$ nix eval --impure --raw --expr '(import <nixpkgs> {}).python312Packages.sphinx.outPath'
error: Refusing to evaluate package 'python3.12-sphinx-9.2.0' …
  - unsupportedPython (kind "broken"): sphinx-9.2.0 not supported for interpreter python3.12
```

The failure is not the tools themselves (`nix-shell -p pyupgrade` succeeds — its own closure evaluates fine) but whatever package set the provisioning shell composes: one of its members evaluates the refusing sphinx and the whole `nix-shell` derivation dies. Observed in LarsArtmann/webphone's buildflow runs (2026-12-26 19:27, both steps):

```console
✗ lychee: tool lychee failed during execution: … wait for lychee: exit status 1
  error: Refusing to evaluate package 'python3.12-sphinx-9.2.0' … unsupportedPython
✗ pyupgrade:repair: tool pyupgrade failed during execution: … exit status 1
  (same refusal, same trace: evaluating attribute 'nativeBuildInputs' of derivation 'nix-shell')
```

BuildFlow's locked nixpkgs (rev `23bf3288`) and webphone's newer one (`cdaea047`) both carry the refusal — I verified `python312Packages.sphinx.outPath` refuses under each — so this is the nixpkgs problem-handler mechanism, not a lock drift. Baseline for comparison: the same steps ran green for weeks (webphone's buildflow baseline: lychee 4.2 s, pyupgrade 0.8 s) before the registry moved.

## What would unblock consumers

Either provision these tools from a package set whose closure does not evaluate `python312Packages.sphinx` (pin the interpreter that still evaluates — py3.14's sphinx evaluates and builds fine; only the py3.12 pairing is refused), or evaluate the provisioning shell with the problems handler demoted (`nixpkgs.config = { problems.handlers.sphinx.unsupportedPython = "warn"; }` — the refusal's own remediation hint), so a docs-only package cannot kill a code tool's shell.

Workaround in the meantime (webphone, dated skip entries in `.buildflow.yml`): skip `lychee` + `pyupgrade`; the lychee link gate is preserved via `release.sh` running `nix run nixpkgs#lychee` directly.

💘 Generated with Crush
