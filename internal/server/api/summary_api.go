package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/larsartmann/go-error-family"
	"github.com/larsartmann/webphone/internal/domain"
	"github.com/larsartmann/webphone/internal/push"
	"github.com/larsartmann/webphone/internal/session"
	"github.com/larsartmann/webphone/internal/textagent"
)

// summaryDraftTimeout bounds one summarize ask: a synchronous LLM
// round trip inside the agent, the same generation-sized budget the
// on-demand compose action rides (the read-path 5 s ceiling would
// abort nearly every real summary).
const summaryDraftTimeout = 95 * time.Second

// agentStatusPassthrough is the allowlist of agent verdict codes this
// browser surface forwards verbatim (see the passthrough arm in the
// summarize handler).
var agentStatusPassthrough = []int{
	http.StatusConflict,            // a draft conflict the retry advice addresses
	http.StatusUnprocessableEntity, // a bad ask the composer can fix
	http.StatusTooManyRequests,     // rate pressure: retry later is the fix
	http.StatusServiceUnavailable,  // the agent's honest unavailable
}

// SummaryDraftRequest is the POST /api/calls/{id}/summary-draft wire
// shape — the call id rides the path, the body is empty. Named (not
// inline) so the machine-API contract derives its schema from this
// type (internal/server/apidocs.go).
type SummaryDraftRequest struct{}

// SummaryDraftResponse is the 200 answer: the agent's draft, already
// in the review queue. Duplicate reports the idempotency window hit
// (a double-click or a retry whose first attempt succeeded): the
// island toasts "already drafted" and points at Messages.
type SummaryDraftResponse struct {
	ID        string `description:"The draft's review id (empty when duplicate)." json:"id"`
	Contact   string `description:"The number the draft addresses." json:"contact"`
	Text      string `description:"The drafted follow-up text (empty when duplicate)." json:"text"`
	Duplicate bool   `description:"True when this call was already summarized in the idempotency window." json:"duplicate,omitempty"`
}

// agentCallScope is the post-call agent lane's shared prologue: the
// summarize ask, the review dispatch and the review read all open with
// the same three answers — the session gate, the text-agent seam's
// disabled-seam 404, and the opaque call-id guard. storeReady names
// the lane's OWN store (transcripts for the drafting lanes, the review
// slot for the read) together with its 503 wording. ok=false means the
// response is already answered.
func (h *Handlers) agentCallScope(w http.ResponseWriter, r *http.Request, storeReady bool, storeMsg string) (session.Session, string, bool) {
	sess, ok := h.deps.Server.RequireSession(w, r)
	if !ok {
		return session.Session{}, "", false
	}
	if h.deps.TextAgent == nil {
		http.Error(w, "not found", http.StatusNotFound)
		return session.Session{}, "", false
	}
	if !storeReady {
		http.Error(w, storeMsg, http.StatusServiceUnavailable)
		return session.Session{}, "", false
	}
	callID := r.PathValue("id")
	if !validCallID(callID) {
		http.Error(w, "invalid call id", http.StatusBadRequest)
		return session.Session{}, "", false
	}
	return sess, callID, true
}

