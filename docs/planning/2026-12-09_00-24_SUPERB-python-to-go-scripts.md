# SUPERB plan: the Python-to-Go scripts conversion: one toolchain, zero .py

> STATUS: PLANNED 2026-12-09 00:24 CET — awaiting owner GO on Train 1. Nothing
> executed yet beyond research; every claim below was verified in this session
> by the command in its row. Inputs: the owner's question "can we convert the
> 13 Python scripts (scc: 10,386 lines / 8,165 code) to Go?", this session's
> `scc` measurement, the caller grep over workflows/nix/shell scripts, the
> structure scans of the three harnesses, TODO_LIST.md (no overlapping row),
> ROADMAP.md (no overlap), the two newest plans in this directory (format
> template: the 2026-12-07 bug-rate halving plan). Living backlog stays
> TODO_LIST.md; this file is the snapshot and the execution log (§ 11).
> Format: Markdown with a mermaid execution graph (§ 8), as requested.

## 0. The outcome and its number

**Outcome:** the repo carries its verification tooling in ONE language. The
number: **0 `.py` files in `scripts/` and 0 Python packages in the flake**
(selenium, chromedriver, pillow, python3, bandit), with every harness behaving
byte-identically: same verdict lines, same flags, same app names, same CI
verdicts, all lanes green throughout.

| Measure                                                                    | Baseline 2026-12-09 | After Train 1              | After Train 2 | After Train 3 | After Train 4 |
| -------------------------------------------------------------------------- | ------------------- | -------------------------- | ------------- | ------------- | ------------- |
| Python files in `scripts/`                                                 | 13                  | 12                         | 11            | 5             | 0             |
| Python code LOC (scc `code`)                                               | 8,165               | 5,393                      | 3,890         | 2,747         | ~0            |
| Python packages in the flake (selenium/chromedriver/pillow/bandit/python3) | 5                   | 4 (ci shell drops python3) | 2             | 0             | 0             |
| CI lanes on the Go toolchain                                               | 0 of 4              | 2 of 4                     | 3 of 4        | 4 of 4        | 4 of 4        |
| Harness self-test parity pins carried into Go                              | 0                   | scenario set               | 16 journeys   | 67+13+9 pins  | capture set   |

The LOC column is progress, not the goal: the goal is that no behavior changed
while the second language disappeared.

## 1. Facts the plan rests on

Every row was checked by a command in this session (2026-12-09, clean tree,
HEAD `b0bd2c4b`) unless marked "per doc".

