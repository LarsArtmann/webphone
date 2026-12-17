package views

import (
	"os"
	"testing"
	"time"
)

// Throwaway render-diff harness for the rows-or-seam scaffold extraction:
// writes the settings panel (both sections, both branches) to
// $SECTION_SNAPSHOT.{rows,empty}. Replaced by the registry act once the
// diff is proven.
func TestSectionSnapshot(t *testing.T) {
	out := os.Getenv("SECTION_SNAPSHOT")
	if out == "" {
		t.Skip("no snapshot path")
	}
	stamp := time.Unix(1765000000, 0).UTC()
	withRows := renderComponent(t, SettingsPanel(SettingsPanelProps{
		Lang:   LangEN,
		Agent:  true,
		Passkeys: PasskeysSectionProps{
			Available: true,
			Credentials: []PasskeyCredentialView{
				{ID: "cred-abc", Name: "YubiKey", CreatedAt: stamp},
			},
		},
		AgentAuditRows: []AgentAuditRow{
			{Actor: "lars@example.com", Event: "approve", Outcome: "ok", Subject: "d-9", At: stamp},
		},
	}))
	empty := renderComponent(t, SettingsPanel(SettingsPanelProps{
		Lang:   LangEN,
		Agent:  true,
		Passkeys: PasskeysSectionProps{Available: true, Empty: true},
	}))
	if err := os.WriteFile(out+".rows", []byte(withRows), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out+".empty", []byte(empty), 0o644); err != nil {
		t.Fatal(err)
	}
}