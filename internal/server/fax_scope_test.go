package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/larsartmann/webphone/internal/domain"
	"github.com/larsartmann/webphone/internal/session"
)

// TestFaxIDScope pins the fax lane's shared prologue (the resend and the
// document stream ride it): the session gate answers 401, an unparsable
// path id the plain 404 notice, and only the happy path hands back the
// session and the parsed id. Zero deps: the prologue touches neither the
// store nor the template language.
func TestFaxIDScope(t *testing.T) {
	h := &handlers{}
	owner := domain.MustParseExtension("1001")

	newRequest := func(id string, withSession bool) *http.Request {
		r := httptest.NewRequest(http.MethodPost, "/fax/"+id+"/resend", nil)
		r.Header.Set("HX-Request", "true")
		r.SetPathValue("id", id)
		if withSession {
			r = r.WithContext(session.With(r.Context(), session.Session{Extension: owner}))
		}
		return r
	}

	t.Run("no session", func(t *testing.T) {
		w := httptest.NewRecorder()
		sess, faxID, ok := h.faxIDScope(w, newRequest("whatever", false))
		if ok || sess.Extension.String() != "" || faxID != (domain.FaxID{}) {
			t.Fatalf("scope = (%v, %v, %v), want the 401 answer", sess, faxID, ok)
		}
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", w.Code)
		}
	})

	t.Run("malformed id", func(t *testing.T) {
		w := httptest.NewRecorder()
		_, _, ok := h.faxIDScope(w, newRequest("not-a-fax-id", true))
		if ok {
			t.Fatal("scope answered true with an unparsable id")
		}
		if w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), "wp-error") {
			t.Fatalf("status = %d body = %q, want the 404 notice", w.Code, w.Body.String())
		}
	})

	t.Run("happy path", func(t *testing.T) {
		id := domain.GenerateFaxID()
		w := httptest.NewRecorder()
		sess, faxID, ok := h.faxIDScope(w, newRequest(id.String(), true))
		if !ok {
			t.Fatal("scope refused the happy path")
		}
		if sess.Extension != owner {
			t.Fatalf("extension = %v, want %v", sess.Extension, owner)
		}
		if faxID != id {
			t.Fatalf("fax id = %v, want %v", faxID, id)
		}
		if w.Body.Len() != 0 {
			t.Fatalf("scope wrote %q on the happy path", w.Body.String())
		}
	})
}
