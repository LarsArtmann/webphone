#!/usr/bin/env bash
# bug-census.sh — the repository's bug-rate metric (plan T01), ONE command.
#
# The halving plan (docs/planning/2026-12-07_04-05_SUPERB-bug-rate-halving-plan.md,
# section 0 and facts F1/F2) makes fix commits per week on main the bug-rate
# number and wants them halved in four weeks. T01 replaces the plan's hand
# count with a reproducible one: this script counts fix-type commit subjects
# on the current branch per ISO week and splits them into tooling and other,
# so the Monday number anyone can print replaces the estimate.
#
# Classification matches two fixed keyword regexes against the SUBJECT only,
# case-insensitively, as substrings. Substring semantics are deliberate: the
# plan's F1/F2 numbers were measured with rg -i on exactly these patterns, and
# the census must reproduce them, not refine them (so a product fix whose
# subject lacks a fix word stays uncounted, which is the floor F1 describes).
#
# usage:
#   scripts/bug-census.sh --since=YYYY-MM-DD [--until=<anything git log --until accepts>]
#       Census on the current branch. --until pins it to a past moment.
#   scripts/bug-census.sh --self-test
#       14 synthetic subjects through the classifier. Needs no git data.
#   scripts/bug-census.sh --help
#
# Exit codes: 0 green census or self-test, 1 self-test red, 2 usage error.
set -uo pipefail

cd "$(git rev-parse --show-toplevel)" || exit 1

# The one home of the keyword classification (plan F1/F2). FIX_RE decides fix
# vs non-fix; a fix is tooling when it also matches TOOLING_RE, else other.
FIX_RE='fix(es|ed|ing)?|heal|repair|regression|restore|close red|red main'
TOOLING_RE='ci|docs|dprint|format|dedup|dupl|lint|nix|release|scripts?|watch|gates?|registry|baseline|golden|harness|vendor hash|jscpd|shellcheck|ruff|statix|cache|lychee|treefmt|openapi|asyncapi|contracts|md|table|link'

print_usage() {
	cat <<'EOF'
usage: scripts/bug-census.sh --since=YYYY-MM-DD [--until=<anything git log --until accepts>]
       scripts/bug-census.sh --self-test
       scripts/bug-census.sh --help

Counts fix-type commits on the current branch per ISO week and splits them
into tooling and other: the bug-rate metric of the halving plan (T01).
--until pins the census to a past moment.
EOF
}

# classify <subject> -> prints fix-tooling | fix-other | non-fix.
# The single classifier both the census and the self-test push subjects
# through; the subject is lowercased so the EREs behave like grep -Ei.
classify() {
	local subject="${1,,}"
	if [[ $subject =~ $FIX_RE ]]; then
		if [[ $subject =~ $TOOLING_RE ]]; then
			printf 'fix-tooling\n'
		else
			printf 'fix-other\n'
		fi
	else
		printf 'non-fix\n'
	fi
}