// SummaryDraft turns one call's transcript into an AI follow-up draft
// in the review queue (the post-call summarize chain). Contract:
//
//   - 200 with the draft (or duplicate:true for an idempotent replay).
//   - 404 when the call has no transcript for THIS extension (another
//     owner's call id is the same 404 — owner scoping at the store).
//   - 404 when the textagent seam is off (the disabled-seam convention).
//   - 503 when the transcript store is nil (test compositions).
//   - 502/agent-status on agent failure; the idempotency key records
//     only on success, so a failed attempt stays retryable.
//
// The producer lane audits through the Server seam (event "summarize",
// the manual counterpart of the detached job's "auto_review"): one
// greppable line per agent ask — refused, failed, ok — with the acting
// session's identity. The duplicate replay audits nothing (the first
// attempt already did; a replay never reaches the agent).
func (h *Handlers) SummaryDraft(w http.ResponseWriter, r *http.Request) {
	sess, callID, ok := h.agentCallScope(w, r, h.deps.Transcripts != nil, "transcript store unavailable")
	if !ok {
		return
	}

	idemKey := sess.Extension.String() + ":summary:" + callID
	if h.deps.CallsIdem.Seen(idemKey) {
		writeJSONBody(w, SummaryDraftResponse{Duplicate: true})
		return
	}

	auditSummarize := func(subject, outcome string) {
		h.deps.Server.AuditAgent("summarize", sess.LoginEmail, sess.Extension.String(), subject, outcome)
	}

	transcript, err := h.deps.Transcripts.Call(r.Context(), sess.Extension, callID)
	if err != nil {
		slog.Warn("summary: transcript fetch failed", "error", err, "extension", sess.Extension.String())
		http.Error(w, "could not read the call transcript", http.StatusInternalServerError)
		return
	}
	if transcript == nil || len(transcript.Lines) == 0 {
		http.Error(w, "no transcript for that call", http.StatusNotFound)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), summaryDraftTimeout)
	defer cancel()
	draft, err := h.deps.TextAgent.DraftFromTranscript(ctx, transcript.Remote, strings.Join(transcript.Lines, "\n"))
	if err != nil {
		agentErr, isAgentErr := errors.AsType[*textagent.Error](err)
		if isAgentErr {
			slog.Warn("summary: agent refused the draft",
				"status", agentErr.Status, "detail", agentErr.Message, "extension", sess.Extension.String())
			// Status passthrough is an ALLOWLIST: only verdicts the
			// browser can act on ride the agent's own code (a draft
			// conflict, a bad ask, rate pressure, the agent's honest
			// unavailable). Everything else — auth/404-shaped agent
			// internals, gateway oddities — collapses to 502 exactly
			// like the unreachable arm below (the transcribe seam's
			// credential-collision ruling: the operator never debugs
			// the agent's internals through this browser surface).
			status := agentErr.Status
			if !slices.Contains(agentStatusPassthrough, status) {
				status = http.StatusBadGateway
			}
			http.Error(w, agentErr.Message, status)
			auditSummarize(callID, "refused")
			h.recordReviewArtifact(sess.Extension, callID, domain.ReviewFailed, "", "", "", 0)
			return
		}
		// The agent's transport wrapped its own codes; this seam's own
		// wrap names the summarize op (the family pin rides the pins file).
		wrapped := errorfamily.WrapTransientf(err, "agent.summarize", "summarize call %s", callID)
		slog.Warn("summary: agent unreachable", "error", wrapped, "extension", sess.Extension.String())
		http.Error(w, "the AI agent is unreachable right now", http.StatusBadGateway)
		auditSummarize(callID, "failed")
		h.recordReviewArtifact(sess.Extension, callID, domain.ReviewFailed, "", "", "", 0)
		return
	}

	h.recordSummaryIdem(idemKey)
	h.recordReviewArtifact(sess.Extension, callID, domain.ReviewPresent, draft.ID, draft.Text, draft.Language, draft.Confidence)
	h.notifyDraftReady(r.Context(), sess.Extension, draft.ID, transcript.Remote) //nolint:branching-flow // contact display string: the agent's echo of the call remote, not a domain Phone
	auditSummarize(draft.ID, "ok")
	writeJSONBody(w, SummaryDraftResponse{ID: draft.ID, Contact: draft.Contact, Text: draft.Text})
}

// notifyDraftReady hands the draft-ready fact to the fanout — the
// delivery policy (detach, budget, prune-on-unregistered) lives there
// now, so this caller is three lines: the summarize answer never waits
// on push health, and the disabled seam is simply nothing. The contact
// is the CALL's remote (the handler resolved it from the owner-scoped
// transcript — the one truth), not the agent's echo.
func (h *Handlers) notifyDraftReady(ctx context.Context, owner domain.Extension, draftID, contact string) {
	if h.deps.Push == nil || !h.deps.Push.Enabled() {
		return
	}
	_ = h.deps.Push.Fan(ctx, owner, push.Draft{Event: push.EventDraftReady, Contact: contact, DraftID: draftID})
}

// recordSummaryIdem marks a summarize attempt processed (successes
// only — a failure must stay retryable).
func (h *Handlers) recordSummaryIdem(key string) {
	h.deps.CallsIdem.Record(key)
}
