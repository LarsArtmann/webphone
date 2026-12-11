package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/larsartmann/webphone/internal/domain"
	"github.com/larsartmann/webphone/internal/session"
	"github.com/larsartmann/webphone/internal/textagent"
	"github.com/larsartmann/webphone/internal/web/views"
)

// textAgentPanelTimeout bounds the review-API READS a page render or
// panel action makes. The agent is a loopback neighbor, so a healthy
// exchange is milliseconds; an unreachable one must degrade the panel
// to its honest error state instead of stalling the Messages tab for
// the client's full 60 s transport timeout.
const textAgentPanelTimeout = 5 * time.Second

// textAgentDraftTimeout bounds an ON-DEMAND draft, which is a
// synchronous LLM round trip inside the agent (its Gemini client runs a
// 60 s window, and a standby model adds a short attempt on top). The
// read-path 5 s ceiling above would abort nearly every real draft — the
// 2026-10-23 "AI draft is broken" class — so the compose action gets its
// own, generation-sized budget.
const textAgentDraftTimeout = 95 * time.Second

// textAgentOn is the one gate every textagent surface reads (same rule
// as asrOn): a nil client means the seam is off — the routes answer the
// styled 404 and the views render neither the drafts panel nor the
// compose buttons.
func (h *handlers) textAgentOn() bool { return h.deps.TextAgent != nil }

// textAgentSession is the drafts surfaces' prologue: a live session, then
// the enabled seam. Both gates write their own answer (401 / styled 404),
// so the caller only returns when this reports false.
func (h *handlers) textAgentSession(w http.ResponseWriter, r *http.Request) (session.Session, bool) {
	sess, ok := h.RequireSession(w, r)
	if !ok {
		return sess, false
	}
	return sess, h.textAgentGate(w, r)
}

// textAgentGate answers the disabled-seam 404 without touching the
// session (the compose button's multipart prologue already resolved it).
func (h *handlers) textAgentGate(w http.ResponseWriter, r *http.Request) bool {
	if h.textAgentOn() {
		return true
	}
	h.notFound(w, r)
	return false
}

// textAgentReviews fetches the review queue under the panel timeout and
// maps any failure onto the panel's honest error line (translated
// headline + the agent's own phrased detail — never a re-guessed
// generic).
func (h *handlers) textAgentReviews(r *http.Request) (*textagent.Reviews, string) {
	if !h.textAgentOn() {
		return nil, ""
	}
	ctx, cancel := context.WithTimeout(r.Context(), textAgentPanelTimeout)
	defer cancel()
	reviews, err := h.deps.TextAgent.Reviews(ctx)
	if err != nil {
		return nil, h.T(r, "drafts.unavailable") + " " + agentDetail(err)
	}
	return reviews, ""
}

// agentDetail surfaces the review API's own human-phrased message when
// the failure is an agent verdict, and the wrapped error text otherwise
// (transport noise names the unreachable base; the owner surface stays
// honest either way).
func agentDetail(err error) string {
	if agentErr, ok := errors.AsType[*textagent.Error](err); ok {
		return agentErr.Message
	}
	return err.Error()
}

// partialDrafts answers the drafts panel's own 30 s poll: the full
// <section> for an outerHTML swap, so the review loop refreshes without
// re-rendering the whole Messages tab (a half-typed composer survives).
func (h *handlers) partialDrafts(w http.ResponseWriter, r *http.Request) {
	sess, ok := h.textAgentSession(w, r)
	if !ok {
		return
	}
	h.draftPanel(w, r, sess)
}

// draftCRMContacts resolves the drafts' contact numbers for the
// session's owner (personal contacts first, CRM fallback) so the review
// list shows names like the thread rows do. Nil-safe on every leg (no
// drafts, no gate, no resolver).
func (h *handlers) draftCRMContacts(r *http.Request, owner domain.Extension, reviews *views.AgentReviews) views.CRMContacts {
	if reviews == nil || len(reviews.Drafts) == 0 {
		return nil
	}
	numbers := make([]string, 0, len(reviews.Drafts))
	for _, draft := range reviews.Drafts {
		numbers = append(numbers, draft.Contact)
	}
	return h.crmDirectory(r.Context(), owner, numbers)
}

// draftPanel renders the drafts panel fragment (approve and discard
// both swap #wp-drafts outerHTML with the fresh list).
func (h *handlers) draftPanel(w http.ResponseWriter, r *http.Request, sess session.Session) {
	reviews, fetchErr := h.textAgentReviews(r)
	drafts := agentReviewsOf(reviews)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := views.DraftsPanel(views.DraftsPanelProps{
		Drafts: drafts, Error: fetchErr, CRM: h.draftCRMContacts(r, sess.Extension, drafts), Lang: h.lang(r),
	}).Render(r.Context(), w); err != nil {
		http.Error(w, "render error", http.StatusInternalServerError)
	}
}

// textAgentActionError maps a failed review action onto the panel
// error contract: this side's own refusal of an empty mode is a
// validation mistake (422, translated — the agent was never asked), the
// agent's status when it answered, 502 when the transport failed, and the
// honest detail either way.
func (h *handlers) textAgentActionError(r *http.Request, err error) (int, string) {
	if errors.Is(err, textagent.ErrEmptyMode) {
		return http.StatusUnprocessableEntity, h.T(r, "drafts.mode.missing")
	}
	status := http.StatusBadGateway
	if agentErr, ok := errors.AsType[*textagent.Error](err); ok {
		status = agentErr.Status
	}
	return status, agentDetail(err)
}

