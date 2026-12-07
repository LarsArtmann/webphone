package pbx

import (
	"context"
	"encoding/base64"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newUpstream(t *testing.T, handler http.HandlerFunc) (*Client, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	client, err := NewClient(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	return client, srv
}

var creds = Credentials{Extension: "1001", Password: "s3cret"}

func TestDisabledClientReturnsErrDisabled(t *testing.T) {
	client, err := NewClient("")
	if err != nil {
		t.Fatal(err)
	}
	if client.Enabled() {
		t.Fatal("empty base URL must mean disabled")
	}
	ctx := context.Background()
	if _, err := client.History(ctx, creds, 30); !errors.Is(err, ErrDisabled) {
		t.Errorf("History: %v", err)
	}
	if _, err := client.VoicemailSummary(ctx, creds); !errors.Is(err, ErrDisabled) {
		t.Errorf("VoicemailSummary: %v", err)
	}
	if _, err := client.VoicemailMessages(ctx, creds); !errors.Is(err, ErrDisabled) {
		t.Errorf("VoicemailMessages: %v", err)
	}
	if err := client.DeleteVoicemail(ctx, creds, "uuid-1"); !errors.Is(err, ErrDisabled) {
		t.Errorf("DeleteVoicemail: %v", err)
	}
	if err := client.SetVoicemailRead(ctx, creds, "uuid-1", true); !errors.Is(err, ErrDisabled) {
		t.Errorf("SetVoicemailRead: %v", err)
	}
}

// The Enabled guard is nil-receiver-safe, so a nil *Client (a Deps field
// nobody wired) short-circuits through do() to ErrDisabled instead of
// panicking on the base-URL deref.
func TestNilClientReturnsErrDisabled(t *testing.T) {
	var client *Client
	if client.Enabled() {
		t.Fatal("nil client must report disabled")
	}
	ctx := context.Background()
	if _, err := client.History(ctx, creds, 30); !errors.Is(err, ErrDisabled) {
		t.Errorf("History: %v", err)
	}
	if _, err := client.VoicemailSummary(ctx, creds); !errors.Is(err, ErrDisabled) {
		t.Errorf("VoicemailSummary: %v", err)
	}
	if _, err := client.VoicemailMessages(ctx, creds); !errors.Is(err, ErrDisabled) {
		t.Errorf("VoicemailMessages: %v", err)
	}
	if err := client.DeleteVoicemail(ctx, creds, "uuid-1"); !errors.Is(err, ErrDisabled) {
		t.Errorf("DeleteVoicemail: %v", err)
	}
	if err := client.SetVoicemailRead(ctx, creds, "uuid-1", false); !errors.Is(err, ErrDisabled) {
		t.Errorf("SetVoicemailRead: %v", err)
	}
	if err := client.VerifyCredentials(ctx, creds); !errors.Is(err, ErrDisabled) {
		t.Errorf("VerifyCredentials: %v", err)
	}
}

func TestNewClientRejectsInvalidBaseURL(t *testing.T) {
	if _, err := NewClient("://no-scheme"); err == nil {
		t.Fatal("invalid base URL must be an error")
	}
}

func TestVerifyCredentials(t *testing.T) {
	t.Run("accepts valid directory credentials", func(t *testing.T) {
		client, _ := newUpstream(t, func(w http.ResponseWriter, r *http.Request) {
			user, pass, ok := r.BasicAuth()
			if !ok || user != creds.Extension || pass != creds.Password {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"new":1,"saved":2}`))
		})
		if err := client.VerifyCredentials(context.Background(), creds); err != nil {
			t.Fatalf("valid credentials rejected: %v", err)
		}
	})
	t.Run("rejects invalid directory credentials with sentinel", func(t *testing.T) {
		client, _ := newUpstream(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
		})
		if err := client.VerifyCredentials(context.Background(), creds); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("want ErrUnauthorized, got %v", err)
		}
	})
	t.Run("maps 403 to the sentinel too", func(t *testing.T) {
		client, _ := newUpstream(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		})
		if err := client.VerifyCredentials(context.Background(), creds); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("want ErrUnauthorized, got %v", err)
		}
	})
	t.Run("surfaces PBX outages as non-sentinel errors", func(t *testing.T) {
		client, _ := newUpstream(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		})
		err := client.VerifyCredentials(context.Background(), creds)
		if err == nil || errors.Is(err, ErrUnauthorized) {
			t.Fatalf("outage must not look like bad credentials: %v", err)
		}
	})
	t.Run("disabled client reports ErrDisabled", func(t *testing.T) {
		client, err := NewClient("")
		if err != nil {
			t.Fatal(err)
		}
		if err := client.VerifyCredentials(context.Background(), creds); !errors.Is(err, ErrDisabled) {
			t.Fatalf("want ErrDisabled, got %v", err)
		}
	})
}

func TestHistorySendsBasicAuthAndDecodes(t *testing.T) {
	var gotPath, gotAuth, gotMethod string
	client, _ := newUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotAuth, gotMethod = r.URL.RequestURI(), r.Header.Get("Authorization"), r.Method
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"entries":[{"caller_id_number":"+441632960961","destination_number":"1001","start":"2026-09-18 10:00","billsec":42}]}`))
	})

	page, err := client.History(context.Background(), creds, 30)
	if err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method: %s", gotMethod)
	}
	if gotPath != "/phone-api/history?limit=30" {
		t.Errorf("request URI: %s", gotPath)
	}
	wantAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte("1001:s3cret"))
	if gotAuth != wantAuth {
		t.Errorf("authorization: got %q, want %q", gotAuth, wantAuth)
	}
	if len(page.Entries) != 1 || page.Entries[0].CallerIDNumber != "+441632960961" || page.Entries[0].Billsec != 42 {
		t.Errorf("decoded entries: %+v", page.Entries)
	}
}

