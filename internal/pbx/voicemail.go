package pbx

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"time"

	// Registers the "sqlite" driver the voicemail store reads through.
	_ "modernc.org/sqlite"

	"github.com/larsartmann/go-error-family"
)

// voicemailQueryTimeout bounds one voicemail read: a database FreeSWITCH
// holds locked answers SQLITE_BUSY until the busy timeout, and a caller
// waits no longer than this.
const voicemailQueryTimeout = 5 * time.Second

// VoicemailStore reads FreeSWITCH's voicemail database, read-only: the
// mailbox lists and counts behind the phone API. FreeSWITCH keeps
// owning every row and every recording; nothing in this store writes.
type VoicemailStore struct {
	path string
	db   *sql.DB
}

// VoicemailRow is one inbox message as the voicemail database stores it.
type VoicemailRow struct {
	Created   int64
	Read      bool
	UUID      string
	CIDName   string
	CIDNumber string
	// FilePath is FreeSWITCH's own view of the recording path
	// (/var/lib/freeswitch/...), not the path this process reads.
	FilePath string
	Seconds  int
}

// OpenVoicemailStore opens the database at `path` read-only. The file
// is not touched here; a database FreeSWITCH has not written yet is
// reported by the first read with ErrVoicemailDBMissing.
func OpenVoicemailStore(path string) (*VoicemailStore, error) {
	dsn := url.URL{
		Scheme:   "file",
		Path:     path,
		RawQuery: "mode=ro&_pragma=busy_timeout(5000)",
	}
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, errorfamily.WrapInfrastructuref(err, "pbx.voicemail_db.open", "open the voicemail database read-only")
	}
	return &VoicemailStore{path: path, db: db}, nil
}

// Close releases the database handle.
func (s *VoicemailStore) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

// Inbox lists the extension's inbox messages, newest first: the same
// rows and order the Python phone API read. An empty mailbox is an
// empty slice, never nil.
func (s *VoicemailStore) Inbox(ctx context.Context, extension string) ([]VoicemailRow, error) {
	if err := s.present(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, voicemailQueryTimeout)
	defer cancel()

	rows, err := s.db.QueryContext(ctx, `
		select created_epoch, read_epoch, uuid, cid_name, cid_number,
			file_path, message_len, read_flags
		from voicemail_msgs
		where username = ? and lower(in_folder) = 'inbox'
		order by created_epoch desc`, extension)
	if err != nil {
		return nil, wrapVoicemailRead(err)
	}
	defer func() { _ = rows.Close() }() //nolint:erraudit // read-side close on defer; nothing left to act on

	messages := []VoicemailRow{}
	var readFlags string
	for rows.Next() {
		var row VoicemailRow
		var readEpoch int64
		if err := rows.Scan(&row.Created, &readEpoch, &row.UUID, &row.CIDName, &row.CIDNumber, &row.FilePath, &row.Seconds, &readFlags); err != nil {
			return nil, wrapVoicemailRead(err)
		}
		row.Read = readEpoch != 0
		messages = append(messages, row)
	}
	if err := rows.Err(); err != nil {
		return nil, wrapVoicemailRead(err)
	}
	return messages, nil
}

// Ping proves the database answers the cheapest query, for a health
// probe: a missing database and a locked or unreadable one both fail.
func (s *VoicemailStore) Ping(ctx context.Context) error {
	if err := s.present(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, voicemailQueryTimeout)
	defer cancel()

	var one int
	// An empty table answers sql.ErrNoRows: the database is readable, the
	// probe is green.
	err := s.db.QueryRowContext(ctx, "select 1 from voicemail_msgs limit 1").Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	return wrapVoicemailRead(err)
}

func (s *VoicemailStore) present() error {
	if _, err := os.Stat(s.path); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return errorfamily.NewInfrastructure("pbx.voicemail_db.missing",
				fmt.Sprintf("the voicemail database %q is not present yet: FreeSWITCH writes it on its first voicemail write, or phone_api.voicemail_db points elsewhere", s.path))
		}
		return errorfamily.WrapInfrastructuref(err, "pbx.voicemail_db.stat", "stat the voicemail database")
	}
	return nil
}

func wrapVoicemailRead(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return errorfamily.WrapTransientf(err, "pbx.voicemail_db.timeout", "the voicemail database did not answer in time")
	}
	return errorfamily.WrapInfrastructuref(err, "pbx.voicemail_db.read", "read the voicemail database")
}
