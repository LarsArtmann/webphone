package hooks

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/larsartmann/go-error-family"
	idempotency "github.com/larsartmann/go-idempotency"
	idemtest "github.com/larsartmann/go-idempotency/idemtest"

	"github.com/larsartmann/webphone/internal/calllog"
	"github.com/larsartmann/webphone/internal/crm"
)

// The device under test: its name and the credential the phone holds.
const (
	callLogDevice = "edge60"
	callLogSecret = "phone-secret"
)

// hookCRM is the call-log hook's CRM seam double: every number resolves
// to Ada, and the write can be told to fail.
type hookCRM struct {
	unmatched bool
	logErr    error
	logged    int
}

func (c *hookCRM) Lookup(_ context.Context, _ string) (crm.Person, error) {
	if c.unmatched {
		return crm.Person{}, crm.ErrNotFound
	}

	return crm.Person{Ref: crm.NewContactRef("01M/ada"), Name: "Ada"}, nil
}

func (c *hookCRM) LogCall(_ context.Context, _ crm.ContactRef, _ crm.CallFact) error {
	if c.logErr != nil {
		return c.logErr
	}
	c.logged++

	return nil
}

// newCallLogHandlers builds the hook over one device and a fresh claims
// set.
func newCallLogHandlers(t *testing.T, seam calllog.CRM, claims idempotency.Store) *Handlers {
	t.Helper()

	return &Handlers{calllog: calllog.New(calllog.Options{
		Device: callLogDevice,
		Token:  callLogSecret,
		CRM:    seam,
		Claims: claims,
	})}
}

// postCallLog drives one sync request the way the app sends it.
func postCallLog(h *Handlers, token, device, testRun, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/hooks/calllog", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Device-Token", token)
	}
	if device != "" {
		req.Header.Set("Device-Name", device)
	}
	if testRun != "" {
		req.Header.Set("Test-Run", testRun)
	}
	rec := httptest.NewRecorder()
	h.CallLog(rec, req)

	return rec
}

// callLogBatch is one incoming call with media, as the stock app posts it.
const callLogBatch = `[{"ID":1,"NUMBER":"+4917012345678","TYPE":1,"DATE":1732759020000,"DURATION":60}]`

// decodeReport reads the hook's answer body.
func decodeReport(t *testing.T, rec *httptest.ResponseRecorder) calllog.Report {
	t.Helper()

	var report calllog.Report
	if err := json.UnmarshalRead(rec.Body, &report); err != nil {
		t.Fatalf("decode the report from %q: %v", rec.Body.String(), err)
	}

	return report
}

// TestCallLogHookAnswers404WithoutADevice pins the unset seam: the route
// exists, but without a configured device it is declared absent, so the
// app's operator sees a 404 to fix and never a sync that "fails".
func TestCallLogHookAnswers404WithoutADevice(t *testing.T) {
	t.Parallel()

	rec := postCallLog(&Handlers{}, callLogSecret, callLogDevice, "", callLogBatch)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d, want 404 (body %q)", rec.Code, rec.Body.String())
	}
}

// TestCallLogHookGate pins who may sync: the phone's own credential,
// under the configured device's name.
func TestCallLogHookGate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		token    string
		device   string
		want     int
		fragment string
	}{
		{name: "no token", token: "", device: callLogDevice, want: http.StatusUnauthorized},
		{name: "a wrong token", token: "gateway-secret", device: callLogDevice, want: http.StatusUnauthorized},
		{
			name: "another phone's name", token: callLogSecret, device: "pixel-9", want: http.StatusBadRequest,
			fragment: "this token belongs to the device edge60; the app announces pixel-9",
		},
		{name: "the configured device", token: callLogSecret, device: callLogDevice, want: http.StatusOK},
		{name: "no name announced", token: callLogSecret, device: "", want: http.StatusOK},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			seam := &hookCRM{}
			rec := postCallLog(newCallLogHandlers(t, seam, idemtest.NewStore()), tc.token, tc.device, "", callLogBatch)
			if rec.Code != tc.want {
				t.Fatalf("status %d, want %d (body %q)", rec.Code, tc.want, rec.Body.String())
			}
			if tc.fragment != "" && !strings.Contains(rec.Body.String(), tc.fragment) {
				t.Fatalf("body %q must name both devices: want %q", rec.Body.String(), tc.fragment)
			}
			if tc.want != http.StatusOK && seam.logged != 0 {
				t.Fatalf("a refused request must never reach the CRM, saw %d calls", seam.logged)
			}
		})
	}
}

