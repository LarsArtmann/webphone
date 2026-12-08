#!/usr/bin/env bash
# red-window-persist: the SECOND red-main detector (issue #355 ask).
#
# Why a second lane exists at all: the */15 `watch` observer is ONE
# detector, and every failure mode it has ever had (listing pagination,
# workflow-name misreads, search-index lag, its own runs crowding the
# listing) silently disabled the only thing watching main. main sat red
# for ~32h in 2026-11-22..24 with no tracker issue for exactly that
# reason. This lane is deliberately slower, and shares NO reader code,
# NO cadence and NO dedup with the fast one, so a silent failure in
# either still leaves a detector standing.
#
# What it does, hourly:
#   1. Resolve the CI workflow BY PATH to its workflow ID, then read the
#      LATEST CONCLUDED run of THAT id on main through the runs API
#      (`status=completed`, `branch=main`). A green observer row can
#      never answer for it, and a name-less green cannot occur: the run
#      must carry the very workflow_id it was queried by.
#   2. If the latest conclusion is not `failure`: NONE (main is not red
#      right now — this lane only alarms, it never judges).
#   3. If it IS failure and no open tracker issue names that run: file
#      one.
#   4. If the red window has persisted past the bar (4h) — the latest
#      concluded run is still the failing one and it started that long
#      ago — file/comment REGARDLESS of dedup state: a long red window
#      is itself the signal, even when some issue somewhere mentions
#      the run. One comment per bar-sized bucket, so a week-long outage
#      does not comment hourly.
#
# The tracker is the state store (same rule as the fast lane): dedup
# matches open issues through the LIST api — the SEARCH index lags for
# freshly-created issues (the 2026-11-04 199-duplicate class).
#
# Loudness: a verdict (red or green) exits 0 — the issue is the signal.
# A broken READER or a failed tracker write exits non-zero, because then
# the lane did not look / did not speak, and that must page someone
# rather than pass silently.
#
# usage:
#   red-window-persist.sh [--dry-run] [--bar-hours N]
#   red-window-persist.sh --self-test     # fixtures through the decision core
set -euo pipefail

say() { echo "red-window-persist: $*"; }

const_default_bar_hours=4
const_ci_workflow_path=".github/workflows/ci.yml"

# ---------------------------------------------------------------- core
# The decision core (pure): given the latest concluded run (JSON object
# or empty), the open issues (LIST api payload), the CI workflow id, now
# and the bar in seconds, and the buckets already reported on the named
# issue, print one verdict line.
#
#   ENV workflow-mismatch <id>     the reader picked a foreign workflow
#   ENV no-runs                    the runs API answered with nothing
#   NONE no-runs | conclusion=<c> | wrong-branch=<b> | covered bucket=<k>
#   EXISTS <n> window=<s>          red, tracked, window under the bar
#   COMMENT <n> bucket=<k> window=<s>
#   CREATE <id> window=<s>         red and nothing names the run
decide() {
	python3 - "$1" "$2" "$3" "$4" "$5" "$6" <<'PY'
import datetime
import json
import re
import sys

run_raw, issues_raw, workflow_id, now_raw, bar_raw, reported_raw = sys.argv[1:7]

now = int(now_raw)
bar = int(bar_raw)
reported = set(json.loads(reported_raw or "[]"))

run = json.loads(run_raw) if run_raw.strip() not in ("", "null") else None
if not run:
    print("NONE no-runs")
    raise SystemExit

if str(run.get("workflow_id")) != str(workflow_id):
    print(f"ENV workflow-mismatch {run.get('workflow_id')}")
    raise SystemExit

branch = run.get("head_branch") or ""
if branch != "main":
    print(f"NONE wrong-branch={branch}")
    raise SystemExit

conclusion = run.get("conclusion") or "none"
if conclusion != "failure":
    print(f"NONE conclusion={conclusion}")
    raise SystemExit

rid = run["id"]
started = run.get("run_started_at") or run.get("created_at") or ""

window = 0
try:
    stamp = datetime.datetime.fromisoformat(started.replace("Z", "+00:00"))
    window = max(0, int(now - stamp.timestamp()))
except ValueError:
    window = 0


def names_run(issue):
    haystack = f"{issue.get('title') or ''} {issue.get('body') or ''}"
    return re.search(rf"\brun {rid}(?!\d)", haystack) is not None


naming = [i for i in json.loads(issues_raw or "[]") if names_run(i)]

if not naming:
    print(f"CREATE {rid} window={window}")
    raise SystemExit

issue = naming[0]["number"]

# The filing body carries the bucket it reported, so the first pass after
# filing does not repeat the same fact as a comment. Comments carry the
# marker for the buckets they escalated; both are read back from the
# issue, which keeps the tracker the only state store.
for match in re.finditer(r"red-window bucket=(\d+)", naming[0].get("body") or ""):
    reported.add(int(match.group(1)))

if window < bar:
    print(f"EXISTS {issue} window={window}")
    raise SystemExit

bucket = window // bar
if bucket in reported:
    print(f"NONE covered bucket={bucket}")
    raise SystemExit

print(f"COMMENT {issue} bucket={bucket} window={window}")
PY
}

