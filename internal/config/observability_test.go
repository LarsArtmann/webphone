package config

import (
	"strings"
	"testing"
)

// TestObservabilityModeIsAClosedSet pins the boot contract: the zero
// value, off and stdout boot; anything else (including an OTLP hint) is a
// named rejection.
func TestObservabilityModeIsAClosedSet(t *testing.T) {
	for _, mode := range []string{"", OtelModeOff, OtelModeStdout} {
		cfg := Config{Observability: Observability{Otel: Otel{Mode: mode}}}
		if err := validateObservability(cfg.Observability); err != nil {
			t.Errorf("mode %q: %v", mode, err)
		}
	}
	err := validateObservability(Observability{Otel: Otel{Mode: "otlp"}})
	if err == nil {
		t.Fatal("otlp must refuse the boot")
	}
	if !strings.Contains(err.Error(), "config.observability.otel.mode") {
		t.Errorf("error = %v, want it to name config.observability.otel.mode", err)
	}
}

func TestObservabilitySwitches(t *testing.T) {
	zero := Observability{}
	if zero.On() || zero.TracingOn() || zero.MetricsOn() {
		t.Error("zero value must be fully off")
	}
	if !(Observability{Prometheus: Prometheus{Enable: true}}).On() {
		t.Error("prometheus alone boots a provider")
	}
	if !(Observability{Otel: Otel{Mode: OtelModeStdout}}).TracingOn() {
		t.Error("stdout mode traces")
	}
}