| ID  | Fact                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | How checked                                                                                                           |
| --- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- |
| F1  | 13 Python files, 10,386 lines total, 829 blank, 1,392 comments, **8,165 code**, 1,627 summed complexity. The owner's pasted line is `scc`'s language table row for exactly this tree.                                                                                                                                                                                                                                                                                                                                                                      | `scc --include-ext py .`                                                                                              |
| F2  | The mass is three harnesses: `webphone-smoke.py` 3,329 lines (2,772 code), `ui-capture.py` 2,934 (2,200), `workflow-e2e.py` 1,832 (1,503) — together 8,095 lines = **78% of all lines, 79% of code LOC**. The ten utilities average 205 lines each.                                                                                                                                                                                                                                                                                                        | `scc --by-file --include-ext py .`                                                                                    |
| F3  | `webphone-smoke.py` is wired into TWO blocking lanes: CI step `webphone-smoke (live boot)` (`ci.yml:106`, `nix develop .#ci -c python3 …`) and the release gate (`release.sh:266`). Its scenario registry (`smoke.py:3298-3309`): core `run_checks` + restart, boot_failure, asr, dialgate, numberlogin, agent, faxcap, metrics, enroll, msglifecycle, ratelimit, drafts, push — 13 named scenarios.                                                                                                                                                       | `grep -n webphone-smoke .github/workflows/ci.yml scripts/release.sh`; `sed -n '3298,3309p' scripts/webphone-smoke.py` |
| F4  | `workflow-e2e.py` is the BLOCKING `workflow-e2e` CI job (`ci.yml:139`, `nix run .#workflow-e2e -- --bin ./result/bin/webphone`). Its nix env (`nix/apps.nix:122-127`) = python3 + selenium + chromium + chromedriver from the locked nixpkgs. It holds 16 `journey_*` functions (`workflow-e2e.py:268-1127`), the passkey one driving chromedriver's virtual authenticator (CTAP2/INTERNAL/resident-key/UV).                                                                                                                                               | `grep -n journey_ scripts/workflow-e2e.py`; `sed -n '122,127p' nix/apps.nix`                                          |
| F5  | `ui-capture.py` is NOT in CI by budget decision (LOCAL-ONLY + the prod `ui-track` lane): wired through `nix/apps.nix` (`ui-capture` + `ui-track` apps, env python3 + selenium + pillow + chromium + chromedriver) and `scripts/ui-night-pair.sh:56`. 43 top-level functions; island call-state shots are driven by importing the served `island/app/*.js` in the page (`run_island_step`, `CALL_STEPS`); pixel diff + heatmap ride pillow.                                                                                                                 | `grep -n "ui-capture\|ui-track" nix/apps.nix scripts/ui-night-pair.sh`; `grep -c "^def" scripts/ui-capture.py`        |
| F6  | The wired utilities and their exact callers: `strike-safety.py` → `scripts/docs-gates.sh:192,196` (self-test + rows, CI fast-checks runs this battery); `citation-sweep.py` → `scripts/audit-verify.sh:177-178` (advisory tail); `error-context.py` → `scripts/incident-bundle.sh:165` (+ AGENTS.md/README commands); `check-catalog-contract.py` → `ci.yml:66,78` (two lanes); `webphone-backup-drill.py` → `nix/vm-tests/backup-drill.nix:29` (flake check, KVM-gated); `status-index.py` → manual regen ritual + `scripts/status-predrain.sh:144` echo. | `grep -rn "\.py" scripts/*.sh nix/ .github/workflows/`                                                                |
| F7  | Four scripts have NO active caller anywhere (workflows, nix, shell, hooks): `md-table-shape.py` (zero references outside archived docs), `render-diff.py` (superseded by ui-capture's own `build_compare`; survives only as a `# nosec` audit note, TODO_LIST:2091), `perf-baseline.py` (historic T11 timing-baseline evidence, TODO_LIST:1952, no caller), `prod-cdr-read.py` (hand-run operator tool, zero references).                                                                                                                                  | repo-wide grep excluding `docs/{planning,status,drafts,research,review}`                                              |
| F8  | The devshell carries Python for the scripts' sake: main shell has `pkgs.python312Packages.bandit` (pinned 1.9.4 to agree with BuildFlow's runner) and `pkgs.python3`; the MINIMAL CI shell carries `pkgs.python3` with a comment naming the smoke as the only reason (the 2026-12-05 floating-interpreter fix lives in that comment).                                                                                                                                                                                                                      | `sed -n '85,160p' nix/devshell.nix`                                                                                   |
| F9  | No Go CDP client exists yet: go.mod has no chromedp/rod/selenium entry. Adding chromedp is a new DIRECT dependency (vendorHash re-pin obligation applies).                                                                                                                                                                                                                                                                                                                                                                                                 | `grep -i "chromedp\|selenium\|rod" go.mod` (empty)                                                                    |
| F10 | `webphone-smoke.py` is STDLIB-ONLY python (the devshell comment says so) — the CI lane needs no third-party interpreter packages, only the interpreter itself.                                                                                                                                                                                                                                                                                                                                                                                             | `nix/devshell.nix:130` comment                                                                                        |
| F11 | The parity pins that must survive the ports: error-context `--self-test` pins 67 checks (AGENTS.md), strike-safety a 13-case self-test (AGENTS.md), citation-sweep's self-test proves every class fires (9 sabotage-proven, TODO_LIST:110), status-index `--check` is mutation-proven, ui-capture has `--self-test` + `--dry-run`.                                                                                                                                                                                                                         | AGENTS.md Commands section; TODO_LIST:110; `--self-test` flags in the scripts                                         |
| F12 | The pre-commit hook carries a staged-`scripts/*.py` syntax gate (selftest cases 6b-6c exist for a 2026-11-11 ui-capture corruption class). A python-free tree simplifies the gate to a no-op (kept for the transition).                                                                                                                                                                                                                                                                                                                                    | `scripts/pre-commit-guard-selftest.sh:93-107`                                                                         |
| F13 | AGENTS.md's Commands section pins the exact python invocations (smoke scenarios, `error-context.py <code>`, the PYSEL dance for ui-capture, `nix run .#workflow-e2e`, ui-track env vars). Every cutover train owes the same-section rewrite, and AGENTS.md stays capped at 377 lines.                                                                                                                                                                                                                                                                      | AGENTS.md § Commands                                                                                                  |
| F14 | Prior-plan errata check: no TODO_LIST or ROADMAP row overlaps this conversion (the python mentions there are bandit triage, ASR providers, and an unrelated click-to-call idea); no Go smoke/e2e/capture cmd exists (`cmd/` holds only `webphone`).                                                                                                                                                                                                                                                                                                        | `grep -in python TODO_LIST.md ROADMAP.md`; `ls cmd/`                                                                  |
| F15 | The stack-side `telnyx-webhooks.py` bridge lives in the CONSUMING stack repos, not here; it is out of scope and stays Python.                                                                                                                                                                                                                                                                                                                                                                                                                              | AGENTS.md Tri-repo integration rules (per doc)                                                                        |

## 2. The Pareto breakdown

"Result" = weighted value, not raw LOC: CI robustness and closure size, dependency shedding, one-toolchain maintenance, and docs truth. Raw LOC is the effort side.

### The 1% that delivers 51% — port `webphone-smoke.py` → `cmd/webphone-smoke`

ONE file (7.7% of the files, 34% of code LOC) is the single highest-leverage
item: it is the only Python in the main CI test lane AND the release gate, it
is the largest file, and its cutover alone retires the CI shell's python3 (F8,
F10, killing the floating-interpreter class permanently), moves 2 of 4 CI lanes
onto the Go toolchain, and deletes a third of all Python code. Everything it
needs is stdlib-shaped Go: subprocess + net/http + multipart + SSE reader.

### +4% (cumulative ~15% of files) → 64% — port `workflow-e2e.py` → chromedp

The second file adds the second BLOCKING CI lane and the biggest dependency
win: chromedp speaks CDP natively, so selenium AND chromedriver leave the
flake's pinned env (chromium stays). The 16 journeys are independent functions
(F4), so the port is incremental with a parity gate per batch. Value beyond
LOC: the browser lane stops depending on the selenium-WireProtocol sandwich
that caused its own flake class, and journey helpers become reusable Go.

### +20% (cumulative ~62% of files) → 80% — port the six wired utilities + rewire

`strike-safety`, `citation-sweep`, `error-context`, `status-index`,
`check-catalog-contract`, `webphone-backup-drill` (1,143 code LOC together)
are small and mechanical, but they are the repo's gates: docs-gates'
strike-safety lane, audit-verify's advisory tail, incident-bundle, two CI
catalog lanes, and the KVM-gated backup drill. Their value is what they
UNLOCK: with them gone, bandit and python3 leave the devshell (F8), the
pre-commit python-syntax gate retires (F12), and AGENTS.md stops describing a
two-language toolchain (F13). This tier is where "docs tell the truth" lands.

### The remaining 20% → 100%

Three pieces, in value order: (a) `ui-capture.py` — the largest file but the
least CI leverage (LOCAL-ONLY; the prod ui-track lane is the only automated
consumer), and the hardest port (pillow heatmaps, CDP full-page capture, the
in-page island-step driver); (b) the unwired-four adjudication (F7) — two
deletions, one park, one small port; (c) the decommission sweep — bandit out
of the devshell, the python-free gate, flake closure verification, the final
AGENTS/docs truth pass. Skipping (a) leaves 27% of the Python and no single-
toolchain story; skipping (c) leaves the docs lying. Both are required for the
outcome number to reach 0.

