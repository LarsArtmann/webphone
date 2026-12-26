package views

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/larsartmann/webphone/internal/domain"
	"github.com/larsartmann/webphone/internal/readmodels"
)

// hostile doubles as content and escaping probe: every panel must render
// it inert, never raw — the error banner carries operator-facing failure
// text that may echo untrusted upstream input.
const hostile = `boom <script>`

// wantErrorNode is the byte-exact error banner every panel shares; the
// htmx responseHandling config selects `.wp-error` on 4xx/5xx swaps, so
// these bytes are a wire contract, not a style choice.
const wantErrorNode = `<p class="wp-error" role="alert">boom &lt;script&gt;</p>`

// wantIdentityNode is the byte-exact from-identity line the composer
// panels render when the deployment knows the extension's DID.
const wantIdentityNode = `<p class="wp-identity">sending as <strong>+491512345678</strong></p>`

func renderComponent(t *testing.T, component templ.Component) string {
	t.Helper()
	var buf strings.Builder
	if err := component.Render(t.Context(), &buf); err != nil {
		t.Fatalf("render: %v", err)
	}
	return buf.String()
}

func requireNode(t *testing.T, panel, rendered, want string, wantPresent bool) {
	t.Helper()
	if got := strings.Contains(rendered, want); got != wantPresent {
		t.Errorf("%s: error banner presence = %v, want %v; rendered:\n%s", panel, got, wantPresent, rendered)
	}
}

// TestPanelsRenderTheSharedErrorAndIdentityNodes pins the panel prologue
// contract across every panel that can carry it: the conditional
// wp-error banner and the conditional wp-identity line render the exact
// same node bytes everywhere, and a clean render emits neither. Any
// change to these nodes must land in every panel at once — which is why
// they route through shared components.
func TestPanelsRenderTheSharedErrorAndIdentityNodes(t *testing.T) {
	thread := domain.Thread{ID: domain.GenerateThreadID(), Remote: domain.MustParseAddress(domain.NetworkSMS, "+17287289311")}
	panels := map[string]struct {
		withFailure templ.Component
		clean       templ.Component
		hasIdentity bool
	}{
		"FaxPanel": {
			withFailure: FaxPanel(FaxPanelProps{Error: hostile, Identity: "+491512345678", Lang: LangEN}),
			clean:       FaxPanel(FaxPanelProps{Lang: LangEN}),
			hasIdentity: true,
		},
		"ThreadsPanel": {
			withFailure: ThreadsPanel(ThreadsPanelProps{Error: hostile, Identity: "+491512345678", Lang: LangEN}),
			clean:       ThreadsPanel(ThreadsPanelProps{Lang: LangEN}),
			hasIdentity: true,
		},
		"ThreadView": {
			withFailure: ThreadView(ThreadViewProps{Thread: thread, Error: hostile, Identity: "+491512345678", Lang: LangEN}),
			clean:       ThreadView(ThreadViewProps{Thread: thread, Lang: LangEN}),
			hasIdentity: true,
		},
		"HistoryPanel": {
			withFailure: HistoryPanel(HistoryPanelProps{Enabled: true, Error: hostile, Lang: LangEN}),
			clean:       HistoryPanel(HistoryPanelProps{Enabled: true, Lang: LangEN}),
		},
		"VoicemailPanel": {
			withFailure: VoicemailPanel(VoicemailPanelProps{Enabled: true, Error: hostile, Lang: LangEN}),
			clean:       VoicemailPanel(VoicemailPanelProps{Enabled: true, Lang: LangEN}),
		},
	}
	for name, panel := range panels {
		failed := renderComponent(t, panel.withFailure)
		requireNode(t, name, failed, wantErrorNode, true)
		if panel.hasIdentity {
			requireNode(t, name, failed, wantIdentityNode, true)
		}
		clean := renderComponent(t, panel.clean)
		requireNode(t, name, clean, `<p class="wp-error"`, false)
		requireNode(t, name, clean, `<p class="wp-identity"`, false)
	}
}

// TestPanelHeadPinsBothLanguages is the micro-test panelHead was born
// without (2026-09-23 sweep confession): the exact header bytes, both
// languages, so a future edit that reshapes the shared head fails here
// instead of silently drifting six panels.
func TestPanelHeadPinsBothLanguages(t *testing.T) {
	cases := map[Lang]string{
		LangEN: `<header class="wp-panel-head"><h2 tabindex="-1">Fax</h2><p class="wp-panel-sub">Send PDFs as faxes; received faxes land here.</p></header>`,
		LangDE: `<header class="wp-panel-head"><h2 tabindex="-1">Fax</h2><p class="wp-panel-sub">PDFs als Faxe senden; empfangene Faxe erscheinen hier.</p></header>`,
	}
	for lang, want := range cases {
		if got := renderComponent(t, panelHead(lang, "tab.fax", "fax.subtitle")); got != want {
			t.Errorf("panelHead(%s) =\n%s\nwant\n%s", lang, got, want)
		}
	}
}

// TestErrorBannerEscapesAndPanelErrorHidesEmpty pins the two usage
// shapes of the shared error node: the banner always renders (and
// escapes), the panel wrapper renders nothing when there is nothing to
// say — a panel without a failure must not emit an empty alert.
func TestErrorBannerEscapesAndPanelErrorHidesEmpty(t *testing.T) {
	if got := renderComponent(t, errorBanner(hostile)); got != wantErrorNode {
		t.Errorf("errorBanner(hostile) = %q, want %q", got, wantErrorNode)
	}
	if got := renderComponent(t, panelError(hostile)); got != wantErrorNode {
		t.Errorf("panelError(hostile) = %q, want %q", got, wantErrorNode)
	}
	if got := renderComponent(t, panelError("")); got != "" {
		t.Errorf("panelError(\"\") = %q, want no output", got)
	}
}

