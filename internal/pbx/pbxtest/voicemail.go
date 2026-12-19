package pbxtest

import (
	"database/sql"
	"testing"

	// Registers the "sqlite" driver the voicemail database is written with.
	_ "modernc.org/sqlite"
)

// voicemailSchema is mod_voicemail's messages table, read from the
// pinned FreeSWITCH 1.11.1 source (mod_voicemail.c).
const voicemailSchema = `create table voicemail_msgs (
	created_epoch INTEGER,
	read_epoch INTEGER,
	username VARCHAR(255),
	domain VARCHAR(255),
	uuid VARCHAR(255),
	cid_name VARCHAR(255),
	cid_number VARCHAR(255),
	in_folder VARCHAR(255),
	file_path VARCHAR(255),
	message_len INTEGER,
	flags VARCHAR(255),
	read_flags VARCHAR(255),
	forwarded_by VARCHAR(255)
)`

// Seed is one message a test's voicemail database holds.
type Seed struct {
	Extension string
	UUID      string
	// Folder defaults to the inbox.
	Folder string
	Name   string
	Number string
	// Path is FreeSWITCH's own view of the recording path.
	Path    string
	Created int64
	Read    bool
	Seconds int
}

// WriteVoicemailDB creates a voicemail database in FreeSWITCH's shape
// under the domain pbx.test and seeds it.
func WriteVoicemailDB(t testing.TB, path string, seeds ...Seed) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if _, err := db.Exec(voicemailSchema); err != nil {
		t.Fatal(err)
	}
	for _, seed := range seeds {
		folder := seed.Folder
		if folder == "" {
			folder = "inbox"
		}
		var readEpoch int64
		if seed.Read {
			readEpoch = seed.Created + 60
		}
		if _, err := db.Exec(`insert into voicemail_msgs
			(created_epoch, read_epoch, username, domain, uuid, cid_name, cid_number, in_folder, file_path, message_len, flags, read_flags, forwarded_by)
			values (?, ?, ?, 'pbx.test', ?, ?, ?, ?, ?, ?, '', '', '')`,
			seed.Created, readEpoch, seed.Extension, seed.UUID, seed.Name, seed.Number, folder, seed.Path, seed.Seconds); err != nil {
			t.Fatal(err)
		}
	}
}
