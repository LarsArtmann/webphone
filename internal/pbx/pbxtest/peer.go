// Package pbxtest replays captured FreeSWITCH event-socket exchanges
// over a real loopback TCP listener, for every test that needs the phone
// API seam (the pbx package's own tests and the server's).
//
// Capture: testdata/esl/*.json are byte copies of the telephony stack's
// tests/fixtures/esl-auth-exchange.json (2026-12-03, dev-box loopback,
// FreeSWITCH 1.11.1) and esl-phone-api-exchange.json (2026-12-19, taken
// inside its operator VM suite). The peer invents no frame shape: the
// greeting and every reply come from a capture. A test that needs a
// reply the captures never held plants it and names its source.
package pbxtest

import (
	"bufio"
	"embed"
	"encoding/json/v2"
	"fmt"
	"io/fs"
	"net"
	"regexp"
	"strings"
	"sync"
	"testing"
)

//go:embed testdata/esl/*.json
var captures embed.FS

// The two captured exchange sets, by file name.
const (
	// AuthCapture holds `auth` with the right and with a wrong password
	// (the real password there is ClueCon) and four unrelated commands.
	AuthCapture = "esl-auth-exchange.json"
	// PhoneAPICapture holds the phone API's own commands: the directory
	// password proof and the two voicemail writes, taken on 2026-12-19.
	PhoneAPICapture = "esl-phone-api-exchange.json"
)

// The values the phone-API capture holds literally.
const (
	// CapturedPasswordLength is the length of the directory password the
	// capture measured (its Content-Length): a replayed password must be
	// exactly this long, or the captured framing would lie.
	CapturedPasswordLength = 16
	// The mailbox every captured phone-API command names.
	capturedExtension = "1000"
	capturedDomain    = "pbx.test"
)

// PeerOptions configures a peer before its first connection.
type PeerOptions struct {
	// ESLPassword is the live event-socket password for the captured
	// `auth <PASSWORD>` command.
	ESLPassword string
	// DirectoryPassword fills the captured password reply of
	// `api user_data ... param password`; CapturedPasswordLength long.
	DirectoryPassword string
	// UUID and NilUUID are the live message ids for <UUID> and <NIL-UUID>.
	UUID    string
	NilUUID string
	// Extension and Domain are the live mailbox the capture's literal
	// 1000@pbx.test stands for; both default to the captured values.
	Extension string
	Domain    string
	// Stall accepts a connection and never answers until the test ends.
	Stall bool
	// Greeting replaces the captured greeting.
	Greeting string
	// Planted maps a fully rendered command to a stored reply frame; the
	// test names where that frame comes from.
	Planted map[string]string
	// Refusals names commands the event socket answers with a refusal; a
	// test adds and clears them while the peer serves (a PBX that heals).
	Refusals *Refusals
	// OnCommand runs for every received command a refusal does not
	// answer, before the reply is written: a test models what FreeSWITCH
	// does with a write (it moves the row before it answers +OK).
	OnCommand func(command string)
}

// Refusals is a set of commands the event socket refuses. The answer is
// read from mod_voicemail.c 1.11.1 (voicemail_read_api_function and
// voicemail_delete_api_function print it for an unknown profile) in the
// captured api/response framing; it was never captured.
type Refusals struct {
	mu       sync.Mutex
	commands map[string]struct{}
}

// NewRefusals builds an empty refusal set.
func NewRefusals() *Refusals {
	return &Refusals{commands: map[string]struct{}{}}
}

// Add makes the socket refuse the command (a fully rendered one).
func (r *Refusals) Add(command string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.commands[command] = struct{}{}
}

// Clear heals the socket: nothing is refused any more.
func (r *Refusals) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.commands = map[string]struct{}{}
}