// TestIdentityLineHidesEmptyAndFollowsLanguage pins the from-identity
// line: present with the deployment's DID in both languages, absent
// when the DID is unknown.
func TestIdentityLineHidesEmptyAndFollowsLanguage(t *testing.T) {
	cases := map[Lang]string{
		LangEN: wantIdentityNode,
		LangDE: `<p class="wp-identity">Senden als <strong>+491512345678</strong></p>`,
	}
	for lang, want := range cases {
		if got := renderComponent(t, identityLine(lang, "+491512345678")); got != want {
			t.Errorf("identityLine(%s) = %q, want %q", lang, got, want)
		}
	}
	if got := renderComponent(t, identityLine(LangEN, "")); got != "" {
		t.Errorf("identityLine(en, \"\") = %q, want no output", got)
	}
}

// TestTranscriptRendersDaySeparatorsAndTheUnreadDivider pins the
// transcript's group structure: one day head per calendar day with the
// visible-group count, the unread divider ahead of the thread's trailing
// unread inbound bubbles on the page-0 open, the top-of-window fallback
// when more unread exist than the page holds, and the notifier-safe
// plain shape (no divider) from Transcript itself.
func TestTranscriptRendersDaySeparatorsAndTheUnreadDivider(t *testing.T) {
	now := time.Now()
	yesterday := now.Add(-24 * time.Hour)
	msgs := []domain.Message{
		{ID: domain.GenerateMessageID(), Direction: domain.DirectionOutbound, Body: "old out", CreatedAt: yesterday},
		{ID: domain.GenerateMessageID(), Direction: domain.DirectionInbound, Body: "old in", CreatedAt: yesterday},
		{ID: domain.GenerateMessageID(), Direction: domain.DirectionInbound, Body: "new in 1", CreatedAt: now},
		{ID: domain.GenerateMessageID(), Direction: domain.DirectionInbound, Body: "new in 2", CreatedAt: now},
		{ID: domain.GenerateMessageID(), Direction: domain.DirectionOutbound, Body: "new out", CreatedAt: now},
	}

	open := renderComponent(t, TranscriptAt(msgs, LangEN, 2, false))
	if got := strings.Count(open, `class="wp-day-head"`); got != 2 {
		t.Errorf("open transcript: day heads = %d, want 2; rendered:\n%s", got, open)
	}
	if !strings.Contains(open, "Today") || !strings.Contains(open, "Yesterday") {
		t.Errorf("open transcript: missing en day labels; rendered:\n%s", open)
	}
	for _, count := range []string{"\u00b7 2", "\u00b7 3"} {
		if !strings.Contains(open, count) {
			t.Errorf("open transcript: missing day count %q; rendered:\n%s", count, open)
		}
	}
	dividerAt := strings.Index(open, "wp-unread-divider")
	if dividerAt < 0 {
		t.Fatalf("open transcript: unread divider missing; rendered:\n%s", open)
	}
	if !strings.Contains(open, "\u2014 2 unread \u2014") {
		t.Errorf("open transcript: divider text wrong; rendered:\n%s", open)
	}
	if at := strings.Index(open, "new in 1"); at < dividerAt {
		t.Errorf("open transcript: divider must sit ahead of the first unread bubble (divider %d, bubble %d)", dividerAt, at)
	}
	if at := strings.Index(open, "old in"); at > dividerAt {
		t.Errorf("open transcript: divider must sit after the already-read bubbles (divider %d, bubble %d)", dividerAt, at)
	}

	// German keeps its labels and its ungelesen count.
	de := renderComponent(t, TranscriptAt(msgs, LangDE, 2, false))
	if !strings.Contains(de, "Heute") || !strings.Contains(de, "Gestern") || !strings.Contains(de, "\u2014 2 ungelesen \u2014") {
		t.Errorf("de transcript: labels or divider wrong; rendered:\n%s", de)
	}

	// More unread than the window holds: the divider lands at the very
	// top, ahead of the oldest bubble in the page.
	flood := renderComponent(t, TranscriptAt(msgs, LangEN, 5, false))
	floodAt := strings.Index(flood, "wp-unread-divider")
	if oldest := strings.Index(flood, "old out"); oldest < floodAt {
		t.Errorf("flooded transcript: divider must lead the window (divider %d, oldest %d)", floodAt, oldest)
	}

	// No unread (or the older-page render, which routes through
	// Transcript) never renders the divider.
	plain := renderComponent(t, Transcript(msgs, LangEN, false))
	if strings.Contains(plain, "wp-unread-divider") {
		t.Errorf("plain transcript: divider must be TranscriptAt-only; rendered:\n%s", plain)
	}
	if clean := renderComponent(t, TranscriptAt(msgs, LangEN, 0, false)); strings.Contains(clean, "wp-unread-divider") {
		t.Errorf("zero-unread transcript: divider rendered; rendered:\n%s", clean)
	}
}

// SignInHint (the pre-login welcome tab) is dismissible per browser:
// the compact line and the dismiss button must render in BOTH session
// languages — the copy stays server-owned while shell.js only toggles
// the collapse class (M18).
func TestSignInHintRendersDismissAndCompactLineBothLanguages(t *testing.T) {
	for _, lang := range []Lang{LangEN, LangDE} {
		rendered := renderComponent(t, SignInHint(lang))
		for _, want := range []string{
			`type="button"`,
			`class="wp-mini wp-welcome-dismiss"`,
			`class="wp-welcome-compact-line"`,
			T(lang, "welcome.compact"),
			T(lang, "welcome.dismiss"),
		} {
			if !strings.Contains(rendered, want) {
				t.Errorf("%s welcome: missing %q; rendered:\n%s", lang, want, rendered)
			}
		}
	}
}

