package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestVoicemailRowsOfferCallBack pins the callback affordance: every
// voicemail row whose sender left a CID number carries a data-dial
// button; anonymous senders render no dead button.
func TestVoicemailRowsOfferCallBack(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uri := r.URL.RequestURI()
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasPrefix(uri, "/phone-api/voicemail/") && strings.HasSuffix(uri, "/summary"):
			_, _ = w.Write([]byte(`{"new":1,"saved":1}`))
		case strings.HasPrefix(uri, "/phone-api/voicemail/"):
			_, _ = w.Write([]byte(`{"messages":[
				{"uuid":"vm-1","cid_number":"+441632960961","cid_name":"Alice","seconds":12,"created":1758300000,"read":false,"audio_url":"/phone-api/voicemail/1001/messages/vm-1/audio"},
				{"uuid":"vm-2","cid_number":"","cid_name":"Withheld","seconds":8,"created":1758300100,"read":true,"audio_url":"/phone-api/voicemail/1001/messages/vm-2/audio"}
			]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(upstream.Close)

	server := newTestServerWithPhoneAPI(t, upstream.URL)
	c := signIn(t, server)

	_, body := c.do(http.MethodGet, "/partials/voicemail", nil, "")
	page := string(body)
	if !strings.Contains(page, `data-dial="+441632960961"`) {
		t.Errorf("voicemail row missing the callback button: %.400s", page)
	}
	if !strings.Contains(page, `data-sms="+441632960961"`) || !strings.Contains(page, `data-save-contact="+441632960961"`) {
		t.Errorf("voicemail row missing the sms/save-contact affordances: %.400s", page)
	}
	if got := strings.Count(page, "data-dial="); got != 1 {
		t.Errorf("messages without a CID number must render no dial button: %d data-dial attributes", got)
	}
}

// TestVoicemailRowsCarryStableMorphIds pins the im-preserve audit's one
// stateful morph surface: the voicemail panel re-fetches its partial into
// #tab-content on every "voicemail" nudge (hx-swap morph), and idiomorph
// keeps an element whose id exists in BOTH trees morphing it in place —
// so rows that move and an <audio> mid-playback survive the swap instead
// of being re-created (playback would reset). The uuid-derived ids ARE
// the opt-out; dropping them silently reintroduces the re-creation bug.
//
// Surviving the swap by id is not enough (2026-12-10, prod): the phone API
// mints a fresh signed streaming token on every message-list read, so the
// re-fetched partial carries a different recording URL each time, and a
// src attribute would be synced onto the kept element — which re-runs the
// media load algorithm and silences the clip. The player's own read
// receipt triggers exactly that swap, so every clip died at its first
// millisecond. The URL rides data-vm-src and the shell is the only writer
// of src; this pins the served half of that contract (the browser half is
// the workflow E2E's "J-vm live recording plays", whose fake mints the
// token per response like the real API).
func TestVoicemailRowsCarryStableMorphIds(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uri := r.URL.RequestURI()
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasPrefix(uri, "/phone-api/voicemail/") && strings.HasSuffix(uri, "/summary"):
			_, _ = w.Write([]byte(`{"new":1,"saved":0}`))
		case strings.HasPrefix(uri, "/phone-api/voicemail/"):
			_, _ = w.Write([]byte(`{"messages":[
				{"uuid":"vm-1","cid_number":"+441632960961","cid_name":"Alice","seconds":12,"created":1758300000,"read":false,"audio_url":"/phone-api/voicemail/1001/messages/vm-1/audio?t=tok&e=1795003600"}
			]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(upstream.Close)

	server := newTestServerWithPhoneAPI(t, upstream.URL)
	c := signIn(t, server)

	_, body := c.do(http.MethodGet, "/partials/voicemail", nil, "")
	page := string(body)
	for _, want := range []string{
		`id="vm-vm-1"`,
		`id="vm-audio-vm-1"`,
		`data-vm-src="/phone-api/voicemail/1001/messages/vm-1/audio?t=tok&amp;e=1795003600"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("voicemail partial missing %s: idiomorph cannot persist the node across the re-fetch morph: %.400s", want, page)
		}
	}
	// The audio element must never carry src: idiomorph syncs it onto the
	// kept node whenever the re-rendered token differs, and a changed src
	// re-runs the media load algorithm (the clip goes silent mid-playback).
	if start := strings.Index(page, `<audio `); start >= 0 {
		if element := page[start : start+strings.Index(page[start:], ">")+1]; strings.Contains(element, ` src=`) {
			t.Errorf("the audio element must carry data-vm-src, never src (a morph would re-load it mid-playback): %s", element)
		}
	} else {
		t.Errorf("voicemail partial renders no audio element: %.400s", page)
	}
}

// TestVoicemailRowsRenderPlayerChrome pins the M13 player contract: the
// audio element ships WITHOUT native controls (the custom chrome drives
// it), the play/speed buttons and waveform canvas carry the uuid ids the
// shell wires, and both label variants ride the server-rendered data
// attributes so the per-extension language survives the JS toggle.
func TestVoicemailRowsRenderPlayerChrome(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uri := r.URL.RequestURI()
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasPrefix(uri, "/phone-api/voicemail/") && strings.HasSuffix(uri, "/summary"):
			_, _ = w.Write([]byte(`{"new":1,"saved":0}`))
		case strings.HasPrefix(uri, "/phone-api/voicemail/"):
			_, _ = w.Write([]byte(`{"messages":[
				{"uuid":"vm-1","cid_number":"+441632960961","cid_name":"Alice","seconds":12,"created":1758300000,"read":false,"audio_url":"/phone-api/voicemail/1001/messages/vm-1/audio"},
				{"uuid":"vm-3","cid_number":"","cid_name":"","seconds":5,"created":1758300200,"read":true,"audio_url":""}
			]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(upstream.Close)

	server := newTestServerWithPhoneAPI(t, upstream.URL)
	c := signIn(t, server)

	_, body := c.do(http.MethodGet, "/partials/voicemail", nil, "")
	page := string(body)
	for _, want := range []string{
		`id="vm-play-vm-1"`,
		`data-vm-play="vm-1"`,
		`data-label-play="Play"`,
		`data-label-pause="Pause"`,
		`id="vm-speed-vm-1"`,
		`data-vm-speed="vm-1"`,
		`id="vm-wave-vm-1"`,
		`role="slider"`,
		`aria-label="Position in message"`,
		`id="vm-time-vm-1"`,
		`0:00 / 0:12`,
		`aria-valuemax="12"`,
		`class="wp-vm-player"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("player chrome missing %s: %.600s", want, page)
		}
	}
	if strings.Contains(page, `<audio class="wp-audio" controls`) {
		t.Error("the audio element must ship controls-free; the native UI is only the fallback")
	}
	if strings.Contains(page, "vm-play-vm-3") || strings.Contains(page, "vm-audio-vm-3") {
		t.Error("a row without audio_url must not render player chrome")
	}
}

// TestVoicemailRowsCarryTheReadStateContract pins the read-state surface:
// every row's toggle names the state it will SET and requests exactly
// that, the "New" chip exists only on unread rows, the bulk action exists
// exactly while an unread row does, and every mailbox write swaps with
// morph so a row that is playing survives another row's write.
func TestVoicemailRowsCarryTheReadStateContract(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uri := r.URL.RequestURI()
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasPrefix(uri, "/phone-api/voicemail/") && strings.HasSuffix(uri, "/summary"):
			_, _ = w.Write([]byte(`{"new":1,"saved":2}`))
		case strings.HasPrefix(uri, "/phone-api/voicemail/"):
			_, _ = w.Write([]byte(`{"messages":[
				{"uuid":"vm-1","cid_number":"+441632960961","cid_name":"Alice","seconds":12,"created":1758300000,"read":false,"audio_url":"/phone-api/voicemail/1001/messages/vm-1/audio"},
				{"uuid":"vm-2","cid_number":"+441632960078","cid_name":"Bob","seconds":95,"created":1758300100,"read":true,"audio_url":"/phone-api/voicemail/1001/messages/vm-2/audio"},
				{"uuid":"vm-3","cid_number":"","cid_name":"","seconds":5,"created":1758300200,"read":true,"audio_url":""}
			]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(upstream.Close)

	server := newTestServerWithPhoneAPI(t, upstream.URL)
	c := signIn(t, server)

	_, body := c.do(http.MethodGet, "/partials/voicemail", nil, "")
	page := string(body)
	for _, want := range []string{
		`id="vm-read-vm-1"`,
		`hx-post="/voicemail/read?uuid=vm-1&amp;read=1"`,
		`>Mark read</button>`,
		`id="vm-read-vm-2"`,
		`hx-post="/voicemail/read?uuid=vm-2&amp;read=0"`,
		`>Mark unread</button>`,
		`id="vm-read-vm-3"`,
		`hx-post="/voicemail/read-all"`,
		`class="wp-mini wp-vm-read-all"`,
		`>Mark all read</button>`,
		`1 new · 2 saved`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("read-state surface missing %s: %.600s", want, page)
		}
	}
	if got := strings.Count(page, ">New</span>"); got != 1 {
		t.Errorf("the unread chip belongs on unread rows only: %d chips", got)
	}
	if strings.Contains(page, `hx-swap="innerHTML"`) {
		t.Error("a mailbox write that recreates the tab region tears down a playing row's audio")
	}

	// German: the toggle names the state it will SET in the session's own
	// language, and the chip is a word, not a colour.
	req, err := http.NewRequest(http.MethodGet, c.base+"/partials/voicemail", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept-Language", "de-DE,de;q=0.9")
	resp, err := c.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	german := string(readAll(t, resp))
	for _, want := range []string{">Als gelesen</button>", ">Als ungelesen</button>", "Alle als gelesen markieren", ">Neu</span>"} {
		if !strings.Contains(german, want) {
			t.Errorf("German read-state surface missing %s: %.600s", want, german)
		}
	}
}

// A mailbox with nothing unread offers no bulk action: a button that
// changes nothing is a lie.
func TestVoicemailPanelHidesMarkAllWithoutUnreadRows(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uri := r.URL.RequestURI()
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasPrefix(uri, "/phone-api/voicemail/") && strings.HasSuffix(uri, "/summary"):
			_, _ = w.Write([]byte(`{"new":0,"saved":1}`))
		case strings.HasPrefix(uri, "/phone-api/voicemail/"):
			_, _ = w.Write([]byte(`{"messages":[
				{"uuid":"vm-1","cid_number":"+441632960961","cid_name":"Alice","seconds":12,"created":1758300000,"read":true,"audio_url":"/phone-api/voicemail/1001/messages/vm-1/audio"}
			]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(upstream.Close)

	server := newTestServerWithPhoneAPI(t, upstream.URL)
	c := signIn(t, server)

	_, body := c.do(http.MethodGet, "/partials/voicemail", nil, "")
	page := string(body)
	if strings.Contains(page, "/voicemail/read-all") {
		t.Errorf("no unread row, no bulk action: %.400s", page)
	}
	if strings.Contains(page, ">New</span>") || !strings.Contains(page, `>Mark unread</button>`) {
		t.Errorf("a read row carries no chip and offers mark-unread: %.400s", page)
	}
	if !strings.Contains(page, "0 new · 1 saved") {
		t.Errorf("count line lost the saved count: %.400s", page)
	}
}
