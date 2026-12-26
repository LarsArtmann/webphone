package pbx

import (
	"encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/larsartmann/go-error-family"
	errorfamilytest "github.com/larsartmann/go-error-family/errorfamilytest"
	"github.com/larsartmann/webphone/internal/config/phoneapi"
	"github.com/larsartmann/webphone/internal/pbx/pbxtest"
)

var creds = Credentials{Extension: "1000", Password: capturedPassword}

func TestDisabledClientReturnsErrDisabled(t *testing.T) {
	client, err := NewClient(phoneapi.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if client.Enabled() {
		t.Fatal("an absent phone_api block must mean disabled")
	}
	ctx := t.Context()
	if _, err := client.History(ctx, creds, 30); !errors.Is(err, ErrDisabled) {
		t.Errorf("History: %v", err)
	}
	if _, err := client.VoicemailSummary(ctx, creds); !errors.Is(err, ErrDisabled) {
		t.Errorf("VoicemailSummary: %v", err)
	}
	if _, err := client.VoicemailMessages(ctx, creds); !errors.Is(err, ErrDisabled) {
		t.Errorf("VoicemailMessages: %v", err)
	}
	if err := client.DeleteVoicemail(ctx, creds, "uuid-1"); !errors.Is(err, ErrDisabled) {
		t.Errorf("DeleteVoicemail: %v", err)
	}
	if err := client.SetVoicemailRead(ctx, creds, "uuid-1", true); !errors.Is(err, ErrDisabled) {
		t.Errorf("SetVoicemailRead: %v", err)
	}
	if err := client.VerifyCredentials(ctx, creds); !errors.Is(err, ErrDisabled) {
		t.Errorf("VerifyCredentials: %v", err)
	}
	if _, err := client.VoicemailAudioPath(ctx, creds, "uuid-1"); !errors.Is(err, ErrDisabled) {
		t.Errorf("VoicemailAudioPath: %v", err)
	}
}

// The Enabled guard is nil-receiver-safe, so a nil *Client (a Deps
// field nobody wired) answers ErrDisabled instead of panicking.
func TestNilClientReturnsErrDisabled(t *testing.T) {
	var client *Client
	if client.Enabled() {
		t.Fatal("a nil client must read as disabled")
	}
	if _, err := client.History(t.Context(), creds, 30); !errors.Is(err, ErrDisabled) {
		t.Fatalf("got %v, want ErrDisabled", err)
	}
}

func TestAConfiguredBlockFailsClosedOnAnUnusablePasswordFile(t *testing.T) {
	cfg := phoneapi.Config{
		ESLHost:         "127.0.0.1",
		ESLPort:         8021,
		ESLPasswordFile: filepath.Join(t.TempDir(), "missing"),
		Domain:          "pbx.test",
		VoicemailDB:     "/nowhere/voicemail_default.db",
		CDRFile:         "/nowhere/Master.csv",
	}
	client, err := NewClient(cfg)
	if err == nil || client != nil {
		t.Fatalf("a missing password file must fail the wiring, got client %v, err %v", client, err)
	}
	errorfamilytest.AssertCode(t, err, "pbx.esl_password_file")

	empty := filepath.Join(t.TempDir(), "empty")
	if err := os.WriteFile(empty, []byte("  \n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg.ESLPasswordFile = empty
	_, err = NewClient(cfg)
	if err == nil {
		t.Fatal("an empty password file must fail the wiring")
	}
	errorfamilytest.AssertCode(t, err, "pbx.esl_password_file")
}

func TestVerifyCredentialsComparesTheDirectoryPassword(t *testing.T) {
	r := newRig(t)
	ctx := t.Context()

	if err := r.client.VerifyCredentials(ctx, Credentials{Extension: "1000", Password: capturedPassword}); err != nil {
		t.Fatalf("the directory password must verify: %v", err)
	}
	for name, wrong := range map[string]Credentials{
		"wrong password":      {Extension: "1000", Password: "not the password"},
		"empty password":      {Extension: "1000", Password: ""},
		"malformed extension": {Extension: "1000x", Password: capturedPassword},
	} {
		t.Run(name, func(t *testing.T) {
			err := r.client.VerifyCredentials(ctx, wrong)
			if !errors.Is(err, ErrUnauthorized) {
				t.Fatalf("got %v, want ErrUnauthorized", err)
			}
			errorfamilytest.AssertFamily(t, err, errorfamily.Rejection)
		})
	}
}

func TestVoicemailSummaryCountsOnlyTheInbox(t *testing.T) {
	seeds := append(standardSeeds(), pbxtest.Seed{
		Extension: "1000", UUID: "33333333-3333-3333-3333-333333333333", Folder: "saved", Created: 1, Read: true,
	})
	r := newRig(t, seeds...)

	summary, err := r.client.VoicemailSummary(t.Context(), creds)
	if err != nil {
		t.Fatal(err)
	}
	if summary.New != 1 || summary.Saved != 1 {
		t.Errorf("summary: got %+v, want one new and one saved (other folders and mailboxes are invisible)", summary)
	}
}

func TestVoicemailMessagesListsNewestFirstWithSessionAudioURLs(t *testing.T) {
	r := newRig(t, standardSeeds()...)

	page, err := r.client.VoicemailMessages(t.Context(), creds)
	if err != nil {
		t.Fatal(err)
	}
	wantUUIDs := []string{seededUUID, "0d1c2b3a-4455-4666-8777-9888aabbccdd"}
	if got := []string{page.Messages[0].UUID, page.Messages[1].UUID}; !slices.Equal(got, wantUUIDs) {
		t.Fatalf("order: got %q, want %q", got, wantUUIDs)
	}
	newest := page.Messages[0]
	wantURL := "/phone-api/voicemail/1000/messages/" + seededUUID + "/audio"
	if newest.AudioURL != wantURL {
		t.Errorf("audio_url: got %q, want %q (no token in the query)", newest.AudioURL, wantURL)
	}
	if newest.Read || !page.Messages[1].Read || newest.Seconds != 12 || newest.CIDName != "Alice Example" {
		t.Errorf("rows decoded %+v", page.Messages)
	}
}

func TestAnEmptyMailboxIsAnEmptyArrayNeverNull(t *testing.T) {
	r := newRig(t)

	page, err := r.client.VoicemailMessages(t.Context(), Credentials{Extension: "1999"})
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(page)
	if err != nil {
		t.Fatal(err)
	}
	if string(encoded) != `{"messages":[]}` {
		t.Errorf("wire: got %s, want {\"messages\":[]}", encoded)
	}
}

var wireKeyPattern = regexp.MustCompile(`"([a-z_]+)"\s*:`)

// TestTheListingKeepsTheWireShape pins the listing to the JSON the
// Python phone API served (testdata/phone_api_voicemail.json): the same
// keys in the same order, and no token on the audio URL.
func TestTheListingKeepsTheWireShape(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "phone_api_voicemail.json"))
	if err != nil {
		t.Fatal(err)
	}
	r := newRig(t, standardSeeds()...)

	page, err := r.client.VoicemailMessages(t.Context(), creds)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(page)
	if err != nil {
		t.Fatal(err)
	}
	fixtureText := string(raw)
	firstRow := fixtureText[strings.Index(fixtureText, `"uuid": "be3f1c9a`):]
	firstRow = firstRow[:strings.Index(firstRow, "}")+1]
	want := keys(wireKeyPattern.FindAllStringSubmatch(firstRow, -1))
	got := keys(wireKeyPattern.FindAllStringSubmatch(string(encoded), -1))[1 : 1+len(want)]
	if !slices.Equal(got, want) {
		t.Errorf("key order: got %v, want %v", got, want)
	}
	if !strings.Contains(string(encoded), `"audio_url":"/phone-api/voicemail/1000/messages/`+seededUUID+`/audio"}`) {
		t.Errorf("the audio URL must be the session-authenticated route without a token: %s", encoded)
	}
}

func keys(matches [][]string) []string {
	out := make([]string, 0, len(matches))
	for _, match := range matches {
		out = append(out, match[1])
	}
	return out
}

func TestWritesRequireTheMessageInTheMailbox(t *testing.T) {
	r := newRig(t, standardSeeds()...)
	ctx := t.Context()

	err := r.client.DeleteVoicemail(ctx, creds, "22222222-2222-2222-2222-222222222222")
	if !errors.Is(err, ErrNoSuchMessage) {
		t.Fatalf("a uuid of another mailbox: got %v, want ErrNoSuchMessage", err)
	}
	err = r.client.SetVoicemailRead(ctx, creds, "", true)
	if !errors.Is(err, ErrNoSuchMessage) {
		t.Fatalf("an empty uuid: got %v, want ErrNoSuchMessage", err)
	}
	if heard := r.peer.Heard(); len(heard) != 0 {
		t.Fatalf("a refused write reached the socket: %q", heard)
	}
}

func TestDeleteAndMarkUnreadReachTheSocketAfterTheMailboxCheck(t *testing.T) {
	// The capture holds the mark-unread and the delete of a real uuid;
	// both are the writes the suite took on the wire.
	r := newRig(t, standardSeeds()...)
	ctx := t.Context()

	if err := r.client.SetVoicemailRead(ctx, creds, seededUUID, false); err != nil {
		t.Fatalf("mark unread: %v", err)
	}
	if err := r.client.DeleteVoicemail(ctx, creds, seededUUID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	want := []string{
		"auth " + capturedESLSecret,
		"api vm_read 1000@pbx.test unread " + seededUUID,
		"auth " + capturedESLSecret,
		"api vm_delete 1000@pbx.test " + seededUUID,
	}
	if heard := r.peer.Heard(); !slices.Equal(heard, want) {
		t.Errorf("the socket carried %q, want %q", heard, want)
	}
}

func TestVoicemailAudioPathMapsTheFreeSWITCHRoot(t *testing.T) {
	r := newRig(t, standardSeeds()...)

	path, err := r.client.VoicemailAudioPath(t.Context(), creds, seededUUID)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(r.dir, "storage", "voicemail", "default", "pbx.test", "1000", seededUUID+".wav")
	if path != want {
		t.Errorf("audio path: got %q, want %q", path, want)
	}
	if _, err := r.client.VoicemailAudioPath(t.Context(), creds, "22222222-2222-2222-2222-222222222222"); !errors.Is(err, ErrNoSuchMessage) {
		t.Errorf("another mailbox's uuid: got %v, want ErrNoSuchMessage", err)
	}
}

func TestAMissingVoicemailDatabaseIsAnInfrastructureError(t *testing.T) {
	r := newRig(t)
	if err := os.Remove(filepath.Join(r.dir, "voicemail_default.db")); err != nil {
		t.Fatal(err)
	}

	_, err := r.client.VoicemailSummary(t.Context(), creds)
	if err == nil {
		t.Fatal("a missing database must fail")
	}
	errorfamilytest.AssertFamily(t, err, errorfamily.Infrastructure)
	errorfamilytest.AssertCode(t, err, "pbx.voicemail_db.missing")
	if !strings.Contains(err.Error(), "phone_api.voicemail_db") {
		t.Errorf("the error must name the key to check: %v", err)
	}
}

func TestHistoryReadsTheCallRecordsOfTheExtension(t *testing.T) {
	r := newRig(t)
	lines := []string{
		cdr13Line("2026-12-18 10:00:00", "1000", "1002", "uuid-a"),
		cdr13Line("2026-12-18 11:00:00", "1002", "1000", "uuid-b"),
		cdr13Line("2026-12-18 09:00:00", "1000", "3000", "uuid-c"),
	}
	if err := os.WriteFile(r.cdr, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	page, err := r.client.History(t.Context(), creds, 30)
	if err != nil {
		t.Fatal(err)
	}
	if got := []string{page.Entries[0].UUID, page.Entries[1].UUID}; !slices.Equal(got, []string{"uuid-a", "uuid-c"}) {
		t.Errorf("history: got %q, want the extension's own calls newest first", got)
	}
}

func TestALimitIsClamped(t *testing.T) {
	r := newRig(t)
	lines := make([]string, 0, 600)
	for i := range 600 {
		lines = append(lines, cdr13Line("2026-12-18 10:00:00", "1000", "1002", "uuid-"+strconv.Itoa(i)))
	}
	if err := os.WriteFile(r.cdr, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	page, err := r.client.History(t.Context(), creds, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Entries) != 1 {
		t.Errorf("limit 0: got %d rows, want 1", len(page.Entries))
	}
	page, err = r.client.History(t.Context(), creds, 100000)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Entries) != HistoryLimitMax {
		t.Errorf("a huge limit: got %d rows, want %d", len(page.Entries), HistoryLimitMax)
	}
}