// TestThreadRowFlagControlsBothLanguages pins the M22 row controls: the
// stable wrapper id (D14), action labels that track the row's state
// (the same expression feeds label and posted value), the muted row's
// suppressed badge with its state glyph, and the archived row's
// unarchive-only shape — in both UI languages.
func TestThreadRowFlagControlsBothLanguages(t *testing.T) {
	newSummary := func(flags domain.Thread) readmodels.ThreadSummary {
		return readmodels.ThreadSummary{Thread: flags}
	}
	plain := newSummary(domain.Thread{
		ID: domain.GenerateThreadID(), Remote: domain.MustParseAddress(domain.NetworkSMS, "+441632960961"), Unread: 2,
	})
	pinned := plain
	pinned.Thread.Pinned = true
	muted := plain
	muted.Thread.Muted = true
	archived := plain
	archived.Thread.Archived = true

	en := renderComponent(t, ThreadRow(plain, nil, LangEN))
	if !strings.Contains(en, `id="thread-`+plain.Thread.ID.String()+`"`) {
		t.Errorf("row wrapper id must be the stable thread-<id>: %s", en)
	}
	if !strings.Contains(en, `aria-label="Pin"`) || !strings.Contains(en, plain.Thread.ID.String()+`/pin?on=1`) {
		t.Errorf("plain row must offer Pin posting on=1: %s", en)
	}
	if !strings.Contains(en, `aria-label="Mute"`) || !strings.Contains(en, plain.Thread.ID.String()+`/mute?on=1`) {
		t.Errorf("plain row must offer Mute posting on=1: %s", en)
	}
	if !strings.Contains(en, `aria-label="Archive"`) || !strings.Contains(en, plain.Thread.ID.String()+`/archive?on=1`) {
		t.Errorf("plain row must offer Archive posting on=1: %s", en)
	}
	if !strings.Contains(en, `class="wp-nav-badge"`) {
		t.Errorf("unmuted unread row must show the badge: %s", en)
	}

	pinnedEN := renderComponent(t, ThreadRow(pinned, nil, LangEN))
	if !strings.Contains(pinnedEN, `aria-label="Unpin"`) || !strings.Contains(pinnedEN, pinned.Thread.ID.String()+`/pin?on=0`) {
		t.Errorf("pinned row must offer Unpin posting on=0: %s", pinnedEN)
	}

	mutedEN := renderComponent(t, ThreadRow(muted, nil, LangEN))
	if strings.Contains(mutedEN, `class="wp-nav-badge"`) {
		t.Errorf("muted row must suppress the badge (D8): %s", mutedEN)
	}
	if !strings.Contains(mutedEN, `aria-label="Unmute"`) || !strings.Contains(mutedEN, `class="wp-icon"`) {
		t.Errorf("muted row must offer Unmute with the bell-slash SVG icon: %s", mutedEN)
	}

	archivedEN := renderComponent(t, ThreadRow(archived, nil, LangEN))
	if !strings.Contains(archivedEN, `aria-label="Unarchive"`) || !strings.Contains(archivedEN, archived.Thread.ID.String()+`/archive?on=0`) {
		t.Errorf("archived row must offer Unarchive posting on=0: %s", archivedEN)
	}
	if strings.Contains(archivedEN, `/pin?`) || strings.Contains(archivedEN, `/mute?`) {
		t.Errorf("archived row keeps no pins or mutes: %s", archivedEN)
	}

	de := renderComponent(t, ThreadRow(plain, nil, LangDE))
	for _, want := range []string{`aria-label="Anheften"`, `aria-label="Stummschalten"`, `aria-label="Archivieren"`} {
		if !strings.Contains(de, want) {
			t.Errorf("German row labels missing %s: %s", want, de)
		}
	}
}

// TestArchivedToggleAndSearchHiding pins the D6 panel shapes: the
// active view links to the archived list only when something is filed,
// and the archived view swaps the link for the way back and drops the
// search box (search walks the active list only).
func TestArchivedToggleAndSearchHiding(t *testing.T) {
	active := renderComponent(t, ThreadsPanel(ThreadsPanelProps{ArchivedCount: 2, Lang: LangEN}))
	if !strings.Contains(active, ">Archived (2)</a>") || !strings.Contains(active, `hx-get="/partials/messages?archived=1"`) {
		t.Errorf("active view must link the archived list: %s", active)
	}
	if !strings.Contains(active, `class="wp-thread-search"`) {
		t.Errorf("active view keeps the search box: %s", active)
	}

	empty := renderComponent(t, ThreadsPanel(ThreadsPanelProps{Lang: LangEN}))
	if strings.Contains(empty, "wp-archived-toggle") {
		t.Errorf("no archived link when nothing is filed: %s", empty)
	}

	archived := renderComponent(t, ThreadsPanel(ThreadsPanelProps{Archived: true, Lang: LangEN}))
	if !strings.Contains(archived, ">← Back to messages</a>") || !strings.Contains(archived, `hx-push-url="/messages"`) {
		t.Errorf("archived view must offer the way back: %s", archived)
	}
	if strings.Contains(archived, `class="wp-thread-search"`) {
		t.Errorf("archived view must hide the search box: %s", archived)
	}
	archivedDE := renderComponent(t, ThreadsPanel(ThreadsPanelProps{Archived: true, Lang: LangDE}))
	if !strings.Contains(archivedDE, "Zurück zu den Nachrichten") {
		t.Errorf("German back link missing: %s", archivedDE)
	}
}

