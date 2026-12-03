package app

import (
	"context"
	"encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"encoding/json/jsontext"

	"github.com/larsartmann/go-health"
)

// probeRows is the slice of the go-health wire shape these tests pin: the
// roll-up status plus one entry per checked service.
type probeRows struct {
	Status string                    `json:"status"`
	Checks map[string]jsontext.Value `json:"checks"`
}

func getProbeRows(t testing.TB, baseURL, path string) (int, probeRows) {
	t.Helper()
	code, body := getProbe(t, baseURL, path)
	var rows probeRows
	if err := json.Unmarshal([]byte(body), &rows); err != nil {
		t.Fatalf("%s: body is not probe JSON: %v; body:\n%s", path, err, body)
	}
	return code, rows
}

// rowsNamed counts the checked services whose name contains the fragment.
func rowsNamed[V any](checks map[string]V, fragment string) int {
	count := 0
	for name := range checks {
		if strings.Contains(name, fragment) {
			count++
		}
	}
	return count
}

// TestZeroConfigProbeIsPassAndCarriesNoCrmLeg pins the zero-config probe:
// a deployment without optional seams rolls up to PASS, and the dashboard
// carries no row for a seam that is not configured. Before 2026-12-03 the
// CRM pair was registered unconditionally and a CRM-less phone read WARN
// ("crm not configured") on a perfectly healthy system.
func TestZeroConfigProbeIsPassAndCarriesNoCrmLeg(t *testing.T) {
	application := startApp(t, true)
	server := httptest.NewServer(application.Handler)
	t.Cleanup(server.Close)

	code, rows := getProbeRows(t, server.URL, "/health/readyz")
	if code != http.StatusOK {
		t.Fatalf("/health/readyz = %d, want 200; rows: %+v", code, rows)
	}
	if rows.Status != "pass" {
		t.Errorf("zero-config roll-up = %q, want pass (a healthy phone must not read warn); rows: %+v", rows.Status, rows)
	}
	for _, seam := range []string{"crm", "asr", "push.Fanout"} {
		if count := rowsNamed(rows.Checks, seam); count != 0 {
			t.Errorf("zero-config probe carries %d %q row(s); an unconfigured seam must have none; rows: %+v", count, seam, rows)
		}
	}
	if rowsNamed(rows.Checks, "cqrs") != 1 {
		t.Errorf("the journal is always configured and must own exactly one row; rows: %+v", rows)
	}
}

// TestCRMSeamIsOneProbeRow pins the CRM seam's probe cost: with the seam
// on, ONE row named "crm" exists and the CRM is asked at most once per
// health memo TTL, however many readiness evaluations run. Before
// 2026-12-03 the same resolver sat in the container three times (client,
// resolver, named alias), so every batch hit the CRM three times; now
// four evaluations back to back cost it ONE request.
func TestCRMSeamIsOneProbeRow(t *testing.T) {
	var hits atomic.Int64
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path != "/api/contacts/by-phone" {
			t.Errorf("probe path = %q, want the never-matching lookup", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("probe Authorization = %q, want the configured bearer", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"results":[]}`)
	}))
	t.Cleanup(upstream.Close)

	cfg := testConfig(t, false) // no refresh loop: only this test evaluates
	cfg.CRM.URL = upstream.URL
	cfg.CRM.Token = "test-token"
	application, err := New(cfg, discardLogger())
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	const evaluations = 4
	for range evaluations {
		response := application.Probe.Evaluate(context.Background())
		if response.Status != health.StatusPass {
			t.Errorf("roll-up = %q with a healthy CRM, want pass; rows: %+v", response.Status, response.Checks)
		}
		if count := rowsNamed(response.Checks, "crm"); count != 1 {
			t.Errorf("probe carries %d crm row(s), want exactly one (NAMED crm); rows: %+v", count, response.Checks)
		}
	}
	if got := hits.Load(); got != 1 {
		t.Errorf("CRM saw %d request(s) over %d probe evaluations, want ONE (successes are memoized for the health TTL)", got, evaluations)
	}
}
