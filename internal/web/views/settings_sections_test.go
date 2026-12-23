package views

import (
	"strings"
	"testing"
	"time"
)

// TestPasskeysSectionRendersRowsAndSeam pins the passkeys half of the
// rows-or-seam scaffold (the 2026-12-17 extraction that gave
// AgentAuditSection and PasskeysSection one SettingsSection): the list
// branch renders its prefix-derived ids, the credential row and its
// revoke handle, and the seam branch renders the empty notice. The
// audit half rides the same scaffold and is pinned by the audit test in
// panels_test.go; this covers the gap the scaffold left untested — the
// passkeys list branch.
func TestPasskeysSectionRendersRowsAndSeam(t *testing.T) {
	stamp := time.Unix(1765000000, 0).UTC()

	withRows := renderComponent(t, SettingsPanel(SettingsPanelProps{
		Lang: LangEN,
		Passkeys: PasskeysSectionProps{
			Available:   true,
			Credentials: []PasskeyCredentialView{{ID: "cred-abc", Name: "YubiKey", CreatedAt: stamp}},
		},
	}))
	for _, want := range []string{
		`id="wp-passkeys-head"`,
		`id="wp-passkeys-list"`,
		"YubiKey",
		"2025-12-06",
		`hx-delete="/api/passkeys/cred-abc"`,
	} {
		if !strings.Contains(withRows, want) {
			t.Errorf("passkeys list branch missing %q", want)
		}
	}
	if strings.Contains(withRows, `id="wp-passkeys-empty"`) {
		t.Error("a credential row rendered but the empty notice did too")
	}

	empty := renderComponent(t, SettingsPanel(SettingsPanelProps{
		Lang:     LangEN,
		Passkeys: PasskeysSectionProps{Available: true, Empty: true},
	}))
	if !strings.Contains(empty, `id="wp-passkeys-empty"`) {
		t.Error("the seam branch renders no empty notice")
	}
	if strings.Contains(empty, `id="wp-passkeys-list"`) {
		t.Error("the empty branch rendered the list too")
	}
}
