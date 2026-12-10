#!/usr/bin/env bash
# audit-verify.sh — replay the fleet-audit reports' "How to verify" blocks.
#
# Every docs/review/libs/*.md carries a verify block whose commands pin the
# audit's claims to the tree. This script extracts those console fences,
# runs each command from the repo root, and checks the machine-readable
# claims: `# expect N` (count), `# expect >= N` / `# expect > N`, and
# `# expect vX.Y.Z` (substring). Prose expects run without a numeric
# oracle: a zero-exit command with output passes, a non-zero exit fails.
#
# Honesty rules (2026-12-09, four go-speaking claims false-passed off
# "command not found" prose):
#   - a claim whose binary is not on PATH SKIPs (unverifiable is not red);
#   - a failed command's output never feeds a claim — its error text may
#     carry line numbers and version banners, which the old largest-number
#     extraction read as the claimed count;
#   - the count is a clean single-number output (the `| wc -l` / `grep -c`
#     idiom) or the non-empty line count (bare rg -n/-l) — never the
#     largest number in the text.
#
# Usage:
#   scripts/audit-verify.sh                  # replay all reports
#   scripts/audit-verify.sh go-etag.md ...   # replay named reports
#   scripts/audit-verify.sh --self-test      # pin the verdict rules (fixtures)
#
# Exit 0 only when every command ran and every checkable claim held.
# Stale claims are the harness's product: fix the REPORT (the tree moved)
# or the TREE (the claim broke) — never the script.

set -u

cd "$(git rev-parse --show-toplevel)" || exit 1

LIBS_DIR="${AUDIT_VERIFY_LIBS_DIR:-docs/review/libs}"

# --self-test: replay fixture reports under a temp libs dir and assert the
# verdict rules — the honest count, the failed-command fence, the
# absent-binary SKIP — hold on shaped inputs, not only on the live corpus.
self_test() {
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	cat > "$tmp/cases-numeric.md" <<'FENCE'
## How to verify

```console
printf '32\n'       # expect >= 3
printf '1\n'        # expect >= 3
printf '12\n34\n'   # expect >= 3
printf 'a\nb\nc\n'  # expect 3
printf 'a\nb\nc\n'  # expect 2
false               # expect 0
printf '0\n'; false # expect 0
false               # expect >= 1
```
FENCE
	cat > "$tmp/cases-prose.md" <<'FENCE'
## How to verify

```console
printf 'hello\n'
printf 'boom\n'; exit 7
printf 'x\n'          # expect the nextDelay use
false                 # expect the Rejection-stop gate
printf 'v0.9.0 ok\n'  # expect v0.9.0
printf 'v0.8.0 ok\n'  # expect v0.9.0
```
FENCE
	cat > "$tmp/cases-skip.md" <<'FENCE'
## How to verify

```console
audit-verify-selftest-absent-binary --tag # expect >= 1
printf '5\n'  # expect >= 1
```
FENCE
	out=$(AUDIT_VERIFY_LIBS_DIR="$tmp" AUDIT_VERIFY_NO_CITATIONS=1 bash "$0" cases-numeric.md cases-prose.md cases-skip.md 2>&1)
	rc=$?
	fail=0
	check() {
		if printf '%s' "$out" | grep -qF "$2"; then
			echo "  ok   $1"
		else
			echo "  MISS $1: wanted '$2'"
			fail=$((fail + 1))
		fi
	}
	absent() {
		if printf '%s' "$out" | grep -qF "$2"; then
			echo "  LEAK $1: found '$2'"
			fail=$((fail + 1))
		else
			echo "  ok   $1"
		fi
	}
	check "tally counts every rule" "audit-verify: 8 passed, 7 failed, 1 skipped of 16 commands"
	if [ "$rc" -eq 1 ]; then
		echo "  ok   replay exits 1 with failures"
	else
		echo "  MISS replay exits 1 with failures: rc=$rc"
		fail=$((fail + 1))
	fi
	check "error text never feeds a numeric claim" "want >= 3, got 1"
	check "multi-line output counts lines, not the biggest number" "want >= 3, got 2"
	absent "no largest-number extraction (34 from 12/34)" "got 34"
	check "no-match empty output lets expect 0 pass" "PASS false"
	check "counting filter's zero survives its non-zero exit" "PASS printf '0\n'; false"
	check "no-match empty output fails >= 1" "want >= 1, got 0"
	check "line-count eq fails honestly" "want 2, got 3"
	check "prose-free non-zero exit fails" "FAIL: exit 7"
	check "prose expect fails on non-zero exit" "FAIL: exit 1"
	check "version miss fails" "want v0.9.0 in output"
	check "absent binary skips with its name" "binary absent: audit-verify-selftest-absent-binary"
	if [ "$fail" -eq 0 ]; then
		echo "audit-verify self-test: all checks hold"
		return 0
	fi
	echo "audit-verify self-test: $fail broken"
	return 1
}

