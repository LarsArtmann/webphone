package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/webphone/internal/asr"
	"github.com/larsartmann/webphone/internal/domain"
	"github.com/larsartmann/webphone/internal/readmodels"
	"github.com/larsartmann/webphone/internal/session"
)

// scopeASR is the scope test's ASR stub: the lane gate only asks
// Enabled, and the helper never transcribes.
type scopeASR struct{ enabled bool }

func (s scopeASR) Enabled() bool { return s.enabled }
func (s scopeASR) Describe() string {
	return "stub"
}
func (s scopeASR) Transcribe(context.Context, asr.Request) (string, error) {
	panic("scope asr: never reached")
}

// scopeTranscripts is the scope test's store stub: the lane gate only
// asks whether the gate is wired, never calls it.
type scopeTranscripts struct{}

var _ readmodels.TranscriptGate = scopeTranscripts{}

func (scopeTranscripts) Append(context.Context, domain.CallTranscriptSegment) error {
	panic("scope transcripts: never reached")
}
func (scopeTranscripts) Recent(context.Context, domain.Extension, int) ([]domain.CallTranscript, error) {
	panic("scope transcripts: never reached")
}
func (scopeTranscripts) Search(context.Context, domain.Extension, string, int) ([]domain.CallTranscript, error) {
	panic("scope transcripts: never reached")
}
func (scopeTranscripts) RecentAll(context.Context, int) ([]domain.CallTranscript, error) {
	panic("scope transcripts: never reached")
}
func (scopeTranscripts) Export(context.Context, domain.Extension, int) ([]domain.CallTranscript, error) {
	panic("scope transcripts: never reached")
}
func (scopeTranscripts) Call(context.Context, domain.Extension, string) (*domain.CallTranscript, error) {
	panic("scope transcripts: never reached")
}
func (scopeTranscripts) DeleteCall(context.Context, domain.Extension, string) (int64, error) {
	panic("scope transcripts: never reached")
}
func (scopeTranscripts) Count(context.Context) (int64, error) {
	panic("scope transcripts: never reached")
}
func (scopeTranscripts) SweepBefore(context.Context, time.Time) (int64, error) {
	panic("scope transcripts: never reached")
}

// TestTranscriptScope pins the transcript lane's shared prologue: the
// session gate answers 401, a missing or disabled ASR seam answers the
// documented disabled-seam 404, a nil transcript store answers 503,
// and only the happy path hands back the session.
func TestTranscriptScope(t *testing.T) {
	owner := domain.MustParseExtension("1001")

	newRequest := func(withSession bool) *http.Request {
		r := httptest.NewRequest(http.MethodPost, "/api/transcripts", nil)
		if withSession {
			r = r.WithContext(session.With(r.Context(), session.Session{Extension: owner}))
		}
		return r
	}

	t.Run("no session", func(t *testing.T) {
		h := New(Deps{Server: contextSessionGate{}, ASR: scopeASR{enabled: true}, Transcripts: scopeTranscripts{}})
		w := httptest.NewRecorder()
		sess, ok := h.transcriptScope(w, newRequest(false))
		if ok || sess.Extension.String() != "" {
			t.Fatalf("scope = (%v, %v), want the 401 answer", sess, ok)
		}
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", w.Code)
		}
	})

	for name, deps := range map[string]Deps{
		"seam nil": {},
		"seam off": {ASR: scopeASR{}},
	} {
		t.Run(name, func(t *testing.T) {
			deps.Server = contextSessionGate{}
			deps.Transcripts = scopeTranscripts{}
			h := New(deps)
			w := httptest.NewRecorder()
			_, ok := h.transcriptScope(w, newRequest(true))
			if ok {
				t.Fatal("scope answered true with the seam down")
			}
			if w.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want 404", w.Code)
			}
		})
	}

	t.Run("store nil", func(t *testing.T) {
		h := New(Deps{Server: contextSessionGate{}, ASR: scopeASR{enabled: true}})
		w := httptest.NewRecorder()
		_, ok := h.transcriptScope(w, newRequest(true))
		if ok {
			t.Fatal("scope answered true with the store nil")
		}
		if w.Code != http.StatusServiceUnavailable || !strings.Contains(w.Body.String(), "transcript storage is unavailable") {
			t.Fatalf("status = %d body = %q, want the 503", w.Code, w.Body.String())
		}
	})

	t.Run("happy path", func(t *testing.T) {
		h := New(Deps{Server: contextSessionGate{}, ASR: scopeASR{enabled: true}, Transcripts: scopeTranscripts{}})
		w := httptest.NewRecorder()
		sess, ok := h.transcriptScope(w, newRequest(true))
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
