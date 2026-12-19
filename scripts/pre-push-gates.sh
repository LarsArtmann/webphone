#!/usr/bin/env bash
# pre-push-gates.sh — the mechanical ride-along battery, ONE command.
#
# Three lesson repeaters were caught only by CI after push: the
# errorfamily-registry freshness (TestErrorCodeRegistryIsFresh — a new
# code without its registry row reds the arch test), the art-dupl
# new-clone gate (a line-moving refactor re-keys a ruled twin), and the
# docs/artifact freshness class the 2026-11-10 rule-F glue and stale
# tw.css landed. This battery runs every push-critical gate LOCALLY so
# the surprise happens before the push, not after:
#
#   1. the tree-shape pins of internal/arch (errorfamily registry,
#      package depth budget, AGENTS.md ceilings)
#   2. art-dupl check (pinned v0.7.2, new-only vs the baseline)
#   3. changelog-guard (code-path deltas carry an [Unreleased] line)
#   4. templ-generate --check (views match the pinned compiler)
#   5. build-tw-css --check  (tw.css/login.css are fresh rebuilds)
#   6. docs-gates --check    (the docs battery, non-mutating mode, judged
#      through nix develop when nix is on PATH)
#
# Skippable per gate with --only a,b,c / --skip a,b,c. Exit 1 on the
# first red (fail fast — a red gate names its own fix).
#
# The battery judges the PUSHED commit, not the working tree: when the
# pre-push hook (.githooks/pre-push) names it in WEBPHONE_PUSH_SHA and the
# working tree is dirty, every gate runs in a detached worktree of exactly
# that sha, removed afterwards. Several sessions share this tree, so judging
# the working tree would fold their uncommitted edits into the verdict. A
# hand run (no sha in the environment) judges the working tree, which is
# what a session about to commit wants.
set -uo pipefail

cd "$(git rev-parse --show-toplevel)" || exit 1

# Hooks in .githooks/ only run when core.hooksPath names that directory;
# an unset key is how the battery stayed a written rule nobody saw.
if [ -z "$(git config --get core.hooksPath)" ]; then
	echo "WARN pre-push-gates: core.hooksPath is unset here, so the hooks in .githooks/ (pre-commit, commit-msg, pre-push) never run on a plain git commit or push." >&2
	echo "     fix: git config core.hooksPath .githooks" >&2
fi

# A session pushing from a plain shell must not get a false red from a missing toolchain.
if ! command -v go >/dev/null 2>&1; then
	if ! command -v nix >/dev/null 2>&1; then
		echo "pre-push-gates: neither go nor nix is on PATH; run inside 'nix develop'" >&2
		exit 1
	fi
	echo "pre-push-gates: go is not on PATH, re-running inside 'nix develop'"
	exec nix develop -c bash "$PWD/scripts/pre-push-gates.sh" "$@"
fi

ONLY=""
SKIP=""
for arg in "$@"; do
	case "$arg" in
	--only=*) ONLY="${arg#--only=}" ;;
	--skip=*) SKIP="${arg#--skip=}" ;;
	*)
		echo "usage: pre-push-gates.sh [--only=g1,g2] [--skip=g1,g2]" >&2
		exit 2
		;;
	esac
done

# The battery reads a working tree, and several sessions share this one: a
# push of commit X would be judged against X plus everyone's uncommitted
# edits, so a half-written file of another session reds a good push and an
# edit that only sits uncommitted greens a bad one. When the pre-push hook
# names the pushed sha and the tree is dirty, judge exactly that sha instead.
if [ -n "${WEBPHONE_PUSH_SHA:-}" ] && [ -n "$(git status --porcelain)" ]; then
	scratch="$(mktemp -d -t wp-pre-push-tree.XXXXXX)" || exit 1
	tree="$scratch/tree"
	trap 'git worktree remove --force "$tree" >/dev/null 2>&1; rmdir "$scratch" 2>/dev/null' EXIT
	if ! git worktree add --detach --quiet "$tree" "$WEBPHONE_PUSH_SHA"; then
		echo "pre-push-gates: cannot check out $WEBPHONE_PUSH_SHA into a detached worktree, so the pushed commit cannot be judged on its own" >&2
		exit 1
	fi
	echo "pre-push-gates: the working tree is dirty, so the battery judges commit ${WEBPHONE_PUSH_SHA:0:8} in a detached worktree"
	(
		cd "$tree" || exit 1
		# A scratch checkout gets its own GOCACHE (a house rule); the directory stays warm between pushes.
		export GOCACHE="${PRE_PUSH_GOCACHE:-${XDG_CACHE_HOME:-$HOME/.cache}/webphone/pre-push-gocache}"
		# Recursion guard: a fresh worktree is clean, but do not rely on that.
		unset WEBPHONE_PUSH_SHA
		bash scripts/pre-push-gates.sh "$@"
	)
	exit $?
fi

want() {
	local gate="$1"
	if [ -n "$ONLY" ]; then
		[[ ",$ONLY," == *",$gate,"* ]]
		return
	fi
	if [ -n "$SKIP" ]; then
		[[ ",$SKIP," != *",$gate,"* ]]
		return
	fi
	return 0
}

fail=0
run_gate() {
	local gate="$1"
	shift
	if ! want "$gate"; then
		echo "== $gate: skipped"
		return
	fi
	echo "== $gate"
	if ! "$@"; then
		echo "RED: $gate failed — fix before push (the gate's output names the fix)" >&2
		fail=1
		return 1
	fi
}

# env -u GOEXPERIMENT: the host-env leak flips encoding/json to v2 locally
# (AGENTS § Commands); the registry test must read the CI semantics.
# Three pins, not the registry test alone: the 2026-12-18 call-log train
# pushed red on the depth budget and the AGENTS.md ceiling while this
# battery was green, because this gate filtered to one test. The package's
# other tests walk `go list` for minutes; they stay with CI.
run_gate pins env -u GOEXPERIMENT go test -count=1 ./internal/arch/ -run 'TestErrorCodeRegistryIsFresh|TestPackageDepthBudget|TestAgentsMdStaysReadable'
# shellcheck disable=SC2016  # the $(go env GOPATH) must expand inside the nested bash -c, not here
run_gate dup bash -c 'command -v art-dupl >/dev/null 2>&1 || go install github.com/LarsArtmann/art-dupl/cmd/art-dupl@v0.7.2; "$(go env GOPATH)/bin/art-dupl" check . -t 1 --baseline-path .art-dupl-baseline.json'
run_gate changelog scripts/changelog-guard.sh
run_gate templ scripts/templ-generate.sh --check
run_gate twcss bash scripts/build-tw-css.sh --check
# The docs battery always judges through the devshell: PATH's host docs-gates
# can disagree with the flake's pin (the 2026-12-09 sighting, three hook reds
# against three devshell greens on one tree).
if command -v nix >/dev/null 2>&1; then
	run_gate docs nix develop -c bash scripts/docs-gates.sh --check
else
	run_gate docs bash scripts/docs-gates.sh --check
fi

if [ "$fail" -ne 0 ]; then
	echo "pre-push-gates: RED — the battery found drift before CI did"
	exit 1
fi
echo "pre-push-gates: all requested gates green"
