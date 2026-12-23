# Calllog cases for the webphone-module check: the typed
# services.webphone.calllog block, every fail-closed assertion, the raw
# settings.calllog lane, and the typed/raw conflict. Mirrors the
# textagent case file (the typed-front pattern).
{
  lib,
  pkgs,
  base,
}:
let
  inherit (base) moduleSet;

  evaluated = extra: lib.evalModules (moduleSet extra);
  failedAssertions = extra: lib.filter (a: !a.assertion) (evaluated extra).config.assertions;

  # The calllog ingest lands on the CRM journal, so the valid calllog
  # shape rides the valid CRM typed front (from the crm case file;
  # caFile = null stays unrendered).
  validCRM = {
    crm = {
      enable = true;
      url = "https://crm.example.org";
      tokenFile = "/run/secrets/webphone-crm-token";
      caFile = null;
    };
  };

  # One complete calllog config: the typed knobs only (the token rides
  # the credential; CRM is on).
  validCalllog = validCRM // {
    calllog = {
      enable = true;
      device = "edge60";
      tokenFile = "/run/secrets/webphone-calllog-token";
    };
  };

  # Each half shape must trip exactly its NAMED assertion.
  halfShapes = {
    missing-device = {
      fragment = "must be lowercase letters, digits, dashes and underscores";
      extra = validCalllog // {
        calllog = {
          enable = true;
          tokenFile = "/run/secrets/webphone-calllog-token";
        };
      };
    };
    bad-device-name = {
      fragment = "must be lowercase letters, digits, dashes and underscores";
      extra = validCalllog // {
        calllog = validCalllog.calllog // {
          device = "Edge_60";
        };
      };
    };
    missing-token-file = {
      fragment = "tokenFile is required";
      extra = validCalllog // {
        calllog = {
          enable = true;
          device = "edge60";
        };
      };
    };
    leaked-secret-to-store = {
      fragment = "world-readable Nix store";
      extra = validCalllog // {
        calllog = validCalllog.calllog // {
          tokenFile = "/nix/store/fake-calllog-token";
        };
      };
    };
    knob-without-enable = {
      fragment = "set enable = true";
      extra = {
        calllog.device = "edge60";
      };
    };
    crm-seam-off = {
      fragment = "calllog needs the CRM seam";
      extra = builtins.removeAttrs validCalllog [ "crm" ];
    };
  };
in
[
  {
    # The happy path: the typed knobs render the app's calllog block
    # with the credential path, and the token routes through
    # LoadCredential. Zero failed assertions doubles as the
    # module-check-secrets pass for this lane: the rendered
    # calllog.token_file is the sanctioned file-form value, so
    # the inline-secret guard stays silent.
    name = "calllog-typed-render";
    path = pkgs.writeText "calllog-typed-render" (
      let
        ev = evaluated validCalllog;
        c = ev.config.services.webphone;
        unit = ev.config.systemd.services.webphone.serviceConfig;
        ok =
          c.settings.calllog.device == "edge60"
          && c.settings.calllog.token_file == "/run/credentials/webphone.service/webphone-calllog-token"
          && lib.elem "webphone-calllog-token:/run/secrets/webphone-calllog-token" (
            unit.LoadCredential or [ ]
          )
          && failedAssertions validCalllog == [ ];
      in
      if ok then
        "typed calllog renders the app block with the credential path and routes the token through LoadCredential"
      else
        throw "webphone-module check: typed calllog did not render the expected settings.calllog or LoadCredential shape"
    );
  }
  {
    # Every half shape trips its named assertion; the buildable shape
    # trips none. Pins the eval-time mirror of the app's boot validation.
    name = "calllog-fail-closed";
    path = pkgs.writeText "calllog-fail-closed" (
      let
        trips =
          variant:
          lib.any (message: lib.hasInfix variant.fragment message) (
            map (a: a.message) (failedAssertions variant.extra)
          );
        untriggered = lib.filter (name: !trips halfShapes.${name}) (lib.attrNames halfShapes);
        baseFailures = lib.length (failedAssertions { });
      in
      if untriggered == [ ] && baseFailures == 0 then
        "every half calllog shape trips its named assertion and the base eval stays clean"
      else
        throw "webphone-module check: calllog assertions mis-fire (untriggered: ${toString untriggered}, base failures: ${toString baseFailures})"
    );
  }
  {
    # The raw lane: settings.calllog without the typed block must pass
    # through untouched (no LoadCredential entry): the module must
    # never fight an operator-declared seam shape. A RAW token_file
    # stays sanctioned (file-form), so the eval stays clean.
    name = "calllog-raw-lane";
    path = pkgs.writeText "calllog-raw-lane" (
      let
        raw = {
          device = "edge60";
          token_file = "/run/secrets/webphone-calllog-token";
        };
        ev = evaluated {
          settings.calllog = raw;
        };
        c = ev.config.services.webphone;
        unit = ev.config.systemd.services.webphone.serviceConfig;
        ok =
          c.settings.calllog == raw
          && !(lib.any (entry: lib.hasInfix "calllog" entry) (unit.LoadCredential or [ ]))
          && failedAssertions { settings.calllog = raw; } == [ ];
      in
      if ok then
        "raw settings.calllog passes through untouched when the typed lane is off"
      else
        throw "webphone-module check: the raw settings.calllog lane was altered by the typed calllog wiring"
    );
  }
  {
    # Typed and raw for the same key is an eval CONFLICT (one home per
    # fact): the crm/oauth2 precedent. A silent winner would let the
    # operator believe the raw token path is live while the credential
    # copy is read (or the reverse).
    name = "calllog-typed-raw-conflict";
    path = pkgs.writeText "calllog-typed-raw-conflict" (
      let
        attempt =
          builtins.tryEval
            # Force the LEAF (attrset thunks stay WHNF-lazy and the
            # freeform conflict would never fire: the textagent case
            # selects its leaf for the same reason).
            (evaluated (
              validCalllog
              // {
                # The raw lane is the operator-declared FLAT seam shape:
                # both leaves as strings, the crm.url / crm.token_file
                # precedent (the freeform JSON type only conflicts on
                # differing leaves, so both are planted).
                settings.calllog.device = "raw-device";
                settings.calllog.token_file = "/run/secrets/webphone-calllog-token";
              }
            )).config.services.webphone.settings.calllog.device;
      in
      if !attempt.success then
        "typed + raw settings.calllog is an eval conflict (one home per fact)"
      else
        throw "webphone-module check: the raw settings.calllog.device silently won over the typed lane (got ${toString attempt.value})"
    );
  }
]
