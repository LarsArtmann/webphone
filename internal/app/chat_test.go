package app

import (
	"context"
	"encoding/json/v2"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/larsartmann/go-health"
	"github.com/larsartmann/webphone/internal/chatloop"
	"github.com/larsartmann/webphone/internal/config"
	"github.com/larsartmann/webphone/internal/domain"
	"github.com/samber/do/v2"
)

// TestAppStartRunsChatReceiverLoops pins the wiring the chat-network
// trains documented but the composition never performed: the
// config-gated receiver loops START with the app (App.Start runs what
// wireChatNetworks returns). A fake homeserver answers the boot whoami
// and the first sync; the assertion is the sync actually arriving —
// before the fix the loops existed only as uncalled closures.
// startMatrixApp boots an app whose matrix lane talks to a fake
// homeserver (whoami + one immediate sync, then long-polls until the
// request dies) and starts it; the sync counter is the proof the loop
// ran. The returned cancel is the app context's.
func startMatrixApp(t *testing.T, syncs *atomic.Int64) (*App, context.CancelFunc) {
	t.Helper()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /_matrix/client/v3/account/whoami", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.MarshalWrite(w, map[string]string{"user_id": "@webphone:example.org"})
	})
	mux.HandleFunc("GET /_matrix/client/v3/sync", func(w http.ResponseWriter, r *http.Request) {
		syncs.Add(1)
		if syncs.Load() > 1 {
			select {
			case <-r.Context().Done():
			case <-time.After(30 * time.Second):
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"next_batch":"s1"}`))
	})
	homeserver := httptest.NewServer(mux)
	t.Cleanup(homeserver.Close)

	cfg := testConfig(t, false)
	cfg.Matrix = config.Matrix{
		Homeserver:  homeserver.URL,
		UserID:      "@webphone:example.org",
		AccessToken: "test-token",
		Owner:       domain.MustParseExtension("100"),
	}
	application, err := New(cfg, discardLogger())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	if err := application.Start(ctx); err != nil {
		cancel()
		_ = application.Shutdown()
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(func() {
		cancel()
		if err := application.Shutdown(); err != nil {
			t.Errorf("Shutdown: %v", err)
		}
	})
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if syncs.Load() > 0 {
			return application, cancel
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("receiver never synced: the chat loop did not start with the app")
	return nil, nil
}

func TestAppStartRunsChatReceiverLoops(t *testing.T) {
	var syncs atomic.Int64
	startMatrixApp(t, &syncs)
}

// TestShutdownStopsTheChatLoopsWithoutTheAppContext pins R6's Shutdowner
// half: the START-failure and listen-failure paths call Shutdown with
// the app context still live, so the supervisor must own the loops'
// cancellation itself — the receiver stops when Shutdown returns, not
// when some caller remembers to cancel.
func TestShutdownStopsTheChatLoopsWithoutTheAppContext(t *testing.T) {
	var syncs atomic.Int64
	application, _ := startMatrixApp(t, &syncs)
	if err := application.Shutdown(); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	before := syncs.Load()
	time.Sleep(300 * time.Millisecond)
	if after := syncs.Load(); after != before {
		t.Fatalf("the matrix receiver kept syncing after Shutdown: %d -> %d", before, after)
	}
}

// TestChatLoopsAreOneHealthLeg pins R6's health half at the PROBE shape:
// a receiver that exits while the app lives fails the "chat-loops"
// check by name, and a live supervisor passes it.
func TestChatLoopsAreOneHealthLeg(t *testing.T) {
	for _, dies := range []bool{false, true} {
		injector, _, err := newInjector(discardLogger())
		if err != nil {
			t.Fatalf("newInjector: %v", err)
		}
		t.Cleanup(func() { _ = injector.Shutdown() })
		do.ProvideNamed(injector, "chat-loops", func(do.Injector) (*chatloop.Supervisor, error) {
			return chatloop.NewSupervisor(discardLogger()), nil
		})
		//nolint:branching-flow // test-side resolution of the named supervisor
		chats := do.MustInvokeNamed[*chatloop.Supervisor](injector, "chat-loops")
		chats.Arm(context.Background())
		chats.Go("matrix", func(ctx context.Context) error {
			if dies {
				return errors.New("token revoked")
			}
			<-ctx.Done()
			return nil
		})
		if dies {
			deadline := time.Now().Add(5 * time.Second)
			for chats.HealthCheck(context.Background()) == nil && time.Now().Before(deadline) {
				time.Sleep(10 * time.Millisecond)
			}
		}
		probe := health.New(injector, health.WithCriticalServices(criticalServices...))
		response := probe.Evaluate(context.Background())
		failed := ""
		for name, check := range response.Checks {
			if check.Status == health.StatusFail || check.Status == health.StatusWarn {
				failed += name + ": " + check.Error + ";"
			}
		}
		if dies && !strings.Contains(failed, "chat-loops: chat receiver loop exited: matrix") {
			t.Fatalf("a dead lane must fail the chat-loops leg, got %q", failed)
		}
		if !dies && strings.Contains(failed, "chat-loops") {
			t.Fatalf("a live lane must pass the chat-loops leg, got %q", failed)
		}
	}
}

// TestRejectedMatrixLaneFailsTheChatLoopsLeg pins the REAL receiver's
// exit path end to end (the 2026-12-04 live-check gap: a revoked token
// stopped the matrix loop with an Error line, the loop returned nil,
// and the supervisor's health leg stayed green): a homeserver that
// refuses the sync must end with the chat-loops check failing by name.
func TestRejectedMatrixLaneFailsTheChatLoopsLeg(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /_matrix/client/v3/account/whoami", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.MarshalWrite(w, map[string]string{"user_id": "@webphone:example.org"})
	})
	mux.HandleFunc("GET /_matrix/client/v3/sync", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"errcode":"M_UNKNOWN_TOKEN","error":"token revoked"}`))
	})
	homeserver := httptest.NewServer(mux)
	t.Cleanup(homeserver.Close)

	cfg := testConfig(t, false)
	cfg.Matrix = config.Matrix{
		Homeserver:  homeserver.URL,
		UserID:      "@webphone:example.org",
		AccessToken: "burned-token",
		Owner:       domain.MustParseExtension("100"),
	}
	application, err := New(cfg, discardLogger())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(func() {
		cancel()
		if err := application.Shutdown(); err != nil {
			t.Errorf("Shutdown: %v", err)
		}
	})
	if err := application.Start(ctx); err != nil {
		t.Fatalf("Start: %v", err)
	}
	//nolint:branching-flow // test-side resolution of the named supervisor
	chats := do.MustInvokeNamed[*chatloop.Supervisor](application.injector, "chat-loops")
	deadline := time.Now().Add(5 * time.Second)
	for chats.HealthCheck(context.Background()) == nil && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	err = chats.HealthCheck(context.Background())
	if err == nil || !strings.Contains(err.Error(), "chat receiver loop exited: matrix") {
		t.Fatalf("a rejected sync must fail the chat-loops leg by name, got %v", err)
	}
	recorder := httptest.NewRecorder()
	application.Handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if recorder.Code != http.StatusServiceUnavailable || !strings.Contains(recorder.Body.String(), "chat-loops") {
		t.Fatalf("/healthz = %d %s, want 503 naming chat-loops", recorder.Code, recorder.Body.String())
	}
}