func testSnippets(count, quick int) []domain.Snippet {
	snippets := make([]domain.Snippet, 0, count)
	for i := range count {
		snippets = append(snippets, domain.Snippet{
			ID: domain.GenerateSnippetID(), Owner: domain.MustParseExtension("1001"),
			Body: fmt.Sprintf("snippet %02d", i), Quick: i < quick, CreatedAt: time.Now(),
		})
	}
	return snippets
}

// TestSnippetChipsAndPicker pin the M21 composer lane: quick snippets
// (capped at five) render as chips, every snippet sits behind the
// picker disclosure, and an empty snippet list renders no lane at all.
func TestSnippetChipsAndPicker(t *testing.T) {
	view := renderComponent(t, ThreadView(ThreadViewProps{
		Thread: domain.Thread{ID: domain.GenerateThreadID(), Remote: domain.MustParseAddress(domain.NetworkSMS, "+441632960961")},
		Snippets: func() []domain.Snippet {
			snippets := testSnippets(7, 6)
			snippets[6] = domain.Snippet{
				ID: domain.GenerateSnippetID(), Owner: domain.MustParseExtension("1001"),
				Body:      "a deliberately long snippet body that must be shortened for the chip lane",
				CreatedAt: time.Now(),
			}
			return snippets
		}(),
		Lang: LangEN,
	}))
	if got := strings.Count(view, `class="wp-chip"`); got != 5 {
		t.Errorf("chip lane must cap at five quick snippets, got %d", got)
	}
	if !strings.Contains(view, `data-snippet="snippet 00"`) || strings.Count(view, `data-snippet="snippet 05"`) != 1 {
		t.Errorf("chips carry the first five QUICK bodies; snippet 05 lives only in the picker: %s", view)
	}
	if !strings.Contains(view, "Insert snippet") || !strings.Contains(view, `class="wp-snippet-picker"`) {
		t.Errorf("picker disclosure missing: %s", view)
	}
	if !strings.Contains(view, `data-snippet="a deliberately long snippet body that must be shortened for the chip lane"`) {
		t.Errorf("picker holds every snippet, long ones included: %s", view)
	}
	if !strings.Contains(view, "…") {
		t.Errorf("chip labels truncate with an ellipsis: %s", view)
	}

	bare := renderComponent(t, ThreadView(ThreadViewProps{
		Thread: domain.Thread{ID: domain.GenerateThreadID(), Remote: domain.MustParseAddress(domain.NetworkSMS, "+441632960961")},
		Lang:   LangEN,
	}))
	if strings.Contains(bare, "wp-snippet-bar") {
		t.Errorf("no snippet lane without snippets: %s", bare)
	}
}

// TestSettingsSnippetsSection pins the Settings management surface: the
// list rows with quick markers and delete buttons, the add form with
// the quick checkbox — and the empty state when nothing exists.
func TestSettingsSnippetsSection(t *testing.T) {
	with := renderComponent(t, SettingsPanel(SettingsPanelProps{
		SharedContacts: 1, Snippets: testSnippets(2, 1), Lang: LangEN,
	}))
	if !strings.Contains(with, "Reply snippets") || !strings.Contains(with, "Add snippet") {
		t.Errorf("section head/add form missing: %s", with)
	}
	if !strings.Contains(with, `class="wp-snippet-quick"`) || !strings.Contains(with, `<svg class="wp-icon"`) {
		t.Errorf("quick marker missing on the first snippet: %s", with)
	}
	if got := strings.Count(with, "<dl"); got != 3 {
		t.Errorf("settings must render exactly three dls (my data + server + shortcuts), got %d: %s", got, with)
	}
	if got := strings.Count(with, ">Keyboard shortcuts</h3>"); got != 1 {
		t.Errorf("shortcuts head must render exactly once, got %d", got)
	}
	if !strings.Contains(with, `hx-post="/snippets/delete?id=`) {
		t.Errorf("delete buttons missing: %s", with)
	}
	if !strings.Contains(with, `name="quick"`) || !strings.Contains(with, `hx-post="/snippets/save"`) {
		t.Errorf("add form missing its fields: %s", with)
	}

	empty := renderComponent(t, SettingsPanel(SettingsPanelProps{Lang: LangEN}))
	if !strings.Contains(empty, "No snippets yet — add the first one below.") {
		t.Errorf("empty state missing: %s", empty)
	}
}

// TestSettingsPushSection pins the ring-while-closed surface: the seam
// row + device list render ONLY when the seam is on (zero config keeps
// the panel byte-identical), rows show identity + recency — never a
// wake address — and the empty state exists.
func TestSettingsPushSection(t *testing.T) {
	off := renderComponent(t, SettingsPanel(SettingsPanelProps{Lang: LangEN}))
	if strings.Contains(off, "Ring while closed") || strings.Contains(off, "Registered devices") {
		t.Errorf("push surface rendered with the seam off: %s", off)
	}
	on := renderComponent(t, SettingsPanel(SettingsPanelProps{
		Push: true, PushTransports: "fcm+ntfy",
		PushDevices: []PushDeviceRow{{ID: "pixel-9a01abc", Transport: "ntfy", UpdatedAt: time.Date(2026, 10, 25, 9, 30, 0, 0, time.UTC)}},
		Lang:        LangEN,
	}))
	if !strings.Contains(on, "Ring while closed") || !strings.Contains(on, "fcm+ntfy") {
		t.Errorf("seam row missing when the seam is on: %s", on)
	}
	if !strings.Contains(on, "Registered devices") || !strings.Contains(on, "pixel-9a01abc") || !strings.Contains(on, "ntfy · 2026-10-25") {
		t.Errorf("device list missing its rows: %s", on)
	}
	if got := strings.Count(on, "<dl"); got != 3 {
		t.Errorf("settings must render exactly three dls (my data + server + shortcuts), got %d", got)
	}
	empty := renderComponent(t, SettingsPanel(SettingsPanelProps{Push: true, Lang: LangEN}))
	if !strings.Contains(empty, "No devices registered yet — the mobile app registers itself at sign-in.") {
		t.Errorf("push empty state missing: %s", empty)
	}
}

