package server

import (
	"database/sql"
	"encoding/json/v2"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/webphone/internal/config/phoneapi"
	"github.com/larsartmann/webphone/internal/pbx"
	"github.com/larsartmann/webphone/internal/pbx/pbxtest"
)

// The native phone API rig of the server tests: a pbx.Client over
// pbxtest's capture peer (FreeSWITCH 1.11.1 exchanges), a voicemail
// database in FreeSWITCH's shape and a CDR file, in a temporary
// directory. The session extension is 1001, the extension signIn and the
// suites use; the peer maps the capture's own mailbox (1000@pbx.test)
// onto it. The peer only replays: a write never moves a row, so the
// counts an answer re-reads are the file's.
const (
	// rigPassword is 16 characters: the capture's Content-Length.
	rigPassword  = "vm-stub-pass-001"
	rigESLSecret = "socket stub secret"
	// The capture's two message ids, as the live uuids of the rig.
	rigMessageUUID = "11111111-2222-3333-4444-555555555555"
	rigNilUUID     = "00000000-0000-0000-0000-000000000000"
	rigDomain      = "pbx.test"
	rigWAV         = "RIFFWAV!"
)

type phoneAPIRig struct {
	client *pbx.Client
	peer   *pbxtest.Peer
	cfg    phoneapi.Config
	dir    string
	cdr    string
}

func rigPeerOptions() pbxtest.PeerOptions {
	return pbxtest.PeerOptions{
		ESLPassword:       rigESLSecret,
		DirectoryPassword: rigPassword,
		UUID:              rigMessageUUID,
		NilUUID:           rigNilUUID,
		Extension:         "1001",
		Domain:            rigDomain,
	}
}

