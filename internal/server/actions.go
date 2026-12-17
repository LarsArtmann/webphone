package server

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/larsartmann/go-error-family"
	"github.com/larsartmann/webphone/internal/domain"
	"github.com/larsartmann/webphone/internal/errwrap"
	"github.com/larsartmann/webphone/internal/fax"
	"github.com/larsartmann/webphone/internal/gateway"
	"github.com/larsartmann/webphone/internal/messaging"
	"github.com/larsartmann/webphone/internal/readmodels"
	"github.com/larsartmann/webphone/internal/server/api"
	"github.com/larsartmann/webphone/internal/session"
	"github.com/larsartmann/webphone/internal/store"
	"github.com/larsartmann/webphone/internal/vcard"
	"github.com/larsartmann/webphone/internal/web/views"
)

// uploadLimit bounds multipart bodies (5 attachments + a PDF fit easily).
const uploadLimit = 60 << 20

// uploadBodyLimit is the hard ceiling on the raw request body: the
// upload envelope (uploadLimit) plus ~1 MB of multipart boundaries
// and text fields. ParseMultipartForm's argument is only a MEMORY
// threshold (parts spill to disk beyond it), so without MaxBytesReader
// an authenticated client could stream an unbounded body to disk.
const uploadBodyLimit = uploadLimit + 1<<20

// attachmentMimeType prefers the client-declared part type but falls
// back to content sniffing when the declaration is missing or is the
// generic octet-stream default (browsers send real types for file
// inputs; curl and programmatic posts do not). The inline image
// thumbnails key on the image MIME family, so a mislabeled upload would
// silently lose its preview. (No star-slash in comments: cqrs-lint's
// suppression scanner miscounts a slash-star inside a line comment as a
// block-comment opener and goes inert for the rest of the file.)
func attachmentMimeType(fh *multipart.FileHeader, content []byte) string {
	declared := fh.Header.Get("Content-Type")
	if declared != "" && declared != "application/octet-stream" {
		return declared
	}
	return http.DetectContentType(content)
}

