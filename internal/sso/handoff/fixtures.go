package handoff

// The handoff's consumer wire fixture (sso-handoff.json): every wire NAME
// and the literal return link, rendered from this package's own constants
// by `webphone contracts` into docs/contracts/wire/. The Android shell
// vendors the file and decodes it through its real parsers, so a renamed
// wire name reds a LOCAL test on whichever side moved second, never the
// first device boot. The example VALUES are fixed fakes inside the wire's
// shape; the KEYS are the contract. Nothing here talks to a network.

// Fixture example values: fixed, deliberately fake, inside secretShape.
const (
	FixtureNonce  = "fixture-nonce-0123456789abcdef0123456789"
	FixtureProof  = "fixture-proof-0123456789abcdef0123456789"
	FixtureTicket = "fixture-ticket-0123456789abcdef01234567"
)

// The route paths as literals, because the route table that registers
// them (internal/server/server.go) spells them as literals too. The
// server package's fixture test pins the two to each other: a path this
// fixture names must answer on the real mux, never with the 404 of an
// unregistered route.
const (
	fixtureProbePath  = "/api/auth/oauth2/shell"
	fixtureBeginPath  = "/api/auth/oauth2/begin"
	fixtureFinishPath = "/api/auth/oauth2/finish"
)

// Fixture renders the handoff's wire contract as the payload of
// sso-handoff.json. Wherever the wire has a NAME, the name is a KEY of
// this payload (the begin query, the finish query and its headers), so a
// shell that reads a name this server no longer writes fails its own
// decode instead of sending a request the server ignores.
func Fixture() map[string]any {
	return map[string]any{
		"shell":         Android,
		"secret_shape":  secretShape.String(),
		"marker_cookie": ShellCookie,
		"probe_path":    fixtureProbePath,
		"begin": map[string]any{
			"path": fixtureBeginPath,
			"query": map[string]any{
				ShellParam:    Android,
				AppStateParam: FixtureNonce,
				ProofParam:    FixtureProof,
			},
		},
		"return_url": ReturnURL(FixtureTicket, FixtureNonce),
		"finish": map[string]any{
			"path": fixtureFinishPath,
			"query": map[string]any{
				TicketParam: FixtureTicket,
			},
			"headers": map[string]any{
				ShellHeader:      Android,
				ShellProofHeader: FixtureProof,
			},
		},
	}
}
