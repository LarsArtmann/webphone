package app

import (
	"context"
	"io"
	"log/slog"
	"os"

	"github.com/larsartmann/go-cqrs-lite/middleware/v4"
	cqrsotel "github.com/larsartmann/go-cqrs-lite/otel/v4"
	cqrsprom "github.com/larsartmann/go-cqrs-lite/prometheus/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/common/expfmt"

	"github.com/larsartmann/webphone/internal/config"
)

// observabilityComponent names the service on every span and metric
// resource.
const observabilityComponent = "webphone"

// observabilitySeam is the CQRS-path tracing + metrics seam: ONE tracer
// provider, ONE meter provider (the Prometheus exporter is its reader),
// and the middleware bundle that records command, event and query
// operations. Built OUTSIDE the injector, nil when the config is off.
type observabilitySeam struct {
	traces   *cqrsotel.Provider
	registry *prometheus.Registry
	metrics  *cqrsprom.Provider
	bundle   *middleware.OTelBundle
}

// buildObservability boots the providers the config names. Off = a true
// nil (the typed-nil lesson): no provider, no global registration, a
// byte-identical /metrics. The providers are never registered globally:
// the bundle receives them explicitly, so the dashboard and any library
// peer keep their own OTel usage untouched.
func buildObservability(cfg config.Observability, log *slog.Logger) (*observabilitySeam, error) {
	if !cfg.On() {
		return nil, nil
	}
	traceOpts := []cqrsotel.SetupOption{
		cqrsotel.WithoutGlobalRegistration(),
		cqrsotel.WithService(observabilityComponent, "", ""),
	}
	if cfg.TracingOn() {
		traceOpts = append(traceOpts, cqrsotel.WithStdoutExporter(os.Stderr))
		log.Info("cqrs tracing seam on", "mode", config.OtelModeStdout, "note", "spans export to stderr")
	}
	traces, err := cqrsotel.Setup(traceOpts...)
	if err != nil {
		return nil, errorfamily.WrapInfrastructuref(err, "cqrs.otel_setup", "build the tracer provider")
	}
	var (
		metrics  *cqrsprom.Provider
		registry *prometheus.Registry
	)
	if cfg.MetricsOn() {
		registry = prometheus.NewRegistry()
		metrics, err = cqrsprom.Setup(
			cqrsprom.WithRegistry(registry),
			cqrsprom.WithViews(cqrsotel.NewCQRSViews()...),
		)
		if err != nil {
			// Best-effort cleanup: the setup error owns reporting.
			//cqrs-lint:ignore(C023) deliberate cleanup idiom: the primary error owns reporting
			_ = traces.Shutdown(context.Background())
			return nil, errorfamily.WrapInfrastructuref(err, "cqrs.prometheus_setup", "build the metrics provider")
		}
		log.Info("cqrs metrics seam on", "note", "CQRS families join /metrics")
	}

	tracer := traces.AsTracerProvider().Tracer(observabilityComponent)
	meter := traces.AsMeterProvider().Meter(observabilityComponent)
	if metrics != nil {
		meter = metrics.AsMeterProvider().Meter(observabilityComponent)
	}
	bundle, err := middleware.NewOTelBundle(tracer, meter)
	if err != nil {
		seam := &observabilitySeam{traces: traces, registry: registry, metrics: metrics}
		// Best-effort cleanup: the bundle error owns reporting.
		//cqrs-lint:ignore(C023) deliberate cleanup idiom: the primary error owns reporting
		_ = seam.Shutdown(context.Background())
		return nil, errorfamily.WrapInfrastructuref(err, "cqrs.otel_bundle", "build the CQRS middleware bundle")
	}
	return &observabilitySeam{traces: traces, registry: registry, metrics: metrics, bundle: bundle}, nil
}

// install wires the bundle onto a booted system: command middleware on
// the dispatcher (outermost — spans wrap the resilience chain), event
// middleware on the bus handlers and the publish path.
func (o *observabilitySeam) install(sys *system.System) error {
	sys.UseCommandMiddleware(o.bundle.Command()...)
	if err := sys.Bus().Use(o.bundle.Event()...); err != nil {
		return errorfamily.WrapInfrastructuref(err, "cqrs.otel_bus", "install the event tracing middleware")
	}
	if err := sys.Bus().UsePublish(o.bundle.Publish()...); err != nil {
		return errorfamily.WrapInfrastructuref(err, "cqrs.otel_bus", "install the publish tracing middleware")
	}
	return nil
}

// AppendMetrics appends the CQRS families to the /metrics exposition in
// Prometheus text format; it is the platform.MetricsAppender contract.
// The seam's families carry the
// operation's kind, command/event/query TYPE and status labels only
// (plus the OTel scope and bucket le) — never a stream id, an owner or
// a path; the app test pins that vocabulary.
func (o *observabilitySeam) AppendMetrics(w io.Writer) error {
	if o == nil || o.registry == nil {
		return nil
	}
	families, err := o.registry.Gather()
	if err != nil {
		return errorfamily.WrapInfrastructuref(err, "cqrs.metrics_gather", "gather the CQRS metric families")
	}
	encoder := expfmt.NewEncoder(w, expfmt.NewFormat(expfmt.TypeTextPlain))
	for _, family := range families {
		if err := encoder.Encode(family); err != nil {
			return errorfamily.WrapInfrastructuref(err, "cqrs.metrics_encode", "encode the %s family", family.GetName())
		}
	}
	return nil
}

// Shutdown flushes the providers (traces last: a late span still lands).
func (o *observabilitySeam) Shutdown(ctx context.Context) error {
	if o == nil {
		return nil
	}
	err := o.metrics.Shutdown(ctx)
	if traceErr := o.traces.Shutdown(ctx); traceErr != nil && err == nil {
		err = traceErr
	}
	return err
}
