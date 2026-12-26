package server

import (
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/larsartmann/webphone/internal/pbx/pbxtest"
)

// The native phone API surface: the same paths, methods, status codes and
// JSON the Python phone API served, read from FreeSWITCH through the pbx
// seam (phoneapi_rig_test.go builds it over captured event-socket
// exchanges). The island's panels consume exactly these answers.

func newStandardRig(t testing.TB) *phoneAPIRig {
	t.Helper()
	rig := newPhoneAPIRig(t, rigPeerOptions(), rigSeed(rigMessageUUID, 1795000000), rigSeed(rigNilUUID, 1794900000))
	rig.writeWAV(t, rigMessageUUID, []byte(rigWAV))
	return rig
}

// writeRigCDR puts one own call and one foreign call into the CDR file,
// in mod_cdr_csv's default template.
func writeRigCDR(t testing.TB, rig *phoneAPIRig) {
	t.Helper()
	lines := []string{
		cdrDefaultLine("+4989000000", "1002", "2026-12-18 10:00:00", "uuid-b"),
		cdrDefaultLine("+49301111", "1001", "2026-12-18 11:00:00", "uuid-a"),
	}
	if err := os.WriteFile(rig.cdr, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func cdrDefaultLine(destination, accountcode, start, uuid string) string {
	fields := []string{"Caller", accountcode, destination, "default", start, "", start, "42", "42", "NORMAL_CLEARING", uuid, ""}
	return `"` + strings.Join(fields, `","`) + `", "` + accountcode + `"`
}

func TestPhoneAPIServesTheIslandContractFromFreeSWITCH(t *testing.T) {
	rig := newStandardRig(t)
	writeRigCDR(t, rig)
	server := newTestServerWithPhoneAPI(t, rig.client)
	events := subscribeEvents(t, server)
	c := signInNative(t, server)

	// The count probe: the Python API's JSON shape and headers.
	resp, body := c.do(http.MethodGet, "/phone-api/voicemail/1001/summary", nil, "")
	if resp.StatusCode != http.StatusOK || string(body) != `{"new":2,"saved":0}` {
		t.Fatalf("summary: %d %s", resp.StatusCode, body)
	}
	for header, want := range map[string]string{
		"Content-Type":           "application/json",
		"Cache-Control":          "no-store",
		"X-Content-Type-Options": "nosniff",
		"Referrer-Policy":        "no-referrer",
	} {
		if got := resp.Header.Get(header); got != want {
			t.Errorf("%s: got %q, want %q", header, got, want)
		}
	}
	// The count probe cannot change what the panel shows: it stays silent.
	assertNoEvent(t, events, "voicemail")

	// The message list: newest first, session-authenticated audio URLs.
	resp, body = c.do(http.MethodGet, "/phone-api/voicemail/1001/messages", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("messages: %d %s", resp.StatusCode, body)
	}
	want := `{"messages":[{"uuid":"` + rigMessageUUID + `","created":1795000000,"read":false,"cid_name":"","cid_number":"+441632960961","seconds":12,` +
		`"audio_url":"/phone-api/voicemail/1001/messages/` + rigMessageUUID + `/audio"},` +
		`{"uuid":"` + rigNilUUID + `","created":1794900000,"read":false,"cid_name":"","cid_number":"+441632960961","seconds":12,` +
		`"audio_url":"/phone-api/voicemail/1001/messages/` + rigNilUUID + `/audio"}]}`
	if string(body) != want {
		t.Errorf("messages:\n got %s\nwant %s", body, want)
	}
	if nudge := expectEvent(t, events, "voicemail"); nudge.Data != "" {
		t.Fatalf("voicemail nudge must be payload-less, got %.80q", nudge.Data)
	}

	// The audio byte stream: a single byte range answers 206 with the
	// range headers a media element needs, and stays silent.
	rangeResp, rangeBody := c.doWithHeader(http.MethodGet, "/phone-api/voicemail/1001/messages/"+rigMessageUUID+"/audio", "Range", "bytes=0-3")
	if rangeResp.StatusCode != http.StatusPartialContent || string(rangeBody) != "RIFF" {
		t.Fatalf("range request: %d %q (want 206 RIFF)", rangeResp.StatusCode, rangeBody)
	}
	for header, want := range map[string]string{
		"Content-Range":    "bytes 0-3/8",
		"Content-Type":     "audio/wav",
		"Accept-Ranges":    "bytes",
		"Cache-Control":    "private, max-age=3600",
		"Last-Modified":    "",
		"WWW-Authenticate": "",
	} {
		if got := rangeResp.Header.Get(header); got != want {
			t.Errorf("%s: got %q, want %q", header, got, want)
		}
	}
	assertNoEvent(t, events, "voicemail")

	// Every write answers the Python API's body and nudges. The peer only
	// replays: a write never moves a row, so the re-read counts are the
	// file's.
	for _, write := range []struct {
		method, path, want string
	}{
		{http.MethodPost, "/phone-api/voicemail/1001/messages/" + rigMessageUUID + "/unread", `{"uuid":"` + rigMessageUUID + `","read":false,"new":2,"saved":0}`},
		{http.MethodPost, "/phone-api/voicemail/1001/messages/" + rigNilUUID + "/read", `{"uuid":"` + rigNilUUID + `","read":true,"new":2,"saved":0}`},
		{http.MethodDelete, "/phone-api/voicemail/1001/messages/" + rigNilUUID, `{"deleted":"` + rigNilUUID + `","new":2,"saved":0}`},
		{http.MethodDelete, "/phone-api/voicemail/1001/messages/" + rigMessageUUID, `{"deleted":"` + rigMessageUUID + `","new":2,"saved":0}`},
	} {
		writeResp, writeBody := c.do(write.method, write.path, nil, "")
		if writeResp.StatusCode != http.StatusOK || string(writeBody) != write.want {
			t.Fatalf("write %s %s: %d %s (want %s)", write.method, write.path, writeResp.StatusCode, writeBody, write.want)
		}
		if ev := expectEvent(t, events, "voicemail"); ev.Data != "" {
			t.Fatalf("voicemail nudge must be payload-less, got %.80q", ev.Data)
		}
	}
	// The writes reached the socket as the captured commands, mailbox
	// included, each after its own authentication.
	heard := strings.Join(rig.peer.Heard(), "\n")
	for _, command := range []string{
		"api vm_read 1001@pbx.test unread " + rigMessageUUID,
		"api vm_read 1001@pbx.test read " + rigNilUUID,
		"api vm_delete 1001@pbx.test " + rigNilUUID,
		"api vm_delete 1001@pbx.test " + rigMessageUUID,
	} {
		if !strings.Contains(heard, command) {
			t.Errorf("the socket never carried %q", command)
		}
	}

	// History: the session extension's own calls, and no nudge.
	resp, body = c.do(http.MethodGet, "/phone-api/history?limit=5", nil, "")
	wantHistory := `{"entries":[{"caller_id_number":"1001","destination_number":"+49301111","context":"default","start":"2026-12-18 11:00:00","answer":"","end":"2026-12-18 11:00:00","duration":42,"billsec":42,"hangup_cause":"NORMAL_CLEARING","uuid":"uuid-a","accountcode":"1001"}]}`
	if resp.StatusCode != http.StatusOK || string(body) != wantHistory {
		t.Errorf("history: %d\n got %s\nwant %s", resp.StatusCode, body, wantHistory)
	}
	assertNoEvent(t, events, "voicemail")

	// Unknown paths surface as the API's 404, not 500.
	resp, body = c.do(http.MethodGet, "/phone-api/nope", nil, "")
	if resp.StatusCode != http.StatusNotFound || string(body) != `{"error":"not found"}` {
		t.Errorf("unknown path: %d %s", resp.StatusCode, body)
	}
}

func TestPhoneAPIDisabledReturns503(t *testing.T) {
	c := signIn(t, newTestServer(t))
	resp, body := c.do(http.MethodGet, "/phone-api/history", nil, "")
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("phone api without a phone_api block: %d %s (want 503)", resp.StatusCode, body)
	}
	if got := resp.Header.Get("Retry-After"); got == "" {
		t.Error("the 503 must carry a Retry-After hint")
	}
}

// The session is the caller: a path naming another extension is refused
// before any mailbox is read, and no socket opens for it.
func TestPhoneAPIRefusesAnotherExtension(t *testing.T) {
	rig := newPhoneAPIRig(t, rigPeerOptions(), rigSeed(rigMessageUUID, 1795000000), pbxtest.Seed{Extension: "1002", UUID: "22222222-2222-2222-2222-222222222222", Created: 1})
	server := newTestServerWithPhoneAPI(t, rig.client)
	c := signInNative(t, server)
	before := len(rig.peer.Heard())

	for path, want := range map[string]int{
		"/phone-api/voicemail/1002/summary":  http.StatusUnauthorized,
		"/phone-api/voicemail/1002/messages": http.StatusUnauthorized,
		"/phone-api/voicemail/1002":          http.StatusUnauthorized,
		"/phone-api/voicemail/1002/messages/22222222-2222-2222-2222-222222222222/audio": http.StatusUnauthorized,
		"/phone-api/voicemail/abc/summary":                                              http.StatusNotFound,
		"/phone-api/voicemail/":                                                         http.StatusNotFound,
	} {
		resp, body := c.do(http.MethodGet, path, nil, "")
		if resp.StatusCode != want {
			t.Errorf("GET %s: got %d %s, want %d", path, resp.StatusCode, body, want)
		}
		if want == http.StatusUnauthorized && string(body) != `{"error":"unauthorized"}` {
			t.Errorf("GET %s: body %s", path, body)
		}
		if got := resp.Header.Get("WWW-Authenticate"); got != "" {
			t.Errorf("GET %s: a WWW-Authenticate header %q would open the browser's Basic prompt", path, got)
		}
	}
	resp, body := c.do(http.MethodDelete, "/phone-api/voicemail/1002/messages/22222222-2222-2222-2222-222222222222", nil, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("a foreign delete: got %d %s, want 401", resp.StatusCode, body)
	}
	if heard := rig.peer.Heard(); len(heard) != before {
		t.Errorf("a refused path reached the socket: %q", heard[before:])
	}
}

func TestPhoneAPIAnonymousIs401(t *testing.T) {
	c := clientFor(t, newTestServer(t))
	resp, body := c.do(http.MethodGet, "/phone-api/voicemail/1001/summary", nil, "")
	if resp.StatusCode != http.StatusUnauthorized || !strings.Contains(string(body), "sign in first") {
		t.Fatalf("anonymous phone api: %d %s (want 401 sign in first)", resp.StatusCode, body)
	}
}

// The audio route's Range rules are the Python API's: one range answers
// 206 (clamped to the file), a comma list or any other syntax gives the
// whole file, a range naming no byte gives the API's own 416 body.
func TestPhoneAPIAudioRangeParity(t *testing.T) {
	rig := newStandardRig(t)
	server := newTestServerWithPhoneAPI(t, rig.client)
	c := signInNative(t, server)
	audio := "/phone-api/voicemail/1001/messages/" + rigMessageUUID + "/audio"

	cases := []struct {
		name, rangeHeader, wantBody, wantContentRange string
		wantStatus                                    int
	}{
		{name: "no Range", rangeHeader: "", wantStatus: http.StatusOK, wantBody: rigWAV},
		{name: "a single range", rangeHeader: "bytes=0-3", wantStatus: http.StatusPartialContent, wantBody: "RIFF", wantContentRange: "bytes 0-3/8"},
		{name: "an open end", rangeHeader: "bytes=4-", wantStatus: http.StatusPartialContent, wantBody: "WAV!", wantContentRange: "bytes 4-7/8"},
		{name: "a suffix", rangeHeader: "bytes=-4", wantStatus: http.StatusPartialContent, wantBody: "WAV!", wantContentRange: "bytes 4-7/8"},
		{name: "an end past the file is clamped", rangeHeader: "bytes=0-999", wantStatus: http.StatusPartialContent, wantBody: rigWAV, wantContentRange: "bytes 0-7/8"},
		{name: "a comma list gives the whole file", rangeHeader: "bytes=0-1,3-4", wantStatus: http.StatusOK, wantBody: rigWAV},
		{name: "other syntax gives the whole file", rangeHeader: "bytes=abc", wantStatus: http.StatusOK, wantBody: rigWAV},
		{name: "a start at the end", rangeHeader: "bytes=8-", wantStatus: http.StatusRequestedRangeNotSatisfiable, wantBody: `{"error":"range not satisfiable"}`, wantContentRange: "bytes */8"},
		{name: "an end before the start", rangeHeader: "bytes=3-1", wantStatus: http.StatusRequestedRangeNotSatisfiable, wantBody: `{"error":"range not satisfiable"}`, wantContentRange: "bytes */8"},
		{name: "an empty suffix", rangeHeader: "bytes=-0", wantStatus: http.StatusRequestedRangeNotSatisfiable, wantBody: `{"error":"range not satisfiable"}`, wantContentRange: "bytes */8"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp, body := c.doWithHeader(http.MethodGet, audio, "Range", tc.rangeHeader)
			if resp.StatusCode != tc.wantStatus || string(body) != tc.wantBody {
				t.Fatalf("got %d %q, want %d %q", resp.StatusCode, body, tc.wantStatus, tc.wantBody)
			}
			if got := resp.Header.Get("Content-Range"); got != tc.wantContentRange {
				t.Errorf("Content-Range: got %q, want %q", got, tc.wantContentRange)
			}
			if tc.wantStatus == http.StatusOK {
				if got := resp.Header.Get("Accept-Ranges"); got != "bytes" {
					t.Errorf("a full answer offers ranges: got %q", got)
				}
			}
			if tc.wantStatus == http.StatusRequestedRangeNotSatisfiable {
				if got := resp.Header.Get("Content-Type"); got != "application/json" {
					t.Errorf("the 416 body is JSON: got %q", got)
				}
			}
		})
	}

	// The three 404s of the route, each with its own body.
	_, body := c.do(http.MethodGet, "/phone-api/voicemail/1001/messages/99999999-9999-9999-9999-999999999999/audio", nil, "")
	if string(body) != `{"error":"no such message"}` {
		t.Errorf("an unknown message: %s", body)
	}
	resp, body := c.do(http.MethodGet, "/phone-api/voicemail/1001/messages/"+rigNilUUID+"/audio", nil, "")
	if resp.StatusCode != http.StatusNotFound || string(body) != `{"error":"audio not found"}` {
		t.Errorf("a message without its recording: %d %s", resp.StatusCode, body)
	}
	// The query the old token URLs carried is ignored, not required.
	resp, body = c.do(http.MethodGet, audio+"?t=tok&e=1", nil, "")
	if resp.StatusCode != http.StatusOK || string(body) != rigWAV {
		t.Errorf("a stale token URL: %d %q", resp.StatusCode, body)
	}
}

