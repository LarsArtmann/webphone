package server

import (
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
)

// fakeMessage is one row of the fake mailbox, carrying the phone API's own
// wire field names.
type fakeMessage struct {
	UUID      string `json:"uuid"`
	CIDNumber string `json:"cid_number"`
	CIDName   string `json:"cid_name"`
	Seconds   int    `json:"seconds"`
	Created   int64  `json:"created"`
	Read      bool   `json:"read"`
	AudioURL  string `json:"audio_url"`
}

// fakeMailbox stands in for the PBX's voicemail API with REAL state: the
// summary counts and the message list are derived from the rows, the
// read/unread writes flip them and the DELETE removes them — so a test
// proves a write reached the PBX by reading the mailbox back. Every request
// is recorded. refuseRead names the uuids whose read-state write the PBX
// refuses (the "message vanished" arm).
type fakeMailbox struct {
	mu         sync.Mutex
	rows       []fakeMessage
	requests   []string
	refuseRead map[string]bool
}

func newFakeMailbox(rows ...fakeMessage) *fakeMailbox {
	return &fakeMailbox{rows: rows}
}

func (f *fakeMailbox) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /phone-api/voicemail/{ext}/summary", func(w http.ResponseWriter, _ *http.Request) {
		f.record("GET summary")
		f.mu.Lock()
		defer f.mu.Unlock()
		fresh, saved := 0, 0
		for _, row := range f.rows {
			if row.Read {
				saved++
			} else {
				fresh++
			}
		}
		writeJSON(w, map[string]int{"new": fresh, "saved": saved})
	})
	mux.HandleFunc("GET /phone-api/voicemail/{ext}/messages", func(w http.ResponseWriter, _ *http.Request) {
		f.record("GET messages")
		f.mu.Lock()
		defer f.mu.Unlock()
		writeJSON(w, map[string]any{"messages": f.rows})
	})
	mux.HandleFunc("POST /phone-api/voicemail/{ext}/messages/{uuid}/{state}", func(w http.ResponseWriter, r *http.Request) {
		uuid, state := r.PathValue("uuid"), r.PathValue("state")
		f.record("POST " + state + " " + uuid)
		f.mu.Lock()
		defer f.mu.Unlock()
		if f.refuseRead[uuid] {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		for i := range f.rows {
			if f.rows[i].UUID == uuid {
				f.rows[i].Read = state == "read"
				writeJSON(w, map[string]any{"uuid": uuid, "read": state == "read"})
				return
			}
		}
		w.WriteHeader(http.StatusNotFound)
	})
	mux.HandleFunc("DELETE /phone-api/voicemail/{ext}/messages/{uuid}", func(w http.ResponseWriter, r *http.Request) {
		uuid := r.PathValue("uuid")
		f.record("DELETE " + uuid)
		f.mu.Lock()
		defer f.mu.Unlock()
		kept := f.rows[:0]
		for _, row := range f.rows {
			if row.UUID != uuid {
				kept = append(kept, row)
			}
		}
		f.rows = kept
		w.WriteHeader(http.StatusOK)
	})
	return mux
}

func (f *fakeMailbox) record(what string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, what)
}

func (f *fakeMailbox) saw(needle string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, r := range f.requests {
		if strings.Contains(r, needle) {
			return true
		}
	}
	return false
}

func writeJSON(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.MarshalWrite(w, payload)
}

// postHTMX issues a voicemail write the way an hx-post element does: the
// HX-Request header is what the read lane reads to answer a re-rendered
// panel instead of the terse 204 a plain fetch gets.
func postHTMX(t *testing.T, c *client, path string) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, c.base+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-CSRF-Token", c.token)
	req.Header.Set("HX-Request", "true")
	resp, err := c.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp, readAll(t, resp)
}

var (
	vmRowTag    = regexp.MustCompile(`<article class="wp-row wp-vm-row( wp-unread)?" id="vm-([^"]+)">`)
	vmToggleTag = regexp.MustCompile(`id="vm-read-([^"]+)"[^>]*>([^<]*)</button>`)
	vmCountLine = regexp.MustCompile(`(\d+) new · (\d+) saved`)
)

// vmUnread reads the rendered rows' read state: uuid → unread.
func vmUnread(t *testing.T, page []byte) map[string]bool {
	t.Helper()
	states := map[string]bool{}
	for _, match := range vmRowTag.FindAllStringSubmatch(string(page), -1) {
		states[match[2]] = match[1] == " wp-unread"
	}
	if len(states) == 0 {
		t.Fatalf("no voicemail rows rendered: %.400s", page)
	}
	return states
}

