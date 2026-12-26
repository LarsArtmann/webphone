package pbx

import (
	"net"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/larsartmann/webphone/internal/config/phoneapi"
	"github.com/larsartmann/webphone/internal/pbx/pbxtest"
)

// rig is a native client over a capture peer, a voicemail database in a
// temporary directory and an empty CDR file.
type rig struct {
	client *Client
	peer   *pbxtest.Peer
	dir    string
	cdr    string
}

func newRig(t *testing.T, seeds ...pbxtest.Seed) *rig {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "voicemail_default.db")
	pbxtest.WriteVoicemailDB(t, dbPath, seeds...)
	passwordFile := filepath.Join(dir, "esl-password")
	if err := os.WriteFile(passwordFile, []byte(capturedESLSecret+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	peer := phoneAPIPeer(t)
	host, port, err := net.SplitHostPort(peer.Address())
	if err != nil {
		t.Fatal(err)
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil {
		t.Fatal(err)
	}
	cdr := filepath.Join(dir, "Master.csv")
	if err := os.WriteFile(cdr, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := phoneapi.Config{
		ESLHost:            host,
		ESLPort:            portNumber,
		ESLPasswordFile:    passwordFile,
		Domain:             "pbx.test",
		VoicemailDB:        dbPath,
		CDRFile:            cdr,
		FSRoot:             dir,
		RecordingURLPrefix: "/recordings/",
	}
	client, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return &rig{client: client, peer: peer, dir: dir, cdr: cdr}
}

// standardSeeds is the mailbox the client tests read: two messages for
// 1000 (the capture's own uuid, new, and one read) and one for 1002.
func standardSeeds() []pbxtest.Seed {
	created := time.Date(2026, time.December, 18, 10, 0, 0, 0, time.UTC).Unix()
	return []pbxtest.Seed{
		{
			Extension: "1000", UUID: seededUUID, Name: "Alice Example", Number: "+441632960961",
			Created: created, Seconds: 12,
			Path: FreeSWITCHRoot + "/storage/voicemail/default/pbx.test/1000/" + seededUUID + ".wav",
		},
		{Extension: "1000", UUID: "0d1c2b3a-4455-4666-8777-9888aabbccdd", Number: "+441632960078", Created: created - 100000, Read: true, Seconds: 95},
		{Extension: "1002", UUID: "22222222-2222-2222-2222-222222222222", Name: "Mallory", Number: "+15550009999", Created: created + 5, Seconds: 3},
	}
}
