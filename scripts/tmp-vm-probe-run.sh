#!/usr/bin/env bash
# Scratch runner (session-created; trash after use): the ui-capture PYSEL
# dance for scripts/tmp-vm-probe.py.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
PYSEL=$(nix build --no-link --print-out-paths --impure --expr '(builtins.getFlake "path:'"$(pwd)"'").inputs.nixpkgs.legacyPackages.x86_64-linux.python3.withPackages (ps: [ ps.selenium ])')
nix shell nixpkgs#chromium nixpkgs#chromedriver "$PYSEL" --command python3 scripts/tmp-vm-probe.py
