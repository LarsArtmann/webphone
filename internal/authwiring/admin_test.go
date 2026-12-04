package authwiring

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/larsartmann/webphone/internal/authmap"
	"github.com/larsartmann/webphone/internal/config"
	"github.com/larsartmann/webphone/internal/domain"
)

// AdminService adapter pins: the shared mapping (with the historical
// passkey fallback) flows into the service with the admin flag, and the
// boot-compatibility degrade leaves a broken mapping WITHOUT an admin
// at nil (the pre-admin boot behavior) while an admin on a broken
// mapping fails loudly.

func adminPassword(t *testing.T, dir, password string) string {
	t.Helper()
	path := filepath.Join(dir, password+".txt")
	if err := os.WriteFile(path, []byte(password+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestAdminServiceResolvesTheSharedMapping(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{
		Auth: config.Auth{
			Users: map[string]config.PasskeyUser{
				"boss@example.com":   {Extensions: []string{"1001"}, Admin: true},
				"worker@example.com": {Extensions: []string{"1002"}},
			},
			ExtensionPasswordFiles: map[string]string{
				"1001": adminPassword(t, dir, "boss"),
				"1002": adminPassword(t, dir, "worker"),
			},
		},
		Identities: map[domain.Extension]string{domain.MustParseExtension("1001"): "+49301111"},
	}
	service, err := AdminService(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !service.IsAdmin("boss@example.com") {
		t.Error("the shared map's admin flag must reach the service")
	}
	if service.IsAdmin("worker@example.com") {
		t.Error("a non-admin mapping must stay non-admin")
	}
	users := service.Users()
	if len(users) != 2 || users[0].Email != "boss@example.com" || !users[0].Admin {
		t.Errorf("users = %+v, want boss (admin) first, sorted", users)
	}
	password, err := service.SIPPassword(domain.MustParseExtension("1001"))
	if err != nil || password != "boss" {
		t.Errorf("SIPPassword = %q, %v; want the mapped line's password", password, err)
	}
}

func TestAdminServiceEmptyConfigIsHarmless(t *testing.T) {
	service, err := AdminService(config.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if service == nil {
		t.Fatal("an empty config still builds the (empty) service; the gate answers false for everyone")
	}
	if service.IsAdmin("anyone@example.com") || len(service.Users()) != 0 || len(service.Numbers()) != 0 {
		t.Error("an empty mapping must list nothing and admit nobody")
	}
}

func TestAdminServiceDegradesBrokenMappingWithoutAdmin(t *testing.T) {
	// A mapped extension WITHOUT a password file: invalid for every
	// login mode, but with both modes off such a config historically
	// booted — the admin adapter must not regress that boot.
	cfg := config.Config{
		Auth: config.Auth{
			Users:                  map[string]config.PasskeyUser{"worker@example.com": {Extensions: []string{"1002"}}},
			ExtensionPasswordFiles: map[string]string{},
		},
	}
	service, err := AdminService(cfg)
	if err != nil {
		t.Fatalf("no admin configured: the broken mapping must degrade to a nil service, got %v", err)
	}
	if service != nil {
		t.Error("no admin on a broken mapping: the service must be nil (byte-identical off state)")
	}
}

func TestAdminServiceFailsLoudlyForAdminOnBrokenMapping(t *testing.T) {
	cfg := config.Config{
		Auth: config.Auth{
			Users:                  map[string]config.PasskeyUser{"boss@example.com": {Extensions: []string{"1001"}, Admin: true}},
			ExtensionPasswordFiles: map[string]string{},
		},
	}
	if service, err := AdminService(cfg); err == nil || service != nil {
		t.Fatal("an admin configured on a mapping that cannot source credentials must fail the boot loudly")
	}
}

// TestAdaptersShareTheLineJoin pins the package's one rule: the
// passkey runtime, the SSO config and the admin service translate the
// SAME mapping, so a line's DID and the admin flag cannot disagree
// between login modes and the admin inventory.
func TestAdaptersShareTheLineJoin(t *testing.T) {
	cfg := config.Config{
		Auth: config.Auth{
			Users:                  map[string]config.PasskeyUser{"boss@example.com": {Extensions: []string{"1001", "1002"}, Admin: true}},
			ExtensionPasswordFiles: map[string]string{"1001": "/nonexistent/1001", "1002": "/nonexistent/1002"},
		},
		Identities: map[domain.Extension]string{domain.MustParseExtension("1001"): "+49301111"},
	}
	boss := domain.MustParseExtension("1001")
	worker := domain.MustParseExtension("1002")
	passkey := PasskeyRuntime(config.Passkey{Users: cfg.Auth.Users, ExtensionPasswordFiles: cfg.Auth.ExtensionPasswordFiles}, cfg.Identities)
	ssoConfig := SSOConfig(cfg.Auth, cfg.Identities)
	for name, got := range map[string]map[string]authmap.User{"passkey": passkey.Users, "sso": ssoConfig.Users} {
		user := got["boss@example.com"]
		if !user.Admin || len(user.Lines) != 2 {
			t.Errorf("%s: boss = %+v, want an admin owning two lines", name, user)
		}
		if user.Lines[0] != (authmap.Line{Extension: boss, DID: "+49301111"}) {
			t.Errorf("%s: first line = %+v, want 1001 with its DID", name, user.Lines[0])
		}
		if user.Lines[1] != (authmap.Line{Extension: worker}) {
			t.Errorf("%s: second line = %+v, want bare 1002 (no identity: empty DID)", name, user.Lines[1])
		}
	}
}
