package app

import (
	"log/slog"
	"time"

	auditlog "github.com/larsartmann/samber-do-auditlog"
	"github.com/samber/do/v2"
)

// auditEventCap bounds the plugin's in-memory event log so a long-lived
// process can never grow it without limit.
const auditEventCap = 4096

// healthCheckTimeout bounds ONE service's health check on the injector
// path, a sibling of the server's /healthz check timeout. Known cost,
// written where it is chosen: a check that ignores its context leaves
// one goroutine parked until it returns.
const healthCheckTimeout = 2 * time.Second

// newInjector builds the composition root's container with the DI audit
// plugin hooked in. The plugin is OFF unless DO_AUDITLOG_ENABLED says
// otherwise (its zero-value contract): off, its hooks are no-ops; on,
// every container registration, invocation, health check and shutdown
// lands in the journal as a debug line, a failed one as a warning. The
// returned plugin is the probe's health recorder (WithHealthRecorder).
func newInjector(log *slog.Logger) (*do.RootScope, *auditlog.Plugin, error) {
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
		return nil, nil, wrapf("build di audit plugin: %w", err)
	}
	opts := plugin.Opts()
	opts.HealthCheckTimeout = healthCheckTimeout
	injector := do.NewWithOpts(opts)
	// The plugin doubles as the probe's health recorder: on, every
	// health batch lands in the DI audit journal; off, pass-through.
	return injector, plugin, nil
}
