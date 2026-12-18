// Package calllog ingests the call history a phone reports into the CRM:
// the Android call-log sync app on the owner's phone posts its unsynced
// call rows to POST /hooks/calllog, every row that names a known contact
// becomes one sourced call on that contact's journal, and every settled
// row is remembered for good, so a resend never journals twice (the app
// resends its whole unsynced tail until a request answers 200).
package calllog

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"strconv"
	"strings"
	"time"

	"github.com/larsartmann/go-error-family"

	"github.com/larsartmann/webphone/internal/crm"
	"github.com/larsartmann/webphone/internal/domain"
)

// Row is one entry of a phone's call log as the sync app posts it: the
// Android CallLog.Calls columns under their upper-case names. The stock
// app writes ID, TYPE, DATE (epoch milliseconds) and DURATION (seconds)
// as JSON numbers; the decoder takes the same values quoted too, so a
// fork of the app or a curl-driven backfill is never refused for
// spelling a number as a string.
type Row struct {
	ID       string `json:"ID" description:"The row's id in the phone's call log: an integer, bare or quoted."`
	Number   string `json:"NUMBER" description:"The remote number as the phone logged it."`
	Type     int    `json:"TYPE" description:"Android CallLog.Calls.TYPE: 1 incoming, 2 outgoing, 3 missed, 4 voicemail, 5 rejected, 6 blocked, 7 answered elsewhere."`
	Date     int64  `json:"DATE" description:"When the call started: epoch milliseconds, bare or quoted."`
	Duration int64  `json:"DURATION" description:"The call's duration in seconds, bare or quoted."`
}

// UnmarshalJSONFrom decodes one wire row: NUMBER is a string, the other
// four columns are integers, bare or quoted (the flexPages precedent).
func (r *Row) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	value, err := dec.ReadValue()
	if err != nil {
		return err
	}

	var wire struct {
		ID       jsontext.Value `json:"ID"`
		Number   jsontext.Value `json:"NUMBER"`
		Type     jsontext.Value `json:"TYPE"`
		Date     jsontext.Value `json:"DATE"`
		Duration jsontext.Value `json:"DURATION"`
	}
	if err := json.Unmarshal(value, &wire); err != nil {
		return errorfamily.WrapRejectionf(err, "calllog.row", "calllog: decode a call row")
	}

	id, err := wireInt("ID", wire.ID)
	if err != nil {
		return err
	}

	number, err := wireText("NUMBER", wire.Number)
	if err != nil {
		return err
	}

	callType, err := wireInt("TYPE", wire.Type)
	if err != nil {
		return err
	}

	date, err := wireInt("DATE", wire.Date)
	if err != nil {
		return err
	}

	duration, err := wireInt("DURATION", wire.Duration)
	if err != nil {
		return err
	}

	r.ID = strconv.FormatInt(id, 10)
	r.Number = number
	r.Type = int(callType)
	r.Date = date
	r.Duration = duration

	return nil
}

// wireInt reads an integer column the wire wrote bare (42) or quoted
// ("42"). name is the column the refusal names.
func wireInt(name string, value jsontext.Value) (int64, error) {
	text := string(value)
	if value.Kind() == jsontext.KindString {
		unquoted, err := jsontext.AppendUnquote(nil, value)
		if err != nil {
			return 0, errorfamily.WrapRejectionf(err, "calllog.row", "calllog: column %s is not a readable string", name)
		}
		text = strings.TrimSpace(string(unquoted))
	}

	number, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return 0, errorfamily.WrapRejectionf(err, "calllog.row", "calllog: column %s is not an integer", name)
	}

	return number, nil
}

// wireText reads a string column; a column the wire left out reads as "".
func wireText(name string, value jsontext.Value) (string, error) {
	if len(value) == 0 {
		return "", nil
	}
	if value.Kind() != jsontext.KindString {
		return "", errorfamily.Newf(errorfamily.Rejection, "calllog.row", "calllog: column %s is not a string", name)
	}

	unquoted, err := jsontext.AppendUnquote(nil, value)
	if err != nil {
		return "", errorfamily.WrapRejectionf(err, "calllog.row", "calllog: column %s is not a readable string", name)
	}

	return string(unquoted), nil
}

