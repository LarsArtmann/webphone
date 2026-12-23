package crm

import (
	"time"

	"github.com/larsartmann/webphone/internal/domain"
)

// Direction is the CRM's wire vocabulary for who placed a call. It is the
// CRM's closed set (the calls door answers 400 to anything else), so it
// lives beside the outcome bridge in vocabulary.go and is translated ONCE,
// at the seam.
type Direction string

const (
	// DirectionIn: the remote party placed the call.
	DirectionIn Direction = "in"
	// DirectionOut: the owner placed the call.
	DirectionOut Direction = "out"
)

// CallSource names the seam that reports a call to the CRM. The CRM's
// closed vocabulary (a report naming anything else is refused), journaled
// on the call event beside the ref.
type CallSource string

const (
	// SourceWebphone is this app: the island's post-call reports and the
	// operator's disposition corrections.
	SourceWebphone CallSource = "webphone"
	// SourceCalllog is the phone call-log ingest (internal/calllog): the
	// rows a phone's call log reports.
	SourceCalllog CallSource = "calllog"
)

// CallFact is one call as its reporter states it: the body of the CRM's
// calls door (POST /api/contacts/{id}/calls).
type CallFact struct {
	// Direction says who placed the call.
	Direction Direction
	// Number travels VERBATIM (the CRM owns matching).
	Number domain.Phone
	// Seconds is the call's duration; never negative (a reporter clamps).
	Seconds int
	// Disposition is what the phone observed; the outcome bridge
	// (vocabulary.go) translates it into the CRM's closed outcomes, and
	// an honest unknown arrives as "no outcome recorded".
	Disposition domain.Disposition
	// Source and SourceRef are the report's provenance: the seam and the
	// call's id there. A COMPLETE pair makes the report idempotent at the
	// CRM's journal (the same ref with the same facts journals once, and
	// another call under a known ref is refused). An incomplete pair
	// reports an unsourced call, which journals every time.
	Source    CallSource
	SourceRef string
	// OccurredAt is when the call happened. Zero means "now": the CRM
	// stamps the event. A phone's call log states it, an island's
	// post-call report does not.
	OccurredAt time.Time
}

// callLogBody is the wire shape of the CRM's calls door. Source and
// SourceRef are written as one pair or not at all: the door refuses half
// a pair (400), and a reporter that knows no ref reports an unsourced
// call rather than a broken sourced one.
type callLogBody struct {
	Direction  string `json:"direction"`
	Number     string `json:"number"`
	Seconds    int    `json:"seconds"`
	Outcome    string `json:"outcome,omitempty"`
	OccurredAt string `json:"occurred_at,omitempty"`
	Source     string `json:"source,omitempty"`
	SourceRef  string `json:"source_ref,omitempty"`
}

// body renders the fact as the door's wire shape. occurred_at is UTC
// RFC3339, the one spelling the CRM's journal dedupe compares a replay
// against.
func (f CallFact) body() callLogBody {
	body := callLogBody{
		Direction: string(f.Direction),
		Number:    f.Number.String(),
		Seconds:   f.Seconds,
		Outcome:   crmOutcome(f.Disposition),
	}

	if !f.OccurredAt.IsZero() {
		body.OccurredAt = f.OccurredAt.UTC().Format(time.RFC3339)
	}

	if f.Source != "" && f.SourceRef != "" {
		body.Source = string(f.Source)
		body.SourceRef = f.SourceRef
	}

	return body
}
