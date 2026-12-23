package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/larsartmann/webphone/internal/domain"
	"github.com/larsartmann/webphone/internal/session"
	"github.com/larsartmann/webphone/internal/textagent"
)

// TestAgentCallScope pins the post-call agent lane's shared prologue:
// the session gate answers 401, an unwired text-agent seam answers the
// disabled-seam 404, a lane store that is not ready answers 503 with
// the lane's own wording, a malformed call id answers 400, and only the
// happy path hands back the session and the id. The three lanes
// (summarize ask, review dispatch, review read) ride this one
// contract.
func TestAgentCallScope(t *testing.T) {
	const goodID = "call-abc123"
	owner := domain.MustParseExtension("1001")
	agent := &textagent.Client{}

	newRequest := func(id string, withSession bool) *http.Request {
		r := httptest.NewRequest(http.MethodPost, "/api/calls/"+id+"/review", nil)
		r.SetPathValue("id", id)
		if withSession {
			r = r.WithContext(session.With(r.Context(), session.Session{Extension: owner}))
		}
		return r
	}

	t.Run("no session", func(t *testing.T) {
		h := New(Deps{Server: contextSessionGate{}, TextAgent: agent})
		w := httptest.NewRecorder()
		sess, callID, ok := h.agentCallScope(w, newRequest(goodID, false), true, "store unavailable")
		if ok || callID != "" {
			t.Fatalf("scope = (%v, %q, %v), want the 401 answer", sess, callID, ok)
		}
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", w.Code)
		}
	})

	t.Run("seam off", func(t *testing.T) {
		h := New(Deps{Server: contextSessionGate{}})
		w := httptest.NewRecorder()
		_, _, ok := h.agentCallScope(w, newRequest(goodID, true), true, "store unavailable")
		if ok {
			t.Fatal("scope answered true with the seam off")
		}
		if w.Code != http.StatusNotFound || w.Body.String() != "not found\n" {
			t.Fatalf("status = %d body = %q, want the disabled-seam 404", w.Code, w.Body.String())
		}
	})

	t.Run("store not ready", func(t *testing.T) {
		h := New(Deps{Server: contextSessionGate{}, TextAgent: agent})
		w := httptest.NewRecorder()
		_, _, ok := h.agentCallScope(w, newRequest(goodID, true), false, "review store unavailable")
		if ok {
			t.Fatal("scope answered true with the store not ready")
		}
		if w.Code != http.StatusServiceUnavailable || !strings.Contains(w.Body.String(), "review store unavailable") {
			t.Fatalf("status = %d body = %q, want the lane's 503 wording", w.Code, w.Body.String())
		}
	})

	t.Run("malformed call id", func(t *testing.T) {
		for _, bad := range []string{"", "a/b", "a%2Fb", strings.Repeat("x", callIDMax+1)} {
			h := New(Deps{Server: contextSessionGate{}, TextAgent: agent})
			w := httptest.NewRecorder()
			_, callID, ok := h.agentCallScope(w, newRequest(bad, true), true, "store unavailable")
			if ok || callID != "" {
				t.Fatalf("id %q: scope answered (%q, %v), want the 400 answer", bad, callID, ok)
			}
			if w.Code != http.StatusBadRequest {
				t.Fatalf("id %q: status = %d, want 400", bad, w.Code)
			}
		}
	})

	t.Run("happy path", func(t *testing.T) {
		h := New(Deps{Server: contextSessionGate{}, TextAgent: agent})
		w := httptest.NewRecorder()
		sess, callID, ok := h.agentCallScope(w, newRequest(goodID, true), true, "store unavailable")
		if !ok {
			t.Fatal("scope refused the happy path")
		}
		if callID != goodID {
			t.Fatalf("callID = %q, want %q", callID, goodID)
		}
		if sess.Extension != owner {
			t.Fatalf("extension = %v, want %v", sess.Extension, owner)
		}
		if w.Body.Len() != 0 {
			t.Fatalf("scope wrote %q on the happy path", w.Body.String())
		}
	})
}
