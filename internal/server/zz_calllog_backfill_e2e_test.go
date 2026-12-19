package server

// THROWAWAY end-to-end (deleted after its one run, 2026-12-19): the CRM
// repo's scripts/calllog-backfill.py against the real hook, ingest and
// claims, with a stub CRM that journals what it receives.

import (
	"database/sql"
	"encoding/base64"
	"encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	idemtest "github.com/larsartmann/go-idempotency/idemtest"
	_ "modernc.org/sqlite"

	"github.com/larsartmann/webphone/internal/calllog"
	"github.com/larsartmann/webphone/internal/crm"
)

func TestZZCallLogBackfillScriptE2E(t *testing.T) {
	const script = "/home/lars/projects/crm/scripts/calllog-backfill.py"
	if _, err := os.Stat(script); err != nil {
		t.Skip("the backfill script is not on this machine")
	}

	dir := t.TempDir()
	journal := filepath.Join(dir, "ledger.db")
	db, err := sql.Open("sqlite", journal)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	for _, stmt := range []string{
		"create table meta_stream_log (seq integer primary key, collection text, stream_id text, event_id text, value text)",
		"create table meta_map (collection text, key text, value text, primary key (collection, key))",
		"insert into meta_map values ('system_checkpoints', 'projections', '{\"eventId\":\"e0\",\"processedAt\":\"2026-12-19T00:00:00Z\"}')",
		"insert into meta_stream_log values (1, 'events', 'Contact:01M', 'e0', '{\"id\":\"e0\",\"type\":\"contact.created\"}')",
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}

	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/contacts/by-phone":
			w.Header().Set("Content-Type", "application/json")
			t.Logf("stub CRM lookup number=%q", r.URL.Query().Get("number"))
			if strings.Contains(r.URL.Query().Get("number"), "151") {
				_, _ = w.Write([]byte(`{"results":[{"id":"01M","first_name":"Ada","last_name":"Lovelace","email":"ada@example.com"}]}`))
			} else {
				_, _ = w.Write([]byte(`{"results":[]}`))
			}
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/calls"):
			body, _ := io.ReadAll(r.Body)
			var call map[string]any
			if err := json.Unmarshal(body, &call); err != nil || call["source"] != "calllog" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			var seq int
			if err := db.QueryRow("select ifnull(max(seq), 0) + 1 from meta_stream_log").Scan(&seq); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			eventID := "e" + strconv.Itoa(seq)
			value, _ := json.Marshal(map[string]any{
				"id": eventID, "type": "contact.call_logged", "stream_id": "01M", "stream_type": "Contact",
				"payload": base64.StdEncoding.EncodeToString(body),
			})
			if _, err := db.Exec("insert into meta_stream_log values (?, 'events', 'Contact:01M', ?, ?)", seq, eventID, string(value)); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			checkpoint, _ := json.Marshal(map[string]string{"eventId": eventID, "processedAt": "2026-12-19T00:00:00Z"})
			if _, err := db.Exec("update meta_map set value = ? where collection = 'system_checkpoints' and key = 'projections'", string(checkpoint)); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(stub.Close)

	client, err := crm.NewClient(stub.URL, "crm-token", "")
	if err != nil {
		t.Fatalf("crm client: %v", err)
	}
	resolver := crm.NewResolver(client, "", nil)

	token := filepath.Join(dir, "token")
	if err := os.WriteFile(token, []byte("phone-token\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	rows := filepath.Join(dir, "rows.txt")
	listing := strings.Join([]string{
		"Row: 0 _id=5, number=+49 151 0000-01, type=1, date=1732759020000, duration=60",
		"Row: 1 _id=6, number=+49 151 0000-02, type=2, date=1732759030000, duration=0",
		"Row: 2 _id=7, number=+49 151 0000-03, type=3, date=1732759040000, duration=0",
		"Row: 3 _id=8, number=+30 210 0000-04, type=1, date=1732759050000, duration=12",
		"Row: 4 _id=9, number=voicemail, type=4, date=1732759060000, duration=0",
		"Row: 5 _id=10, number=+30 210 0000-05, type=1, date=1732759070000, duration=7",
		"",
	}, "\n")
	if err := os.WriteFile(rows, []byte(listing), 0o600); err != nil {
		t.Fatal(err)
	}

	server := newTestServerWithPhoneAPI(t, "", func(d *Deps) {
		d.CRM = resolver
		d.CallLog = calllog.New(calllog.Options{
			Device: "edge60",
			Token:  "phone-token",
			CRM:    resolver,
			Claims: idemtest.NewStore(),
		})
	})

	run := func(args ...string) (string, int) {
		t.Helper()
		cmd := exec.Command("python3", append([]string{script,
			"--url", server.URL + "/hooks/calllog",
			"--device", "edge60",
			"--token-file", token,
			"--db", journal,
			"--ledger", filepath.Join(dir, "ledger.jsonl"),
			"--rows-file", rows,
			"--page", "4",
			"--pace", "0",
			"--lag-wait", "5",
		}, args...)...)
		out, err := cmd.CombinedOutput()
		code := 0
		if exit, ok := err.(*exec.ExitError); ok {
			code = exit.ExitCode()
		} else if err != nil {
			t.Fatalf("run the script: %v", err)
		}
		return string(out), code
	}

	out, code := run("plan")
	t.Logf("plan exit %d:\n%s", code, out)
	if code != 0 || !strings.Contains(out, "logged 3 skipped 0 unmatched 2") {
		t.Fatalf("plan: exit %d, output:\n%s", code, out)
	}
	if n := journalCount(t, db); n != 0 {
		t.Fatalf("a dry run journaled %d call(s)", n)
	}

	out, code = run("execute", "--yes")
	t.Logf("execute exit %d:\n%s", code, out)
	if code != 0 || !strings.Contains(out, "the journal holds 3 inside that window") {
		t.Fatalf("execute: exit %d, output:\n%s", code, out)
	}

	out, code = run("execute", "--yes")
	t.Logf("resend exit %d:\n%s", code, out)
	if code != 0 || !strings.Contains(out, "logged 0 skipped 4") || journalCount(t, db) != 3 {
		t.Fatalf("resend: exit %d, output:\n%s", code, out)
	}

	var value string
	if err := db.QueryRow("select value from meta_stream_log where seq = 2").Scan(&value); err != nil {
		t.Fatal(err)
	}
	var env struct {
		Payload string `json:"payload"`
	}
	if err := json.Unmarshal([]byte(value), &env); err != nil {
		t.Fatal(err)
	}
	raw, err := base64.StdEncoding.DecodeString(env.Payload)
	if err != nil {
		t.Fatal(err)
	}
	var payload struct {
		Source    string `json:"source"`
		SourceRef string `json:"source_ref"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Source != "calllog" || payload.SourceRef != "edge60:5:1732759020000" {
		t.Fatalf("provenance on the wire: source %q ref %q", payload.Source, payload.SourceRef)
	}
}

func journalCount(t *testing.T, db *sql.DB) int {
	t.Helper()
	var n int
	if err := db.QueryRow("select count(*) from meta_stream_log where seq > 1").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
