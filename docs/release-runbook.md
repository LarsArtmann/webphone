# Release runbook (v2.x)

The dance that cut v2.0.0, written down so the next release is a
checklist, not archaeology. The auto-commit daemon commits AND pushes
continuously — work in small, explicitly-committed units, and leave an
EXPLICIT narrative commit at every phase boundary (the daemon's
"chore: auto-commit" sweeps are never the record; before switching
phases, verify `git log -1` carries your message). The daemon has
also re-introduced formatting drift by sweeping foreign files
mid-train (2026-09-22 operator.js in the stack) — before any gate run
on a repo the daemon touched, `git diff` the last daemon commit and
re-run the formatter if it moved styled files.

1. **Fold**: CHANGELOG `Unreleased` → dated section; sync
   FEATURES/TODO_LIST/ROADMAP; explicit commit per doc group.
2. **Bump `webphoneVersion`** in flake.nix (package version AND the
   `/version` ldflags injection — one let-binding; keep it equal to
   the new tag).
   2b. **Served-markup obligation (standing)**: ANY train that changed the
   served bytes — a tab panel, the shell, an island asset, `app.css` —
   owes a fresh run of the consuming stack's browser E2E
   (`tests/browser-e2e.py` in nix-international-telephony, budget 445s).
   It cannot run from this repo, so it is the ONE gate that is routinely
   forgotten: the last layout train (2026-10-29, master-detail split +
   collapsible island + three new ids) shipped without it, and the
   obligation travelled only in a status doc. Record the run in the
   stack session that bumps this repo; if the E2E is red, the bump is
   blocked, not deferred. DOM-contract ids to check against:
   `docs/dom-contract.md` (pinned block + § Notes for the 2026-10-29
   layout ids).

3. **Gates**: prelude `nix develop -c buildflow doctor` — the
   toolchain/policy verdict BEFORE the gate runs, so a stale binary or a
   mangled `.buildflow.yml` fails the prelude instead of the middle of a
   train (2026-10-08: a daemon commit truncated 69 `skip_steps` lines and
   sat undetected ~16 h); then `BUILDFLOW_NO_RESULT_CACHE=1 buildflow`,
   `nix develop -c go test -count=1 ./...`, `nix flake check`,
   `python3 scripts/webphone-smoke.py`. The type gate now rides
   `nix flake check` (`island-typecheck`), and a red one is a RELEASE
   blocker like a red test: the served JavaScript is checked by
   `tsc --checkJs --strict` over every asset file, so run
   `TSC=$(nix build --no-link --print-out-paths nixpkgs#typescript)/bin/tsc
   && $TSC -p . --noEmit` directly when you want the error text instead of
   a sandbox failure (see docs/type-gate.md). A webphone bump that reds the
   type check is a STACK-VISIBLE event too. If the train bumped
   cqrs-htmx or go-sse: also re-run `BenchmarkHubFanOut` and append a
   dated table to
   `docs/reviews/2026-09-18_hub-fanout-baseline.md` (MD1 rule; next
   re-run should use `-benchtime=1s -count=5` instead of
   `-benchtime 2000x` for tighter numbers). After a hash pin changes
   (the vendorHash re-pin a deps bump owes), read the COMMITTED diff,
   not the stat: a prefix-only `sed` once left a half-placeholder hash
   (2026-12-04) that the stat could not show. Gate-close duty:
   `nix develop -c buildflow timings --regressions` — spot a slowed step
   before tagging; the timing DB lives in `~/.local/state/buildflow/`
   (never the tree), so rebaseline only deliberately.
4. **Tag + push**: annotated `git tag -a vX.Y.Z -m ...`, push main +
   tag (verify with `git ls-remote` — the daemon may have pushed
   already).
5. **Link check**: `nix run nixpkgs#lychee -- .` — after the push, so
   the new tag link resolves. The repo-root `lychee.toml` carries the
   private-repo `exclude` set — each exclusion must carry its own
   verified-live evidence in a header comment (the unauthenticated
   checker 404s private repos; the `gh` credentials verify them
   elsewhere). The v2.13.0 train killed by exactly one dead link here
   (an archived report's `../planning/` hop left one level short by the
   archive `git mv`) — after ANY archive move, re-run lychee before
   the release attempt.
