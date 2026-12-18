package calllog

import (
	"encoding/json/v2"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/go-error-family"
	errorfamilytest "github.com/larsartmann/go-error-family/errorfamilytest"

	"github.com/larsartmann/webphone/internal/crm"
	"github.com/larsartmann/webphone/internal/domain"
)

// decodeRow runs one wire body through the production decoder.
func decodeRow(t *testing.T, body string) (Row, error) {
	t.Helper()

	var row Row
	err := json.Unmarshal([]byte(body), &row)

	return row, err
}

// TestRowDecode pins the wire the hook accepts: the Android app's
// CallLog.Calls columns, numbers bare as the stock app sends them or
// quoted as a fork or a curl-driven backfill might, and nothing else
// mistaken for a call.
func TestRowDecode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		body    string
		want    Row
		wantErr string // a fragment of the refusal's message; "" = decodes
	}{
		{
			name: "the stock app writes bare numbers",
			body: `{"ID":42,"NUMBER":"+4917012345678","TYPE":1,"DATE":1732759020000,"DURATION":60,` +
				`"CACHED_FORMATTED_NUMBER":"+49 170 12345678","CACHED_LOOKUP_URI":"content://call_log/calls/42","FEATURES":3}`,
			want: Row{ID: "42", Number: "+4917012345678", Type: 1, Date: 1732759020000, Duration: 60},
		},
		{
			name: "a fork quotes its numbers",
			body: `{"ID":"42","NUMBER":"004917012345678","TYPE":"2","DATE":" 1732759020000 ","DURATION":"60"}`,
			want: Row{ID: "42", Number: "004917012345678", Type: 2, Date: 1732759020000, Duration: 60},
		},
		{name: "id is missing", body: `{"NUMBER":"+4917012345678","TYPE":1,"DATE":1732759020000,"DURATION":60}`, wantErr: "ID"},
		{name: "id is not an integer", body: `{"ID":"four-two","NUMBER":"+4917012345678","TYPE":1,"DATE":1732759020000,"DURATION":60}`, wantErr: "ID"},
		{name: "number is not a string", body: `{"ID":42,"NUMBER":4917012345678,"TYPE":1,"DATE":1732759020000,"DURATION":60}`, wantErr: "NUMBER"},
		{name: "type is not an integer", body: `{"ID":42,"NUMBER":"+4917012345678","TYPE":"incoming","DATE":1732759020000,"DURATION":60}`, wantErr: "TYPE"},
		{name: "date is not an integer", body: `{"ID":42,"NUMBER":"+4917012345678","TYPE":1,"DATE":"2024-11-28T00:00:00Z","DURATION":60}`, wantErr: "DATE"},
		{name: "duration is a fraction", body: `{"ID":42,"NUMBER":"+4917012345678","TYPE":1,"DATE":1732759020000,"DURATION":1.5}`, wantErr: "DURATION"},
		{name: "the body is not an object", body: `[]`, wantErr: "decode"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			row, err := decodeRow(t, tc.body)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("decode: %v", err)
				}
				if row != tc.want {
					t.Fatalf("row: want %+v, got %+v", tc.want, row)
				}

				return
			}
			if err == nil {
				t.Fatalf("want a refusal naming %q, got %+v", tc.wantErr, row)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("want the refusal to name %q, got %v", tc.wantErr, err)
			}
			errorfamilytest.AssertFamily(t, err, errorfamily.Rejection)
			errorfamilytest.AssertCode(t, err, "calllog.row")
		})
	}
}

// assertFact compares a parsed call with the one the test expects; the
// instant compares by Equal, the rest by value.
func assertFact(t *testing.T, got, want crm.CallFact) {
	t.Helper()

	if got.Direction != want.Direction || got.Number != want.Number || got.Seconds != want.Seconds ||
		got.Disposition != want.Disposition || got.Source != want.Source || got.SourceRef != want.SourceRef {
		t.Fatalf("fact: want %+v, got %+v", want, got)
	}
	if !got.OccurredAt.Equal(want.OccurredAt) {
		t.Fatalf("occurred at: want %s, got %s", want.OccurredAt, got.OccurredAt)
	}
}