func (r *Refusals) refuses(command string) bool {
	if r == nil {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	_, refused := r.commands[command]
	return refused
}

// RefusalReply is the answer a refused command gets.
const RefusalReply = "-ERR can't find user or profile.\n"

// Peer is a running replay peer. Its fields are read-only once started.
type Peer struct {
	listener net.Listener
	capture  capture
	options  PeerOptions
	// hold is closed with the listener; a stalling connection waits on it.
	hold chan struct{}

	mu       sync.Mutex
	received []string
}

type capture struct {
	greeting string
	// replies maps each captured command (placeholders kept) to its one
	// stored reply frame.
	replies map[string]string
}

type captureDocument struct {
	Greeting  string `json:"greeting"`
	Exchanges []struct {
		Command string   `json:"command"`
		Replies []string `json:"replies"`
	} `json:"exchanges"`
}

func loadCapture(t testing.TB, name string) capture {
	t.Helper()
	raw, err := fs.ReadFile(captures, "testdata/esl/"+name)
	if err != nil {
		t.Fatal(err)
	}
	var document captureDocument
	if err := json.Unmarshal(raw, &document); err != nil {
		t.Fatal(err)
	}
	if document.Greeting == "" || len(document.Exchanges) == 0 {
		t.Fatalf("%s holds no greeting or no exchanges", name)
	}
	loaded := capture{greeting: document.Greeting, replies: make(map[string]string, len(document.Exchanges))}
	for _, item := range document.Exchanges {
		if len(item.Replies) != 1 {
			t.Fatalf("%s: %q holds %d replies, want one", name, item.Command, len(item.Replies))
		}
		loaded.replies[item.Command] = item.Replies[0]
	}
	return loaded
}

// StartPeer serves one capture on a loopback listener for the test's
// lifetime. Every option is applied before the first connection can be
// accepted, so nothing is written while the peer serves.
func StartPeer(t testing.TB, name string, options PeerOptions) *Peer {
	t.Helper()
	if name == PhoneAPICapture && len(options.DirectoryPassword) != CapturedPasswordLength {
		t.Fatalf("the directory password must be %d characters long (the %s Content-Length), got %d",
			CapturedPasswordLength, PhoneAPICapture, len(options.DirectoryPassword))
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if options.Extension == "" {
		options.Extension = capturedExtension
	}
	if options.Domain == "" {
		options.Domain = capturedDomain
	}
	peer := &Peer{
		listener: listener,
		capture:  loadCapture(t, name),
		options:  options,
		hold:     make(chan struct{}),
	}
	go peer.accept()
	t.Cleanup(func() {
		_ = listener.Close()
		close(peer.hold)
	})
	return peer
}

// Address is the host:port the event-socket client dials.
func (p *Peer) Address() string { return p.listener.Addr().String() }

// Heard returns every command every connection carried so far.
func (p *Peer) Heard() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.received...)
}

func (p *Peer) accept() {
	for {
		conn, err := p.listener.Accept()
		if err != nil {
			return
		}
		go p.serve(conn)
	}
}

func (p *Peer) serve(conn net.Conn) {
	defer func() { _ = conn.Close() }()
	greeting := p.options.Greeting
	if greeting == "" {
		greeting = p.capture.greeting
	}
	if _, err := conn.Write([]byte(greeting)); err != nil {
		return
	}
	if p.options.Greeting != "" {
		// A replaced greeting is the whole point of that test; the client
		// hangs up on it.
		return
	}
	reader := bufio.NewReader(conn)
	for {
		line, err := readCommand(reader)
		if err != nil {
			return
		}
		p.record(line)
		if p.options.Stall {
			<-p.hold
			return
		}
		if p.options.Refusals.refuses(line) {
			if _, err := conn.Write(p.wire(APIResponse(RefusalReply))); err != nil {
				return
			}
			continue
		}
		if p.options.OnCommand != nil {
			p.options.OnCommand(line)
		}
		reply, ok := p.answer(line)
		if !ok {
			return
		}
		if _, err := conn.Write(reply); err != nil {
			return
		}
	}
}

// readCommand reads one command line up to its blank line terminator.
func readCommand(reader *bufio.Reader) (string, error) {
	var command strings.Builder
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return "", err
		}
		if line == "\n" || line == "\r\n" {
			return strings.TrimSuffix(command.String(), "\n"), nil
		}
		command.WriteString(line)
	}
}