6. **Stack bump** (`~/projects/nix-international-telephony`):
   `nix flake lock --update-input webphone`, commit the lock.
7. **Stack gates**: `nix build -L .#telephony-browser` (browser E2E,
   chromium NixOS test — THE island regression gate, deliberately
   outside `checks` for its ~1-2 GB chromium closure; forced rebuild:
   `nix build -L --rebuild .#telephony-browser`, budget 445s);
   `nix build -L .#checks.x86_64-linux.telephony-webphone` (webphone
   VM test); full `nix flake check` with the new lock before
   announcing.
   7b. **Pre-bump form (no push, no pin ritual)**: the same suite can
   run against a NOT-yet-pushed webphone checkout from the stack repo —
   `nix build -L --override-input webphone path:<checkout>
   .#telephony-browser` (CI runs the same suite as
   `nix build -L .#legacyPackages.x86_64-linux.telephony-browser`).
   Always record the evaluated tree hash of the tree you tested: a
   2026-10-29 run evaluated at ~15:40 while the newest layout ids
   landed ~16:00+, so green through that arc proved nothing about the
   newer markup — it owed one more E2E once that train settled.
8. **aarch64**: `nix build .#webphone --system aarch64-linux` — plain
   `nix flake check` silently omits aarch64 (it says so in a
   warning). The script then asserts the built ELF's machine bytes
   (`b700` = EM_AARCH64) because `--system` is a restricted setting
   an untrusted client's nix may silently ignore while exiting 0.
   Do NOT reach for `nix flake check --all-systems` as the fix: it is
   evaluation-only for other systems (verified 2026-09-19 — zero
   derivations built, "running 0 flake checks") and gates nothing.
   Checks DO cross-build if you name them:
   `nix build .#checks.aarch64-linux.island-lint` ran green
   cross-arch (oxlint substitutes from cache.nixos.org), so the
   aarch64 gate is explicit cross-builds of the package + the checks
   you care about.
9. **Closing sweep**: any command that boots a server for verification
   ends by PROVING the process dead (`pgrep -f <pattern> || echo
   dead`) — only processes YOU booted; CHANGELOG link edits outside a
   train get a `nix run nixpkgs#lychee -- .`; the post-train tree
   sees `BUILDFLOW_NO_RESULT_CACHE=1 buildflow` once (gitleaks/
   codespell on demand — or via `scripts/buildflow.sh`, which
   promotes them); the daemon's last commits verified pushed
   (`git ls-remote origin main` vs local HEAD).

## Hard-won release rules (2026-09-23 tail, the v2.6.0 E2E stalls)

