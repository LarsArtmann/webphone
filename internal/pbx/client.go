// Package pbx is the server-side seam for the per-extension phone API:
// voicemail, the extension's own call history and the login password
// proof. It reads FreeSWITCH directly (its event socket, voicemail
// database and CDR file); nothing in this package talks HTTP.
package pbx

import (
	"context"
	"crypto/subtle"
	"errors"
	"os"
	"strings"

	"github.com/larsartmann/go-error-family"
	"github.com/larsartmann/webphone/internal/config/phoneapi"
)

// Sentinel families: an unconfigured phone API cannot serve
// (Infrastructure), and rejected credentials or an unknown message are
// the caller's to fix (Rejection). The sentinels keep their
// errors.New identity.
func init() {
	errorfamily.RegisterClassifications(map[error]errorfamily.Family{
		ErrDisabled:      errorfamily.Infrastructure,
		ErrUnauthorized:  errorfamily.Rejection,
		ErrNoSuchMessage: errorfamily.Rejection,
	})
}

// ErrDisabled is returned when no phone API is configured.
var ErrDisabled = errors.New("phone api not configured")

// ErrUnauthorized is returned when the PBX directory rejected the
// extension/password pair: the server-side proof that the pair is not
// valid.
var ErrUnauthorized = errors.New("the pbx directory rejected the credentials")

// ErrNoSuchMessage is returned when a uuid is not a message of the
// extension's own inbox.
var ErrNoSuchMessage = errors.New("no such message in this mailbox")

// Credentials are the extension's SIP credentials. Only the login proof
// reads the password; every other call keys on the extension alone.
type Credentials struct {
	Extension string
	Password  string
}

// HistoryPage is the call history a seam call returns.
type HistoryPage struct {
	Entries []CDR `json:"entries"`
}

// VoicemailSummary is the mailbox's counts. Saved rides the key `saved`,
// which is how the telephony stack has spelled it since the API was
// born: the shape is pinned by the wire tests.
type VoicemailSummary struct {
	New   int `json:"new"`
	Saved int `json:"saved"`
}

// VoicemailMessage is one row of the mailbox listing, in the key order
// the phone API has always emitted.
type VoicemailMessage struct {
	UUID      string `json:"uuid"`
	Created   int64  `json:"created"`
	Read      bool   `json:"read"`
	CIDName   string `json:"cid_name"`
	CIDNumber string `json:"cid_number"`
	Seconds   int    `json:"seconds"`
	AudioURL  string `json:"audio_url"`
}

// VoicemailPage is the mailbox listing a seam call returns.
type VoicemailPage struct {
	Messages []VoicemailMessage `json:"messages"`
}

// Client is the phone API seam over FreeSWITCH's own state.
type Client struct {
	esl    *ESL
	store  *VoicemailStore
	cdr    CDRReader
	domain string
	fsRoot string
}

// NewClient wires the native sources the config block names. An absent
// block (no phone_api key set) means "disabled": every call returns
// ErrDisabled. A configured block fails closed: an unreadable or empty
// event-socket password file is an error, never a client that cannot
// authenticate.
func NewClient(cfg phoneapi.Config) (*Client, error) {
	if !cfg.Configured() {
		return &Client{}, nil
	}
	password, err := readESLPassword(cfg.ESLPasswordFile)
	if err != nil {
		return nil, err
	}
	store, err := OpenVoicemailStore(cfg.VoicemailDB)
	if err != nil {
		return nil, err
	}
	return &Client{
		esl:    NewESL(cfg.ESLAddress(), password),
		store:  store,
		cdr:    CDRReader{Path: cfg.CDRFile, RecordingsDir: cfg.RecordingsDir, RecordingURLPrefix: cfg.RecordingURLPrefix},
		domain: cfg.Domain,
		fsRoot: cfg.FSRoot,
	}, nil
}

// Enabled reports whether a phone API is wired up. The guard is
// nil-receiver-safe: a nil *Client is a disabled one.
func (c *Client) Enabled() bool { return c != nil && c.esl != nil }

// Close releases the voicemail database handle.
func (c *Client) Close() error {
	if !c.Enabled() {
		return nil
	}
	return c.store.Close()
}

// History returns the extension's recent calls, newest first.
func (c *Client) History(ctx context.Context, creds Credentials, limit int) (HistoryPage, error) {
	if !c.Enabled() {
		return HistoryPage{}, ErrDisabled
	}
	rows, err := c.cdr.History(creds.Extension, limit)
	if err != nil {
		return HistoryPage{}, err
	}
	return HistoryPage{Entries: rows}, nil
}

// VoicemailSummary returns the mailbox's new and saved counts.
func (c *Client) VoicemailSummary(ctx context.Context, creds Credentials) (VoicemailSummary, error) {
	if !c.Enabled() {
		return VoicemailSummary{}, ErrDisabled
	}
	rows, err := c.store.Inbox(ctx, creds.Extension)
	if err != nil {
		return VoicemailSummary{}, err
	}
	return voicemailCounts(rows), nil
}

