package pbx

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/larsartmann/go-error-family"
)

// Timeouts and caps of one event-socket command.
const (
	// ESLReadTimeout bounds the directory password proof.
	ESLReadTimeout = 10 * time.Second
	// ESLWriteTimeout bounds a voicemail write (FreeSWITCH rewrites the
	// mailbox and its message-waiting indicator before it answers).
	ESLWriteTimeout = 15 * time.Second
	// eslHeaderCap bounds one frame's header block.
	eslHeaderCap = 64 * 1024
	// eslQuoteCap bounds a wire value quoted in an error or a refusal.
	eslQuoteCap = 200
)

// The argument shapes the three commands interpolate into one line. A
// value that fails is refused before any socket opens: FreeSWITCH's
// vm_read and vm_delete act on a whole mailbox or domain when the uuid
// is missing, and both split their arguments on spaces.
var (
	eslExtensionPattern = regexp.MustCompile(`^[0-9]{2,7}$`)
	eslDomainPattern    = regexp.MustCompile(`^[A-Za-z0-9.-]+$`)
	eslUUIDPattern      = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
)

// RefusalError is the event socket refusing one of the phone API's
// commands with its own answer (a body starting -ERR, -ERROR or
// -USAGE). Reply carries the first 200 characters of that answer.
type RefusalError struct {
	err   error
	Reply string
}

// Error names the refusal.
func (e *RefusalError) Error() string { return e.err.Error() }

// Unwrap exposes the classified error underneath.
func (e *RefusalError) Unwrap() error { return e.err }

// ESL runs the phone API's three fixed event-socket commands: the
// directory password proof and the two voicemail writes. Every command
// opens its own short TCP connection (auth, the command, close), as the
// Python phone API did. No method takes a free-form command.
type ESL struct {
	address  string
	password string
	// readTimeout and writeTimeout bound one command end to end.
	readTimeout  time.Duration
	writeTimeout time.Duration
	// dial opens the connection; the replay tests substitute a peer.
	dial func(ctx context.Context, address string) (net.Conn, error)
}

// NewESL builds the client for the event socket at host:port.
func NewESL(address, password string) *ESL {
	return &ESL{
		address:      address,
		password:     password,
		readTimeout:  ESLReadTimeout,
		writeTimeout: ESLWriteTimeout,
		dial: func(ctx context.Context, address string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "tcp", address)
		},
	}
}

// DirectoryPassword returns the password FreeSWITCH's directory holds
// for the extension: the server-side proof of a login. An empty answer
// means the directory has no such user or password.
func (e *ESL) DirectoryPassword(ctx context.Context, extension, domain string) (string, error) {
	if err := eslReadArguments(extension, domain); err != nil {
		return "", err
	}
	body, err := e.api(ctx, "user_data "+extension+"@"+domain+" param password", e.readTimeout)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(body), nil
}

// SetVoicemailRead marks one message read or unread. FreeSWITCH answers
// +OK whether or not the uuid exists, so the caller must have checked
// that the message is in this mailbox.
func (e *ESL) SetVoicemailRead(ctx context.Context, extension, domain, uuid string, read bool) error {
	if err := eslWriteArguments(extension, domain, uuid); err != nil {
		return err
	}
	state := "unread"
	if read {
		state = "read"
	}
	return e.write(ctx, "vm_read "+extension+"@"+domain+" "+state+" "+uuid)
}

// DeleteVoicemail deletes one message. FreeSWITCH answers +OK whether or
// not the uuid exists, so the caller must have checked that the message
// is in this mailbox.
func (e *ESL) DeleteVoicemail(ctx context.Context, extension, domain, uuid string) error {
	if err := eslWriteArguments(extension, domain, uuid); err != nil {
		return err
	}
	return e.write(ctx, "vm_delete "+extension+"@"+domain+" "+uuid)
}

func (e *ESL) write(ctx context.Context, command string) error {
	body, err := e.api(ctx, command, e.writeTimeout)
	if err != nil {
		return err
	}
	answer := strings.TrimSpace(body)
	switch {
	case strings.HasPrefix(answer, "+OK"):
		return nil
	case eslIsRefusal(answer):
		return &RefusalError{
			err:   errorfamily.NewRejection("pbx.esl.refused", "the event socket refused the command"),
			Reply: eslQuote(answer),
		}
	}
	return eslProtocolf("the event socket answered %q to a write, want +OK", eslQuote(answer))
}

func eslReadArguments(extension, domain string) error {
	if !eslExtensionPattern.MatchString(extension) {
		return eslArgumentError("the extension must be 2 to 7 digits")
	}
	if !eslDomainPattern.MatchString(domain) {
		return eslArgumentError("the directory domain must be letters, digits, dots or hyphens")
	}
	return nil
}

func eslWriteArguments(extension, domain, uuid string) error {
	if err := eslReadArguments(extension, domain); err != nil {
		return err
	}
	if !eslUUIDPattern.MatchString(uuid) {
		return eslArgumentError("the message uuid must be letters, digits, underscores or hyphens, never empty")
	}
	return nil
}

func eslArgumentError(message string) error {
	return errorfamily.NewRejection("pbx.esl.argument", message)
}