// TestCallLogHookSettlesAndReports pins the answer the app advances on:
// 200 only for a fully settled batch, with the per-row counts in the
// body, and a resend that skips for free.
func TestCallLogHookSettlesAndReports(t *testing.T) {
	t.Parallel()

	seam := &hookCRM{}
	handlers := newCallLogHandlers(t, seam, idemtest.NewStore())

	rec := postCallLog(handlers, callLogSecret, callLogDevice, "", callLogBatch)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200 (body %q)", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("content type %q, want application/json", got)
	}
	if want := (calllog.Report{Logged: 1}); decodeReport(t, rec) != want {
		t.Fatalf("report: want %+v, got %+v", want, decodeReport(t, rec))
	}

	rec = postCallLog(handlers, callLogSecret, callLogDevice, "", callLogBatch)
	if rec.Code != http.StatusOK {
		t.Fatalf("resend status %d, want 200 (body %q)", rec.Code, rec.Body.String())
	}
	if want := (calllog.Report{Skipped: 1}); decodeReport(t, rec) != want {
		t.Fatalf("resend report: want %+v, got %+v", want, decodeReport(t, rec))
	}
	if seam.logged != 1 {
		t.Fatalf("a resend must not journal again, saw %d calls", seam.logged)
	}
}

// TestCallLogHookAnswersDryRunWith200 pins the operator's preview: the
// app's Test-Run header answers 200 with what a real run would do and
// journals nothing. It must be 200: the app saves an endpoint only when
// its test of it answers 200, and the request that carries Test-Run is
// never the worker's, so no cursor rides on it.
func TestCallLogHookAnswersDryRunWith200(t *testing.T) {
	t.Parallel()

	seam := &hookCRM{}
	handlers := newCallLogHandlers(t, seam, idemtest.NewStore())

	rec := postCallLog(handlers, callLogSecret, callLogDevice, "1", callLogBatch)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200 (body %q)", rec.Code, rec.Body.String())
	}
	if want := (calllog.Report{Logged: 1, DryRun: true}); decodeReport(t, rec) != want {
		t.Fatalf("report: want %+v, got %+v", want, decodeReport(t, rec))
	}
	if seam.logged != 0 {
		t.Fatalf("a dry run journals nothing, saw %d calls", seam.logged)
	}

	rec = postCallLog(handlers, callLogSecret, callLogDevice, "", callLogBatch)
	if rec.Code != http.StatusOK || decodeReport(t, rec).Logged != 1 {
		t.Fatalf("the real run after a dry run must journal: status %d, body %q", rec.Code, rec.Body.String())
	}
}

// TestCallLogHookFailures pin the two failure answers and what they
// leave behind: a CRM outage answers 502 and a claims-store outage 500,
// and neither claims the row, so the app's next attempt retries it.
func TestCallLogHookFailures(t *testing.T) {
	t.Parallel()

	t.Run("the CRM failed", func(t *testing.T) {
		t.Parallel()

		seam := &hookCRM{logErr: errorfamily.NewTransient("crm.transport", "connection refused")}
		handlers := newCallLogHandlers(t, seam, idemtest.NewStore())

		rec := postCallLog(handlers, callLogSecret, callLogDevice, "", callLogBatch)
		if rec.Code != http.StatusBadGateway {
			t.Fatalf("status %d, want 502 (body %q)", rec.Code, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), "connection refused") {
			t.Fatalf("the 502 body must not leak the CRM's error, got %q", rec.Body.String())
		}

		seam.logErr = nil
		rec = postCallLog(handlers, callLogSecret, callLogDevice, "", callLogBatch)
		if rec.Code != http.StatusOK || decodeReport(t, rec).Logged != 1 {
			t.Fatalf("the retry must journal: status %d, body %q", rec.Code, rec.Body.String())
		}
	})

	t.Run("the claims store failed", func(t *testing.T) {
		t.Parallel()

		seam := &hookCRM{}
		claims := idemtest.Fail(idemtest.NewStore(), errors.New("window down"))
		handlers := newCallLogHandlers(t, seam, claims)

		rec := postCallLog(handlers, callLogSecret, callLogDevice, "", callLogBatch)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status %d, want 500 (body %q)", rec.Code, rec.Body.String())
		}
		if seam.logged != 0 {
			t.Fatalf("a failing claims store must stop before the journal write, saw %d calls", seam.logged)
		}
	})
}

