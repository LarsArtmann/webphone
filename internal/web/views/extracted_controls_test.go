package views

import (
	"strings"
	"testing"

	"github.com/larsartmann/webphone/internal/domain"
)

// TestKeypadRendersTheTwelveKeysFromTheTable pins the 2026-12-20 keypad
// extraction: the dial pad's twelve buttons are one data table rendered
// through one loop. The E2E drives data-tone and the call-sheet CSS
// hides the 0 key's "+" hint, so every key's attribute and label shape
// is part of the served contract.
func TestKeypadRendersTheTwelveKeysFromTheTable(t *testing.T) {
	html := renderComponent(t, PhoneIsland())

	start := strings.Index(html, `<div id="keypad">`)
	if start < 0 {
		t.Fatal("the keypad div renders nowhere")
	}
	rest := html[start:]
	before, _, ok := strings.Cut(rest, "</div>")
	if !ok {
		t.Fatal("the keypad div never closes")
	}
	pad := before

	if got := strings.Count(pad, "<button "); got != len(keypadKeys) {
		t.Fatalf("keypad holds %d buttons, the table carries %d keys", got, len(keypadKeys))
	}
	if got := strings.Count(pad, "<button "); got != 12 {
		t.Fatalf("the dial pad carries 12 keys, got %d", got)
	}

	cursor := 0
	for _, key := range keypadKeys {
		want := `data-tone="` + key.tone + `"`
		idx := strings.Index(pad[cursor:], want)
		if idx < 0 {
			t.Errorf("key %q renders nowhere in grid order", key.tone)
			continue
		}
		cursor += idx + len(want)
	}
	if got := strings.Count(pad, "aria-label="); got != 2 {
		t.Errorf("only the star and hash keys carry an aria-label, got %d", got)
	}
	for _, want := range []string{
		`data-tone="*" aria-label="Star"`,
		`data-tone="#" aria-label="Hash"`,
	} {
		if !strings.Contains(pad, want) {
			t.Errorf("keypad missing %q", want)
		}
	}
	for _, key := range keypadKeys {
		if key.letters == "" {
			continue
		}
		if !strings.Contains(pad, "<span>"+key.letters+"</span>") {
			t.Errorf("key %q lost its letter span %q", key.tone, key.letters)
		}
	}
	if got := strings.Count(pad, "<span>"); got != 9 {
		t.Errorf("keys 2-9 plus the 0 hint carry %d spans, got %d", 9, got)
	}
}

// TestAdminHeadsRenderInOrder pins the 2026-12-20 adminHead extraction:
// every Admin section heading keeps its DOM-contract id and translated
// title, in panel order.
func TestAdminHeadsRenderInOrder(t *testing.T) {
	html := renderComponent(t, AdminPanel(AdminPanelProps{Lang: LangEN}))

	sections := []struct{ id, key string }{
		{"wp-admin-users", "admin.users.title"},
		{"wp-admin-numbers", "admin.numbers.title"},
		{"wp-admin-fs-lines", "admin.fs.title"},
		{"wp-admin-threads", "admin.threads.title"},
		{"wp-admin-faxes", "admin.faxes.title"},
		{"wp-admin-calls", "admin.calls.title"},
		{"wp-admin-transcripts", "admin.calls.transcripts"},
	}
	cursor := 0
	for _, section := range sections {
		want := `<h3 class="wp-settings-head" id="` + section.id + `">` + T(LangEN, section.key) + `</h3>`
		idx := strings.Index(html[cursor:], want)
		if idx < 0 {
			t.Errorf("section head %s renders nowhere in order: %q", section.id, want)
			continue
		}
		cursor += idx + len(want)
	}
}

