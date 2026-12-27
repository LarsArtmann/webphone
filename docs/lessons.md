# Lessons — war stories with evidence

Dated hard-won knowledge moved out of AGENTS.md (2026-09-22 size
pass). AGENTS carries the one-line RULE; this file carries the STORY
and the evidence. Newest last is NOT enforced — group by topic.

## CSP and styling

- **Inline `style` attributes are CSP-dead** (2026-09-21, seen live on
  pbx.artmann.tech): the server sets `style-src 'self'` with no
  `unsafe-inline`, and style ATTRIBUTES cannot be nonce'd or
  hash-allowlisted per value (Chrome's "Applying inline style violates
  …" fires silently — the rule just never applies). The avatar hue
  therefore buckets into `wp-av-h<deg>` classes (`avatarHueClass` in
  views/helpers.go + 36 rules in app.css); keep the helper and the CSS
  block in sync. Before adding ANY `style={ … }` to a template: it
  will not work in production.

## cqrs-htmx adoption

- The `setup` bundle, CQRS dispatch layer and usermgmt stay rejected
  (split-brain identity: this product's identity is the PBX extension
  - directory password, proven by the island's SIP REGISTER — a second
    user database would be a split brain) AND on footprint (2026-09-30:
    the shell-only adoption measured +10.40 MB / +68.2% binary delta —
    see the import-graph lesson below). Security presets are NEVER
    adopted wholesale — the library's `RecommendedPermissionsPolicy`
    denies `microphone`, which would kill the WebRTC phone.
    `toastDetail` is a type alias of `cqrshtmx.ToastDetail`
    (root-package type, NOT dispatch-layer), so a wire-shape change
    upstream fails this build. Trap: the dispatch-layer `Notify*`
    options emit `{level,message}`, NOT the island's `{message,kind}`
    shape; their KIND vocabulary is dispatch-layer too — the server's
    `notifyToast` emits island kinds (ok/error/warn/info), which
    main.js's old `TOAST_KINDS` (copied from the dispatch vocabulary
    success/warning) silently recolored every success toast to info —
    the mapping now lives in ui.js `toastKindFor`, pinned by ui.test.mjs.
    Audit trail (deep-dives, plans, idiomorph verdict): `docs/research/`
  - `docs/planning/` 2026-09-18..20.
- **Importing a package links its whole import graph — measure, don't
  assume the linker saves you (2026-09-30 footprint train).** Go links
  the init functions and package-level state of every transitively
  imported package regardless of function reachability: the shell-only
  setup adoption called `NewShell` (never `New`), kept the service path
  unreachable, passed every behavioral gate (httpspec chain parity, full
  suite, smoke 41+4) — and still shipped +72 modules (usermgmt,
  adminui, dashboardui, loginpage, casbin, appkit, datastar) into the
  binary: 15.25 → 25.65 MB. Embedded panel assets and package-level
  registries are exactly the weight pruning cannot touch. The fix was
  going one level down: the lifecycle value lived in
  `httputil.NewServer` (already linked) at +8 KB. Corollary: a
  composition root that "just wires" heavy submodules is a dependency
  on all of them at link time; the measured go/no-go gate in AGENTS is
  the only honest arbiter.

## CSRF

- `httputil.CSRFTokenHXHeaders`/`CSRFTokenHTMLMeta` HTML-escape — in
  templ build the value with `templ.JSONString` and let templ escape
  once; the raw-HTML helpers would double-escape and silently strip
  CSRF from every HTMX request (`TestShellRendersValidJSONCSRFHxHeaders`).
- Login/logout rotate the CSRF token (fixation defense); the island
  adopts the fresh one WITHOUT a reload via `GET /api/csrf`
  (`session.js adoptFreshCsrfToken`); every consumer reads live (meta
  tag, htmx per-request `hx-headers`). Adoption failure falls back to
  a reload. Tests that POST after logging in must use the client
  `login` helper (it adopts) — raw login POSTs leave a dead token.
- CSRF behind a TLS-terminating proxy needs `csrf.trusted_*` (found
  2026-09-19 via the stack E2E 403s): the browser sends
  `Origin: https://host` + `Sec-Fetch-Site: same-origin`, the listener
  sees plain HTTP, and httputil's attestation check reads the mismatch
  (scheme-only: `r.Host` matches) as a FORGED attestation → 403 on
  every POST. v2.0.0 shipped this; tab logins silently never worked in
  fronted deployments (island calls kept working, so the E2E stayed
  green). Fix: `csrf.trusted_proxies` (loopback nginx) +
  `csrf.trusted_origins` (the https vhost) — `requestScheme` honors
  X-Forwarded-Proto only from trusted proxies. Module and stack set
  both; `TestCSRFTrustsTheFrontingProxy` pins the request shape.

## Nix

- Single-shot status asserts lose to a restart loop (2026-10-29): the
  KVM-gated `webphone-error-drill` VM check asserted
  `systemctl show webphone-drill -p ExecMainStatus` equals 1 AFTER five
  `journalctl` greps, against a unit running `Restart=always
  -p RestartSec=1`. systemd resets ExecMainStatus on every new cycle, so
  the window is ~1 s and five subprocess spawns were enough to miss it:
  the check failed twice in a row on a tree whose boot path was
  untouched (no product defect, a TEST race). Fixed by moving the
  taxonomy assert FIRST and wrapping it in `wait_until_succeeds`, which
  is the general rule: with an auto-restarting unit, every observation of
  a per-cycle property must be a RETRY over multiple cycles, never one
  read. Corollary for readers: a red `nix flake check` is not
  automatically your regression — read the failing assertion's
  mechanics before hunting your diff (the same run's five sibling checks
  and all 31 Go packages were green).
- Cross-build trust trap (2026-09-20): `nix build --system
  aarch64-linux` prints "ignoring the client-specified setting
  'system' … not a trusted user" — and on truly restricted paths it
  silently builds the DEFAULT system with EXIT=0 (a false-green
  aarch64 gate). Verify cross-builds by the ELF machine bytes
  (`od -An -tx1 -j18 -N2 <binary>`: `b7 00` = EM_AARCH64, `3e 00` =
  EM_X86_64), never by exit code alone. On this host the flake eval
  still honored aarch64 despite the warning — the trap is the silent
  variant elsewhere. `nix flake check --all-systems` is NOT the fix:
  it is evaluation-only for other systems (verified 2026-09-19 — zero
  derivations built, "running 0 flake checks"). Checks DO cross-build
  if you name them (`nix build .#checks.aarch64-linux.island-lint`
  ran green cross-arch).
- `buildflow -s nix-hash-fix --fix` computes the right vendorHash but
  never writes it here (buildflow itself warns). Documented deviation:
  placeholder hash → `nix build` → read `got:` → apply. Only when
  go.mod/go.sum actually changed.
- vulnix: `vulnix --closure <out-path>` is the ONLY scoped mode —
  plain vulnix expands its input into the BUILD closure (bootstrap
  toolchains: dozens of findings that never deploy); `nix run
  .#vulnix` wraps the correct call. vulnix range-matches
  distro-patched versions: grep the flagged CVE ids against the LOCKED
  rev's glibc patches (`nix eval github:NixOS/nixpkgs/<rev>#glibc.patches`)
  before believing a finding (all 8 glibc findings of 2026-09-19/20
  were patch-covered). The exit-nonzero-on-findings shape is expected
  noise; the runtime closure itself carried zero real advisories at
  last scan.
- Host nix can die while the STORE stays healthy (2026-09-24/25
  outage: `/run/binfmt` — the directory carrying the emulation
  interpreter symlink that nix stats for emulation detection —
  vanished ~19:10 and every `nix develop`/`nix build` on
  the host failed for 9+ hours with `getting attributes of path
  "/run/binfmt"`; the kernel's binfmt_misc registration was intact,
  only the symlink died. Unprivileged escapes are closed:
  `--option extra-platforms` and `--option sandbox` are restricted for
  untrusted users, `/run` is root-owned. The generation CANNOT
  recreate the symlink — its tmpfiles.d carries no binfmt rules and
  `systemd-binfmt.service` finished OK at the 22:35 reboot without
  creating it, so a service restart heals nothing; the fix plants the
  interpreter symlink by hand: `sudo mkdir -p /run/binfmt && sudo
  ln -s <the -qemu-aarch64-binfmt-P store binary from nix.conf's
  extra-sandbox-paths> /run/binfmt/aarch64-linux`. Durable fix is a
  host-config change (boot.binfmt.emulatedSystems, or drop the
  hand-rolled extra-sandbox-paths); release.sh preflights the
  missing symlink). Fallback that kept verification moving for hours:
  run gates with STORE toolchains directly —
  `/nix/store/*-go-1.27*/bin/go`
  with `GOTOOLCHAIN=local` exported (without it, store go tries to
  fetch its own toolchain and hits the same floor failure), the store
  nodejs for island tests, and a version-stamped smoke binary via
  `go build -ldflags "-X
  github.com/larsartmann/webphone/internal/server.buildVersion=vX.Y.Z"`
  — the ldflags variable is `internal/server.buildVersion` (see
  flake.nix's buildGoModule args); `main.displayVersion` is NOT it.
- Artifact checks need explicit out-links (2026-09-26 near-miss): a
  `nix build --no-link` leaves the PREVIOUS `result` symlink in place —
  a follow-up byte check then reads a STALE artifact (the first
  "aarch64 verification" read an x86_64 binary, e_machine=62; only the
  ELF byte rule caught it). Always pair `nix build … -o <path>` with
  the byte check; never trust a `result` symlink after `--no-link`.
- The auto-commit daemon's PUSH loop stalls silently (2026-09-24/25/26:
  ~45 min to 11 h, both repos, self-healed) — nothing distinguishes a
  slow push from a broken one without checking. End-state contract:
  `git ls-remote` vs HEAD at every phase boundary; the release ritual
  now depends on pushes, so treat an unpushed HEAD as unshipped work.
- `/go.mod` h1 sums are NOT the plain sha256 of the file (2026-10-06,
  the vendorHash-repin session). A vendorHash mismatch investigation
  hashed the identical `/go.mod` bytes three ways — python `sha256`,
  the go oracle `go mod download -json` (reproduces the sumdb entry
  EXACTLY), and the flake's `got:` — and the python value matched
  neither. Interim reading was "3-way hash mismatch, possible
  tampering" and the tempting "fix" was disabling GOSUMDB; that was an
  instrumentation error and the GOSUMDB-off escape was correctly NOT
  taken. The h1 form is go's own content hash (dirhash, SHA256 over a
  normalized file listing), not a single-file digest. Oracle trick for
  future disputes: `go mod download -json` on the same bytes reproduces
  sumdb exactly — if the oracle agrees, your hasher is wrong, not the
  artifact. Companion rule already in AGENTS: vendorHash re-pin via
  `nix build .#webphone.goModules --rebuild` → read `got:` → apply.
- **Reading `cfg.settings` from inside a `settings` definition recurses**
  (2026-10-25, the typed-`oauth2` train). The module wanted to derive
  the WebAuthn `rp_id`/`rp_origins` whenever the shared `auth.users` map
  is non-empty, so `deriveWebAuthnRP` read `cfg.settings.auth.users` —
  and because that branch also DEFINES part of `settings`, the eval died
  with "infinite recursion encountered" while evaluating
  `services.webphone.settings`. Assertions may read merged settings (a
  different option, evaluated lazily by the caller); definitions must
  not. The derivation is now keyed on the typed `oauth2.enable` only,
  and a comment at the site says why. Companion trap: `pkgs.formats.json`
  / `types.json` merges nested attrsets per key with PRIORITY resolution
  (`attrsOf` merges each name via `mergeDefinitions`), so plain+plain is
  a conflict error while `mkDefault` loses to a raw value — which is why
  the typed OIDC keys are plain (declare once, conflict if doubled) and
  the derived rp values are `mkDefault` (operator pin wins).

## Tooling traps

- Proxy-outage wedge, 2026-10-06 (full timeline: the 22:08 status
  report, row 3). A transient proxy.golang.org outage (~15:58–≈20:40)
  left ~20 go processes on dead sockets holding the module-cache
  `vcs/@v` flock FOREVER — go has no per-download timeout. Cascade:
  two concurrent sessions' `go mod download all` + four orphaned gopls
  tidies wedged first; ~58 queued/stalled processes piled behind the
  flock; every `go` command on the host hung in
  `locks_lock_inode_wait`. Timeline: 15:58 outage begins and the first
  `go get -u` wedges in background unnoticed for 3 h 44 m (its output
  was piped to `tail`, so there was output to read but no liveness
  signal); ~19:40 wedging noticed; process forensics (wchan scan +
  /proc fd audit) identify the flock holders; 6 original hangs killed
  plus 58 queued; ~20:40 downloads flow again (234 zips / 5 min);
  22:06 recovery declared. Kill-trap side-story: the Crush tool
  shell's `kill` is an unsupported builtin that SILENTLY NO-OPS — the
  wedge outlived the "cleanup"; the working kill is
  `python3 -c 'import os,signal; os.kill(PID, signal.SIGKILL)'`.
  Lessons: (1) long network go jobs need liveness probes (CPU/wchan),
  not faith; (2) BuildFlow's "dead cache mount or hung toolchain"
  diagnosis pointed at the wrong layer — the mount was fine, the
  sockets were dead — so trust process forensics over tool
  self-diagnosis; (3) the fix class is fleet-level: a GOPROXY fallback
  chain plus a retry-or-kill wrapper (routed to the 23:47 plan T13).

- A `?case=` query-string re-import gives a FRESH module only for ESM.
  Node's module-detection parses `island/app/*.js` (they contain
  `import`/`export`) as ESM, where the query is part of the cache key —
  but `shell.js` (a classic script, no ESM syntax) is COMMONJS, and the
  CJS cache keys on the resolved path WITHOUT the query: every
  `import("../shell.js?case=…")` returned the cached module and
  re-evaluated NOTHING (2026-10-02, the E3 restore tests — the guard
  specs passed VACUOUSLY; a fresh-eval probe registered 0 listeners).
  Symptom signature: the fresh import observably runs no code and never
  throws. Fix: export the callable (`module.exports.restoreLastTab`)
  behind a `typeof module` guard (browser no-op) and drive it directly.
  Before trusting any `?case=` pattern, prove re-evaluation with a
  listener/eval counter.
- An ALWAYS-PENDING stub promise hangs `node:test` silently (60s cancel,
  looks like a harness flake). Root cause 2026-10-01: a stubbed
  collaborator (`HoldInviter.invite()`) returned an ungated promise that
  production code AWAITS (`placeCall` awaits `inviter.invite()` on the
  initial call) — the test never progresses and node:test cancels the
  file. Read the production await graph BEFORE stubbing a collaborator;
  every stubbed promise must settle in every path production can take.
  Companion trap: asserting a toast is `lastToast()` is an ORDERING
  claim — a failed hold re-renders the settled card and re-announces
  "connected" after the failure toast. Scan all toasts, don't take the
  last.
