# The services.webphone.observability seam: the typed option front for
# the app's optional CQRS tracing + metrics (the 2026-12-02 library
# leverage train). Two independent switches, both off by default, so a
# deployment without the block renders the exact config it did before.
#
# Why a typed front: the app's `observability.otel.mode` is a CLOSED set
# ("off" | "stdout"; OTLP is not shipped yet), and the app refuses to
# boot on anything else. A boolean here means an operator cannot spell a
# mode the binary rejects — the raw lane stays available for the shape
# the app accepts verbatim.
{
  config,
  lib,
  ...
}:
let
  cfg = config.services.webphone;
in
{
  options.services.webphone.observability = {
    tracing = {
      enable = lib.mkEnableOption ''
        CQRS tracing: every command, event and publish operation on the
        journal records a span, exported to stderr in OTLP JSON (the
        unit's journal). No collector is configured yet.
      '';
    };

    metrics = {
      enable = lib.mkEnableOption ''
        CQRS metrics: the library's `cqrs_operation_*` families (labeled
        by operation kind, type and status only) join the `/metrics`
        exposition. Mind the metrics fencing warning — the families are
        aggregates, but they still ride the same endpoint.
      '';
    };
  };

  config = lib.mkIf cfg.enable {
    assertions = [
      {
        # One home per fact: the typed lane OWNS settings.observability
        # once either switch is on; a raw block of the same key is a
        # split brain (the textagent/oauth2 precedent).
        assertion =
          !(cfg.observability.tracing.enable || cfg.observability.metrics.enable)
          || !(cfg.settings ? observability);
        message = ''
          services.webphone.observability and settings.observability both
          set: the typed lane owns the observability block once either
          switch is on — drop the raw settings.observability.
        '';
      }
    ];

    services.webphone.settings.observability = lib.optionalAttrs (cfg.observability.tracing.enable || cfg.observability.metrics.enable) (
      lib.optionalAttrs cfg.observability.tracing.enable { otel.mode = "stdout"; }
      // lib.optionalAttrs cfg.observability.metrics.enable { prometheus.enable = true; }
    );
  };
}
