#!/usr/bin/env bash
# Self-healing buildflow wrapper (plan T20/T21, 2026-09-20; always-reexec
# 2026-12-17).
#
# Why this exists: the host exports GOEXPERIMENT=jsonv2 and older toolchains,
# and buildflow's preflight states the CALLER's shell wins over project-side
# env — a bare `buildflow` runs the host's tools instead of the flake's. The
# docs-gates provider is the sharp edge: it exec's `docs-gates` from PATH
# (its SDK provider cannot see BuildFlow's tool_paths), and the host system
# binary's audit-all disagrees with the flake pin (405 vs 0 findings on this
# tree, AGENTS.md "PROVIDER-PATH GOTCHA"). So the wrapper ALWAYS re-executes
# inside `nix develop -c` when the flake is present: one pinned toolchain for
# Go, templ, golangci-lint and docs-gates alike.
#
# Gate promotion (T21): unless steps were requested explicitly (-s), the
# wrapper appends the secret and spelling scans that fast-mode skips, so
# ONE command runs the full quality story.
set -euo pipefail
cd "$(dirname "$0")/.." || exit 1

RUN=(buildflow)
if [[ ! -f flake.nix || ! -f go.mod ]]; then
	exec "${RUN[@]}" "$@"
fi
if [[ -z "${WEBPHONE_BUILDFLOW_REEXEC:-}" ]] && command -v nix >/dev/null; then
	echo "re-executing via nix develop -c for the flake-pinned toolchain ..." >&2
	RUN=(nix develop -c buildflow)
	export WEBPHONE_BUILDFLOW_REEXEC=1
fi

EXPLICIT_STEP=false
for arg in "$@"; do
	case "$arg" in
	-s | --step) EXPLICIT_STEP=true ;;
	esac
done
if [[ "$EXPLICIT_STEP" == true ]]; then
	exec "${RUN[@]}" "$@"
fi

"${RUN[@]}" "$@"
EXTRA=()
buildflow list steps 2>/dev/null | grep -q gitleaks && EXTRA+=(gitleaks)
buildflow list steps 2>/dev/null | grep -q codespell && EXTRA+=(codespell)
# One --step per invocation, chained: the CLI REJECTS a repeated --step
# flag ("pflag last-wins would have run only the last one"), so the old
# two-flags-in-one-call shape refused the whole scan (2026-11-21, the
# 2.15.0 attempt-4 gates died on this AFTER every gate had passed).
# set -e keeps the fail-fast: a failed scan aborts the wrapper.
for extra in "${EXTRA[@]}"; do
	"${RUN[@]}" -s "$extra"
done