- Dynamic awk/grep patterns must ESCAPE `[`/`]`: release.sh's notes
  extractor matched `^## [2.4.0]` as a dynamic awk regex, where
  `[2.4.0]` is a bracket expression (one char of {2,.,4,0}) — it never
  matched the literal heading and shipped v2.3.0/v2.4.0 with EMPTY
  GitHub release bodies. The fold-check grep passed because ITS
  pattern had shell-escaped `\[`. Found by the 2026-09-20 release
  audit; both objects backfilled from CHANGELOG. The 2026-09-25
  variant: host gawk 5.4.1 WARNs on unknown escapes and DROPS the
  backslash, so the "escaped" pattern collapsed back into the bracket
  class and extracted 0 lines (caught only by idling re-test; a
  comment claiming the 2026-09-20 fix had kept it trusted for hours).
  Final fix: no regex at all — literal `index(line, heading) == 1`
  prefix match, identical in every awk — plus a guard refusing empty
  notes. Two lessons: escape classes in dynamic patterns, and a
  comment claiming a fix is not evidence the fix works.
- Verify dependency internals at the CONSUMED tag (module cache or
  `git show v4.9.0:<path>`), never master: the 2026-09-18 audit
  over-credited v4.9.0's `ServeSSE` with a `retry:` hint that only
  exists on master — tag-checking before the port caught it. (True at
  the time; v4.11.0 DOES ship the hint — MD1's bump trigger fired and
  was executed 2026-09-20.)
- htmx/cqrs-htmx BUMP CHECKLIST (plan T25, 2026-09-20): re-verify at
  the new version (1) the `responseHandling` contract — entry keys
  `code`, `swap`, `error`, `target`, `select` in the SERVED
  htmx.min.js plus the htmx-config markers pinned in
  `TestServedPageHoldsTheDomContract`; (2) the `/events` `retry:` hint
  (`TestSSEStreamCarriesConnectedThenEvents`); (3) `HX-Trigger` still
  fires BEFORE the swap decision (the skip-guard in shell.js §3c
  depends on it); (4) the sse extension still fires cancelable
  `htmx:sseBeforeMessage`.
- json/v2 went STABLE in Go 1.27 (2026-09-22 sweep): no
  `GOEXPERIMENT` anywhere — flake devShell, scripts, buildflow env
  and docs all dropped it after the full suite proved green without
  it (13/13 packages). The old trap (commands failing outside the
  shell for a missing flag) is gone; the remaining toolchain trap is
  the host's below-floor go — use `nix develop -c`.
- A gate script that can lie is worse than no gate script
  (2026-10-01, post-v2.8.0 self-review §d1): the battery ran
  `nix flake check 2>&1 | tail -4; echo rc=$?` — that rc is TAIL's,
  not nix's, so a FAILED drill printed "rc=0" and was reported
  green; only buildflow's independent nix step caught the real
  failure. Rule: every scripted gate uses `PIPESTATUS[0]` or the
  repo's documented `set -euo pipefail` pattern — never a bare `$?`
  after a pipe. Grep scripts/ for `| tail` + `$?` pairs before
  trusting any battery output.
- /tmp is not a holding area for verified-uncommitted work
  (2026-10-01): the setup-salvage worktree at /tmp/wp-shell died to
  a tmp cleanup; only luck (the owning session had already landed
  the work) avoided real loss. Park verified-uncommitted work in a
  BRANCH — cheap, greppable, survives reboot.
- Quiet-host windows for timing-sensitive gates (2026-10-01): nix/go
  evaluations running during the stack browser E2E caused a 180s
  timeout + full retry (~8 min) — the runbook documented this EXACT
  self-inflicted pattern from v2.6.0 and it repeated anyway. Two
  flakes across two releases is a pattern. Convention: touch
  /tmp/webphone-e2e-window before E2E/VM gates, have every session's
  nix/go launchers check it, remove after.
- Cookie jars refuse to STORE Secure cookies received over plain
  HTTP (RFC 6265bis strict-secure behavior, 2026-10-06): a test that
  logs in against an httptest HTTP server and then reads the jar for
  the cookie's Secure flag sees false even when the wire bytes carry
  `Secure`. The jar is the wrong oracle for cookie ATTRIBUTES — assert
  on the raw response's Set-Cookie headers (`resp.Cookies()`), keep
  the jar for round-trip behavior only.