// TestSettingsAgentAuditSection pins the D5 surface: the section
// renders when rows exist OR the agent seam is on (history outlives a
// seam toggle), rows name actor · event · outcome · subject with a
// stamp, and the empty state exists. Zero rows with the seam off keeps
// the panel byte-identical.
func TestSettingsAgentAuditSection(t *testing.T) {
	off := renderComponent(t, SettingsPanel(SettingsPanelProps{Lang: LangEN}))
	if strings.Contains(off, "Recent agent actions") {
		t.Errorf("audit section rendered with no rows and the seam off: %s", off)
	}
	withRows := renderComponent(t, SettingsPanel(SettingsPanelProps{
		AgentAuditRows: []AgentAuditRow{{
			Actor: "lars@example.com", Event: "approve", Subject: "d-9", Outcome: "ok",
			At: time.Date(2026, 10, 28, 22, 15, 0, 0, time.UTC),
		}},
		Lang: LangEN,
	}))
	if !strings.Contains(withRows, `id="wp-agent-audit-list"`) ||
		!strings.Contains(withRows, "lars@example.com · approve · ok · d-9") {
		t.Errorf("audit row missing its line: %s", withRows)
	}
	seamOn := renderComponent(t, SettingsPanel(SettingsPanelProps{Agent: true, Lang: LangEN}))
	if !strings.Contains(seamOn, `id="wp-agent-audit-empty"`) || !strings.Contains(seamOn, "No agent actions recorded yet.") {
		t.Errorf("seam on with no rows must show the empty state: %s", seamOn)
	}
}

// TestImageAttachmentCarriesLightboxAttr: the inline image attachment
// anchor carries data-lightbox (shell.js opens the dialog on it); a
// non-image attachment never does.
func TestImageAttachmentCarriesLightboxAttr(t *testing.T) {
	image := domain.Message{
		ID: domain.GenerateMessageID(), Direction: domain.DirectionInbound,
		Attachments: []domain.Attachment{{
			ID: domain.GenerateAttachmentID(), Name: "pic.png", MimeType: "image/png", SizeBytes: 4096,
		}},
	}
	file := domain.Message{
		ID: domain.GenerateMessageID(), Direction: domain.DirectionInbound,
		Attachments: []domain.Attachment{{
			ID: domain.GenerateAttachmentID(), Name: "doc.pdf", MimeType: "application/pdf", SizeBytes: 4096,
		}},
	}
	imageHTML := renderComponent(t, Bubble(image, LangEN, false))
	if !strings.Contains(imageHTML, "wp-attachment-image") || !strings.Contains(imageHTML, `data-lightbox="pic.png"`) {
		t.Errorf("image attachment must carry data-lightbox: %s", imageHTML)
	}
	fileHTML := renderComponent(t, Bubble(file, LangEN, false))
	if strings.Contains(fileHTML, "data-lightbox") {
		t.Errorf("non-image attachment must not carry data-lightbox: %s", fileHTML)
	}
}

// TestAudioAttachmentTranscribeButtonGatedOnASR: the attachment button
// exists exactly when the seam is configured — a disabled seam must not
// render dead affordances.
func TestAudioAttachmentTranscribeButtonGatedOnASR(t *testing.T) {
	msg := domain.Message{
		ID: domain.GenerateMessageID(), Direction: domain.DirectionInbound,
		Attachments: []domain.Attachment{{
			ID: domain.GenerateAttachmentID(), Name: "voice.amr", MimeType: "audio/amr", SizeBytes: 4096,
		}},
	}
	on := renderComponent(t, Bubble(msg, LangEN, true))
	if !strings.Contains(on, "data-transcribe-src") || !strings.Contains(on, "att-transcript-") {
		t.Errorf("asr on: transcribe affordance missing: %s", on)
	}
	off := renderComponent(t, Bubble(msg, LangEN, false))
	if strings.Contains(off, "data-transcribe-src") || strings.Contains(off, "att-transcript-") {
		t.Errorf("asr off: dead transcribe affordance rendered: %s", off)
	}
}

// TestAudioAttachmentTranscribeIdsPairUp pins the #34 shape: the button's
// data-transcribe-target and the transcript div's id are the EXACT same
// string, "att-transcript-" + the raw attachment id, with no extra
// prefix — shell.js pairs them via getElementById, so any drift between
// the two attributes silently kills the render.
func TestAudioAttachmentTranscribeIdsPairUp(t *testing.T) {
	att := domain.Attachment{ID: domain.GenerateAttachmentID(), Name: "voice.amr", MimeType: "audio/amr", SizeBytes: 4096}
	msg := domain.Message{ID: domain.GenerateMessageID(), Direction: domain.DirectionInbound, Attachments: []domain.Attachment{att}}
	html := renderComponent(t, Bubble(msg, LangEN, true))

	want := "att-transcript-" + att.ID.String()
	matches := idAttrRe.FindAllStringSubmatch(html, -1)
	if len(matches) != 1 || matches[0][1] != want {
		t.Errorf("transcript div id must be exactly %q, got %v", want, matches)
	}
	if !strings.Contains(html, `data-transcribe-target="`+want+`"`) {
		t.Errorf("button target must reference %q: %s", want, html)
	}
}