// TestParseRow pins how a row reads as a call: who placed it, how it
// ended, the ref it is settled by, and the rows this version cannot
// read. Media that flowed is `unknown`, never `answered` (the
// disposition doctrine: only an operator confirms a human).
func TestParseRow(t *testing.T) {
	t.Parallel()

	const date = 1732759020000
	const number = "+4917012345678"
	at := time.UnixMilli(date).UTC()

	sourced := func(direction crm.Direction, seconds int, disposition domain.Disposition, id string) crm.CallFact {
		return crm.CallFact{
			Direction:   direction,
			Number:      domain.MustParsePhone(number),
			Seconds:     seconds,
			Disposition: disposition,
			Source:      crm.SourceCalllog,
			SourceRef:   "edge60:" + id + ":1732759020000",
			OccurredAt:  at,
		}
	}

	tests := []struct {
		name        string
		row         Row
		want        crm.CallFact
		unsupported bool
	}{
		{name: "incoming with media", row: Row{ID: "1", Number: number, Type: 1, Date: date, Duration: 60}, want: sourced(crm.DirectionIn, 60, domain.DispositionUnknown, "1")},
		{name: "incoming never picked up", row: Row{ID: "2", Number: number, Type: 1, Date: date}, want: sourced(crm.DirectionIn, 0, domain.DispositionMissed, "2")},
		{name: "outgoing with media", row: Row{ID: "3", Number: number, Type: 2, Date: date, Duration: 300}, want: sourced(crm.DirectionOut, 300, domain.DispositionUnknown, "3")},
		{name: "outgoing that never connected", row: Row{ID: "4", Number: number, Type: 2, Date: date}, want: sourced(crm.DirectionOut, 0, domain.DispositionMissed, "4")},
		{name: "missed", row: Row{ID: "5", Number: number, Type: 3, Date: date}, want: sourced(crm.DirectionIn, 0, domain.DispositionMissed, "5")},
		{name: "voicemail", row: Row{ID: "6", Number: number, Type: 4, Date: date, Duration: 30}, want: sourced(crm.DirectionIn, 30, domain.DispositionVoicemail, "6")},
		{name: "rejected by the owner", row: Row{ID: "7", Number: number, Type: 5, Date: date}, want: sourced(crm.DirectionIn, 0, domain.DispositionMissed, "7")},
		{name: "blocked", row: Row{ID: "8", Number: number, Type: 6, Date: date}, want: sourced(crm.DirectionIn, 0, domain.DispositionMissed, "8")},
		{name: "answered elsewhere", row: Row{ID: "9", Number: number, Type: 7, Date: date}, want: sourced(crm.DirectionIn, 0, domain.DispositionUnknown, "9")},
		{name: "a negative duration reads as no media", row: Row{ID: "10", Number: number, Type: 1, Date: date, Duration: -5}, want: sourced(crm.DirectionIn, 0, domain.DispositionMissed, "10")},

		// The sync app rewrites a leading "+" as "00" and drops every
		// other character: the ingest restores the E.164 spelling the
		// CRM matches on, and leaves a national number as written.
		{name: "international number as the app spells it", row: Row{ID: "11", Number: "004917012345678", Type: 1, Date: date, Duration: 60}, want: sourced(crm.DirectionIn, 60, domain.DispositionUnknown, "11")},
		{name: "a plus sign survives the app's spelling", row: Row{ID: "19", Number: "+49 170 1234567", Type: 1, Date: date, Duration: 60}, want: func() crm.CallFact {
			want := sourced(crm.DirectionIn, 60, domain.DispositionUnknown, "19")
			want.Number = domain.MustParsePhone("+491701234567")
			return want
		}()},
		{name: "national number travels as written", row: Row{ID: "12", Number: "0170 1234567", Type: 2, Date: date, Duration: 60}, want: func() crm.CallFact {
			fact := sourced(crm.DirectionOut, 60, domain.DispositionUnknown, "12")
			fact.Number = domain.MustParsePhone("0170 1234567")

			return fact
		}()},
		{name: "too few digits behind the call prefix to be international", row: Row{ID: "13", Number: "00123", Type: 1, Date: date, Duration: 60}, want: func() crm.CallFact {
			fact := sourced(crm.DirectionIn, 60, domain.DispositionUnknown, "13")
			fact.Number = domain.MustParsePhone("00123")

			return fact
		}()},

		{name: "a type this version does not know", row: Row{ID: "14", Number: number, Type: 9, Date: date, Duration: 60}, unsupported: true},
		{name: "no date", row: Row{ID: "15", Number: number, Type: 1, Duration: 60}, unsupported: true},
		{name: "no digits in the number", row: Row{ID: "16", Number: "unknown", Type: 1, Date: date}, unsupported: true},
		{name: "an empty number (a private caller)", row: Row{ID: "17", Number: "", Type: 1, Date: date}, unsupported: true},
		{name: "the withheld-caller placeholder", row: Row{ID: "20", Number: "-1", Type: 1, Date: date}, unsupported: true},
		{name: "the voicemail short code", row: Row{ID: "21", Number: "voicemail", Type: 2, Date: date}, unsupported: true},
		{name: "a number past the dialable bound", row: Row{ID: "18", Number: "+4917012345678017012345678017012345678", Type: 1, Date: date}, unsupported: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			fact, err := parseRow("edge60", tc.row)
			if tc.unsupported {
				if !errors.Is(err, ErrUnsupported) {
					t.Fatalf("want ErrUnsupported, got %v (fact %+v)", err, fact)
				}

				return
			}
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			assertFact(t, fact, tc.want)
		})
	}
}