func (p *Peer) record(command string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.received = append(p.received, command)
}

// answer returns the reply to a received command: the live values go
// back to their placeholders to find the captured exchange, and the
// stored reply is filled in for this test. A command neither planted
// nor captured gets no answer, and the connection closes.
func (p *Peer) answer(command string) ([]byte, bool) {
	if planted, ok := p.options.Planted[command]; ok {
		return p.wire(planted), true
	}
	reply, ok := p.capture.replies[p.captureKey(command)]
	if !ok {
		return nil, false
	}
	return p.wire(p.fill(reply, true)), true
}

// The phone-API capture holds one exchange per command verb, and both
// uuids a write verb was captured with got the same reply. A command of
// the same verb and shape therefore has a captured answer whatever
// mailbox or uuid it names.
var phoneAPICommand = regexp.MustCompile(`^(api (user_data|vm_read|vm_delete) )([^@ ]+)@(\S+)(.*)$`)

// captureKey maps a received command back to its captured form: the
// live mailbox takes the captured one's place, and so does every live
// value for its placeholder; a uuid the capture never held takes the
// placeholder its verb was captured with. Only a live value this peer
// holds is replaced: an empty one would otherwise match between every
// two characters.
func (p *Peer) captureKey(command string) string {
	pairs := make([]string, 0, 8)
	for _, pair := range [][2]string{
		{p.options.ESLPassword, "<PASSWORD>"},
		{p.options.UUID, "<UUID>"},
		{p.options.NilUUID, "<NIL-UUID>"},
		{p.options.Extension + "@" + p.options.Domain, capturedExtension + "@" + capturedDomain},
	} {
		if pair[0] != "" {
			pairs = append(pairs, pair[0], pair[1])
		}
	}
	key := strings.NewReplacer(pairs...).Replace(command)
	match := phoneAPICommand.FindStringSubmatch(key)
	if match == nil {
		return key
	}
	verb, tail := match[2], strings.TrimPrefix(match[5], " ")
	return "api " + verb + " " + capturedExtension + "@" + capturedDomain + " " + p.captureTail(verb, tail)
}

// captureTail maps a command's arguments after the mailbox onto the ones
// the capture holds.
func (p *Peer) captureTail(verb, tail string) string {
	switch verb {
	case "vm_delete":
		return captureUUID(tail, "<UUID>")
	case "vm_read":
		state, uuid, _ := strings.Cut(tail, " ")
		if state == "read" {
			return "read " + captureUUID(uuid, "<NIL-UUID>")
		}
		return "unread " + captureUUID(uuid, "<UUID>")
	}
	return tail
}

// captureUUID keeps a placeholder the live replacement produced and
// gives any other uuid the verb's captured one.
func captureUUID(uuid, placeholder string) string {
	if strings.HasPrefix(uuid, "<") {
		return uuid
	}
	return placeholder
}

// fill replaces the placeholders of a captured wire. <PASSWORD> is the
// event-socket password in a command and the directory password in a
// reply.
func (p *Peer) fill(wire string, reply bool) string {
	password := p.options.ESLPassword
	if reply {
		password = p.options.DirectoryPassword
	}
	return strings.NewReplacer(
		"<PASSWORD>", password,
		"<UUID>", p.options.UUID,
		"<NIL-UUID>", p.options.NilUUID,
	).Replace(wire)
}

// wire completes a stored frame the way FreeSWITCH sends it: an api
// body is followed by a blank line.
func (p *Peer) wire(frame string) []byte {
	if strings.HasPrefix(frame, "Content-Type: api/response") {
		return []byte(frame + "\n\n")
	}
	return []byte(frame)
}

// APIResponse builds an api/response frame around a body, with an
// honest Content-Length, for a test that plants a reply.
func APIResponse(body string) string {
	return fmt.Sprintf("Content-Type: api/response\nContent-Length: %d\n\n%s", len(body), body)
}