var idAttrRe = regexp.MustCompile(`id="(att-transcript-[^"]+)"`)

// TestVoicemailRowTranscribeButtonGatedOnASR mirrors the attachment gate
// for the voicemail player row.
func TestVoicemailRowTranscribeButtonGatedOnASR(t *testing.T) {
	msg := VoicemailMessage{UUID: "u1", Seconds: 12, AudioURL: "/phone-api/voicemail/1001/messages/u1/audio"}
	on := renderComponent(t, VoicemailRow(msg, nil, LangEN, true))
	if !strings.Contains(on, "data-transcribe-src") || !strings.Contains(on, "vm-transcript-u1") {
		t.Errorf("asr on: voicemail transcribe affordance missing: %s", on)
	}
	off := renderComponent(t, VoicemailRow(msg, nil, LangEN, false))
	if strings.Contains(off, "data-transcribe-src") || strings.Contains(off, "vm-transcript-u1") {
		t.Errorf("asr off: dead voicemail transcribe affordance rendered: %s", off)
	}
}

// TestVoicemailRowWithoutRecordingRendersNoPlayerChrome pins the row's
// guard: a message without a recording URL (hand-composed view data; the
// native phone API lists one with every message) renders its row and its
// actions, but no audio element and no player chrome.
func TestVoicemailRowWithoutRecordingRendersNoPlayerChrome(t *testing.T) {
	for _, asr := range []bool{false, true} {
		html := renderComponent(t, VoicemailRow(VoicemailMessage{UUID: "u3"}, nil, LangEN, asr))
		for _, absent := range []string{"vm-audio-u3", "vm-play-u3", "vm-transcript-u3", "wp-vm-player", "data-vm-src"} {
			if strings.Contains(html, absent) {
				t.Errorf("asr %t: a row without a recording URL must not render %s: %s", asr, absent, html)
			}
		}
		if !strings.Contains(html, `id="vm-u3"`) || !strings.Contains(html, "vm-read-u3") {
			t.Errorf("asr %t: the row itself and its actions must still render: %s", asr, html)
		}
	}
}

// TestHistoryPanelRendersTranscriptGroups: the extension's own transcript
// records render as their own section (newest call first, lines joined in
// spoken order) — they are NOT joined onto CDR rows (no shared key). The
// CRM name arrives through the panel's ONE directory map (props.CRM), never
// through the group payload: two homes for one fact would let a caller read
// differently in the two halves of the same tab.
func TestHistoryPanelRendersTranscriptGroups(t *testing.T) {
	props := HistoryPanelProps{
		Enabled: true,
		Transcripts: []TranscriptGroup{
			{Remote: "+4930111", Direction: "out", StartedAt: time.Unix(1760000100, 0), Lines: []string{"second", "call"}},
			{Remote: "+4989", Direction: "in", StartedAt: time.Unix(1760000000, 0), Lines: []string{"guten", "tag"}},
		},
		CRM:  CRMContacts{"+4989": {Name: "Erika"}},
		Lang: LangEN,
	}
	page := renderComponent(t, HistoryPanel(props))
	for _, want := range []string{"Call transcripts", "+4930111", "second call", "Erika", "guten tag"} {
		if !strings.Contains(page, want) {
			t.Errorf("history transcript section missing %q; page:\n%s", want, page)
		}
	}
	if strings.Index(page, "+4930111") > strings.Index(page, "Erika") {
		t.Errorf("newest call must lead the transcript section")
	}
	empty := renderComponent(t, HistoryPanel(HistoryPanelProps{Enabled: true, Lang: LangEN}))
	if strings.Contains(empty, "Call transcripts") {
		t.Errorf("empty store must not render the section heading")
	}
}

// TestHistoryTranscriptDispositionBadgeGuard pins the T3 badge guard:
// the confirmed-verdict chip renders ONLY for the five operator-
// confirmable verdicts — a call whose slot is unknown or absent renders
// NO badge at all (never a success glyph for an unconfirmed call, the
// stop-the-lying ruling).
func TestHistoryTranscriptDispositionBadgeGuard(t *testing.T) {
	group := func(disposition string) TranscriptGroup {
		return TranscriptGroup{
			CallID: "call-1", Remote: "+4989123456", Direction: "in",
			Disposition: disposition, Lines: []string{"hello"},
		}
	}
	confirmed := renderComponent(t, HistoryPanel(HistoryPanelProps{
		Enabled: true, Lang: LangEN, Transcripts: []TranscriptGroup{group("answered")},
	}))
	if !strings.Contains(confirmed, "wp-disposition-chip") || !strings.Contains(confirmed, "Answered") {
		t.Errorf("a confirmed verdict must render the badge: %s", confirmed)
	}
	for _, absent := range []string{"unknown", ""} {
		page := renderComponent(t, HistoryPanel(HistoryPanelProps{
			Enabled: true, Lang: LangEN, Transcripts: []TranscriptGroup{group(absent)},
		}))
		if strings.Contains(page, "wp-disposition-chip") {
			t.Errorf("disposition %q must render no badge (never a success glyph): %s", absent, page)
		}
	}
}

