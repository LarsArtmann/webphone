package hooks

import (
	"encoding/json/v2"
	"log/slog"
	"net/http"
	"strings"

	"github.com/larsartmann/go-error-family"

	"github.com/larsartmann/webphone/internal/calllog"
)

// callLogRetryAfter is sent with the 503 of a batch past one request's
// work bound: the app's worker runs every 15 minutes anyway; the header
// states the same wait for any other caller.
const callLogRetryAfter = "900"

// CallLog ingests one batch of a phone's call log (POST /hooks/calllog,
// the Android call-log sync app's endpoint). The wire is the app's own: a
// JSON array of call rows under the Device-Token credential, with
// Device-Name naming the phone the app believes it is. Contract:
//
//   - 404 when no device is configured: an unset seam is declared, never
//     discovered as a failed sync.
//   - 401 for a missing or wrong Device-Token. The phone holds its own
//     credential, never the shared /hooks/* secret: that secret could
//     inject SMS and fax callbacks.
//   - 400 for a malformed batch, or for a Device-Name that is not the
//     configured device. Every settled ref is staged under that name
//     ("<device>:<row id>:<date>" in the CRM's journal), so a token
//     pasted onto a second phone must say so here; it must never
//     journal that phone's calls under the first phone's name.
//   - 200 only when EVERY row of the batch is settled: the app advances
//     its cursor on 200 and on nothing else.
//   - 503 with Retry-After when the batch exceeded one request's work
//     bound; the settled rows skip on the app's next attempt.
//   - 502 when the CRM failed and 500 when the claims store failed; either
//     leaves the unsettled rows for the app's next attempt.
//   - 200 for a dry run too (the app's Test-Run header), with dry_run in
//     the body: the app saves the endpoint it was given ONLY when its
//     test of that endpoint answers 200, and the request that carries
//     Test-Run is never the worker's (nothing there advances a cursor).
//     Nothing is written.
func (h *Handlers) CallLog(w http.ResponseWriter, r *http.Request) {
	if h.calllog == nil {
		http.NotFound(w, r)
		return
	}
	if !secretEqual(h.calllog.Token(), r.Header.Get("Device-Token")) {
		http.Error(w, "invalid device token", http.StatusUnauthorized)
		return
	}
	if announced := strings.TrimSpace(r.Header.Get("Device-Name")); announced != "" && announced != h.calllog.Device() {
		// An absent name passes: the token already names the phone.
		http.Error(w, "this token belongs to the device "+h.calllog.Device()+"; the app announces "+announced, http.StatusBadRequest)
		return
	}

	var rows []calllog.Row
	if err := decodeJSON(w, r, &rows); err != nil {
		return
	}

	dryRun := isAffirmative(r.Header.Get("Test-Run"))
	report, err := h.calllog.Ingest(r.Context(), rows, dryRun)
	if err != nil {
		slog.Warn("calllog: ingest stopped", "error", err,
			"family", errorfamily.Classify(err).String(), "code", errorfamily.Code(err),
			"device", h.calllog.Device(), "dry_run", dryRun, "settled", report.Skipped)
		// The app's real runs resend on their own; its two tests (the
		// endpoint change and the Test button) are the operator's click.
		again := "send the batch again"
		if dryRun {
			again = "run the test again"
		}
		if errorfamily.Classify(err) == errorfamily.Transient {
			http.Error(w, "the CRM could not settle the batch; "+again, http.StatusBadGateway)
			return
		}
		http.Error(w, "the batch could not be settled; "+again, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	switch {
	case report.DryRun:
		slog.Info("calllog: dry run", "device", h.calllog.Device(),
			"logged", report.Logged, "skipped", report.Skipped, "unmatched", report.Unmatched,
			"refused", report.Refused, "unsupported", report.Unsupported, "remaining", report.Remaining)
		w.WriteHeader(http.StatusOK)
	case !report.Settled():
		w.Header().Set("Retry-After", callLogRetryAfter)
		w.WriteHeader(http.StatusServiceUnavailable)
	default:
		slog.Info("calllog: batch settled", "device", h.calllog.Device(),
			"logged", report.Logged, "skipped", report.Skipped, "unmatched", report.Unmatched,
			"refused", report.Refused, "unsupported", report.Unsupported)
		w.WriteHeader(http.StatusOK)
	}

	_ = json.MarshalWrite(w, report) //nolint:erraudit // the status is on the wire; a failed body write cannot change the answer
}

// isAffirmative reads the app's Test-Run header. The stock app sends
// "1" on its endpoint test and its Test button; the other spellings are
// read so another build of it needs no server change, and anything else
// (including "false" and an empty value) leaves the dry run off.
func isAffirmative(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}