- oxfmt-green is NOT treefmt-green for Go files (2026-10-06, the
  `e62fe34` red): a helper-extraction edit landed with one over-indented
  line; `buildflow -s oxfmt` passed it ("All matched files use the
  correct format") and `go test` compiled it, but the flake check's
  treefmt-check formats Go with gofmt-style alignment and failed CI
  while the fix sat locally. `nix fmt` after ANY Go edit — the AGENTS
  formatting bullet's "island/shell/css" scope read too narrow; the
  edit-tool's whitespace-normalized match on indented code is the
  recurring source (compare the diff hunk BEFORE committing).
- A daemon auto-commit TRUNCATED `.buildflow.yml`'s documented
  `skip_steps` section (2026-10-07, committed 00:46): 69 lines of
  rationale + keys silently gone, AGENTS.md still documented the
  policy — pure drift, and the truncation sat undetected ~16 h until a
  gate run went red and the restore happened incidentally (status
  18-15 §a-11). Two rules out of this: (1) run buildflow at TRAIN
  START, not just at the end — a baseline-green run makes any later
  red immediately attributable to YOUR edits, and policy-file drift
  surfaces in minutes instead of days; (2) the auto-commit daemon can
  mangle POLICY files, not just code — after daemon activity near
  `.buildflow.yml`/flake/AGENTS, re-read the file, never trust the
  last thing you wrote.
- The edit tool's INSERT-BEFORE clobbers the header line it matches
  (2026-10-08, SUPERB train — hit THREE times: transcripts_test.go,
  calls-transcribe.test.mjs, asr_test.go's `var gotModel`): when the
  plan is "insert new code before existing code", old_string must start
  with the existing anchor and new_string must REPEAT that anchor
  verbatim after the inserted block. Writing only the new block in
  new_string deletes the anchor outright. Every hit was caught by an
  immediate re-View — which is the rule: after ANY structural insert,
  re-View the seam before moving on. Same-day confirmation: a failed
  multiedit reports "N of M applied" — LISTEN to it; the surviving
  half-edits (a new `def` signature with an old body, tuple returns
  vs 2-tuple callers) are exactly the compile-red class the concurrent
  session rule warns about.
- Daemon policy-file mangling, second species (2026-10-12): a daemon
  commit DELETED `.buildflow.yml` outright (restored same session from
  git). The deletion sat unnoticed until a routine check — "config
  file exists" is never re-verified once a train is running.
  Corollary discovered the same day: `git config core.hooksPath` was
  set to `.githooks/` since repo birth, but the directory DID NOT
  EXIST — every hook the repo thought it had was a silent no-op for
  the repo's whole life. Audit BOTH ends of an indirection once: the
  config key AND the target it names. The dep-guard `commit-msg` hook
  now lives there, guarding exactly the daemon-defect class that
  deletes policy files.
- Stale templ codegen masks the real bug (2026-10-12, TODO-execution
  session): after editing `settings.templ`, the first test run failed
  pointing at the WRONG seam — the checked-in `settings_templ.go` was
  stale, so render pins judged the OLD markup while the diff was read
  against the NEW. Rule: after ANY `.templ` edit, `templ generate
  ./internal/web/views/` is part of the EDIT, not part of the test
  loop — run it before the first test; if pins and source disagree,
  suspect codegen staleness before suspecting the pin.
- Island `placeCall` tests MUST tear the session down (2026-10-12): a
  test that leaves the SIP session non-Terminated keeps a
  timer/listener alive, and plain `node --test <file>` HANGS forever
  after "all tests passed" (the runner waits on the open handle;
  `--test-force-exit` masks it in the suite command). Convention:
  every placeCall test fires the Terminated teardown explicitly — set
  state, fire the listener, flush, then ASSERT the session left the
  map — the assertion doubles as the hang-proof.
- erraudit's `generic_return` rule is CONSTRUCTION-shaped, not
  signature-shaped (2026-10-27, zero-typed-error train; probes
  preserved at `internal/arch/testdata/erraudit-rule-probes/`): the
  detector flags a function only when it returns bare `error` AND
  constructs a stdlib error (`errors.New`/`fmt.Errorf`/`errors.Join`)
  anywhere in its body — nested closures and composite literals count.
  Pure propagation, `New`-prefixed names and specific-error returns are
  exempt; same-package callees are analyzed (a typed local constructor
  keeps its CALLER clean), but an OPAQUE cross-package constructor
  named exactly `Wrapf` still flags the caller — that name heuristic
  alone flagged `VerifyEnrollToken`, which constructed nothing. Method:
  reverse-engineering a linter from its findings is guesswork; the
  7-file probe module settled each clause in minutes and now pins the
  behavior against future tool builds. Two adjacent traps: (1) the arch
  error-registry test greps `errorfamily.*` CONSTRUCTOR SHAPES — a code
  hidden inside a local wrapper reds `TestErrorCodeRegistryIsFresh`, so
  `errorfamily.Newf` must stay at call sites; (2) `--max`/
  `--no-suppress` bypasses every `//nolint`, so suppressions are not a
  conversion path — but the flip side is nolint DECAY: once a helper
  returns a specific type, its "family-neutral propagation" nolint
  suppresses nothing. `erraudit nolint-audit` caught 41 of 109
  directives stale within hours of the train; run it after any
  error-path refactor.
- **A closed httptest server's port can rebind under its own helper**
  (2026-11-10, `TestSummaryDraftOutageIs502`): the test closed its
  fake ASR server, and the helper under test then started the REAL
  provider on `httptest.NewUnstartedServer` — which grabbed the SAME
  freed port, so the expected connection-refused became a live
  handler and the assertion raced the listener's death. The fix
  pattern generalizes: an always-refused address (`http://127.0.0.1:1`
  — port 1 is reserved by definition) makes the outage deterministic;
  never rely on a port you released, even one you owned a line ago.

## Telephony

- sip.js is pinned at 0.21.2 (vendored tarball + IIFE bundle). The 0.x
  series hangs in `userAgent.reconnect()` after transport loss; the
  bounded watchdog in the island's `connection.js` (5s per attempt,
  full rebuild on timeout) is load-bearing. Do not "simplify" it away.
  The watchdog ALSO rebuilds on registration loss (2026-09-22, the
  1001-anomaly fix): a Registerer that had reached `Registered` and
  later goes `Unregistered`/`Terminated` outside logout/rebuild is
  dead weight (retrying `register()` on it never recovers), so
  `registrationLost` tears the agent down and builds a fresh
  Registerer; a never-registered rejection keeps the `regRejected`
  pill (bogus-login UX + the E2E `registration rejected` contract).
  Pinned by `island-tests/connection.test.mjs`. The stack E2E carries
  the sofia tripwire for recurrences (`REGS-AT-RECONNECT`/
  `REGS-AT-DIAL` dumps in its browser.nix).
- **sip.js fires NO stateChange when a Registerer re-registers without
  leaving `Registered`** (a transport loss does not demote it): any UI
  that keys on registration state must be refreshed by the recovery
  path itself, never only by the listener. The 2026-09-22 E2E chain:
  reconnect succeeded, the pill stayed on the stale backoff text, the
  suite read "stuck", reload-fell-back, and the resumed pages never
  clicked login (breaking the notification-permission marker). The
  reconnect success path in `connection.js` sets the pill explicitly.
  The stack E2E suite runs ~293-322s under the 2026-09-22 scenario
  set (restart + transfer + FS-outage drills); budget re-baselined to
  445s on 2026-09-22 (two forced-rebuild runs 384s/373s).
- SDK decision: KEEP sip.js 0.21.2; **JsSIP 3.13.8 is the named
  fallback** (the only maintained alternative). Swap ONLY on Chromium
  WebRTC breakage, a sip.js security advisory, or a needed capability
  — never speculatively; a swap is a full island call-path rewrite
  plus a stack browser-E2E re-run. All Go-side telephony REJECTED
  (sipgo / pion / ESL): the browser terminates media anyway,
  server-side signaling only adds state to the hottest path.

## Server details

- `pbx.Client` owns the timeout-bounded HTTP client; the `/phone-api`
  proxy must ride `PhoneAPI.HTTPClient()`, never `http.DefaultClient`.
  Join path and query separately — `url.JoinPath` percent-encodes `?`
  (a test caught upstream receiving `history%3Flimit=30`).
- htmx loads deferred from `headExtras`, after the `htmx-config` meta
  that disables its inline indicator-style injection (`app.css` ships
  the same rules so hx-indicator keeps working). The meta must precede
  the script or htmx never reads it; Shell leaves `HTMXSrc` unset so
  `layout.Base` does not also emit a synchronous htmx tag.
- The app.css `[data-theme]` `color-scheme` rules used to carry
  `!important` because the CSP-hash-pinned framework theme script wrote
  an inline `colorScheme` that could undo a forced theme. RESOLVED
  2026-09-22: templ-components v1.19.2 shipped the `NoThemeScript`
  knob; webphone consumes it, serves its own same-origin
  `/assets/theme-preload.js` (which sets `data-theme` pre-paint — the
  library script never did), and dropped the hash plus the
  `!important` declarations. Lesson: when a dependency forces a CSP exception, the
  fix belongs upstream — and the exception class (hash pinning
  dependency bytes) was the real recurring cost, not the one-time pin.

## E2E

- Stack browser E2E flake mode: a SLOW run can die at the transfer
  step — FreeSWITCH hangs the call with RECOVERY_ON_TIMER_EXPIRE ~90s
  after DTLS-ready (ICE/media inactivity ceiling), the island removes
  the dead call card, the E2E's fresh `.transfer-btn` click goes
  StaleElementReference. Verdict rule: registration + DTMF + ICE
  stats green before a ~90s death = flake, not an island regression —
  re-run once before digging.
- The FOUC E2E harness arc (2026-09-23, four stack commits to the
  first green): TWO measurement-model traps, both knowable upfront.
  (1) Soft reloads (`driver.navigate().refresh()`) are served from
  cache and DODGE the URL-level request blocks the scenario relied on
  to force a fresh theme-preload — only
  `Page.reload {ignoreCache: true}` actually re-fetches. (2)
  chromedriver executes NOTHING mid-navigation: any polling loop on
  the driver side is blind exactly during the window the test
  measures; the recorder must be injected to run IN the page
  (`addScriptToEvaluateOnNewDocument` writing tick counters into the
  DOM, counted after load). Two theory-driven fixes (cache-disable,
  ignoreCache) each cost a ~6-min VM run before the instrumentation
  commit moved the diagnosis. Lesson: INSTRUMENT FIRST — a state
  timeline + document truth + server truth dump in the FIRST
  follow-up turns an unfixable-looking flake into a 20-minute fix
  (the PAIR1-DIAG pattern stays in the stack's browser-e2e.py as the
  permanent failure-path diagnostic).

## Provenance moved out of AGENTS.md (2026-10-01 compaction)

AGENTS.md was compacted to a rules-only doc (705 → ~370 lines) because
BuildFlow's `docs/agents-md-size` preflight caps it at 377. The rules
stay there; the dates, hashes, and train narratives moved here.

### Release / train chronology (v2.6.0 and after)

v2.6.0 (signed tag `807ca0c`) released + tail CLOSED 2026-09-23
evening: stack browser E2E ×2 green at `271f5ef` (195s/184s — the FOUC
scenario added ~15s, no budget bump), gh release object published,
smoke 41+4 with `/version` exactly v2.6.0 (use `--bin $(nix build
.#webphone)` locally — a bare `go build` reports Go's pseudo-version),
`nix flake check` green incl. the KVM backup VM, and pbx-artmann relock
`#4` + re-pin at `20b2a18` (webphone ExecStart moved 2.5.0→2.6.0;
lock-drift-probe + both toplevels green). The stack rode train
`7197f1c` at that close, was forward-locked to `94ae28d` on 2026-09-24
(upstream vendorHash repair; stack `dea945c` rides it + the flipped
lowercase contacts assert awaiting the v2.7.0 relock). Post-close
reminders: dep bumps swept by the daemon need the vendorHash roundtrip
in the same breath (`0a7a732` repaired a ~2h broken `nix build`), and
the FOUC E2E harness lessons live in the stack repo's browser-e2e.py.

### Setup-bundle footprint GO/NO-GO measurement

The cqrs-htmx `setup` bundle stays REJECTED: (1) split-brain identity —
identity is the PBX extension + directory password proven by the
island's SIP REGISTER, a second user database would be a split brain;
(2) the 2026-09-30 footprint measurement killed the scope-limited
runtime-shell adoption (plan
`docs/planning/2026-09-30_10-37_SUPERB-setup-shell-adoption.html`):
upstream seams shipped first (setup/v4.13.1: `DisableAuth`,
`DisableService`, `NewShell` — ADR-0054 in cqrs-htmx), webphone
composed the full shell behind its httpspec-pinned chain and every test
went green, but importing the setup package links its whole import
graph (+72 modules: usermgmt, adminui, dashboardui, loginpage, casbin,
appkit, datastar) even with `NewShell` — binary 15.25 → 25.65 MB,
+10.40 MB = +68.2% against the recorded gate (≤ +8 MB AND ≤ +20%):
NO-GO. The shell VALUE landed anyway via `httputil.NewServer` (already
a dependency): SSE-safe timeouts (ReadHeader 5s, Idle 60s, no
Read/Write deadlines), 30s graceful-shutdown budget for the SSE drain
— at +8 KB. A zero-usermgmt `shell` submodule upstream would dodge the
import graph; only worth it if the shell grows more value than the
lifecycle.

### flake.nix layout train (2026-09-29 nix-review)

flake.nix is a slim ENTRY (inputs, systems, imports, nixosModules);
the meat lives in `nix/packages.nix`, `nix/checks.nix`,
`nix/module-check.nix` (+ `module-check-base.nix` eval helpers and the
`module-check-csrf.nix` / `module-check-backup.nix` case groups),
`nix/vm-tests.nix`, `nix/apps.nix`, `nix/devshell.nix`,
`nix/treefmt.nix`. The `webphoneVersion` let-binding MUST stay in
flake.nix — `scripts/release.sh` greps/seds it there (`grep
"webphoneVersion = " flake.nix`); it reaches `nix/packages.nix` via a
`{ _module.args.webphoneVersion = ...; }` module. Gotcha: `self` is a
TOP-level-only flake-parts module arg — declare it on the module
function, never inside the `perSystem` pattern. Module hardening:
`backup.destDir` gets the same `/var/lib/` assertion as `dataDir`
(pinned by the `backup-destdir-assertion` linkFarm entry), both units
set `UMask=0077` + `StateDirectoryMode=0750`, and the backup oneshot
orders `after = [ "webphone.service" ]` so a Persistent catch-up at
boot cannot race db creation. The `| tee $out` check pattern is safe:
the locked stdenv setup sets `set -euo pipefail`.

### Second nix-review polish train (2026-10-01)

The module check split into base + csrf + backup case files (each
`checks.webphone-module` linkFarm entry preserved byte-for-byte —
15/15); the stand-in module gained `freeformType = attrsOf anything`
so a new top-level config key the webphone module writes can no longer
break the check; `services.webphone.package` moved to `mkPackageOption`
(still REQUIRED: `default = null`); `devShells.ci` joined the devShell
module — a minimal `mkShellNoCC` (go_1_27 + templ + golangci-lint,
`GOTOOLCHAIN=local`) that `.github/workflows/ci.yml`'s `go-tests` job
enters instead of the heavy interactive shell. The NixOS module was
split under the ~300-line guideline, output PROVEN byte-identical:
`package/nixos-module.nix` holds the config only (213 lines) and
imports `package/options.nix`, `package/caddy-vhost.nix`, and
`package/backup-script.nix`. The `webphoneVersion` hardcode stays an
accepted exception (Nix cannot read git tags without impurity);
`release.sh` owns the tag↔version lockstep.

### erraudit family-adoption train (2026-09-30)

Tier 1 enforced (`--type-aware --disable-extensions`, must exit 0;
package-level sentinels must be the `error` INTERFACE — concrete
`*Error` sentinels trip `sentinel_concrete_type`); tier 2 enforced
green (`--enforce-go-error-family` — 132 stdlib_constructor findings on
2026-09-30 → 0 after converting every seam to go-error-family
constructors with stable dot-notation codes; `--enforce-coded-errors`
also 0). Rules: constructors classify at ORIGIN (P1); propagation over
polymorphic inner errors wraps family-NEUTRALLY — `fmt.Errorf("…: %w")`

- reasoned nolint, a fixed-family Wrap would clobber the inner
  classification (P2; homes: `cmd/webphone.propagatef`, the `"gateway: %w"`
  service wraps, LogErrorContext log-context wraps, gateway form-builder
  inner wraps); sentinels stay `errors.New` vars (P3) and classify via
  `init()` registration in the owning package (store.ErrNotFound/
  ErrListFull, pbx.ErrDisabled/ErrUnauthorized, crm.ErrDisabled/
  ErrUnauthorized/ErrNotFound); functions keep the bare `error` return —
  typed structs only where callers branch (ErrInvalidSend pattern, P6);
  defer-close ignores are standard practice (P7). Tier 3 owner-only full
  audit (never gates; `--no-suppress --enforce-samber-oops
--enforce-generic-return` shows the residue: generic_return decisions,
  40 defer-close ignores, 2 counted-skip swallows, the nolint'd neutral
  wraps). Re-measure tiers 1+2 monthly (next: 2026-10-22). `erraudit
tree` draws hierarchy edges ONLY from package-level declarations and
  dedupes same-named sentinels — the 7 package-level sentinels across
  crm/pbx/store show as 4 rows at max depth 0 BY DESIGN.

### Health-dashboard seam (go-health-dashboard v0.10.1, 2026-10-01)

Config-gated `dashboard.{enable,title}`, DEFAULT OFF — an operator
surface the deployment deliberately exposes (fence it like the probe
triple; the module's Caddy vhost proxies `/health/*` unbuffered like
`/events`). Mounted at `/health` (subtree patterns `/health` AND
`/health/` — Go mux exact-vs-subtree, one without the other 404s half
the surface); probe aliases at `/health/{livez,readyz,startupz}` (SAME
probe instance as the root triple). The dashboard registers in the
container under the name `dashboard` (its pusher-staleness check shows
as non-critical warn). CSP: subtree override via `httputil.Nonce` +
`dashboardCSP` (RecommendedCSP minus `'unsafe-eval'` — since dashboard
v0.13.3 the page's data-nonce root lets the SDK compile without the
Function path, browser-verified upstream, so /health needs no eval);
every other surface keeps the
strict app policy. Its stylesheet is its OWN scoped build
`/assets/health.css` (prettier-formatted, treefmt owns it; regenerated
from the go-health-dashboard + templ-components layout/display/
feedback/utils/datastar sources with `nix run nixpkgs#tailwindcss_4` —
NEVER nixpkgs#tailwindcss v3; the app's `tw.css` stays the
adopted-components set, the two builds never merge). Probe refresh: 1s
background loop ONLY while the dashboard is enabled (the pusher reads
CachedResponse; live mode would freeze at boot); dashboard off =
interval 0. The smoke boots WITH the dashboard on (standing coverage).

### Composition-root train (samber/do v2, 2026-10-01)

ONE container in `internal/app` owns object lifetime; `cmd/webphone`
owns process concerns (config, logging, signals, the HTTP listener).
The injector lives ONLY in `internal/app` (services hold resolved deps,
never the container — service packages stay framework-free; the do
lifecycle-interface conformance is asserted adapter-side in app.go);
the critical pair registers NAMED (`sqlite`, `blob-dir`) because the
names are the probe's critical-service contract; both + the handler are
EAGERLY invoked in `New` (a never-invoked lazy service health-checks as
silently passing — go-health gotcha); the probe is built ONCE and
threaded to both server.Deps and the dashboard (never registered in the
injector it reads — `*health.Probe` conforms to the health-check
interface, self-registration recurses); shutdown order = HTTP drain →
`Probe.Shutdown` → `do.Shutdown` cascade (dashboard pusher,
`Database.Shutdown` — idempotent). `Deps.Probe`/`Deps.Dashboard`
nil-fallback keeps every existing test composition working.
`samber-linter` HW-4 warns the named pair is lazy-registered; suppressed
with a reason at the ProvideNamed sites because the pair IS eagerly
resolved via `MustInvokeNamed` in `New` (the linter cannot see
transitive resolution).

### Dedup trains (2026-09-22 / 09-23 / 09-24)

One-home helpers: `listRows[T]` (store/db.go) owns the query→close→
scan→`rows.Err()` lifecycle; `pbx.do()` is the single disabled-policy
chokepoint (`VerifyCredentials` delegates to `VoicemailSummary`);
`session.makeSession` owns the session birth invariant; server
`requireMultipartTo` is the send-form prologue. The late-night pass
added `domain.must`, `domain.OrClock`, `store.updatedOrNotFound`,
`views.formatFor`, `server.crmNumbers`, `server.applyStatusWebhook`,
`server.recordCallIdem`, `server.contactSaveFailed`,
`server.apiContactSaved`, `views.panelHead`, `views.errorBanner`,
`views.panelError`, `views.identityLine` — all pinned byte-exact in
`views/panels_test.go` (incl. the panelHead both-langs backfill) and
proven by an old-vs-new binary render diff (7/7 partials
byte-identical with error banners + identity lines exercised live).
Each carries its own micro-test. The dedup acceptance registry
([docs/dedup-registry.md](dedup-registry.md)) is the ONE home for every
accepted/declined clone ruling; `-t 3` is the working baseline pending
owner ratification.

### Mic pre-warm seam (2026-10-01)

`mic.js`: `onInvite` starts `getUserMedia` while the phone rings (mic
indicator lights at ring — owner decision: speak ASAP after accept), and
a custom media stream factory passed to
`SIP.Web.defaultSessionDescriptionHandlerFactory` (0.21.2 accepts the
factory argument, verified in the vendored bundle) hands the warm stream
to the session one-shot; every non-answer exit (reject, caller gave up,
logout) releases the device, and a take/release during a PENDING
acquisition stops the late stream. `iceGatheringTimeout: 1000` in the
factory options caps the pre-200 wait (the 0.21.2 default is 5000).
Pinned by `mic.test.mjs` + the connection mic-wiring tests.

### Typography craft train (2026-09-30 font-design)

The CSS root is `font-size: 93.75%` (app.css `html` rule) — a
PERCENTAGE, never px, so the whole rem scale tracks the browser
font-size preference; `.island` mirrors it as `1rem`. The html rule
also owns the rendering baseline (`-webkit-font-smoothing`,
`text-rendering: optimizeLegibility`, `font-synthesis: none` —
no synthetic bold for 550-750 weights), inherited by the island
stylesheet — do NOT duplicate it there. Headings carry `text-wrap:
balance`; `.wp-bubble-body` carries `text-wrap: pretty`; `#log`/`.ice`
use the full local mono stack. `html lang` follows the session
(layout.templ passes `Locale: string(props.Lang)` to `layout.Base` —
library default is a hardcoded "en").

### Shell & accessibility train (2026-10-01 UI/UX)

The shell (shell.js + layout.templ + app.css) owns the command palette,
the "?" shortcut help + Settings cheat-sheet, the skip-to-content link,
the `#wp-tab-skeleton` reveal + panel transition on navigation swaps,
the morph focus-to-heading move, the `#wp-live` live-region
announcements (both new DOM-contract ids), the fixed bottom tab bar
(mobile), `aria-current` on the nav, and the optimistic send bubble with
draft-restore-on-failure. OPERATOR RULING (2026-10-01): contacts depth
(manager search/sections/edit, single-vCard export) is LEDGER's domain
(~/projects/crm) — this app keeps its per-extension personal-contacts
store + `/api/contacts` seam but does NOT grow a contacts manager (an
in-train workstream was reverted, `6989b99`).

### Paperless seam (2026-10-01)

Optional, OFF by default — `paperless.url`+`paperless.token`
both-or-neither build `internal/paperless.Archiver` (go-paperless
v0.4.2) injected as `fax.New`'s archiver; nil-safe everywhere. Inbound
faxes only, fire-and-forget after persist+notify
(`fax.archiveInbound`: re-reads the spooled PDF, 2-min bound, WARN on
failure); metadata ids (tag `fax` / type `Fax` / field
`webphone-fax-id`) lazily ensured per first SUCCESS; duplicate refusal =
inert success; blob store stays the only storage truth.

### Boot-contract presentation layer (2026-10-02)

An audit graded the operator's boot failures against the repo's own
error contract and found the MECHANISM (samber/do fail-fast panics)
had been graded while the SURFACE was missed: a miswiring panic scored
1/5 contract parts (`panic: do: service not found: …`, exit 2),
designed boot errors 2/5 (`slog.Error("webphone exited", …)`).
Lesson: when a contract doc exists (docs/error-contract.md), audit
against IT first — library skills grade tool usage; only the named
contract grades what the user actually sees. Fix shipped: the operator
is a user; every boot failure renders the 5-part contract on the
journal (`cmd/webphone/bootreport.go`, exit 1 designed / 2 panic),
the fail-fast panic mechanism stays (DO-1), and `App.Start`'s three
gratuitous `MustInvokeNamed` panics became `InvokeNamed` + `wrapf`.

### Error-code registry train (2026-10-04)

The registry test taught two portable lessons. (1) `filepath.SkipAll`
returned from a DIRECTORY callback terminates the ENTIRE WalkDir — and
the error is swallowed at the top, so the walk ends NIL-ERROR after the
first skipped dir (fail-open: the sibling arch test's `.git`/`vendor`
skip list would have vacuously passed had those dirs ever appeared).
Pruning a directory is `filepath.SkipDir`; `SkipAll` means "stop
everything". (2) A doc registry that a TEST generates from source
(`TestErrorCodeRegistryIsFresh`, `-update` regenerates) beats a
hand-curated page: the table cannot rot, renames fail CI instead of
silently breaking journal `grep '[family:code]'` recipes, and the
negative test (bogus doc row → red) proved the guard bites in both
directions. The 8 mypy "tuple shapes" in webphone-smoke.py were never
code bugs — the ANNOTATIONS lied (`sink: list[str]` receiving tuples, a
3-tuple return declared as 2); fixing the types beat silencing them.

### Cascade + capture train (2026-10-04)

**Unlayered beats layered, always.** The adopted templ-components Button
carried the right utility classes yet rendered island-gray: Tailwind v4
emits utilities inside `@layer utilities`, and ANY unlayered rule beats
ANY layered rule at ANY specificity. island/style.css's bare `button {}`
element rules were unlayered, so they silently won. The fix is scoping
island element rules to `.island` (contract in AGENTS.md), not fighting
specificity. Lesson: when a component "isn't styled", check the LAYER of
every competing rule before blaming the component, the classes, or the
build — cascade-layer arithmetic outranks specificity arithmetic.

**`node --test` hangs green.** The island suite printed its full green
summary and then sat for 190s+ because a pending promise (SIP timers,
websocket) kept the event loop alive after the last test. `--test-force-exit`
is mandatory for this suite (2.3s total with it). A CI lane without the
flag will look broken while every assertion passes.

**Fixed sleeps race the island's resume.** The island hides its login
view at module load and reveals `#phone-view` only after the SIP resume
probe settles — per-pass latency varies, so the capture harness's 0.4s
pre-shot sleep fired mid-resume in the dark theme pass and produced an
"island missing in dark" shot that looked exactly like a CSS regression.
It was a harness artifact. Two rules: wait on the EVENT (WebDriverWait
for `#phone-view` to lose `hidden`), never on a clock; and pick reveal
markers that exist in STATIC markup (`.call-card` is JS-created only
during live calls and never appears in this lane). Diagnose the boot
sequence before re-fixing CSS.

### Metaengine dogfooding train (2026-10-15)

**The daemon commits mid-bisection experiments.** A bisection tree lived
in the WORKING TREE during the T04 investigation; the auto-commit daemon
swept the half-reverted state into `1f33c3c` and PUSHED it — 194 lines of
shipped code reverted on main, red CI, ~2h of forensics. Experiments and
bisections MUST run in git worktrees, never the main checkout. Related:
the daemon's commit-msg guard did NOT block its own go.mod commit
(914a174, a cqrs-htmx-family sweep that broke `internal/paperless` for
hours until adapted) — the guard's daemon-pattern detection has a hole;
treat "daemon commit touching go.mod/go.sum" as a standing defect class
and re-pin on sight (the AGENTS.md rule already says re-pin and report).

**SIGQUIT goroutine dumps via python, not `kill`.** The Crush tool
shell's `kill` builtin silently no-ops; a hung 61 MiB upload test
starved under host load ~95 and needed a goroutine dump. The working
incantation is `python3 -c 'import os,signal; os.kill(PID,
signal.SIGQUIT)'`. Root cause of the hang itself: the single `:memory:`
connection idled past the 5-minute idle reaper mid-test, so the next
query saw a FRESH EMPTY DATABASE ("no such table: sessions" → spurious
401s). Fix: `:memory:` pools never idle-trim (db.go). CI was green the
whole time — the unloaded runner never tripped the reaper. Corollary:
local-suite failures under load deserve a cause analysis before a code
change; CI divergence is evidence, not noise. Refinement (10-14
follow-up fold): on IO-storm days, SCOPE the suite to the touched
packages and attribute surprises via CI equivalence before local
reruns — the box tripped the no-heavy-builds gate 6× in 60 min while
full local suites flaked red (the 401 class the flake ledger records
as environmental).

**Engine scans ceiling at 100 rows silently.** metaengine's unlimited
`Scan` returns at most the planner's default 100 rows — "list all"
semantics need an EXPLICIT `WithLimit`. The contacts read model caps at
500/owner, so `WithLimit(ContactsMaxPerExtension+1)` is load-bearing for
both the list and the cap check. Upstream filing candidate (T17): the
default ceiling vs list-all ergonomics, and check-then-apply cap
ergonomics (no atomic conditional Apply in the API surface).

**Go forbids assertion-to-type-parameter.** The twin capability
assertions in `readmodels.Open` (DedupStore, AggregateReader) look
extractable into one generic helper — they are not: `eng.(T)` with T a
type parameter does not compile, so the parallel fail-fast guards stay
(baselined in the dedup registry with exactly this ruling).

**The daemon eats split stage/commit pairs.** Staging a narrative doc
train, running a gate in a separate tool call, then committing gave the
auto-commit daemon a window to sweep the staged files into two
`chore: auto-commit` rows — the detailed message (mandated by the
go-modularize 3.8 and data-model-review commit formats) never reached
history. Rule (now in AGENTS): `git add … && git commit …` in ONE tool
call under a live daemon; inter-call gates like whitespace-drift run in
the same call, before the commit. End state was correct — only the
history's narrative was lost.

Two refinements from the 10-17 improvement pass (both proven that
session): **self-verifying scripts by default** — any transform script
gits `assert out != src` (or equivalent) BEFORE its success print; the
row-realignment script once printed "realigned" over an unchanged
file (border pipes missing, `replace()` matched nothing), caught only
because the daemon commit's stat listed 5 files, not 6. And
**verify-before-describing**: a commit message may only describe
changes confirmed present (diff/stat check in the same call) — the
lost realignment message claimed the realignment as done while it was
a no-op, one daemon race away from permanent false history.

### 404 contract + /health exposure train (2026-10-23)

**Served markup is pinned in three places, and a formatter cannot see
them.** Replacing the 404's `ErrorPanel` with a dedicated `NotFoundPanel`
looked like a pure view change. It was not: `scripts/webphone-smoke.py`
asserted `data-reload` in the served bytes, so the very first live smoke
run went red (`styled 404: 404 bare-or-unstyled`) while every Go test
stayed green. The pins are (1) Go handler/views tests, (2) the smoke
suite, (3) the stack's `tests/browser-e2e.py` — all three grep literal
strings. Grep all three for the marker you are about to remove BEFORE the
edit, not after the run.

**One feature, two bare 404s.** `open.Handle("/health", dashboard)` and
`open.Handle("/health/", dashboard)` were registered only when the
dashboard existed; with it off, `/health` fell through to the protected
catch-all (styled) while `/health/` died in the bare open mux (19 bytes of
`text/plain`). Whenever an optional subtree is mounted in two patterns,
the DISABLED arm needs the same two patterns pointing at the styled page —
otherwise the answer depends on a trailing slash. The same held for
`/health/livez`, `/health/readyz` and `/health/startupz`.

**The `/health` exposure question was never about code.** The app seam was
finished and tested in October 2026; the surface was missing because the
stack fronts the app with nginx (`caddy.enable = lib.mkForce false`) and
only the Caddy generator had `/health/*`. A capability can be built,
reviewed, tested and still be invisible for a year because the DELIVERY
layer was never wired. When a feature "does not exist" in production,
diff the front's location table against the app's route table before
touching the feature.

**Concurrent sessions, again, but from the other side.** A repo-wide
`nix fmt` reformatted another session's in-flight island JS and Go files.
The changes were harmless normalisation, but they made a foreign diff look
authored. On any repo with a live second session: format explicit paths
only. The same session also pushed that other agent's half-finished stack
edit (a `default.nix` inheriting `webphoneAuthUsers` that `shared.nix`
never exported), which broke every host evaluation until the export was
restored — pushing a shared tree publishes other people's in-flight work,
so check `git log origin/main..HEAD` for commits you did not make before
pushing.

## Machine-contract surfaces (2026-10-24 train)

- **The daemon pushes red-test state** (2026-10-24, commits e9635bf →
  70bf5a9): the new route-vs-registry drift test needed a red-test — a
  ghost route injected into `internal/server/apidocs.go` plus a
  throwaway probe file in the package dir. The auto-commit daemon
  snapshotted and PUSHED both mid-verification, so deliberately-red
  state reached CI. Rule that fell out: red-test artifacts never live
  in watched package dirs — inject via a scratch copy of the builder,
  or accept the daemon commit and fix forward FAST (which worked: the
  fix landed one commit later), but never assume the working tree is
  private for more than minutes.
- **Registry drift = the red-main class** (2026-10-24, CI run
  40113240902): three new errorfamily codes
  (`webphone.server.openapi_render`, `webphone.server.wire_render`,
  `webphone.cli.contracts`) shipped without registering them in
  docs/error-contract.md's generated block — `TestErrorCodeRegistryIsFresh`
  (internal/arch) reds on exactly this, and it reds ON MAIN because the
  daemon pushed before `go test ./...` ever ran in the session. The
  root cause is sequencing, not knowledge: register codes IN THE SAME
  COMMIT that mints them, and run the full suite before any walk-away
  when the daemon is live. Recovery was one `-update` run + push (the
  manual-push bar: red main with a verified fix in hand).
- **A drift test is born only when its red-test fails** (same train):
  the first drift test PASSED with the ghost route still in place — a
  false green. Cause: OpenAPI method map keys are lowercase ("get"),
  and net/http canonicalizes them at the transport, so the probe was
  treated as an unsafe method by the CSRF gate and answered 403 before
  routing — masking the styled catch-all 404 the test exists to catch.
  Probing with `strings.ToUpper(method)` made the ghost fail loudly.
  Any test whose whole job is catching an absence must be shown to
  fail in its presence.
- **"Not a bug" verdicts need the same evidence bar as bug verdicts**
  (2026-10-27, the SSE 502 incident): the first triage round called the
  console 502s cosmetic and overclaimed a diagnosis ("call hung up by
  carrier") that the evidence only made plausible. The owner ruling that
  fell out: an unhandled/uncaught error without a user-visible surface IS
  a bug (Go AND island JS); "cosmetic console noise" is not a class; and a
  diagnosis is either evidence-backed or labeled plausible — never
  presented as fact. Practical anchors: the client-side evidence (502 ×3
  with backoff recovery + a `Terminated` call right after a 14:02 relock)
  justified the restart-window HYPOTHESIS, but the host verdict
  (`systemctl show webphone -p NRestarts`, journal panic grep) is a
  read-only one-liner that turns it into fact — run it (or hand it to the
  operator) BEFORE the verdict lands in a report. Corollary that paid off
  the same day: re-reading "noise" with the new bar surfaced a real
  crash-the-process class (an unrecovered fire-and-forget goroutine in the
  live post-call chain) plus five more unprotected goroutine sites.
- **The stack daemon relock rides webphone main by policy** (2026-10-27,
  recorded from the 2026-09-20 owner decision): the consuming stack
  RIDES webphone `main` with a per-train lock bump — so a daemon relock
  (e.g. the 14:02 `c793a86 → ec5de5e`) mid-workday is POLICY, not an
  anomaly, and it carries a deploy (restart window) with it. Plan work
  and incident triage around the pair: relock ⇒ redeploy ⇒ ~5s 502 window
  on proxied paths. The open owner question (g2: may the stack daemon
  carry relock bumps unattended?) refines WHO triggers the bump, not the
  ride itself.
- **A subset gate drags its imports in FULLY — and a plan's unmeasured claim
  costs hours** (2026-10-27, island type gate). The 19:20 plan asserted that a
  checked SUBSET "is not blind", because TypeScript "infers through" unchecked
  modules. True in form, backwards in implication: TypeScript fully type-checks
  every module an included module imports, and reports THAT module's errors —
  so including only `ui.js` produced 79 errors, all of them in `i18n.js`, which
  was blocking 17 files at once. Two hours of sequencing were spent before the
  measurement (`tsc -p . --listFiles`, then a one-file include) was run. Rule:
  a plan that asserts a TOOL's behaviour owes a measurement beside it; the
  plan's numbers were right, its one unmeasured claim was wrong, and the claim
  is now an ERRATUM in both planning docs. Consequences that outlived the
  campaign: the include is one `**` glob (a file list would miss the next
  asset), the exclude list is pinned to exactly one vendored glob (excluding a
  red file is how a gate rots), and the measured-debt list was DELETED rather
  than kept as a fixture.
- **Nothing gated the served JavaScript at commit time, and the daemon
  committed a broken file twice** (2026-10-27). A blanket regex over
  `shell.js` (2300 lines) rewrote `eventElement` into itself (infinite
  recursion) and mangled three call sites into syntax errors; the auto-commit
  daemon committed the broken state twice while only `nix flake check` — run
  hours later — would have noticed. `node --check` catches that class in ~40 ms,
  which is now gate 2 of `.githooks/pre-commit` (staged blobs only, vendored
  bundle skipped, node-missing fails OPEN with a warning because a hook must
  never block a commit on a toolchain the caller does not have). Three cases
  pinned in `scripts/pre-commit-guard-selftest.sh`.
- **The module cache is shared state, and a full disk corrupts it invisibly**
  (2026-10-28). A `no space left on device` during `go build` left zero-byte
  `@v/*.mod` files in `GOMODCACHE`: the checksum then reads as
  `SECURITY ERROR … downloaded h1:G7mAY… vs go.sum h1:4V+yj…`, which looks like
  a supply-chain attack and is not one — `sum.golang.org/lookup/<module>@<ver>`
  settles it in one fetch (the go.sum value was correct). Repair path that
  worked: trash the zero-byte files (47 `.mod`, 147 `.info`, 18 `.zip`) and
  `go mod download`; when the extracted trees are also truncated, use a
  SEPARATE `GOMODCACHE` for the session instead of fighting a cache other
  agents are concurrently rewriting. `scripts/module-cache-janitor.sh` reports
  the zero-byte class but does not detect zero-byte `.mod`/`.info` (it looks
  for `.tmp`) — extend it before trusting a green report.
- **`nix fmt` saying "formatted 0 files" is not evidence the tree is canonical**
  (2026-10-29). The daemon carried a hand-shaped `.wp-body` grid rule in
  `app.css` past the format gate: CI's sandboxed treefmt reded on the
  multi-line `minmax(...)` form (canonical since the 10-14 treefmt-nix pin),
  while every local `nix fmt` run reported `formatted 0 files (0 changed)` —
  in **37 ms over 373 files**, i.e. the formatters never ran; treefmt v2's
  cache short-circuited on file fingerprints (cache HUNTED 2026-10-29 16:20:
  it lives at `~/.cache/treefmt/eval-cache/*.db`, one sqlite db per config
  hash). The fix sequence that worked: reproduce with
  `nix build -L .#checks.x86_64-linux.format` (the sandbox has no cache),
  then run the flake wrapper's raw treefmt directly with the flake config —
  `--ci` mode in v2 REWRITES files before failing, which produced the
  canonical bytes (diff index matched CI's own `dfd8a88..1391d92`). Rule:
  the check derivation is the authority; `nix fmt` is a best-effort fixer,
  never a green-ticket.
- **The trap is not just diagnostic — it eats WRITES too** (2026-10-29
  16:15, same day). `scripts/build-tw-css.sh`'s final `nix fmt <artifacts>`
  step answered "formatted 0 files in 7ms" on non-canonical rebuilt bytes
  (fresh mtime, cache still claimed clean), so a CERTIFIED rebuild shipped
  expanded `grid-template-columns` and red-ed the format check at HEAD —
  the same file ping-ponged three commits in one afternoon (concurrent
  session canonicalized, my cache-blind rebuild reverted it). Bypasses,
  both verified live on a lying file: `TREEFMT_NO_CACHE=1 nix fmt …`
  (276 ms, collapses — the script now hardcodes this) and raw treefmt
  `--ci`; `-c/--clear-cache` exists (`--help`-verified, resets the eval
  cache) but the env flag is the surgical per-invocation fix. Detection
  signature: "formatted N files in <100ms" where N>0 files were passed —
  7 ms is a skip, 276 ms is prettier actually running.

## Honest UI surfaces

- **A capability the deployment lacks must be DECLARED, not discovered
  as a failed send** (2026-10-30, the fax-tab lie). The Fax tab rendered
  a working compose form and the empty state "No faxes yet — send a PDF
  above" on a deployment with exactly one DID (voice, on the SIP FQDN
  connection) and a bridge whose `/gateway/fax` had always answered an
  honest 503. Nothing CRASHED — the failure only appeared after a user
  did everything the UI asked, and the panel's own copy had already
  promised the opposite. The root cause is a missing axis, not a missing
  check: fax has TWO independent directions (send needs a provider that
  accepts `/fax`; receive needs a DID routed to the PBX with rxfax), and
  the product modelled neither. Fix shape worth copying: config
  `fax.send` / `fax.receive` (POINTER bools so an unset field means
  "declared on" — a plain bool makes every forgotten literal, test
  configs included, silently strip fax from the UI), ONE server-side
  conversion into `views.FaxCapability`, props on the panel AND the SSE
  fragment (a pushed payload must not promise an affordance the full
  render withholds), a Settings row naming the MISSING half, and copy
  that tells the reader who to ask. Enabling the lane is a carrier
  fact, not a flag: a Telnyx number binds to exactly ONE connection, so
  a Programmable Fax application and the voice SIP connection cannot
  share a DID — inbound needs its own fax DID (the stack asserts
  `faxDid ≠ voice DID`), outbound needs a fax app + fax-enabled number
  or a bridge implementing `/fax`.

### The dead play button and the two-verdict split brain (2026-11-10, voicemail playback)

The play button on `pbx.artmann.tech/voicemail` did nothing visible: the
`play()` rejection was swallowed (`started.catch(function () {})`) and the
audio element carried no `error` listener, so a 404/403/undecodable
recording answered NOTHING — the one feedback channel left was the
waveform-fallback toast, which fired on the same root cause and said the
opposite thing ("waveform unavailable — using built-in player controls"
over a player that could not play). The fix order matters and is the
lesson: first give the failure its OWN surface (one honest toast per
episode, deduped per element, re-armed after a success), THEN audit every
other surface that can fire on the same failure — the fallback's toast now
stays silent for the unreachable-recording class (the discriminator is
`recordingArrived`, set where the fetch actually runs, so the wave path
and the player path cannot disagree), and keeps talking only for genuine
capability shortfalls where playback still works. Two auto-surfaces on one
failure episode are a split brain even when both are individually honest;
the capability/failure class split must be decided at the detection site,
not reconstructed at the display site. Pinned in shell.test.mjs ("a dead
recording keeps one toast") and docs/error-contract.md.

### The tracking-train process lessons (2026-11-10, prod UI-tracking continuation)

- **Re-run a foreign red at CURRENT HEAD before diagnosing it.** The
  plan's T01 ("fix the island-js toast red") dissolved on arrival: the
  spec that failed at 13:50Z was another session's IN-FLIGHT voicemail
  work, and their follow-up commits had already finished the intent —
  328/328 green hours later, sandbox check included. Hours spent
  reverse-engineering a half-landed change can be wasted by one
  `node --test` at HEAD. Corollary: a reproduction probe must carry its
  own hard timeout (`setTimeout(() => process.exit(1), N)`) — the prior
  session's scratch probe hung and was killed, proving nothing; a probe
  that cannot fail fast is not evidence, it is a second incident.
- **The daemon commit race eats narrative messages, not content.** Two
  planned narrative commits landed as `chore: auto-commit N changed
  file(s)` because split add/commit calls lost the race (2026-10-17
  lesson, re-proven twice on 2026-11-10). Stage + commit in ONE tool
  call, and verify the WORK by reading the diff/tree, never by trusting
  the message; the message is recoverable, silent content loss is not.
- **A capture browser is a real SIP endpoint.** Every remote run takes
  a genuine SIP registration over the deployment's bridged wss (the
  shots are honest, the registration dies with the run) — so a tracked
  capture of a live deployment is telephony activity, not a read-only
  crawl: it can collide with the operator's own registration line and
  it answers nothing but still REGISTERs. The release-runbook's E2E
  obligations apply to remote runs the same way they apply to the stack
  browser suite. (Cross-ref: docs/release-runbook.md; the harness
  docstring § Remote/prod tracking extension.)
- **Mixed-tree ritual: re-run foreign specs before pushing a shared
  main.** This session pushed onto a main where another train had
  landed commits minutes earlier; the safe sequence is `git log
  origin/main..HEAD` → island/server suites at the merge state → then
  push, and `gh run list` after (the 13:50Z red belonged to the other
  train and self-healed — the verdict that matters is the run for YOUR
  push sha).
- **A helper server configured by a dying process dies with it.** The
  fake Kith machine API behind the CRM-strip shot was started inside a
  short-lived python snippet, so it vanished the moment the snippet
  returned — the app then booted against a dead port, the CRM seam
  failed closed, and two boots went by before the real bug was
  visible: not the app, the harness setup. Every server the subject
  depends on must be launched from a process that OUTLIVES the
  verification (background shell, unit file, `nohup`), and a
  "seam refused/unavailable" symptom must be answered by a liveness
  probe of its dependencies before anything else is blamed.

## Deployment truth (2026-11-10)

- **A fix on main is not a fix in prod until `/version` matches.** The
  voicemail-playback round landed on main 2026-11-09 (signed tests, the
  proxy Range pin, the toast contract — every gate green), and the
  2026-11-10 morning still found prod serving the old binary: the
  operator clicked a dead voicemail button and the honest toast did not
  exist in the served bytes, because the served bytes were `v2.12.0`.
  Nothing in the fleet watched that gap — CI green, a pushed tag, and a
  cut release are all statements about the REPO, never about the host.
  Two closes: the release train now treats the deploy as a step with a
  verification (B5: `/version` = the released version, then the
  operator-facing surfaces re-shot on real data), and the watch lane's
  third observer (`scripts/stale-prod-watch.sh`, 2026-11-10) compares
  prod's public `/version` against the newest GitHub release every 15
  minutes and files a `stale-prod` issue after 24 h of drift. The
  companion trap: the stack lock "riding main" does NOT deploy anything
  either — the relock only moves what a future `nixos-rebuild` WOULD
  build; the rebuild itself is the fix.
- **Release attempt ledger: batch the preflight, don't discover the
  blockers serially.** v2.13.0 needed five release.sh attempts before
  its first green pass through step 7: attempt 1 died on a test race
  (a closed httptest server's port rebound by the helper's own ASR
  provider — fixed by the always-refused `http://127.0.0.1:1`
  convention), attempt 2 on a cqrs-lint critical (the wirefixture
  password literal — fixed with the `//cqrs-lint:ignore(S001)`
  directive at the site, enroll.go:25 precedent), attempt 3 on lychee
  (private-repo excludes missing then), attempt 4 on the stack
  lock-move-guard (the relock commit message lacked the ritual marker).
  Every one of those was discoverable WITHOUT a tag: buildflow + the
  race suite + lychee run locally in ~15 minutes against the working
  tree. The next release runs the preflight batch BEFORE attempt 1, so
  attempt 1 is the tag attempt. Corollary: a re-run needs
  `WEBPHONE_RELEASE_SKIP_VERSION_GUARD=1` only while the version-bump
  commit is untagged — after the tag is up, the guard passes on its own.
- **The scoped BuildFlow verdict can be a cached finding set, not a
  scan (2026-11-11, the cqrs-lint delta).** `buildflow -s cqrs-lint`
  read 18 findings for an hour while the real CLI, the toolspec chain,
  and even the PATH binary all read 12. Three hypotheses were
  falsified with elaborate probes (stale binary predating the
  comma-parsing era; a suppression-parsing gap; a bridge delta) before
  the cache check landed: the result cache answers from the last
  matching TREE STATE, not from disk. Bypass with
  `BUILDFLOW_NO_RESULT_CACHE=1`. Corollary learned in the same hour:
  the house gotchas had documented the bypass all along — read the
  pins BEFORE debugging tool behavior; three of the four probe hours
  were spent re-deriving a documented answer.
- **A verifier scoped to tool A cannot adjudicate tool B's accepted
  noise (2026-11-11 near-miss).** The scoped cqrs-lint run carried a
  baseline-staleness alarm (its counts disagreed with the baseline
  file that `.buildflow.yml` records for BRANCHING-FLOW), and the
  reflex answer — regenerate the baseline — would have DELETED a live,
  healthy baseline on a false signal from a tool that cannot see the
  corpus the baseline governs. Adjudicate a baseline only with the
  detector that wrote it (art-dupl at its pinned version), never with
  a scoped verifier's side-channel counts.
- **A module-graph delta without its vendorHash tail reds main at
  the next push (2026-11-11, the loginpage v4.18.0 sweep).** The bump
  rode a daemon commit (go.mod 4 lines) with no re-pin; the next CI
  run failed nix build, webphone-smoke, go test -race and the
  CHANGELOG gate downstream of one hash mismatch. The cheapest repair
  is CI's own error line: the mismatch message prints the exact
  expected hash — apply it to `nix/packages.nix` verbatim, build
  `.#webphone.goModules` locally to confirm, push. The standing rule
  (dependency bumps ride `buildflow update`, never the daemon) exists
  for exactly this; the daemon's hookless commits remain the open
  guard hole.
- **A sibling library repo can be unbuildable in its own workspace —
  build the module, not the workspace (2026-11-11, the loginpage
  ExtraSection train).** cqrs-htmx's go.work replaces
  `go-cqrs-lite/catalog/v4` with a sibling checkout whose `catalog/`
  subdirectory no longer exists, so EVERY workspace-aware go command
  fails with a replace-resolution error, and the repo's flake devshell
  is independently broken (stale go-source hash on its fixed-output
  derivation). The working recipe for single-module work there:
  `cd <module> && GOWORK=off GOTOOLCHAIN=auto go test/build ./...` —
  module-graph resolution through the proxy, workspace replaced
  nothing. Do not "fix" the go.work on a drive-by: it is the repo
  owner's dev setup and a fleet-wide policy call.
- **cqrs-htmx's push gate enforces family-train alignment that its
  commit gate only advises (2026-11-11).** The pre-commit hook runs the
  release-train check `--advisory` (train-lag warnings only) while the
  PRE-PUSH hook fails the push on lag > 0 — so a library feature can
  sit committed-but-unpushable behind examples-module version lag that
  has nothing to do with the change. The sanctioned path is bumping
  the lagging requires (four go.mod lines in examples/system-demo +
  systemadapter), not `--no-verify`; the gate's own output names the
  advisory/enforcing split. Same repo: the default branch is `master`
  (`git push origin main` silently matches nothing), and the
  auto-commit daemon will sweep mid-edit files into "chore:" commits
  while a failing pre-commit hook blocks YOUR narrative commit — the
  tag then points at daemon-shaped history, which is fine ONLY because
  the tag content (not the commit message) is what ships. Verify the
  tag's tree with a test run, not with `git log`.

## Detached-review shutdown race (accepted, 2026-11-11 owner ruling)

`TestAutoReviewDispatchRoundTrip` failed ONCE under the buildflow sandbox
(`sql: statement is closed`) and never since — plain AND `-race` runs stay
green. Root cause: the automatic review dispatches its AI draft as a detached
job (fire-and-forget goroutine, `context.WithoutCancel`, 15s budget — the same
shape as the draft-push fan-out), and under sandbox CPU starvation that
goroutine can still be mid-query when the test's engine cleanup closes the
sqlite handle. VERDICT: ACCEPT AND DOCUMENT, no hardening train. The race is
test-harness-only (prod shutdown drains HTTP → probe → container in order, and
the goroutine's context budget outlives the request either way); a join-the-
goroutine harness would wire test-only synchronization into a seam whose prod
contract is deliberately detached. REOPEN TRIGGER: a second occurrence OUTSIDE
the buildflow sandbox, or the same signature on a NON-test surface.

## Plan says X, code pins Y — amend the same turn (2026-11-13, raceprobe #249)

The raceprobe issue (#249) carried a repro expectation from the b1b01b87 era;
by the time the train ran, the storage-ladder retirement had shifted fold
timing and NOTHING reproduced (`-count=20`, `-count=10 -race`, package
`-count=2`, all green). The train neither chased the ghost nor silently
dropped the row: it amended the decision the same turn — implemented the
cheap await-poll hardening anyway (defensive at 5 lines), closed the issue
WITH the non-repro evidence, and recorded why no ci-flake-ledger row exists
(the flake never red CI). The lesson: a plan's premise can rot while the work
sits queued; when the code no longer exhibits the premise, AMEND the plan's
verdict the same turn, with evidence, instead of executing a stale step or
skipping it quietly.

## New dataDir artifacts owe the backup path an adjudication (2026-11-13)

The flight-recorder train added `<dataDir>/traces` under the data dir; the
backup unit and the restore drill tar the WHOLE data dir
(`scripts/webphone-backup-drill.py` `tar.add(src, arcname=".")`), so up to 20
gzip'd trace snapshots silently ride every backup — count-bounded but
size-unbounded per snapshot, and neither the train nor the backup docs ever
decided that. Nothing broke (the drill passed; snapshots are gzip best-speed),
which is exactly the danger: an artifact class entered the backup payload
without a decision. Lesson: any new writer under dataDir adjudicates the
backup tar + the VM-test fixtures AT introduction — include deliberately or
exclude deliberately; "it's just a subdir" is how unbounded backup growth
lands.

## Autosave completion hooks compare against the carried body, never `saved` (2026-11-18)

The notes-autosave train wrote the same terminating-retry defect into BOTH
editors (postcall.js and shell.js): the save completion hook asked "does the
editor still differ from `saved`?" and re-dispatched when it did. But a
FAILED save never moves `saved`, so a failing server plus an unchanged draft
answered "differs" forever — an unbounded PUT loop (surfaced as a 6-minute
test hang; the twin in shell.js survived a session pause because only one
file was fixed before the report). The terminating invariant: a completion
hook may re-dispatch ONLY input that is NEWER than that flight's captured
body — capture the carried body at dispatch, set `landed` on success, and
compare `live.value === carried` (never `saved`) in the finally block;
failure re-arms the debounce once (bounded by the unchanged-body guard),
success carries newer input immediately. Both editors pin the no-retry-loop
case (fail always + no new input = exactly ONE PUT), and the manual Save
lane carries the same tail. A diagnosed bug in symmetric code gets fixed at
EVERY site in the same breath.

The test-isolation twin: the autosave flush maps (`noteAutosaveEntries`
keyed by row element, `noteAutosaveState` keyed by callId) are module-global
BY DESIGN (pagehide must flush every live row), so rows leaked from earlier
specs ride any later flush — a "count all PUTs" assertion counts other
specs' PUTs. Scope assertions per-row URL instead of resetting production
state (a reset seam costs served bytes). Stub lessons from the same train:
island test elements carry `listeners` maps but no `dispatchEvent` (fire
the listeners directly with a synthetic target); a fetch stub's `ok` must be
COMPUTED from the status (a hardcoded false made the 204 recovery path read
as failure); and a pending debounce timer correctly suppresses the
completion hook's tail — the timer carries it.

## Stale SIP agents fork every inbound call — guard the delegates, close the transport (2026-11-19)

The owner's production console log (pbx.artmann.tech, Nov 18–19) showed
a reconnect storm that no single line explained: two "incoming call /
missed call" announcement waves for ONE caller, NINE "The AudioContext
was not allowed to start" warnings at the same millisecond, a burst of
27 "WebSocket is closed before the connection is established" errors
in one tick, reconnect attempts reaching try 86 over ~54 minutes, and
a registration that only recovered when the client's own network did
(ERR_NAME_NOT_RESOLVED on /events throughout — the outage itself was
the client's DNS, not the server's).

Root cause chain: every `rebuildConnection` bounds `old.stop()` at 3s;
in the field that bound FIRED ("old agent stop: stop timed out") — and
sip.js 0.21's stop() hangs INSIDE its unregister choreography, before
it ever disconnects the transport. Two leaks follow. (1) The old
WebSocket is never closed — the browser's mass "closed before
established" burst is the graveyard of those CONNECTING sockets. (2)
The failed UNREGISTER means the PBX keeps serving the stale
registration until expiry, so FreeSWITCH forks every inbound call to
the dead contact too — the dead agent's `onInvite` still runs (double
rings, N× missed-call announcements, N× history rows) and its
`onDisconnect` still drives `scheduleReconnect()` beside the live
chain (the nested `armReconnectCycleDeadline` frames in the stack
traces). The nine autoplay warnings are one blocked `resume()` per
forked invitation.

The fix is two contracts in `connection.js`, both test-pinned: every
delegate (`onDisconnect`, `onInvite`, the registerer `stateChange`
listener, the final `register()`) compares its agent against
`state.userAgent` at event time, so a superseded agent is fully inert;
and the stop-timeout catch force-closes `old.transport.disconnect()`
bounded at 1s, because stop()'s choreography demonstrably never
reaches it. LESSON: a hung stop() does not mean the object is dead —
sip.js kept its transport alive and the OPERATOR'S PBX kept the
registration alive; "bounded the await" is not "closed the socket".
Test-harness twin: the shared window stub's `dispatchWindow` must
SNAPSHOT the listener array (real DOM semantics) — a listener that
removes itself during iteration skipped its neighbors and made the
disarm assertions count wrong.

The audio half got its own fix in the same train: the ring AudioContext
arms a capture-phase pointerdown/keydown unlock at creation, because a
cookie session restore boots the island with NO gesture ever and the
ring stayed silent until the user happened to click the phone (the
19:26 missed call was never heard). The per-invite `resumeAudio()` in
`ringToneStart` was deleted — pre-gesture it can only fail (and print
the browser warning); the unlock owns the transition, and
`resumeAudio`'s failure warn is capped at once per page.

Not fixed here, deliberately: the `[object Event]` console line beside
every SSE flap is the vendored cqrs-htmx bundle's own logging (served
by `cqrshtmx.HTMXExtensionsHandler`, not this repo); session.js's
`htmx:sseError` line is the readable record and already documents the
pairing. And the SSE `/events` failures + the long reconnect storm
itself were the client's local network (ERR_NETWORK_CHANGED →
ERR_NAME_NOT_RESOLVED); the machinery recovered by design the moment
DNS returned — the defects fixed here are what the outage EXPOSED,
not the outage.

## The phase gate runs `-race` per task commit, not per train (2026-10-27 §e1, rowed 2026-11-11)

A timing-dependent fan-out spec survived ~12 h of same-day trains
because `-race` ran only at train end — every intermediate commit was
certified by the plain suite. The rule: any task commit touching a
concurrent surface (goroutines, channels, shared maps, SSE fan-out)
runs `go test -race ./<touched-pkg>/` IN the task's commit loop; the
train-end race pass is a backstop, not the gate. Cost measured: the
scoped `-race` package run is minutes, the red it catches is a
session-class debug otherwise.

## Synchronize before assert; fixtures before parsers (2026-10-27 §e2/§e4, rowed 2026-11-11)

Two craft rules from the same train: (1) a test that asserts on an
async fold must first OBSERVE the fold (poll-to-convergence or the
await helper) — asserting on a read that races the write makes the
suite flake-shaped from birth, and the flake always surfaces on the
loaded CI runner, never locally; (2) when pinning an external
producer's wire shape, capture the producer's RENDERED bytes into a
fixture FIRST and make the parser test read those bytes — hand-typing
the "expected" JSON encodes what you think the producer sends, which
is exactly the assumption the test exists to check.

## VM-suite stubs are units, and a preflight that never runs the full check ships the check red (2026-11-21)

The v2.15.0 release preflight (buildflow full, no result cache) caught
`webphone-oauth2` RED at a tree whose CI was green: the fast-lane CI
job builds a check SUBSET (format/island/typecheck plus the webphone
package), so the KVM-gated VM suite had not RUN since the greening
session's 2026-11-15 pass. Two classes:

- A VM helper service started with `machine.succeed("python3
  /etc/stub.py &")` dies with the driver's shell session — silently,
  because the background job's failure is not observed and the port
  wait burns its full budget before a visible red. Boot-started
  systemd units are the house pattern (the stack's itsp/gemini/telnyx
  stubs): a failed unit fails the suite in seconds WITH its journal.
  The stack's own SSO-only suite paid the same lesson the same
  morning (its vm-testing lessons carry it).
- A release candidate's preflight must include everything release.sh
  will run — a check CI's fast lane skips is a check nobody ran, and
  the preflight battery exists precisely so the RELEASE is not the
  first full `nix flake check` since the last tag.

## Fleet-audit tooling blind spots (2026-11-27, pareto T15 — from the 2026-11-23 00-52 self-review)

- **Never hand-roll a tag-table query.** The 00-52 auditor reintroduced
  the awk-mangle bug a SECOND time (an ad-hoc awk over `git ls-remote`
  mangles the submodule tag shapes — the `catalog/v4/v4.15.0` form is
  inert in Go, and a refspec that ignores shape "finds" tags that
  cannot be resolved). `scripts/fleet-tags.sh` exists precisely so
  nobody hand-rolls this; the rule is to call the script, and when its
  output is not the shape you need, EXTEND the script (T09's
  exact-refspec mode ask), not the query.
- **A sweep that answers nothing for a class must COUNT that class.**
  fleet-tags silently skipped every CHANGELOG heading without a
  leading `v` — 20 of 24 repos were "swept" unswept. The fix is
  threefold and generalizes: bare headings report UNTAGGED (never a
  silent skip), the COVERAGE line names swept/skipped counts with
  reasons, and a self-test fixture pins the class.
- **A one-page API read goes blind on a busy tip.** `ci-verdict.sh`
  read ONE page of `actions/runs?head_sha=`; the */15 watch lane fills
  that page after ~25 h on one tip, so the CI run fell off page one
  and the script answered NO-RUN for a RED tip — `10327ed8` sat red
  31 h while the "authority" said no data (fixed 2026-11-24,
  `362956ab`: paginate to `total_count`, greppable PAGE-CAP-EXCEEDED
  at the cap, self-test with 100 watch rows ahead of one CI row). The
  general rule: any verdict that can answer "no data" owes a paginated
  read and a self-test that plants the crowding case.
- **Relayed facts are unverified leads.** The 00-52 auditor relayed
  stamped facts from subagent summaries and shipped one wrong
  identifier (GO-2026-97054 vs the real GO-2026-6859) and one
  cross-report contamination (the go-health row carrying
  go-error-family's finding — a 100/100 row contradicting itself).
  The fix is posture, not diligence: re-derive every relayed
  identifier against the source before writing it as fact, and mark
  relayed details in briefs as unverified leads so the receiving
  agent's contract includes the check.

## One-off rewrite scripts owe a dry run and a pure-deletion check (2026-12-01, CSS review session)

- **A script that rewrites a stylesheet writes to a path it never
  reuses.** The rescoping script bound its output-path variable and then
  reused the same name for the selector text, so the scoped stylesheet
  landed in a file named `.vm-transcript` in the repo root. Caught by
  the next `git status`; the stray file was trashed and nothing wrong
  was committed. Rule: a rewrite script takes the output path as a
  constant, writes to a temp file, and the move is the last line.
- **A diff of pure deletions is a dropped body, not a cleanup.** The
  first pass treated rule bodies as selectors and emitted a stylesheet
  with `1190 deletions` and nothing added; the diff stat was the tell.
  Rule: before opening a scripted rewrite's diff line by line, read its
  stat — a stylesheet rewrite that only removes lines has lost
  declarations.
- **A rewrite invalidates every earlier View.** Two edits were refused
  because the script had changed the file after it was read; the tool
  was right and the habit was wrong. Re-read after any scripted write.
- **The CI banner is read first, attributed last.** The session opened on
  a failing banner and spent it assuming the red was the scheduled
  observer lane; the real red (`docs-gates audit-all`, 75 vs a pin of
  74) predated the session and took a clean-clone baseline to prove.
  Rule: `scripts/ci-verdict.sh <sha>` on the tip BEFORE the first edit,
  so every later "is this red mine?" has a baseline to answer it.
- **One script per wave, idempotent by its NEW text, and a script fix
  never chained to a script run** (2026-12-03 samber/do health waves):
  a wave-3 edit script whose skip rule tested "old anchor absent" ran
  twice and duplicated a constant and two methods in the scratch tree,
  because an insertion anchor is a prefix of the text it inserts; the
  next invocation then applied the code edits but not the test edits
  after a helper patch aborted on a pair-shape mismatch. Rule: skip
  when the new text is already present, keep one script per wave, and
  land a script fix as its own command before anything runs it.

## A concurrent session's in-flight files are read, never edited (2026-12-01)

- **`git status` before the first CSS edit found another session's
  live work**: `island/style.css` deleted, `app.css` mid-merge, the
  layouts rewritten. The plan for this session (a `tokens.css`
  extraction) would have collided with a different architecture decision
  landing at that moment. The protocol held: take the non-overlapping
  items (the docs drain, the E2E probe, the lint fixes), re-check file
  mtimes, and only take the CSS follow-ups once the other session's
  tree had been idle and committed.
- **`FileNotFoundError` on a file read two minutes earlier is the
  signal, not an I/O flake.** It means another session moved it; stop
  and re-read the tree instead of retrying the path.

## A declared schema silences the trim arm, and the lint pins follow adoption (2026-12-02, library leverage train)

- **The trap.** T03 armed `Schema` on the composition to declare every
  journal event's payload contract. The schema suite went green and
  nothing else changed — until the retention suite ran: `System.trimBackend`
  type-asserts the raw engine adapter, the `Schema` decorator hides it, and
  every trim answers `ErrTrimUnavailable`. The GDPR erasure arm had gone
  dark behind a passing test.
- **Why it hid.** The schema tests assert declarations; the retention tests
  assert trims; no test asserts the pair. A decorator that is correct in
  isolation can remove a capability its consumer never declares.
- **The ruling.** Schemas are declared and VALIDATED at every composition
  (`cqrs.Domain` runs `schema.Declare` and then clears `merged.Schema`).
  Arming waits on the upstream trim fix (the first T26 ask). The pair is
  pinned: `TestDomainValidatesSchemasBeforeClearing`.
- **The lint corollary.** cqrs-lint's locked rules F003 (OTel), F004
  (Prometheus) and F007 (dispatcher idempotency) sat in the keep-visible set
  as "declined". Adopting the library features took all three to ZERO
  findings without touching the rule — a keep-visible entry is a statement
  about the tree, so it leaves the set the day the tree changes; re-measure
  both analyzers (embedded vs standalone) before trusting the count.
- **Labels are verified, never assumed.** The seam test was written against
  a `kind/type/status` label vocabulary read from a summary; the real
  families carry `cqrs_message_kind`, `cqrs_command_type`, `cqrs_status`,
  the OTel scope and `target_info`. A leak pin built on an assumed
  vocabulary pins nothing. Print the exposition, then write the allowlist.
- **Typed NixOS fronts: `mkIf` per leaf still grows the block.** Three
  attempts (per-key `mkIf`, `optionalAttrs`, `optionalAttrs` wrapped in
  `mkIf`) — only the last renders NOTHING when both switches are off; the
  first two leave an empty `settings.observability = {}` that the zero-config
  module-check case caught. And an eval cannot tell a typed lane's own output
  from a raw block, so a typed/raw "one home" assertion fires on itself —
  the leaf-value eval conflict is the only honest guard.

## Lag is idle time: prove a health verdict against an IDLE system before promoting it (2026-12-03, samber/do + health plan)

- **What happened.** The journal's health check failed a projection worker
  whose `Lag` exceeded 30 s. `WorkerState.Lag` in go-cqrs-lite
  projectionhost v4.7.2 is `time.Since(lastProcessedAt)`: the time since the
  LAST processed event, not a backlog. The check had only ever been read as a
  non-critical dashboard row, where the false warn was noise.
- **Why it hid.** Every test that exercised the check dispatched an event
  first. The verdict was true on a BUSY system and false on a quiet one, and
  a phone is quiet most of the time.
- **The near miss.** The review's P0 was to promote the existing check to
  `/healthz` as critical. The stack's `telephony-health` job pages on that
  503, so the promotion as written would have paged every phone that was
  quiet for 30 s. One live boot, one inbound message and a 32 s wait read
  `cqrs warn [infrastructure:cqrs.worker_lag] ... lag 32.2s` on a healthy
  system and stopped it.
- **The ruling.** A staleness signal must compare the worker's position with
  the journal's tail (a backlog), never with the clock alone. Until the
  library offers one, the leg gates on engine health plus `WorkerFailed`
  only. Prove every health verdict on an idle system, not only after
  activity; and read a metric's DEFINITION before thresholding it.
- **The related trim.** A probe cadence is load. The dashboard's batches
  turned a 1 s readiness check into one authenticated request per second
  against a third-party CRM; a healthy answer is now remembered for 10 s and
  failures never are, so the alarm costs at most 10 s of delay.

## Docs-health sweep lessons (2026-12-04/05)

The v11 docs-health sweep over the September-2026 corpus (record:
`docs/status/archived/2026-12-04_21-11_docs-health-v11-main-green-quota-killed-the-subagent-waves.md`; open state:
`docs/status/2026-12-05_21-40_docs-health-v11-september-closed-living-docs-refreshed.md`). Six lessons cost a day each; none is
obvious from the tools' own output.

- **Whole-line table strikes are destroyed by the formatter.** A
  `status-items` run over a TABLE row writes `~~| a | b |~~ verdict`, and
  the next `dprint fmt` pass drops the trailing cells and the verdict
  (106 rows on 2026-12-04; 42 of them sat on main at 11:55). Archive-bound
  tables are struck PER CELL, and every format run is guarded:
  `rg -c '^~~\|' <file>` must print nothing first. A formatter is a
  rewriter with no knowledge of markers: run the row gates on both sides
  of it.
- **`dprint fmt` with no file argument formats the whole project.** An
  empty `$(cat missing-list)` expansion ran it repo-wide on 2026-12-05
  while three annotators were mid-edit. Read a script's argument handling
  before invoking it, and never build a file list the shell can expand to
  nothing.
- **The hidden-bare row class.** A table row whose first cell is a struck
  EMPTY cell (`| ~~ ~~ | 1 | task |`) reads as resolved to every gate
  while carrying no verdict at all; 462 of them sat in the September
  corpus and only `check-rows --strict` sees them (as UNTOUCHED tables).
  The resolved shape is a row whose verdict sits in an unstruck LAST cell
  (classified PARTIAL): accept it, never strike the verdict cell. Verdicts
  for hidden rows go through a spec writer that keeps every cell.
- **A quota-aware fan-out.** One file per prompt, at most four writers at
  once, a cheap probe dispatch first. When the provider's five-hour limit
  hit mid-wave, 22 annotators died mid-edit (2026-12-04) and two more the
  next day; the passes that survived were the ones whose writes were
  atomic per file (spec, dry run, apply). Scratch belongs under
  `~/.cache`: the `/tmp` scratch vanished twice in one day.
- **The harvest gates bite in both directions.** An old report item counts
  as harvested while at least two of its distinctive tokens appear in the
  living docs. Rewording a TODO_LIST or ROADMAP line DROPS tokens, and
  adding common words on new lines pushes a token over the generic line
  (27 living lines): both flipped items on 2026-12-04/05 (71, then 84,
  then 72 unharvested). Measure the count before and after any living-doc
  edit, and pre-flight the FINAL line, provenance suffix included: a
  harvest date on 17 new rows crossed the bar by itself.
- **The commit daemon can hold every commit of a Go repo.** Its build
  gate runs `go build` in the service's own mount namespace; with the Go
  build cache on an automounted disk every cache write answered
  `read-only file system` (2026-12-04 22:58 into 2026-12-05, a 67-failure
  streak), so commits for this repo were deferred, not discarded. The
  project rule stands: stage and commit each verified task by explicit
  path, and never sweep another session's in-flight `go.sum` into it. The
  fix is host-side (restart the unit once the automount is up).
- **A green unit test over a dead receiver proves only its lambda.**
  `TestChatLoopsAreOneHealthLeg` drove a hand-written lane that returns an
  error, while the real receivers log "permanent; receiver stops" and
  return nil, so the supervisor never learned and the health leg shipped
  green over a dead chat loop; only a live boot (a real matrix receiver,
  `readyz` `warn`, `/healthz` 503 degraded) exposed it, and the app-level
  pin is `TestRejectedMatrixLaneFailsTheChatLoopsLeg`
  (`internal/app/chat_test.go`). A "health leg landed" claim is not done
  until a real boot shows the row flipping on a real failure — the lambda
  test is necessary, not sufficient (facts: the 19:20 report §a row f12
  and §d1,
  `docs/status/2026-12-04_19-20_health-followup-dead-chat-loop-health-gap-hashes-repaired-status.md`;
  assignment: the 21:59 report §f row 4,
  `docs/status/archived/2026-12-04_21-59_health-followup-resumed-red-main-healed-ci-green-two-reports-archived-status.md`).
- **A prefix-only `sed` left a half-placeholder vendor hash; the piped
  exit status hid it.** The re-pin commit `a904461e` ran
  `sed 's/sha256-AAAA/<hash>/'`, replaced only the matched prefix of the
  47-character placeholder and left the tail: `nix/packages.nix` line 190
  read `sha256-4yKw…HzFo=AAAAAAAA…` on main, and the "confirmation" was
  `nix build … | tail -5; echo rc=$?` — the exit status of `tail` —
  reported as a forced rebuild while a concurrent session's
  `nix develop` failed on the committed bytes; `385a9362` repaired it.
  Redirect the stage to a file, then echo `$?`, and read the committed
  diff, not the stat (the 21:10 report §d1 and §e, task §f row 3:
  `docs/status/archived/2026-12-04_21-10_cqrs-lint-triage-blank-hash-main-red-receiver-ladder-status.md`).
- **A ratchet was raised where a two-report drain sat 30 minutes away.**
  To turn the cadence gate green, `max_unarchived` went 69 → 71; the
  concurrent session archived two reports gates-first (`3457920c`) and
  walked the pin back down to 69 (`19b3219f`) — the shortcut the house
  rule warns about. Prefer the drain to the pin: ask "what is the
  smallest honest path" before touching `.docs-gates.json` (the 21:10
  report §d2, §d5 and §e, task §f row 4).
- **A status report left ungated in the working tree reddened main.**
  The 21:40 landing's report was written and the session cut; seven hours
  later another session's sweep commit `9192efc9` carried it into main
  with an escaped pipe that the strike-safety gate refuses, unformatted
  bytes, and a cadence count of 71 against the pin of 69; that session's
  next commit formatted it and its landing repaired the rest. A report is
  written, gated and committed in one breath — an ungated report left in
  the tree is a red main waiting for the next sweep (the 21:40 report
  §d8 and §e:
  `docs/status/2026-12-05_21-40_docs-health-v11-september-closed-living-docs-refreshed.md`).
- **The scratch formatter must be the gate's own version.** The sweep's
  scratch `dprint` copy had lost its nix store path to a garbage
  collection (every run exited 255 with no output) and the landing's
  first format check read the exit code of `tail`; an explicit exit code
  caught it, and the replacement binary was a copy of the host profile's
  0.64.3 while the repo's format gate runs 0.65.0 (`dprint --version` on
  the gate binary, verified 2026-12-06). A binary copied out of the nix
  store dies with the next garbage collection: copy it from a live store
  path at session start and prove `--version` before trusting a silent
  exit code (the 21:40 report §d9 and §e).

Seven lessons harvested from the September reports, kept here because
they are behaviour rules, not chronology:

- **Verify cited test files, not just cited claims** (2026-09-18
  call-recording investigation, lesson 2): when a report or review
  echoes a cited test file, open the file at the cited line before
  repeating the claim.
- **Lead with integration gaps** (same investigation, lesson 4): a
  capability that works in isolation but lacks its seam to the neighbour
  is a finding, not a footnote; put the gap at the top of the report.
- **After a Go floor bump, run the consuming stack's lock and build in
  the same session** (2026-09-19 self-health execution, item 2), or flag
  the stack as pending-verification in the report: a forced checklist
  item, not a judgment call.
- **Dry-run a parseable assertion locally before a VM or E2E cycle
  spends minutes on it** (2026-09-20 TODO-sweep session, improvement
  3): that session burned two VM runs, about two minutes each, on a
  `systemctl` property no unit has and an under-escaped grep pattern;
  a one-second local check of the pattern or the property catches the
  whole class.
- **Verify a harvested row against the tree before it enters
  TODO_LIST** (same session, improvement 5): the release.sh gaps row
  was already stale at harvest. A status report's proposal is a LEAD,
  not a fact: open the file or run the command it names, then write
  the row.
- **Close the turn against the user's numbered instructions**
  (2026-09-20 pareto-planning turn, improvement 2): that turn
  skipped the push, the chat tables and the closing message although
  each was asked for explicitly; before yielding, walk the user's
  numbered instructions and confirm every deliverable, the pushed
  state included (`git ls-remote`, never the push log).
- **Close a "why not X" answer with its decision fork** (2026-09-30
  go-cqrs-lite question session, improvement 3): the non-adoption
  answer was correct but stopped there, which costs one round-trip
  whenever the owner wanted a plan; end with the fork, curiosity or
  mandate, so the intent costs one word instead of a turn.

## A fake that echoes the decoder proves nothing: the phantom `old` key (2026-12-07)

- **What happened.** The stack's phone API has answered the voicemail
  summary as `{"new":N,"saved":M}` since its API was born (2026-09-17);
  webphone's decoder shipped `json:"old"` on 2026-09-18 and read the
  saved count as 0 for eleven weeks — "0 saved" against every real PBX.
- **Why every gate was blind.** All twelve files that model the summary
  (the Go test fakes, the browser E2E's `FakePhoneAPI`, the README
  examples) were hand-written FROM THE DECODER, so each echoed the
  wrong key and every test stayed green: the tests compared the decoder
  with itself.
- **The repair captures the wire instead of the decoder.** The decoder
  reads `saved`, and `TestPhoneAPIVoicemailWireContract` in
  `internal/pbx/client_test.go` pins it over the fixture
  `internal/pbx/testdata/phone_api_voicemail.json`, CAPTURED from the
  stack's summary, messages, read, unread and delete routes in
  `packages/telephony-operator/api.py`, bodies included, then
  mutation-checked by hand: re-keying the decoder to `old` fails.
- **The rule.** A fake of an external wire is captured from the wire,
  never written from the client's decoder; when a contract test and
  its fixture agree, prove the test can fail. The fixture is now the
  comparison the tree never had — the gap that left the stack's
  read/unread routes (up since 2026-09-24) uncalled ever since.
- **The optimistic-UI moral: a write is not done until the server
  confirms it.** The old `vmClearUnread` in `shell.js` dropped the row's
  unread styling on play and never told the PBX: the row looked read,
  every spec was green, and the message-waiting lamp stayed lit — the
  PBX still held the message as new, and the next idiomorph panel
  morph re-added the class from server truth. Read is now a CONFIRMED
  write (`POST /voicemail/read?uuid=…&read=1`): row styling and nav
  badge follow only a 2xx answer, one toast per page on failure.

## A registered extension is not an enabled one: eleven weeks of fake morphs (2026-12-07)

- **What happened.** Every live-update surface has declared
  `hx-swap="morph:innerHTML"` since 2026-09-18, but `hx-ext` on `.wp-root`
  named only `sse` while `/htmx-ext.js` served and registered `morph`;
  htmx 2 applies a `prefix:` swap style only when the extension is
  enabled on the element or an ancestor, so the style was unknown and
  every swap silently fell back to plain `innerHTML` — each
  nudge re-created the whole panel.
- **How it surfaced.** The read-state train's server nudge landed
  right at playback start; the browser E2E's "live recording plays"
  check went red, and a latch probe showed the audio element
  detached within 55 ms of `playing`. Stubbing one re-fetch at a
  time showed a SINGLE swap was fatal — idiomorph was never the
  suspect, the extension never ran; with `hx-ext="morph"` in the
  browser the audio survived two swaps and played to its end.
- **Why no gate saw it.** The served-bytes tests pinned the
  `hx-swap` literal and the stable ids, never the enable site, and
  the fallback is silent. Two of the train's findings (the unread
  class re-added after a nudge, the speed label reset) were marked
  "reasoned from the code, not verified in a browser" and described
  the right effect through the wrong mechanism.