// textAgentPanelAction runs one drafts-panel action under the panel
// timeout: the session gate, the error contract (agent verdict → panel
// banner), the optional success toast, and the panel refresh live here so
// every action answers the same way. The auditEvent names the greppable
// journal line (M18: one agentAudit per action, success or failure —
// empty disables the line; the draft id rides the path when the action
// names one).
func (h *handlers) textAgentPanelAction(
	w http.ResponseWriter, r *http.Request, key, toastKey, auditEvent string, action func(context.Context) error,
) {
	sess, ok := h.textAgentSession(w, r)
	if !ok {
		return
	}
	audit := func(outcome string) {
		if auditEvent != "" {
			h.agentAudit(auditEvent, sess.LoginEmail, sess.Extension.String(), r.PathValue("id"), outcome)
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), textAgentPanelTimeout)
	defer cancel()
	if err := action(ctx); err != nil {
		// The audit line names the action and its outcome only; the CAUSE
		// lives here — a 502 renders generic copy, so without this line the
		// journal could not say why an agent action failed.
		slog.WarnContext(r.Context(), "agent action failed", "action", auditEvent, "extension", sess.Extension.String(), "error", err)
		status, detail := h.textAgentActionError(r, err)
		audit("failed")
		h.renderPanelError(w, r, sess, views.TabMessages, status, h.T(r, key)+": "+detail)
		return
	}
	audit("ok")
	if toastKey != "" {
		notifyToast(w, "ok", h.T(r, toastKey))
	}
	h.draftPanel(w, r, sess)
}

// approveDraft sends a pending draft — verbatim, or with the human
// edit the review form carried (the agent records the correction as a
// learned preference). Success re-renders the drafts panel; failure
// rides the panel-error contract so the banner lands where the owner
// looks.
func (h *handlers) approveDraft(w http.ResponseWriter, r *http.Request) {
	h.textAgentPanelAction(w, r, "drafts.approve", "toast.messageSent", "approve", func(ctx context.Context) error {
		_, err := h.deps.TextAgent.Approve(ctx, r.PathValue("id"), r.FormValue("text"))
		return err
	})
}

// discardDraft drops a pending draft without sending.
func (h *handlers) discardDraft(w http.ResponseWriter, r *http.Request) {
	h.textAgentPanelAction(w, r, "drafts.discard", "", "discard", func(ctx context.Context) error {
		return h.deps.TextAgent.Discard(ctx, r.PathValue("id"))
	})
}

// aiDraft is the compose button: the signed-in owner asks the agent for
// an on-demand draft for the conversation at hand (the `to` the
// composer carries plus whatever hint is already typed). The answer
// round-trips into the composer as a prefill — nothing is sent until
// the owner presses Send, exactly like a hand-typed reply.
func (h *handlers) aiDraft(w http.ResponseWriter, r *http.Request) {
	sess, to, ok := h.requireMultipartTo(w, r, views.TabMessages, "err.invalidTo")
	if !ok {
		return
	}
	if !h.textAgentGate(w, r) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), textAgentDraftTimeout)
	defer cancel()
	draft, err := h.deps.TextAgent.DraftFor(ctx, to.String(), r.FormValue("body"))
	if err != nil {
		status, detail := h.textAgentActionError(r, err)
		h.renderPanelError(w, r, sess, views.TabMessages, status, h.T(r, "compose.ai")+": "+detail)
		return
	}
	// A thread-scoped ask (the reply composer's button carries
	// ?thread=) re-opens the conversation with the draft in the reply
	// box; the new-conversation ask lands it in the compose form.
	if threadParam := r.URL.Query().Get("thread"); threadParam != "" {
		threadID, err := domain.ParseThreadID(threadParam)
		if err != nil {
			h.notFound(w, r)
			return
		}
		component, err := h.threadPanelPrefilled(r, sess, threadID, 0, draft.Text)
		if err != nil {
			h.internalError(w, r, "load conversation", err)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := component.Render(r.Context(), w); err != nil {
			http.Error(w, "render error", http.StatusInternalServerError)
		}
		return
	}
	component, err := h.messagesPanelPrefilled(r, sess, draft.Text)
	if err != nil {
		h.internalError(w, r, "load messages", err)
		return
	}
	renderHTML(w, r, component)
}

// setDraftMode is the drafts panel's auto-reply switch: "reset" drops the
// agent-side runtime override and returns to the deployment's configured
// mode; any other value pins the mode the agent persists until reset. The
// safety gates are unchanged — the mode only decides whether a confident
// draft may send itself.
func (h *handlers) setDraftMode(w http.ResponseWriter, r *http.Request) {
	h.textAgentPanelAction(w, r, "drafts.mode.label", "drafts.mode.changed", "mode", func(ctx context.Context) error {
		var err error
		if r.FormValue("mode") == "reset" {
			_, err = h.deps.TextAgent.ResetMode(ctx)
		} else {
			_, err = h.deps.TextAgent.SetMode(ctx, r.FormValue("mode"))
		}
		return err
	})
}
