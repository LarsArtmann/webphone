package api

import (
	"encoding/json/v2"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/larsartmann/webphone/internal/domain"
	"github.com/larsartmann/webphone/internal/session"
)

// TranscriptBodyLimit caps one segment POST: a JSON envelope around a
// few seconds of TEXT (the audio already went through /api/transcribe),
// so single-digit KiB is the honest ceiling. Exported: the route mount
// (httputil.MaxBodySize in the server's route table) names it.
const TranscriptBodyLimit = 16 << 10

// transcriptTextMax bounds one stored segment: the ASR seam returns
// trimmed plain text for ~4 s of speech; anything far beyond this is a
// misbehaving client, not a transcript.
const transcriptTextMax = 4000

// transcriptScope is the transcript lane's shared prologue: the session
// gate, the ASR seam's disabled-seam 404 (the lane rides the same flag
// as /api/transcribe — without the seam nothing produces segments, so
// the surface does not exist either), and the transcript store's 503.
// ok=false means the response is already answered.
func (h *Handlers) transcriptScope(w http.ResponseWriter, r *http.Request) (session.Session, bool) {
	sess, ok := h.deps.Server.RequireSession(w, r)
	if !ok {
		return session.Session{}, false
	}
	if h.deps.ASR == nil || !h.deps.ASR.Enabled() {
		http.NotFound(w, r)
		return session.Session{}, false
	}
	if h.deps.Transcripts == nil {
		http.Error(w, "transcript storage is unavailable", http.StatusServiceUnavailable)
		return session.Session{}, false
	}
	return sess, true
}

// TranscriptSaveRequest is the POST /api/transcripts wire shape: one
// live-call transcript segment. Named (not inline) so the machine-API
// contract derives its schema from this type
// (internal/server/apidocs.go).
// brandid-lint:ignore(BD003) wire DTO: CallID is the opaque island SIP Call-ID, verbatim passthrough (strong-id wire ruling)
type TranscriptSaveRequest struct {
	CallID    string `description:"The island's SIP Call-ID for the call the segment belongs to (max 128 chars)." json:"callId"`
	Direction string `description:"Call direction: in or out." json:"direction"`
	Remote    string `description:"The dial target (dialable number); stored sanitized so grouping keys never drift." json:"remote"`
	StartedAt int64  `description:"Segment start, unix milliseconds." json:"startedAt"`
	Text      string `description:"Trimmed plain text for the segment (max 4000 chars)." json:"text"`
}

// SaveTranscript persists one live-call transcript segment to the
// owner-scoped store behind the History tab's transcript section. The
// island's capture loop posts fire-and-forget: 204 whether stored or
// deliberately shaped, 4xx on island bugs (surfaced in dev), 503 when
// the store is unavailable. Gated on the same ASR flag as
// /api/transcribe — without the seam nothing produces segments, so the
// surface does not exist either.
func (h *Handlers) SaveTranscript(w http.ResponseWriter, r *http.Request) {
	sess, ok := h.transcriptScope(w, r)
	if !ok {
		return
	}

	var body TranscriptSaveRequest
	if err := json.UnmarshalRead(r.Body, &body); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	direction, err := domain.ParseDirection(body.Direction)
	if err != nil {
		http.Error(w, "direction must be in or out", http.StatusBadRequest)
		return
	}
	body.CallID = strings.TrimSpace(body.CallID)
	body.Remote = strings.TrimSpace(body.Remote)
	body.Text = strings.TrimSpace(body.Text)
	if body.CallID == "" || len(body.CallID) > 128 {
		http.Error(w, "callId is required", http.StatusBadRequest)
		return
	}
	if body.StartedAt <= 0 {
		http.Error(w, "startedAt is required", http.StatusBadRequest)
		return
	}
	// The remote is the island's dial target (already sanitized by the
	// dial field's rule); parsing here makes the boundary the ONE place
	// an unparsable remote can enter, and stores the sanitized form so
	// grouping keys can never drift from the threads' Phone spelling.
	remote, err := domain.ParsePhone(body.Remote)
	if err != nil {
		http.Error(w, "remote is not a dialable number", http.StatusBadRequest)
		return
	}
	if body.Text == "" {
		http.Error(w, "text is required", http.StatusBadRequest)
		return
	}
	if len(body.Text) > transcriptTextMax {
		http.Error(w, "transcript segment too long", http.StatusRequestEntityTooLarge)
		return
	}

	if err := h.deps.Transcripts.Append(r.Context(), domain.CallTranscriptSegment{
		Owner:     sess.Extension,
		CallID:    body.CallID,
		Direction: direction,
		Remote:    remote.String(),
		StartedAt: time.UnixMilli(body.StartedAt),
		Text:      body.Text,
	}); err != nil {
		slog.Warn("transcript save failed", "error", err, "extension", sess.Extension.String())
		http.Error(w, "could not save the transcript", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// DeleteTranscript erases one call's transcript (the end-user leg of
// the retention story — the age-sweep is the operator leg). Owner-scoped
// by the session; the call id rides the query so the confirm-gated
// button needs no body. Idempotent: an unknown or already-deleted call
// is the same 204 as a fresh erase — the store row state IS the truth,
// and the History re-render follows on the next tab visit.
func (h *Handlers) DeleteTranscript(w http.ResponseWriter, r *http.Request) {
	sess, ok := h.transcriptScope(w, r)
	if !ok {
		return
	}
	callID := strings.TrimSpace(r.URL.Query().Get("call"))
	if callID == "" || len(callID) > 128 {
		http.Error(w, "call query parameter is required", http.StatusBadRequest)
		return
	}
	if _, err := h.deps.Transcripts.DeleteCall(r.Context(), sess.Extension, callID); err != nil {
		slog.Warn("transcript delete failed", "error", err, "extension", sess.Extension.String())
		http.Error(w, "could not delete the transcript", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
