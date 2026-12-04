// Package authwiring holds the config→runtime adapters of the identity
// seams (passkey, SSO, admin). Every adapter translates the SHARED
// auth.users mapping through one join (mappedUsers), so a line's DID can
// never disagree between login modes and the admin inventory. The
// arch invariant keeps userauth config-free; this package owns the
// translation on its behalf, and internal/app only calls in.
package authwiring

import (
	"fmt"

	"github.com/larsartmann/webphone/internal/admin"
	"github.com/larsartmann/webphone/internal/authmap"
	"github.com/larsartmann/webphone/internal/config"
	"github.com/larsartmann/webphone/internal/domain"
	"github.com/larsartmann/webphone/internal/sso"
	"github.com/larsartmann/webphone/internal/userauth"
)

// PasskeyRuntime is the config→runtime adapter for the embedded
// identity layer (the arch invariant keeps userauth config-free, so
// THIS package owns the translation). Exported for the CLI enrollment
// path, which builds the same runtime the server boots with.
func PasskeyRuntime(p config.Passkey, identities map[domain.Extension]string) userauth.PasskeyRuntime {
	return userauth.PasskeyRuntime{
		RPID:                   p.RPID,
		RPDisplayName:          p.RPDisplayName,
		RPOrigins:              p.RPOrigins,
		Users:                  mappedUsers(p.Users, identities),
		ExtensionPasswordFiles: p.ExtensionPasswordFiles,
	}
}

// mappedUsers is the ONE config→line join: every adapter (passkey,
// SSO, admin) translates the shared email→extensions mapping through
// this function, so a line's DID can never disagree between login
// modes and the admin inventory. Identifiers pass through config
// normalization untouched — Load owns that — and the Admin flag rides
// for every consumer (only the admin service reads it).
func mappedUsers(users map[string]config.PasskeyUser, identities map[domain.Extension]string) map[string]authmap.User {
	out := make(map[string]authmap.User, len(users))
	for email, user := range users {
		mapped := authmap.User{Email: email, DisplayName: user.DisplayName, Admin: user.Admin}
		mapped.Lines = make([]authmap.Line, 0, len(user.Extensions))
		for _, raw := range user.Extensions {
			ext, err := domain.ParseExtension(raw)
			if err != nil {
				panic(fmt.Sprintf("auth mapping for %q holds unparseable extension %q after config validation: %v", email, raw, err)) //cqrs-lint:ignore(C009) post-validation impossible state: fail loudly at boot (DO-1)
			}
			// The DID lookup rides the SAME parsed value — with typed
			// identities keys there is no raw-vs-parsed spelling left to
			// disagree (the F7 finding's split-brain class, dead by type).
			mapped.Lines = append(mapped.Lines, authmap.Line{Extension: ext, DID: identities[ext]})
		}
		out[email] = mapped
	}
	return out
}

// SSOConfig is the config→runtime adapter for the OIDC login mode. The
// mapping is the SHARED one (auth.users, folded into the passkey shape by
// config.Load) so passkey and SSO can never disagree about who may sign
// in or where an extension's SIP password lives.
func SSOConfig(a config.Auth, identities map[domain.Extension]string) sso.Config {
	users := a.Users
	if len(users) == 0 {
		users = a.Passkey.Users
	}
	passwordFiles := a.ExtensionPasswordFiles
	if len(passwordFiles) == 0 {
		passwordFiles = a.Passkey.ExtensionPasswordFiles
	}
	return sso.Config{
		Issuer:                 a.OAuth2.Issuer,
		ClientID:               a.OAuth2.ClientID,
		ClientSecretFile:       a.OAuth2.ClientSecretFile,
		RedirectURL:            a.OAuth2.RedirectURL,
		Scopes:                 a.OAuth2.Scopes,
		AllowedGroups:          a.OAuth2.AllowedGroups,
		Users:                  mappedUsers(users, identities),
		ExtensionPasswordFiles: passwordFiles,
	}
}

// AdminService is the config→runtime adapter for the admin surface: it
// builds the SAME shared mapping the login modes read (auth.users, with
// the historical passkey.users fallback) into the admin authmap. A
// mapping that cannot mint logins (extension without a password file)
// still boots when both login modes are off: the service degrades to
// nil unless an ADMIN sits on the broken mapping (then boot fails).
func AdminService(cfg config.Config) (*admin.Service, error) {
	users := cfg.Auth.Users
	if len(users) == 0 {
		users = cfg.Auth.Passkey.Users
	}
	passwordFiles := cfg.Auth.ExtensionPasswordFiles
	if len(passwordFiles) == 0 {
		passwordFiles = cfg.Auth.Passkey.ExtensionPasswordFiles
	}
	anyAdmin := false
	for _, user := range users {
		anyAdmin = anyAdmin || user.Admin
	}
	authMapped, err := authmap.New(mappedUsers(users, cfg.Identities), passwordFiles)
	if err != nil {
		if anyAdmin {
			return nil, wrapf("wire admin surface: %w", err)
		}
		return nil, nil
	}
	return admin.New(authMapped, cfg.Identities)
}

// Start launches the background loops: the dashboard pusher (when
// mounted), the probe's refresh loop (when cached mode), and the
// bounded retention sweep. ctx bounds them all — cancel it and they end.

// wrapf is this package's home for family-neutral startup wraps: each
// step wraps an inner error whose family varies by cause, so a
// fixed-family wrap here would clobber the constructor's classification.
func wrapf(format string, args ...any) error {
	return fmt.Errorf(format, args...)
}