- **The repair.** `hx-ext="sse, morph"` now sits on `.wp-root` in
  `layout.templ` AND in the island's `connectLiveUpdates` in
  `session.js` (it replaces the attribute at runtime for client-side
  sessions, so the server-side fix alone would have been stripped
  again), pinned by `TestEveryPrefixedSwapStyleHasItsExtensionEnabled`
  over the served page and the served JavaScript.
- **The rule.** A registered extension is not an enabled one: every
  prefixed swap style or trigger owes its `hx-ext` enable site, and
  that site owes a test. A claim about a DOM library's behaviour is
  a hypothesis until a browser has seen it — a timestamped latch
  probe settles in one run what reasoning cannot.

## Bug-rate halving plan, wave one lessons (2026-12-07/08)

- **A hand count is not a measurement.** The plan's first draft counted
  202 fix commits, 149 of them tooling, by reading `git log` output. The
  reproducible pipeline (`scripts/bug-census.sh`) answers 211 and 157 at
  the plan commit itself. Nothing broke, the targets never moved. But a
  number typed from reading carries no command, so nobody can re-run it
  or dispute it. Count with a script in the same step that records the
  number, even when the script looks throwaway.
- **A regenerated baseline accepts every clone in the tree.** The
  art-dupl regeneration that healed the red main also accepted the CRM
  session's in-flight clone pair (`19fd5c13`) without a ruling, because
  regeneration records what the tree holds and says nothing about what
  is deliberate. Regenerating a baseline is an adjudication, not a
  command: run it once, diff the group set old against new, rule every
  added group in `docs/dedup-registry.md`, then record. A worker is
  never handed the regenerate step on its own.
