package config

import (
	"log/slog"
	"maps"
	"slices"
	"strings"

	"github.com/larsartmann/go-error-family"

	"github.com/larsartmann/webphone/internal/domain"
)

// resolveUserNumbers turns every declared `numbers` entry into the PBX
// extension that registers it, so the runtime reads ONE shape (the
// extension mapping) regardless of how the operator declared ownership.
// Called after resolvedAuth, so the folded map is the only one touched.
//
//   - both `numbers` and `extensions` on one user: a config drift bug
//     (two declarations of one fact), refused;
//   - a number no identity presents: refused — a login by that number
//     could never bind a line;
//   - `extensions` on its own: accepted with a deprecation WARN, for one
//     release (afterwards the unknown-key lane owns the alarm).
func resolveUserNumbers(a *Auth, identities map[domain.Extension]string) error {
	index, err := domain.IndexIdentities(identities)
	if err != nil {
		return err
	}
	deprecated := make([]string, 0)
	for email, user := range a.Passkey.Users {
		switch {
		case len(user.Numbers) > 0 && len(user.Extensions) > 0:
			return errorfamily.Newf(errorfamily.Rejection, "config.auth.users",
				"auth.users: %q declares both numbers and extensions — declare each account's lines ONCE (numbers is the current shape; extensions is deprecated)", email)
		case len(user.Numbers) > 0:
			resolved := make([]string, 0, len(user.Numbers))
			for _, number := range user.Numbers {
				ext, ok := index.ExtensionForNumber(number)
				if !ok {
					return errorfamily.Newf(errorfamily.Rejection, "config.auth.users",
						"auth.users: %q declares number %q that no identity presents — add it to identities (the extension→number map) or correct the number", email, number)
				}
				if slices.Contains(resolved, ext.String()) {
					return errorfamily.Newf(errorfamily.Rejection, "config.auth.users",
						"auth.users: %q declares the number of extension %q twice", email, ext)
				}
				resolved = append(resolved, ext.String())
			}
			user.Extensions = resolved
			a.Passkey.Users[email] = user
		case len(user.Extensions) > 0:
			deprecated = append(deprecated, email)
		}
	}
	if len(a.Users) > 0 {
		a.Users = maps.Clone(a.Passkey.Users)
	}
	if len(deprecated) > 0 {
		slog.Warn("auth.users declares lines by extension — declare them by phone number instead (numbers); the extensions key is deprecated and will be rejected in a future release",
			"users", strings.Join(slices.Sorted(slices.Values(deprecated)), ", "))
	}
	return nil
}
