package views

import (
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/webphone/internal/domain"
	"github.com/larsartmann/webphone/internal/readmodels"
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

// TestHistoryFilterBuildersRenderEveryOption pins the 2026-12-21
// extraction: the dir/outcome selects render through filterOptions
// from Go builders, keeping each option's value, label and selected
// state.
func TestHistoryFilterBuildersRenderEveryOption(t *testing.T) {
	dir := renderComponent(t, filterOptions(dirFilterOptions(LangEN, "in")))
	for _, want := range []string{
		`<option value="">` + T(LangEN, "history.dir.any") + `</option>`,
		`<option value="in" selected>` + T(LangEN, "history.dir.in") + `</option>`,
		`<option value="out">` + T(LangEN, "history.dir.out") + `</option>`,
	} {
		if !strings.Contains(dir, want) {
			t.Errorf("dir filter missing %q: %s", want, dir)
		}
	}

	outcome := renderComponent(t, filterOptions(outcomeFilterOptions(LangEN, "")))
	for _, want := range []string{
		`<option value="" selected>` + T(LangEN, "history.outcome.any") + `</option>`,
		`<option value="answered">` + T(LangEN, "history.outcome.answered") + `</option>`,
		`<option value="missed">` + T(LangEN, "history.outcome.missed") + `</option>`,
	} {
		if !strings.Contains(outcome, want) {
			t.Errorf("outcome filter missing %q: %s", want, outcome)
		}
	}

	sel := renderComponent(t, filterSelect(LangEN, "dir", "history.dir.label", dirFilterOptions(LangEN, "in")))
	for _, want := range []string{
		`<select name="dir" aria-label="` + T(LangEN, "history.dir.label") + `">`,
		`<option value="in" selected>` + T(LangEN, "history.dir.in") + `</option>`,
	} {
		if !strings.Contains(sel, want) {
			t.Errorf("filter select missing %q: %s", want, sel)
		}
	}
}

// TestDownloadLinkRendersTheSharedAnchor pins the compact download
// anchor the settings export link and the fax PDF link share.
func TestDownloadLinkRendersTheSharedAnchor(t *testing.T) {
	got := renderComponent(t, downloadLink("/api/export", "Export"))
	want := `<a class="wp-mini" href="/api/export" download>Export</a>`
	if got != want {
		t.Errorf("download link drifted:\n got %s\nwant %s", got, want)
	}
}

// TestFilterSearchRendersTheSharedQueryInput pins the Admin/History
// filter search one home: every attribute the forms post and the
// echoed query survive.
func TestFilterSearchRendersTheSharedQueryInput(t *testing.T) {
	html := renderComponent(t, filterSearch(LangEN, "bob", "history.filter.ph", "history.filter.label"))
	for _, want := range []string{
		`type="search"`,
		`name="q"`,
		`placeholder="` + T(LangEN, "history.filter.ph") + `"`,
		`value="bob"`,
		`aria-label="` + T(LangEN, "history.filter.label") + `"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("filter search missing %q: %s", want, html)
		}
	}
}

// TestArchivedBackLinkRendersHtmxContract pins the shared back-link
// anchor: the class is the shell's CSS hook, the htmx attributes swap
// #tab-content, and the arrow precedes the translated label.
func TestArchivedBackLinkRendersHtmxContract(t *testing.T) {
	html := renderComponent(t, archivedBackLink(LangEN, "/admin", "/partials/admin", "innerHTML show:window:top", "admin.thread.back"))
	for _, want := range []string{
		`class="wp-archived-toggle"`,
		`href="/admin"`,
		`hx-get="/partials/admin"`,
		`hx-target="#tab-content"`,
		`hx-swap="innerHTML show:window:top"`,
		`hx-push-url="/admin"`,
		"← " + T(LangEN, "admin.thread.back"),
	} {
		if !strings.Contains(html, want) {
			t.Errorf("archived back link missing %q: %s", want, html)
		}
	}
}

// TestFaxStatusMetaAndDocumentLinkShareTheRowFacts pins the admin/fax
// row one-homes: the status line carries stamp, badge and page count,
// and the PDF anchor exists only when the job has a document path.
func TestFaxStatusMetaAndDocumentLinkShareTheRowFacts(t *testing.T) {
	at := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	job := domain.FaxJob{
		ID:           domain.MustFaxID("ddddddddddddddddddddd"),
		Owner:        domain.MustParseExtension("1001"),
		Remote:       domain.MustParsePhone("+491512345678"),
		Direction:    domain.FaxOutbound,
		Status:       domain.FaxTransmitted,
		Pages:        2,
		DocumentPath: domain.MustParseRelPath("blob/fax.pdf"),
		CreatedAt:    at,
	}
	meta := renderComponent(t, faxStatusMeta(job, LangEN))
	for _, want := range []string{formatStamp(LangEN, at), T(LangEN, "fax.pages"), "2 "} {
		if !strings.Contains(meta, want) {
			t.Errorf("fax status meta missing %q: %s", want, meta)
		}
	}
	link := renderComponent(t, faxDocumentLink(job, LangEN))
	wantHref := `href="/fax/` + job.ID.String() + `/document"`
	if !strings.Contains(link, wantHref) || !strings.Contains(link, `download`) || !strings.Contains(link, T(LangEN, "fax.pdf")) {
		t.Errorf("fax document link drifted: %s", link)
	}
	if got := renderComponent(t, faxDocumentLink(domain.FaxJob{}, LangEN)); got != "" {
		t.Errorf("a job without a document path must render no anchor, got: %s", got)
	}
}

// TestTranscribeButtonPinsTheDataAttributeContract pins the shared
// transcribe affordance: shell.js pairs data-transcribe-target with the
// transcript div id, so the attributes, class and label are contract.
func TestTranscribeButtonPinsTheDataAttributeContract(t *testing.T) {
	html := renderComponent(t, transcribeButton(LangEN, "wp-mini wp-vm-transcribe", "/audio/vm-1", "vm-transcript-u1", "vm.transcribe"))
	for _, want := range []string{
		`class="wp-mini wp-vm-transcribe"`,
		`type="button"`,
		`data-transcribe-src="/audio/vm-1"`,
		`data-transcribe-target="vm-transcript-u1"`,
		`aria-label="` + T(LangEN, "vm.transcribe") + `"`,
		`>` + T(LangEN, "vm.transcribe") + `</button>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("transcribe button missing %q: %s", want, html)
		}
	}
}

