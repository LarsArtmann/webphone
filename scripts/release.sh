#!/usr/bin/env bash
# Release runbook for webphone — the dance that cut v2.0.0/v2.1.0, as one command.
#
# Usage:
#   scripts/release.sh X.Y.Z          # real release (gates run, tag pushes)
#   scripts/release.sh X.Y.Z --dry-run
#   scripts/release.sh X.Y.Z --resume-tail
#     Resume AFTER a stalled post-tag tail: the tag on origin is the
#     evidence steps 1-5 passed, so they are skipped (HEAD must BE the
#     tag commit — clean clone per the runbook) and only the remainder
#     runs: lychee, stack, aarch64, gh release.
#
# Preconditions you must do BEFORE calling this (runbook step 1):
#   - CHANGELOG: fold [Unreleased] into a dated "## [X.Y.Z] - YYYY-MM-DD" section
#   - FEATURES/TODO_LIST/ROADMAP synced, docs committed
#
# What this script does (runbook steps 2-8, fail-fast):
#   clean tree + main + synced with origin, tag free, CHANGELOG section exists
#   -> bump flake.nix webphoneVersion (package version AND /version ldflags)
#   -> gates: buildflow (no result cache), go test, nix flake check, smoke,
#      vulnix (runtime-closure advisory scan, network)
#   -> annotated tag, push main + tag, ls-remote verify
#   -> lychee link check (after push so the new tag links resolve)
#   -> stack: relock webphone input, commit, browser E2E + webphone VM test
#      + nix flake check, push
#   -> aarch64: cross-build package + island-lint check
#   -> gh release with the CHANGELOG section as notes
set -euo pipefail

VERSION="${1:-}"
DRY_RUN=0
RESUME_TAIL=0
for arg in "${@:2}"; do
	case "$arg" in
	--dry-run) DRY_RUN=1 ;;
	--resume-tail) RESUME_TAIL=1 ;;
	*)
		echo "unknown flag: $arg (usage: $0 X.Y.Z [--dry-run] [--resume-tail])" >&2
		exit 2
		;;
	esac
done
if [ -z "$VERSION" ]; then
	echo "usage: $0 X.Y.Z [--dry-run] [--resume-tail]" >&2
	exit 2
fi
VERSION="${VERSION#v}"
TAG="v$VERSION"
REPO="$(cd "$(dirname "$0")/.." && pwd)"
STACK="${WEBPHONE_STACK_DIR:-$HOME/projects/nix-international-telephony}"

step() { printf '\n== %s ==\n' "$*"; }
run() {
	if [ "$DRY_RUN" = "1" ]; then echo "  [dry-run] $*"; else "$@"; fi
}

# Scrub the WEBPHONE_RELEASE_* overrides out of the environment BEFORE
# any child process runs: the app's env parser maps every WEBPHONE_*
# variable onto a config key, and a leaking variable fails
# TestLoadCleanConfigWarnsNothing inside the gates (2026-11-08, the
# 2.10.0 train: RELEASE_SKIP_VERSION_GUARD; re-fired 2026-11-21 by the
# 2.15.0 attempt-2 launch carrying RELEASE_MAX_LOAD into the go-test
# child). load_gate reads the scrubbed copy; the version guard keeps its
# own later scrub (nothing WEBPHONE_* parses before it).
release_max_load="${WEBPHONE_RELEASE_MAX_LOAD:-}"
unset WEBPHONE_RELEASE_MAX_LOAD
release_load_wait="${WEBPHONE_RELEASE_LOAD_WAIT_SECS:-}"
unset WEBPHONE_RELEASE_LOAD_WAIT_SECS

