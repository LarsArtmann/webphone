package app

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/larsartmann/webphone/internal/config"
	cqrsdomain "github.com/larsartmann/webphone/internal/cqrs"
	"github.com/larsartmann/webphone/internal/domain"
)

// observabilityCfg is the metrics-on composition under test.
func observabilityCfg(t *testing.T) config.Config {
	t.Helper()
	return config.Config{
		DataDir:       t.TempDir(),
		Observability: config.Observability{Prometheus: config.Prometheus{Enable: true}},
	}
}

// TestObservabilityOffExposesNoFamilies pins byte parity: the zero
// config builds no seam, so /metrics renders exactly as before.
func TestObservabilityOffExposesNoFamilies(t *testing.T) {
	svc, err := newCqrs(config.Config{DataDir: t.TempDir()}, quietLog(), testDomainForDispatch())
	if err != nil {
		t.Fatalf("boot: %v", err)
	}
	defer svc.Shutdown()
	if svc.CQRSMetrics() != nil {
		t.Fatal("observability off exposed a metrics appender")
	}
}

// TestObservabilityRecordsCommands pins the seam: a dispatched command
// lands in the CQRS operation families, and the families carry ONLY the
// kind/type/status labels — the /metrics leak doctrine (aggregates only)
// extends to the library's own metrics.
func TestObservabilityRecordsCommands(t *testing.T) {
	ctx := context.Background()
	svc, err := newCqrs(observabilityCfg(t), quietLog(), testDomainForDispatch())
	if err != nil {
		t.Fatalf("boot: %v", err)
	}
	defer svc.Shutdown()
	snippets := cqrsdomain.NewSnippets(svc.Sys)
	owner, err := domain.ParseExtension("1001")
	if err != nil {
		t.Fatalf("owner: %v", err)
	}
	err = snippets.Save(ctx, domain.Snippet{ID: domain.GenerateSnippetID(), Owner: owner, Body: "secret-owner-text"})
	if err != nil {
		t.Fatalf("save: %v", err)
	}

	var b strings.Builder
	if err := svc.CQRSMetrics().AppendMetrics(&b); err != nil {
		t.Fatalf("append: %v", err)
	}
	page := b.String()
	if !strings.Contains(page, "cqrs_operation_count") || !strings.Contains(page, `cqrs_message_kind="command"`) {
		t.Fatalf("command operation not recorded:\n%s", page)
	}
	for _, leak := range []string{"1001", "secret-owner-text"} {
		if strings.Contains(page, leak) {
			t.Errorf("cqrs metrics leak %q:\n%s", leak, page)
		}
	}
	// The vocabulary is the library's own, pinned here so a future pin
	// bump cannot smuggle a stream-id label onto /metrics unnoticed.
	for _, label := range regexp.MustCompile(`([a-z_]+)="`).FindAllStringSubmatch(page, -1) {
		switch label[1] {
		case "cqrs_message_kind", "cqrs_command_type", "cqrs_event_type", "cqrs_query_type", "cqrs_status",
			"otel_scope_name", "otel_scope_schema_url", "otel_scope_version", "le",
			"service_name", "telemetry_sdk_language", "telemetry_sdk_name", "telemetry_sdk_version":
		default:
			t.Errorf("unexpected cqrs metric label %q (the pinned vocabulary is kind/type/status + OTel scope/target + bucket le):\n%s", label[1], page)
		}
	}
}