// VerifyCredentials proves the extension/password pair against the PBX
// directory with one fixed event-socket command. Session creation rides
// this instead of trusting the island's claim that a REGISTER
// succeeded: a forged POST /api/session must not open a tab session
// scoped to someone else's extension. Returns nil on success,
// ErrUnauthorized on bad credentials (and on a malformed extension),
// and a classified error when the directory cannot be asked.
// ErrDisabled means no phone API is configured and the caller decides
// the policy for that mode.
func (c *Client) VerifyCredentials(ctx context.Context, creds Credentials) error {
	if !c.Enabled() {
		return ErrDisabled
	}
	stored, err := c.esl.DirectoryPassword(ctx, creds.Extension, c.domain)
	if err != nil {
		if errorfamily.Code(err) == "pbx.esl.argument" {
			return ErrUnauthorized
		}
		return err
	}
	if stored == "" || subtle.ConstantTimeCompare([]byte(stored), []byte(creds.Password)) != 1 {
		return ErrUnauthorized
	}
	return nil
}

// VoicemailMessages lists the extension's inbox, newest first.
func (c *Client) VoicemailMessages(ctx context.Context, creds Credentials) (VoicemailPage, error) {
	if !c.Enabled() {
		return VoicemailPage{}, ErrDisabled
	}
	rows, err := c.store.Inbox(ctx, creds.Extension)
	if err != nil {
		return VoicemailPage{}, err
	}
	page := VoicemailPage{Messages: []VoicemailMessage{}}
	for _, row := range rows {
		page.Messages = append(page.Messages, VoicemailMessage{
			UUID:      row.UUID,
			Created:   row.Created,
			Read:      row.Read,
			CIDName:   row.CIDName,
			CIDNumber: row.CIDNumber,
			Seconds:   row.Seconds,
			AudioURL:  voicemailAudioURL(creds.Extension, row.UUID),
		})
	}
	return page, nil
}

// DeleteVoicemail removes one message of the extension's own inbox. The
// mailbox check comes first and is the only guard: FreeSWITCH answers
// +OK to a uuid it does not know.
func (c *Client) DeleteVoicemail(ctx context.Context, creds Credentials, uuid string) error {
	if !c.Enabled() {
		return ErrDisabled
	}
	if err := c.requireMessage(ctx, creds, uuid); err != nil {
		return err
	}
	return c.esl.DeleteVoicemail(ctx, creds.Extension, c.domain, uuid)
}

// SetVoicemailRead sets one message's read state on the PBX, the
// mailbox's own truth, which the desk phone's message-waiting indicator
// follows. The desired state is an argument, so a retried request
// re-asserts it instead of toggling past it.
func (c *Client) SetVoicemailRead(ctx context.Context, creds Credentials, uuid string, read bool) error {
	if !c.Enabled() {
		return ErrDisabled
	}
	if err := c.requireMessage(ctx, creds, uuid); err != nil {
		return err
	}
	return c.esl.SetVoicemailRead(ctx, creds.Extension, c.domain, uuid, read)
}

// VoicemailAudioPath resolves a message's recording to the path this
// process reads: ErrNoSuchMessage when the uuid is not in the
// extension's inbox, a rejection when the stored path escapes the
// FreeSWITCH root.
func (c *Client) VoicemailAudioPath(ctx context.Context, creds Credentials, uuid string) (string, error) {
	if !c.Enabled() {
		return "", ErrDisabled
	}
	rows, err := c.store.Inbox(ctx, creds.Extension)
	if err != nil {
		return "", err
	}
	for _, row := range rows {
		if uuid != "" && row.UUID == uuid {
			return resolveAudioPath(row.FilePath, c.fsRoot)
		}
	}
	return "", ErrNoSuchMessage
}

// requireMessage fails with ErrNoSuchMessage unless the uuid is a
// message of the extension's own inbox.
func (c *Client) requireMessage(ctx context.Context, creds Credentials, uuid string) error {
	rows, err := c.store.Inbox(ctx, creds.Extension)
	if err != nil {
		return err
	}
	for _, row := range rows {
		if uuid != "" && row.UUID == uuid {
			return nil
		}
	}
	return ErrNoSuchMessage
}

func voicemailCounts(rows []VoicemailRow) VoicemailSummary {
	var summary VoicemailSummary
	for _, row := range rows {
		if row.Read {
			summary.Saved++
		} else {
			summary.New++
		}
	}
	return summary
}

// voicemailAudioURL is the message's audio URL on the webphone origin:
// root-relative, session-authenticated, no token in the query.
func voicemailAudioURL(extension, uuid string) string {
	return "/phone-api/voicemail/" + extension + "/messages/" + uuid + "/audio"
}

func readESLPassword(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", errorfamily.WrapRejectionf(err, "pbx.esl_password_file", "read the event-socket password file")
	}
	password := strings.TrimSpace(string(raw))
	if password == "" {
		return "", errorfamily.NewRejection("pbx.esl_password_file", "the event-socket password file is empty")
	}
	return password, nil
}
