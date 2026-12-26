// PBX family pins: the sentinels classify via registration
// (Infrastructure for disabled, Rejection for bad credentials and for an
// unknown message); the event socket's own failures are Transient, and
// an argument the client refuses before any socket opens is a
// Rejection.
package pbx_test

import (
	"net"
	"testing"

	"github.com/larsartmann/go-error-family"
	errorfamilytest "github.com/larsartmann/go-error-family/errorfamilytest"
	"github.com/larsartmann/webphone/internal/pbx"
)

func TestSentinelsClassify(t *testing.T) {
	errorfamilytest.AssertFamily(t, pbx.ErrDisabled, errorfamily.Infrastructure)
	errorfamilytest.AssertFamily(t, pbx.ErrUnauthorized, errorfamily.Rejection)
	errorfamilytest.AssertFamily(t, pbx.ErrNoSuchMessage, errorfamily.Rejection)
}

func TestAnUnreachableEventSocketIsTransient(t *testing.T) {
	closed, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := closed.Addr().String()
	if err := closed.Close(); err != nil {
		t.Fatal(err)
	}
	client := pbx.NewESL(address, "stub socket secret")

	_, err = client.DirectoryPassword(t.Context(), "1000", "pbx.test")
	if err == nil {
		t.Fatal("dial refused: want an error")
	}
	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "pbx.esl.connect")
}

func TestARefusedArgumentIsARejection(t *testing.T) {
	client := pbx.NewESL("127.0.0.1:1", "stub socket secret")

	err := client.DeleteVoicemail(t.Context(), "1000", "pbx.test", "")
	if err == nil {
		t.Fatal("an empty uuid must be refused before any socket opens")
	}
	errorfamilytest.AssertFamily(t, err, errorfamily.Rejection)
	errorfamilytest.AssertCode(t, err, "pbx.esl.argument")
}
