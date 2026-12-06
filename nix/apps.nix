# The runtime-closure vulnerability scan: `nix run .#vulnix` (repo
# root, network required for the advisory DB). Networked by nature,
# so it is an app, not a flake check.
{
  perSystem =
    {
      lib,
      pkgs,
      self',
      ...
    }:
    {
      # Scans ONLY the runtime closure — the build closure (bootstrap
      # toolchains, gcc, zlib) never deploys and drowns the signal.
      #
      # Triage built in (the documented manual procedure, automated):
      # NVD range-matches distro-patched versions (every glibc CVE
      # against 2.42-84), so a finding only counts when the CVE id is
      # NOT present in the LOCKED nixpkgs rev's patch set for the
      # flagged package. All-glibc + all-patched → exit 0 with a
      # TRIAGED banner; anything else fails the train.
      apps = {
        vulnix =
          let
            script = pkgs.writeShellApplication {
              name = "webphone-vulnix";
              runtimeInputs = [
                pkgs.nix
                pkgs.vulnix
                pkgs.jq
                pkgs.coreutils
                self'.packages.webphone-vulnix-triage
              ];
              text = ''
                # Cwd guard: the triage below reads flake.lock from the
                # current directory; run from anywhere else it dies with a
                # jq parse error instead of an actionable message.
                if [ ! -f flake.lock ]; then
                  echo "webphone-vulnix: no flake.lock in $(pwd) — run from the webphone repo root" >&2
                  exit 1
                fi
                out=$(nix build --no-link --print-out-paths .#webphone)
                echo "webphone-vulnix: scanning the runtime closure of $out ($(nix-store -qR "$out" | wc -l) derivations)"
                # --closure: runtime dependencies ONLY. Without it vulnix
                # closes over BUILD inputs (bootstrap toolchains, gcc,
                # binutils) and drowns the signal.
                scan=$(vulnix --closure "$out" 2>&1) && {
                  echo "$scan"
                  echo "webphone-vulnix: no known advisories in the runtime closure"
                  exit 0
                }
                echo "$scan"
                rev=$(jq -r '.nodes.nixpkgs.locked.rev' flake.lock)
                patches=$(nix eval "github:NixOS/nixpkgs/$rev#glibc.patches" --json | jq -r '.[]')
                scan_file=$(mktemp)
                patches_file=$(mktemp)
                trap 'rm -f "$scan_file" "$patches_file"' EXIT
                printf '%s\n' "$scan" > "$scan_file"
                printf '%s\n' "$patches" > "$patches_file"
                # Verdict logic lives in the shared CLI so the fixture
                # check (checks.vulnix-triage) exercises the same code.
                webphone-vulnix-triage "$scan_file" "$patches_file" "$rev"
              '';
            };
          in
          {
            type = "app";
            program = lib.getExe script;
            meta.description =
              "Scan the webphone runtime closure for known CVEs; findings already "
              + "patched in the locked nixpkgs rev are triaged, not failed.";
          };

        # The prod UI-tracking loop as ONE command: `nix run .#ui-track -- \
        #   --base-url https://host --track` (creds in
        #   WEBPHONE_CAPTURE_EXTENSION / WEBPHONE_CAPTURE_PASSWORD). Carries
        #   the whole capture env (chromium + chromedriver + selenium +
        #   pillow) — no nested `nix shell` dance. The harness script is
        #   copied from THIS flake's source tree into the store, so the app
        #   always rides the committed instrument.
        ui-track =
          let
            captureEnv = pkgs.python3.withPackages (ps: [
              ps.selenium
              ps.pillow
            ]);
            captureScript = pkgs.runCommand "ui-capture.py" { } "cp ${../scripts/ui-capture.py} $out";
            script = pkgs.writeShellApplication {
              name = "webphone-ui-track";
              runtimeInputs = [
                pkgs.chromium
                pkgs.chromedriver
                captureEnv
              ];
              checkPhase = ""; # the text is a plain exec; shellcheck adds no value here
              text = ''
                exec ${captureEnv}/bin/python3 ${captureScript} "$@"
              '';
            };
          in
          {
            type = "app";
            program = lib.getExe script;
            meta.description =
              "Run the prod UI-tracking capture loop (chromium + chromedriver + "
              + "selenium + pillow) against a live deployment.";
          };

        # The browser WORKFLOW E2E as ONE command: `nix run .#workflow-e2e -- \
        #   --bin ./result/bin/webphone` (--self-test needs no browser). Same
        # env idea as ui-track, minus pillow: chromium + chromedriver +
        # selenium all come from THIS flake's locked nixpkgs, so one pin decides
        # the driver, the browser and the client library together.
        #
        # WHY IT EXISTS (2026-12-05): CI drove the script through the PYSEL
        # dance — the selenium env from the flake's nixpkgs but chromium and
        # chromedriver from `nixpkgs#…` (the FLOATING registry nixpkgs). Two
        # nixpkgs revisions per run, fetched each time, and a browser driver
        # could change under a commit that changed no input.
        workflow-e2e =
          let
            e2eEnv = pkgs.python3.withPackages (ps: [ ps.selenium ]);
            e2eScript = pkgs.runCommand "workflow-e2e.py" { } "cp ${../scripts/workflow-e2e.py} $out";
            script = pkgs.writeShellApplication {
              name = "webphone-workflow-e2e";
              runtimeInputs = [
                pkgs.chromium
                pkgs.chromedriver
                e2eEnv
              ];
              checkPhase = ""; # the text is a plain exec; shellcheck adds no value here
              text = ''
                exec ${e2eEnv}/bin/python3 ${e2eScript} "$@"
              '';
            };
          in
          {
            type = "app";
            program = lib.getExe script;
            meta.description =
              "Run the browser workflow E2E journeys (chromium + chromedriver + "
              + "selenium) against a webphone binary.";
          };
      };
    };
}