// A uuid that is not in the caller's inbox is refused before any socket
// opens: FreeSWITCH answers +OK to a uuid it does not know, so the
// mailbox check is the only guard the write has.
func TestPhoneAPIWriteRefusesAForeignMessage(t *testing.T) {
	rig := newPhoneAPIRig(t, rigPeerOptions(), rigSeed(rigMessageUUID, 1795000000), pbxtest.Seed{Extension: "1002", UUID: "22222222-2222-2222-2222-222222222222", Created: 1})
	server := newTestServerWithPhoneAPI(t, rig.client)
	c := signInNative(t, server)
	before := len(rig.peer.Heard())

	for _, write := range []struct{ method, path string }{
		{http.MethodDelete, "/phone-api/voicemail/1001/messages/22222222-2222-2222-2222-222222222222"},
		{http.MethodPost, "/phone-api/voicemail/1001/messages/22222222-2222-2222-2222-222222222222/read"},
	} {
		resp, body := c.do(write.method, write.path, nil, "")
		if resp.StatusCode != http.StatusNotFound || string(body) != `{"error":"no such message"}` {
			t.Errorf("%s %s: got %d %s, want 404 no such message", write.method, write.path, resp.StatusCode, body)
		}
	}
	if heard := rig.peer.Heard(); len(heard) != before {
		t.Errorf("a refused write reached the socket: %q", heard[before:])
	}
}