// TestDraftsPanelShowsPendingAge pins the review-urgency signal
// (2026-10-28 multi-actor train): a pending draft renders its age in the
// meta line with the raw agent stamp on hover, and a missing/malformed
// CreatedAt omits the age without breaking the panel (foreign-wire
// tolerance).
func TestDraftsPanelShowsPendingAge(t *testing.T) {
	reviews := func(created string) *AgentReviews {
		return &AgentReviews{Drafts: []AgentDraft{{
			ID: "d-1", Contact: "4989123456", Text: "Guten Morgen", Language: "de",
			Confidence: 90, CreatedAt: created,
		}}}
	}
	aged := renderComponent(t, DraftsPanel(DraftsPanelProps{
		Drafts: reviews(time.Now().Add(-2 * time.Hour).UTC().Format(time.RFC3339)), Lang: LangEN,
	}))
	if !strings.Contains(aged, " · 2h") {
		t.Errorf("a two-hour-old draft must render its age: %s", aged)
	}
	if !strings.Contains(aged, `title="`) {
		t.Errorf("the meta line must carry the raw stamp on hover: %s", aged)
	}
	for _, bad := range []string{"", "yesterday-ish"} {
		page := renderComponent(t, DraftsPanel(DraftsPanelProps{Drafts: reviews(bad), Lang: LangEN}))
		if !strings.Contains(page, "Guten Morgen") {
			t.Errorf("CreatedAt %q must not break the panel: %s", bad, page)
		}
		if strings.Contains(page, "m</span>") || strings.Contains(page, "h</span>") {
			t.Errorf("CreatedAt %q must omit the age label: %s", bad, page)
		}
	}
}

// TestHistoryTranscriptReviewStates pins the automatic review's four
// honest renderings (issue #8, T13/T14): present shows the draft text
// plus its confidence, pending/failed name their state, and a row with
// NO review renders the not-configured chip ONLY when the seam is off —
// with the seam on, no review just means nobody asked for one.
func TestHistoryTranscriptReviewStates(t *testing.T) {
	group := func(state, text string, confidence int) TranscriptGroup {
		return TranscriptGroup{
			CallID: "call-1", Remote: "+4989123456", Direction: "in",
			Lines: []string{"hello"}, ReviewState: state, ReviewText: text, ReviewConfidence: confidence,
		}
	}
	render := func(g TranscriptGroup, agentEnabled bool) string {
		return renderComponent(t, HistoryPanel(HistoryPanelProps{
			Enabled: true, Lang: LangEN, AgentEnabled: agentEnabled, Transcripts: []TranscriptGroup{g},
		}))
	}

	present := render(group("present", "Guten Morgen", 90), true)
	for _, want := range []string{"wp-call-review", "Guten Morgen", "Confidence:", "90%", `data-note-status="call-1"`, "wp-note-status"} {
		if !strings.Contains(present, want) {
			t.Errorf("present review must render %q: %s", want, present)
		}
	}
	if pending := render(group("pending", "", 0), true); !strings.Contains(pending, "in progress") {
		t.Errorf("pending review must name its state: %s", pending)
	}
	if failed := render(group("failed", "", 0), true); !strings.Contains(failed, "failed") {
		t.Errorf("failed review must name its state: %s", failed)
	}
	chip := render(group("", "", 0), false)
	if !strings.Contains(chip, "not configured") {
		t.Errorf("no review + seam off must render the not-configured chip: %s", chip)
	}
	if silent := render(group("", "", 0), true); strings.Contains(silent, "wp-call-review") || strings.Contains(silent, "not configured") {
		t.Errorf("no review + seam on must render nothing (nobody asked): %s", silent)
	}
	// The note's AI-prefill button rides the same gate (F6, the review's
	// prefill-GAP): the affordance exists only when the seam can answer.
	if !strings.Contains(present, "data-note-draft") {
		t.Errorf("seam on must offer the note prefill button: %s", present)
	}
	if strings.Contains(chip, "data-note-draft") {
		t.Errorf("seam off must not promise the note prefill: %s", chip)
	}
}

// TestSettingsPanelCRMStates byte-pins the CRM row's four honest
// renderings (T7): unset keeps the historical off-path text,
// connected names the live wire, auth-failed names the fix (rotate the
// token), and the fail-open setup state says configured-but-unanswered
// instead of pretending either of the other two.
func TestSettingsPanelCRMStates(t *testing.T) {
	for state, want := range map[string]string{
		"unset":       "not configured",
		"connected":   "connected",
		"auth-failed": "sign-in failed — rotate the CRM token",
		"setup":       "configured (unreachable)",
	} {
		page := renderComponent(t, SettingsPanel(SettingsPanelProps{
			SIPDomain: "pbx.test", Lang: LangEN, CRMState: state,
		}))
		if !strings.Contains(page, want) {
			t.Errorf("CRMState %q must render %q: %s", state, want, page)
		}
	}
	// A stale/unknown state string falls back to the unset rendering —
	// it can never claim a live wire.
	page := renderComponent(t, SettingsPanel(SettingsPanelProps{
		SIPDomain: "pbx.test", Lang: LangEN, CRMState: "garbage",
	}))
	if !strings.Contains(page, "not configured") || strings.Contains(page, ">connected<") {
		t.Errorf("an unknown CRMState must render the unset fallback: %s", page)
	}
}

