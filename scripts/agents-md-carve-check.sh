#!/usr/bin/env bash
# agents-md-carve-check.sh, the no-loss proof for the AGENTS.md carve.
#
# AGENTS.md is 153 KB on 219 lines, its longest line 9,587 characters, too
# big for any session to read well. It will be carved: each bullet keeps its
# rule and its evidence moves VERBATIM into docs/evidence/*.md. A carve that
# silently drops a rule is the one failure nobody would notice, so this
# script runs after every carve commit: every token of the old file must
# survive, as a multiset, in the carved file plus all evidence files.
# Reflow and punctuation never fail the check; a dropped word does.
#
# One tokenizer everywhere: a token is a maximal run of characters outside
# whitespace and ` * | [ ] ( ) < > ~ , then leading and trailing
# " ' , ; : . ! ? characters are trimmed and empty runs are dropped.
#
# usage:
#   scripts/agents-md-carve-check.sh <old-revision> [--old-path <path>] [--new <path>] [--evidence <path>]...
#       Old text is git show <old-revision>:<old-path> (default old-path:
#       AGENTS.md). --new is the carved file in the working tree (default
#       AGENTS.md). --evidence is repeatable and takes a file or a directory
#       (walked recursively for *.md); all evidence texts join.
#   scripts/agents-md-carve-check.sh --self-test
#       Six cases on scratch fixtures plus the real file against itself.
#   scripts/agents-md-carve-check.sh --help
#
# Exit codes: 0 nothing lost (carve-check: OK), 1 tokens missing
# (carve-check: MISSING, or a red self-test), 2 usage or unreadable input.
set -uo pipefail

cd "$(git rev-parse --show-toplevel)" || exit 1

TMP=""
SCRATCH=""
cleanup() {
	if [ -n "$TMP" ]; then
		rm -rf "$TMP"
	fi
	if [ -n "$SCRATCH" ]; then
		rm -rf "$SCRATCH"
	fi
}
trap cleanup EXIT

print_usage() {
	cat <<'EOF'
usage: scripts/agents-md-carve-check.sh <old-revision> [--old-path <path>] [--new <path>] [--evidence <path>]...
       scripts/agents-md-carve-check.sh --self-test
       scripts/agents-md-carve-check.sh --help

The no-loss proof for the AGENTS.md carve: every token of the old file
(git show <old-revision>:<old-path>, default path AGENTS.md) must survive
in the carved file (--new, default AGENTS.md) plus every --evidence file
(repeatable; a directory is walked recursively for *.md). Multiset
containment: multiplicity is enforced, reflow and punctuation are not.
EOF
}

flag_needs_value() {
	printf 'agents-md-carve-check: %s needs a value\n' "$1" >&2
	print_usage >&2
	exit 2
}

# carve_check <old-file> <new-path> [evidence-path]...: tokenize old, new and
# every evidence file with one embedded python program, subtract the token
# multisets and print the verdict. Exit 0 OK, 1 MISSING, 2 unreadable input.
carve_check() {
	local old_file="$1" new_path="$2"
	shift 2
	python3 - "$old_file" "$new_path" "$@" <<'PY'
import os
import re
import sys
from collections import Counter

DELIMS = re.compile(r"[\s`*|\[\]()<>~]+")
TRIM = "\"',;:.!?"


def tokenize(text):
    counts = Counter()
    for run in DELIMS.split(text):
        token = run.strip(TRIM)
        if token:
            counts[token] += 1
    return counts


def read_tokens(path):
    try:
        with open(path, encoding="utf-8", errors="replace") as handle:
            return tokenize(handle.read())
    except OSError as err:
        print("agents-md-carve-check: cannot read %s: %s" % (path, err), file=sys.stderr)
        sys.exit(2)


def evidence_files(paths):
    found = []
    for path in paths:
        if os.path.isdir(path):
            for root, dirs, names in os.walk(path):
                dirs.sort()
                for name in sorted(names):
                    if name.endswith(".md"):
                        found.append(os.path.join(root, name))
        elif os.path.exists(path):
            found.append(path)
        else:
            print("agents-md-carve-check: evidence path not found: %s" % path, file=sys.stderr)
            sys.exit(2)
    return found


old_file, new_path = sys.argv[1], sys.argv[2]
old = read_tokens(old_file)
ev_files = evidence_files(sys.argv[3:])
combined = read_tokens(new_path)
for ev in ev_files:
    combined += read_tokens(ev)

missing = old - combined
if not missing:
    print("carve-check: OK (old %d tokens, new+evidence %d tokens, evidence files %d)"
          % (sum(old.values()), sum(combined.values()), len(ev_files)))
    sys.exit(0)

ranked = sorted(missing.items(), key=lambda item: (-item[1], item[0]))
for token, count in ranked:
    print("  %s: %d" % (token, count))
print("carve-check: MISSING %d tokens (%d occurrences): every token of the old file "
      "must survive in the new file or an evidence file"
      % (len(ranked), sum(missing.values())))
sys.exit(1)
PY
}

SELF_TEST=0
OLD_REV=""
OLD_PATH="AGENTS.md"
NEW="AGENTS.md"
EVIDENCE=()
while [ $# -gt 0 ]; do
	case "$1" in
	--self-test) SELF_TEST=1 ;;
	--help | -h)
		print_usage
		exit 0
		;;
	--old-path)
		[ $# -ge 2 ] || flag_needs_value "$1"
		OLD_PATH="$2"
		shift
		;;
	--old-path=*) OLD_PATH="${1#--old-path=}" ;;
	--new)
		[ $# -ge 2 ] || flag_needs_value "$1"
		NEW="$2"
		shift
		;;
	--new=*) NEW="${1#--new=}" ;;
	--evidence)
		[ $# -ge 2 ] || flag_needs_value "$1"
		EVIDENCE+=("$2")
		shift
		;;
	--evidence=*) EVIDENCE+=("${1#--evidence=}") ;;
	--*)
		print_usage >&2
		exit 2
		;;
	*)
		if [ -n "$OLD_REV" ]; then
			print_usage >&2
			exit 2
		fi
		OLD_REV="$1"
		;;
	esac
	shift