# Load precondition (2026-09-23 tail lesson: two E2E marker-stalls at host
# load 60-174 were load-shaped, not code-shaped; a quiet-host check is
# cheap and masks nothing, where an E2E auto-retry would mask real
# regressions — chosen as the default pending owner ratification, 02:47
# §g1). Waits for drain instead of sampling once (2026-11-21, the v2.15.0
# lesson: after the script's own ~25 min of gates, a single 1-min sample
# sits in the gate residual and a re-run paid the whole gates again):
# polls every 30s until the 1-min average drops below the bar, capped at
# WEBPHONE_RELEASE_LOAD_WAIT_SECS (default 1800). The 1-min average is
# itself a 60s mean, so one below-bar reading is already "sustained".
# Override the bar deliberately via WEBPHONE_RELEASE_MAX_LOAD=999.
load_gate() {
	local max="${release_max_load:-8}"
	local wait_max="${release_load_wait:-1800}"
	local interval=30
	local waited=0 one five
	while :; do
		read -r one five _ </proc/loadavg
		if awk -v l="$one" -v m="$max" 'BEGIN { exit !(l + 0 < m + 0) }'; then
			echo "ok: host load $one (< $max) after ${waited}s of waiting"
			return 0
		fi
		if [ "$waited" -ge "$wait_max" ]; then
			echo "host load $one >= $max for ${waited}s (cap ${wait_max}s): the browser E2E and VM tests are timing-sensitive under contention. Wait for sustained quiet, raise the cap with WEBPHONE_RELEASE_LOAD_WAIT_SECS, or the bar with WEBPHONE_RELEASE_MAX_LOAD." >&2
			exit 1
		fi
		echo "  load $one >= $max — waiting for drain (${waited}s/${wait_max}s cap, 5min: $five)"
		sleep "$interval"
		waited=$((waited + interval))
	done
}

# The daemon commits continuously; the gates take tens of minutes. A
# dirty tree AT TAG TIME means the tag would carry swept content nobody
# reviewed mid-release (2026-09-22: f50e825 landed between tag push and
# lychee) — fail and let the human inspect before re-running.
assert_clean_tree() {
	[ -z "$(git status --porcelain)" ] || {
		echo "tree went dirty mid-release (auto-commit daemon?): inspect git status, then re-run — the tag must not silently carry swept content" >&2
		exit 1
	}
}

# Host health preflight (2026-09-24/25 outage: /run/binfmt vanished ~19:10
# and every nix build on the host died for 9+ hours with a cryptic
# 'getting attributes of path "/run/binfmt"' MID-GATE — after buildflow had
# already burned a full cycle. The kernel's binfmt_misc registration
# survives; the generation CANNOT recreate the symlink: its tmpfiles.d
# carries no binfmt rules and systemd-binfmt.service "finished OK" at the
# 22:35 reboot without creating it, so a service restart heals nothing —
# the interpreter symlink must be planted by hand (see the message).
# Failing EARLY turns that into an actionable message instead of a
# mid-gate cryptic death.
assert_binfmt() {
	if [ "$DRY_RUN" != "1" ] && [ ! -e /run/binfmt ]; then
		fix_bin="$(ls -d /nix/store/*-qemu-aarch64-binfmt-P/bin/* 2>/dev/null | head -1)"
		echo "host nix is broken: /run/binfmt is missing, so every nix build on this host fails (the generation cannot recreate it — restarting systemd-binfmt heals nothing). Fix (root): sudo mkdir -p /run/binfmt && sudo ln -s ${fix_bin:-<qemu-aarch64-binfmt-P binary>} /run/binfmt/aarch64-linux — full story + durable fix: docs/planning/2026-09-24_19-25_owner-terminal-command-sheet.md §0" >&2
		exit 1
	fi
}

cd "$REPO"

# --resume-tail (2026-11-21, §e-1 of the 19:50 report): a stalled
# post-tag tail used to cost a full re-run of steps 1-4 (~25 min of
# gates) because RESUME_TAG alone only skipped the tag push. The tag on
# origin IS the evidence steps 1-5 passed, so the tail mode skips
# straight to the remainder (lychee, stack, aarch64, gh release). The
# tail must verify the SHIPPED tree: HEAD must BE the tag commit (the
# runbook's clean-clone ritual), because step 8 builds the working tree.
if [ "$RESUME_TAIL" = "1" ]; then
	step "1-5/9 skipped (--resume-tail: tag $TAG on origin is the evidence)"
	assert_binfmt
	git fetch origin --tags --quiet
	if ! git ls-remote --tags origin "refs/tags/$TAG^{}" | grep -q .; then
		echo "--resume-tail: tag $TAG is not resolvable on origin — nothing to resume from (run a full release instead)" >&2
		exit 1
	fi
	tag_commit="$(git rev-parse -q --verify "$TAG^{}" || true)"
	if [ -z "$tag_commit" ]; then
		echo "--resume-tail: tag $TAG not present locally after fetch" >&2
		exit 1
	fi
	if [ "$(git rev-parse HEAD)" != "$tag_commit" ]; then
		echo "--resume-tail: HEAD $(git rev-parse --short HEAD) is not the $TAG commit $(git rev-parse --short "$tag_commit") — run from a clean clone at the tag (runbook ritual) so the tail verifies the shipped tree" >&2
		exit 1
	fi
	[ -z "$(git status --porcelain)" ] || {
		echo "tree not clean" >&2
		exit 1
	}
	RESUME_TAG=1
	echo "ok: resuming the tail at the shipped tree $TAG ($(git rev-parse --short HEAD))"
