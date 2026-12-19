package pbx

import (
	"encoding/csv"
	"errors"
	"io"
	"io/fs"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/larsartmann/go-error-family"
)

// The column order of mod_cdr_csv's two row shapes. The "default"
// template (registered name) writes 13 quoted fields; the compiled-in
// fallback, used when the config names a template that does not exist,
// writes 18 fields. A file may hold both.
const (
	cdr13CallerIDName = iota
	cdr13CallerIDNumber
	cdr13DestinationNumber
	cdr13Context
	cdr13Start
	cdr13Answer
	cdr13End
	cdr13Duration
	cdr13Billsec
	cdr13HangupCause
	cdr13UUID
	cdr13BlegUUID
	cdr13Accountcode
	cdr13Fields
)

const (
	cdr18Accountcode = iota
	cdr18CallerIDNumber
	cdr18DestinationNumber
	cdr18Context
	cdr18CallerID
	cdr18ChannelName
	cdr18BridgeChannel
	cdr18LastApp
	cdr18LastArg
	cdr18Start
	cdr18Answer
	cdr18End
	cdr18Duration
	cdr18Billsec
	cdr18HangupCause
	cdr18AMAFlags
	cdr18UUID
	cdr18Userfield
	cdr18Fields
)

const (
	// HistoryLimitMax is the largest page the call history serves.
	HistoryLimitMax = 500
	// HistoryLimitDefault is the page size an absent or unparsable limit
	// asks for.
	HistoryLimitDefault = 50
)

// CDR is one call detail record, with the key order the phone API has
// always emitted (the island reads by name, the wire tests pin the
// order). Recording is set only when a recording file backs the row.
type CDR struct {
	// CallerIDName comes from the CDR file only. The phone API never
	// put it on the wire (the 18-field fallback has no such column), so
	// it stays off the wire here too and only the webphone's own views
	// read it.
	CallerIDName      string `json:"-"`
	CallerIDNumber    string `json:"caller_id_number"`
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
	Recording         string `json:"recording,omitempty"`
}

// CDRReader reads FreeSWITCH's CDR CSV (mod_cdr_csv's Master.csv): the
// call history's source. The whole file is parsed per read, as the
// Python phone API did; a file that does not exist yet is an empty
// history, never an error.
type CDRReader struct {
	Path string
	// RecordingsDir is optional: set, a row whose recording file sits
	// directly in it carries a link; empty, no row does.
	RecordingsDir string
	// RecordingURLPrefix is the URL prefix a recording link starts with.
	RecordingURLPrefix string
}

// History returns the rows whose accountcode is `accountcode`, newest
// first. Rows with equal start stamps keep the later-written row first
// (the file is append-ordered). `limit` is clamped to 1..HistoryLimitMax.
// An empty result is an empty slice, never nil.
func (r CDRReader) History(accountcode string, limit int) ([]CDR, error) {
	file, err := os.Open(r.Path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return []CDR{}, nil
		}
		return nil, errorfamily.WrapInfrastructuref(err, "pbx.cdr.open", "open the CDR file")
	}
	defer func() { _ = file.Close() }() //nolint:erraudit // read-side close on defer; nothing left to act on

	rows, err := r.parse(file, accountcode)
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(rows, func(a, b CDR) int { return strings.Compare(a.Start, b.Start) })
	slices.Reverse(rows)

	limit = max(1, min(limit, HistoryLimitMax))
	return rows[:min(limit, len(rows))], nil
}

// parse reads every row of the file; a malformed line is skipped, as
// the Python phone API skipped it.
func (r CDRReader) parse(file io.Reader, accountcode string) ([]CDR, error) {
	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true

	rows := []CDR{}
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return rows, nil
		}
		if err != nil {
			return nil, errorfamily.WrapInfrastructuref(err, "pbx.cdr.read", "read the CDR file")
		}
		if len(record) < 10 {
			continue
		}
		fields := make([]string, len(record))
		for i, field := range record {
			fields[i] = normalizeCDRField(field)
		}
		row, ok := cdrRow(fields)
		if !ok || row.Accountcode != accountcode {
			continue
		}
		if row.UUID != "" && row.DestinationNumber != "" {
			row.Recording = r.recordingLink(row.UUID, row.DestinationNumber)
		}
		rows = append(rows, row)
	}
}

func cdrRow(fields []string) (CDR, bool) {
	switch len(fields) {
	case cdr13Fields:
		return CDR{
			CallerIDName:      fields[cdr13CallerIDName],
			CallerIDNumber:    fields[cdr13CallerIDNumber],
			DestinationNumber: fields[cdr13DestinationNumber],
			Context:           fields[cdr13Context],
			Start:             fields[cdr13Start],
			Answer:            fields[cdr13Answer],
			End:               fields[cdr13End],
			Duration:          toInt(fields[cdr13Duration]),
			Billsec:           toInt(fields[cdr13Billsec]),
			HangupCause:       fields[cdr13HangupCause],
			UUID:              fields[cdr13UUID],
			Accountcode:       fields[cdr13Accountcode],
		}, true
	case cdr18Fields:
		return CDR{
			CallerIDNumber:    fields[cdr18CallerIDNumber],
			DestinationNumber: fields[cdr18DestinationNumber],
			Context:           fields[cdr18Context],
			Start:             fields[cdr18Start],
			Answer:            fields[cdr18Answer],
			End:               fields[cdr18End],
			Duration:          toInt(fields[cdr18Duration]),
			Billsec:           toInt(fields[cdr18Billsec]),
			HangupCause:       fields[cdr18HangupCause],
			UUID:              fields[cdr18UUID],
			Accountcode:       fields[cdr18Accountcode],
		}, true
	default:
		return CDR{}, false
	}
}

// normalizeCDRField undoes the template quirks the two shapes show: the
// fallback ends its line with a semicolon, and the default template
// writes a space after the comma before the accountcode
// (mod_cdr_csv.c). Without this the accountcode never matches and a
// per-extension history comes back empty.
func normalizeCDRField(field string) string {
	field = strings.TrimSpace(field)
	field = strings.Trim(field, `"`)
	field = strings.TrimRight(field, ";")
	field = strings.Trim(field, `"`)
	return strings.TrimSpace(field)
}

// toInt parses a CSV integer; anything else is 0 (the Python phone API's
// rule).
func toInt(value string) int {
	number, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return 0
	}
	return number
}

// recordingLink is the public URL of a row's recording file, or empty.
// FreeSWITCH names recordings <uuid>_<destination>.wav for internal
// calls and <uuid>_pstn.wav or <uuid>_ai_agent.wav for PSTN and AI agent
// calls. A candidate counts only as a regular file directly inside the
// recordings directory: a symlinked name never becomes a link.
func (r CDRReader) recordingLink(uuid, destination string) string {
	if r.RecordingsDir == "" {
		return ""
	}
	for _, name := range []string{uuid + "_" + destination + ".wav", uuid + "_pstn.wav", uuid + "_ai_agent.wav"} {
		info, err := os.Lstat(r.RecordingsDir + string(os.PathSeparator) + name)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		return r.RecordingURLPrefix + name
	}
	return ""
}

// HistoryLimit is the page size one history request serves: an absent or
// unparsable value asks for HistoryLimitDefault, anything else is
// clamped to 1..HistoryLimitMax.
func HistoryLimit(raw string) int {
	if strings.TrimSpace(raw) == "" {
		return HistoryLimitDefault
	}
	limit, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return HistoryLimitDefault
	}
	return max(1, min(limit, HistoryLimitMax))
}