done

# run_check: fetch the old text from git and hand all paths to carve_check.
run_check() {
	TMP=$(mktemp -d) || exit 1
	if ! git show "${OLD_REV}:${OLD_PATH}" >"$TMP/old.txt" 2>/dev/null; then
		printf 'agents-md-carve-check: cannot read %s:%s with git show\n' "$OLD_REV" "$OLD_PATH" >&2
		exit 2
	fi
	carve_check "$TMP/old.txt" "$NEW" "${EVIDENCE[@]}"
}

PASS=0
FAIL=0
RUN_CWD=""
REPO=""
SELF=""

run_self_test() {
	SELF="$(cd "$(dirname "$0")" && pwd)/$(basename "$0")"
	local repo_root
	repo_root="$(git rev-parse --show-toplevel)" || {
		printf 'selftest FAIL: must run inside the webphone git repo\n' >&2
		return 1
	}
	SCRATCH="$(mktemp -d)" || exit 1
	REPO="$SCRATCH/repo"
	git init -q "$REPO" 2>/dev/null || exit 1

	# write <name> <text>: a fixture file at the scratch repo root.
	write() {
		printf '%s' "$2" >"$REPO/$1"
	}
	# commit_fixtures: freeze the current fixtures as HEAD of the scratch repo.
	commit_fixtures() {
		git -C "$REPO" -c user.name=carve-selftest -c user.email=carve-selftest@example.invalid add -A &&
			git -C "$REPO" -c user.name=carve-selftest -c user.email=carve-selftest@example.invalid commit -q -m old
	}
	# run_and_check <name> <want-exit> <marker|''> <args>...: run the script on
	# the scratch repo (RUN_CWD overrides the cwd) and print one line per case.
	run_and_check() {
		local name="$1" want="$2" marker="$3"
		shift 3
		local out rc
		out=$(cd "${RUN_CWD:-$REPO}" && bash "$SELF" "$@" 2>&1)
		rc=$?
		if [ "$rc" -ne "$want" ]; then
			printf 'selftest FAIL: %s (exit %d, want %d): %s\n' "$name" "$rc" "$want" "$out" >&2
			FAIL=$((FAIL + 1))
			return
		fi
		if [ -n "$marker" ] && ! printf '%s\n' "$out" | grep -q -- "$marker"; then
			printf 'selftest FAIL: %s (marker "%s" missing): %s\n' "$name" "$marker" "$out" >&2
			FAIL=$((FAIL + 1))
			return
		fi
		printf 'selftest ok: %s\n' "$name"
		PASS=$((PASS + 1))
	}

	# pure move: the evidence left the file and landed in an evidence file.
	write old.md 'rule one. evidence two.'
	write new.md 'rule one.'
	write ev.md 'evidence two.'
	commit_fixtures
	run_and_check 'pure move passes' 0 '' HEAD --old-path old.md --new new.md --evidence ev.md

	# planted deletion: the evidence file lost the moved words.
	write old.md 'rule one. evidence two.'
	write new.md 'rule one.'
	write ev.md ''
	commit_fixtures
	run_and_check 'planted deletion is caught (missing token printed)' 1 'evidence: 1' \
		HEAD --old-path old.md --new new.md --evidence ev.md

	# multiplicity: the rare token zed sits 3x in old, only 2x in new+evidence.
	write old.md 'zed zed zed alpha.'
	write new.md 'zed zed alpha.'
	commit_fixtures
	run_and_check 'multiplicity is enforced (count printed)' 1 'zed: 1' \
		HEAD --old-path old.md --new new.md

	# reflow: same words, different line breaks and punctuation.
	write old.md 'rule alpha,
beta gamma.'
	write new.md 'rule

alpha beta

gamma!'
	commit_fixtures
	run_and_check 'reflow and punctuation do not matter' 0 '' \
		HEAD --old-path old.md --new new.md

	# directory evidence: *.md under evdir counts (the nested one too), the
	# .txt must not and does not need to.
	write old.md 'keep me please.'
	write new.md 'keep'
	mkdir -p "$REPO/evdir/sub"
	printf 'me.' >"$REPO/evdir/note.md"
	printf 'please' >"$REPO/evdir/sub/deep.md"
	printf 'zzz skipped' >"$REPO/evdir/junk.txt"
	commit_fixtures
	run_and_check 'a directory passed to --evidence is walked' 0 '' \
		HEAD --old-path old.md --new new.md --evidence "$REPO/evdir"

	# the real file against itself: HEAD AGENTS.md must sit inside the working
	# tree; more tokens are fine, fewer are not.
	RUN_CWD="$repo_root"
	run_and_check 'real file against itself (HEAD inside working tree)' 0 '' \
		HEAD --new AGENTS.md
	unset RUN_CWD

	if [ "$FAIL" -eq 0 ]; then
		printf 'carve-check selftest: %d passed\n' "$PASS"
		return 0
	fi
	printf 'carve-check selftest: %d passed, %d failed\n' "$PASS" "$FAIL" >&2
	return 1
}

if [ "$SELF_TEST" -eq 1 ]; then
	run_self_test
	exit $?
fi

if [ -z "$OLD_REV" ]; then
	print_usage >&2
	exit 2
fi

run_check
