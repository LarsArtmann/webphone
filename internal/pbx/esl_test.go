package pbx

import (
	"errors"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/go-error-family"
	errorfamilytest "github.com/larsartmann/go-error-family/errorfamilytest"
	"github.com/larsartmann/webphone/internal/pbx/pbxtest"
)

// The event-socket tests replay captures of FreeSWITCH 1.11.1 through
// pbxtest's peer; the capture's provenance is documented there.
const (
	capturedESLSecret = "socket stub secret"
	// capturedPassword is 16 characters: the capture's Content-Length.
	capturedPassword = "vm-stub-pass-001"
	messageUUID      = "11111111-2222-3333-4444-555555555555"
	nilUUID          = "00000000-0000-0000-0000-000000000000"
	// seededUUID is the message the client tests write to: the capture's
	// own <UUID>, so every write replays a captured exchange.
	seededUUID = messageUUID
)

func phoneAPIPeer(t *testing.T, configure ...func(*pbxtest.PeerOptions)) *pbxtest.Peer {
	t.Helper()
	options := pbxtest.PeerOptions{
		ESLPassword:       capturedESLSecret,
		DirectoryPassword: capturedPassword,
		UUID:              messageUUID,
		NilUUID:           nilUUID,
	}
	for _, apply := range configure {
		apply(&options)
	}
	return pbxtest.StartPeer(t, pbxtest.PhoneAPICapture, options)
}

func clientOn(peer *pbxtest.Peer, password string) *ESL {
	return newShortESL(peer.Address(), password)
}

// newShortESL gives a client a short leash, so a test that proves the
// timeout does not wait the production ten seconds.
func newShortESL(address, password string) *ESL {
	client := NewESL(address, password)
	client.readTimeout = 2 * time.Second
	client.writeTimeout = 2 * time.Second
	return client
}

func TestDirectoryPasswordReplaysTheCapturedExchange(t *testing.T) {
	peer := phoneAPIPeer(t)
	client := clientOn(peer, capturedESLSecret)

	got, err := client.DirectoryPassword(t.Context(), "1000", "pbx.test")
	if err != nil {
		t.Fatal(err)
	}
	if got != capturedPassword {
		t.Errorf("directory password: got %q, want %q", got, capturedPassword)
	}
	want := []string{"auth " + capturedESLSecret, "api user_data 1000@pbx.test param password"}
	if heard := peer.Heard(); !slices.Equal(heard, want) {
		t.Errorf("the socket carried %q, want %q", heard, want)
	}
}

func TestVoicemailWritesReplayTheCapturedCommands(t *testing.T) {
	peer := phoneAPIPeer(t)
	client := clientOn(peer, capturedESLSecret)
	ctx := t.Context()

	if err := client.SetVoicemailRead(ctx, "1000", "pbx.test", messageUUID, false); err != nil {
		t.Fatalf("mark unread: %v", err)
	}
	if err := client.SetVoicemailRead(ctx, "1000", "pbx.test", nilUUID, true); err != nil {
		t.Fatalf("mark read: %v", err)
	}
	if err := client.DeleteVoicemail(ctx, "1000", "pbx.test", nilUUID); err != nil {
		t.Fatalf("delete a missing uuid: %v (the wire answers +OK to it)", err)
	}
	if err := client.DeleteVoicemail(ctx, "1000", "pbx.test", messageUUID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	want := []string{
		"auth " + capturedESLSecret,
		"api vm_read 1000@pbx.test unread " + messageUUID,
		"auth " + capturedESLSecret,
		"api vm_read 1000@pbx.test read " + nilUUID,
		"auth " + capturedESLSecret,
		"api vm_delete 1000@pbx.test " + nilUUID,
		"auth " + capturedESLSecret,
		"api vm_delete 1000@pbx.test " + messageUUID,
	}
	if heard := peer.Heard(); !slices.Equal(heard, want) {
		t.Errorf("the socket carried %q, want %q", heard, want)
	}
}

func TestAWrongSocketPasswordIsAnInfrastructureError(t *testing.T) {
	// The auth capture holds the real answer to a wrong password.
	peer := pbxtest.StartPeer(t, pbxtest.AuthCapture, pbxtest.PeerOptions{})
	client := clientOn(peer, "wrongpass")

	_, err := client.DirectoryPassword(t.Context(), "1000", "pbx.test")
	if err == nil {
		t.Fatal("a refused socket password must fail")
	}
	errorfamilytest.AssertFamily(t, err, errorfamily.Infrastructure)
	errorfamilytest.AssertCode(t, err, "pbx.esl.auth")
	if strings.Contains(err.Error(), "wrongpass") {
		t.Errorf("the error names the password: %v", err)
	}
}

func TestARefusalCarriesTheSocketAnswer(t *testing.T) {
	// The framing is the captured api/response shape; the answer itself
	// is read from mod_voicemail.c 1.11.1 (voicemail_read_api_function
	// answers it when the profile is unknown) and was never captured.
	refusal := "-ERR can't find user or profile.\n"
	peer := phoneAPIPeer(t, func(options *pbxtest.PeerOptions) {
		options.Planted = map[string]string{
			"api vm_read 1000@pbx.test read " + messageUUID: pbxtest.APIResponse(refusal),
		}
	})
	client := clientOn(peer, capturedESLSecret)

	err := client.SetVoicemailRead(t.Context(), "1000", "pbx.test", messageUUID, true)
	refused, ok := errors.AsType[*RefusalError](err)
	if !ok {
		t.Fatalf("want a *RefusalError, got %v", err)
	}
	if refused.Reply != strings.TrimSuffix(refusal, "\n") {
		t.Errorf("quoted answer: got %q", refused.Reply)
	}
	errorfamilytest.AssertFamily(t, err, errorfamily.Rejection)
	errorfamilytest.AssertCode(t, err, "pbx.esl.refused")
}

func TestAnUnexpectedWriteAnswerIsAProtocolError(t *testing.T) {
	// The write commands answer +OK on the captured wire; anything else
	// that is not a refusal cannot be called a success.
	peer := phoneAPIPeer(t, func(options *pbxtest.PeerOptions) {
		options.Planted = map[string]string{
			"api vm_delete 1000@pbx.test " + messageUUID: pbxtest.APIResponse("queued\n"),
		}
	})
	client := clientOn(peer, capturedESLSecret)

	err := client.DeleteVoicemail(t.Context(), "1000", "pbx.test", messageUUID)
	if err == nil {
		t.Fatal("an answer other than +OK must not read as success")
	}
	errorfamilytest.AssertCode(t, err, "pbx.esl.protocol")
	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
}

func TestAnInvalidWriteArgumentNeverOpensASocket(t *testing.T) {
	// vm_read and vm_delete act on a whole mailbox or domain when the
	// uuid is missing (mod_voicemail.c), and both split on spaces.
	peer := phoneAPIPeer(t)
	client := clientOn(peer, capturedESLSecret)
	cases := []struct {
		name      string
		extension string
		domain    string
		uuid      string
	}{
		{name: "empty uuid", extension: "1000", domain: "pbx.test", uuid: ""},
		{name: "uuid with a space", extension: "1000", domain: "pbx.test", uuid: "a b"},
		{name: "uuid with a slash", extension: "1000", domain: "pbx.test", uuid: "../x"},
		{name: "one-digit extension", extension: "1", domain: "pbx.test", uuid: messageUUID},
		{name: "extension with a letter", extension: "10a0", domain: "pbx.test", uuid: messageUUID},
		{name: "domain with a space", extension: "1000", domain: "pbx test", uuid: messageUUID},
		{name: "domain with an at sign", extension: "1000", domain: "pbx@test", uuid: messageUUID},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := client.DeleteVoicemail(t.Context(), tc.extension, tc.domain, tc.uuid)
			if errorfamily.Code(err) != "pbx.esl.argument" {
				t.Errorf("delete: got %v, want a pbx.esl.argument rejection", err)
			}
			err = client.SetVoicemailRead(t.Context(), tc.extension, tc.domain, tc.uuid, true)
			if errorfamily.Code(err) != "pbx.esl.argument" {
				t.Errorf("mark read: got %v, want a pbx.esl.argument rejection", err)
			}
			if heard := peer.Heard(); len(heard) != 0 {
				t.Errorf("a rejected argument reached the socket: %q", heard)
			}
		})
	}
}