// Android's CallLog.Calls.TYPE values (android.provider.CallLog.Calls).
const (
	typeIncoming          = 1
	typeOutgoing          = 2
	typeMissed            = 3
	typeVoicemail         = 4
	typeRejected          = 5
	typeBlocked           = 6
	typeAnsweredElsewhere = 7
)

// ErrUnsupported says a row states a call this version cannot read: an
// unknown TYPE, no date, or a number without digits anybody could be
// reached at (a withheld or private caller).
var ErrUnsupported error = errorfamily.NewRejection("calllog.row_unsupported", "calllog: the row states a call this version cannot read")

// parseRow reads one wire row as the call it reports, under the ref
// "<device>:<row id>": the call's id at this seam, journaled in the CRM
// and the key it is settled by here.
func parseRow(device string, row Row) (crm.CallFact, error) {
	number, err := dialable(row.Number)
	if err != nil {
		return crm.CallFact{}, ErrUnsupported
	}

	direction, disposition, readable := readType(row)
	if !readable || row.Date <= 0 {
		return crm.CallFact{}, ErrUnsupported
	}

	fact := crm.CallFact{
		Direction:   direction,
		Number:      number,
		Disposition: disposition,
		Source:      crm.SourceCalllog,
		SourceRef:   callRef(device, row),
		OccurredAt:  time.UnixMilli(row.Date).UTC(),
	}
	if row.Duration > 0 {
		fact.Seconds = int(row.Duration)
	}

	return fact, nil
}

// callRef is the settled ref of one row: "<device>:<row id>:<date>".
// The date rides along because a phone's call-log ids restart when the
// log is cleared or the phone is reset: with the date in the ref, the
// restart's row 42 is a new call, never the row 42 an earlier log
// settled.
func callRef(device string, row Row) string {
	return device + ":" + row.ID + ":" + strconv.FormatInt(row.Date, 10)
}

// readType maps a TYPE onto who placed the call and how it ended. Media
// that flowed reads as `unknown`, never `answered`: a phone's log cannot
// tell a human from an answering machine or an IVR, and the disposition
// doctrine reserves "answered" for an operator's confirm.
func readType(row Row) (crm.Direction, domain.Disposition, bool) {
	flowed := domain.DispositionMissed
	if row.Duration > 0 {
		flowed = domain.DispositionUnknown
	}

	switch row.Type {
	case typeIncoming:
		return crm.DirectionIn, flowed, true
	case typeOutgoing:
		return crm.DirectionOut, flowed, true
	case typeMissed, typeRejected, typeBlocked:
		return crm.DirectionIn, domain.DispositionMissed, true
	case typeVoicemail:
		return crm.DirectionIn, domain.DispositionVoicemail, true
	case typeAnsweredElsewhere:
		return crm.DirectionIn, domain.DispositionUnknown, true
	default:
		return "", "", false
	}
}

// minDigits is how many digits a call's number needs before it can be
// anybody's number: the phone logs withheld callers as "-1" and an
// empty or "unknown" number for private ones.
const minDigits = 3

// dialable restores the number the phone's log held: its digits, and
// nothing else. The stock sync app rewrites a leading "+" as "00" and
// drops every other character, so an international number comes back in
// E.164 for the CRM's matching; a national number travels on as its
// digits, and a number with a "+" keeps it.
func dialable(number string) (domain.Phone, error) {
	digits := domain.DigitsOf(number)
	if len(digits) < minDigits {
		return domain.Phone{}, ErrUnsupported
	}

	switch {
	case strings.Contains(number, "+"):
		number = "+" + digits
	default:
		if rest, ok := strings.CutPrefix(digits, "00"); ok && e164(rest) {
			number = "+" + rest
		} else {
			number = digits
		}
	}

	return domain.ParsePhone(number)
}

// e164 says whether a digit run is long enough to be a country code
// plus a subscriber number (the international call prefix "00" followed
// by fewer digits is not an international number).
func e164(digits string) bool {
	if len(digits) < 7 || len(digits) > 15 {
		return false
	}
	for _, r := range digits {
		if r < '0' || r > '9' {
			return false
		}
	}

	return true
}
