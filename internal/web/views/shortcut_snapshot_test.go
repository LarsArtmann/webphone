package views

import (
	"os"
	"testing"
)

// Throwaway render-diff harness for the shortcuts dl extraction: writes
// the rendered panel to $SHORTCUT_SNAPSHOT. Replaced by the real pin
// test once the diff is proven.
func TestShortcutSnapshot(t *testing.T) {
	out := os.Getenv("SHORTCUT_SNAPSHOT")
	if out == "" {
		t.Skip("no snapshot path")
	}
	html := renderComponent(t, SettingsPanel(SettingsPanelProps{Lang: LangEN}))
	if err := os.WriteFile(out, []byte(html), 0o644); err != nil {
		t.Fatal(err)
	}
}