else
	step "1/9 preconditions"
	[ -z "$(git status --porcelain)" ] || {
		echo "tree not clean" >&2
		exit 1
	}
	[ "$(git branch --show-current)" = "main" ] || {
		echo "not on main" >&2
		exit 1
	}
	assert_binfmt
	git fetch origin --tags --quiet
	# Unpushed-commits preflight (2026-09-30, T6 of the pareto plan): the
	# ritual must fail LOUDLY on unpushed local state instead of pinning it
	# into a tag. ls-remote is the remote truth; the fetched ref alone can
	# lag a racing daemon push.
	remote_main="$(git ls-remote origin refs/heads/main | cut -f1)"
	local_main="$(git rev-parse main)"
	if [ "$local_main" != "$remote_main" ]; then
		if git merge-base --is-ancestor "$remote_main" "$local_main" 2>/dev/null; then
			echo "main is AHEAD of origin ($(git rev-list --count "$remote_main..$local_main" 2>/dev/null || echo '?') unpushed commit(s)) — push first; the tag must not pin unpushed state" >&2
		else
			echo "main diverged from origin/main — fetch/rebase before releasing" >&2
		fi
		exit 1
	fi
	RESUME_TAG=0
	if git rev-parse -q --verify "refs/tags/$TAG" >/dev/null; then
		if git ls-remote --tags origin "refs/tags/$TAG" | grep -q .; then
			echo "tag $TAG already on origin: resuming after step 5 (stack, aarch64, gh release) — gates re-run; pass --resume-tail to skip them"
			RESUME_TAG=1
		else
			echo "tag $TAG exists locally but not on origin; delete it first (git tag -d $TAG)" >&2
			exit 1
		fi
	fi
	echo "ok: clean main at $(git rev-parse --short HEAD), $TAG is free"

	# Version-binding guard (2026-10-01 nix-review batch): flake.nix
	# webphoneVersion is a manual single point of failure — nothing else
	# checks it against git tag history. Before the step-3 bump the binding
	# MUST equal the newest tag's version, or the previous release's flake
	# bump was never tagged (drift the eval can never see). False-positive
	# edge: a deliberate bump-before-tag commit trips this by design
	# (that IS the drift being surfaced); override with
	# WEBPHONE_RELEASE_SKIP_VERSION_GUARD=1.
	flake_version="$(sed -n 's/.*webphoneVersion = "\([^"]*\)".*/\1/p' flake.nix | head -1)"
	tag_version="$(git describe --tags --abbrev=0 2>/dev/null || echo '')"
	tag_version="${tag_version#v}"
	# Unset the override BEFORE any child process runs: the app's env parser
	# maps every WEBPHONE_* variable onto a config key, so a leaking
	# RELEASE_SKIP_VERSION_GUARD becomes an unknown-config-key WARN that
	# fails TestLoadCleanConfigWarnsNothing inside the gates (observed
	# 2026-11-08, the 2.10.0 train).
	skip_version_guard="${WEBPHONE_RELEASE_SKIP_VERSION_GUARD:-0}"
	unset WEBPHONE_RELEASE_SKIP_VERSION_GUARD

	if [ "$skip_version_guard" != "1" ] && [ -n "$tag_version" ] && [ "$flake_version" != "$tag_version" ]; then
		echo "flake.nix webphoneVersion='$flake_version' but the newest tag is 'v$tag_version': a flake bump was never tagged, or this is a bump-before-tag commit. Reconcile before releasing (override: WEBPHONE_RELEASE_SKIP_VERSION_GUARD=1)." >&2
		exit 1
	fi
	echo "ok: flake.nix webphoneVersion=$flake_version matches newest tag v$tag_version"

	# Eval precondition (2026-11-21, 07-44 report §f 21): step 1 checked
	# preconditions, not tree health — an eval-red main once passed every
	# check here and burned a full buildflow cycle before step 4's
	# `nix flake check` caught it. Eval constructs nothing and is cheap
	# next to the gates; fail HERE instead.
	run nix flake check --no-build

	step "2/9 fold-check: CHANGELOG has a dated $VERSION section"
	grep -q "^## \[$VERSION\] " CHANGELOG.md || {
		echo "CHANGELOG has no '## [$VERSION] - date' section; fold [Unreleased] first (runbook step 1)" >&2
		exit 1
	}
	echo "ok"

	step "3/9 version bump: flake.nix webphoneVersion = $VERSION"
	if grep -q "webphoneVersion = \"$VERSION\";" flake.nix; then
		echo "already $VERSION"
	else
		if [ "$DRY_RUN" = "1" ]; then
			echo "  [dry-run] sed flake.nix webphoneVersion -> $VERSION + commit 'release: $TAG'"
		else
			sed -i "s/webphoneVersion = \"[^\"]*\";/webphoneVersion = \"$VERSION\";/" flake.nix
			git add flake.nix
			git commit -m "release: $TAG"
		fi
	fi

	step "4/9 gates (fail-fast)"
	# scripts/buildflow.sh, NOT bare buildflow (attempt-1 trap, 2026-09-24):
	# the wrapper re-execs inside `nix develop -c` when the ambient go is below
	# the go.mod floor — a bare call launched outside a develop shell fails all
	# Go steps on the host's older GOTOOLCHAIN=local go. The wrapper also
	# appends the gitleaks/codespell scans that fast mode skips (T21).
	run env BUILDFLOW_NO_RESULT_CACHE=1 scripts/buildflow.sh
	# Same trap class for the direct go call: webphone-smoke.py self-heals the
	# same way, and `nix develop -c` is cheap here (the preflight above already
	# proved nix works; the devShell is cached) — so the test suite runs on the
	# go.mod-floor toolchain no matter how this script was launched.
	run nix develop -c go test -count=1 ./...
	run nix flake check
	run python3 scripts/webphone-smoke.py
	# Vulnix cadence (TODO row closed 2026-09-20): every train scans the
	# RUNTIME closure. Range-matched findings against patched nixpkgs versions
	# (the glibc class) trip this — triage against the locked tree's patch level
	# before shipping, as documented in AGENTS.md.
	run nix run .#vulnix

	step "5/9 tag + push + verify"
	if [ "$RESUME_TAG" = "1" ]; then
		echo "skipped: $TAG already pushed"
	else
		if [ "$DRY_RUN" != "1" ]; then
			assert_clean_tree
		fi
		# Signed tags (plan T27c): the release is an artifact others may
		# clone — a GPG signature makes provenance checkable offline
		# (the daemon's sweep commits already sign, so the key exists).
		run git tag -s "$TAG" -m "webphone $TAG"
		if [ "$DRY_RUN" != "1" ]; then
			git tag -v "$TAG" >/dev/null 2>&1 || {
				echo "tag $TAG did not verify against a trusted key" >&2
				exit 1
			}
		fi
		run git push origin main "$TAG"
		if [ "$DRY_RUN" != "1" ]; then
			git ls-remote --tags origin "refs/tags/$TAG^{}" | grep -q . || {
				echo "tag $TAG not resolvable on remote (peeled object missing)" >&2
				exit 1
			}
			echo "remote has $TAG"
		fi
	fi
fi

step "6/9 link check (after push so the new tag links resolve)"
# The owner's PRIVATE repos 404 for an unauthenticated checker — those
# links are verified by `gh` credentials elsewhere; exclude them rather
# than teaching every release about each one. NOTE quoting: this string
# is single-quoted, so it must carry exactly ONE backslash before the
# dot — `\\.` reaches lychee as an escaped BACKSLASH (matches nothing)
# and the private repos 404 the train (killed 2.10.0 AND 2.12.0).
run nix run nixpkgs#lychee -- --exclude '^https://github\.com/LarsArtmann/(projects-management-automation|nix-international-telephony|pbx-artmann)/' .

step "7/9 stack: relock, gates, push ($STACK)"
[ -d "$STACK" ] || {
	echo "stack dir missing: $STACK" >&2
	exit 1
}
[ -z "$(git -C "$STACK" status --porcelain)" ] || {
	echo "stack tree not clean" >&2
	exit 1
}
# Pin the TAG, not the branch tip: the deprecated --update-input alias
# is a full flake update, so a resume hours after the tag push would
# re-lock the stack to whatever landed on main since (observed
# 2026-11-11: the tip had gained an unverified refactor whose race
# tests fail — the lock-move-guard refused the sweep commit and the
# guard message is what caught the drift). The tag exists by step 5,
# so the tag URL is always resolvable here.
run bash -c "cd '$STACK' && nix flake lock --override-input webphone github:LarsArtmann/webphone/$TAG"
if [ "$DRY_RUN" != "1" ]; then
	git -C "$STACK" add flake.lock
	git -C "$STACK" diff --cached --quiet || git -C "$STACK" commit -m "chore: bump webphone input to $TAG"
fi
if [ "$DRY_RUN" != "1" ]; then
	load_gate
fi
run bash -c "cd '$STACK' && nix build -L .#telephony-browser"
run bash -c "cd '$STACK' && nix build -L .#checks.x86_64-linux.telephony-webphone"
run bash -c "cd '$STACK' && nix flake check"
run bash -c "cd '$STACK' && git push"

step "8/9 aarch64 cross-builds"
run nix build .#webphone --system aarch64-linux
run nix build .#checks.aarch64-linux.island-lint
if [ "$DRY_RUN" != "1" ]; then
	# Untrusted-client trap: --system is a RESTRICTED nix setting. An
	# untrusted client gets "ignoring the client-specified setting
	# 'system'" and may silently build the DEFAULT system with EXIT=0 —
	# a false-green aarch64 gate. Verify the produced ELF by its machine
	# bytes (e_machine at file offset 0x12): b700 = EM_AARCH64,
	# 3e00 = EM_X86_64. Never trust the exit code alone.
	aarch64_bin="$(nix build --no-link --print-out-paths .#webphone --system aarch64-linux)/bin/webphone"
	machine="$(od -An -tx1 -j18 -N2 "$aarch64_bin" | tr -d ' \n')"
	if [ "$machine" != "b700" ]; then
		echo "aarch64 guard: ELF machine bytes are '$machine', want 'b700' (EM_AARCH64) — the cross-build silently produced a different architecture (untrusted-client --system trap)" >&2
		exit 1
	fi
	echo "aarch64 guard: ELF machine bytes are b700 (EM_AARCH64)"
fi

step "9/9 GitHub release"
if [ "$DRY_RUN" = "1" ]; then
	echo "  [dry-run] gh release create $TAG --verify-tag --title $TAG --notes <CHANGELOG $VERSION section>"
else
	notes="$(mktemp)"
	# Literal prefix match, NOT a dynamic regex: as a regex, the heading
	# `## [2.4.0]` makes the brackets a one-char class ({2,.,4,0}) that
	# never matches the literal heading — the bug that shipped
	# v2.3.0/v2.4.0 with empty release notes (audit 2026-09-20). The
	# 2026-09-20 "fix" (escaped brackets through -v) only works on awks
	# whose string parser PRESERVES unknown escapes: host gawk 5.4.1
	# warns and DROPS the backslash, collapsing back into the class bug
	# (found 2026-09-25 pre-tag — 0 extracted lines). index() is literal
	# substring matching in every awk; == 1 anchors it to the line start.
	awk -v want="## [$VERSION]" '
    index($0, want) == 1 {on=1; next}
    /^## / && on {exit}
    on {print}
  ' CHANGELOG.md >"$notes"
	# Belt and braces: refuse to publish tag notes that came out empty.
	if [ ! -s "$notes" ]; then
		echo "extracted CHANGELOG $VERSION section is EMPTY — refusing to publish empty release notes (see the awk comment above)" >&2
		rm -f "$notes"
		exit 1
	fi
	gh release create "$TAG" --verify-tag --title "$TAG" --notes-file "$notes"
	rm -f "$notes"
fi

printf '\nrelease %s complete. Remaining manual steps: owner deploy (nixos-rebuild),\npost-deploy probes (smoke --base), pbx-artmann relock + toplevel pre-build.\n' "$TAG"