// vmToggleLabel reads one row's toggle label — the control always names
// the state it will SET.
func vmToggleLabel(t *testing.T, page []byte, uuid string) string {
	t.Helper()
	for _, match := range vmToggleTag.FindAllStringSubmatch(string(page), -1) {
		if match[1] == uuid {
			return match[2]
		}
	}
	t.Fatalf("no read toggle for %s: %.400s", uuid, page)
	return ""
}

func vmCounts(t *testing.T, page []byte) string {
	t.Helper()
	match := vmCountLine.FindString(string(page))
	if match == "" {
		t.Fatalf("no mailbox count line: %.400s", page)
	}
	return match
}

// The voicemail chain over the REAL proxy: the panel reads the PBX's
// rows, the delete lane proxies to the PBX and lands as the payload-less
// "voicemail" SSE nudge, and the response re-renders the mailbox as the
// PBX now holds it.
func TestVoicemailChainOverProxy(t *testing.T) {
	mailbox := newFakeMailbox(
		fakeMessage{UUID: "vm-chain-1", CIDNumber: "+441632960401", Seconds: 12, Created: 1795000000, AudioURL: "/voicemail/audio/vm-chain-1.wav"},
		fakeMessage{UUID: "vm-chain-2", CIDNumber: "+441632960402", Seconds: 5, Created: 1795000100, Read: true, AudioURL: "/voicemail/audio/vm-chain-2.wav"},
	)
	pbx := httptest.NewServer(mailbox.handler())
	t.Cleanup(pbx.Close)

	server := newTestServerWithPhoneAPI(t, pbx.URL)
	c := signIn(t, server)
	events := subscribeEvents(t, server)

	_, body := c.do(http.MethodGet, "/partials/voicemail", nil, "")
	if !strings.Contains(string(body), "vm-chain-1") || !strings.Contains(string(body), "+441632960402") {
		t.Fatalf("voicemail panel missing the PBX rows: %.200s", body)
	}
	if got := vmCounts(t, body); got != "1 new · 1 saved" {
		t.Errorf("count line before the delete: %q", got)
	}
	if !mailbox.saw("GET messages") {
		t.Fatal("panel did not reach the PBX")
	}

	resp, respBody := postHTMX(t, c, "/voicemail/delete?uuid=vm-chain-1")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("voicemail delete: %d %s", resp.StatusCode, respBody)
	}
	if !mailbox.saw("DELETE vm-chain-1") {
		t.Fatal("delete did not proxy to the PBX")
	}
	if ev := expectEvent(t, events, "voicemail"); ev.Data != "" {
		t.Fatalf("voicemail nudge must be payload-less, got %q", ev.Data)
	}
	if got := vmCounts(t, respBody); got != "0 new · 1 saved" {
		t.Errorf("count line after the delete: %q", got)
	}
	if unread := vmUnread(t, respBody); len(unread) != 1 || unread["vm-chain-2"] {
		t.Errorf("rows after the delete: %v", unread)
	}
}

// The row toggle is a real mailbox write: the PBX's read flag flips, the
// response re-renders the row from the PBX's new truth, the label names
// the NEXT state, and the count line follows.
func TestVoicemailReadToggleWritesThePBX(t *testing.T) {
	mailbox := newFakeMailbox(
		fakeMessage{UUID: "vm-a", CIDNumber: "+441632960401", Seconds: 12, Created: 1795000000},
		fakeMessage{UUID: "vm-b", CIDNumber: "+441632960402", Seconds: 5, Created: 1795000100, Read: true},
	)
	pbx := httptest.NewServer(mailbox.handler())
	t.Cleanup(pbx.Close)

	server := newTestServerWithPhoneAPI(t, pbx.URL)
	c := signIn(t, server)
	events := subscribeEvents(t, server)

	_, shell := c.do(http.MethodGet, "/voicemail", nil, "")
	if !strings.Contains(string(shell), `id="wp-nav-vm-badge"`) {
		t.Errorf("one unread message must light the nav badge: %.300s", shell)
	}
	if unread := vmUnread(t, shell); !unread["vm-a"] || unread["vm-b"] {
		t.Fatalf("rendered read state before the toggle: %v", unread)
	}
	if got := vmToggleLabel(t, shell, "vm-a"); got != "Mark read" {
		t.Errorf("toggle on an unread row: %q", got)
	}
	if got := vmToggleLabel(t, shell, "vm-b"); got != "Mark unread" {
		t.Errorf("toggle on a read row: %q", got)
	}

	resp, body := postHTMX(t, c, "/voicemail/read?uuid=vm-a&read=1")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("mark read: %d %s", resp.StatusCode, body)
	}
	if !mailbox.saw("POST read vm-a") {
		t.Fatal("the toggle did not reach the PBX")
	}
	if unread := vmUnread(t, body); unread["vm-a"] || unread["vm-b"] {
		t.Errorf("rendered read state after mark-read: %v", unread)
	}
	if got := vmToggleLabel(t, body, "vm-a"); got != "Mark unread" {
		t.Errorf("toggle on a freshly read row: %q", got)
	}
	if got := vmCounts(t, body); got != "0 new · 2 saved" {
		t.Errorf("count line after mark-read: %q", got)
	}
	if strings.Contains(string(body), "/voicemail/read-all") {
		t.Error("the mark-all action must disappear with the last unread row")
	}
	if ev := expectEvent(t, events, "voicemail"); ev.Data != "" {
		t.Fatalf("voicemail nudge must be payload-less, got %q", ev.Data)
	}

	resp, body = postHTMX(t, c, "/voicemail/read?uuid=vm-a&read=0")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("mark unread: %d %s", resp.StatusCode, body)
	}
	if !mailbox.saw("POST unread vm-a") {
		t.Fatal("mark-unread did not reach the PBX's unread route")
	}
	if unread := vmUnread(t, body); !unread["vm-a"] {
		t.Errorf("the row must return to unread: %v", unread)
	}
	if got := vmCounts(t, body); got != "1 new · 1 saved" {
		t.Errorf("count line after mark-unread: %q", got)
	}
	expectEvent(t, events, "voicemail")
}