// TestHistoryVerdictFilterRendersEveryOption pins the verdict filter's
// rows: one per confirmable verdict plus the empty "any" row, with the
// `selected` attribute on exactly the echoed filter. The rows used to be
// six hand-written <option> tags, which the dedup gate read as clones of
// the drafts picker; they render through the shared filterOptions
// component now, so this test is what keeps the option set complete.
func TestHistoryVerdictFilterRendersEveryOption(t *testing.T) {
	t.Parallel()

	rendered := renderComponent(t, HistoryPanel(HistoryPanelProps{
		Enabled: true, Lang: LangEN, Disposition: "missed",
	}))

	for _, row := range []string{
		`<option value="">Any verdict</option>`,
		`<option value="answered">Answered</option>`,
		`<option value="voicemail">Voicemail</option>`,
		`<option value="ivr">IVR</option>`,
		`<option value="missed" selected>Missed</option>`,
		`<option value="failed">Failed</option>`,
	} {
		if !strings.Contains(rendered, row) {
			t.Errorf("verdict filter must render %s; rendered:\n%s", row, rendered)
		}
	}
	// DispositionUnknown is a machine observation, never something an
	// operator filters for — it must not become a row.
	if strings.Contains(rendered, `value="unknown"`) {
		t.Errorf("the verdict filter must not offer the unknown disposition; rendered:\n%s", rendered)
	}
}

// TestUnreadDividerAriaNamesTheCountWithoutTheDashes pins the DE-locale
// honesty fix: the divider's aria-label announces the count through the
// dedicated vocabulary — no em-dashes (a separator role reading "dash
// 3 unread dash" is noise), and the same clean sentence in both
// languages.
func TestUnreadDividerAriaNamesTheCountWithoutTheDashes(t *testing.T) {
	msgs := []domain.Message{}
	for i := range 3 {
		msgs = append(msgs, domain.NewInboundMessage(
			domain.GenerateMessageID(), domain.ThreadID{}, domain.MustParseExtension("1001"),
			domain.MustParseAddress(domain.NetworkSMS, "+491711"), "m", 0,
			time.Now().Add(time.Duration(i)*time.Minute),
		))
	}
	for lang, want := range map[Lang]string{
		LangEN: `aria-label="2 unread messages"`,
		LangDE: `aria-label="2 ungelesene Nachrichten"`,
	} {
		rendered := renderComponent(t, TranscriptAt(msgs, lang, 2, false))
		if !strings.Contains(rendered, want) {
			t.Errorf("%s: divider aria missing %q; rendered:\n%.600s", lang, want, rendered)
		}
		// The LEAK check: the aria VALUE itself — the visible text
		// keeps its em-dashes on purpose; only the announcement must be
		// clean. The divider's aria is the FIRST aria-label from the
		// divider tag onward.
		if at := strings.Index(rendered, "wp-unread-divider"); at >= 0 {
			segment := rendered[at:]
			open := strings.Index(segment, `aria-label="`)
			if open < 0 {
				t.Fatalf("%s: divider carries no aria-label:\n%.600s", lang, segment)
			}
			valueAt := open + len(`aria-label="`)
			end := strings.Index(segment[valueAt:], `"`)
			aria := segment[valueAt : valueAt+end]
			if strings.Contains(aria, "\u2014") {
				t.Errorf("%s: the aria label carries the em-dash leak: %q", lang, aria)
			}
		}
	}
}

// T17 (F48): the admin CDR row prefers the CallerIDName over the raw
// number (cdrParty is the ONE fallback home; the History row's
// vocabulary), so a named caller is never rendered as a bare number.
func TestAdminCDRRowViewPrefersThePartyName(t *testing.T) {
	named := renderComponent(t, AdminCDRRowView(AdminCDRRow{
		CDR:       CDREntry{Context: "public", CallerIDNumber: "+4989123456", CallerIDName: "Acme GmbH", DestinationNumber: "+491512345678", Start: "2026-11-12 10:00:00", Billsec: 42},
		Extension: "1001",
	}, LangEN))
	if !strings.Contains(named, "Acme GmbH → +491512345678") {
		t.Errorf("a named party must lead the pair; rendered:\n%s", named)
	}
	bare := renderComponent(t, AdminCDRRowView(AdminCDRRow{
		CDR:       CDREntry{Context: "public", CallerIDNumber: "+4989123456", DestinationNumber: "+491512345678", Start: "2026-11-12 10:00:00", Billsec: 42},
		Extension: "1001",
	}, LangEN))
	if !strings.Contains(bare, ">+4989123456 → +491512345678 ") {
		t.Errorf("a nameless party falls back to the raw number; rendered:\n%s", bare)
	}
}

// T17 (F48): the admin CDR ladder is structural — a disabled phone API
// explains the missing section and renders no rows; a failed line is
// NAMED while surviving lines still render; an empty healthy page gets
// the honest empty state.
func TestAdminCDRSectionLadderIsStructural(t *testing.T) {
	row := AdminCDRRow{CDR: CDREntry{Context: "public", CallerIDNumber: "+4989123456", DestinationNumber: "+491512345678", Billsec: 42}, Extension: "1001"}

	off := renderComponent(t, AdminPanel(AdminPanelProps{CDROff: true, Lang: LangEN}))
	if !strings.Contains(off, "Call records need the phone API") || strings.Contains(off, "wp-admin-cdr-row") {
		t.Errorf("a disabled phone API must explain itself and render no CDR rows; rendered:\n%s", off)
	}

	failed := renderComponent(t, AdminPanel(AdminPanelProps{CDRFailed: []string{"1002"}, CDRs: []AdminCDRRow{row}, Lang: LangEN}))
	if !strings.Contains(failed, "Call records unavailable") || !strings.Contains(failed, "1002") || !strings.Contains(failed, "wp-admin-cdr-row") {
		t.Errorf("a failed line must be named while surviving lines still render; rendered:\n%s", failed)
	}

	none := renderComponent(t, AdminPanel(AdminPanelProps{Lang: LangEN}))
	if !strings.Contains(none, "No call records.") || strings.Contains(none, "wp-admin-cdr-row") {
		t.Errorf("an empty healthy page gets the empty state and no rows; rendered:\n%s", none)
	}
}
