package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/samber/do/v2"
)

// hangingChecker is a service whose health check never answers until the
// test releases it — the shape of a ping wedged on a dead dependency.
type hangingChecker struct {
	release <-chan struct{}
}

func (h hangingChecker) HealthCheck(ctx context.Context) error {
	select {
	case <-h.release:
		return nil
	case <-ctx.Done():
		// A real check honours its context; this one deliberately does
		// not, so the CONTAINER's bound is what the test measures.
		<-h.release
		return nil
	}
}

// TestInjectorHealthIsBounded pins the injector-path timeout: one hung
// service health check cannot wedge a probe batch (the dashboard's
// cards, /livez, /startupz) — the container answers the timeout error
// within healthCheckTimeout and the batch moves on.
func TestInjectorHealthIsBounded(t *testing.T) {
	injector, _, err := newInjector(discardLogger())
	if err != nil {
		t.Fatalf("newInjector: %v", err)
	}
	t.Cleanup(func() { _ = injector.Shutdown() })
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	do.ProvideValue(injector, hangingChecker{release: release})

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	start := time.Now()
	results := injector.HealthCheckWithContext(ctx)
	elapsed := time.Since(start)

	if len(results) != 1 {
		t.Fatalf("health results = %v, want exactly the one hung service", results)
	}
	for name, err := range results {
		if !errors.Is(err, do.ErrHealthCheckTimeout) {
			t.Errorf("hung check %q answered %v, want ErrHealthCheckTimeout", name, err)
		}
	}
	if elapsed > 3*time.Second {
		t.Errorf("a hung health check held the batch for %s, want the 2s bound", elapsed)
	}
	if elapsed < healthCheckTimeout-100*time.Millisecond {
		t.Errorf("the batch answered after %s, before the bound elapsed: the check did not hang", elapsed)
	}
}

// TestNewHandsTheProbeItsRecorder pins the WIRE at the construction
// site: the probe a real New builds journals its health batches through
// the DI audit plugin, exactly when that plugin is on. (The plugin
// hand-off itself is pinned by TestHealthRecorderIsTheAuditPlugin;
// this is the line that proves New passes it: a compiling mutant that
// hands the probe a no-op recorder fails this test.)
func TestNewHandsTheProbeItsRecorder(t *testing.T) {
	for _, on := range []string{"1", ""} {
		t.Setenv("DO_AUDITLOG_ENABLED", on)
		buf, log := journal()
		app, err := New(testConfig(t, false), log)
		if err != nil {
			t.Fatalf("enabled=%q: New: %v", on, err)
		}
		t.Cleanup(func() { _ = app.Shutdown() })
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = app.Probe.Evaluate(ctx)
		journaled := strings.Contains(buf.String(), "event=health_check")
		if journaled != (on == "1") {
			t.Fatalf("enabled=%q: health_check journaled by the built probe=%v\n%s", on, journaled, buf.String())
		}
	}
}