- **Served-markup changes owe the stack E2E**: any diff that moves the
  served markup (templ/components/partials), the DOM-contract ids, or
  the island assets the stack's `tests/browser-e2e.py` greps MUST
  re-run step 7's `.#telephony-browser` against the new lock before the
  tag. The Go tests + island specs pin the contract in-repo; only the
  cross-repo E2E proves the consuming stack still drives the island.
  A train that only touches server internals, docs, or Go logic the E2E
  never exercises is exempt — state the exemption explicitly.
  Open obligation (2026-10-02, master-todo train T11–T15, T17, T18): the served
  markup DID move — head `modulepreload` links (layout.templ), the
  island diagnostics gear + dial hint + DTMF tone trail (phone.templ,
  shell.js, island assets), the history panel (outcome filter, day
  groups, missed styling, `hx-push-url`, filter-aware empty copy), the
  fax panel (transmit timeline `wp-fax-steps`, resend button on failed
  outbound rows), the voicemail player chrome (play/speed buttons,
  scrub canvas, time readout, controls-free `<audio>`), the
  island's SSE-recovery + incoming-call announcements (session.js/
  connection.js/ui.js strings), and the welcome panel's dismiss button
  - compact sign-in line and the keyboard viewport meta
    (`interactive-widget=resizes-content`, T17 M18/M19, layout.templ/
    theme-preload.js), plus the Messages organization surfaces (T18
    M21/M22: thread-row pin/mute/archive buttons with stable
    `thread-<id>` wrapper ids, the archived toggle + archived view,
    the open-thread head toggles behind `#wp-thread-head`, the snippet
    chips/picker in the reply composer, the Settings snippets section,
    and the `data-lightbox` image-attachment trigger + shell.js
    `#wp-lightbox` dialog), and the T19 M24/M25 surfaces (Settings CRM
    row + service dots, the `wp-devtest-btn` pre-call device check in
    phone.templ), and the 2026-10-25 loginpage-adoption train (the
    island passkey form became the `passkey-login` link to the
    library-owned `/login` page — ceremony paths moved to
    `/api/auth/webauthn/login/{begin,finish}`; the stack E2E greps the
    login card's markup). The
    next release tag
    MUST run step 7's browser E2E against the new lock; no exemption.
- **Load precondition**: `release.sh` step 7 WAITS for drain before the
  stack E2E/VM gates — it polls `/proc/loadavg` (1-minute) every 30s
  until it drops below 8, capped at 30 min (`WEBPHONE_RELEASE_MAX_LOAD`
  moves the bar, `WEBPHONE_RELEASE_LOAD_WAIT_SECS` the cap; 2026-11-21,
  the v2.15.0 lesson — a single sample sat in the gate's own residual
  and the re-run paid the whole gates again). The 1-min average is
  itself a 60s mean, so one below-bar reading is already "sustained".
  Default mechanism = the gate, NOT an E2E auto-retry — a retry masks
  real regressions at +10 min per true failure (owner ratification of
  the choice pending, 02:47 §g1). Nothing of YOURS runs during a
  release E2E: the v2.6.0 attempt-2 stall was self-inflicted (own
  background `nix flake check` competing for KVM/CPU).
- **The flake heuristic**: same E2E step stalls TWICE in a row = dig
  into code; DIFFERENT steps inside the post-FS-restart tail = host
  load — wait for sustained quiet and retry once. (Derived from two
  full 7000-line logs; one line each, no more archaeology.) New data
  point 2026-09-23 evening: the E2E×2 runs flaked at DIFFERENT
  post-drill steps (CONTACTS-ROUNDTRIP, INCOMING-SHOWN) at load ~2 —
  low load does NOT clear the different-steps class, the
  post-reconnect recovery window is itself fragile (2 flakes / 6
  runs). So: different steps twice = re-run ONCE more; a THIRD
  failure = dig.
- **Release-attempt logging**: always
  `> /tmp/release-<v>-<n>.log`; NEVER pipe a 30-minute multi-phase
  script through `tail` (it buffers everything until exit — the
  attempt-1/2 monitoring blind spot). Tail the FILE mid-run instead.
- **Mid-release tree asserts**: `release.sh` re-asserts a clean tree
  at tag time — the daemon committing between gates and tag means the
  tag would carry swept content nobody reviewed (f50e825 precedent).
- **Coordination hazard**: v2.6.0 was cut while another session's
  refactor train was mid-flight — the release train folded their
  landed items and rode per-package verification only. Before cutting,
  check for in-flight sessions (dirty files you did not author in ANY
  of the three repos) and either wait or fold explicitly.
- **Chained auto-retries don't fire themselves**: the armed
  wait-for-quiet chained job NEVER ran (log gone, no process). On a
  contended host, plan MANUAL re-execution of the tail steps rather
  than arming background retries.
- **The release window is exclusive (2026-11-21, the v2.15.0 resume)**:
  from step 4 through step 9 the release owns the host's quiet budget —
  the step-7 load gate fired at 22.5 (≥ 8) while the RESUMING session's
  own parallel go-test/flake-check gates ran beside it, and step 7's
  stack commit has raced the daemon to "ahead by 1" mid-gate before
  (07-44 §f 30). The convention: (1) write the TODO marker row BEFORE
  firing (the 13:04 §e-4 discipline — any session sees who owns the
  train); (2) once fired, the firing session runs NOTHING heavy in
  parallel — other work waits or stays grep-level; (3) concurrent
  sessions keep the STACK repo untouched for the release's duration
  (step 7 commits and pushes there); (4) the daemon cannot be paused —
  its commit churn is bounded by the pma push-heat gate's
  `push_defer_seconds` mtime-debounce (landed 2026-11-21, owner canary
  pending), which is the durable half of the 985-commits/8min churn
  class this row used to carry.
- **Resuming a stalled tail (2026-11-21, the v2.15.0 resume)**: once the
  TAG is on origin, steps 1-5 are already proven — re-running them
  costs ~25 min of gates for nothing. From a clean clone AT THE TAG,
  `scripts/release.sh X.Y.Z --resume-tail` skips 1-5 and runs only the
  remainder (lychee, stack, aarch64, gh release); it refuses unless
  HEAD is the tag commit, so the tail verifies the shipped tree. This
  replaces the hand-written manual tail of the v2.15.0 resume (a
  60-line script re-creating the script's own steps 7-9). Without the
  flag, an existing tag still resumes the OLD way (gates re-run, only
  the tag push skipped) — conservative by design.

## webphone-android wire-fixture re-vendor leg (2026-11-10)

The Android call shell (`~/projects/webphone-android`) vendors
`docs/contracts/wire/*.json` into its JVM tests — the drift tripwire
for every seam it mirrors (`sessionIdentity`, push-device registration,
the ring/draft facts on both transports). It does NOT consume the
binary or the module, so it rides NO pin and NO relock ritual; the only
obligation fires when the wire itself moves:

1. A change touching `internal/push` payload construction,
   `sessionIdentity`, `api.PushDeviceRegisterRequest`, or the fixture
   renderers MUST run `nix develop -c go run ./cmd/webphone contracts`
   (the `contracts-fresh` gate reds otherwise) and land the regenerated
   `wire/` files in the SAME commit.
2. Then re-vendor: `scripts/sync-wire-fixtures.sh` in the android repo
   (run there; it copies from this checkout, `WEBPHONE_DIR` overridable)
   and land `testDebugUnitTest` green — a red there means the Kotlin
   mirror broke, which is exactly what the fixtures exist to catch
   BEFORE a device boot.
3. Field-drift precedent (why this leg exists): the shell shipped
   reading `sip_domain`/`sip_password`/`websocket_url` from
   `/api/session` — keys the server never sent (real wire:
   `password`|`sip_credential`; domain/websocket live in `/config.js`)
   — and the SIP REGISTER silently ran on empty credentials until the
   fixtures pinned it (fixed 2026-11-10).

## pbx-artmann relock ritual (2026-09-21/22)

The stack is consumed by pbx-artmann via a rev pin in its flake.nix
URL (not a path input for telephony). After ANY stack change that
should reach prod:

1. Swap the rev (ALWAYS via `git rev-parse`, never typed) in
   pbx-artmann's `flake.nix` telephony URL.
2. `nix flake update telephony` (old `--update-input` is a no-op
   alias there).
3. `nix run .#lock-drift-probe` — checks narHash + sibling rev + the
   webphone-pin cross-check against the sibling's own lock.
4. Build BOTH toplevels: `nix build
   .#nixosConfigurations.pbx.config.system.build.toplevel` AND the
   `pbx-aarch64` equivalent (NOT `.#pbx-toplevel` — wrong attr; NOT
   `--system` — restricted-setting trap).
5. Verify the webphone unit's ExecStart store path MOVED (the old
   build's path stays in the journal or your notes).
6. The daemon beats manual commits — amend its unpushed commit into
   the narrative message.

### The pin-predates-key trap (learned 2026-10-30, the fax train)

A config key ADDED upstream is invisible to every deployed binary whose
pin predates it: koanf silently drops unknown keys, the deployment keeps
serving the old UI, and nothing — no gate, no eval, no diff — complains,
because both sides are individually correct. The stack can DERIVE a
brand-new `settings.fax` block while the pinned webphone keeps ignoring
it byte-for-byte. Two mitigations now exist; use both:

- The webphone unknown-config-key boot WARN names any key the running
  binary does not know — on a too-old pin it fires for every key the
  stack emits, so a healthy journal goes quiet after a real relock.
- `nix eval .#nixosConfigurations.pbx-prod.config.services.webphone.settings.fax`
  proves what the MODULE derives, but NEVER proves the pinned binary
  READS it. Before claiming any new config lane is live, grep the
  deployed `/fax` (or the lane's surface) for the markup only the new
  binary renders — the eval alone is exactly the lie this trap is.

### The worktree-release-interleave pattern (2026-11-09, the P6/2.11 trains)

A release train holds the checkout for 1–2 h (gates + tag + stack legs).
Develop the NEXT phase in a `git worktree` (`git worktree add -b <train>
/tmp/wp-<n> HEAD`) — the auto-commit daemon does not sweep worktrees, so
the isolation is also protection against mid-train sweeps of in-flight
edits. Two cautions from the field: docs-gates needs the main checkout's
`.git` (it fails under /tmp worktrees — run doc batteries in the main
tree), and the worktree + branch must be cleaned up once the merge is
CI-verified (`git worktree remove` + `git branch -d`), or the residue
collects (2026-11-09: three stale worktrees pruned).

### Verdicts ride rc files, never pipe tails (2026-11-09, two sessions' scar)

`nix flake check | tail && echo` swallows the check's exit code — BOTH
release trains of 2026-11-08/09 "passed" stack gates this way while
flake check was red on stale VM tests. Capture each leg's rc explicitly
(`{ cmd > log 2>&1; echo $? > rc; }`) and read the rc files; the tails
lie. The same class killed CI verdicts: every push owes its `gh run
watch`, not a glance at the last lines.

### Train-hygiene rules from the v2.13.0 seven-attempt war (2026-11-10/11)

- **Run the docs battery in `--check` mode as the pre-push verdict.**
  The mutating battery (`scripts/docs-gates.sh` without `--check`) runs
  dprint fmt BEFORE counting, so rule-F damage (spaces stripped around
  inline code spans) is repaired pre-count and the local run goes green
  while CI's `--check` mode counts the RAW bytes and goes red — the
  v2.13.0 attempt-7 annotate regression. The surviving fix for rule-F
  is rewording code spans away from wrap points; restoring the space is
  undone by the next fmt.
- **Assert the HEAD sha inside the same tool call as the push.** The
  daemon sweeps every ~2 min and can commit foreign in-flight work
  between your verification and your push (28 swept files published
  once, 2026-10-27; again observed 2026-11-11). Capture
  `git rev-parse HEAD`, run the gates, then push only after asserting
  the sha is unchanged — or accept that what lands is the swept tip and
  say so in the claim.
- **Archive one gate-clean report in the same push that files a new
  one.** Cadence is a budget (`max_unarchived: 65`): filing without
  archiving spends a slot you may not have, and the slot is only
  refilled by a gates-first archive (`annotate check-rows --strict` +
  `annotate bare-rows` BEFORE the `git mv`).
- **Release logs are ephemeral by contract; the verdict is the
  evidence.** POLICY (2026-11-12, after all seven
  `/tmp/release-2.13.0-*.log` files were purged by tmpfiles while the
  session idled overnight): raw attempt logs stay OUT of git; at each
  attempt's completion, copy the verdict TAIL (the step matrix +
  failure lines, ≤40 lines) into the release's filing status report
  under `docs/status/`, and record the verdict line in the CHANGELOG.
  Never plan to "archive the log later" — `/tmp` will not keep it.
- **A partial fix is not a pushable fix.** When the red tip's repair is
  entangled with another session's unpushed commits (2026-11-11: the
  island-js red needed BOTH the shell.js guard change and a test-file
  fix that landed three commits later in their train), no prefix of the
  branch heals main — pushing a middle commit re-reds CI on a different
  test. Leave the train to its owner; monitor, don't race.
