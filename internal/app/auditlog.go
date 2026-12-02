package app

import (
	"log/slog"

	auditlog "github.com/larsartmann/samber-do-auditlog"
	"github.com/samber/do/v2"
)

// auditEventCap bounds the plugin's in-memory event log so a long-lived
// process can never grow it without limit.
const auditEventCap = 4096

// newInjector builds the composition root's container with the DI audit
// plugin hooked in. The plugin is OFF unless DO_AUDITLOG_ENABLED says
// otherwise (its zero-value contract): off, its hooks are no-ops and
// nothing is recorded; on, every container registration, invocation and
// shutdown lands in the journal as a debug line, and a failed one as a
// warning.
func newInjector(log *slog.Logger) (*do.RootScope, error) {
	plugin, err := auditlog.New(auditlog.Config{
		ContainerID: "webphone",
		MaxEvents:   auditEventCap,
		OnEvent: func(event auditlog.Event) {
			attrs := []any{
				"event", event.EventType,
				"phase", event.Phase,
				"service", event.ServiceName,
			}
			if event.DurationMs != nil {
				attrs = append(attrs, "duration_ms", *event.DurationMs)
			}
			if event.HasError() {
				attrs = append(attrs, "error", *event.Error)
				log.Warn("di container event failed", attrs...)
				return
			}
			if event.IsAfter() {
				log.Debug("di container event", attrs...)
			}
		},
	})
	if err != nil {
		return nil, wrapf("build di audit plugin: %w", err)
	}
	return do.NewWithOpts(plugin.Opts()), nil
}