func TestVoicemailEndpointsHitTheirPaths(t *testing.T) {
	var paths []string
	client, _ := newUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		_, _ = w.Write([]byte(`{}`))
	})
	ctx := context.Background()

	if _, err := client.VoicemailSummary(ctx, creds); err != nil {
		t.Fatal(err)
	}
	if _, err := client.VoicemailMessages(ctx, creds); err != nil {
		t.Fatal(err)
	}
	if err := client.SetVoicemailRead(ctx, creds, "uuid-9", true); err != nil {
		t.Fatal(err)
	}
	if err := client.SetVoicemailRead(ctx, creds, "uuid-9", false); err != nil {
		t.Fatal(err)
	}
	if err := client.DeleteVoicemail(ctx, creds, "uuid-9"); err != nil {
		t.Fatal(err)
	}

	want := []string{
		"GET /phone-api/voicemail/1001/summary",
		"GET /phone-api/voicemail/1001/messages",
		"POST /phone-api/voicemail/1001/messages/uuid-9/read",
		"POST /phone-api/voicemail/1001/messages/uuid-9/unread",
		"DELETE /phone-api/voicemail/1001/messages/uuid-9",
	}
	if len(paths) != len(want) {
		t.Fatalf("requests: %v", paths)
	}
	for i, path := range want {
		if paths[i] != path {
			t.Errorf("request %d: got %s, want %s", i, paths[i], path)
		}
	}
}

