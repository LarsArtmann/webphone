# Shared evaluation for the webphone-module check: the NixOS
# caddy/systemd/users stand-in module, the base eval, and the derived
# config handles the case modules read. Split out of module-check.nix
# so that file plus the csrf/backup case files each stay focused
# (nix-review monolith guideline: files under ~300 lines).
{
  lib,
  pkgs,
  self',
}:
let
  # The stand-ins shared by the base evaluation and every variant
  # below. freeformType accepts any further top-level config key the
  # module writes, so a new option path never silently breaks the
  # check; the declared options below keep explicit types + defaults
  # for the paths the assertions read.
  moduleSet = extra: {
    modules = [
      { _module.args.pkgs = pkgs; }
      {
        freeformType = lib.types.attrsOf lib.types.anything;
        options = {
          services.caddy = {
            enable = lib.mkOption {
              type = lib.types.bool;
              default = false;
            };
            virtualHosts = lib.mkOption { type = lib.types.attrsOf lib.types.anything; };
          };
          # `anything` with ONE refinement: multiple LIST definitions
          # CONCATENATE (real NixOS list options merge that way), so
          # TWO typed seams can ride one unit's LoadCredential — plain
          # `anything` falls back to mergeEqualOption on the two lists
          # and refuses a deployment shape real NixOS accepts. Attrsets
          # recurse with the same refinement; everything else keeps
          # anything's semantics, and an undefined leaf stays ABSENT
          # (`unit ? LoadCredential` false), which the raw-lane cases pin.
          systemd.services =
            let
              unitType = lib.types.anything // {
                merge =
                  loc: defs:
                  let
                    values = map (def: def.value) defs;
                  in
                  if lib.all builtins.isList values then
                    lib.concatLists values
                  else if lib.all builtins.isAttrs values then
                    (lib.types.attrsOf unitType).merge loc defs
                  else
                    lib.types.anything.merge loc defs;
              };
            in
            lib.mkOption { type = lib.types.attrsOf unitType; };
          # The backup timer writes systemd.timers; the stand-in
          # must accept it like services.
          systemd.timers = lib.mkOption { type = lib.types.attrsOf lib.types.anything; };
          users.users = lib.mkOption { type = lib.types.attrsOf lib.types.anything; };
          users.groups = lib.mkOption { type = lib.types.attrsOf lib.types.anything; };
          # NixOS's modules.nix normally provides this.
          assertions = lib.mkOption {
            type = lib.types.listOf lib.types.anything;
            default = [ ];
          };
          # Same: the eval-time warning channel the metrics-fencing case reads.
          warnings = lib.mkOption {
            type = lib.types.listOf lib.types.str;
            default = [ ];
          };
        };
      }
    ]
    ++ [
      (import ../package/nixos-module.nix)
      {
        # recursiveUpdate, not `//`: extras like the HSTS variant nest
        # deeper (services.webphone.caddy.hsts) and a shallow merge
        # would drop the base attrs.
        services.webphone = lib.recursiveUpdate {
          enable = true;
          package = self'.packages.webphone;
          caddy.enable = true;
          caddy.hostName = "phone.example.org";
          settings.sip_domain = "pbx.example.org";
        } extra;
      }
    ];
  };

  evaluated = lib.evalModules (moduleSet { });
in
{
  inherit moduleSet evaluated;
  cfg = evaluated.config.services.webphone;
  vhost = evaluated.config.services.caddy.virtualHosts."phone.example.org";
}