// sendMessage handles the composer forms (new conversation and reply).
func (h *handlers) sendMessage(w http.ResponseWriter, r *http.Request) {
	sess, ok := h.requireSessionMultipart(w, r)
	if !ok {
		return
	}

	// The destination is derived, never trusted: a reply addresses its
	// own thread's stored remote (any network); a new conversation rides
	// the network the ADDRESS SHAPE names — a chat-network address
	// (@local:server matrix, 05… session) routes through the sender
	// registry, everything else is the sms lane (ParseComposedAddress).
	threadParam := r.URL.Query().Get("thread")
	var to domain.Address
	var threadID domain.ThreadID
	if threadParam != "" {
		id, err := domain.ParseThreadID(threadParam)
		if err != nil {
			h.notFound(w, r)
			return
		}
		threadID = id
		thread, err := h.deps.Messaging.ResolveThread(r.Context(), sess.Extension, threadID)
		if err != nil {
			h.notFound(w, r)
			return
		}
		to = thread.Remote
	} else {
		parsed, err := domain.ParseComposedAddress(r.FormValue("to"))
		if err != nil {
			h.renderPanelError(w, r, sess, views.TabMessages, http.StatusUnprocessableEntity, h.T(r, "err.invalidTo"))
			return
		}
		to = parsed
	}

	uploads := make([]domain.AttachmentContent, 0)
	for _, fileHeader := range r.MultipartForm.File["attachment"] {
		file, err := fileHeader.Open()
		if err != nil {
			h.renderPanelError(w, r, sess, views.TabMessages, http.StatusUnprocessableEntity, h.T(r, "err.attachmentRead"))
			return
		}
		content, readErr := io.ReadAll(io.LimitReader(file, messaging.MaxAttachmentSize+1))
		//cqrs-lint:ignore(C015,C023) best-effort close: nothing left to act on after the primary error surfaces below
		_ = file.Close() //nolint:erraudit // close-after-use: nothing left to do on failure
		if readErr != nil || int64(len(content)) > messaging.MaxAttachmentSize {
			h.renderPanelError(w, r, sess, views.TabMessages, http.StatusUnprocessableEntity, h.T(r, "err.attachmentLarge"))
			return
		}
		uploads = append(uploads, domain.AttachmentContent{
			Name:     fileHeader.Filename,
			MimeType: attachmentMimeType(fileHeader, content),
			Bytes:    content,
		})
	}

	if _, err := h.deps.Messaging.Send(r.Context(), sess.Extension, to, r.FormValue("body"), uploads); err != nil {
		h.sendFailure(w, r, sess, views.TabMessages, err, "message", sendFailureKeys{
			rejected:  "err.messageRejected",
			transport: "err.messageTransport",
		})
		return
	}

	// Reply keeps the thread open; a new conversation returns to the list.
	// threadID was parsed once at the door above; a reply never re-parses.
	if threadParam != "" {
		component, err := h.threadPanel(r, sess, threadID, 0)
		if err != nil {
			h.internalError(w, r, "load conversation", err)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		notifyToast(w, "ok", h.T(r, "toast.messageSent"))
		if err := component.Render(r.Context(), w); err != nil {
			http.Error(w, "render error", http.StatusInternalServerError)
		}
		return
	}
	notifyToast(w, "ok", h.T(r, "toast.messageSent"))
	h.partial(w, r, tabFromPath("/messages"))
}

// sendFax handles the fax upload form.
func (h *handlers) sendFax(w http.ResponseWriter, r *http.Request) {
	sess, to, ok := h.requireMultipartTo(w, r, views.TabFax, "err.invalidFaxTo")
	if !ok {
		return
	}
	file, header, err := r.FormFile("document")
	if err != nil {
		h.renderPanelError(w, r, sess, views.TabFax, http.StatusUnprocessableEntity, h.T(r, "err.attachPDF"))
		return
	}
	pdf, readErr := io.ReadAll(io.LimitReader(file, fax.MaxPDFSize+1))
	//cqrs-lint:ignore(C015,C023) best-effort close: nothing left to act on after the primary error surfaces below
	_ = file.Close() //nolint:erraudit // close-after-use: nothing left to do on failure
	if readErr != nil || int64(len(pdf)) > fax.MaxPDFSize {
		h.renderPanelError(w, r, sess, views.TabFax, http.StatusUnprocessableEntity, h.T(r, "err.pdfLarge"))
		return
	}

	if _, err := h.deps.Fax.Send(r.Context(), sess.Extension, to, header.Filename, pdf); err != nil {
		h.sendFailure(w, r, sess, views.TabFax, err, "fax", sendFailureKeys{
			rejected:  "err.faxRejected",
			transport: "err.faxTransport",
		})
		return
	}
	notifyToast(w, "ok", h.T(r, "toast.faxSent"))
	h.partial(w, r, tabFromPath("/fax"))
}

// faxIDScope is the fax lane's shared prologue: the session gate plus
// the path's fax-id parse (an unparsable id is the plain 404 — it never
// reaches the store). ok=false means the response is already answered.
func (h *handlers) faxIDScope(w http.ResponseWriter, r *http.Request) (session.Session, domain.FaxID, bool) {
	sess, ok := h.RequireSession(w, r)
	if !ok {
		return session.Session{}, domain.FaxID{}, false
	}
	faxID, err := domain.ParseFaxID(r.PathValue("id"))
	if err != nil {
		h.notFound(w, r)
		return session.Session{}, domain.FaxID{}, false
	}
	return sess, faxID, true
}

// resendFax re-submits a failed outbound fax's stored document as a new
// job (the original row stays as evidence); the refreshed panel answers.
func (h *handlers) resendFax(w http.ResponseWriter, r *http.Request) {
	sess, faxID, ok := h.faxIDScope(w, r)
	if !ok {
		return
	}
	// Owner-scoped pre-fetch: a missing or foreign id is a plain 404
	// (same as faxDocument), never a send-failure family verdict.
	if _, err := h.deps.Fax.Get(r.Context(), sess.Extension, faxID); err != nil {
		h.notFound(w, r)
		return
	}
	if _, err := h.deps.Fax.Resend(r.Context(), sess.Extension, faxID); err != nil {
		h.sendFailure(w, r, sess, views.TabFax, err, "fax", sendFailureKeys{
			rejected:  "err.faxRejected",
			transport: "err.faxTransport",
		})
		return
	}
	notifyToast(w, "ok", h.T(r, "toast.faxSent"))
	h.partial(w, r, tabFromPath("/fax"))
}

// faxDocument streams a job's PDF (session-gated).
func (h *handlers) faxDocument(w http.ResponseWriter, r *http.Request) {
	sess, faxID, ok := h.faxIDScope(w, r)
	if !ok {
		return
	}
	job, err := h.deps.Fax.Get(r.Context(), sess.Extension, faxID)
	if err != nil && h.isAdminSession(sess) {
		// The admin surface's read-only stream: the owner-scoped lookup
		// misses another line's job by design; an admin session may read
		// it across owners.
		job, err = h.deps.Faxes.GetAny(r.Context(), faxID)
	}
	if err != nil {
		h.notFound(w, r)
		return
	}
	document, err := h.deps.Fax.Document(job)
	if err != nil {
		http.Error(w, "document missing", http.StatusGone)
		return
	}
	defer func() { _ = document.Close() }() //nolint:erraudit // read-side close on defer; nothing left to act on
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=%q", "fax-"+job.ID.String()+".pdf"))
	if _, err := io.Copy(w, document); err != nil {
		slog.WarnContext(r.Context(), "fax document stream broke mid-response", "error", err)
	}
}

// attachment streams one MMS attachment (session-gated, owner-scoped).
func (h *handlers) attachment(w http.ResponseWriter, r *http.Request) {
	sess, ok := h.RequireSession(w, r)
	if !ok {
		return
	}
	attachmentID, err := domain.ParseAttachmentID(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	attachment, err := h.deps.Messaging.AttachmentByID(r.Context(), sess.Extension, attachmentID)
	if err != nil && h.isAdminSession(sess) {
		// The admin surface's read-only stream: same cross-owner fallback
		// as the fax document above.
		attachment, err = h.deps.Messaging.AttachmentByIDAny(r.Context(), attachmentID)
	}
	if err != nil {
		http.NotFound(w, r)
		return
	}
	file, err := h.deps.Messaging.OpenAttachment(attachment.Path)
	if err != nil {
		http.Error(w, "attachment missing", http.StatusGone)
		return
	}
	defer func() { _ = file.Close() }() //nolint:erraudit // read-side close on defer; nothing left to act on
	w.Header().Set("Content-Type", attachment.MimeType)
	w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=%q", attachment.Name))
	if _, err := io.Copy(w, file); err != nil {
		slog.WarnContext(r.Context(), "attachment stream broke mid-response", "error", err)
	}
}

// requireVoicemailMessage is the shared door of the voicemail write lanes:
// the session and the message id every lane needs, with each failure
// answer already written.
func (h *handlers) requireVoicemailMessage(w http.ResponseWriter, r *http.Request) (session.Session, string, bool) {
	sess, ok := h.RequireSession(w, r)
	if !ok {
		return session.Session{}, "", false
	}
	uuid := strings.TrimSpace(r.URL.Query().Get("uuid"))
	if uuid == "" {
		http.Error(w, "missing message id", http.StatusBadRequest)
		return session.Session{}, "", false
	}
	return sess, uuid, true
}

// deleteVoicemail removes a message through the phone API.
func (h *handlers) deleteVoicemail(w http.ResponseWriter, r *http.Request) {
	sess, uuid, ok := h.requireVoicemailMessage(w, r)
	if !ok {
		return
	}
	if err := h.deps.PhoneAPI.DeleteVoicemail(r.Context(), sess.PBXCredentials(), uuid); err != nil {
		h.renderPanelError(w, r, sess, views.TabVoicemail, http.StatusBadGateway, h.T(r, "vm.deleteFailed"))
		return
	}
	h.mailboxWritten(w, r, sess, h.T(r, "toast.voicemailDeleted"))
}

// setVoicemailRead sets one message's read state on the PBX. The DESIRED state rides ?read= (the thread-flag
// `on=N` convention), so a retry re-asserts the same state instead of toggling past it. An htmx caller
// gets the re-rendered panel; a plain fetch (the shell's and island's play-marks-read lanes) gets a terse
// answer: nothing on screen should swap mid-playback, and the nudge below re-renders every open voicemail panel anyway.
func (h *handlers) setVoicemailRead(w http.ResponseWriter, r *http.Request) {
	sess, uuid, ok := h.requireVoicemailMessage(w, r)
	if !ok {
		return
	}
	err := h.deps.PhoneAPI.SetVoicemailRead(r.Context(), sess.PBXCredentials(), uuid, r.URL.Query().Get("read") == "1")
	if r.Header.Get("HX-Request") != "true" {
		h.ackVoicemailWrite(w, sess, err, h.T(r, "vm.readFailed"))
		return
	}
	if err != nil {
		h.renderPanelError(w, r, sess, views.TabVoicemail, http.StatusBadGateway, h.T(r, "vm.readFailed"))
		return
	}
	h.mailboxWritten(w, r, sess, "")
}

// markAllVoicemailRead sets every unread message of the session's mailbox
// to read. Each message is one PBX write, so the verdict is COUNTED: a
// partial run says exactly how many messages it saved, and the failures
// stay retryable — the next run lists whatever is still unread.
func (h *handlers) markAllVoicemailRead(w http.ResponseWriter, r *http.Request) {
	sess, ok := h.RequireSession(w, r)
	if !ok {
		return
	}
	creds := sess.PBXCredentials()
	page, err := h.deps.PhoneAPI.VoicemailMessages(r.Context(), creds)
	if err != nil {
		h.renderPanelError(w, r, sess, views.TabVoicemail, http.StatusBadGateway, h.T(r, "vm.unreachable"))
		return
	}
	var marked, failed int
	for _, msg := range page.Messages {
		if msg.Read {
			continue
		}
		if err := h.deps.PhoneAPI.SetVoicemailRead(r.Context(), creds, msg.UUID, true); err != nil {
			failed++
			slog.WarnContext(r.Context(), "voicemail mark-read failed", "error", err, "uuid", msg.UUID)
			continue
		}
		marked++
	}
	if failed > 0 {
		// The rows that DID flip are real: nudge before the error lands so
		// the re-render shows them saved beside the honest partial verdict.
		h.deps.Hubs.Publish(sess.Extension, sseEventVoicemail, "")
		h.renderPanelError(w, r, sess, views.TabVoicemail, http.StatusBadGateway,
			fmt.Sprintf(h.T(r, "vm.readAllPartial"), marked, marked+failed))
		return
	}
	h.mailboxWritten(w, r, sess, h.T(r, "toast.voicemailAllRead"))
}

// mailboxWritten finishes a successful voicemail write the same way every
// time: the extension's "voicemail" SSE nudge (payload-less — every open
// voicemail panel re-fetches its partial on receipt), the lane's toast,
// then the caller's own re-rendered panel.
func (h *handlers) mailboxWritten(w http.ResponseWriter, r *http.Request, sess session.Session, toast string) {
	h.deps.Hubs.Publish(sess.Extension, sseEventVoicemail, "")
	if toast != "" {
		notifyToast(w, "ok", toast)
	}
	h.partial(w, r, tabFromPath("/voicemail"))
}

// ackVoicemailWrite answers a non-htmx voicemail write: 204 on success, a terse 502 on failure.
// The nudge is published either way: the mailbox may have moved under the request (the message
// was deleted from the handset), and the re-fetch shows what is true now.
func (h *handlers) ackVoicemailWrite(w http.ResponseWriter, sess session.Session, err error, failure string) {
	h.deps.Hubs.Publish(sess.Extension, sseEventVoicemail, "")
	if err != nil {
		http.Error(w, failure, http.StatusBadGateway)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// saveContact upserts a personal contact.
func (h *handlers) saveContact(w http.ResponseWriter, r *http.Request) {
	sess, ok := h.RequireSession(w, r)
	if !ok {
		return
	}
	// FormValue transparently handles urlencoded AND multipart bodies.
	name := r.FormValue("name")
	if len(name) > domain.MaxContactNameLength {
		http.Error(w, "the contact name is too long", http.StatusUnprocessableEntity)
		return
	}
	phone, err := domain.ParsePhone(r.FormValue("number"))
	if err != nil {
		http.Error(w, "enter a valid number", http.StatusUnprocessableEntity)
		return
	}
	contact := domain.Contact{
		ID:        domain.GenerateContactID(),
		Owner:     sess.Extension,
		Name:      name,
		Phone:     phone,
		CreatedAt: time.Now(),
	}
	if err := h.deps.Contacts.Save(r.Context(), contact); err != nil {
		api.ContactSaveFailed(w)
		return
	}
	h.NotifyContactsChanged(sess.Extension)
	notifyToast(w, "ok", h.T(r, "toast.contactSaved"))
	h.partial(w, r, tabFromPath("/contacts"))
}

// NotifyContactsChanged nudges the extension's other surfaces (open
// Contacts tab, the island's contacts dropdown) with the payload-less
// "contacts" SSE event — the voicemail-nudge pattern: both consumers
// re-fetch with their own session credentials instead of trusting a
// push payload. A missing hub wiring (fuzz/minimal harnesses) skips
// the push: one lost nudge is cosmetic, the next mutation catches up.
// Exported as the api.Server seam leg for the carved contacts API.
func (h *handlers) NotifyContactsChanged(extension domain.Extension) {
	if h.deps.Hubs == nil {
		return
	}
	h.deps.Hubs.Publish(extension, sseEventContacts, "")
}

// NotifyCallNotesChanged nudges the extension's surfaces with the
// payload-less "notes" SSE event (the post-call note save path). Same shape as
// the contacts nudge: the payload carries no note text, because the note is
// reachable only through the owner's own session.
func (h *handlers) NotifyCallNotesChanged(extension domain.Extension) {
	if h.deps.Hubs == nil {
		return
	}
	h.deps.Hubs.Publish(extension, sseEventNotes, "")
}

// deleteContact removes a personal contact.
func (h *handlers) deleteContact(w http.ResponseWriter, r *http.Request) {
	sess, ok := h.RequireSession(w, r)
	if !ok {
		return
	}
	contactID, err := domain.ParseContactID(r.URL.Query().Get("id"))
	if err != nil {
		h.notFound(w, r)
		return
	}
	if err := h.deps.Contacts.Delete(r.Context(), sess.Extension, contactID); err != nil {
		h.notFound(w, r)
		return
	}
	h.NotifyContactsChanged(sess.Extension)
	notifyToast(w, "ok", h.T(r, "toast.contactDeleted"))
	h.partial(w, r, tabFromPath("/contacts"))
}

// saveSnippet adds (or, with a stale id, replaces) one reply snippet
// from the Settings tab (M21). Empty bodies and the cap answer 422 with
// operator copy; success re-renders the settings partial (toast +
// partial, the saveContact epilogue).
func (h *handlers) saveSnippet(w http.ResponseWriter, r *http.Request) {
	sess, ok := h.RequireSession(w, r)
	if !ok {
		return
	}
	body := strings.TrimSpace(r.FormValue("body"))
	if body == "" {
		http.Error(w, "the snippet text is empty", http.StatusUnprocessableEntity)
		return
	}
	if len(body) > domain.MaxBodyLength {
		http.Error(w, "the snippet is too long", http.StatusUnprocessableEntity)
		return
	}
	snippet := domain.Snippet{
		ID:        domain.GenerateSnippetID(),
		Owner:     sess.Extension,
		Body:      body,
		Quick:     r.FormValue("quick") == "1",
		CreatedAt: time.Now(),
	}
	if err := h.deps.Snippets.Save(r.Context(), snippet); err != nil {
		if errors.Is(err, readmodels.ErrSnippetListFull) {
			http.Error(w, "snippet list is full — delete one first", http.StatusUnprocessableEntity)
			return
		}
		http.Error(w, "could not save the snippet", http.StatusInternalServerError)
		return
	}
	notifyToast(w, "ok", h.T(r, "toast.snippetSaved"))
	h.partial(w, r, tabFromPath("/settings"))
}

// deleteSnippet removes one reply snippet (owner-scoped; a miss is 404).
func (h *handlers) deleteSnippet(w http.ResponseWriter, r *http.Request) {
	sess, ok := h.RequireSession(w, r)
	if !ok {
		return
	}
	snippetID, err := domain.ParseSnippetID(r.URL.Query().Get("id"))
	if err != nil {
		h.notFound(w, r)
		return
	}
	if err := h.deps.Snippets.Delete(r.Context(), sess.Extension, snippetID); err != nil {
		h.notFound(w, r)
		return
	}
	notifyToast(w, "ok", h.T(r, "toast.snippetDeleted"))
	h.partial(w, r, tabFromPath("/settings"))
}

// countUnread sums unread messages across threads for the nav badge,
// served from the short-TTL cache; every unread mutation drops its
// extension's entry (send, inbound webhook, mark-read), so the badge is
// recomputed only for real changes or after the TTL.
func (h *handlers) countUnread(r *http.Request, sess session.Session) int {
	if total, ok := h.unread.get(sess.Extension); ok {
		return total
	}
	threads, err := h.deps.Messaging.Threads(r.Context(), sess.Extension)
	if err != nil {
		// Badge-only degradation: zero is the honest "cannot count" answer
		// for a nav badge, but the failure is logged so a store outage is
		// visible beyond a quietly dark badge (the error-path owner rule).
		// The empty result is NOT cached — the next render recomputes.
		slog.WarnContext(r.Context(), "unread badge count failed", "error", err)
		return 0
	}
	total := 0
	for _, summary := range threads {
		// Mute suppresses the attention surface, never the truth (design
		// D8): the unread counter in the thread view stays honest, the
		// nav badge stops counting what the user asked not to hear about.
		if summary.Thread.Muted {
			continue
		}
		total += summary.Thread.Unread
	}
	h.unread.put(sess.Extension, total)
	return total
}

// countVoicemail reads the new-message count through the phone API.
func (h *handlers) countVoicemail(r *http.Request, sess session.Session) int {
	if !h.deps.PhoneAPI.Enabled() {
		return 0
	}
	summary, err := h.deps.PhoneAPI.VoicemailSummary(r.Context(), sess.PBXCredentials())
	if err != nil {
		// Same badge-only degradation as countUnread: zero on failure, the
		// failure logged, nothing cached.
		slog.WarnContext(r.Context(), "voicemail badge count failed", "error", err)
		return 0
	}
	return summary.New
}

// sendFailureKeys bundles the per-lane i18n keys of the send failure
// surfaces; message and fax share one classification ladder.
type sendFailureKeys struct {
	rejected  string // formats with the provider's refusal detail
	transport string // the system-side copy carrying the retry advice
}

// classifyForUser maps a send-path failure to its user-facing HTTP
// status: the family decides — Rejection (including a provider's own
// 4xx refusal: user-actionable content or destination, send-failure
// train E) is a 422 the caller can act on, every system-side family is
// a 502 whose transport copy carries the retry advice. A provider 5xx
// ANSWER classifies Transient by its own status
// (gateway.ErrProviderRejected.ErrorFamily), so it lands on the 502
// transport arm, never on the refusal arm. ErrInvalidSend/
// ErrInvalidFax never reach this function — their fast path renders
// the service's own reason at 422. Family.HTTPStatus() is the
// rejected alternative: its canonical mapping (Rejection→400,
// Transient/Infrastructure→503, Corruption/Orchestration→500) would
// downgrade a fixable refusal to a bare 400 and scatter the
// system-side families across 500/503, losing the one 502 that names
// the upstream gateway seam; the pinned two-value contract stays.
func classifyForUser(err error) int {
	if errorfamily.Classify(err) == errorfamily.Rejection {
		return http.StatusUnprocessableEntity
	}

	return http.StatusBadGateway
}

// sendFailure is the ONE failure→feedback ladder for outbound sends
// (SUPERB error-excellence T04): typed fast paths keep the authored copy
// (service validation reasons, provider refusal details — both pinned by
// tests), the family switch decides status and copy for everything else.
// Rendered strings are byte-identical to the per-handler ladders it
// replaced; the family is logged so an unclassified error is visible.
func (h *handlers) sendFailure(
	w http.ResponseWriter, r *http.Request, sess session.Session, tab views.Tab, err error, lane string, k sendFailureKeys,
) {
	if invalid, ok := errors.AsType[*messaging.ErrInvalidSend](err); ok {
		h.renderPanelError(w, r, sess, tab, http.StatusUnprocessableEntity, invalid.Reason)
		return
	}
	if invalid, ok := errors.AsType[*fax.ErrInvalidFax](err); ok {
		h.renderPanelError(w, r, sess, tab, http.StatusUnprocessableEntity, invalid.Reason)
		return
	}
	if rejected, ok := errors.AsType[*gateway.ErrProviderRejected](err); ok && errorfamily.Classify(err) == errorfamily.Rejection {
		// The provider ANSWERED with an actionable 4xx refusal (invalid
		// destination, provider policy) — the gateway itself is fine.
		// Surface the reason at 422 (send-failure train E): a refusal
		// the user can fix is input feedback, not a system fault; the
		// generic transport banner would misdiagnose a working system
		// (2026-09-21 self-send burn). A provider 5xx answer falls to
		// the system-side arm below — their side is failing, so the
		// transport copy and the transient family are the honest story.
		slog.WarnContext(r.Context(), lane+" send rejected by provider", "status", rejected.Status,
			"family", errorfamily.Classify(err).String())
		h.renderPanelError(w, r, sess, tab, http.StatusUnprocessableEntity, fmt.Sprintf(h.T(r, k.rejected), rejected.Detail)) //nolint:branching-flow // i18n key plumbing: sendFailureKeys lanes carry copy keys by design
		return
	}
	// System-side failure: the send is safe in the thread as failed; the
	// detail stays in the log (gateway errors can carry internal URLs)
	// while the user gets reassurance + a retry path. The family rides
	// the log attrs (errorfamily.LogErrorContext: family/code/retryable)
	// so an unclassified error (defaults to transient) is visible
	// without changing what the user sees.
	errorfamily.LogErrorContext(r.Context(), errwrap.Errorf("%s send gateway failure: %w", lane, err), nil)
	h.renderPanelError(w, r, sess, tab, classifyForUser(err), h.T(r, k.transport)) //nolint:branching-flow // i18n key plumbing (see k.rejected above)
}

// renderPanelError re-renders a tab with an error banner appended — the
// failure lands inside the region the user is looking at, not on a blank
// page.
func (h *handlers) renderPanelError(
	w http.ResponseWriter, r *http.Request, sess session.Session, tab views.Tab, status int, message string,
) {
	notifyToast(w, "error", message) // header rides along with the re-rendered panel
	component, err := h.tabComponent(r, tab, sess)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err != nil {
		http.Error(w, message, status)
		return
	}
	w.WriteHeader(status)
	if err := component.Render(r.Context(), w); err != nil {
		return
	}
	if _, err := fmt.Fprintf(w, `<p class="wp-error" role="alert">%s</p>`, templ.EscapeString(message)); err != nil {
		slog.WarnContext(r.Context(), "error banner write failed after committed response", "error", err)
	}
}

// markThreadRead records the read marker for one thread — the live-swap
// path: an SSE `thread` push replaces an open conversation's transcript
// without a GET, so the client marks read explicitly (the badge must not
// stay lit for the conversation on screen). Idempotent by store contract.
func (h *handlers) markThreadRead(w http.ResponseWriter, r *http.Request) {
	sess, threadID, ok := h.requireThread(w, r, http.NotFound)
	if !ok {
		return
	}
	if err := h.deps.Messaging.MarkRead(r.Context(), sess.Extension, threadID); err != nil {
		http.Error(w, "could not mark read", http.StatusInternalServerError)
		return
	}
	h.unread.Drop(sess.Extension)
	w.WriteHeader(http.StatusNoContent)
}

// threadFlagActions maps the action path segment onto the store flag
// (M22): one handler, three spellings, routed by POST /messages/{id}/{flag}.
var threadFlagActions = map[string]readmodels.ThreadFlag{
	"pin":     readmodels.FlagPinned,
	"archive": readmodels.FlagArchived,
	"mute":    readmodels.FlagMuted,
}

// setThreadFlag pins, archives or mutes a thread — or clears the flag
// (the row's button posts the DESIRED state: a pinned row renders the
// unpin button). The messaging service persists and fires the list-only
// SSE nudge, so every open Messages tab re-renders its list; the unread
// cache drops because mute changes what the nav badge counts. A toggle
// from the OPEN thread's head targets #wp-thread-head (outerHTML swap):
// the response is the freshly rendered head, so its buttons flip to the
// confirmed state without disturbing the transcript or a reply draft;
// row buttons swap nothing and answer 204 (the nudge owns their
// refresh). English error copy per the service policy; every miss is a
// plain 404 (owner scoping).
func (h *handlers) setThreadFlag(w http.ResponseWriter, r *http.Request) {
	sess, ok := h.RequireSession(w, r)
	if !ok {
		return
	}
	flag, known := threadFlagActions[r.PathValue("flag")]
	if !known {
		h.notFound(w, r)
		return
	}
	threadID, err := domain.ParseThreadID(r.PathValue("id"))
	if err != nil {
		h.notFound(w, r)
		return
	}
	on := r.FormValue("on") == "1"
	if err := h.deps.Messaging.SetThreadFlag(r.Context(), sess.Extension, threadID, flag, on); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			h.notFound(w, r)
			return
		}
		http.Error(w, "could not update the thread", http.StatusInternalServerError)
		return
	}
	h.unread.Drop(sess.Extension)
	if r.Header.Get("HX-Target") == "wp-thread-head" {
		thread, _, threadErr := h.deps.Messaging.Thread(r.Context(), sess.Extension, threadID)
		if threadErr != nil {
			h.notFound(w, r)
			return
		}
		contacts := h.crmDirectory(r.Context(), sess.Extension, []string{thread.Remote.String()})
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if renderErr := views.ThreadHead(views.ThreadViewProps{
			Thread: thread, CRM: contacts, Lang: h.lang(r),
		}).Render(r.Context(), w); renderErr != nil {
			http.Error(w, "render error", http.StatusInternalServerError)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// RequireSession gates a handler behind the signed-in extension; on
// failure it has already written the error response. Handlers keep their
// own gate (rather than relying on route middleware) so they are safe by
// construction no matter how they are wired.
func (h *handlers) RequireSession(w http.ResponseWriter, r *http.Request) (session.Session, bool) {
	sess, ok := session.From(r.Context())
	if !ok {
		http.Error(w, session.SignInFirst, http.StatusUnauthorized)
		return session.Session{}, false
	}
	return sess, true
}

// AuditAgent routes the JSON lane's agent-action audit lines through
// the api.Server seam (issue #8's automatic review audits from the api
// package); agentAudit stays the ONE vocabulary home (line + durable
// row). actorEmail is the session's login identity when it has one
// (multi-user substrate); extension always rides its own attr.
func (h *handlers) AuditAgent(event, actorEmail, extension, draftID, outcome string) {
	h.agentAudit(event, actorEmail, extension, draftID, outcome)
}

// requireThread resolves the live session and the {id} path thread in one
// prologue. missing picks the surface's own not-found answer: a bare
// http.NotFound for JSON callers, h.notFound for the HTMX shell.
func (h *handlers) requireThread(
	w http.ResponseWriter, r *http.Request, missing func(http.ResponseWriter, *http.Request),
) (session.Session, domain.ThreadID, bool) {
	sess, ok := h.RequireSession(w, r)
	if !ok {
		return session.Session{}, domain.ThreadID{}, false
	}
	threadID, err := domain.ParseThreadID(r.PathValue("id"))
	if err != nil {
		missing(w, r)
		return session.Session{}, domain.ThreadID{}, false
	}
	return sess, threadID, true
}

// requireSessionMultipart parses a multipart action form for the signed-in
// extension; on failure it has already written the error response.
//
// The body cap stays HERE deliberately (not an httputil.MaxBodySize route
// mount): this helper is the ONE home for every multipart action route
// (fax send/resend, message attachments, voicemail delete, contacts
// import) — per-route mounts would re-scatter the cap this helper
// unified; the stdlib wrap is the mechanism, uploadBodyLimit the one
// fact. Ruled 2026-11-04 (MaxBodySize consolidation train).
func (h *handlers) requireSessionMultipart(w http.ResponseWriter, r *http.Request) (session.Session, bool) {
	sess, ok := h.RequireSession(w, r)
	if !ok {
		return session.Session{}, false
	}
	r.Body = http.MaxBytesReader(w, r.Body, uploadBodyLimit)
	if err := r.ParseMultipartForm(uploadLimit); err != nil {
		http.Error(w, "could not read the form: "+err.Error(), http.StatusBadRequest)
		return session.Session{}, false
	}
	return sess, true
}

// requireMultipartTo parses a multipart action form and its "to" number
// for the signed-in extension; on failure it has already written the
// error response.
func (h *handlers) requireMultipartTo(
	w http.ResponseWriter, r *http.Request, tab views.Tab, invalidToKey string,
) (session.Session, domain.Phone, bool) {
	sess, ok := h.requireSessionMultipart(w, r)
	if !ok {
		return session.Session{}, domain.Phone{}, false
	}
	to, err := domain.ParsePhone(r.FormValue("to"))
	if err != nil {
		h.renderPanelError(w, r, sess, tab, http.StatusUnprocessableEntity, h.T(r, invalidToKey))
		return session.Session{}, domain.Phone{}, false
	}
	return sess, to, true
}

// importContacts ingests an uploaded vCard file: every card with a
// valid number is upserted (same number = rename), invalid numbers are
// skipped so one bad row cannot block the import.
func (h *handlers) importContacts(w http.ResponseWriter, r *http.Request) {
	sess, ok := h.requireSessionMultipart(w, r)
	if !ok {
		return
	}
	file, header, err := r.FormFile("vcard")
	if err != nil {
		h.renderPanelError(w, r, sess, views.TabContacts, http.StatusUnprocessableEntity, h.T(r, "contacts.attachVCF"))
		return
	}
	data, readErr := io.ReadAll(io.LimitReader(file, 5<<20))
	//cqrs-lint:ignore(C015,C023) best-effort close: nothing left to act on after the primary error surfaces below
	_ = file.Close() //nolint:erraudit // close-after-use: nothing left to do on failure
	if readErr != nil {
		h.renderPanelError(w, r, sess, views.TabContacts, http.StatusUnprocessableEntity, h.T(r, "contacts.readFailed"))
		return
	}

	imported := 0
	skipped, firstSkip := 0, ""
	skip := func(reason string) {
		skipped++
		if firstSkip == "" {
			firstSkip = reason
		}
	}
	for _, card := range vcard.Decode(data) {
		phone, err := domain.ParsePhone(card.Number)
		if err != nil { //nolint:erraudit // batch import: counted + first reason feeds the one-line import log (T05)
			skip("invalid number: " + card.Number)
			continue
		}
		// The dialable alphabet also carries letters (SIP user parts);
		// a vCard number without a single digit can never be dialed.
		if !strings.ContainsAny(phone.String(), "0123456789") {
			skip("no digits: " + card.Number)
			continue
		}
		contact := domain.Contact{
			ID:        domain.GenerateContactID(),
			Owner:     sess.Extension,
			Name:      card.Name,
			Phone:     phone,
			CreatedAt: time.Now(),
		}
		if err := h.deps.Contacts.Save(r.Context(), contact); err != nil { //nolint:erraudit // batch import: counted + first reason (incl. the store error) feeds the one-line import log (T05)
			skipped++
			if firstSkip == "" {
				firstSkip = "store rejected " + phone.String() + ": " + err.Error()
			}
			continue
		}
		imported++
	}
	if skipped > 0 {
		// One line, not one per card: the count sizes the problem, the
		// first reason names it (SUPERB error-excellence T05 — skips are
		// invisible to the operator by design, but never to the log).
		slog.WarnContext(r.Context(), "contacts import skipped cards",
			"skipped", skipped, "imported", imported, "first_reason", firstSkip)
	}
	if imported == 0 {
		// The filename rides RAW: renderPanelError is the one-home HTML
		// escaper for the banner (and notifyToast JSON-encodes for the
		// toast) — pre-escaping here double-rendered as entity literals.
		h.renderPanelError(w, r, sess, views.TabContacts, http.StatusUnprocessableEntity,
			h.T(r, "contacts.importNone.pre")+header.Filename+h.T(r, "contacts.importNone.post"))
		return
	}
	notifyToast(w, "ok", h.T(r, "toast.imported.pre")+strconv.Itoa(imported)+h.T(r, "toast.imported.post"))
	h.NotifyContactsChanged(sess.Extension)
	h.partial(w, r, tabFromPath("/contacts"))
}

// exportContacts streams the extension's personal contacts as vCard.
func (h *handlers) exportContacts(w http.ResponseWriter, r *http.Request) {
	sess, ok := h.RequireSession(w, r)
	if !ok {
		return
	}
	contacts, err := h.deps.Contacts.List(r.Context(), sess.Extension)
	if err != nil {
		http.Error(w, "could not list contacts", http.StatusInternalServerError)
		return
	}
	cards := make([]vcard.Card, 0, len(contacts))
	for _, contact := range contacts {
		cards = append(cards, vcard.Card{Name: contact.Name, Number: contact.Phone.String()})
	}
	w.Header().Set("Content-Type", "text/vcard; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="webphone-contacts.vcf"`)
	if _, err := w.Write(vcard.Encode(cards)); err != nil {
		slog.WarnContext(r.Context(), "contacts export stream broke mid-response", "error", err)
	}
}
