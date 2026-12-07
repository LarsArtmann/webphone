#!/usr/bin/env bash
# Pre-push guard selftest (bug-rate plan T02/T03, 2026-12-07).
#
# Why this exists: the pre-push battery stayed a written rule for weeks
# because nothing ran it (a session admitted skipping it, and red trees
# reached CI). Since 2026-12-07 the git hook .githooks/pre-push runs it,
# and the battery judges the PUSHED commit in a detached worktree whenever
# the shared working tree is dirty. A gate that cannot go red is
# decoration, so this pins that contract on a throwaway repository:
#
#   1. a push through the hook hands the battery the pushed sha, and a
#      green battery lets the push through
#   2. a red battery refuses the push and nothing reaches the remote
#   3. a deleted ref (the all-zero sha) is skipped; no ref means HEAD
#   4. the doctor names an unset core.hooksPath and is silent when set
#   5. a dirty tree is judged inside a detached worktree of the pushed
#      sha that is removed afterwards; a clean tree and a hand run are
#      judged in place
#
# The real repository is never pushed to and never modified: every case
# runs on a scratch repository that carries COPIES of the shipped hook
# and battery, a scratch bare remote, a stub battery and a stub `go` that
# only records the directory it ran in. TMPDIR is redirected for case 5,
# so the battery's worktree scratch stays inside this test's directory.
#
# Exit 0 = every check passed; 1 = the first failing check, named.
set -euo pipefail

repo="$(git rev-parse --show-toplevel)"
hook_src="$repo/.githooks/pre-push"
battery_src="$repo/scripts/pre-push-gates.sh"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

fail() {
	echo "pre-push-guard-selftest: FAIL — $1" >&2
	exit 1
}

passed=0
ok() {
	passed=$((passed + 1))
	echo "pre-push-guard-selftest: PASS — $1"
}

[ -x "$hook_src" ] || fail "hook missing or not executable at $hook_src"
[ -f "$battery_src" ] || fail "battery missing at $battery_src"

scr="$work/repo"
sgit() {
	git -C "$scr" -c user.name=selftest -c user.email=selftest@example.invalid \
		-c commit.gpgsign=false "$@"
}
git init -q -b main "$scr"
mkdir -p "$scr/.githooks" "$scr/scripts"
cp "$hook_src" "$scr/.githooks/pre-push"
cp "$battery_src" "$scr/scripts/pre-push-gates.sh"
printf 'one\n' >"$scr/file.txt"
sgit add -A
sgit commit -q -m "first"
older_sha="$(sgit rev-parse HEAD)"
printf 'two\n' >>"$scr/file.txt"
sgit commit -q -am "second"
head_sha="$(sgit rev-parse HEAD)"
git init -q --bare "$work/remote.git"

stub="$work/stub.sh"
cat >"$stub" <<'EOF'
#!/usr/bin/env bash
printf 'sha=%s cwd=%s\n' "$WEBPHONE_PUSH_SHA" "$PWD" >>"$STUB_LOG"
exit "${STUB_RC:-0}"
EOF
chmod +x "$stub"

# Case 1: green battery.
log="$work/stub.log"
: >"$log"
WEBPHONE_PRE_PUSH_GATES="$stub" STUB_LOG="$log" \
	sgit -c core.hooksPath=.githooks push -q "$work/remote.git" "HEAD:refs/heads/probe" 2>"$work/push.err" ||
	fail "a green battery did not let the push through: $(cat "$work/push.err")"
ok "a green battery lets the push through"
[ "$(tail -n 1 "$log")" = "sha=$head_sha cwd=$scr" ] ||
	fail "the hook did not hand the pushed sha to the battery (got: $(tail -n 1 "$log"))"
ok "the hook hands the battery the pushed sha"
[ "$(git -C "$work/remote.git" rev-parse refs/heads/probe)" = "$head_sha" ] ||
	fail "the scratch remote did not receive the pushed ref"
ok "the remote receives the pushed ref"

# Case 2: red battery.
: >"$log"
if WEBPHONE_PRE_PUSH_GATES="$stub" STUB_LOG="$log" STUB_RC=1 \
	sgit -c core.hooksPath=.githooks push -q "$work/remote.git" "HEAD:refs/heads/refused" 2>"$work/push.err"; then
	fail "a red battery did not refuse the push"
fi
ok "a red battery refuses the push"
grep -q 'push refused' "$work/push.err" ||
	fail "the refusal line is missing (stderr: $(cat "$work/push.err"))"
grep -q -- '--no-verify' "$work/push.err" ||
	fail "the refusal line does not name the bypass (stderr: $(cat "$work/push.err"))"
ok "the refusal line names the one-time bypass"
if git -C "$work/remote.git" rev-parse -q --verify refs/heads/refused >/dev/null; then
	fail "the refused ref reached the remote"
fi
ok "nothing reaches the remote on a refusal"