- **`cd X && VAR=value && cmd` does not export VAR.** In bash an
  assignment that follows `&&` is a plain assignment to a shell
  variable; only the prefix form `VAR=value cmd` puts it into the
  environment of `cmd`. The pre-push battery silently ran in place
  instead of in worktree mode because the pushed sha reached it that
  way. Prefix the command, or `export` in a statement of its own.

## A stable id is not a stable element: the tokenized recording URL (2026-12-10)

- **What happened.** On prod no voicemail could be heard in the
  browser. The owner pressed play eight times in fifteen seconds; the
  webphone journal shows every audio fetch followed within
  milliseconds by the voicemail panel re-fetch.
- **Why.** The stack's phone API signs each recording URL per
  message-list read (`audio_url` carries `?t=<hmac>&e=<expiry>`), so
  every panel re-render carries a DIFFERENT URL. The row's audio
  element survived the morph by id (the 2026-12-07 repair), and
  idiomorph then synced the new URL onto its `src` attribute. Setting
  a media element's `src` re-runs the load algorithm: `abort`,
  `emptied`, silence. The player's own read receipt fires the panel
  re-fetch, so the clip died about 20 ms after `playing`. The same
  morph may REMOVE `src` without stopping playback (measured in
  Chromium 158: `removeAttribute("src")` left the clip at t=0.39 s
  and running; `setAttribute("src", other)` restarted it).