## 3. Decisions (so they are not re-litigated)

| ID  | Decision                                                                                                                                                                                                                                                                                                                       | Why (fact)                                                                                                                  | Reopen when                                      |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------ |
| D1  | The ports stay BLACK-BOX: harness code imports nothing from `internal/`, still boots the real binary and verifies over HTTP/CDP only. Go ports live in new `cmd/` mains, never inside `internal/`.                                                                                                                             | The smoke's value is that it verifies the SHIPPED bytes (F3); importing internals would let tests and product lie together. | Owner ruling only.                               |
| D2  | EVERY port carries a parity gate: old Python and new Go run against the SAME binary; the verdict-line diff must be empty; the `.py` file deletes only in the cutover commit that follows a green CI run.                                                                                                                       | F11; the harnesses ARE the safety net — porting them unsafely removes the net.                                              | never.                                           |
| D3  | chromedp is the CDP client (new DIRECT dep, pinned version recorded in the spike commit); chromium keeps coming from the flake's locked nixpkgs; selenium + chromedriver + pillow packages delete with the app rewrites.                                                                                                       | F4, F9; chromedriver is a second moving part CDP does not need.                                                             | chromedp unmaintained / a fleet CDP lib emerges. |
| D4  | Self-test parity: each Go port carries a self-test with ≥ the pinned counts (67 errctx checks, 13 strike cases, 9 citation classes, status-index mutation cases, capture helper set); the count goes in the port commit + CHANGELOG line.                                                                                      | F11.                                                                                                                        | a pin's count legitimately grows.                |
| D5  | App and flag names are STABLE: `nix run .#workflow-e2e`, `.#ui-capture`, `.#ui-track` keep names and flags (`--bin`, `--base-url`, `--track`, …); `cmd/webphone-smoke` keeps `--bin/--base/--expect-version`.                                                                                                                  | F13; muscle memory and the stack E2E contract outlive the language.                                                         | an flag is actively wrong.                       |
| D6  | Invocation shapes: CI/release call the smoke via the `ci` devshell (`nix develop .#ci -c go run ./cmd/webphone-smoke --bin …` — toolchain already there, no browser env needed); the two browser lanes stay nix apps (ONE pinned env doctrine).                                                                                | F3, F4, F10; mirrors the existing e2e-app shape with the smallest closure churn.                                            | CI timing says otherwise (measure at T1.7).      |
| D7  | Unwired four (F7): DELETE `md-table-shape.py` and `render-diff.py` (zero callers, render-diff superseded by ui-capture's `build_compare`); PARK `perf-baseline.py` (it is the recorded T11 baseline tool — port only when latency work resumes); PORT `prod-cdr-read.py` (small operator tool → `cmd/webphone-docs cdr-read`). | F7 evidence rows. Deletions are deliberate registry-protocol acts with the evidence in the commit.                          | a caller reappears / owner re-rules.             |
| D8  | CHANGELOG `[Unreleased]` entry per landed train (ports are code-path changes); AGENTS.md command rows rewritten in the SAME train that changes the command; markdown owes the docs-gates `--check` battery before push.                                                                                                        | Conventions section; F13.                                                                                                   | docs-only residue never.                         |
| D9  | No new Python features during the transition: a bug in a not-yet-ported script fixes on the Python side; after its cutover the Go side owns it. No double maintenance.                                                                                                                                                         | two harness implementations of one behavior is the split-brain class.                                                       | never.                                           |
| D10 | Cutover discipline: one CI lane flips per commit and re-verifies; own-commits-only manual-push bar; stage+commit in ONE tool call (daemon races); every train starts with a full `buildflow` and ends with `scripts/ci-verdict.sh` green.                                                                                      | Concurrent-sessions + main-red history; the bug-rate plan's T02/T04 lessons.                                                | never.                                           |

## 4. Verschlimmbesser guards (what would make this WORSE)

1. **Porting semantics, not behavior.** A rewrite that "improves" verdict
   wording, output shapes, or check coverage silently breaks every consumer
   that greps the lines (AGENTS.md greps, release.sh, incident-bundle). The
   parity diff (D2) is the fence: byte-identical verdict lines first,
   improvements only as separate, separately-verified changes.
2. **Losing the black-box property (D1).** The moment the smoke imports
   `internal/config` to build fixtures, it verifies the developer's mental
   model instead of the binary. Config fixtures stay literal JSON bytes.
3. **Two live implementations forever.** D9 + the deletion in the same train:
   a train that ports but "temporarily" keeps both sides re-creates exactly
   the drift the conversion exists to kill.
4. **The browser lanes going red mid-transition.** chromedp and selenium must
   never both be half-wired: Train 2 flips the app in ONE commit after the
   full parity run, and the blocking CI job stays the arbiter (D10).
5. **Deleting the wrong unwired script.** F7's zero-caller evidence is the
   gate; `perf-baseline.py` is evidence-linked (T11) and PARKS, not deletes.

## 5. Comprehensive plan (30–100 min tasks, ALL of them, sorted by impact)

28 master tasks, ~2,200 minutes (~37 h) of focused work across five trains.
Impact: H = a CI lane or a dependency leaves / the docs stop lying; M = a gate
gets faster or simpler; L = an operator convenience moves language.

| ID   | Task                                                                                                                                             | Surfaces touched                                      | Min | Impact |
| ---- | ------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------- | --- | ------ |
| T0.1 | Spike: pin chromedp, `go get` + tidy, vendorHash re-pin, build sanity                                                                            | go.mod, go.sum, flake.nix (goModules hash)            | 60  | H      |
| T0.2 | Harness seam: decide `cmd/` layout; `cmd/webphone-smoke` skeleton (flags, boot/healthz, client, SSE reader, Check)                               | new `cmd/webphone-smoke/`                             | 90  | H      |
| T1.1 | Port the core `run_checks` suite (version/login/messages/fax/voicemail/contacts/history/manifest/openapi/CSP/404…)                               | `cmd/webphone-smoke`                                  | 100 | H      |
| T1.3 | Port `restart_scenario` + `boot_failure_scenario` + parity run                                                                                   | `cmd/webphone-smoke`                                  | 60  | H      |
| T1.4 | Port `asr_scenario` (+fake ASR server), `faxcap_scenario`, `enroll_scenario` + parity                                                            | `cmd/webphone-smoke`                                  | 90  | M      |
| T1.5 | Port `dialgate_scenario`, `numberlogin_scenario`, `metrics_scenario`, `agent_scenario` + parity                                                  | `cmd/webphone-smoke`                                  | 90  | M      |
| T1.6 | Port `msglifecycle_scenario` (+fake provider), `ratelimit_scenario`, `drafts_scenario` (+fake review API), `push_scenario` (+fake ntfy) + parity | `cmd/webphone-smoke`                                  | 100 | M      |
| T1.7 | SMOKE CUTOVER: ci.yml + release.sh + flake app names + ci-shell python3 out + AGENTS smoke block + delete the .py + CI green                     | `ci.yml`, `release.sh`, `nix/devshell.nix`, AGENTS.md | 60  | H      |
| T2.0 | E2E seam: `cmd/webphone-e2e` skeleton, chromedp bootstrap, seed/login/DOM-assert helpers                                                         | new `cmd/webphone-e2e/`                               | 60  | H      |
| T2.1 | Journeys 1-5: front door, tab nav, composer, live inbound, thread pin, snippet + parity                                                          | `cmd/webphone-e2e`                                    | 100 | H      |
| T2.2 | Journeys 6-10: contacts, language cookie, styled 404, palette + parity                                                                           | `cmd/webphone-e2e`                                    | 90  | M      |
| T2.3 | Journeys 11-16: island cascade, passkey (virtual authenticator), admin, line switcher, dial gate, voicemail + full parity                        | `cmd/webphone-e2e`                                    | 100 | H      |
| T2.4 | E2E CUTOVER: `nix/apps.nix` (drop chromedriver+selenium), ci.yml job, AGENTS e2e rows, delete the .py + CI green                                 | `nix/apps.nix`, `ci.yml`, AGENTS.md                   | 60  | H      |
| T3.1 | Port strike-safety → `cmd/webphone-docs strike-safety` (13-case self-test) + `docs-gates.sh` rewire                                              | `cmd/webphone-docs`, `scripts/docs-gates.sh`          | 60  | H      |
| T3.2 | Port citation-sweep (class set + sabotage self-test) + `audit-verify.sh` advisory tail rewire                                                    | `cmd/webphone-docs`, `scripts/audit-verify.sh`        | 90  | M      |
| T3.3 | Port error-context (67-check self-test) + `incident-bundle.sh` + AGENTS/README rows                                                              | `cmd/errctx`, `scripts/incident-bundle.sh`            | 90  | M      |
| T3.4 | Port status-index (scan + `--check` mutation cases) + regen the index                                                                            | `cmd/webphone-docs`, `docs/status/INDEX.md`           | 60  | M      |
| T3.5 | Port check-catalog-contract + the two `ci.yml` lanes + live parity                                                                               | `cmd/webphone-docs`, `ci.yml`                         | 60  | H      |
| T3.6 | Port webphone-backup-drill + `nix/vm-tests/backup-drill.nix` rewire + KVM-gated check green                                                      | `cmd/webphone-backup-drill`, `nix/vm-tests/`          | 90  | M      |
| T3.7 | UTILITIES CLOSEOUT: AGENTS wave, bandit + python3 out of the devshell, buildflow bandit disposition, CI green                                    | `nix/devshell.nix`, `.buildflow.yml`, AGENTS.md       | 60  | H      |
| T4.1 | Capture core: `cmd/webphone-capture` flags parity, CDP boot, seed/login, surface resolution                                                      | new `cmd/webphone-capture/`                           | 100 | M      |
| T4.2 | Capture shoot: CDP full-page capture, `run_island_step`, the 8 CALL_STEPS, session-table cleanup, fake CRM                                       | `cmd/webphone-capture`                                | 90  | M      |
| T4.3 | Capture pixels: stdlib-image pixel diff + heatmap + `--diff-clip`, gallery/compare builders, summary.json, `track()`                             | `cmd/webphone-capture`                                | 100 | L      |
| T4.4 | Capture parity + prod lane: `--self-test`/`--dry-run` parity, `ui-track` app rewrite, `ui-night-pair.sh` rewire                                  | `nix/apps.nix`, `scripts/ui-night-pair.sh`            | 60  | L      |
| T4.5 | Unwired-four adjudication (D7): evidence rows, two deletions, one park note, `prod-cdr-read` port                                                | `scripts/`, `cmd/webphone-docs`                       | 60  | L      |
| T4.6 | Decommission: pre-commit py-gate simplify + python-free arch gate + flake closure verify + final AGENTS/docs sweep                               | `.githooks/`, `internal/arch`, flake, AGENTS.md       | 60  | M      |
| T4.7 | Final verification battery: full `buildflow`, `nix flake check`, both browser lanes, docs battery, commit + CI green                             | everything                                            | 90  | H      |

## 6. Fine breakdown (EVERY task, max 12 min each, sorted by impact)

142 micro-tasks. "Ref" = the master task above. Parity runs (P rows) are the
D2 gates: a train does not proceed past a failed P row.

| #   | Task                                                                                                                                                                   | Ref  | Min |
| --- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---- | --- |
| 001 | Read chromedp releases/changelog; pick the pin; check the go floor against go.mod                                                                                      | T0.1 | 12  |
| 002 | how-to-golang policy check (banned list, fleet precedent note)                                                                                                         | T0.1 | 8   |
| 003 | `go get chromedp@<pin>` + `go mod tidy` (same breath, per AGENTS.md)                                                                                                   | T0.1 | 8   |
| 004 | vendorHash re-pin: `nix build .#webphone.goModules --rebuild` in ONE command, apply `got:`                                                                             | T0.1 | 12  |
| 005 | `go build ./...` + targeted `go test -count=1 ./internal/...` sanity                                                                                                   | T0.1 | 10  |
| 006 | Commit the dep train (own message, not daemon-pattern; hooks pass)                                                                                                     | T0.1 | 10  |
| 007 | Decide `cmd/` layout (smoke, e2e, capture, docs multi-call, errctx, backup-drill); record it                                                                           | T0.2 | 10  |
| 008 | `cmd/webphone-smoke`: main + `--bin/--base/--expect-version/--work-dir` flags + `free_port`                                                                            | T0.2 | 12  |
| 009 | boot(binary, env, workdir) + `/healthz` wait + terminate/kill helpers                                                                                                  | T0.2 | 10  |
| 010 | Smoke client: request wrapper, `login`, `adopt_csrf`, `hook`                                                                                                           | T0.2 | 12  |
| 011 | SSE reader goroutine (stop channel + sink) + `wait_for`                                                                                                                | T0.2 | 12  |
| 012 | `multipart_body` + `oversized_upload` + config-file writers                                                                                                            | T0.2 | 12  |
| 013 | `Check` type (ok/skip) + the `smoke: N passed` verdict line, byte-shaped                                                                                               | T0.2 | 8   |
| 014 | First blood: build, boot a real binary, one login check green                                                                                                          | T0.2 | 12  |
| 015 | Core: version stamp + `/version` + `--expect-version` + `/endpoints` checks                                                                                            | T1.1 | 10  |
| 016 | Core: login/whoami/session resume + CSRF rotation checks                                                                                                               | T1.1 | 10  |
| 017 | Core: messages send/list + inbound via hook + SSE `threads` nudge + attachments                                                                                        | T1.1 | 12  |
| 018 | Core: mms/lightbox/transcript + failed-bubble verdict classes                                                                                                          | T1.1 | 10  |
| 019 | Core: fax send/receipt/status verdicts + fax capability interplay                                                                                                      | T1.1 | 12  |
| 020 | Core: voicemail summary/messages/read/read-all + the wire fixture (`saved` spelling)                                                                                   | T1.1 | 12  |
| 021 | Core: contacts CRUD/import + snippets + thread flags (pinned/archived/muted, `on=N`)                                                                                   | T1.1 | 12  |
| 022 | Core: history/transcripts/reports + styled 404/405 + CSP `report-uri` checks                                                                                           | T1.1 | 12  |
| 023 | Core: manifest/PWA + openapi + config.js + dashboard nonce-CSP + login-page checks                                                                                     | T1.1 | 12  |
| 024 | P1: py smoke vs go smoke, same binary, verdict diff empty                                                                                                              | T1.1 | 12  |
| 025 | `restart_scenario`: drain, post-restart resume, SSE re-subscribe                                                                                                       | T1.3 | 12  |
| 026 | `boot_failure_scenario`: config classes, exit codes 1/2, the 5-part contract                                                                                           | T1.3 | 12  |
| 027 | P2: restart + boot failure parity                                                                                                                                      | T1.3 | 8   |
| 028 | Fake ASR server (httptest) + the wire fixture bytes                                                                                                                    | T1.4 | 12  |
| 029 | `asr_scenario`: off 404 / on transcribe + Settings row + view-prop gating                                                                                              | T1.4 | 10  |
| 030 | `faxcap_scenario`: off notice/settings row; default byte-parity panel                                                                                                  | T1.4 | 10  |
| 031 | `enroll_scenario`: `-enroll-passkey` token, shared-journal verify, burn 503, page render                                                                               | T1.4 | 12  |
| 032 | P3: asr + faxcap + enroll parity                                                                                                                                       | T1.4 | 8   |
| 033 | `dialgate_scenario`: deny/allow windows, override spend, 404 off, inline chip                                                                                          | T1.5 | 12  |
| 034 | `numberlogin_scenario`: the number-first login door                                                                                                                    | T1.5 | 10  |
| 035 | `metrics_scenario`: beacon off default / on legs + wire-vocabulary fence                                                                                               | T1.5 | 12  |
| 036 | `agent_scenario`: fake review API — prefill, approve relay, discard, mode, disposition                                                                                 | T1.5 | 12  |
| 037 | P4: dialgate + numberlogin + metrics + agent parity                                                                                                                    | T1.5 | 8   |
| 038 | Fake provider (switchable) + `msglifecycle`: receipt, delivered/refused/outage verdicts                                                                                | T1.6 | 12  |
| 039 | `msglifecycle` part 2: retry lane + idem replay + SSE delivery                                                                                                         | T1.6 | 10  |
| 040 | `ratelimit_scenario`: login/compose/hooks/csrf fences + `Retry-After`                                                                                                  | T1.6 | 12  |
| 041 | `drafts_scenario` part 1: fake agent review API + ai-draft prefill                                                                                                     | T1.6 | 10  |
| 042 | `drafts_scenario` part 2: approve, discard, mode, review, disposition                                                                                                  | T1.6 | 10  |
| 043 | `push_scenario` part 1: fake ntfy + register/CSRF dance + write-only token                                                                                             | T1.6 | 10  |
| 044 | `push_scenario` part 2: rotation, urgent ring wake, end/stand-down, post-deregister silence                                                                            | T1.6 | 12  |
| 045 | P5: full-scenario parity (py vs go, all 13 named scenarios)                                                                                                            | T1.6 | 12  |
| 046 | `ci.yml` smoke step → the Go invocation (D6 shape)                                                                                                                     | T1.7 | 10  |
| 047 | release.sh smoke gate → the Go invocation                                                                                                                              | T1.7 | 6   |
| 048 | `nix/devshell.nix`: drop python3 from the `ci` shell; rewrite the comment truthfully                                                                                   | T1.7 | 6   |
| 049 | AGENTS.md § Commands: smoke block rewrite (same scenarios, new runner)                                                                                                 | T1.7 | 10  |
| 050 | Delete `scripts/webphone-smoke.py` + CHANGELOG `[Unreleased]` entry + ONE-call commit                                                                                  | T1.7 | 8   |
| 051 | Push; `scripts/ci-verdict.sh <sha>` poll to green (smoke lane)                                                                                                         | T1.7 | 12  |
| 052 | `cmd/webphone-e2e`: main + flags (`--bin/--keep/--self-test`) + chromedp alloc + browser flags                                                                         | T2.0 | 12  |
| 053 | Seed fixtures via the API + login helper + cookie handling                                                                                                             | T2.0 | 12  |
| 054 | DOM-assert helpers (wait ready/text/attr) + Check + the `workflow e2e: N passed` verdict                                                                               | T2.0 | 10  |
| 055 | `journey_login_front_door`                                                                                                                                             | T2.1 | 10  |
| 056 | `journey_tab_navigation` (window marker survives = no reload)                                                                                                          | T2.1 | 8   |
| 057 | `journey_composer_send` + `journey_live_inbound` (hook → SSE → morph in the open page)                                                                                 | T2.1 | 12  |
| 058 | `journey_thread_pin` + `journey_snippet_fill`                                                                                                                          | T2.1 | 10  |
| 059 | P6: journeys 1-5 parity                                                                                                                                                | T2.1 | 8   |
| 060 | `journey_contacts` (add/delete + the `hx-confirm` alert via chromedp)                                                                                                  | T2.2 | 12  |
| 061 | `journey_language_cookie` (wp-lang relabel)                                                                                                                            | T2.2 | 8   |
| 062 | `journey_styled_404`                                                                                                                                                   | T2.2 | 6   |
| 063 | `journey_palette` (Ctrl+K navigation)                                                                                                                                  | T2.2 | 10  |
| 064 | P7: journeys 6-10 parity                                                                                                                                               | T2.2 | 8   |
| 065 | `journey_island_scope` part 1: generic classes styled inside `.island`                                                                                                 | T2.3 | 10  |
| 066 | `journey_island_scope` part 2: inert in `#tab-content`; body-level `#wp-sse-live` fixed dot                                                                            | T2.3 | 10  |
| 067 | `journey_passkey` part 1: virtual authenticator via CDP (CTAP2/INTERNAL/resident-key/UV)                                                                               | T2.3 | 12  |
| 068 | `journey_passkey` part 2: `-enroll-passkey` seed + ceremony + whoami names the mapped user                                                                             | T2.3 | 12  |
| 069 | `journey_admin` + `journey_line_switcher` (switch → reload → second line)                                                                                              | T2.3 | 12  |
| 070 | `journey_dial_gate` (inline deny + spent override)                                                                                                                     | T2.3 | 8   |
| 071 | `journey_voicemail` part 1: mailboxes + read state through the real UI                                                                                                 | T2.3 | 10  |
| 072 | `journey_voicemail` part 2: toast honesty + the 206 Range lane                                                                                                         | T2.3 | 10  |
| 073 | P8: FULL e2e parity (py vs go, all 16 journeys, verdict diff empty)                                                                                                    | T2.3 | 12  |
| 074 | `nix/apps.nix`: workflow-e2e app → the Go binary + chromium only (selenium+chromedriver out)                                                                           | T2.4 | 10  |
| 075 | `ci.yml` workflow-e2e job → the new invocation                                                                                                                         | T2.4 | 6   |
| 076 | AGENTS.md: workflow-e2e rows rewrite                                                                                                                                   | T2.4 | 8   |
| 077 | Delete `scripts/workflow-e2e.py` + CHANGELOG + commit                                                                                                                  | T2.4 | 8   |
| 078 | Push; ci-verdict green (blocking e2e job)                                                                                                                              | T2.4 | 12  |
| 079 | Read strike-safety rules (pipe-split fence, verbatim verdict fence, the 13 cases)                                                                                      | T3.1 | 8   |
| 080 | `cmd/webphone-docs strike-safety`: rows/verdict core                                                                                                                   | T3.1 | 12  |
| 081 | The 13-case self-test port (exact case list)                                                                                                                           | T3.1 | 12  |
| 082 | `docs-gates.sh:192,196` rewire + local battery run                                                                                                                     | T3.1 | 10  |
| 083 | Delete strike-safety.py + CHANGELOG                                                                                                                                    | T3.1 | 6   |
| 084 | Read citation-sweep: the cite grammar (relative/absolute/qualified/suffix/basename, ranges)                                                                            | T3.2 | 10  |
| 085 | `cmd/webphone-docs citation-sweep`: resolver core                                                                                                                      | T3.2 | 12  |
| 086 | The five classes + the `N cite(s): OK …` summary shape                                                                                                                 | T3.2 | 10  |
| 087 | Sabotage self-test port (every class fires)                                                                                                                            | T3.2 | 12  |
| 088 | `audit-verify.sh:177` advisory tail rewire                                                                                                                             | T3.2 | 6   |
| 089 | Live parity: `182 cite(s): OK 182` shape + delete the .py                                                                                                              | T3.2 | 10  |
| 090 | Read error-context outputs (registry row, seam files, family pin, ledger, commits)                                                                                     | T3.3 | 10  |
| 091 | `cmd/errctx`: registry row + seam-files sections                                                                                                                       | T3.3 | 12  |
| 092 | `cmd/errctx`: lessons/ledger mentions + last-5 commits + `--json` mode                                                                                                 | T3.3 | 12  |
| 093 | The 67-check self-test port (count pinned)                                                                                                                             | T3.3 | 12  |
| 094 | `incident-bundle.sh:165` rewire + AGENTS/README command rows                                                                                                           | T3.3 | 8   |
| 095 | Delete error-context.py + CHANGELOG                                                                                                                                    | T3.3 | 6   |
| 096 | `cmd/webphone-docs status-index`: scan + index build                                                                                                                   | T3.4 | 12  |
| 097 | `--check` mode + mutation cases (missing/stale/renamed)                                                                                                                | T3.4 | 10  |
| 098 | Regen `docs/status/INDEX.md`; zero-diff drift proof                                                                                                                    | T3.4 | 8   |
| 099 | Delete status-index.py (+ status-predrain echo text touch-up)                                                                                                          | T3.4 | 4   |
| 100 | `cmd/webphone-docs catalog-contract`: export-tree walk + frontmatter checks                                                                                            | T3.5 | 12  |
| 101 | Schema load + violation report + exit codes                                                                                                                            | T3.5 | 10  |
| 102 | `ci.yml:66,78` rewire + live parity on a rendered export tree                                                                                                          | T3.5 | 10  |
| 103 | Delete check-catalog-contract.py + CHANGELOG                                                                                                                           | T3.5 | 6   |
| 104 | Read backup-drill steps (snapshot → wipe → restore → verify)                                                                                                           | T3.6 | 10  |
| 105 | `cmd/webphone-backup-drill` core port                                                                                                                                  | T3.6 | 12  |
| 106 | `nix/vm-tests/backup-drill.nix:29` rewire                                                                                                                              | T3.6 | 8   |
| 107 | Run the KVM-gated `webphone-backup-drill` check green                                                                                                                  | T3.6 | 12  |
| 108 | Delete webphone-backup-drill.py + CHANGELOG                                                                                                                            | T3.6 | 4   |
| 109 | AGENTS.md: strike-safety/status-index/citation-sweep/errctx/catalog rows rewrite                                                                                       | T3.7 | 10  |
| 110 | Devshell: bandit + python3 out (main shell); comment truth                                                                                                             | T3.7 | 8   |
| 111 | BuildFlow bandit step disposition (`.buildflow.yml` note if the tool needs one)                                                                                        | T3.7 | 10  |
| 112 | Push; ci-verdict green (fast-checks docs battery incl. the strike-safety lane)                                                                                         | T3.7 | 12  |
| 113 | `cmd/webphone-capture`: main + FULL flag parity (`--viewport/--label/--threads/--crm/--track/--self-test/--dry-run/--diff-clip/--prune/--track/--insecure/--host-map`) | T4.1 | 12  |
| 114 | CDP boot: chromium path, viewport, prefers-color-scheme emulation, insecure-origin flags                                                                               | T4.1 | 12  |
| 115 | `seed()` + `login_remote` (session cookie injection)                                                                                                                   | T4.1 | 12  |
| 116 | `resolve_remote_surfaces` + `fetch_version_info` + `has_admin_nav` probes                                                                                              | T4.1 | 10  |
| 117 | `shoot()`: CDP captureBeyondViewport full-page + viewport fallback                                                                                                     | T4.2 | 12  |
| 118 | `run_island_step`: in-page dynamic import of the served `island/app/*.js` (chromedp Eval)                                                                              | T4.2 | 12  |
| 119 | CALL_STEPS 1 of 2 (ringing/established/keypad/transfer/dock)                                                                                                           | T4.2 | 12  |
| 120 | CALL_STEPS 2 of 2 (ended/incoming/queue) + per-shot session-table cleanup                                                                                              | T4.2 | 12  |
| 121 | Fake CRM server + `--crm` crm-context DOM asserts                                                                                                                      | T4.2 | 10  |
| 122 | PNG decode + geometry (stdlib image)                                                                                                                                   | T4.3 | 10  |
| 123 | `pixel_diff`: per-pixel delta + changed-% at the 0.5% badge threshold                                                                                                  | T4.3 | 12  |
| 124 | Heatmap render + `--diff-clip` common-region diff                                                                                                                      | T4.3 | 12  |
| 125 | `build_gallery` + `build_compare` HTML emitters (shape parity)                                                                                                         | T4.3 | 12  |
| 126 | summary.json ledger + stable `shot_key` values                                                                                                                               | T4.3 | 8   |
| 127 | `track()`: history ledger, prune/newest-N retention                                                                                                                    | T4.3 | 12  |
| 128 | `--self-test`: every pure helper parity (browser-free)                                                                                                                 | T4.4 | 12  |
| 129 | `--dry-run`: login + resolve, exits before a browser starts                                                                                                            | T4.4 | 8   |
| 130 | `nix/apps.nix`: ui-capture + ui-track apps → Go + chromium (pillow+selenium+chromedriver out)                                                                          | T4.4 | 10  |
| 131 | `ui-night-pair.sh:56` rewire                                                                                                                                           | T4.4 | 4   |
| 132 | P9: capture parity — same boot, same shot set, same summary.json shape                                                                                                 | T4.4 | 12  |
| 133 | Evidence row: md-table-shape zero callers → delete                                                                                                                     | T4.5 | 6   |
| 134 | Evidence row: render-diff superseded (build_compare) → delete                                                                                                          | T4.5 | 8   |
| 135 | Evidence row: perf-baseline is the T11 tool → PARK note in the plan log                                                                                                | T4.5 | 6   |
| 136 | Port `prod-cdr-read` → `cmd/webphone-docs cdr-read` (152 lines)                                                                                                        | T4.5 | 12  |
| 137 | Execute D7: git rm the two deletes + CHANGELOG + commit                                                                                                                | T4.5 | 8   |
| 138 | Pre-commit Gate 3: simplify the staged-.py syntax check; selftest cases 6b-6c adjust                                                                                   | T4.6 | 10  |
| 139 | Python-free gate: an `internal/arch` test greps the tree for `scripts/*.py` (fails if any returns)                                                                     | T4.6 | 10  |
| 140 | Flake closure verify: no python3/selenium/chromedriver/pillow/bandit in any shell or app                                                                               | T4.6 | 10  |
| 141 | AGENTS.md final truth sweep: run every Commands-section line once                                                                                                      | T4.6 | 12  |
| 142 | Final battery: buildflow + `nix flake check` + both browser lanes + docs battery; commit; push; ci-verdict green                                                       | T4.7 | 12  |

## 7. Effort roll-up

| Train    | Master tasks        | Micro-tasks | Minutes        |
| -------- | ------------------- | ----------- | -------------- |
| 0        | 2                   | 14          | 150            |
| 1 (1%)   | 6                   | 37          | ~600           |
| 2 (4%)   | 4                   | 27          | ~440           |
| 3 (20%)  | 7                   | 34          | ~500           |
| 4 (rest) | 8                   | 30          | ~560           |
| Total    | 27 (+1 spike split) | 142         | ~2,250 (~37 h) |

## 8. Execution graph

```mermaid
flowchart TD
    A["Baseline: 13 py files, 8,165 code LOC, 5 python packages in the flake"] --> G0{"Owner GO"}
    G0 --> S0
    subgraph S0["Train 0 - groundwork (~2.5 h)"]
        A1["T0.1 chromedp pin + vendorHash re-pin"] --> A2["T0.2 cmd/ harness seam + first green boot"]
    end
    S0 --> S1
    subgraph S1["Train 1 - smoke port: the 1 percent delivers 51 percent"]
        B1["T1.1 core run_checks suite"] --> B2["T1.3 restart + boot failure"]
        B2 --> B3["T1.4 asr / faxcap / enroll"]
        B3 --> B4["T1.5 dialgate / numberlogin / metrics / agent"]
        B4 --> B5["T1.6 msglifecycle / ratelimit / drafts / push"]
        B5 --> P5{"Parity gate: verdict diff empty"}
        P5 --> B6["T1.7 CI + release cutover; ci-shell python3 out; delete smoke.py"]
    end
    S1 --> S2
    subgraph S2["Train 2 - browser E2E: cumulative 64 percent"]
        C1["T2.1 journeys 1-5"] --> C2["T2.2 journeys 6-10"] --> C3["T2.3 cascade / passkey / admin / switch / dialgate / voicemail"]
        C3 --> P8{"Parity gate: 16 journeys"} --> C4["T2.4 nix app cutover: selenium + chromedriver out; delete e2e.py"]
    end
    S2 --> S3
    subgraph S3["Train 3 - wired utilities: cumulative 80 percent"]
        D1["T3.1 strike-safety"] --> D2["T3.2 citation-sweep"] --> D3["T3.3 error-context"]
        D3 --> D4["T3.4 status-index"] --> D5["T3.5 catalog-contract"] --> D6["T3.6 backup-drill"]
        D6 --> D7["T3.7 AGENTS wave; bandit + python3 out of the devshell"]
    end
    S3 --> S4
    subgraph S4["Train 4 - the remaining 20 percent to 100"]
        E1["T4.1 capture core"] --> E2["T4.2 shoot + island call steps"] --> E3["T4.3 pixels + gallery + track"]
        E3 --> E4["T4.4 parity + ui-track lane"] --> E5["T4.5 unwired-four adjudication (D7)"]
        E5 --> E6["T4.6 decommission + python-free gate"] --> E7["T4.7 final battery: buildflow + flake check + CI"]
    end
    E7 --> Z["Done: 0 py files, one toolchain, all lanes green"]
```

## 9. Verification gates (per train)

| Gate    | A train is DONE only when…                                                                                                                                                                                                                                       |
| ------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Train 0 | `go build ./...` green; `nix build .#webphone.goModules` pin matches; a real binary boots under `cmd/webphone-smoke` and passes one check.                                                                                                                       |
| Train 1 | P5 diff empty (all 13 scenarios, both implementations, same binary); CI smoke lane green via the Go runner; `scripts/webphone-smoke.py` deleted; release.sh smoke step green locally.                                                                            |
| Train 2 | P8 diff empty (16 journeys); `nix run .#workflow-e2e -- --bin …` green with NO chromedriver/selenium in the closure; blocking CI job green.                                                                                                                      |
| Train 3 | All five rewired callers green (docs-gates battery, audit-verify, incident-bundle, two catalog CI lanes, KVM backup-drill check); self-test counts carried (67/13/9/mutation); devshell closure contains no python.                                              |
| Train 4 | P9 parity (same shot set + summary.json shape); `--self-test` + `--dry-run` green; ui-track verified against a loopback TLS-front boot (never prod); 0 `.py` files; the new arch gate green; full buildflow + `nix flake check` + `scripts/ci-verdict.sh` green. |

## 10. Scope fences (what this plan deliberately does NOT do)

- No behavior changes: verdict lines, flags, app names, JSON shapes stay
  byte-compatible (D2, D5). Improvements come only as separate trains after
  100%.
- No `internal/` imports in harness code (D1); no test seams exposed for the
  harnesses' benefit.
- No stack-repo work: `telnyx-webhooks.py` and the consuming stack stay
  Python (F15) and are NOT counted in the 0-.py number.
- No pillow-equivalent imaging library: stdlib `image/png` + hand-rolled diff
  keeps the dependency graph flat; if heatmap quality regresses, THAT is a
  reopen trigger, not a library grab.
- No deletion without evidence: D7's two deletes cite F7's zero-caller grep in
  their commit messages.
- Nothing here touches the product's served bytes, so no DOM-contract or
  browser-E2E obligation triggers except where the harness itself changes.

## 11. Execution log (sessions append; never rewrite landed rows)

| Date       | Train / task | Result                                                                             | Evidence              |
| ---------- | ------------ | ---------------------------------------------------------------------------------- | --------------------- |
| 2026-12-09 | Plan drafted | Research done (§ 1 facts F1-F15 all command-verified this session); plan committed | this file, its commit |