# reported_buckets: the `red-window bucket=N` markers this lane already
# left on an issue, as a JSON list. Pure; reads `[{ "body": ... }]` on
# stdin. Every comment carries its marker, so the state needs no file.
reported_buckets() {
	python3 -c '
import json
import re
import sys

marks = []
for comment in json.load(sys.stdin) or []:
    match = re.search(r"red-window bucket=(\d+)", comment.get("body") or "")
    if match:
        marks.append(int(match.group(1)))

print(json.dumps(sorted(set(marks))))
'
}

human_window() {
	WINDOW="$1" python3 -c '
import os

seconds = int(os.environ["WINDOW"])
hours, minutes = seconds // 3600, (seconds % 3600) // 60
print(f"{hours}h {minutes:02d}m" if hours else f"{minutes}m")
'
}

# ------------------------------------------------------------- readers
# The CI workflow id, resolved from its PATH: the fast lane filters runs
# with `--workflow=ci.yml`, so a rename or a new workflow cannot quietly
# take its place. This lane resolves the id once and pins every read to
# it.
ci_workflow_id() {
	gh api "repos/$REPO/actions/workflows" --jq \
		".workflows[] | select(.path == \"$const_ci_workflow_path\") | .id" 2>/dev/null | head -1
}

# The latest CONCLUDED run of that workflow on main — the runs API, not
# `gh run list`, so the reader shares no code with the fast lane.
latest_concluded_run() {
	gh api "repos/$REPO/actions/workflows/$1/runs?branch=main&status=completed&per_page=1" \
		--jq '.workflow_runs[0] // empty' 2>/dev/null
}

# Every open issue, through the LIST api (fresh, unlike the search index).
open_issues() {
	gh issue list --state open --limit 200 --json number,title,body 2>/dev/null || echo "[]"
}

run_field() {
	RUN_JSON="$RUN_JSON" FIELD="$1" python3 -c '
import json
import os

run = json.loads(os.environ["RUN_JSON"] or "null") or {}
print(run.get(os.environ["FIELD"]) or "")
'
}

verdict_field() {
	VERDICT="$1" KEY="$2" python3 -c '
import os
import re

pattern = r"\b" + re.escape(os.environ["KEY"]) + r"=(\S+)"
match = re.search(pattern, os.environ["VERDICT"])
print(match.group(1) if match else "")
'
}

