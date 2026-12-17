package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/larsartmann/webphone/internal/domain"
	"github.com/larsartmann/webphone/internal/readmodels"
	"github.com/larsartmann/webphone/internal/session"
)

// scopeNotesGate answers the scope test's ONE requirement — a NON-NIL
// notes store — and is never called: the prologue checks availability
// only; every store call belongs to the handler bodies that ride on
// top of it.
type scopeNotesGate struct{}

func (scopeNotesGate) Get(context.Context, domain.Extension, string) (*readmodels.CallNoteView, error) {
	panic("scope gate: never reached")
}

func (scopeNotesGate) Set(context.Context, domain.Extension, string, string) (bool, error) {
	panic("scope gate: never reached")
}

func (scopeNotesGate) SetDisposition(context.Context, domain.Extension, string, domain.Disposition) (bool, error) {
	panic("scope gate: never reached")
}

func (scopeNotesGate) Delete(context.Context, domain.Extension, string) error {
	panic("scope gate: never reached")
}

func (scopeNotesGate) Count(context.Context, domain.Extension) (int, error) {
	panic("scope gate: never reached")
}

func (scopeNotesGate) SearchBodies(context.Context, domain.Extension, string) ([]readmodels.CallNoteView, error) {
	panic("scope gate: never reached")
}

// TestNoteCallScope pins the notes lane's shared prologue: the session
// gate answers 401, a nil store answers 503, a malformed call id
// answers 400, and only the happy path hands back the session and the
// id. The four lanes (note read/upsert/delete, the disposition
// correction) ride this one contract.
func TestNoteCallScope(t *testing.T) {
	const goodID = "call-abc123"
	owner := domain.MustParseExtension("1001")

	newRequest := func(id string, withSession bool) *http.Request {
		r := httptest.NewRequest(http.MethodGet, "/api/calls/"+id+"/note", nil)
		r.SetPathValue("id", id)
		if withSession {
			r = r.WithContext(session.With(r.Context(), session.Session{Extension: owner}))
		}
		return r
	}

	t.Run("no session", func(t *testing.T) {
		h := New(Deps{Server: contextSessionGate{}})
		w := httptest.NewRecorder()
		sess, callID, ok := h.noteCallScope(w, newRequest(goodID, false))
		if ok || callID != "" {
			t.Fatalf("scope = (%v, %q, %v), want the 401 answer", sess, callID, ok)
		}
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", w.Code)
		}
	})

	t.Run("notes store nil", func(t *testing.T) {
		h := New(Deps{Server: contextSessionGate{}})
		w := httptest.NewRecorder()
		_, _, ok := h.noteCallScope(w, newRequest(goodID, true))
		if ok {
			t.Fatal("scope answered true with a nil store")
		}
		if w.Code != http.StatusServiceUnavailable || !strings.Contains(w.Body.String(), "note storage is unavailable") {
			t.Fatalf("status = %d body = %q, want the 503 availability answer", w.Code, w.Body.String())
		}
	})

	t.Run("malformed call id", func(t *testing.T) {
		for _, bad := range []string{"", "a/b", "a%2Fb", strings.Repeat("x", noteCallIDMax+1)} {
			h := New(Deps{Server: contextSessionGate{}, Notes: scopeNotesGate{}})
			w := httptest.NewRecorder()
			_, callID, ok := h.noteCallScope(w, newRequest(bad, true))
			if ok || callID != "" {
				t.Fatalf("id %q: scope answered (%q, %v), want the 400 answer", bad, callID, ok)
			}
			if w.Code != http.StatusBadRequest {
				t.Fatalf("id %q: status = %d, want 400", bad, w.Code)
			}
		}
	})

	t.Run("happy path", func(t *testing.T) {
		h := New(Deps{Server: contextSessionGate{}, Notes: scopeNotesGate{}})
		w := httptest.NewRecorder()
		sess, callID, ok := h.noteCallScope(w, newRequest(goodID, true))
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
