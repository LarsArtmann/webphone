// Package textagent is the OPTIONAL seam to the stack's supervised
// text-message agent (services.telephony.textagent): the loopback
// review API the Messages tab surfaces. The server only ever sees this
// seam — nil or disabled means the drafts panel and the compose
// affordances do not exist, exactly like the ASR and CRM seams.
package textagent

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/larsartmann/go-error-family"

	"github.com/larsartmann/webphone/internal/httpclient"
)

// Client talks to the review API: one base URL, one bearer secret.
// The zero value is NOT usable; New validates and reads the secret
// file (the deployment shape the stack's secrets pipeline prefers —
// the value never lands in the rendered config JSON).
type Client struct {
	base   string
	secret string
	http   *http.Client
}

// New builds the client from the config pair. A missing or empty
// secret file is a Rejection: half a seam must fail at boot, not at
// the first button press (the same drift argument as the gateway
// secret pair).
func New(url, secretFile string) (*Client, error) { //nolint:branching-flow // config pair, not ids; a swap fails the secret-file read at boot (Rejection, never silent)
	data, err := os.ReadFile(secretFile)
	if err != nil {
		return nil, errorfamily.WrapRejectionf(err, "textagent.secret", "textagent: read secret file %s", secretFile)
	}
	secret := strings.TrimSpace(string(data))
	if secret == "" {
		return nil, errorfamily.NewRejection("textagent.secret", "textagent: secret file "+secretFile+" is empty")
	}
	return &Client{
		base:   strings.TrimRight(url, "/"),
		secret: secret,
		// Own connection pool: never share (or contend over)
		// http.DefaultTransport — the same isolation every other outbound
		// seam rides (the 2026-11-08 per-client pool train).
		http: httpclient.Isolated(60 * time.Second),
	}, nil
}

// Draft is one pending review item (the textagent's draft JSON shape).
// brandid-lint:ignore(BD003) external textagent API wire shape; draft ids are foreign tokens (strong-id ruling)
type Draft struct {
	ID         string `json:"id"`
	Contact    string `json:"contact"`
	Trigger    string `json:"trigger"`
	Text       string `json:"text"`
	EnGloss    string `json:"en_gloss"`
	Language   string `json:"language"`
	Confidence int    `json:"confidence"`
	Status     string `json:"status"`
	CreatedAt  string `json:"created_at"`
	SendError  string `json:"send_error"`
}

// Frozen is a conversation the kill-switch put on human-only review.
type Frozen struct {
	Contact string `json:"contact"`
	Reason  string `json:"reason"`
}

// Suppressed is a contact that opted out (STOP).
type Suppressed struct {
	Contact string `json:"contact"`
	Since   string `json:"since"`
	Keyword string `json:"keyword"`
}

// Reviews is the review-list payload: pending drafts, frozen
// conversations, opt-outs, and the autopilot mode for the header line.
// ModeSource tells the panel whether the mode is the configured default
// ("config") or a runtime override pinned from this UI ("runtime");
// DefaultMode is what a reset returns to.
type Reviews struct {
	Drafts      []Draft      `json:"drafts"`
	Frozen      []Frozen     `json:"frozen"`
	Suppressed  []Suppressed `json:"suppressed"`
	Mode        string       `json:"mode"`
	ModeSource  string       `json:"mode_source"`
	DefaultMode string       `json:"default_mode"`
	Modes       []string     `json:"modes"`
}

// ModeState is the answer to a mode change: the effective mode, where it
// came from, and the configured default a reset restores.
type ModeState struct {
	Mode        string   `json:"mode"`
	ModeSource  string   `json:"mode_source"`
	DefaultMode string   `json:"default_mode"`
	Modes       []string `json:"modes"`
}

// Error carries the review API's honest failure: the HTTP status and
// the message the agent already phrased for a human (the fail-closed
// branches name the fix). Handlers map it through, never re-guess. It
// implements the errorfamily Coded/Classified interfaces so the fleet
// error machinery (logs, metrics) reads the seam like any other.
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string { return fmt.Sprintf("textagent: HTTP %d: %s", e.Status, e.Message) }

// ErrorCode pins the seam's machine identity.
func (e *Error) ErrorCode() string { return "textagent.http" }

// ErrorFamily classifies by wire status: an agent-side 5xx is load to
// retry behind, anything else is a verdict the caller must surface.
func (e *Error) ErrorFamily() errorfamily.Family {
	if e.Status >= 500 {
		return errorfamily.Transient
	}
	return errorfamily.Rejection
}

func (c *Client) do(ctx context.Context, method, path string, body any, out any) error {
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return errorfamily.WrapInfrastructuref(err, "textagent.encode", "textagent: encode request")
		}
		reader = strings.NewReader(string(encoded))
	}
	request, err := http.NewRequestWithContext(ctx, method, c.base+path, reader)
	if err != nil {
		return errorfamily.WrapInfrastructuref(err, "textagent.request", "textagent: build request")
	}
	request.Header.Set("Authorization", "Bearer "+c.secret)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := c.http.Do(request)
	if err != nil {
		return errorfamily.WrapTransientf(err, "textagent.reach", "textagent: reach %s", c.base)
	}
	defer func() { _ = response.Body.Close() }() //nolint:erraudit // read-side close on a loopback JSON body
	raw, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return errorfamily.WrapTransientf(err, "textagent.read", "textagent: read response")
	}
	if response.StatusCode >= 300 {
		message := strings.TrimSpace(string(raw))
		var structured struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(raw, &structured) == nil && structured.Error != "" {
			message = structured.Error
		}
		return &Error{Status: response.StatusCode, Message: message}
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return errorfamily.WrapInfrastructuref(err, "textagent.decode", "textagent: decode response")
	}
	return nil
}

