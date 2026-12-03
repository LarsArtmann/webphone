package app

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/system/v4"
	"github.com/larsartmann/go-health"
	"github.com/larsartmann/webphone/internal/config"
	"github.com/samber/do/v2"
)

// journal captures one build's DI audit lines.
func journal() (*bytes.Buffer, *slog.Logger) {
	var buf bytes.Buffer
	return &buf, slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

// countOpenFDs is the process's descriptor count; a handle a failed
// build leaked shows up as a count that never comes back down.
func countOpenFDs(t testing.TB) int {
	t.Helper()
	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Skipf("no descriptor inventory here: %v", err)
	}
	return len(entries)
}

// TestNewFailureShutsThePartialContainer pins the failed-build defer
// (DO-2 for construction): a boot that dies after a service was
// constructed still cascades its shutdown, and the audit journal says
// so when the plugin is on.
func TestNewFailureShutsThePartialContainer(t *testing.T) {
	t.Setenv("DO_AUDITLOG_ENABLED", "1")
	buf, log := journal()
	cfg := testConfig(t, false)
	// A DIRECTORY where system.db must be a file: the build gets as far
	// as the opened webphone handle, then dies composing the journal.
	if err := os.Mkdir(filepath.Join(cfg.DataDir, "system.db"), 0o750); err != nil {
		t.Fatal(err)
	}
	app, err := New(cfg, log)
	if err == nil {
		_ = app.Shutdown() // the test already failed; release the boot
		t.Fatal("New succeeded over a directory named system.db")
	}
	out := buf.String()
	if !strings.Contains(out, "event=shutdown") {
		t.Fatalf("no shutdown event journaled:\n%s", out)
	}
	if !strings.Contains(out, "service=sqlite") {
		t.Fatalf("the opened sqlite handle was not shut down:\n%s", out)
	}
}

// TestNewFailureShutsThePartialContainerSilentWhenOff: the same failure
// with the plugin off writes no DI journal line (zero-value contract).
func TestNewFailureShutsThePartialContainerSilentWhenOff(t *testing.T) {
	t.Setenv("DO_AUDITLOG_ENABLED", "")
	buf, log := journal()
	cfg := testConfig(t, false)
	if err := os.Mkdir(filepath.Join(cfg.DataDir, "system.db"), 0o750); err != nil {
		t.Fatal(err)
	}
	if _, err := New(cfg, log); err == nil {
		t.Fatal("New succeeded over a directory named system.db")
	}
	if strings.Contains(buf.String(), "di container event") {
		t.Fatalf("plugin off still journaled:\n%s", buf.String())
	}
}

// TestCqrsFailureReleasesItsHandles pins the fail closure: a failure
// AFTER the system composed closes the system and the dead-letter
// handle, so a retry loop in one process never accumulates descriptors.
func TestCqrsFailureReleasesItsHandles(t *testing.T) {
	cfg := testConfig(t, false)
	// Warm the driver and pool once so the baseline excludes one-time
	// opens (the sqlite driver registers lazily).
	if _, err := newCqrs(cfg, discardLogger(), testDomainForDispatch()); err != nil {
		t.Fatalf("warm-up build: %v", err)
	}
	boom := errors.New("composed, then failed")
	afterSystemComposed = func(*system.System) error { return boom }
	t.Cleanup(func() { afterSystemComposed = nil })
	before := countOpenFDs(t)
	for range 20 {
		_, err := newCqrs(cfg, discardLogger(), testDomainForDispatch())
		if !errors.Is(err, boom) {
			t.Fatalf("failure did not carry the cause: %v", err)
		}
	}
	if after := countOpenFDs(t); after > before+2 {
		t.Fatalf("descriptors leaked across 20 failed builds: before %d, after %d", before, after)
	}
}

// TestHealthRecorderIsTheAuditPlugin pins the wiring: the plugin handed
// to the probe is the one on the injector, so a batch lands in the
// journal when the plugin is on and nowhere when it is off.
func TestHealthRecorderIsTheAuditPlugin(t *testing.T) {
	for _, on := range []string{"1", ""} {
		t.Setenv("DO_AUDITLOG_ENABLED", on)
		buf, log := journal()
		injector, plugin, err := newInjector(log)
		if err != nil {
			t.Fatalf("newInjector: %v", err)
		}
		t.Cleanup(func() { _ = injector.Shutdown() })
		release := make(chan struct{})
		close(release)
		do.ProvideNamed(injector, "probe-me", func(i do.Injector) (hangingChecker, error) {
			return hangingChecker{release: release}, nil
		})
		probe := health.New(injector, health.WithHealthRecorder(plugin))
		_ = probe.Evaluate(context.Background())
		journaled := strings.Contains(buf.String(), "event=health_check")
		if journaled != (on == "1") {
			t.Fatalf("enabled=%q: health_check journaled=%v\n%s", on, journaled, buf.String())
		}
	}
}

// TestNewFailureReleasesTheFlightRecorder pins the failed-build defer's
// second half: the recorder is built OUTSIDE the container, so when a
// boot dies after it exists the defer itself closes it — journaled when
// the opt-in seam is on, silent when it is off.
func TestNewFailureReleasesTheFlightRecorder(t *testing.T) {
	for _, on := range []string{"1", ""} {
		t.Setenv("WEBPHONE_DEBUG_FLIGHTRECORDER", on)
		buf, log := journal()
		cfg := testConfig(t, false)
		// An ADMIN on a mapping that cannot source credentials fails the
		// handler provider — a failure AFTER the recorder was built.
		cfg.Auth.Users = map[string]config.PasskeyUser{"boss@example.com": {Extensions: []string{"1001"}, Admin: true}}
		app, err := New(cfg, log)
		if err == nil {
			_ = app.Shutdown() // the test already failed; release the boot
			t.Fatalf("flight recorder on=%q: New succeeded, want the broken admin mapping to fail it", on)
		}
		released := strings.Contains(buf.String(), "flight recorder released")
		if released != (on == "1") {
			t.Fatalf("flight recorder on=%q: released line=%v\n%s", on, released, buf.String())
		}
	}
}
