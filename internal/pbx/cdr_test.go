package pbx

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func writeCDR(t *testing.T, lines ...string) CDRReader {
	t.Helper()
	path := filepath.Join(t.TempDir(), "Master.csv")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return CDRReader{Path: path}
}

// cdr13Line is one row of mod_cdr_csv's "default" template: 13 quoted
// fields in the template's column order, with the template's own comma
// and space before the accountcode.
func cdr13Line(start, caller, destination, uuid string) string {
	fields := []string{"Caller", caller, destination, "default", start, "", start, "6", "0", "NO_ANSWER", uuid, ""}
	return `"` + strings.Join(fields, `","`) + `", "` + caller + `"`
}

// cdr18Line is one row of the compiled-in fallback: 18 quoted fields in
// its column order, the line terminated with a semicolon.
func cdr18Line(start, caller, destination, accountcode, uuid string) string {
	fields := []string{
		accountcode, caller, destination, "default", "Caller <" + caller + ">", "sofia/internal/" + caller,
		"sofia/internal/" + destination, "bridge", "sofia/internal/" + destination,
		start, start, start, "30", "27", "NORMAL_CLEARING", "DOCUMENTATION", uuid, "",
	}
	return `"` + strings.Join(fields, `","`) + `";`
}

func uuids(rows []CDR) []string {
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.UUID)
	}
	return out
}

func TestHistoryReadsBothTemplates(t *testing.T) {
	reader := writeCDR(t,
		cdr13Line("2026-12-18 10:00:00", "1001", "1002", "uuid-13"),
		cdr18Line("2026-12-18 11:00:00", "1001", "1003", "1001", "uuid-18"),
	)

	rows, err := reader.History("1001", 50)
	if err != nil {
		t.Fatal(err)
	}
	if got := uuids(rows); !slices.Equal(got, []string{"uuid-18", "uuid-13"}) {
		t.Fatalf("history: got %q", got)
	}
	fallback := rows[0]
	if fallback.CallerIDNumber != "1001" || fallback.DestinationNumber != "1003" || fallback.Context != "default" ||
		fallback.Start != "2026-12-18 11:00:00" || fallback.Duration != 30 || fallback.Billsec != 27 ||
		fallback.HangupCause != "NORMAL_CLEARING" || fallback.Accountcode != "1001" || fallback.Recording != "" {
		t.Errorf("the fallback row decoded %+v", fallback)
	}
	if rows[1].Answer != "" || rows[1].End != "2026-12-18 10:00:00" || rows[1].CallerIDName != "Caller" {
		t.Errorf("the default-template row decoded %+v", rows[1])
	}
}

func TestHistoryServesOnlyTheExtensionAndSkipsBadRows(t *testing.T) {
	reader := writeCDR(t,
		cdr13Line("2026-12-18 10:00:00", "1002", "1001", "uuid-other"),
		cdr13Line("2026-12-18 10:01:00", "1001", "1002", "uuid-keep"),
		`"a","b","c","d","e","f","g","h","i"`,
		`"a","b","c","d","e","f","g","h","i","j","k","l","m","n"`,
	)

	rows, err := reader.History("1001", 50)
	if err != nil {
		t.Fatal(err)
	}
	if got := uuids(rows); !slices.Equal(got, []string{"uuid-keep"}) {
		t.Errorf("history: got %q, want only the extension's own well-formed row", got)
	}
}

func TestEqualStartsKeepTheLaterRowFirst(t *testing.T) {
	reader := writeCDR(t,
		cdr13Line("2026-12-18 10:00:00", "1001", "1002", "uuid-first"),
		cdr13Line("2026-12-18 10:00:00", "1001", "1002", "uuid-second"),
		cdr13Line("2026-12-18 09:00:00", "1001", "1002", "uuid-old"),
	)

	rows, err := reader.History("1001", 50)
	if err != nil {
		t.Fatal(err)
	}
	if got := uuids(rows); !slices.Equal(got, []string{"uuid-second", "uuid-first", "uuid-old"}) {
		t.Errorf("order: got %q", got)
	}
}