// TestCallLogHookAnswers400ForAMalformedBatch pins the caller's-mistake
// answer: a body that is not the app's wire is refused before anything
// is read from the stores.
func TestCallLogHookAnswers400ForAMalformedBatch(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{name: "not JSON", body: `{"ID":`},
		{name: "a column the app never sends this way", body: `[{"ID":1,"NUMBER":"+4917012345678","TYPE":"incoming","DATE":1732759020000,"DURATION":60}]`},
		{name: "a row without its id", body: `[{"NUMBER":"+4917012345678","TYPE":1,"DATE":1732759020000,"DURATION":60}]`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			seam := &hookCRM{}
			rec := postCallLog(newCallLogHandlers(t, seam, idemtest.NewStore()), callLogSecret, callLogDevice, "", tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status %d, want 400 (body %q)", rec.Code, rec.Body.String())
			}
			if seam.logged != 0 {
				t.Fatalf("a malformed batch journals nothing, saw %d calls", seam.logged)
			}
		})
	}
}

// TestCallLogHookAnswers503PastItsWorkBound pins the backfill contract:
// a batch past one request's work bound answers 503 with Retry-After
// after settling what fits, and the app's resend finishes the rest.
// The rows name a number without a contact, so the bound is the row
// count, not the write pace.
func TestCallLogHookAnswers503PastItsWorkBound(t *testing.T) {
	t.Parallel()

	total := calllog.MaxWorkRows + 1
	rows := make([]string, 0, total)
	for i := 1; i <= total; i++ {
		rows = append(rows, `{"ID":`+strconv.Itoa(i)+`,"NUMBER":"+493012345678","TYPE":1,"DATE":1732759020000,"DURATION":60}`)
	}
	batch := "[" + strings.Join(rows, ",") + "]"

	seam := &hookCRM{unmatched: true}
	handlers := newCallLogHandlers(t, seam, idemtest.NewStore())

	rec := postCallLog(handlers, callLogSecret, callLogDevice, "", batch)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status %d, want 503 (body %q)", rec.Code, rec.Body.String()[:min(120, rec.Body.Len())])
	}
	if got := rec.Header().Get("Retry-After"); got != callLogRetryAfter {
		t.Fatalf("Retry-After %q, want %q", got, callLogRetryAfter)
	}
	if want := (calllog.Report{Unmatched: calllog.MaxWorkRows, Remaining: 1}); decodeReport(t, rec) != want {
		t.Fatalf("report: want %+v, got %+v", want, decodeReport(t, rec))
	}

	rec = postCallLog(handlers, callLogSecret, callLogDevice, "", batch)
	if rec.Code != http.StatusOK {
		t.Fatalf("resend status %d, want 200", rec.Code)
	}
	if want := (calllog.Report{Unmatched: 1, Skipped: calllog.MaxWorkRows}); decodeReport(t, rec) != want {
		t.Fatalf("resend report: want %+v, got %+v", want, decodeReport(t, rec))
	}
}

// TestIsAffirmative pins how the operator's free-form header reads.
func TestIsAffirmative(t *testing.T) {
	t.Parallel()

	tests := []struct {
		value string
		want  bool
	}{
		{value: "true", want: true},
		{value: "True", want: true},
		{value: " 1 ", want: true},
		{value: "yes", want: true},
		{value: "on", want: true},
		{value: "", want: false},
		{value: "false", want: false},
		{value: "0", want: false},
		{value: "test", want: false},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("%q", tc.value), func(t *testing.T) {
			t.Parallel()

			if got := isAffirmative(tc.value); got != tc.want {
				t.Fatalf("isAffirmative(%q): want %v, got %v", tc.value, tc.want, got)
			}
		})
	}
}
