// Package phoneapi serves the island's /phone-api/* calls from
// FreeSWITCH's own state through the pbx seam. It is the Go successor
// of the stack's Python phone API: paths, methods, status codes and
// JSON bodies are the ones that API served, so the island's panels
// (voicemail, history) keep working unchanged. The HTTP wiring (mux,
// middleware chain, flood budgets) stays in internal/server; the
// surface reaches the session gate and the voicemail nudge through the
// narrow Server seam.
package phoneapi

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/larsartmann/go-error-family"
	"github.com/larsartmann/webphone/internal/domain"
	"github.com/larsartmann/webphone/internal/pbx"
	"github.com/larsartmann/webphone/internal/server/hooks"
	"github.com/larsartmann/webphone/internal/session"
)

// Server is the narrow wiring seam the surface rides on, implemented
// by the server's handlers hub: the session gate decides who is
// calling, and the nudge is the one home of the "voicemail" SSE event
// vocabulary. Exported methods so internal/server can implement it.
type Server interface {
	// RequireSession gates a handler on the attached session; on
	// failure it has already written the 401.
	RequireSession(w http.ResponseWriter, r *http.Request) (session.Session, bool)
	// NotifyVoicemail nudges the owner's surfaces with the payload-less
	// "voicemail" SSE event.
	NotifyVoicemail(extension domain.Extension)
}

// Hub is the phone API surface: the native client and the server seam.
type Hub struct {
	client *pbx.Client
	server Server
}

// New wires the surface. The client is nil-safe: an unconfigured phone
// API answers 503 on every route.
func New(client *pbx.Client, server Server) *Hub {
	return &Hub{client: client, server: server}
}

// The shapes the phone API routes accept.
var (
	// phoneAPIUUID is a message id in the path.
	phoneAPIUUID = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	// phoneAPISingleRange is the one Range form the audio route serves
	// partially; any other syntax gives the whole file.
	phoneAPISingleRange = regexp.MustCompile(`^bytes=([0-9]*)-([0-9]*)$`)
	// phoneAPIExtension is the path's extension: digits only.
	phoneAPIExtension = regexp.MustCompile(`^[0-9]+$`)
)

// The write answers, in the key order the Python phone API emitted.
type voicemailReadAnswer struct {
	UUID  string `json:"uuid"`
	Read  bool   `json:"read"`
	New   int    `json:"new"`
	Saved int    `json:"saved"`
}

type voicemailDeleteAnswer struct {
	Deleted string `json:"deleted"`
	New     int    `json:"new"`
	Saved   int    `json:"saved"`
}

