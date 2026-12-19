package server

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

func clientWithAgent(t *testing.T, stub *stubReviewAPI) *client {
	t.Helper()
	server := newTestServerWithPhoneAPI(t, nil, func(deps *Deps) {
		deps.TextAgent = agentClientFor(t, stub.server.URL)
	})
	return clientFor(t, server)
}

// TestTextAgentSeamOffIsInvisible: a nil client must leave NO surface —
// the routes answer 404 and the Messages tab renders neither the
// drafts panel nor the AI compose button.
func TestTextAgentSeamOffIsInvisible(t *testing.T) {
	c := newClient(t)
	c.login("1001", "pw")
	for path := range map[string]struct{}{
		"/partials/messages/drafts": {},
	} {
		if resp, _ := c.do(http.MethodGet, path, nil, ""); resp.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s must 404 with the seam off, got %d", path, resp.StatusCode)
		}
	}
	form, contentType := multipartBody(t, map[string]string{"to": "+441632960961", "body": "x"}, nil)
	for path := range map[string]struct{}{
		"/messages/drafts/d-7/approve": {},
		"/messages/drafts/d-7/discard": {},
		"/messages/drafts/mode":        {},
		"/messages/ai-draft":           {},
	} {
		if resp, _ := c.do(http.MethodPost, path, form, contentType); resp.StatusCode != http.StatusNotFound {
			t.Errorf("POST %s must 404 with the seam off, got %d", path, resp.StatusCode)
		}
	}
	_, body := c.do(http.MethodGet, "/partials/messages", nil, "")
	page := string(body)
	if strings.Contains(page, "wp-drafts") || strings.Contains(page, "wp-ai-draft") {
		t.Error("the seam-off Messages tab must render no drafts panel and no AI button")
	}
}

// TestDraftsPanelRidesTheList: the panel mounts inside the Messages
// tab, polls its own partial, and renders the pending draft honestly.
func TestDraftsPanelRidesTheList(t *testing.T) {
	stub := newStubReviewAPI(t)
	c := clientWithAgent(t, stub)
	c.login("1001", "pw")

	_, body := c.do(http.MethodGet, "/partials/messages", nil, "")
	page := string(body)
	for _, marker := range []string{`id="wp-drafts"`, "Guten Morgen", `id="wp-draft-d-7"`, `id="wp-draft-count"`, "93%", "Good morning", `class="wp-ai-draft"`, `hx-post="/messages/drafts/d-7/approve"`, `id="wp-draft-mode"`, `hx-post="/messages/drafts/mode"`} {
		if !strings.Contains(page, marker) {
			t.Errorf("messages tab missing %q", marker)
		}
	}

	resp, panel := c.do(http.MethodGet, "/partials/messages/drafts", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("drafts partial: %d %s", resp.StatusCode, panel)
	}
	if !strings.Contains(string(panel), `id="wp-drafts"`) {
		t.Error("drafts partial must render the section for the outerHTML poll swap")
	}
	if stub.calls.Load() < 2 {
		t.Errorf("each surface must fetch its own review list, saw %d calls", stub.calls.Load())
	}
}

// TestApproveRoundTripRefreshesThePanel: the approve action rides the
// stub's gateway verdict and answers with the refreshed (now empty)
// drafts panel.
func TestApproveRoundTripRefreshesThePanel(t *testing.T) {
	stub := newStubReviewAPI(t)
	c := clientWithAgent(t, stub)
	c.login("1001", "pw")

	resp, panel := c.do(http.MethodPost, "/messages/drafts/d-7/approve", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("approve: %d %s", resp.StatusCode, panel)
	}
	if !strings.Contains(string(panel), `id="wp-drafts"`) {
		t.Error("approve must answer the refreshed drafts panel")
	}
	if stub.calls.Load() < 2 {
		t.Errorf("approve must hit the review API (action + refresh), saw %d calls", stub.calls.Load())
	}
}