func newPhoneAPIRig(t testing.TB, options pbxtest.PeerOptions, seeds ...pbxtest.Seed) *phoneAPIRig {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "voicemail_default.db")
	pbxtest.WriteVoicemailDB(t, dbPath, seeds...)
	passwordFile := filepath.Join(dir, "esl-password")
	if err := os.WriteFile(passwordFile, []byte(rigESLSecret+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cdr := filepath.Join(dir, "Master.csv")
	if err := os.WriteFile(cdr, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	peer := pbxtest.StartPeer(t, pbxtest.PhoneAPICapture, options)
	host, port, err := net.SplitHostPort(peer.Address())
	if err != nil {
		t.Fatal(err)
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil {
		t.Fatal(err)
	}
	cfg := phoneapi.Config{
		ESLHost:            host,
		ESLPort:            portNumber,
		ESLPasswordFile:    passwordFile,
		Domain:             rigDomain,
		VoicemailDB:        dbPath,
		CDRFile:            cdr,
		FSRoot:             dir,
		RecordingsDir:      filepath.Join(dir, "recordings"),
		RecordingURLPrefix: "/recordings/",
	}
	client, err := pbx.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return &phoneAPIRig{client: client, peer: peer, cfg: cfg, dir: dir, cdr: cdr}
}

// rigSeed is a new inbox message of extension 1001 whose recording sits
// at FreeSWITCH's path for it.
func rigSeed(uuid string, created int64) pbxtest.Seed {
	return pbxtest.Seed{Extension: "1001", UUID: uuid, Number: "+441632960961", Created: created, Seconds: 12, Path: rigAudioPath(uuid)}
}

// rigAudioPath is FreeSWITCH's own view of a 1001 recording path.
func rigAudioPath(uuid string) string {
	return pbx.FreeSWITCHRoot + "/storage/voicemail/default/pbx.test/1001/" + uuid + ".wav"
}

// writeWAV puts a recording where rigAudioPath resolves under the rig's
// FreeSWITCH root.
func (r *phoneAPIRig) writeWAV(t testing.TB, uuid string, content []byte) {
	t.Helper()
	path := filepath.Join(r.dir, "storage", "voicemail", "default", "pbx.test", "1001", uuid+".wav")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
}

// deadSocket builds a second client over the same voicemail database
// whose event-socket port is closed: its reads answer, its writes cannot
// reach FreeSWITCH.
func (r *phoneAPIRig) deadSocket(t testing.TB) *pbx.Client {
	t.Helper()
	closed, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	host, port, err := net.SplitHostPort(closed.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	if err := closed.Close(); err != nil {
		t.Fatal(err)
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil {
		t.Fatal(err)
	}
	cfg := r.cfg
	cfg.ESLHost, cfg.ESLPort = host, portNumber
	client, err := pbx.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return client
}

// signInNative signs 1001 in the way a deployment does: the password
// proof rides the captured directory exchange.
func signInNative(t testing.TB, server *testServer) *client {
	t.Helper()
	c := clientFor(t, server)
	c.login("1001", rigPassword)
	return c
}

// rigCDR is one call record in the JSON shape the Python phone API
// served: the text its HTTP stubs answered in the panel tests before
// the phone API went native.
type rigCDR struct {
	CallerIDNumber    string `json:"caller_id_number"`
	CallerIDName      string `json:"caller_id_name"`
	DestinationNumber string `json:"destination_number"`
	Context           string `json:"context"`
	Start             string `json:"start"`
	Answer            string `json:"answer"`
	End               string `json:"end"`
	Duration          int    `json:"duration"`
	Billsec           int    `json:"billsec"`
	HangupCause       string `json:"hangup_cause"`
	UUID              string `json:"uuid"`
	Accountcode       string `json:"accountcode"`
	Recording         string `json:"recording"`
}

// historyRig builds a rig whose CDR file holds the call records of one
// history answer. The JSON is the very text the stub a ported test
// replaced served, so the test keeps its rows verbatim; only the
// accountcode is filled in (the session's 1001) where the stub left it
// out, and a row without a uuid stays without one, as in the file.
func historyRig(t testing.TB, answer string) *phoneAPIRig {
	t.Helper()
	rig := newPhoneAPIRig(t, rigPeerOptions())
	rig.addHistory(t, answer)
	return rig
}

// addHistory writes one history answer's call records into the rig's
// CDR file; a row that names a recording gets the file the reader looks
// for.
func (r *phoneAPIRig) addHistory(t testing.TB, answer string) {
	t.Helper()
	var page struct {
		Entries []rigCDR `json:"entries"`
	}
	if err := json.Unmarshal([]byte(answer), &page); err != nil {
		t.Fatal(err)
	}
	lines := make([]string, 0, len(page.Entries))
	for _, row := range page.Entries {
		if row.Recording != "" {
			r.writeRecording(t, row.recordName())
		}
		lines = append(lines, row.cdrLine())
	}
	if err := os.WriteFile(r.cdr, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// accountcode is the row's own, or the session's 1001 where the stub
// left it out.
func (row rigCDR) accountcode() string {
	if row.Accountcode == "" {
		return "1001"
	}
	return row.Accountcode
}

// recordName is the name FreeSWITCH gives an internal call's recording.
func (row rigCDR) recordName() string {
	return row.UUID + "_" + row.DestinationNumber + ".wav"
}

// cdrLine is the row in mod_cdr_csv's default template.
func (row rigCDR) cdrLine() string {
	end := row.End
	if end == "" {
		end = row.Start
	}
	fields := []string{
		row.CallerIDName, row.CallerIDNumber, row.DestinationNumber, row.Context, row.Start, row.Answer, end,
		strconv.Itoa(row.Duration), strconv.Itoa(row.Billsec), row.HangupCause, row.UUID, "",
	}
	return `"` + strings.Join(fields, `","`) + `", "` + row.accountcode() + `"`
}

// writeRecording puts a recording file where the CDR reader looks for
// it: directly inside the recordings directory.
func (r *phoneAPIRig) writeRecording(t testing.TB, name string) {
	t.Helper()
	if err := os.MkdirAll(r.cfg.RecordingsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(r.cfg.RecordingsDir, name), []byte(rigWAV), 0o600); err != nil {
		t.Fatal(err)
	}
}

// rigMessage is one voicemail row in the JSON shape the Python phone API
// served.
type rigMessage struct {
	UUID      string `json:"uuid"`
	Created   int64  `json:"created"`
	Read      bool   `json:"read"`
	CIDName   string `json:"cid_name"`
	CIDNumber string `json:"cid_number"`
	Seconds   int    `json:"seconds"`
	AudioURL  string `json:"audio_url"`
}

// voicemailRig builds a rig whose voicemail database holds the inbox of
// one listing answer, from the very JSON text the stub a ported test
// replaced served.
func voicemailRig(t testing.TB, answer string) *phoneAPIRig {
	t.Helper()
	var page struct {
		Messages []rigMessage `json:"messages"`
	}
	if err := json.Unmarshal([]byte(answer), &page); err != nil {
		t.Fatal(err)
	}
	seeds := make([]pbxtest.Seed, 0, len(page.Messages))
	for index, message := range page.Messages {
		uuid := message.UUID
		if uuid == "" {
			uuid = "rig-message-" + strconv.Itoa(index)
		}
		seeds = append(seeds, pbxtest.Seed{
			Extension: "1001", UUID: uuid, Name: message.CIDName, Number: message.CIDNumber,
			Created: message.Created, Read: message.Read, Seconds: message.Seconds, Path: rigAudioPath(uuid),
		})
	}
	return newPhoneAPIRig(t, rigPeerOptions(), seeds...)
}

// liveMailbox is a rig whose mailbox behaves like FreeSWITCH's: a write
// the event socket answers +OK is applied to the voicemail database
// (mod_voicemail moves the row before it answers), so a test proves a
// write reached the PBX by reading the mailbox back. The socket can be
// told to refuse a message's read-state write, and to heal.
type liveMailbox struct {
	*phoneAPIRig
	refusals *pbxtest.Refusals
}

func newLiveMailbox(t testing.TB, messages ...rigMessage) *liveMailbox {
	t.Helper()
	seeds := make([]pbxtest.Seed, 0, len(messages))
	for index, message := range messages {
		uuid := message.UUID
		if uuid == "" {
			uuid = "rig-message-" + strconv.Itoa(index)
		}
		seeds = append(seeds, pbxtest.Seed{
			Extension: "1001", UUID: uuid, Name: message.CIDName, Number: message.CIDNumber,
			Created: message.Created, Read: message.Read, Seconds: message.Seconds, Path: rigAudioPath(uuid),
		})
	}
	refusals := pbxtest.NewRefusals()
	options := rigPeerOptions()
	options.Refusals = refusals
	var apply func(command string)
	options.OnCommand = func(command string) {
		if apply != nil {
			apply(command)
		}
	}
	rig := newPhoneAPIRig(t, options, seeds...)
	writer, err := sql.Open("sqlite", rig.cfg.VoicemailDB)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = writer.Close() })
	apply = func(command string) { applyMailboxWrite(t, writer, command) }
	return &liveMailbox{phoneAPIRig: rig, refusals: refusals}
}

// refuseRead makes the socket refuse a message's read-state write (the
// "message vanished" arm).
func (m *liveMailbox) refuseRead(uuid string) {
	m.refusals.Add("api vm_read 1001@" + rigDomain + " read " + uuid)
	m.refusals.Add("api vm_read 1001@" + rigDomain + " unread " + uuid)
}

// heal ends every refusal: the next write reaches the mailbox again.
func (m *liveMailbox) heal() {
	m.refusals.Clear()
}

var mailboxWrite = regexp.MustCompile(`^api vm_(read|delete) ([0-9]+)@(\S+) (.+)$`)

// applyMailboxWrite does what mod_voicemail does before it answers +OK:
// a read-state write sets or clears read_epoch, a delete removes the
// row. It runs on the peer's goroutine, before the reply is written.
func applyMailboxWrite(t testing.TB, writer *sql.DB, command string) {
	match := mailboxWrite.FindStringSubmatch(command)
	if match == nil {
		return
	}
	var err error
	if match[1] == "delete" {
		_, err = writer.Exec(`delete from voicemail_msgs where username = ? and uuid = ?`, match[2], match[4])
	} else {
		state, uuid, _ := strings.Cut(match[4], " ")
		var readEpoch int64
		if state == "read" {
			readEpoch = time.Now().Unix()
		}
		_, err = writer.Exec(`update voicemail_msgs set read_epoch = ? where username = ? and uuid = ?`, readEpoch, match[2], uuid)
	}
	if err != nil {
		t.Errorf("the live mailbox could not apply %q: %v", command, err)
	}
}

// saw reports whether the PBX saw a voicemail request, in the vocabulary
// of the HTTP fake these tests used before the phone API went native: a
// read is answered from the voicemail database itself, so a read needle
// holds once the rig is up; a write needle names the event-socket command
// that reached FreeSWITCH.
func (r *phoneAPIRig) saw(needle string) bool {
	socket := ""
	switch {
	case strings.HasPrefix(needle, "DELETE "):
		socket = "api vm_delete 1001@" + rigDomain + " " + strings.TrimPrefix(needle, "DELETE ")
	case strings.HasPrefix(needle, "POST read "):
		socket = "api vm_read 1001@" + rigDomain + " read " + strings.TrimPrefix(needle, "POST read ")
	case strings.HasPrefix(needle, "POST unread "):
		socket = "api vm_read 1001@" + rigDomain + " unread " + strings.TrimPrefix(needle, "POST unread ")
	default:
		return true
	}
	for _, heard := range r.peer.Heard() {
		if strings.TrimSpace(heard) == socket {
			return true
		}
	}
	return false
}
