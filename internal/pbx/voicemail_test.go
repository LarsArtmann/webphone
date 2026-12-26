package pbx

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/larsartmann/go-error-family"
	errorfamilytest "github.com/larsartmann/go-error-family/errorfamilytest"
	"github.com/larsartmann/webphone/internal/pbx/pbxtest"
)

func openStore(t *testing.T, seeds ...pbxtest.Seed) *VoicemailStore {
	t.Helper()
	path := filepath.Join(t.TempDir(), "voicemail_default.db")
	pbxtest.WriteVoicemailDB(t, path, seeds...)
	store, err := OpenVoicemailStore(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store
}

func TestInboxListsNewestFirstAndOnlyTheInbox(t *testing.T) {
	store := openStore(t, append(standardSeeds(), pbxtest.Seed{
		Extension: "1000", UUID: "33333333-3333-3333-3333-333333333333", Folder: "saved", Created: 9999, Read: true,
	})...)

	rows, err := store.Inbox(t.Context(), "1000")
	if err != nil {
		t.Fatal(err)
	}
	got := make([]string, 0, len(rows))
	for _, row := range rows {
		got = append(got, row.UUID)
	}
	want := []string{seededUUID, "0d1c2b3a-4455-4666-8777-9888aabbccdd"}
	if !slices.Equal(got, want) {
		t.Fatalf("inbox: got %q, want %q", got, want)
	}
	newest := rows[0]
	if newest.Read || newest.Seconds != 12 || newest.CIDName != "Alice Example" || newest.CIDNumber != "+441632960961" {
		t.Errorf("row decoded %+v", newest)
	}
	if newest.FilePath != FreeSWITCHRoot+"/storage/voicemail/default/pbx.test/1000/"+seededUUID+".wav" {
		t.Errorf("file_path is FreeSWITCH's own view: got %q", newest.FilePath)
	}
	if !rows[1].Read {
		t.Errorf("a set read_epoch must read as read: %+v", rows[1])
	}
}

func TestAnEmptyInboxIsAnEmptySlice(t *testing.T) {
	store := openStore(t, standardSeeds()...)

	rows, err := store.Inbox(t.Context(), "1999")
	if err != nil {
		t.Fatal(err)
	}
	if rows == nil || len(rows) != 0 {
		t.Errorf("inbox: got %#v, want an empty, non-nil slice", rows)
	}
}

func TestAMissingDatabaseIsReportedByEveryRead(t *testing.T) {
	store, err := OpenVoicemailStore(filepath.Join(t.TempDir(), "nowhere", "voicemail_default.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })

	_, err = store.Inbox(t.Context(), "1000")
	if err == nil {
		t.Fatal("a missing database must fail")
	}
	errorfamilytest.AssertFamily(t, err, errorfamily.Infrastructure)
	errorfamilytest.AssertCode(t, err, "pbx.voicemail_db.missing")
	if err := store.Ping(t.Context()); err == nil || errorfamily.Code(err) != "pbx.voicemail_db.missing" {
		t.Errorf("Ping on a missing database: got %v", err)
	}
}

func TestPingAnswersOnAPresentDatabase(t *testing.T) {
	store := openStore(t)
	if err := store.Ping(t.Context()); err != nil {
		t.Fatalf("Ping: %v", err)
	}
}

// TestTheStoreReadsAFileItCannotWrite proves the read-only open: the
// database is stripped of every write permission, as it is on the
// stack's read-only bind, and the listing still answers. The file's
// bytes are compared afterwards: nothing was written.
func TestTheStoreReadsAFileItCannotWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "voicemail_default.db")
	pbxtest.WriteVoicemailDB(t, path, standardSeeds()...)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o400); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o600) })
	store, err := OpenVoicemailStore(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })

	rows, err := store.Inbox(t.Context(), "1000")
	if err != nil {
		t.Fatalf("a read-only database must still answer reads: %v", err)
	}
	if len(rows) != 2 {
		t.Errorf("inbox: got %d rows, want 2", len(rows))
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Error("the voicemail database changed under a read-only open")
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Name() != "voicemail_default.db" {
			t.Errorf("the read-only open created %q next to the database", entry.Name())
		}
	}
}
