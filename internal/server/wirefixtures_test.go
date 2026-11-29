package server

import (
	"encoding/json/v2"
	"maps"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/larsartmann/webphone/internal/sso/handoff"
)

// TestWireFixtureFilesPinTheConsumerContract decodes every rendered
// fixture and pins the keys the native shell's parsers read — a
// renamed key must red HERE (server side) and in the shell's vendored
// copy (its JVM tests), never at the first device boot.
func TestWireFixtureFilesPinTheConsumerContract(t *testing.T) {
	files := RenderWireFixtureFiles()

	wantNames := []string{
		"push-device-register-request.json",
		"push-fcm-draft-ready.json",
		"push-fcm-ring-end.json",
		"push-fcm-ring.json",
		"push-ntfy-draft-ready.json",
		"push-ntfy-ring-end.json",
		"push-ntfy-ring.json",
		"session-identity-brokered.json",
		"session-identity-password.json",
		"sso-handoff.json",
	}
	if len(files) != len(wantNames) {
		t.Fatalf("fixture set has %d files, want %d: %v", len(files), len(wantNames), files)
	}
	for _, name := range wantNames {
		body, ok := files[name]
		if !ok {
			t.Fatalf("fixture %s missing", name)
		}
		var decoded map[string]any
		if err := json.Unmarshal(body, &decoded); err != nil {
			t.Fatalf("fixture %s does not decode: %v", name, err)
		}
	}

	// The exactly-one-credential rule: each session arm carries its
	// credential field and NOT the other's.
	for name, credential := range map[string]string{
		"session-identity-password.json": "password",
		"session-identity-brokered.json": "sip_credential",
	} {
		body := string(files[name])
		if !strings.Contains(body, `"`+credential+`":"`) {
			t.Errorf("%s lacks its credential field %q: %s", name, credential, body)
		}
		other := "sip_credential"
		if credential == "sip_credential" {
			other = "password"
		}
		if strings.Contains(body, `"`+other+`"`) {
			t.Errorf("%s carries BOTH credential fields (%q present too): %s", name, other, body)
		}
		for _, key := range []string{"extension", "did"} {
			if !strings.Contains(body, `"`+key+`":`) {
				t.Errorf("%s lacks key %q: %s", name, key, body)
			}
		}
	}

	// The ring fact's keys on both transports — the shell's router keys.
	// FCM carries them flat in data; ntfy embeds the fact as compact JSON
	// inside the message field, so that string is parsed, not grepped.
	for name, body := range files {
		if !strings.HasPrefix(name, "push-fcm-") {
			continue
		}
		if !strings.Contains(string(body), `"event":"`) {
			t.Errorf("%s lacks the event key: %s", name, body)
		}
	}
	for name, body := range files {
		if !strings.HasPrefix(name, "push-ntfy-") {
			continue
		}
		var envelope struct {
			Message string `json:"message"`
		}
		if err := json.Unmarshal(body, &envelope); err != nil {
			t.Fatalf("%s does not decode: %v", name, err)
		}
		var fact map[string]any
		if err := json.Unmarshal([]byte(envelope.Message), &fact); err != nil {
			t.Errorf("%s message field is not the compact-JSON fact (%q): %v", name, envelope.Message, err)
			continue
		}
		if _, ok := fact["event"]; !ok {
			t.Errorf("%s inner fact lacks the event key: %s", name, envelope.Message)
		}
	}

	// The registration request's keys — the shell ENCODES these.
	register := string(files["push-device-register-request.json"])
	for _, key := range []string{"device_id", "transport", "token"} {
		if !strings.Contains(register, `"`+key+`":`) {
			t.Errorf("register fixture lacks key %q: %s", key, register)
		}
	}
}

// TestHandoffWireFixturePinsTheShellContract decodes the sign-in
// handoff's fixture the way the Android shell does: every wire NAME is a
// KEY of the payload, the begin query is a well-formed attempt, and the
// return link is the server's own render of the ticket the finish query
// names. A renamed name must red here and in the shell's vendored copy.
func TestHandoffWireFixturePinsTheShellContract(t *testing.T) {
	var wire struct {
		Shell        string `json:"shell"`
		SecretShape  string `json:"secret_shape"`
		MarkerCookie string `json:"marker_cookie"`
		ReturnURL    string `json:"return_url"`
		Begin        struct {
			Query map[string]string `json:"query"`
		} `json:"begin"`
		Finish struct {
			Query   map[string]string `json:"query"`
			Headers map[string]string `json:"headers"`
		} `json:"finish"`
	}
	if err := json.Unmarshal(RenderWireFixtureFiles()["sso-handoff.json"], &wire); err != nil {
		t.Fatalf("sso-handoff.json does not decode: %v", err)
	}
	assertKeys := func(where string, got map[string]string, want ...string) {
		t.Helper()
		if !slices.Equal(slices.Sorted(maps.Keys(got)), slices.Sorted(slices.Values(want))) {
			t.Errorf("%s carries %v, want exactly %v", where, maps.Keys(got), want)
		}
	}
	assertKeys("the begin query", wire.Begin.Query, handoff.ShellParam, handoff.AppStateParam, handoff.ProofParam)
	assertKeys("the finish query", wire.Finish.Query, handoff.TicketParam)
	assertKeys("the finish headers", wire.Finish.Headers, handoff.ShellHeader, handoff.ShellProofHeader)

	if wire.Shell != handoff.Android ||
		wire.SecretShape != "^[A-Za-z0-9_-]{16,128}$" ||
		wire.MarkerCookie != handoff.ShellCookie ||
		wire.Begin.Query[handoff.ShellParam] != handoff.Android ||
		wire.Finish.Headers[handoff.ShellHeader] != handoff.Android {
		t.Errorf("the fixture's names are not the constants the server speaks: %+v", wire)
	}
	if _, err := handoff.ParseAttempt(url.Values{
		handoff.ShellParam:    {wire.Shell},
		handoff.AppStateParam: {wire.Begin.Query[handoff.AppStateParam]},
		handoff.ProofParam:    {wire.Begin.Query[handoff.ProofParam]},
	}); err != nil {
		t.Errorf("the fixture's begin query is not a well-formed attempt: %v", err)
	}
	link, err := url.Parse(wire.ReturnURL)
	if err != nil {
		t.Fatalf("return link %q does not parse: %v", wire.ReturnURL, err)
	}
	if query := link.Query(); query.Get(handoff.AppStateParam) != wire.Begin.Query[handoff.AppStateParam] ||
		query.Get(handoff.TicketParam) != wire.Finish.Query[handoff.TicketParam] {
		t.Errorf("the return link %q does not carry the begin nonce and the finish ticket", wire.ReturnURL)
	}
	if wire.Finish.Headers[handoff.ShellProofHeader] != wire.Begin.Query[handoff.ProofParam] {
		t.Error("the finish proof is not the proof the begin hop bound the ticket to")
	}
	if want := handoff.ReturnURL(wire.Finish.Query[handoff.TicketParam], wire.Begin.Query[handoff.AppStateParam]); wire.ReturnURL != want {
		t.Errorf("return link %q is not the server's own render %q", wire.ReturnURL, want)
	}
}