if [ "${1:-}" = "--self-test" ]; then
	self_test
	exit $?
fi

if [ "$#" -gt 0 ]; then
	REPORTS=""
	for name in "$@"; do
		REPORTS="$REPORTS $LIBS_DIR/$name"
	done
else
	REPORTS=$(ls "$LIBS_DIR"/*.md)
fi

total_cmds=0
total_pass=0
total_fail=0
total_skip=0
failed=()

# single_number <output>: the output's count value when it is exactly one
# non-empty line of digits (the `| wc -l` / `grep -c` idiom), else empty.
# Whitespace around the number is tolerated; a multi-line output returns
# empty so two stacked numbers can never concatenate into one.
single_number() {
	_body=$(printf '%s' "$1" | grep .)
	[ "$(printf '%s\n' "$_body" | grep -c .)" -eq 1 ] || return 0
	_stripped=$(printf '%s' "$_body" | tr -d '[:space:]')
	case "$_stripped" in
	'' | *[!0-9]*) return 0 ;;
	*) printf '%s' "$_stripped" ;;
	esac
}

# A verify command may name a SIBLING checkout (`git -C ../go-appkit ...`,
# `rg ... ../go-appkit/httpx/errors.go`). Such a claim is verifiable only
# where that checkout exists: CI never has it. An absent sibling makes the
# command SKIP (counted in the tally), never FAIL — unverifiable is not red.
missing_sibling() {
	printf '%s' "$1" | grep -oE '\.\./[A-Za-z0-9._-]+' | sort -u |
		while IFS= read -r rel; do
			[ -d "$rel" ] || {
				printf '%s' "$rel"
				break
			}
		done
}

# run_claim <file> <command> <expect-clause|''>
run_claim() {
	_file=$1
	_cmd=$2
	_expect=$3
	total_cmds=$((total_cmds + 1))

	_missing=$(missing_sibling "$_cmd")
	if [ -n "$_missing" ]; then
		total_skip=$((total_skip + 1))
		printf '%-24s SKIP %s (sibling checkout absent)\n' "${_file#"$LIBS_DIR"/}" "$(printf '%s' "$_cmd" | cut -c1-72)"
		return
	fi

	# A claim whose binary is not on PATH is unverifiable, not broken: SKIP
	# it rather than letting "command not found" prose feed a verdict. The
	# first word skips leading env assignments (VAR=1 go test …).
	_first=$(printf '%s' "$_cmd" | awk '{for (i = 1; i <= NF; i++) if ($i !~ /^[A-Za-z_][A-Za-z0-9_]*=/) {print $i; exit}}')
	if [ -n "$_first" ] && ! command -v "$_first" >/dev/null 2>&1; then
		total_skip=$((total_skip + 1))
		printf '%-24s SKIP %s (binary absent: %s)\n' "${_file#"$LIBS_DIR"/}" "$(printf '%s' "$_cmd" | cut -c1-60)" "$_first"
		return
	fi

	# eval, not $_cmd: the commands carry quoted patterns and pipes that
	# word-splitting must not re-chop. Content is committed repo prose.
	_out=$(eval "$_cmd" 2>&1)
	_status=$?
	if [ "$_status" -eq 127 ]; then
		total_skip=$((total_skip + 1))
		printf '%-24s SKIP %s (binary absent)\n' "${_file#"$LIBS_DIR"/}" "$(printf '%s' "$_cmd" | cut -c1-60)"
		return
	fi
	_lines=$(printf '%s\n' "$_out" | grep -c .)

	verdict=""
	if [ "$_status" -ne 0 ]; then
		# A failed command proves nothing: its text never feeds a claim.
		# Two idioms still let the expect clause decide — the rg no-match
		# exit (empty output, `# expect 0`) and a count printed by a
		# counting filter that exits non-zero at zero (grep -c).
		_single=$(single_number "$_out")
		if [ -z "$_expect" ] || { [ -n "$_out" ] && [ -z "$_single" ]; }; then
			verdict="FAIL: exit $_status"
		fi
	fi

	if [ -n "$_expect" ]; then
		# numeric with comparator: ">= 14" / "> 0"
		case "$_expect" in
		">="*)
			cond=ge
			_n=$(printf '%s' "$_expect" | sed 's/^>= *//;s/[^0-9].*$//')
			;;
		">"*)
			cond=gt
			_n=$(printf '%s' "$_expect" | sed 's/^> *//;s/[^0-9].*$//')
			;;
		*)
			cond=eq
			_n=$(printf '%s' "$_expect" | grep -oE '^[0-9]+')
			;;
		esac

		if [ -n "$_n" ]; then
			# The honest count: a clean single-number output IS the count
			# (wc -l, grep -c); a multi-line output counts its non-empty
			# lines (bare rg -n/-l). Never the largest number in the text —
			# line numbers and version banners lie (the 2026-12-09 holes).
			_got=$(single_number "$_out")
			[ -z "$_got" ] && _got=$_lines
			_got=${_got:-0}
			_ok=""
			[ "$cond" = ge ] && [ "$_got" -ge "$_n" ] && _ok=yes
			[ "$cond" = gt ] && [ "$_got" -gt "$_n" ] && _ok=yes
			[ "$cond" = eq ] && [ "$_got" -eq "$_n" ] && _ok=yes
			if [ -n "$_ok" ]; then
				verdict=PASS
			else
				verdict="FAIL: want $_expect, got $_got"
			fi
		else
			# version substring: "v0.9.0 ..." — the claim is contained text;
			# a prose expect (no version shape) is unverifiable by design:
			# a zero exit passes, a non-zero exit fails.
			_v=$(printf '%s' "$_expect" | grep -oE '^v[0-9]+\.[0-9]+\.[0-9]+')
			if [ -n "$_v" ]; then
				if [ "$_status" -eq 0 ] && printf '%s' "$_out" | grep -q "$_v"; then
					verdict=PASS
				else
					verdict="FAIL: want $_v in output, got '$(printf '%s' "$_out" | head -1)'"
				fi
			elif [ "$_status" -eq 0 ]; then
				verdict=PASS
			else
				verdict="FAIL: exit $_status"
			fi
		fi
	fi

	[ -z "$verdict" ] && verdict=RUN-OK

	case "$verdict" in
	PASS* | RUN-OK) total_pass=$((total_pass + 1)) ;;
	*)
		total_fail=$((total_fail + 1))
		failed+=("$_file: $_cmd => $verdict")
		;;
	esac
	printf '%-24s %-4s %s\n' "${_file#"$LIBS_DIR"/}" "$verdict" "$(printf '%s' "$_cmd" | cut -c1-72)"
}