// ServePhoneAPI answers one /phone-api/* request. The caller is the
// webphone session: no credential travels in the request, the extension
// comes from the session, and a path extension other than the session's
// is refused.
func (h *Hub) ServePhoneAPI(w http.ResponseWriter, r *http.Request) {
	sess, ok := h.server.RequireSession(w, r)
	if !ok {
		return
	}
	if !h.client.Enabled() {
		w.Header().Set("Retry-After", hooks.RetryAfterHint)
		http.Error(w, "phone api not configured", http.StatusServiceUnavailable)
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/phone-api")
	api := phoneAPI{
		client: h.client,
		creds:  pbx.Credentials{Extension: sess.Extension.String(), Password: sess.Password},
	}
	status := api.serve(w, r, rest)

	// The island polls its voicemail after registration and after each
	// ended call, exactly when a deposit may have landed. Answering the
	// poll's message-list read (and every write) with a "voicemail" nudge
	// keeps an open voicemail tab live without any server-side polling of
	// the PBX. Two reads stay silent because they cannot change what the
	// panel shows: the summary count (the island's poll fires it beside
	// the list read; nudging both re-fetched the panel twice per poll) and
	// the audio byte stream (a media element pulls several ranges per
	// playback, and each one used to re-fetch the panel mid-listen). The
	// nudge carries no payload; the panel re-fetches its partial on
	// receipt.
	if status >= 200 && status < 300 && voicemailNudges(r.Method, rest) {
		h.server.NotifyVoicemail(sess.Extension)
	}
}

// voicemailNudges reports whether a voicemail answer means "the mailbox
// may look different now": the message list and every write do, the
// count probe and the audio stream do not.
func voicemailNudges(method, rest string) bool {
	if !strings.HasPrefix(rest, "/voicemail/") {
		return false
	}
	if method != http.MethodGet {
		return true
	}
	return !strings.HasSuffix(rest, "/summary") && !strings.HasSuffix(rest, "/audio")
}

// phoneAPI is one request's surface over the seam.
type phoneAPI struct {
	client *pbx.Client
	creds  pbx.Credentials
}

// serve routes one request below /phone-api and returns the status it
// answered with.
func (a phoneAPI) serve(w http.ResponseWriter, r *http.Request, rest string) int {
	if rest == "/history" {
		return a.history(w, r)
	}
	parts := strings.Split(strings.TrimPrefix(rest, "/voicemail/"), "/")
	if !strings.HasPrefix(rest, "/voicemail/") || !phoneAPIExtension.MatchString(parts[0]) {
		return phoneAPIError(w, http.StatusNotFound, "not found")
	}
	// The session is the caller: a path naming another extension is the
	// API's own refusal, never that mailbox's data.
	if parts[0] != a.creds.Extension {
		return phoneAPIError(w, http.StatusUnauthorized, "unauthorized")
	}
	return a.voicemail(w, r, parts[1:])
}

func (a phoneAPI) voicemail(w http.ResponseWriter, r *http.Request, tail []string) int {
	isMessage := len(tail) >= 2 && tail[0] == "messages" && phoneAPIUUID.MatchString(tail[1])
	switch {
	case len(tail) == 0 || (len(tail) == 1 && tail[0] == "summary"):
		return a.summary(w, r)
	case len(tail) == 1 && tail[0] == "messages":
		return a.messages(w, r)
	case isMessage && len(tail) == 2 && r.Method == http.MethodDelete:
		return a.delete(w, r, tail[1])
	case isMessage && len(tail) == 3 && tail[2] == "audio" && r.Method == http.MethodGet:
		return a.audio(w, r, tail[1])
	case isMessage && len(tail) == 3 && (tail[2] == "read" || tail[2] == "unread") && r.Method == http.MethodPost:
		return a.mark(w, r, tail[1], tail[2] == "read")
	}
	return phoneAPIError(w, http.StatusNotFound, "not found")
}

func (a phoneAPI) history(w http.ResponseWriter, r *http.Request) int {
	if r.Method != http.MethodGet {
		return phoneAPIError(w, http.StatusNotFound, "not found")
	}
	page, err := a.client.History(r.Context(), a.creds, pbx.HistoryLimit(r.URL.Query().Get("limit")))
	if err != nil {
		return phoneAPIInternalError(w, r, "history", err)
	}
	return writePhoneAPIJSON(w, r, http.StatusOK, page)
}

func (a phoneAPI) summary(w http.ResponseWriter, r *http.Request) int {
	if r.Method != http.MethodGet {
		return phoneAPIError(w, http.StatusNotFound, "not found")
	}
	summary, err := a.client.VoicemailSummary(r.Context(), a.creds)
	if err != nil {
		return phoneAPIInternalError(w, r, "voicemail summary", err)
	}
	return writePhoneAPIJSON(w, r, http.StatusOK, summary)
}

func (a phoneAPI) messages(w http.ResponseWriter, r *http.Request) int {
	if r.Method != http.MethodGet {
		return phoneAPIError(w, http.StatusNotFound, "not found")
	}
	page, err := a.client.VoicemailMessages(r.Context(), a.creds)
	if err != nil {
		return phoneAPIInternalError(w, r, "voicemail messages", err)
	}
	return writePhoneAPIJSON(w, r, http.StatusOK, page)
}

func (a phoneAPI) mark(w http.ResponseWriter, r *http.Request, uuid string, read bool) int {
	if err := a.client.SetVoicemailRead(r.Context(), a.creds, uuid, read); err != nil {
		return a.writeFailed(w, r, err, "update")
	}
	summary, err := a.client.VoicemailSummary(r.Context(), a.creds)
	if err != nil {
		return phoneAPIInternalError(w, r, "voicemail summary after the write", err)
	}
	return writePhoneAPIJSON(w, r, http.StatusOK, voicemailReadAnswer{UUID: uuid, Read: read, New: summary.New, Saved: summary.Saved})
}

func (a phoneAPI) delete(w http.ResponseWriter, r *http.Request, uuid string) int {
	if err := a.client.DeleteVoicemail(r.Context(), a.creds, uuid); err != nil {
		return a.writeFailed(w, r, err, "delete")
	}
	summary, err := a.client.VoicemailSummary(r.Context(), a.creds)
	if err != nil {
		return phoneAPIInternalError(w, r, "voicemail summary after the write", err)
	}
	return writePhoneAPIJSON(w, r, http.StatusOK, voicemailDeleteAnswer{Deleted: uuid, New: summary.New, Saved: summary.Saved})
}

// audio streams one message's recording. The browser's media element
// asks for byte ranges (Safari refuses to play a 200-full-body stream;
// Chrome seeks through 206s), so a single range is answered with 206,
// any other Range syntax with the whole file, and a range past the end
// with the API's own 416 body.
func (a phoneAPI) audio(w http.ResponseWriter, r *http.Request, uuid string) int {
	path, err := a.client.VoicemailAudioPath(r.Context(), a.creds, uuid)
	switch {
	case errors.Is(err, pbx.ErrNoSuchMessage), errorfamily.Code(err) == "pbx.audio.path":
		return phoneAPIError(w, http.StatusNotFound, "no such message")
	case err != nil:
		return phoneAPIInternalError(w, r, "voicemail audio lookup", err)
	}
	file, err := os.Open(filepath.Clean(path))
	if err != nil {
		return phoneAPIError(w, http.StatusNotFound, "audio not found")
	}
	defer func() { _ = file.Close() }() //nolint:erraudit // read-side close on defer; nothing left to act on
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return phoneAPIError(w, http.StatusNotFound, "audio not found")
	}

	rangeHeader := r.Header.Get("Range")
	single, satisfiable := phoneAPIRange(rangeHeader, info.Size())
	if single && !satisfiable {
		w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", info.Size()))
		return phoneAPIError(w, http.StatusRequestedRangeNotSatisfiable, "range not satisfiable")
	}
	if !single {
		r.Header.Del("Range")
	}
	phoneAPICommonHeaders(w)
	w.Header().Set("Content-Type", "audio/wav")
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("Cache-Control", "private, max-age=3600")
	// A zero modtime keeps Last-Modified off the answer: the API never
	// answered a conditional request, and a media element would start
	// receiving 304s it did not before.
	http.ServeContent(w, r, "", time.Time{}, file)
	if single {
		return http.StatusPartialContent
	}
	return http.StatusOK
}