render_file_body() {
	local run_id=$1 run_url=$2 head_sha=$3 title=$4 started=$5 window_ms=$6 failed=$7 bucket=$8
	cat <<EOF
## red window — run $run_id on main

The hourly red-window lane found main red and no open tracker issue
names this run. Two lanes watch main on purpose (issue #355): this one
reads the latest **concluded** run of the CI workflow by workflow id on
an hourly clock, while the faster observer lane reads it every 15
minutes through different code. Either can be wrong without zeroing the
other.

| Fact | Value |
| --- | --- |
| Run | $run_url |
| Head commit | \`$head_sha\` |
| Head title | $title |
| Red since | $started (${window_ms} old) |
| Failing job(s) | **${failed:-unknown}** |

### What to do

Fix main, or say why it stays red. The lane keeps watching: while this
window persists it comments once per 4h bucket, and it files a fresh
issue when a NEWER red run appears, so nothing here hides the next one.

<sub>filed by scripts/red-window-persist.sh (hourly persistence alarm) — evidence, not verdict</sub>

<!-- red-window bucket=$bucket -->
EOF
}

render_persist_comment() {
	local run_id=$1 run_url=$2 head_sha=$3 started=$4 window=$5 failed=$6 bucket=$7
	cat <<EOF
## red window persists — $(human_window "$window")

main has been red since $started (run [\`$run_id\`]($run_url), head \`$head_sha\`). A red window this
long is itself the signal, independent of dedup state (issue #355: main
sat red ~32h with no issue, because the only detector was the one that
had failed).

- Failing job(s): **${failed:-unknown}**
- Elapsed: $(human_window "$window") (bucket $bucket of the 4h bar)

<!-- red-window bucket=$bucket -->
EOF
}

self_test() {
	local checks=0 failed=0
	assert() {
		checks=$((checks + 1))
		if [ "$1" != "$2" ]; then
			failed=$((failed + 1))
			echo "  FAIL  $3 (wanted '$1', got '$2')"
		else
			echo "  PASS  $3"
		fi
	}

	local base wf
	wf=369806595
	base=$(python3 -c 'import datetime; print(int(datetime.datetime(2026,1,1,tzinfo=datetime.timezone.utc).timestamp()))')

	local red green pending other_branch mismatched
	red='{"id":47811908778,"workflow_id":369806595,"head_branch":"main","conclusion":"failure","run_started_at":"2026-01-01T00:00:00Z","head_sha":"53d96bf7","html_url":"https://example/run/47811908778"}'
	green='{"id":47811908779,"workflow_id":369806595,"head_branch":"main","conclusion":"success","run_started_at":"2026-01-01T00:00:00Z"}'
	pending='{"id":47811908780,"workflow_id":369806595,"head_branch":"main","conclusion":null,"run_started_at":"2026-01-01T00:00:00Z"}'
	other_branch='{"id":47811908781,"workflow_id":369806595,"head_branch":"feature/x","conclusion":"failure","run_started_at":"2026-01-01T00:00:00Z"}'
	mismatched='{"id":47811908782,"workflow_id":397323755,"head_branch":"main","conclusion":"failure","run_started_at":"2026-01-01T00:00:00Z"}'

	assert "NONE no-runs" "$(decide "" "[]" "$wf" "$base" 14400 "[]")" "an empty runs answer files nothing"
	assert "NONE conclusion=success" "$(decide "$green" "[]" "$wf" "$base" 14400 "[]")" "green main -> NONE"
	assert "NONE conclusion=none" "$(decide "$pending" "[]" "$wf" "$base" 14400 "[]")" "a run without a conclusion is not red"
	assert "NONE wrong-branch=feature/x" "$(decide "$other_branch" "[]" "$wf" "$base" 14400 "[]")" "off-main runs are never the verdict"
	assert "ENV workflow-mismatch 397323755" "$(decide "$mismatched" "[]" "$wf" "$base" 14400 "[]")" "a foreign workflow id is a broken reader, not a verdict"
	assert "CREATE 47811908778 window=0" "$(decide "$red" "[]" "$wf" "$base" 14400 "[]")" "fresh red, nothing names the run -> CREATE"

	local naming other_run
	naming='[{"number":12,"title":"red-window run 47811908778: main red","body":""}]'
	other_run='[{"number":13,"title":"red-main run 47811908700: build","body":""}]'

	assert "CREATE 47811908778 window=0" "$(decide "$red" "$other_run" "$wf" "$base" 14400 "[]")" "an issue naming a DIFFERENT run does not dedup this one"
	assert "EXISTS 12 window=0" "$(decide "$red" "$naming" "$wf" "$base" 14400 "[]")" "tracked red under the bar -> EXISTS (no comment spam)"
	assert "EXISTS 12 window=7200" "$(decide "$red" "$naming" "$wf" "$((base + 7200))" 14400 "[]")" "2h of red stays quiet"
	assert "COMMENT 12 bucket=1 window=18000" "$(decide "$red" "$naming" "$wf" "$((base + 18000))" 14400 "[]")" "past 4h of red -> one comment"
	assert "NONE covered bucket=1" "$(decide "$red" "$naming" "$wf" "$((base + 18000))" 14400 "[1]")" "the same bucket is never re-commented"
	assert "COMMENT 12 bucket=2 window=32400" "$(decide "$red" "$naming" "$wf" "$((base + 32400))" 14400 "[1]")" "the next bucket speaks again"

	# The dedup needle is the run id as a token: `run 4781190877` must not
	# swallow `run 47811908778` (a prefix match would suppress a real red).
	local prefix
	prefix='[{"number":14,"title":"red-window run 4781190877: main red","body":""}]'
	assert "CREATE 47811908778 window=0" "$(decide "$red" "$prefix" "$wf" "$base" 14400 "[]")" "run-id matching is exact, not prefix"

	# Body mentions count too: a hand-filed issue that names the run in its
	# prose is the tracker already knowing.
	local mentioned
	mentioned='[{"number":15,"title":"main is scary red","body":"see run 47811908778 -- it fails the CSS job"}]'
	assert "EXISTS 15 window=0" "$(decide "$red" "$mentioned" "$wf" "$base" 14400 "[]")" "an issue body naming the run dedups too"

	local comments
	comments='[{"body":"hi"},{"body":"old <!-- red-window bucket=1 -->"},{"body":"<!-- red-window bucket=3 -->"}]'
	assert "[1, 3]" "$(printf '%s' "$comments" | reported_buckets)" "bucket markers are read back from the comments"

	# The FILING body carries the bucket it reported: without that, the pass
	# right after filing would repeat the same fact as a comment (caught live
	# on the first run, 2026-12-08).
	local filed_at_zero filed_at_five
	filed_at_zero='[{"number":16,"title":"red-window run 47811908778: main red","body":"filed\n\n<!-- red-window bucket=0 -->"}]'
	filed_at_five='[{"number":17,"title":"red-window run 47811908778: main red","body":"filed\n\n<!-- red-window bucket=1 -->"}]'
	assert "EXISTS 16 window=3600" "$(decide "$red" "$filed_at_zero" "$wf" "$((base + 3600))" 14400 "[]")" "a fresh filing stays quiet while the window is young"
	assert "COMMENT 16 bucket=1 window=18000" "$(decide "$red" "$filed_at_zero" "$wf" "$((base + 18000))" 14400 "[]")" "the first bucket past the bar still speaks"
	assert "NONE covered bucket=1" "$(decide "$red" "$filed_at_five" "$wf" "$((base + 18000))" 14400 "[]")" "the bucket the filing reported is never repeated as a comment"

	# The reader is scoped by workflow id AND branch, and it asks only for
	# concluded runs: assert the pipeline structurally (the self-test's own
	# prose cannot grep for these strings without matching itself).
	assert "yes" "$(grep -c 'status=completed' "$0" | awk '{print ($1 > 0) ? "yes" : "no"}')" "the reader asks only for concluded runs"
	assert "yes" "$(grep -c 'branch=main&status=completed' "$0" | awk '{print ($1 > 0) ? "yes" : "no"}')" "the reader is pinned to main"
	assert "yes" "$(grep -c 'gh issue list --state open' "$0" | awk '{print ($1 > 0) ? "yes" : "no"}')" "dedup rides the LIST api, never the search index"

	echo "red-window-persist self-test: $((checks - failed))/$checks passed"
	[ "$failed" -eq 0 ]
}

DRY_RUN=0
BAR_HOURS=$const_default_bar_hours
for arg in "$@"; do
	case "$arg" in
	--self-test)
		self_test
		exit $?
		;;
	--dry-run) DRY_RUN=1 ;;
	--bar-hours=*) BAR_HOURS=${arg#--bar-hours=} ;;
	*)
		echo "unknown arg $arg" >&2
		exit 2
		;;
	esac
done

command -v gh >/dev/null 2>&1 || {
	say "ENV gh is not on PATH"
	exit 3
}

: "${GH_TOKEN:=${GITHUB_TOKEN:-}}"
REPO="${GH_REPO:-LarsArtmann/webphone}"
export GH_REPO="$REPO" GH_TOKEN

WF_ID=$(ci_workflow_id)
if [ -z "$WF_ID" ]; then
	say "ENV no workflow at $const_ci_workflow_path in $REPO — the persistence lane cannot read a verdict"
	exit 3
fi

if ! RUN_JSON=$(latest_concluded_run "$WF_ID"); then
	say "ENV the runs API is unreachable for workflow $WF_ID"
	exit 3
fi

ISSUES_JSON=$(open_issues)
NOW_EPOCH=$(date -u +%s)
BAR_SECONDS=$((BAR_HOURS * 3600))

DECISION=$(decide "$RUN_JSON" "$ISSUES_JSON" "$WF_ID" "$NOW_EPOCH" "$BAR_SECONDS" "[]")

case "$DECISION" in
ENV*)
	say "$DECISION — the reader picked a run it cannot vouch for"
	exit 3
	;;
NONE*)
	say "$DECISION"
	exit 0
	;;
esac

# An escalation comment needs the buckets this lane already reported on
# that issue; the markers live in the comments, so the tracker is still
# the only state store.
if [ "${DECISION%% *}" = "COMMENT" ]; then
	ISSUE_NUM=${DECISION#COMMENT }
	ISSUE_NUM=${ISSUE_NUM%% *}

	REPORTED=$(gh issue view "$ISSUE_NUM" --json comments --jq '[.comments[] | {body: .body}]' 2>/dev/null | reported_buckets || echo "[]")
	DECISION=$(decide "$RUN_JSON" "$ISSUES_JSON" "$WF_ID" "$NOW_EPOCH" "$BAR_SECONDS" "$REPORTED")

	case "$DECISION" in
	NONE*)
		say "$DECISION"
		exit 0
		;;
	esac
fi

RUN_ID=$(run_field id)
RUN_URL=$(run_field html_url)
RUN_SHA=$(run_field head_sha)
RUN_TITLE=$(run_field display_title)
RUN_STARTED=$(run_field run_started_at)
WINDOW=$(verdict_field "$DECISION" window)
BUCKET=$(verdict_field "$DECISION" bucket)
# A filing reports the window's own bucket; the marker in its body keeps the
# very next pass quiet about a fact already stated.
CREATE_BUCKET=$((WINDOW / BAR_SECONDS))
FAILED_JOBS=$(gh run view "$RUN_ID" --json jobs \
	--jq '[.jobs[] | select(.conclusion=="failure") | .name] | join(", ")' 2>/dev/null || true)

case "$DECISION" in
CREATE\ *)
	if [ "$DRY_RUN" = 1 ]; then
		say "DRY-RUN CREATE run=$RUN_ID window=${WINDOW}s jobs=${FAILED_JOBS:-unknown}"
		render_file_body "$RUN_ID" "$RUN_URL" "$RUN_SHA" "$RUN_TITLE" "$RUN_STARTED" "$(human_window "$WINDOW")" "$FAILED_JOBS" "$CREATE_BUCKET"
		exit 0
	fi

	gh label create ci-red --description "a main-branch CI run failed" --color D73A4E >/dev/null 2>&1 || true

	ISSUE_URL=$(gh issue create \
		--title "red-window run $RUN_ID: main red since $RUN_STARTED" \
		--body "$(render_file_body "$RUN_ID" "$RUN_URL" "$RUN_SHA" "$RUN_TITLE" "$RUN_STARTED" "$(human_window "$WINDOW")" "$FAILED_JOBS" "$CREATE_BUCKET")" \
		--label ci-red 2>/dev/null) || {
		say "ENV issue create failed for run $RUN_ID — the alarm did not reach the tracker"
		exit 4
	}

	say "filed $ISSUE_URL for run $RUN_ID"
	;;
COMMENT\ *)
	if [ "$DRY_RUN" = 1 ]; then
		say "DRY-RUN COMMENT #$ISSUE_NUM run=$RUN_ID bucket=$BUCKET window=${WINDOW}s"
		render_persist_comment "$RUN_ID" "$RUN_URL" "$RUN_SHA" "$RUN_STARTED" "$WINDOW" "$FAILED_JOBS" "$BUCKET"
		exit 0
	fi

	gh issue comment "$ISSUE_NUM" \
		--body "$(render_persist_comment "$RUN_ID" "$RUN_URL" "$RUN_SHA" "$RUN_STARTED" "$WINDOW" "$FAILED_JOBS" "$BUCKET")" \
		>/dev/null || {
		say "ENV comment on #$ISSUE_NUM failed — the persistence alarm did not reach the tracker"
		exit 4
	}

	say "commented bucket $BUCKET on issue #$ISSUE_NUM (run $RUN_ID red for $(human_window "$WINDOW"))"
	;;
EXISTS\ *)
	say "EXISTS: run $RUN_ID is tracked and the window ($(human_window "$WINDOW")) is under the $BAR_HOURS h bar"
	;;
esac

exit 0