func TestAMissingFileIsAnEmptyHistory(t *testing.T) {
	reader := CDRReader{Path: filepath.Join(t.TempDir(), "Master.csv")}

	rows, err := reader.History("1001", 50)
	if err != nil {
		t.Fatal(err)
	}
	if rows == nil || len(rows) != 0 {
		t.Errorf("history: got %#v, want an empty, non-nil slice", rows)
	}
}

func TestARecordingLinkNeedsARegularFileInTheDirectory(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "uuid-a_1002.wav")
	if err := os.WriteFile(real, []byte("RIFF"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, filepath.Join(dir, "uuid-b_1002.wav")); err != nil {
		t.Fatal(err)
	}
	reader := writeCDR(t,
		cdr13Line("2026-12-18 10:00:00", "1001", "1002", "uuid-a"),
		cdr13Line("2026-12-18 10:01:00", "1001", "1002", "uuid-b"),
		cdr13Line("2026-12-18 10:02:00", "1001", "1002", "uuid-c"),
	)
	reader.RecordingsDir = dir
	reader.RecordingURLPrefix = "/recordings/"

	rows, err := reader.History("1001", 50)
	if err != nil {
		t.Fatal(err)
	}
	links := map[string]string{}
	for _, row := range rows {
		links[row.UUID] = row.Recording
	}
	want := map[string]string{"uuid-a": "/recordings/uuid-a_1002.wav", "uuid-b": "", "uuid-c": ""}
	if !mapsEqual(links, want) {
		t.Errorf("recording links: got %q, want %q", links, want)
	}

	reader.RecordingsDir = ""
	rows, err = reader.History("1001", 50)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row.Recording != "" {
			t.Errorf("no recordings directory configured, yet %+v carries a link", row)
		}
	}
}

func mapsEqual(got, want map[string]string) bool {
	if len(got) != len(want) {
		return false
	}
	for key, value := range want {
		if got[key] != value {
			return false
		}
	}
	return true
}

// TestTheCallRecordKeepsTheWireShape pins the JSON the Python phone API
// served: eleven keys in its order, the optional recording last, and no
// caller_id_name (that column only ever fed the webphone's own views).
func TestTheCallRecordKeepsTheWireShape(t *testing.T) {
	row := CDR{
		CallerIDName:      "Caller",
		CallerIDNumber:    "1001",
		DestinationNumber: "3000",
		Context:           "default",
		Start:             "2026-12-18 10:00:00",
		End:               "2026-12-18 10:00:30",
		Duration:          30,
		HangupCause:       "NO_ANSWER",
		UUID:              "uuid-1",
		Accountcode:       "1001",
		Recording:         "/recordings/uuid-1_3000.wav",
	}
	encoded, err := json.Marshal(row)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"caller_id_number":"1001","destination_number":"3000","context":"default","start":"2026-12-18 10:00:00","answer":"","end":"2026-12-18 10:00:30","duration":30,"billsec":0,"hangup_cause":"NO_ANSWER","uuid":"uuid-1","accountcode":"1001","recording":"/recordings/uuid-1_3000.wav"}`
	if string(encoded) != want {
		t.Errorf("wire:\n got %s\nwant %s", encoded, want)
	}

	page, err := json.Marshal(HistoryPage{Entries: []CDR{}})
	if err != nil {
		t.Fatal(err)
	}
	if string(page) != `{"entries":[]}` {
		t.Errorf("an empty history must be an empty array: got %s", page)
	}
}

func TestHistoryLimitParsesLikeThePythonRule(t *testing.T) {
	cases := map[string]int{"": 50, "  ": 50, "abc": 50, "20": 20, "0": 1, "-3": 1, "500": 500, "1000": 500}
	for raw, want := range cases {
		if got := HistoryLimit(raw); got != want {
			t.Errorf("HistoryLimit(%q): got %d, want %d", raw, got, want)
		}
	}
}