// TestTableHeadRendersClassedColumns pins the shared table-head one home
// (2026-12-20): the History CDR table and the FreeSWITCH mapping table
// render the same component from data tables, with the optional
// alignment/sr-only class emitted only when the cell sets one.
func TestTableHeadRendersClassedColumns(t *testing.T) {
	history := renderComponent(t, tableHead(LangEN, historyHeadCells...))
	const wantHistory = `<thead><tr><th scope="col" class="wp-sr-only">Direction</th><th scope="col">Contact</th><th scope="col" class="wp-table-num">When</th><th scope="col" class="wp-table-num">Duration</th><th scope="col" class="wp-sr-only">Actions</th></tr></thead>`
	if history != wantHistory {
		t.Errorf("history table head drifted:\n got %s\nwant %s", history, wantHistory)
	}

	fs := renderComponent(t, tableHead(LangEN, fsHeadCells...))
	wantFS := "<thead><tr>" +
		"<th scope=\"col\">" + T(LangEN, "admin.fs.number") + "</th>" +
		"<th scope=\"col\">" + T(LangEN, "admin.fs.extension") + "</th>" +
		"<th scope=\"col\">" + T(LangEN, "admin.fs.owner") + "</th>" +
		"<th scope=\"col\">" + T(LangEN, "admin.fs.password") + "</th>" +
		"</tr></thead>"
	if fs != wantFS {
		t.Errorf("FreeSWITCH table head drifted:\n got %s\nwant %s", fs, wantFS)
	}
	if strings.Contains(fs, `class=""`) {
		t.Errorf("class-less cells must omit the class attribute: %s", fs)
	}
}

// TestComposerFooterRendersSegcountAIGateAndSubmit pins the 2026-12-20
// composerFooter extraction: both composers render the segment counter
// (shell.js's contract), the AI-draft button only behind the seam gate,
// and the submit button — with the per-surface thread scope and swap.
func TestComposerFooterRendersSegcountAIGateAndSubmit(t *testing.T) {
	off := renderComponent(t, composerFooter(LangEN, false, "", ""))
	if got := strings.Count(off, `class="wp-segcount"`); got != 1 {
		t.Errorf("footer must render one segment counter, got %d: %s", got, off)
	}
	if strings.Contains(off, "wp-ai-draft") {
		t.Errorf("seam off must render no AI-draft button: %s", off)
	}
	if !strings.Contains(off, T(LangEN, "compose.send")) {
		t.Errorf("footer missing the send submit: %s", off)
	}

	on := renderComponent(t, composerFooter(LangEN, true, "call-1", "innerHTML show:window:bottom"))
	if got := strings.Count(on, `class="wp-ai-draft"`); got != 1 {
		t.Errorf("seam on must render one AI-draft button, got %d: %s", got, on)
	}
	for _, want := range []string{
		`hx-post="/messages/ai-draft?thread=call-1"`,
		`hx-swap="innerHTML show:window:bottom"`,
	} {
		if !strings.Contains(on, want) {
			t.Errorf("AI-draft button missing %q: %s", want, on)
		}
	}

	thread := domain.Thread{
		ID:     domain.GenerateThreadID(),
		Remote: domain.MustParseAddress(domain.NetworkSMS, "+441632960961"),
	}
	replyOff := renderComponent(t, ThreadView(ThreadViewProps{Thread: thread, Lang: LangEN}))
	if got := strings.Count(replyOff, `class="wp-segcount"`); got != 1 {
		t.Errorf("reply composer must render one segment counter, got %d", got)
	}
	if strings.Contains(replyOff, "wp-ai-draft") {
		t.Errorf("reply composer rendered an AI-draft button with the seam off")
	}

	replyOn := renderComponent(t, ThreadView(ThreadViewProps{Thread: thread, TextAgent: true, Lang: LangEN}))
	if !strings.Contains(replyOn, `hx-post="/messages/ai-draft?thread=`+thread.ID.String()+`"`) {
		t.Errorf("reply composer AI-draft button lost its thread scope: %s", replyOn)
	}
	if !strings.Contains(replyOn, `hx-swap="innerHTML show:window:bottom"`) {
		t.Errorf("reply composer AI-draft button lost its swap style: %s", replyOn)
	}

	newOn := renderComponent(t, NewMessageForm("", "", LangEN, true))
	if got := strings.Count(newOn, `class="wp-segcount"`); got != 1 {
		t.Errorf("new-message composer must render one segment counter, got %d", got)
	}
	for _, want := range []string{
		`hx-post="/messages/ai-draft"`,
		`hx-swap="innerHTML"`,
	} {
		if !strings.Contains(newOn, want) {
			t.Errorf("new-message AI-draft button missing %q: %s", want, newOn)
		}
	}
}