// TestPhoneAPIVoicemailWireContract pins the client to the telephony
// stack's phone API — the only upstream there is — over a fixture captured
// from its operator API (testdata/phone_api_voicemail.json): every call
// must hit exactly the route the stack serves, and the counts must decode
// from the keys it actually emits. The stack has spelled the saved count
// `saved` since the API was born; a decoder keyed `old` read 0 against
// every real PBX for eleven weeks while every inline fake echoed the
// decoder — this fixture is the copy that can only speak the wire.
func TestPhoneAPIVoicemailWireContract(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "phone_api_voicemail.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Routes map[string]struct {
			Method string `json:"method"`
			Path   string `json:"path"`
		} `json:"routes"`
		Summary  jsontext.Value `json:"summary"`
		Messages jsontext.Value `json:"messages"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const uuid = "be3f1c9a-7d3e-4a5b-9c2d-1f0e8a6b5c4d"
	placeholders := strings.NewReplacer("{ext}", creds.Extension, "{uuid}", uuid)
	bodies := map[string]jsontext.Value{"summary": fixture.Summary, "messages": fixture.Messages}
	served := make(map[string]jsontext.Value, len(fixture.Routes))
	for name, route := range fixture.Routes {
		served[route.Method+" "+placeholders.Replace(route.Path)] = bodies[name]
	}
	var got []string
	client, _ := newUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.Method+" "+r.URL.RequestURI())
		body, ok := served[r.Method+" "+r.URL.Path]
		if !ok {
			http.Error(w, "no such route on the stack's phone API: "+r.Method+" "+r.URL.Path, http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	})
	ctx := context.Background()

	summary, err := client.VoicemailSummary(ctx, creds)
	if err != nil {
		t.Fatal(err)
	}
	if summary.New != 1 || summary.Saved != 2 {
		t.Errorf("summary decoded {New:%d, Saved:%d}; the stack answers {\"new\":1,\"saved\":2}", summary.New, summary.Saved)
	}
	page, err := client.VoicemailMessages(ctx, creds)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Messages) != 2 {
		t.Fatalf("messages decoded %d rows, want 2", len(page.Messages))
	}
	heard, kept := page.Messages[0], page.Messages[1]
	if heard.UUID != uuid || heard.Read || heard.Seconds != 12 || heard.Created != 1795000000 || heard.CIDName != "Alice Example" || heard.CIDNumber != "+441632960961" {
		t.Errorf("first row decoded %+v", heard)
	}
	if !kept.Read || kept.Seconds != 95 || !strings.HasSuffix(kept.AudioURL, "/audio?t=tok&e=1795003600") {
		t.Errorf("second row decoded %+v", kept)
	}
	if err := client.SetVoicemailRead(ctx, creds, uuid, true); err != nil {
		t.Fatal(err)
	}
	if err := client.SetVoicemailRead(ctx, creds, uuid, false); err != nil {
		t.Fatal(err)
	}
	if err := client.DeleteVoicemail(ctx, creds, uuid); err != nil {
		t.Fatal(err)
	}

	want := []string{
		placeholders.Replace(fixture.Routes["summary"].Method + " " + fixture.Routes["summary"].Path),
		placeholders.Replace(fixture.Routes["messages"].Method + " " + fixture.Routes["messages"].Path),
		placeholders.Replace(fixture.Routes["read"].Method + " " + fixture.Routes["read"].Path),
		placeholders.Replace(fixture.Routes["unread"].Method + " " + fixture.Routes["unread"].Path),
		placeholders.Replace(fixture.Routes["delete"].Method + " " + fixture.Routes["delete"].Path),
	}
	if len(got) != len(want) {
		t.Fatalf("requests: %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("request %d: got %s, want %s", i, got[i], want[i])
		}
	}
}

func TestErrorPaths(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		body    string
		wantErr []string
	}{
		{name: "credentials rejected", status: http.StatusUnauthorized, body: "no", wantErr: []string{"rejected the credentials"}},
		{name: "server error", status: http.StatusInternalServerError, body: "boom", wantErr: []string{"HTTP 500"}},
		{name: "malformed response", status: http.StatusOK, body: `{"entries":[`, wantErr: []string{"decode phone api response"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, _ := newUpstream(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			})
			_, err := client.History(context.Background(), creds, 30)
			if err == nil {
				t.Fatal("expected an error")
			}
			for _, want := range tc.wantErr {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not contain %q", err.Error(), want)
				}
			}
		})
	}
}

func TestTransportFailureIsWrapped(t *testing.T) {
	client, _ := newUpstream(t, func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(2 * time.Second)
	})
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := client.History(ctx, creds, 30); err == nil || !strings.Contains(err.Error(), "phone api call") {
		t.Fatalf("transport failure must be wrapped as phone api call error, got %v", err)
	}
}

func TestUpstreamURLKeepsQuery(t *testing.T) {
	client, err := NewClient("https://pbx.example.com")
	if err != nil {
		t.Fatal(err)
	}
	got := client.UpstreamURL("/voicemail/1001/messages", "limit=5")
	if got != "https://pbx.example.com/phone-api/voicemail/1001/messages?limit=5" {
		t.Errorf("resolved %q", got)
	}
}