// The event socket's own refusal is the API's 404 with that answer: the
// reply is the one text that says what FreeSWITCH disliked.
func TestPhoneAPIWriteRefusalQuotesTheSocket(t *testing.T) {
	// The framing is the captured api/response shape; the answer itself
	// is read from mod_voicemail.c 1.11.1 (voicemail_delete_api_function)
	// and was never captured.
	options := rigPeerOptions()
	options.Planted = map[string]string{
		"api vm_delete 1001@pbx.test " + rigMessageUUID: pbxtest.APIResponse("-ERR can't find user or profile.\n"),
	}
	rig := newPhoneAPIRig(t, options, rigSeed(rigMessageUUID, 1795000000))
	server := newTestServerWithPhoneAPI(t, rig.client)
	c := signInNative(t, server)

	resp, body := c.do(http.MethodDelete, "/phone-api/voicemail/1001/messages/"+rigMessageUUID, nil, "")
	if resp.StatusCode != http.StatusNotFound || string(body) != `{"error":"-ERR can't find user or profile."}` {
		t.Errorf("a refused delete: got %d %s", resp.StatusCode, body)
	}
}

// A socket that cannot be asked is a 502 with the write's own body, and
// it nudges nothing: the panel has no reason to re-fetch.
func TestPhoneAPIWriteOnADeadSocketIs502(t *testing.T) {
	rig := newPhoneAPIRig(t, rigPeerOptions(), rigSeed(rigMessageUUID, 1795000000))
	server := newTestServerWithPhoneAPI(t, rig.deadSocket(t))
	events := subscribeEvents(t, server)
	c := mintedClient(t, server, server.sessions, "1001", "")

	resp, body := c.do(http.MethodDelete, "/phone-api/voicemail/1001/messages/"+rigMessageUUID, nil, "")
	if resp.StatusCode != http.StatusBadGateway || string(body) != `{"error":"voicemail delete failed"}` {
		t.Errorf("delete on a dead socket: got %d %s", resp.StatusCode, body)
	}
	resp, body = c.do(http.MethodPost, "/phone-api/voicemail/1001/messages/"+rigMessageUUID+"/read", nil, "")
	if resp.StatusCode != http.StatusBadGateway || string(body) != `{"error":"voicemail update failed"}` {
		t.Errorf("mark read on a dead socket: got %d %s", resp.StatusCode, body)
	}
	assertNoEvent(t, events, "voicemail")
	// The reads still answer from the voicemail database.
	resp, body = c.do(http.MethodGet, "/phone-api/voicemail/1001/summary", nil, "")
	if resp.StatusCode != http.StatusOK || string(body) != `{"new":1,"saved":0}` {
		t.Errorf("summary beside a dead socket: %d %s", resp.StatusCode, body)
	}
}