# Case 3: the stdin contract, fed to the hook by hand.
null=0000000000000000000000000000000000000000
: >"$log"
(
	cd "$scr"
	printf '(delete) %s refs/heads/gone %s\n' "$null" "$null" |
		WEBPHONE_PRE_PUSH_GATES="$stub" STUB_LOG="$log" bash .githooks/pre-push
) || fail "the hook failed on a deletion-only push"
[ "$(tail -n 1 "$log")" = "sha=HEAD cwd=$scr" ] ||
	fail "a deletion-only push did not fall back to HEAD (got: $(tail -n 1 "$log"))"
ok "a deletion-only push falls back to HEAD"
: >"$log"
(
	cd "$scr"
	printf 'refs/heads/gone %s refs/heads/gone %s\nrefs/heads/main %s refs/heads/main %s\n' \
		"$null" "$null" "$older_sha" "$null" |
		WEBPHONE_PRE_PUSH_GATES="$stub" STUB_LOG="$log" bash .githooks/pre-push
) || fail "the hook failed on a two-ref push"
[ "$(tail -n 1 "$log")" = "sha=$older_sha cwd=$scr" ] ||
	fail "a deleted ref was not skipped (got: $(tail -n 1 "$log"))"
ok "a deleted ref is skipped and the first real sha wins"

# Case 4: the doctor.
doctor_out="$(
	cd "$scr" && GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.hooksPath GIT_CONFIG_VALUE_0='' \
		bash scripts/pre-push-gates.sh --only=none 2>&1
)" || fail "the battery failed with no gate requested: $doctor_out"
grep -q 'core.hooksPath is unset' <<<"$doctor_out" ||
	fail "the doctor did not name the unset hooks path (output: $doctor_out)"
ok "the doctor names an unset hooks path"
doctor_out="$(
	cd "$scr" && GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.hooksPath GIT_CONFIG_VALUE_0=.githooks \
		bash scripts/pre-push-gates.sh --only=none 2>&1
)" || fail "the battery failed with no gate requested: $doctor_out"
if grep -q 'hooksPath' <<<"$doctor_out"; then
	fail "the doctor spoke although the hooks path is set (output: $doctor_out)"
fi
ok "the doctor is silent when the hooks path is set"

# Case 5: which tree the battery judges. The stub go records its cwd.
mkdir -p "$work/bin" "$work/tmp"
cat >"$work/bin/go" <<'EOF'
#!/usr/bin/env bash
printf '%s\n' "$PWD" >>"$GO_LOG"
exit 0
EOF
chmod +x "$work/bin/go"
golog="$work/go.log"
judge() {
	local push_sha="${1:-}"
	: >"$golog"
	(
		cd "$scr" || exit 1
		TMPDIR="$work/tmp" GO_LOG="$golog" PATH="$work/bin:$PATH" WEBPHONE_PUSH_SHA="$push_sha" \
			bash scripts/pre-push-gates.sh --only=registry
	) >"$work/judge.out" 2>&1 || fail "the battery failed: $(cat "$work/judge.out")"
}
last_cwd() {
	tail -n 1 "$golog"
}

printf 'dirty\n' >"$scr/untracked.txt"
judge "$head_sha"
grep -q "judges commit ${head_sha:0:8} in a detached worktree" "$work/judge.out" ||
	fail "a dirty tree was not judged in a worktree (output: $(cat "$work/judge.out"))"
ok "a dirty tree is judged in a detached worktree of the pushed sha"
case "$(last_cwd)" in
"$work"/tmp/wp-pre-push-tree.*/tree) ;;
*) fail "the gate ran outside the worktree (cwd: $(last_cwd))" ;;
esac
ok "the gates run inside that worktree"
[ "$(sgit worktree list | wc -l)" -eq 1 ] ||
	fail "a worktree was left behind: $(sgit worktree list)"
[ -z "$(ls -A "$work/tmp")" ] || fail "a scratch directory was left behind: $(ls -A "$work/tmp")"
ok "the worktree and its scratch directory are removed afterwards"

rm -f "$scr/untracked.txt"
judge "$head_sha"
if grep -q 'detached worktree' "$work/judge.out"; then
	fail "a clean tree was judged in a worktree (output: $(cat "$work/judge.out"))"
fi
[ "$(last_cwd)" = "$scr" ] || fail "a clean tree was not judged in place (cwd: $(last_cwd))"
ok "a clean tree is judged in place"

printf 'dirty\n' >"$scr/untracked.txt"
judge
if grep -q 'detached worktree' "$work/judge.out"; then
	fail "a hand run was judged in a worktree (output: $(cat "$work/judge.out"))"
fi
[ "$(last_cwd)" = "$scr" ] || fail "a hand run was not judged in place (cwd: $(last_cwd))"
ok "a hand run without a pushed sha is judged in place"
[ -z "$(ls -A "$work/tmp")" ] || fail "a scratch directory was left behind: $(ls -A "$work/tmp")"
ok "the hand run leaves no scratch directory"

echo "pre-push-guard-selftest: $passed passed"