for report in $REPORTS; do
	[ -f "$report" ] || {
		echo "no such report: $report"
		exit 1
	}
	# Extract the How-to-verify console fence; skip comment lines.
	_block=$(awk '/^## How to verify/{f=1; next} f && /^```console/{c=1; next} f && c && /^```/{exit} c {print}' "$report")
	# read on fd 3 so the heredoc never becomes the children's stdin:
	# rg with no explicit path would otherwise read the exhausted pipe
	# and silently answer 0 matches.
	while IFS= read -r line <&3; do
		[ -z "$line" ] && continue
		case "$line" in
		\#*) continue ;;
		esac
		# Split a trailing `# expect ...` clause off the command.
		expect=""
		case "$line" in
		*"# "*)
			cmd=${line%%\#*}
			expect=$(printf '%s' "$line" | sed 's/^.*# *expect *//')
			[ "$expect" = "$line" ] && expect=""
			;;
		*)
			cmd=$line
			;;
		esac
		cmd=$(printf '%s' "$cmd" | sed 's/[[:space:]]*$//')
		[ -z "$cmd" ] && continue
		run_claim "$report" "$cmd" "$expect"
	done 3<<EOF
$_block
EOF
done

echo
echo "audit-verify: $total_pass passed, $total_fail failed, $total_skip skipped of $total_cmds commands"
if [ "$total_fail" -gt 0 ]; then
	printf '%s\n' "${failed[@]}"
fi

# Advisory citation lane (2026-11-24): re-resolve every file:line cite the
# reports carry, AFTER the greppable summary above. Advisory on purpose —
# the corpus only reached zero bad cites today, and a rotted cite must
# never mask a failed verify claim (or keep this script from reporting
# one). Never gates the exit code; adopt as a gate only when it is green
# on the whole corpus by construction. AUDIT_VERIFY_NO_CITATIONS=1 skips
# it (the self-test's fixture replays).
echo
echo "advisory: citation sweep — scripts/citation-sweep.py (never gates this script)"
if [ "${AUDIT_VERIFY_NO_CITATIONS:-0}" = "1" ]; then
	echo "advisory: citation sweep skipped (AUDIT_VERIFY_NO_CITATIONS)"
else
	python3 scripts/citation-sweep.py
	_adv=$?
	if [ "$_adv" -ne 0 ]; then
		echo "advisory: citation sweep exit $_adv — fix the REPORT (cite moved) or the TREE (claim broke), never the harness"
	fi
fi

if [ "$total_fail" -gt 0 ]; then
	exit 1
fi
exit 0