// Only the API's own method and shape exist; anything else is its 404.
func TestPhoneAPIShapesThatDoNotExistAre404(t *testing.T) {
	rig := newStandardRig(t)
	server := newTestServerWithPhoneAPI(t, rig.client)
	c := signInNative(t, server)

	for _, call := range []struct{ method, path string }{
		{http.MethodGet, "/phone-api/voicemail/1001/messages/" + rigMessageUUID},
		{http.MethodPost, "/phone-api/voicemail/1001/summary"},
		{http.MethodPost, "/phone-api/voicemail/1001/messages"},
		{http.MethodGet, "/phone-api/voicemail/1001/messages/" + rigMessageUUID + "/read"},
		{http.MethodDelete, "/phone-api/history"},
		{http.MethodGet, "/phone-api/voicemail/1001/messages/a.b/audio"},
		{http.MethodGet, "/phone-api/voicemail/1001/messages/" + rigMessageUUID + "/unknown"},
		{http.MethodGet, "/phone-api/voicemail/1001/unknown"},
		{http.MethodGet, "/phone-api/voicemail/1001/messages/" + rigMessageUUID + "/audio/extra"},
	} {
		resp, body := c.do(call.method, call.path, nil, "")
		if resp.StatusCode != http.StatusNotFound || string(body) != `{"error":"not found"}` {
			t.Errorf("%s %s: got %d %s, want 404 not found", call.method, call.path, resp.StatusCode, body)
		}
	}
}

// doWithHeader sends one GET carrying an extra header (the Range of a
// media element); the session cookie rides as on every call.
func (c *client) doWithHeader(method, path, header, value string) (*http.Response, []byte) {
	c.t.Helper()
	req, err := http.NewRequest(method, c.base+path, nil)
	if err != nil {
		c.t.Fatal(err)
	}
	if value != "" {
		req.Header.Set(header, value)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	return resp, readAll(c.t, resp)
}