// TestContactIdentityRendersSharedAndPersonal pins the contact identity
// one home: the shared class appears only on shared contacts while the
// name, number and avatar label stay identical in both rows.
func TestContactIdentityRendersSharedAndPersonal(t *testing.T) {
	shared := renderComponent(t, contactIdentity("Alice", "+4915112345678", "Alice+4915112345678", true))
	personal := renderComponent(t, contactIdentity("Alice", "+4915112345678", "Alice+4915112345678", false))
	if !strings.Contains(shared, `wp-avatar-shared`) {
		t.Errorf("shared contact identity lost its shared avatar class: %s", shared)
	}
	if strings.Contains(personal, `wp-avatar-shared`) {
		t.Errorf("personal contact identity must not carry the shared avatar class: %s", personal)
	}
	for _, html := range []string{shared, personal} {
		for _, want := range []string{
			`<strong class="wp-thread-remote">Alice</strong>`,
			`<span class="wp-muted">+4915112345678</span>`,
			avatarFor("Alice"),
		} {
			if !strings.Contains(html, want) {
				t.Errorf("contact identity missing %q: %s", want, html)
			}
		}
	}
}

// TestThreadIdentityPiecesRenderForRowAndRail pins the shared thread
// avatar, timestamp and remote-name helpers used by both list surfaces.
func TestThreadIdentityPiecesRenderForRowAndRail(t *testing.T) {
	at := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	summary := readmodels.ThreadSummary{
		Thread: domain.Thread{
			ID:             domain.MustThreadID("aaaaaaaaaaaaaaaaaaaaa"),
			Owner:          domain.MustParseExtension("1001"),
			Remote:         domain.MustParseAddress(domain.NetworkMatrix, "@alice:example.org"),
			LastActivityAt: at,
			Unread:         1,
		},
		LastBody:      "hi",
		LastDirection: domain.DirectionInbound,
		LastChannel:   domain.ChannelSMS,
	}
	avatar := renderComponent(t, threadAvatar(summary, CRMContacts{}))
	if !strings.Contains(avatar, avatarFor(summary.Thread.Remote.String())) || !strings.Contains(avatar, avatarHueClass(summary.Thread.Remote.String())) {
		t.Errorf("thread avatar drifted: %s", avatar)
	}
	when := renderComponent(t, threadWhen(summary, LangEN))
	for _, want := range []string{
		`class="wp-thread-when"`,
		`title="` + fullStamp(LangEN, at) + `"`,
		`data-when="` + fmtInt(int(at.Unix())) + `"`,
	} {
		if !strings.Contains(when, want) {
			t.Errorf("thread when missing %q: %s", want, when)
		}
	}
	if got, want := threadRemoteName(summary.Thread, CRMContacts{}), "Matrix · "+summary.Thread.Remote.String(); got != want {
		t.Errorf("threadRemoteName = %q, want %q", got, want)
	}
}