func TestThePasswordProofRejectsAMalformedExtension(t *testing.T) {
	peer := phoneAPIPeer(t)
	client := clientOn(peer, capturedESLSecret)

	_, err := client.DirectoryPassword(t.Context(), "1000/../x", "pbx.test")
	if errorfamily.Code(err) != "pbx.esl.argument" {
		t.Fatalf("got %v, want a pbx.esl.argument rejection", err)
	}
	if heard := peer.Heard(); len(heard) != 0 {
		t.Errorf("a rejected extension reached the socket: %q", heard)
	}
}

func TestConnectFailureIsTransient(t *testing.T) {
	closed, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := closed.Addr().String()
	if err := closed.Close(); err != nil {
		t.Fatal(err)
	}
	client := newShortESL(address, capturedESLSecret)

	_, err = client.DirectoryPassword(t.Context(), "1000", "pbx.test")
	if err == nil {
		t.Fatal("a closed port must fail")
	}
	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "pbx.esl.connect")
}

func TestASocketThatNeverAnswersTimesOut(t *testing.T) {
	peer := phoneAPIPeer(t, func(options *pbxtest.PeerOptions) { options.Stall = true })
	client := clientOn(peer, capturedESLSecret)
	client.readTimeout = 150 * time.Millisecond

	_, err := client.DirectoryPassword(t.Context(), "1000", "pbx.test")
	if err == nil {
		t.Fatal("a silent socket must fail")
	}
	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "pbx.esl.timeout")
}

func TestAWrongGreetingIsAProtocolError(t *testing.T) {
	peer := phoneAPIPeer(t, func(options *pbxtest.PeerOptions) {
		options.Greeting = "Content-Type: command/reply\nReply-Text: +OK\n\n"
	})
	client := clientOn(peer, capturedESLSecret)

	_, err := client.DirectoryPassword(t.Context(), "1000", "pbx.test")
	errorfamilytest.AssertCode(t, err, "pbx.esl.protocol")
	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
}

func TestAnAnswerWithoutItsBodyLengthIsAProtocolError(t *testing.T) {
	// An api command answered with a frame that declares no
	// Content-Length carries no body the client could read honestly.
	peer := phoneAPIPeer(t, func(options *pbxtest.PeerOptions) {
		options.Planted = map[string]string{
			"api user_data 1000@pbx.test param password": "Content-Type: api/response\n\n",
		}
	})
	client := clientOn(peer, capturedESLSecret)

	_, err := client.DirectoryPassword(t.Context(), "1000", "pbx.test")
	if err == nil || errorfamily.Code(err) != "pbx.esl.protocol" {
		t.Fatalf("got %v, want a pbx.esl.protocol error", err)
	}
}