- **Why no gate saw it.** The workflow E2E's "live recording plays"
  check passed since 2026-12-07 because its fake phone API returned a
  constant `audio_url`. The committed upstream wire fixture carried
  the token shape (`?t=tok&e=...`) all along; the browser fake did not
  echo the wire. The 2026-12-07 lesson ("a registered extension is
  not an enabled one") proved the audio element survives a swap that
  changes nothing about it.
- **The repair.** The served element carries `data-vm-src`, never
  `src`; the shell assigns `src` on first play and remembers what it
  loaded (a `WeakMap`, because the attribute is gone after the next
  morph); a failed load re-sources only from a URL it has not tried
  and nudges the panel so a fresher token arrives. Pinned three ways:
  the served-markup test rejects a src attribute on any audio element,
  two shell unit tests pin the load bookkeeping, and the E2E fake now
  mints the token per response (red on the old code, green on the new).
- **The rule.** A stateful node that a morph keeps by id must not
  carry, in server markup, an attribute whose value changes per
  render AND acts on the node when set. Render the varying value to a
  data attribute and let the script own the live one. And a fake owes
  the wire's VARIANCE, not only its shape: capture what varies per
  response (tokens, timestamps, ordering) and vary it.

## A robot that says "press 1" needs a key that sends it (2026-12-10)

- **What happened.** During the same session FreeSWITCH's voicemail
  asked for a `1` ("to listen to the recording press 1") and its
  journal shows no `1` arriving, while a later on-screen `*` did. The
  island sent DTMF from one door only, the on-screen keypad: the code
  comments promised that "keyboard-triggered tones flash too", but no
  key handler existed, so a digit typed on the physical keyboard did
  nothing. Whether the owner used the keyboard is inferred, not
  logged.
- **The repair.** `shortcuts.js` maps `0`-`9`, `*` and `#` to
  `sendDtmf` while the focused call is established, through the same
  typing and modifier gates as the letter keys; with no live call the
  keys stay the browser's. Both doors ask one predicate
  (`focusedCallIsUp`). Pinned by `shortcuts.test.mjs` (the INFO
  bodies, and the no-call pass-through) and the shortcut help row.
- **The rule.** When a server log proves a signal never left the
  browser, audit every input door a user would reasonably reach for
  before suspecting the wire. A comment that describes behaviour no
  code implements is a finding, not documentation.

## A wrong field name read as "the API is a no-op" (2026-12-16, audio-quality train)

- **What happened.** The first Chromium probe set
  `encodings[0].maxBitrateBps` through `RTCRtpSender.setParameters`,
  read `targetBitrate` unchanged, and the session wrote down
  "setParameters is a silent no-op for audio" — in the module header,
  the research draft and the handoff notes. `maxBitrateBps` is the
  native (Android/iOS) API's name; the web `RTCRtpEncodingParameters`
  field is `maxBitrate`. An unknown property on the encodings object is
  dropped without an error, so the probe measured its own typo. The
  research pass flagged the naming, the probe ran again with
  `maxBitrate`, and the budget moved to 64 000 on the spot.
- **What saved it.** The claim was written next to its measurement:
  re-running the probe with one word changed was a two-minute job, and
  a grep found every place that repeated the claim.
- **The rule.** A "the platform ignores this" verdict is only as good
  as proof that the platform SAW the request. After `setParameters`,
  read the value back from `getParameters()` — it came back MISSING,
  and that tell sat unread in the first run's own output. And when a
  measurement contradicts a published report that says the API works
  (`w3c/webrtc-extensions#117` spells the field `maxBitrate`), check
  the spelling before believing the no-op.
- **The train's second finding.** The quality panel printed "the first
  audio codec in the stats report" as THE codec. The report lists every
  codec the far end offered; the negotiated one hangs off the stream's
  `codecId`. A diagnostic that reads a plausible neighbouring field is
  worse than one that prints "—": it is believed.

## Living-doc prose outside TODO_LIST tips the DF bar too (2026-12-16, audio-quality train)

- **What happened.** The train's docs passed the TODO pre-flight
  (SAFE) and the battery still went red on `audit-all`: an ARCHIVED
  2026-09-19 status item ("tick the Part 8 verification checkboxes")
  read UNHARVESTED. `--explain-item` showed why: the item had never
  been matched by a real harvest, only by one ordinary word it shares
  with the living docs, and that word stood at 26 of the 27 living
  lines that make a token "generic". Five new CHANGELOG / FEATURES /
  AGENTS lines used it, and the item flipped. Its plan's checkboxes
  had been closed for three months — the finding was true and meant
  nothing.
- **The repair.** Reword the NEW lines (the word became "interval"),
  never the archived verdict; the gate answered FRESH with the plan
  untouched. The pre-flight cannot see this class: it judges TODO rows
  only.
- **The rule.** After a train's docs land, run
  `docs-gates freshness . --audit-all`. An OLD item reported with
  "only generic tokens matched" is this class: `--explain-item` names
  the token that turned generic, and the fix is a different word in the
  new lines.
- **The same hour, a second ceiling.** The durable-rule bullet took
  `AGENTS.md` from 159 942 to 162 782 bytes against a 160 000 ceiling
  with 58 bytes of headroom. The test's prescription is the carve: the
  evidence moves VERBATIM to `docs/evidence/`, the rule stays, and
  `scripts/agents-md-carve-check.sh <old-revision> --evidence
  docs/evidence` proves that no token of the old file was lost — run
  it against the last revision BEFORE the train, so a rewrite of the
  train's own text cannot hide behind it. The first attempt at the
  carve was caught by its own assertion: popping one line shifted the
  indices of every later target. The file has a SECOND ceiling the size
  test does not see: 220 lines (`go-structure-linter`, an error-level
  finding), so the new rule was appended to the telephony bullet instead
  of taking a line of its own.
- **A third finding, made by running the shipped module for real.** The
  panel's unit fixtures hand the PBX's receiver report
  (`remote-inbound-rtp`) to the very first poll. A real pair delivers
  it seconds later, and the window's first sample then lacked the
  counter: the out-loss rate read "—" for the whole window while every
  other rate was live. The probe that imports the real `ice.js` over a
  real `RTCPeerConnection` pair (stubs only for the island's DOM and
  session-table singletons) rendered the gap in one run. A fixture is
  regular; reality is late — give a fixture its irregularities on
  purpose (missing, late, restarted), and run the module over the real
  platform once before calling it verified.

## Branded IDs are structs, not strings — the emptiness check needs `.String()` (2026-12-17, dedup-extraction train)

- **What happened.** The scope-extraction tests wrote
  `sess.Extension != ""` against the session's branded `domain.Extension`
  — three compile errors in one train (note_scope_test's first draft,
  then transcript_scope_test). The brand IS a struct: go-branded-id's
  `ID[B, V] struct{ value V }`, embedded by `domain.Extension`
  (ids.go), so it is not comparable with an untyped string constant. The
  compiler caught all three at zero cost beyond a cycle, but the class
  kept reappearing because the session wire and every log line render the
  extension AS a string — the value reads like a string, the type is not
  one.
- **The rule.** Emptiness: `.String() != ""`. Value equality against a
  raw number: never `.String() == "1001"` — `String()` renders
  `"Brand:value"` — compare two branded values with `==` (struct
  equality) or parse at the door; the raw wire field keeps the raw form
  (the AGENTS.md strong-id ruling's JSON half).

## Three ceilings a feature train never measured (2026-12-18, call-log train)

- **What happened.** The call-log ingest train landed complete (docs,
  contracts, module checks) and pushed red: 11 new error codes without a
  registry regen, three pinned packages 7 to 55 lines past their depth
  ceiling, and `AGENTS.md` 3.4 KB over its size ceiling. The pre-push
  battery was green on that tree because its first gate filtered the
  arch package down to the registry test, and none of the three tests
  runs at commit time. The author's session fixed its own failing drill
  test within the hour; the voicemail session carried the regen, the
  pins and the carve.
- **The rule.** A train that adds a code, grows a pinned package or adds
  a rule to `AGENTS.md` runs the three pins before it pushes:
  `go test ./internal/arch/ -run
  'TestErrorCodeRegistryIsFresh|TestPackageDepthBudget|TestAgentsMdStaysReadable'`.
  That is the pre-push battery's first gate since 2026-12-19.

## A layer named first is the weakest layer (2026-12-19, rail train repair)

- **What happened.** The rail train moved every hand-written `app.css`
  rule into `@layer components` so Tailwind utilities could win over
  legacy CSS, and pushed. Browser journey J11 (the island's generic
  classes stay styled) went red: the island card computed a 0px border
  while the one rule that matched it declared `1px solid`. `app.css`
  loads before `tw.css`, so its `@layer components {` was the document's
  first naming of that layer, which made it the weakest layer: Tailwind's
  preflight (`@layer base`, `border: 0 solid` on every element) outranked
  it. The textual pins and the format gate were green throughout.
- **The rule.** A stylesheet that joins a cascade layer declares the
  layer ORDER itself, ahead of its first rule, whenever it loads before
  the stylesheet that usually declares it: `@layer theme, base,
  components, utilities;`. Probe the real page before designing a fix: a
  headless read of the computed style and the matching rules named the
  winning layer in one run, where reading the stylesheet found nothing
  wrong.

## A utility outranks every components-layer rule (2026-12-19, Google-Voice frame work)

- **What happened.** The layer fix above made Tailwind's classes win,
  and the first cascade audit over the screenshot matrix found what the
  new order had silently reversed: the settings definition list lost its
  single phone-width column (the hand-written mobile rule against the
  component's grid classes) and drove the page 68px sideways, and the
  empty states lost their start alignment. The restyles of adopted
  library components — their markup carries the library's own classes —
  had won by source order before the layering and now lost to any
  single class at all. No textual pin saw it; only the capture harness's
  overflow probe did, on the phone width.
- **The rule.** A layer order change reverses every "hand-written beats
  library" assumption at once. After moving rules into a layer, audit
  the REAL page per surface for declarations another rule now outranks
  (the lost-declaration probe recomputes the cascade for every element
  carrying a Tailwind class). A restyle of an adopted component moves to
  the replacement block at the end of `app.css` (the strongest layer,
  one specificity step above a single-class rule), never back to
  source-order luck. The audit is a permanent geometry pin
  (`JS_LOST_LEGACY_DECLARATIONS` in `scripts/ui-capture.py`, every
  surface), so the next migration cannot reintroduce the class.

## A scratch directory under /tmp is gone by morning (2026-12-20, frame build)

- **What happened.** One day's working evidence for the frame build
  lived under `/tmp`: the capture matrix, the before-binary built from
  the pre-change commit, the DOM probe scripts, the audit's JavaScript.
  The next afternoon the directory was gone and every artifact had to be
  created again from the repository.
- **The rule.** Working evidence lives under `~/.cache/<topic>/`
  (shots that must outlive the session go to the ignored `ui-shots/`
  directory); `/tmp` holds nothing that costs more than a minute to
  create again.

## The daemon defers a rename of a freshly written file (2026-12-22, docs sweep)

- **What happened.** The archive ritual moved
  `2026-11-11_14-45_auth-front-door-completion-snapshot.md` into
  `docs/status/archived/` four minutes after a subagent had written its
  last verdicts into it. The daemon logged `deletion guard: refusing to
  sweep deletions of recently-written or keep-listed files; commit
  deferred` on every retry and the move sat uncommitted for over half an
  hour. The six archives of the day before, each bannered seconds before
  its move, went straight through; why that shape passes the guard was
  not established (one shared event window is the likely reason).
- **The rule.** The guard blocks a working-tree deletion of a path whose
  write the daemon OBSERVED inside its window (default 30 minutes,
  `DeletionGuardWindow` in `pma-daemon/config/config.go`; no override in
  `/etc/projects-management-automation/service.yaml`). It vetoes the whole
  commit window for the repo and retries only on the NEXT file event, so
  a rename that follows a fresh write lands when some later edit arrives.
  After such a ritual, expect the wait or make one more real edit; never
  stage around the guard.

## One buildflow --fix can clobber sibling vendorHashes after a lock bump (2026-12-26, the nixpkgs-bump fallout train)

The daemon bumped flake.lock's nixpkgs input (23bf3288 → cdaea047) unverified;
the fallout arrived in three classes plus one self-inflicted wound:

- **nix-hash-fix clobbered the sibling pin.** One `buildflow --fix` run blanked
  BOTH `vendorHash` lines in nix/packages.nix and its refill passes wrote
  WEBPHONE's vendorHash (`Yu9vc…`) into the TEMPL pin — two dependency trees
  cannot share a vendor hash, so the templ source hash sat blank at HEAD for
  ~40 min with every intermediate daemon-committed (unpushed). BuildFlow's own
  multipackage/sibling/canary tests pass at HEAD, so the sequence evades its
  tests (filed upstream: LarsArtmann/BuildFlow#150, evidence = the webphone
  commit chain 9952939b→06237a18). The verify recipe (AGENTS.md): build BOTH
  FODs and grep both vendorHash lines for equality after any run whose
  summary names nix-hash-fix.
- **The nixpkgs bump's own fallout.** NixOS `documentation.enable` defaults
  on and drags sphinx-built python docs into every VM; sphinx 9.2.0 is broken
  upstream (python3.14-doc ships without `tools/static/search_scorer.js`), so
  the `webphone-oauth2` VM test red'd on a package webphone never asked for.
  Fix: `documentation.enable = false` in all three VM tests. Separately,
  `python312Packages.sphinx` now refuses EVALUATION outright on this nixpkgs
  (the problems-handler rejects the derivation) — that killed `pkgs.python312Packages.bandit`
  in the devshell, and with it `nix develop` and `nix flake check`; the
  top-level `pkgs.bandit` is the same 1.9.4 on python3.14 and evaluates.
  BuildFlow's lychee + pyupgrade provisioning shells evaluate that same
  refusing sphinx, so both are skip_steps'd with dated reopen triggers
  (.buildflow.yml; fleet-side provisioning issue: LarsArtmann/BuildFlow#151).
- **Starvation masquerading as gate failures.** The first full re-verify ran
  parallel to my own nix builds (load 96.65) and "failed" 5 steps — go-mod-parity,
  govulncheck, nix-build, nix-flake-check ("waiting for another Nix process") —
  all resource-starvation artifacts. No real gate was red. Run gates serially
  on a quiet machine; do not chase phantom reds under load.
