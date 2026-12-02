# Observability cases for the webphone-module check: the typed
# services.webphone.observability block renders the app's two switches,
# the zero config renders nothing, and the typed/raw overlap trips its
# named assertion.
{
  lib,
  pkgs,
  base,
}:
let
  inherit (base) moduleSet;

  evaluated = extra: lib.evalModules (moduleSet extra);
  failedAssertions = extra: lib.filter (a: !a.assertion) (evaluated extra).config.assertions;
in
[
  {
    name = "observability-zero-config";
    path = pkgs.writeText "observability-zero-config" (
      let
        c = (evaluated { }).config.services.webphone;
      in
      if !(c.settings ? observability) && failedAssertions { } == [ ] then
        "zero observability config renders no settings.observability block"
      else
        throw "webphone-module check: zero observability config grew a settings.observability block"
    );
  }
  {
    name = "observability-typed-render";
    path = pkgs.writeText "observability-typed-render" (
      let
        on = {
          observability = {
            tracing.enable = true;
            metrics.enable = true;
          };
        };
        c = (evaluated on).config.services.webphone;
        ok =
          c.settings.observability.otel.mode == "stdout"
          && c.settings.observability.prometheus.enable == true
          && failedAssertions on == [ ];
      in
      if ok then
        "typed observability renders otel.mode=stdout and prometheus.enable=true"
      else
        throw "webphone-module check: typed observability did not render the expected settings.observability shape"
    );
  }
  {
    name = "observability-typed-raw-conflict";
    path = pkgs.writeText "observability-typed-raw-conflict" (
      let
        extra = {
          observability.metrics.enable = true;
          settings.observability.prometheus.enable = true;
        };
        trips = lib.any (message: lib.hasInfix "typed lane owns" message) (
          map (a: a.message) (failedAssertions extra)
        );
      in
      if trips then
        "typed + raw observability trips the one-home assertion"
      else
        throw "webphone-module check: typed + raw observability did not trip the one-home assertion"
    );
  }
  {
    name = "observability-raw-lane";
    path = pkgs.writeText "observability-raw-lane" (
      let
        raw = {
          otel.mode = "stdout";
        };
        extra = {
          settings.observability = raw;
        };
        c = (evaluated extra).config.services.webphone;
      in
      if c.settings.observability == raw && failedAssertions extra == [ ] then
        "raw settings.observability passes through untouched when the typed lane is off"
      else
        throw "webphone-module check: the module fought an operator-declared raw settings.observability"
    );
  }
]
