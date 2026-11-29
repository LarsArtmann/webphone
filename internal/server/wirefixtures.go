package server

// Consumer-side wire fixtures for the session-adjacent seams the native
// shells ride: the sessionIdentity answer (both credential arms of its
// exactly-one-credential rule), the push-device registration request the
// shell ENCODES, and the native-shell sign-in handoff (sso/handoff). All
// arrive through the same pure builders the senders marshal (push too).
//
// Everything is byte-pinned by the same freshness gate as the asyncapi
// document (see docs/contracts/wire/); the android shell vendors these
// files and decodes them in JVM tests, so a renamed key reds a LOCAL
// test on either side. The example VALUES are fixed fakes; the KEYS
// are the contract.

import (
	"encoding/json/v2"

	"github.com/larsartmann/webphone/internal/push"
	"github.com/larsartmann/webphone/internal/server/api"
	"github.com/larsartmann/webphone/internal/server/auth"
	"github.com/larsartmann/webphone/internal/sso/handoff"
)

// Fixture example values — the session/push-device seam's share of the
// fixed fake vocabulary (see internal/push/fixtures.go).
const (
	fixtureExtension   = "1001"
	fixtureDID         = "+15551234567"
	fixtureDisplayName = "Jane Operator"
)

// RenderWireFixtureFiles renders every consumer wire fixture the
// `webphone contracts` command writes under docs/contracts/wire/ as
// filename → JSON bytes. This is the ONE marshal loop for the whole
// fixture set (the push payloads arrive as opaque values from
// internal/push — the same pure builders the senders marshal). Marshal
// of these structs cannot fail; a stub keeps the render path
// panic-free (mustMarshalRing's doctrine).
func RenderWireFixtureFiles() map[string][]byte {
	legacy := auth.SessionIdentity{
		Extension: fixtureExtension,
		DID:       fixtureDID,
		//cqrs-lint:ignore(S001) a wire FIXTURE value pinning the sessionIdentity shape for the Android shell's JVM tests — not a credential, nothing it unlocks
		Password: "fixture-directory-password",
	}
	brokered := auth.SessionIdentity{
		Extension:   fixtureExtension,
		DID:         fixtureDID,
		DisplayName: fixtureDisplayName,
		Lines: []auth.SessionLine{
			{Extension: fixtureExtension, DID: fixtureDID},
			{Extension: "1002"},
		},
		SIPCredential: "fixture-sip-credential",
	}
	register := api.PushDeviceRegisterRequest{
		DeviceID:  "fixture-device-0001",
		Transport: string(push.TransportNtfy),
		Token:     push.FixtureNtfyTopic,
	}

	payloads := push.RenderWireFixtures()
	payloads["session-identity-password.json"] = legacy
	payloads["session-identity-brokered.json"] = brokered
	payloads["push-device-register-request.json"] = register
	payloads["sso-handoff.json"] = handoff.Fixture()

	rendered := make(map[string][]byte, len(payloads))
	for name, payload := range payloads {
		// Deterministic: the FCM data field is a MAP, and encoding/json/v2
		// iterates maps in random order by default — without this option
		// every render would flap the freshness gate (the same lesson the
		// catalog exporter encodes with json.Deterministic).
		body, err := json.Marshal(payload, json.Deterministic(true))
		if err != nil {
			rendered[name] = []byte(`{"error":"unrenderable"}`)
			continue
		}
		rendered[name] = body
	}
	return rendered
}