// The play-marks-read lanes fetch the route without htmx: they get a
// terse 204 (nothing on screen may swap mid-playback) and the nudge still
// re-renders every open voicemail panel. A message the PBX refuses answers
// a plain 502 — and still nudges, because the mailbox moved under the
// request and the re-fetch shows what is true now.
func TestVoicemailReadAnswersPlainFetchesTerse(t *testing.T) {
	mailbox := newFakeMailbox(
		fakeMessage{UUID: "vm-a", CIDNumber: "+441632960401", Seconds: 12, Created: 1795000000},
		fakeMessage{UUID: "vm-b", CIDNumber: "+441632960402", Seconds: 5, Created: 1795000100},
	)
	mailbox.refuseRead = map[string]bool{"vm-b": true}
	pbx := httptest.NewServer(mailbox.handler())
	t.Cleanup(pbx.Close)

	server := newTestServerWithPhoneAPI(t, pbx.URL)
	c := signIn(t, server)
	events := subscribeEvents(t, server)

	resp, body := c.do(http.MethodPost, "/voicemail/read?uuid=vm-a&read=1", nil, "")
	if resp.StatusCode != http.StatusNoContent || len(body) != 0 {
		t.Fatalf("plain-fetch mark-read: %d %q (want a bodiless 204)", resp.StatusCode, body)
	}
	if !mailbox.saw("POST read vm-a") {
		t.Fatal("the plain-fetch lane did not reach the PBX")
	}
	expectEvent(t, events, "voicemail")

	resp, body = c.do(http.MethodPost, "/voicemail/read?uuid=vm-b&read=1", nil, "")
	if resp.StatusCode != http.StatusBadGateway {
		t.Fatalf("refused mark-read: %d %q", resp.StatusCode, body)
	}
	if got := strings.TrimSpace(string(body)); got != "Could not update the message — try again." {
		t.Errorf("refused mark-read copy: %q", got)
	}
	expectEvent(t, events, "voicemail")

	resp, body = c.do(http.MethodPost, "/voicemail/read?read=1", nil, "")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("read without a message id: %d %q", resp.StatusCode, body)
	}
	assertNoEvent(t, events, "voicemail")
}