// TestDiscardRoundTrip: same contract for the discard button.
func TestDiscardRoundTrip(t *testing.T) {
	stub := newStubReviewAPI(t)
	c := clientWithAgent(t, stub)
	c.login("1001", "pw")

	resp, panel := c.do(http.MethodPost, "/messages/drafts/d-7/discard", nil, "")
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(panel), `id="wp-drafts"`) {
		t.Fatalf("discard: %d %s", resp.StatusCode, panel)
	}
}

// TestAIDraftPrefillsTheComposer: the on-demand draft lands in the
// new-conversation composer; the agent sees the number plus the typed
// hint.
func TestAIDraftPrefillsTheComposer(t *testing.T) {
	stub := newStubReviewAPI(t)
	c := clientWithAgent(t, stub)
	c.login("1001", "pw")

	form, contentType := multipartBody(t, map[string]string{"to": "+441632960961", "body": "ask about Tuesday"}, nil)
	resp, panel := c.do(http.MethodPost, "/messages/ai-draft", form, contentType)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("ai-draft: %d %s", resp.StatusCode, panel)
	}
	if !strings.Contains(string(panel), "Guten Morgen") {
		t.Error("the drafted text must prefill the composer")
	}
}

// TestAIDraftThreadPathPrefillsTheReplyBox: a thread-scoped ask re-opens
// the conversation with the draft in the reply composer.
func TestAIDraftThreadPathPrefillsTheReplyBox(t *testing.T) {
	stub := newStubReviewAPI(t)
	c := clientWithAgent(t, stub)
	c.login("1001", "pw")

	send, sendType := multipartBody(t, map[string]string{"to": "+441632960961", "body": "hello"}, nil)
	if resp, body := c.do(http.MethodPost, "/messages/send", send, sendType); resp.StatusCode != http.StatusOK {
		t.Fatalf("send: %d %s", resp.StatusCode, body)
	}
	_, list := c.do(http.MethodGet, "/partials/messages", nil, "")
	match := regexp.MustCompile(`href="(/messages/[^"]+)"`).FindSubmatch(list)
	if match == nil {
		t.Fatal("no thread link in list")
	}
	threadPath := string(match[1])

	form, contentType := multipartBody(t, map[string]string{"to": "+441632960961", "body": ""}, nil)
	resp, view := c.do(http.MethodPost, "/messages/ai-draft?thread="+strings.TrimPrefix(threadPath, "/messages/"), form, contentType)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("ai-draft thread path: %d %s", resp.StatusCode, view)
	}
	page := string(view)
	if !strings.Contains(page, "Guten Morgen") || !strings.Contains(page, `id="thread-transcript"`) {
		t.Error("the thread view must re-render with the draft in the reply composer")
	}
}

// TestAgentOutageDegradesHonestly: a 503 review API renders the
// unavailable line instead of the list, and a failed approve rides the
// panel-error contract (status + banner) instead of a silent miss.
func TestAgentOutageDegradesHonestly(t *testing.T) {
	stub := newStubReviewAPI(t)
	stub.status.Store(http.StatusServiceUnavailable)
	c := clientWithAgent(t, stub)
	c.login("1001", "pw")

	_, body := c.do(http.MethodGet, "/partials/messages", nil, "")
	if !strings.Contains(string(body), "AI drafts are unavailable") {
		t.Error("an unreachable agent must render the unavailable line, not an empty panel")
	}
	resp, panel := c.do(http.MethodPost, "/messages/drafts/d-7/approve", nil, "")
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("approve against a fail-closed agent must carry the agent status, got %d", resp.StatusCode)
	}
	if !strings.Contains(string(panel), `class="wp-error"`) {
		t.Error("the failed action must land the visible error banner")
	}
}

