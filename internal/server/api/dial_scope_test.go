package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/webphone/internal/domain"
	"github.com/larsartmann/webphone/internal/readmodels"
	"github.com/larsartmann/webphone/internal/session"
)

// scopeDials is the scope test's window-store stub: the lane gate only
// asks whether the gate is wired, never consults it.
type scopeDials struct{}

var _ readmodels.DialGate = scopeDials{}

func (scopeDials) Attempt(context.Context, domain.Extension, string, time.Duration) (bool, time.Time, error) {
	panic("scope dials: never reached")
}
func (scopeDials) ArmOverride(context.Context, domain.Extension, string) error {
	panic("scope dials: never reached")
}
func (scopeDials) Last(context.Context, domain.Extension, string) (time.Time, bool, error) {
	panic("scope dials: never reached")
}
func (scopeDials) Active(context.Context, domain.Extension, time.Duration) ([]readmodels.ActiveSlot, error) {
	panic("scope dials: never reached")
}

// TestDialGateScope pins the dial-gate lane's shared prologue: the
// session gate answers 401, a zero cooldown the disabled-seam 404, a nil
// window store the 503, and only the happy path hands back the session.
func TestDialGateScope(t *testing.T) {
	owner := domain.MustParseExtension("1001")
	cooldown := 5 * time.Minute

	newRequest := func(withSession bool) *http.Request {
		r := httptest.NewRequest(http.MethodPost, "/api/dials", nil)
		if withSession {
			r = r.WithContext(session.With(r.Context(), session.Session{Extension: owner}))
		}
		return r
	}

	t.Run("no session", func(t *testing.T) {
		h := New(Deps{Server: contextSessionGate{}, DialCooldown: cooldown, Dials: scopeDials{}})
		w := httptest.NewRecorder()
		sess, ok := h.dialGateScope(w, newRequest(false))
		if ok || sess.Extension.String() != "" {
			t.Fatalf("scope = (%v, %v), want the 401 answer", sess, ok)
		}
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", w.Code)
		}
	})

	t.Run("cooldown off", func(t *testing.T) {
		h := New(Deps{Server: contextSessionGate{}, Dials: scopeDials{}})
		w := httptest.NewRecorder()
		_, ok := h.dialGateScope(w, newRequest(true))
		if ok {
			t.Fatal("scope answered true with the cooldown off")
		}
		if w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), "not found") {
			t.Fatalf("status = %d body = %q, want the 404", w.Code, w.Body.String())
		}
	})

	t.Run("store nil", func(t *testing.T) {
		h := New(Deps{Server: contextSessionGate{}, DialCooldown: cooldown})
		w := httptest.NewRecorder()
		_, ok := h.dialGateScope(w, newRequest(true))
		if ok {
			t.Fatal("scope answered true with the store nil")
		}
		if w.Code != http.StatusServiceUnavailable || !strings.Contains(w.Body.String(), "dial window store unavailable") {
			t.Fatalf("status = %d body = %q, want the 503", w.Code, w.Body.String())
		}
	})

	t.Run("happy path", func(t *testing.T) {
		h := New(Deps{Server: contextSessionGate{}, DialCooldown: cooldown, Dials: scopeDials{}})
		w := httptest.NewRecorder()
		sess, ok := h.dialGateScope(w, newRequest(true))
		if !ok {
			t.Fatal("scope refused the happy path")
		}
		if sess.Extension != owner {
			t.Fatalf("extension = %v, want %v", sess.Extension, owner)
		}
		if w.Body.Len() != 0 {
			t.Fatalf("scope wrote %q on the happy path", w.Body.String())
		}
	})
}
