# The interactive development shell (default): Go 1.27 (the go.mod
# floor), templ, the Go LSP pair, and the linters — plus a minimal `ci`
# shell with only the build/test tools. GOTOOLCHAIN=local in both
# forbids toolchain downloads behind the user's back.
{
  perSystem =
    {
      config,
      pkgs,
      ...
    }:
    let
      # Shared across both shells so CI and the interactive shell cannot
      # drift on the Go pin or the toolchain policy (nix-review batch 2).
      # go.mod carries the 1.27.1 fleet floor (go-health v0.3.0 and the
      # cqrs-htmx v4.11.x train both require it); GOTOOLCHAIN=local
      # forbids toolchain downloads, so the shell must provide 1.27
      # itself. json/v2 shipped stable in Go 1.27: no GOEXPERIMENT since
      # 2026-09-22 (it had become a footgun — callers outside the shell
      # copied it into docs and scripts that then failed in-train).
      goTools = [ pkgs.go_1_27 ];
      goEnv = {
        GOTOOLCHAIN = "local";
      };
    in
    {
      # The Go LSP pair as ONE prebuilt output, for the project crushrc
      # (`scripts/lsp.sh` execs `$out/bin/gopls` straight from the store).
      # Why not `nix develop -c gopls` (the 2026-11-21..27 outage): every
      # server start then re-fetched and re-evaluated the flake — contending
      # for the flake's fetch lock against every other session's start —
      # AND the shellHook's banner lands on stdout, i.e. on the LSP wire
      # ahead of the first JSON-RPC frame, so the client closed the stream
      # ("initialize request failed: jsonrpc2: connection is closed") on
      # every attempt. Same Go pin and GOTOOLCHAIN policy as the shells:
      # scripts/lsp.sh exports GOTOOLCHAIN=local itself.
      packages.go-lsp = pkgs.buildEnv {
        name = "webphone-go-lsp";
        paths = [
          pkgs.go_1_27
          pkgs.gopls
          pkgs.golangci-lint-langserver
          # gopls drives the templ codegen through the go.mod-pinned CLI.
          config.packages.templ
        ];
      };

      devShells.default = pkgs.mkShellNoCC {
        packages = [
          config.treefmt.build.wrapper
          # The Go LSPs run inside the shell via the project crushrc:
          # the host toolchain is older than go.mod's 1.27.1 floor,
          # so bare gopls/golangci-lint fail every go list.
          pkgs.gopls
          pkgs.golangci-lint-langserver
          # The PINNED templ (nix/packages.nix) — matches go.mod's library
          # version, unlike nixpkgs' lagging pkgs.templ (pre-wave codegen).
          config.packages.templ
          pkgs.golangci-lint
          pkgs.esbuild
          pkgs.jq
          pkgs.nil
          pkgs.oxlint
          pkgs.vulnix
          # The docs-health battery (scripts/docs-gates.sh) — the SAME
          # derivation CI uses, so a green run here means a green run there.
          config.packages.docs-gates
          # dprint formats the markdown/json/yaml the battery judges; the
          # wrapper fail-closes when it is missing, and a CI runner has no
          # host dprint to inherit (local shells silently borrow
          # ~/.nix-profile). Pinning it HERE is what makes the battery
          # runnable outside this host at all. Formatting behavior comes
          # from the wasm plugins pinned in dprint.json, not the CLI, so
          # the nixpkgs build cannot drift from the host one.
          pkgs.dprint
          # go-licenses rebuilt on Go 1.27: the stock 2.0.1 rides go
          # 1.26.8, and its nixpkgs wrapper BAKES that GOROOT into the
          # binary — the package loader then dies (F1004, "crypto/mldsa
          # is not in std") on any dependency importing Go 1.27 stdlib,
          # which go-webauthn/webauthn (passkey train) does. buildGoModule
          # pins the compiler and its go arg (buildGo127Module carries
          # go_1_27 itself; the 2026-12-17 nixpkgs bump dropped the
          # package's own `go` arg, so passing one fails evaluation).
          (pkgs.go-licenses.override {
            buildGoModule = pkgs.buildGo127Module;
          })
          # codespell in the shell so BuildFlow's on-demand step runs the
          # REAL binary (it honors .codespellrc; BuildFlow's built-in
          # fallback scanner does not — 3894 vendor/noise findings,
          # T14 2026-09-30). statix + deadnix: the nix-review follow-ups
          # (TODO row) want them one command away.
          pkgs.codespell
          pkgs.statix
          pkgs.deadnix
          # The bandit triage runner, PINNED via this flake's locked
          # nixpkgs (the gate-setup residue row: a bare `bandit` PATH hunt
          # rode whatever the host had; 1.9.4 here matches BuildFlow's
          # runner so findings agree). The top-level attr (python3.14)
          # rides the SAME version — the python312Packages spelling now
          # refuses to EVALUATE: its docs closure pulls
          # python3.12-sphinx-9.2.0, which the new nixpkgs problems
          # handler rejects outright.
          pkgs.bandit
          # The island type gate: `tsc -p . --noEmit` inside the shell is
          # the only authority over the island tree — editors run
          # TypeScript 5.x and report phantom errors against a project
          # checked by the 7.x pin. nodejs is the SAME pin the island-js
          # flake check uses, so `node --test` locally and in CI cannot
          # drift.
          pkgs.typescript
          pkgs.nodejs
        ]
        ++ goTools;
        env = goEnv;
        # Discoverability (2026-10-28): the three gates a contributor needs
        # are not guessable from the package list — the type gate is not a
        # `go` subcommand, and the island specs run under node.
        # STDERR on purpose (2026-11-27): `nix develop -c <cmd>` runs this
        # hook too, and anything echoed to stdout lands on <cmd>'s stdout —
        # a protocol-speaking child (an LSP server on stdio) then dies on
        # the banner as its first frame.
        shellHook = ''
          echo "webphone dev shell — $(go version | cut -d' ' -f3)" >&2
          echo "  type gate : tsc -p . --noEmit        (the ONLY authority; see docs/type-gate.md)" >&2
          echo "  island    : node --test --test-force-exit internal/web/assets/island-tests/*.test.mjs" >&2
          echo "  go tests  : go test -count=1 ./..." >&2
          echo "  format    : nix fmt      everything: nix flake check" >&2
        '';
      };

      # A minimal CI shell: only the build/test tools (Go, templ) with
      # no interactive LSP/editor tooling, so the CI job enters a small
      # closure quickly. python3 is here for the live smoke
      # (scripts/webphone-smoke.py is stdlib only): CI used to run it via
      # `nix run nixpkgs#python3`, i.e. the FLOATING registry nixpkgs
      # beside this pin, so the interpreter could move under a commit
      # that changed no input (fixed 2026-12-05).
      devShells.ci = pkgs.mkShellNoCC {
        packages = goTools ++ [
          config.packages.templ
          pkgs.golangci-lint
          pkgs.python3
        ];
        env = goEnv;
      };
    };
}