// TestModeSwitchRoundTrip: the drafts panel's auto-reply selector posts
// here; the handler pins the mode on the agent and re-renders the panel.
func TestModeSwitchRoundTrip(t *testing.T) {
	stub := newStubReviewAPI(t)
	c := clientWithAgent(t, stub)
	c.login("1001", "pw")

	form := url.Values{"mode": {"full"}}.Encode()
	resp, panel := c.do(http.MethodPost, "/messages/drafts/mode", []byte(form), "application/x-www-form-urlencoded")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("mode switch: %d %s", resp.StatusCode, panel)
	}
	if !strings.Contains(string(panel), `id="wp-drafts"`) {
		t.Error("mode switch must answer the refreshed drafts panel")
	}
	if stub.calls.Load() < 2 {
		t.Errorf("mode switch must hit the review API (switch + refresh), saw %d calls", stub.calls.Load())
	}
}

// TestModeSwitchNeedsAFormBody: the 2026-12-10 production class. The agent
// pill's fetch sent `mode=<next>` as a text/plain string body — a shape
// FormValue does not parse — so an EMPTY mode travelled to the agent and
// came back as its opaque 400 (the journal read "agent mode ...
// outcome=failed" on every click). An empty mode is this side's validation
// mistake now: 422 with its own sentence through the panel-error contract,
// and the agent is never asked.
func TestModeSwitchNeedsAFormBody(t *testing.T) {
	stub := newStubReviewAPI(t)
	c := clientWithAgent(t, stub)
	c.login("1001", "pw")

	// Exactly what a text/plain fetch leaves the handler: the bytes are
	// there, the form is not.
	resp, panel := c.do(http.MethodPost, "/messages/drafts/mode", []byte("mode=drafts"), "text/plain;charset=UTF-8")
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("a body the form decoder cannot read must answer 422, got %d %s", resp.StatusCode, panel)
	}
	if !strings.Contains(string(panel), "No mode arrived") || !strings.Contains(string(panel), `class="wp-error"`) {
		t.Errorf("the refusal must land its own sentence in the error banner, got %s", panel)
	}
	if seen := stub.modeCalls.Load(); seen != 0 {
		t.Errorf("an empty mode must never reach the agent, saw %d /mode calls", seen)
	}
}

// TestModeSwitchRefusalNamesTheAgentVocabulary: a mode the agent does not
// know rides the agent's own verdict through (status + its words) — the
// stub now refuses like the real agent, so the passthrough is pinned
// against the true contract instead of an always-200 stand-in.
func TestModeSwitchRefusalNamesTheAgentVocabulary(t *testing.T) {
	stub := newStubReviewAPI(t)
	c := clientWithAgent(t, stub)
	c.login("1001", "pw")

	form := url.Values{"mode": {"yolo"}}.Encode()
	resp, panel := c.do(http.MethodPost, "/messages/drafts/mode", []byte(form), "application/x-www-form-urlencoded")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("an unknown mode carries the agent's 400, got %d %s", resp.StatusCode, panel)
	}
	if !strings.Contains(string(panel), "unknown mode") || !strings.Contains(string(panel), "yolo") {
		t.Errorf("the banner must carry the agent's own refusal text, got %s", panel)
	}
}

// TestResetButtonRendersOnlyUnderARuntimeOverride: the configured mode is
// the default; only a runtime override grows the reset action.
func TestResetButtonRendersOnlyUnderARuntimeOverride(t *testing.T) {
	stub := newStubReviewAPI(t)
	c := clientWithAgent(t, stub)
	c.login("1001", "pw")

	_, body := c.do(http.MethodGet, "/partials/messages/drafts", nil, "")
	if strings.Contains(string(body), `value="reset"`) {
		t.Error("a configured-mode panel must not offer a reset action")
	}
	if strings.Contains(string(body), "runtime override") {
		t.Error("a configured-mode panel must not claim a runtime override")
	}
	stub.payload = strings.Replace(stub.payload, `"mode_source":"config"`, `"mode_source":"runtime"`, 1)
	_, body = c.do(http.MethodGet, "/partials/messages/drafts", nil, "")
	if !strings.Contains(string(body), `value="reset"`) {
		t.Error("a runtime override must offer the reset action")
	}
	if !strings.Contains(string(body), "runtime override") {
		t.Error("the runtime marker must render beside the mode")
	}
}