census() {
	TMP=$(mktemp) || exit 1

	local -a log_args=(--since="$SINCE" --format='%cd|%s' --date=format:'%Y-W%V')
	if [ -n "$UNTIL" ]; then
		log_args+=(--until="$UNTIL")
	fi
	git log "${log_args[@]}" >"$TMP" || exit 1

	declare -A wk_all=() wk_tool=() wk_oth=()
	local total=0 all_fix=0 tooling=0 other=0
	local line week subject cls
	while IFS= read -r line; do
		[ -z "$line" ] && continue
		total=$((total + 1))
		week="${line%%|*}"
		subject="${line#*|}"
		cls=$(classify "$subject")
		case "$cls" in
		fix-tooling)
			all_fix=$((all_fix + 1))
			tooling=$((tooling + 1))
			wk_all[$week]=$(( ${wk_all[$week]:-0} + 1 ))
			wk_tool[$week]=$(( ${wk_tool[$week]:-0} + 1 ))
			;;
		fix-other)
			all_fix=$((all_fix + 1))
			other=$((other + 1))
			wk_all[$week]=$(( ${wk_all[$week]:-0} + 1 ))
			wk_oth[$week]=$(( ${wk_oth[$week]:-0} + 1 ))
			;;
		esac
	done <"$TMP"

	printf 'bug-census: fix commits since %s (until %s)\n' "$SINCE" "${UNTIL:-now}"
	printf 'fix commits: %d   tooling: %d   other: %d   (all commits: %d)\n' \
		"$all_fix" "$tooling" "$other" "$total"
	if [ "$all_fix" -eq 0 ]; then
		printf 'no fix commits in this window\n'
		return 0
	fi
	printf '%-9s %7s %9s %7s\n' week all-fix tooling other

	local weeks wk a t o n=0 sum_all=0 sum_tool=0 sum_oth=0
	weeks=$(printf '%s\n' "${!wk_all[@]}" | sort)
	while IFS= read -r wk; do
		[ -z "$wk" ] && continue
		a=${wk_all[$wk]}
		t=${wk_tool[$wk]:-0}
		o=${wk_oth[$wk]:-0}
		printf '%-9s %7d %9d %7d\n' "$wk" "$a" "$t" "$o"
		n=$((n + 1))
		sum_all=$((sum_all + a))
		sum_tool=$((sum_tool + t))
		sum_oth=$((sum_oth + o))
	done <<<"$weeks"
	awk -v n="$n" -v all="$sum_all" -v tool="$sum_tool" -v oth="$sum_oth" \
		'BEGIN { printf "per week (mean over %d weeks): all %.1f   tooling %.1f   other %.1f\n", n, all / n, tool / n, oth / n }'
	return 0
}

PASS=0
FAIL=0
assert_class() {
	local subject="$1" want="$2" got
	got=$(classify "$subject")
	if [ "$got" = "$want" ]; then
		PASS=$((PASS + 1))
		printf 'self-test ok: %-10s %s\n' "$want" "$subject"
	else
		FAIL=$((FAIL + 1))
		printf 'self-test FAIL: %s -> got %s, want %s\n' "$subject" "$got" "$want" >&2
	fi
}

run_self_test() {
	# 4 fix+tooling: the plan's tooling bucket (CI, docs, format, nix).
	assert_class 'fix ci: pin the shellcheck version' fix-tooling
	assert_class 'fix docs table of contents anchors' fix-tooling
	assert_class 'fix the dprint format drift in generated views' fix-tooling
	assert_class 'repair the nix vendor hash after the go bump' fix-tooling
	# 4 fix+other: clearly product bugs (voicemail, SIP, thread, island).
	assert_class 'fix voicemail toast firing on answered calls' fix-other
	assert_class 'fix sip register retry storm after a revoked token' fix-other
	assert_class 'restore the lost ThreadViewProps.ASR field' fix-other
	assert_class 'fix the island dropping its auth token on reload' fix-other
	# 2 fix+other: test hygiene.
	assert_class 'fix flaky chat receiver test by faking the clock' fix-other
	assert_class 'stop leaking a temp dir in the export regression test' fix-other
	# 2 fix+other: ambiguous, the regex verdict is other and that is the count.
	assert_class 'fix the contract drift by hand' fix-other
	assert_class 'fix red main after the hook shuffle' fix-other
	# 2 non-fix: no fix-type word anywhere in the subject.
	assert_class 'feat: voicemail greeting upload endpoint' non-fix
	assert_class 'add the webhook retry budget for the thread send path' non-fix

	if [ "$FAIL" -eq 0 ]; then
		printf 'bug-census self-test: %d passed\n' "$PASS"
		return 0
	fi
	printf 'bug-census self-test: %d passed, %d failed\n' "$PASS" "$FAIL" >&2
	return 1
}

SELF_TEST=0
SINCE=""
UNTIL=""
for arg in "$@"; do
	case "$arg" in
	--since=*) SINCE="${arg#--since=}" ;;
	--until=*) UNTIL="${arg#--until=}" ;;
	--self-test) SELF_TEST=1 ;;
	--help)
		print_usage
		exit 0
		;;
	*)
		print_usage >&2
		exit 2
		;;
	esac
done

TMP=""
cleanup() {
	if [ -n "$TMP" ]; then
		rm -f "$TMP"
	fi
}
trap cleanup EXIT

if [ "$SELF_TEST" -eq 1 ]; then
	run_self_test
	exit $?
fi

if [ -z "$SINCE" ]; then
	print_usage >&2
	exit 2
fi

census
