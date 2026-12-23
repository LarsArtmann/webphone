# The services.webphone.calllog seam, end to end: the typed option
# front for the app's FLAT `calllog.device` + `calllog.token_file`
# config (the crm.url / crm.token_file precedent; `calllog.token` is
# never rendered by the module: the credential file is the only token
# form, and the app refuses `token` and `token_file` set together).
# The seam is the phone call-log ingest: the Android call-log sync app
# on the owner's phone posts its unsynced call rows to POST
# /hooks/calllog, and every row naming a CRM contact becomes one call
# on that contact's journal in the CRM. Mirrors textagent.nix (the
# typed-front pattern, 2026-11-15).
#
# Why a typed front: the app fails closed at BOOT on half a calllog
# config (device without token file or the reverse), the seam needs the
# CRM journal to land on (no CRM, no journal), and the device token must
# never sit in the world-readable config JSON or the Nix store. All
# three facts surface at EVAL time here: an incomplete, CRM-less or
# leaky calllog config fails `nixos-rebuild` with a legible message,
# never a silent dark seam. With the seam off the route answers 404.
{
  config,
  lib,
  ...
}:
let
  cfg = config.services.webphone;

  # Same credential doctrine as crm.nix/textagent.nix: systemd copies
  # the operator's file into the unit's private credential directory at
  # start, and the app reads that copy.
  calllogCredentialName = "webphone-calllog-token";
  calllogTokenPath = "/run/credentials/webphone.service/${calllogCredentialName}";

  # The app's own device-name shape: lowercase letters, digits, dashes
  # and underscores, must start with a letter or digit, at most 32
  # characters (the Go regexp ^[a-z0-9][a-z0-9_-]{0,31}$).
  # builtins.match anchors implicitly.
  validDeviceName = name: builtins.match "[a-z0-9][a-z0-9_-]{0,31}" (toString name) != null;
in
{
  options.services.webphone.calllog = {
    enable = lib.mkEnableOption ''
      the phone call-log ingest: the Android call-log sync app on the
      owner's phone posts its unsynced call rows to POST /hooks/calllog,
      and every row naming a CRM contact becomes one call on that
      contact's journal in the CRM. With it off the route answers 404.
    '';

    device = lib.mkOption {
      type = lib.types.nullOr lib.types.str;
      default = null;
      example = "edge60";
      description = ''
        The device name: it labels the phone in the CRM journal.
        Lowercase letters, digits, dashes and underscores; must start
        with a letter or digit; at most 32 characters. Required when
        `enable` is set. Rename it after a factory reset of the phone
        (the row ids restart).
      '';
    };

    tokenFile = lib.mkOption {
      type = lib.types.nullOr lib.types.str;
      default = null;
      example = "/run/secrets/webphone-calllog-token";
      description = ''
        HOST path of the device token file (single line; trailing
        whitespace trimmed). Required when `enable` is set.

        The module hands this file to systemd as a credential
        (`LoadCredential`): systemd copies it into the unit's private
        credential directory at every unit start (mode 0440, owned by
        the service user), so the app reads the copy and never the host
        path in place: a missing source file fails the UNIT START
        instead of the first ingest.

        Rotation: systemd snapshots the file at unit start, so after
        rotating the token run `systemctl restart webphone`.

        Declared as a STRING, never a Nix `path`: a path value would be
        copied into the world-readable Nix store and publish the token
        to every user on the machine.
      '';
    };
  };

  config = lib.mkIf cfg.enable {
    # Eval-time mirror of the app's fail-closed calllog validation: an
    # enabled-but-half config must fail `nixos-rebuild`, never boot a
    # dark seam the operator believes is on. The store-leak half of the
    # guard lives in nixos-module.nix (the shared secretFilePaths list)
    # like every typed secret.
    assertions =
      lib.optionals cfg.calllog.enable [
        {
          assertion = cfg.calllog.device != null && validDeviceName cfg.calllog.device;
          message = ''
            services.webphone.calllog.device
            must be lowercase letters, digits, dashes and underscores
            (starts with a letter or digit, at most 32 characters; got ${
              if cfg.calllog.device == null then "unset" else cfg.calllog.device
            }): it labels the phone in the CRM journal, and the app
            refuses to boot without it.
          '';
        }
        {
          assertion = cfg.calllog.tokenFile != null;
          message = ''
            services.webphone.calllog.tokenFile is required when
            enable = true: the app refuses to boot a name without a
            token file, and the token never lives in the world-readable
            config JSON or the Nix store; point it at the runtime file.
          '';
        }
        {
          assertion = cfg.crm.enable || (cfg.settings.crm.url or "") != "";
          message = ''
            calllog needs the CRM seam: every ingested row becomes a
            call on a CRM contact's journal, so enable
            services.webphone.crm (or set settings.crm.url) before
            enabling the calllog ingest.
          '';
        }
      ]
      ++ lib.optionals (!cfg.calllog.enable) [
        {
          assertion = cfg.calllog.device == null && cfg.calllog.tokenFile == null;
          message = ''
            services.webphone.calllog: set enable = true: device or
            tokenFile without enable would silently do nothing.
          '';
        }
      ];
    # PLAIN definitions, deliberately: a raw settings.calllog.* of the
    # same key makes the eval fail with a conflict (one home per fact),
    # and when the typed lane is OFF this block is absent entirely: the
    # raw lane stays untouched.
    services.webphone.settings.calllog = lib.mkIf cfg.calllog.enable {
      device = cfg.calllog.device;
      token_file = calllogTokenPath;
    };

    systemd.services.webphone.serviceConfig.LoadCredential = lib.mkIf cfg.calllog.enable [
      "${calllogCredentialName}:${cfg.calllog.tokenFile}"
    ];
  };
}