// Reviews lists the pending review queue.
func (c *Client) Reviews(ctx context.Context) (*Reviews, error) {
	var reviews Reviews
	if err := c.do(ctx, http.MethodGet, "/reviews", nil, &reviews); err != nil {
		return nil, err
	}
	return &reviews, nil
}

// draftIDValid rejects ids that could escape the API path (the ids
// come from the agent's own listing, but the guard keeps the loopback
// URL honest against any future producer).
// brandid-lint:ignore(BD003) foreign draft id validated here before URL interpolation; no local brand exists (strong-id ruling)
func draftIDValid(id string) bool {
	return id != "" && !strings.ContainsAny(id, "/%") && !strings.Contains(id, "..")
}

// Approve sends a draft: empty text approves the draft verbatim, a
// non-empty text approves the HUMAN edit (the agent records the
// correction as a learned preference).
// brandid-lint:ignore(BD003) foreign draft id from the agent's listing; draftIDValid guards the URL path (strong-id ruling)
func (c *Client) Approve(ctx context.Context, id, text string) (*Draft, error) { //nolint:branching-flow // id+text: a swap lands the text in the URL path and fails loudly server-side
	if !draftIDValid(id) {
		return nil, errorfamily.NewRejection("textagent.badid", "textagent: invalid draft id")
	}
	payload := map[string]string{}
	if text != "" {
		payload["text"] = text
	}
	var draft Draft
	if err := c.do(ctx, http.MethodPost, "/reviews/"+id+"/approve", payload, &draft); err != nil {
		return nil, err
	}
	return &draft, nil
}

// Discard drops a pending draft without sending.
// brandid-lint:ignore(BD003) foreign draft id from the agent's listing; draftIDValid guards the URL path (strong-id ruling)
func (c *Client) Discard(ctx context.Context, id string) error {
	if !draftIDValid(id) {
		return errorfamily.NewRejection("textagent.badid", "textagent: invalid draft id")
	}
	return c.do(ctx, http.MethodPost, "/reviews/"+id+"/discard", map[string]string{}, nil)
}

// DraftFor asks for an on-demand draft (the compose button): the
// contact number plus an optional hint the owner typed.
func (c *Client) DraftFor(ctx context.Context, to, hint string) (*Draft, error) { //nolint:branching-flow // to+hint: a swap fails the server's number validation loudly, never silently
	payload := map[string]string{"to": to}
	if hint != "" {
		payload["hint"] = hint
	}
	var draft Draft
	if err := c.do(ctx, http.MethodPost, "/draft", payload, &draft); err != nil {
		return nil, err
	}
	return &draft, nil
}

// summarizeHintPrefix frames the ask so the agent drafts a follow-up
// SMS FROM the call's words instead of answering the raw transcript.
const summarizeHintPrefix = "Summarize this phone call as a short follow-up SMS to the other party. Call transcript:\n\n"

// SummarizeHintCap bounds the transcript excerpt riding the hint: the
// agent's LLM window is finite, and the newest words matter most — a
// longer transcript rides its tail.
const SummarizeHintCap = 6000

// DraftFromTranscript asks the agent for a follow-up draft from one
// call's transcript (the post-call summarize chain). It rides the same
// /draft op as DraftFor — the hint carries the framed transcript — so
// the review API needs no new endpoint.
func (c *Client) DraftFromTranscript(ctx context.Context, to, transcript string) (*Draft, error) { //nolint:branching-flow // agent wire params: the phone is the call's remote echoed back, the transcript is hint text
	trimmed := transcript
	if len(trimmed) > SummarizeHintCap {
		start := len(trimmed) - SummarizeHintCap
		// A byte-index cut can land mid-rune; walking forward to the
		// next boundary keeps the excerpt valid UTF-8 instead of
		// handing the agent a U+FFFD replacement character.
		for start < len(trimmed) && !utf8.RuneStart(trimmed[start]) {
			start++
		}
		trimmed = "… " + trimmed[start:]
	}
	return c.DraftFor(ctx, to, summarizeHintPrefix+trimmed)
}

// ErrEmptyMode is the client's OWN refusal of an empty mode: it answers
// before any wire call, because the agent's vocabulary check would only
// echo the same verdict for a request no caller ever meant. Reaching it
// means the caller's form value did not arrive — the 2026-12-10 production
// class, where a plain-text fetch body left the handler's FormValue empty
// and every agent-pill click died on the agent's opaque 400.
var ErrEmptyMode error = errorfamily.NewRejection("textagent.mode_empty", "textagent: the mode is empty")

// SetMode pins a runtime autopilot mode ("off", "drafts", "after-hours",
// "full"); the agent persists it until ResetMode. The safety gates
// (suppression, VIP, kill switch, confidence) are unchanged by a flip —
// the mode only decides whether a confident draft may send itself.
func (c *Client) SetMode(ctx context.Context, mode string) (*ModeState, error) {
	if mode == "" {
		return nil, ErrEmptyMode
	}
	var state ModeState
	if err := c.do(ctx, http.MethodPost, "/mode", map[string]string{"mode": mode}, &state); err != nil {
		return nil, err
	}
	return &state, nil
}

// ResetMode drops the runtime override and returns to the mode the
// deployment configured.
func (c *Client) ResetMode(ctx context.Context) (*ModeState, error) {
	var state ModeState
	if err := c.do(ctx, http.MethodPost, "/mode", map[string]bool{"reset": true}, &state); err != nil {
		return nil, err
	}
	return &state, nil
}
