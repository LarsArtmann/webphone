package config

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/larsartmann/go-error-family"
)

// loadAuthUsers boots a passkey-enabled config that declares the shared
// user map and returns the mapping that reached the runtime (the folded
// passkey shape is the one every passwordless mode reads).
func loadAuthUsers(t *testing.T, users string, identities string) (map[string]PasskeyUser, error) {
	t.Helper()
	scrubEnv(t)
	passFile := filepath.Join(t.TempDir(), "ext-1001")
	if err := os.WriteFile(passFile, []byte("secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	auth := fmt.Sprintf(`{"users":%s,"extension_password_files":{"1001":%q},"passkey":{"rp_id":"localhost","rp_origins":["https://localhost"]}}`, users, passFile)
	t.Setenv("WEBPHONE_CONFIG", writeConfigFile(t, `{"identities":`+identities+`,"auth":`+auth+`}`))
	cfg, err := Load()
	if err != nil {
		return nil, err
	}
	return cfg.Auth.Passkey.Users, nil
}

func TestLoadResolvesUserNumbersToExtensions(t *testing.T) {
	users, err := loadAuthUsers(t,
		`{"lars@example.org":{"numbers":["+49 30 12345678"]}}`,
		`{"1001":"+493012345678"}`)
	if err != nil {
		t.Fatal(err)
	}
	lars := users["lars@example.org"]
	if len(lars.Extensions) != 1 || lars.Extensions[0] != "1001" {
		t.Fatalf("numbers must resolve to the registering extension; got %v", lars.Extensions)
	}
}

// TestLoadRejectsUserNumberWithoutIdentity pins the fail-closed door: a
// number no identity presents could never bind a line at login.
func TestLoadRejectsUserNumberWithoutIdentity(t *testing.T) {
	_, err := loadAuthUsers(t,
		`{"lars@example.org":{"numbers":["+49 30 99999999"]}}`,
		`{"1001":"+493012345678"}`)
	if err == nil || !strings.Contains(err.Error(), "no identity presents") || !strings.Contains(err.Error(), "+49 30 99999999") {
		t.Fatalf("err = %v, want the no-identity rejection naming the number", err)
	}
}

// TestLoadRejectsNumbersAndExtensionsOnOneUser pins the one-home rule:
// both keys on one account declare the same fact twice.
func TestLoadRejectsNumbersAndExtensionsOnOneUser(t *testing.T) {
	_, err := loadAuthUsers(t,
		`{"lars@example.org":{"numbers":["+493012345678"],"extensions":["1001"]}}`,
		`{"1001":"+493012345678"}`)
	if err == nil || !strings.Contains(err.Error(), "both numbers and extensions") {
		t.Fatalf("err = %v, want the both-keys rejection", err)
	}
}

// TestLoadRejectsUserWithoutAnyLine pins the neither-key arm: a user
// with no line cannot sign in anywhere.
func TestLoadRejectsUserWithoutAnyLine(t *testing.T) {
	_, err := loadAuthUsers(t,
		`{"lars@example.org":{"display_name":"Lars"}}`,
		`{"1001":"+493012345678"}`)
	if err == nil {
		t.Fatal("a user with neither numbers nor extensions must not load")
	}
}

// TestLoadWarnsOnDeprecatedExtensions pins the one-release grace: the
// extension form still boots, but the boot says it is deprecated.
func TestLoadWarnsOnDeprecatedExtensions(t *testing.T) {
	var logged strings.Builder
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logged, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	users, err := loadAuthUsers(t,
		`{"lars@example.org":{"extensions":["1001"]}}`,
		`{"1001":"+493012345678"}`)
	if err != nil {
		t.Fatal(err)
	}
	if len(users["lars@example.org"].Extensions) != 1 {
		t.Fatalf("the deprecated form must still bind its line; got %v", users)
	}
	if !strings.Contains(logged.String(), "deprecated") || !strings.Contains(logged.String(), "lars@example.org") {
		t.Fatalf("the deprecated form must WARN naming the user; log = %s", logged.String())
	}
}

// TestLoadRejectsOneNumberOnTwoExtensions pins the split identity: the
// number is how ownership is declared, so it must resolve to ONE line.
func TestLoadRejectsOneNumberOnTwoExtensions(t *testing.T) {
	scrubEnv(t)
	t.Setenv("WEBPHONE_CONFIG", writeConfigFile(t,
		`{"identities":{"1001":"+49 30 12345678","1002":"+493012345678"}}`))
	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "both extension") || errorfamily.Classify(err) != errorfamily.Rejection {
		t.Fatalf("err = %v, want the duplicate-DID Rejection naming both extensions", err)
	}
}

// TestPasskeyUserNumbersWireShape pins the JSON shape the operator
// writes and the NixOS module emits: each key is optional, so an
// extensions-only config round-trips byte-identically.
func TestPasskeyUserNumbersWireShape(t *testing.T) {
	var user PasskeyUser
	if err := json.Unmarshal([]byte(`{"numbers":["+493012345678"],"display_name":"Lars"}`), &user); err != nil {
		t.Fatal(err)
	}
	if len(user.Extensions) != 0 || len(user.Numbers) != 1 {
		t.Fatalf("decoded %+v", user)
	}
	encoded, err := json.Marshal(PasskeyUser{Extensions: []string{"1001"}})
	if err != nil {
		t.Fatal(err)
	}
	if string(encoded) != `{"extensions":["1001"]}` {
		t.Fatalf("extensions-only wire = %s, want no numbers key", encoded)
	}
}

// TestSameUserMapSeesNumbers pins the divergence door: the shared map
// and the historical passkey map must agree on the declared numbers,
// not only on the extension form.
func TestSameUserMapSeesNumbers(t *testing.T) {
	base := map[string]PasskeyUser{"lars@example.org": {Numbers: []string{"+493012345678"}}}
	if !sameUserMap(base, map[string]PasskeyUser{"lars@example.org": {Numbers: []string{"+493012345678"}}}) {
		t.Error("equal numbers must compare equal")
	}
	if sameUserMap(base, map[string]PasskeyUser{"lars@example.org": {Numbers: []string{"+49309999999"}}}) {
		t.Error("differing numbers must disagree")
	}
	if sameUserMap(base, map[string]PasskeyUser{"lars@example.org": {Extensions: []string{"1001"}}}) {
		t.Error("numbers must not equal a bare extension list before resolution")
	}
}
