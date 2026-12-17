package views

import (
	"strings"
	"testing"
)

// TestShortcutRowsRenderTheCheatSheet pins the data-driven shortcuts dl:
// the table IS the list (the 2026-12-17 extraction of the 12 literal
// dt/dd rows, render-diff-proven byte-identical), so the contract is
// that every table entry renders as one `<dt>…</dt><dd>…</dd>` pair —
// exact kbd markup plus dictionary copy, in table order. The complex
// compositions (the `[`/`]` pair, the four-segment DTMF row, Shift+Enter,
// Ctrl/Cmd+K) are the rows the builder's join logic assembles; a wrong
// join or a dropped separator would be invisible to a count check alone.
func TestShortcutRowsRenderTheCheatSheet(t *testing.T) {
	html := renderComponent(t, SettingsPanel(SettingsPanelProps{Lang: LangEN}))

	start := strings.Index(html, `<dl class="wp-settings wp-shortcuts">`)
	if start < 0 {
		t.Fatal("the shortcuts dl renders nowhere")
	}
	rest := html[start:]
	closeIdx := strings.Index(rest, "</dl>")
	if closeIdx < 0 {
		t.Fatal("the shortcuts dl never closes")
	}
	dl := rest[:closeIdx]

	if rows := strings.Count(dl, "<dt>"); rows != len(shortcutRows) {
		t.Fatalf("dl holds %d <dt>, the table carries %d rows", rows, len(shortcutRows))
	}

	cursor := 0
	for i, row := range shortcutRows {
		if len(row.Joins) != len(row.Keys)-1 {
			t.Errorf("row %d (%s): %d joins for %d keys", i, row.Key, len(row.Joins), len(row.Keys))
		}
		want := "<dt>" + shortcutKeysHTML(row) + "</dt><dd>" + T(LangEN, row.Key) + "</dd>"
		idx := strings.Index(dl[cursor:], want)
		if idx < 0 {
			t.Errorf("row %d (%s) renders nowhere in order: %q", i, row.Key, want)
			continue
		}
		cursor += idx + len(want)
	}

	// The complex compositions verbatim — the builder's join output,
	// pinned as bytes so a future refactor of the builder cannot drift.
	for _, want := range []string{
		"<dt><kbd>[</kbd>/<kbd>]</kbd></dt>",
		"<dt><kbd>0</kbd>–<kbd>9</kbd> <kbd>*</kbd> <kbd>#</kbd></dt>",
		"<dt><kbd>Shift</kbd>+<kbd>Enter</kbd></dt>",
		"<dt><kbd>Ctrl</kbd>/<kbd>Cmd</kbd>+<kbd>K</kbd></dt>",
	} {
		if !strings.Contains(dl, want) {
			t.Errorf("complex row missing: %q", want)
		}
	}
}