// The bulk action flips exactly the unread rows — a read row is never
// rewritten — and retires itself once nothing is left to mark.
func TestVoicemailReadAllMarksEveryUnread(t *testing.T) {
	mailbox := newFakeMailbox(
		fakeMessage{UUID: "vm-a", CIDNumber: "+441632960401", Seconds: 12, Created: 1795000200},
		fakeMessage{UUID: "vm-b", CIDNumber: "+441632960402", Seconds: 5, Created: 1795000100},
		fakeMessage{UUID: "vm-c", CIDNumber: "+441632960403", Seconds: 8, Created: 1795000000, Read: true},
	)
	pbx := httptest.NewServer(mailbox.handler())
	t.Cleanup(pbx.Close)

	server := newTestServerWithPhoneAPI(t, pbx.URL)
	c := signIn(t, server)
	events := subscribeEvents(t, server)

	_, page := c.do(http.MethodGet, "/partials/voicemail", nil, "")
	if !strings.Contains(string(page), `hx-post="/voicemail/read-all"`) {
		t.Fatalf("unread rows must offer the mark-all action: %.400s", page)
	}

	resp, body := postHTMX(t, c, "/voicemail/read-all")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("mark all read: %d %s", resp.StatusCode, body)
	}
	for _, uuid := range []string{"vm-a", "vm-b"} {
		if !mailbox.saw("POST read " + uuid) {
			t.Errorf("unread %s was never written", uuid)
		}
	}
	if mailbox.saw("POST read vm-c") {
		t.Error("a read row must not be rewritten")
	}
	if unread := vmUnread(t, body); len(unread) != 3 || unread["vm-a"] || unread["vm-b"] || unread["vm-c"] {
		t.Errorf("rendered read state after mark-all: %v", unread)
	}
	if got := vmCounts(t, body); got != "0 new · 3 saved" {
		t.Errorf("count line after mark-all: %q", got)
	}
	if strings.Contains(string(body), "/voicemail/read-all") {
		t.Error("the mark-all action must retire with the last unread row")
	}
	expectEvent(t, events, "voicemail")

	_, shell := c.do(http.MethodGet, "/voicemail", nil, "")
	if strings.Contains(string(shell), `id="wp-nav-vm-badge"`) {
		t.Error("an empty new-count must leave the nav badge dark")
	}
}

// A partial bulk run is honest about both halves: the rows that did flip
// are saved, the verdict names how many did not, and a retry after the
// PBX heals finishes the job.
func TestVoicemailReadAllReportsPartialFailure(t *testing.T) {
	mailbox := newFakeMailbox(
		fakeMessage{UUID: "vm-a", CIDNumber: "+441632960401", Seconds: 12, Created: 1795000200},
		fakeMessage{UUID: "vm-b", CIDNumber: "+441632960402", Seconds: 5, Created: 1795000100},
	)
	mailbox.refuseRead = map[string]bool{"vm-b": true}
	pbx := httptest.NewServer(mailbox.handler())
	t.Cleanup(pbx.Close)

	server := newTestServerWithPhoneAPI(t, pbx.URL)
	c := signIn(t, server)
	events := subscribeEvents(t, server)

	resp, body := postHTMX(t, c, "/voicemail/read-all")
	if resp.StatusCode != http.StatusBadGateway {
		t.Fatalf("partial mark-all: %d %s", resp.StatusCode, body)
	}
	if !strings.Contains(string(body), "wp-error") || !strings.Contains(string(body), "1 of 2 messages marked read") {
		t.Errorf("partial mark-all lost its honest verdict: %s", body)
	}
	if unread := vmUnread(t, body); unread["vm-a"] || !unread["vm-b"] {
		t.Errorf("rendered read state after a partial run: %v", unread)
	}
	if got := vmCounts(t, body); got != "1 new · 1 saved" {
		t.Errorf("count line after a partial run: %q", got)
	}
	expectEvent(t, events, "voicemail")

	mailbox.mu.Lock()
	mailbox.refuseRead = nil
	mailbox.mu.Unlock()
	resp, body = postHTMX(t, c, "/voicemail/read-all")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("mark-all retry: %d %s", resp.StatusCode, body)
	}
	if unread := vmUnread(t, body); unread["vm-a"] || unread["vm-b"] {
		t.Errorf("the retry must finish the job: %v", unread)
	}
	expectEvent(t, events, "voicemail")
}

// The German delete toast names ONE message: it used to read "Mailbox
// gelöscht." — "mailbox deleted" — for a single removed message.
func TestVoicemailDeleteToastNamesOneMessageInGerman(t *testing.T) {
	mailbox := newFakeMailbox(
		fakeMessage{UUID: "vm-a", CIDNumber: "+441632960401", Seconds: 12, Created: 1795000000},
	)
	pbx := httptest.NewServer(mailbox.handler())
	t.Cleanup(pbx.Close)

	server := newTestServerWithPhoneAPI(t, pbx.URL)
	c := signIn(t, server)

	req, err := http.NewRequest(http.MethodPost, c.base+"/voicemail/delete?uuid=vm-a", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-CSRF-Token", c.token)
	req.Header.Set("HX-Request", "true")
	req.Header.Set("Accept-Language", "de-DE,de;q=0.9")
	resp, err := c.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body := readAll(t, resp)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("voicemail delete: %d %s", resp.StatusCode, body)
	}
	if got := resp.Header.Get("HX-Trigger"); !strings.Contains(got, "Mailbox-Nachricht gelöscht.") || strings.Contains(got, "Mailbox gelöscht") {
		t.Errorf("German delete toast: %q", got)
	}
}