// phoneAPIRange reads one Range header under the API's rules. `single`
// is false for a missing header, a comma list or any other syntax: the
// caller then answers the whole file. `satisfiable` is false for a
// single range that names no byte of a file of the given size.
func phoneAPIRange(header string, size int64) (single, satisfiable bool) {
	match := phoneAPISingleRange.FindStringSubmatch(header)
	if match == nil || (match[1] == "" && match[2] == "") {
		return false, false
	}
	if match[1] == "" {
		// bytes=-N: the last N bytes; none when N is 0 or the file is. A
		// suffix longer than any file is the whole file.
		length, err := strconv.ParseInt(match[2], 10, 64)
		return true, size > 0 && (err != nil || length > 0)
	}
	start, err := strconv.ParseInt(match[1], 10, 64)
	if err != nil || start >= size {
		return true, false
	}
	if match[2] == "" {
		return true, true
	}
	// An end past the file is clamped by the range server; only an end
	// before the start is refused.
	end, err := strconv.ParseInt(match[2], 10, 64)
	return true, err != nil || start <= end
}

// writeFailed maps a refused voicemail write: an unknown message and the
// event socket's own refusal are 404, a socket that could not be asked
// is 502, anything else 500.
func (a phoneAPI) writeFailed(w http.ResponseWriter, r *http.Request, err error, verb string) int {
	if errors.Is(err, pbx.ErrNoSuchMessage) {
		return phoneAPIError(w, http.StatusNotFound, "no such message")
	}
	if refused, ok := errors.AsType[*pbx.RefusalError](err); ok {
		return phoneAPIError(w, http.StatusNotFound, refused.Reply)
	}
	if errorfamily.Classify(err) == errorfamily.Transient && strings.HasPrefix(errorfamily.Code(err), "pbx.esl.") {
		return phoneAPIError(w, http.StatusBadGateway, "voicemail "+verb+" failed")
	}
	return phoneAPIInternalError(w, r, "voicemail "+verb, err)
}

// phoneAPIInternalError answers the API's catch-all and keeps the cause
// in the log: the client learns nothing it could act on.
func phoneAPIInternalError(w http.ResponseWriter, r *http.Request, what string, err error) int {
	slog.ErrorContext(r.Context(), "phone api "+what+" failed", "error", err, "code", errorfamily.Code(err))
	return phoneAPIError(w, http.StatusInternalServerError, "internal error")
}

func phoneAPICommonHeaders(w http.ResponseWriter) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
}

func phoneAPIError(w http.ResponseWriter, status int, message string) int {
	return writePhoneAPIJSON(w, nil, status, map[string]string{"error": message})
}

func writePhoneAPIJSON(w http.ResponseWriter, r *http.Request, status int, body any) int {
	encoded, err := json.Marshal(body)
	if err != nil {
		slog.ErrorContext(requestContext(r), "phone api response body could not be encoded", "error", err, "status", status)
		status = http.StatusInternalServerError
		encoded = []byte(`{"error":"internal error"}`)
	}
	phoneAPICommonHeaders(w)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(encoded) //nolint:errcheck // the status line is already sent; a broken stream cannot be answered
	return status
}

func requestContext(r *http.Request) context.Context {
	if r == nil {
		return context.Background()
	}
	return r.Context()
}