// api runs one command: connect, read the auth request, authenticate,
// send `api <command>`, read the api response body.
func (e *ESL) api(ctx context.Context, command string, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	conn, err := e.dial(ctx, e.address)
	if err != nil {
		return "", eslConnectError(err, e.address)
	}
	defer func() { _ = conn.Close() }() //nolint:erraudit // read-side close on defer; nothing left to act on

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline) //nolint:errcheck // a deadline the socket refuses falls back to the context check below
	}
	reader := bufio.NewReaderSize(conn, 4096)

	greeting, err := readFrame(reader)
	if err != nil {
		return "", eslWireError(ctx, err)
	}
	if greeting.contentType != "auth/request" {
		return "", eslProtocolf("the event socket greeted with %q, want auth/request", eslQuote(greeting.contentType))
	}
	auth, err := exchange(reader, conn, "auth "+e.password)
	if err != nil {
		return "", eslWireError(ctx, err)
	}
	if !strings.HasPrefix(auth.replyText, "+OK") {
		return "", errorfamily.NewInfrastructure(
			"pbx.esl.auth",
			"the event socket refused its own password: put the event socket password in the file phone_api.esl_password_file names",
		)
	}
	response, err := exchange(reader, conn, "api "+command)
	if err != nil {
		return "", eslWireError(ctx, err)
	}
	if response.contentType != "api/response" {
		return "", eslProtocolf("the event socket answered %q, want api/response", eslQuote(response.contentType))
	}
	if !response.hasBody {
		return "", eslProtocolf("an api response declared no Content-Length")
	}
	return response.body, nil
}

func exchange(reader *bufio.Reader, conn net.Conn, line string) (eslFrame, error) {
	if _, err := conn.Write([]byte(line + "\n\n")); err != nil {
		return eslFrame{}, err
	}
	return readFrame(reader)
}

// eslFrame is one event-socket frame: a header block and, when a
// Content-Length names it, exactly that many body bytes. The blank line
// FreeSWITCH writes after an api body is framing the client never
// needs: the connection closes after the command.
type eslFrame struct {
	contentType string
	replyText   string
	body        string
	// hasBody reports whether a Content-Length declared a body.
	hasBody bool
}

func readFrame(reader *bufio.Reader) (eslFrame, error) {
	var frame eslFrame
	length := -1
	size := 0
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return eslFrame{}, err
		}
		if line == "\n" || line == "\r\n" {
			break
		}
		size += len(line)
		if size > eslHeaderCap {
			return eslFrame{}, eslProtocolf("an event-socket header exceeded %d bytes", eslHeaderCap)
		}
		name, value, found := strings.Cut(strings.TrimRight(line, "\r\n"), ":")
		if !found {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(name)) {
		case "content-type":
			frame.contentType = strings.TrimSpace(value)
		case "reply-text":
			frame.replyText = strings.TrimSpace(value)
		case "content-length":
			parsed, err := strconv.Atoi(strings.TrimSpace(value))
			if err != nil || parsed < 0 {
				return eslFrame{}, eslProtocolf("an event-socket frame declared Content-Length %q", eslQuote(strings.TrimSpace(value)))
			}
			length = parsed
		}
	}
	if length < 0 {
		return frame, nil
	}
	frame.hasBody = true
	body, err := io.ReadAll(io.LimitReader(reader, int64(length)))
	if err != nil {
		return eslFrame{}, err
	}
	if len(body) != length {
		return eslFrame{}, eslProtocolf("an event-socket body stopped at %d of %d bytes", len(body), length)
	}
	frame.body = string(body)
	return frame, nil
}

func eslIsRefusal(answer string) bool {
	for _, prefix := range []string{"-ERR", "-ERROR", "-USAGE"} {
		if strings.HasPrefix(answer, prefix) {
			return true
		}
	}
	return false
}

func eslConnectError(err error, address string) error {
	if eslTimedOut(err) {
		return errorfamily.NewTransient("pbx.esl.timeout", "the event socket did not accept a connection in time")
	}
	return errorfamily.WrapTransientf(err, "pbx.esl.connect", "connect to the event socket at %s", address)
}

// eslWireError maps a failure after the connection opened. A deadline
// that expired is a timeout; a socket that closed early or a frame of
// the wrong shape is a protocol failure.
func eslWireError(ctx context.Context, err error) error {
	switch {
	case eslTimedOut(err), ctx.Err() != nil:
		return errorfamily.NewTransient("pbx.esl.timeout", "the event socket did not answer in time")
	case errors.Is(err, io.EOF):
		return eslProtocolf("the event socket closed the connection before its answer")
	case errorfamily.Code(err) == "pbx.esl.protocol":
		return err
	}
	return errorfamily.WrapTransientf(err, "pbx.esl.io", "talk to the event socket")
}

func eslTimedOut(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	netErr, ok := errors.AsType[net.Error](err)
	return ok && netErr.Timeout()
}

func eslProtocolf(format string, args ...any) error {
	return errorfamily.Newf(errorfamily.Transient, "pbx.esl.protocol", format, args...)
}

// eslQuote shortens a wire value for an error message or a refusal.
func eslQuote(value string) string {
	runes := []rune(value)
	return string(runes[:min(len(runes), eslQuoteCap)])
}
