package domain

import (
	"maps"
	"slices"
	"strings"

	"github.com/larsartmann/go-error-family"
)

// NumberIndex is the reverse of the identities map: a line's presented
// number (DID) back to the PBX extension that registers it. Identity is
// DECLARED as a number (owner ruling 2026-12-02: "ownership should be
// declared as phone numbers"), while FreeSWITCH only knows extensions —
// this index is the one place the two directions meet. Keys are the
// DIDs' dialable form, so "+49 30 123" and "+4930123" are one line.
type NumberIndex map[string]Extension

// IndexIdentities builds the number→extension reverse of an identities
// map. One number on two extensions is a split identity (a login by
// number could not say which line it binds) and refuses the boot.
func IndexIdentities(identities map[Extension]string) (NumberIndex, error) {
	index := make(NumberIndex, len(identities))
	keys := slices.SortedFunc(maps.Keys(identities), func(a, b Extension) int {
		return strings.Compare(a.String(), b.String())
	})
	for _, ext := range keys {
		did := identities[ext]
		phone, err := ParsePhone(did)
		if err != nil {
			return nil, errorfamily.WrapRejectionf(err, "domain.identities",
				"identities: DID for extension %q has no dialable characters", ext)
		}
		key := phone.String()
		if other, clash := index[key]; clash {
			// The first (sorted) extension wins the message's two slots;
			// the deterministic order keeps it stable across boots.
			return nil, errorfamily.Newf(errorfamily.Rejection, "domain.identities.duplicate_did",
				"identities: number %s is presented by both extension %q and %q — one number belongs to one line (the number is how ownership is declared, so a login by number must resolve to exactly one extension)", did, other, ext)
		}
		index[key] = ext
	}
	return index, nil
}

// ExtensionForNumber resolves a typed or configured number to its
// extension. The lookup rides the dialable form, so the owner may type
// the number with or without the formatting identities carries. A
// bare extension is NOT resolved here: that is ParseExtension's job at
// the caller's door.
func (n NumberIndex) ExtensionForNumber(number string) (Extension, bool) {
	phone, err := ParsePhone(number)
	if err != nil {
		return Extension{}, false
	}
	ext, ok := n[phone.String()]
	return ext, ok
}
