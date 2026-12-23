package crm

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
)

// ErrNoContext is returned when the CRM publishes no context for a contact: a
// 404, which covers both "this contact no longer exists" and "this CRM build
// predates the context product". Both mean the same thing to a caller: render
// nothing. Absence is a normal state of an optional integration, never an
// error surface in the phone's UI.
var ErrNoContext error = errorfamily.NewRejection("crm.no_context", "crm has no context for this contact")

// Context is the CRM's published context for one contact, as far as the phone
// can see it: the company they belong to, the deals in flight and the ones
// already won, the follow-up that is due, and when the CRM last saw activity.
//
// It is a SNAPSHOT of a published product, never a replica: the phone keeps it
// only in the render-time cache below, never in SQLite, never in an event.
// Every field is optional; a CRM that publishes less simply yields a thinner
// answer, and the view renders fewer chips.
//
// Identity is deliberately ABSENT here — no ref, no name. The strip's job is
// context; who the caller is (and the id that addresses them in the CRM)
// arrives from the identity product as a crm.Person, so a second home for
// either fact would eventually disagree with the first. Dropping the ref also
// means a payload can never redirect a strip onto another contact: the value
// is not addressable from the wire at all.
type Context struct {
	Company      string
	Deals        []Deal
	DealCount    int
	WonDeals     []Deal
	WonDealCount int
	OpenTasks    int
	NextTask     *Task
	// LastActivity is zero when the CRM published no activity timestamp.
	LastActivity time.Time
}

// Deal is one open or won deal, reduced to what a single line of UI can say.
type Deal struct {
	Title      string
	Stage      string
	ValueCents int64
	Currency   string
}

// Task is the next follow-up that is due.
type Task struct {
	Title   string
	DueAt   time.Time
	Overdue bool
}

// dealWire is one deal row on the producer's wire. Both deal lists share
// this ONE shape (open_deals and won_deals), so the producer cannot drift
// the two lists apart.
type dealWire struct {
	Title      string `json:"title"`
	Stage      string `json:"stage"`
	ValueCents int64  `json:"value_cents"`
	Currency   string `json:"currency,omitempty"`
}

// contextWire is the producer's wire shape, narrowed to the facts the strip
// renders. Unknown fields are tolerated and EXPECTED (a newer CRM must not
// break an older phone) — the producer's id/name/tags/email arrive here and are
// dropped on purpose, because identity belongs to the lookup product.
type contextWire struct {
	Company       string     `json:"company"`
	OpenDeals     []dealWire `json:"open_deals"`
	OpenDealCount int        `json:"open_deal_count"`
	WonDeals      []dealWire `json:"won_deals"`
	WonDealCount  int        `json:"won_deal_count"`
	OpenTasks     int        `json:"open_tasks"`
	NextTask      *struct {
		Title   string `json:"title"`
		DueAt   string `json:"due_at"`
		Overdue bool   `json:"overdue"`
	} `json:"next_task"`
	LastActivityAt string `json:"last_activity_at"`
}

// ContactContext fetches one contact's context from the CRM's machine API.
// ErrNoContext on 404; ErrUnauthorized when the bearer was rejected; a coded
// error for anything else. The ref travels verbatim: the CRM minted it.
func (c *Client) ContactContext(ctx context.Context, ref ContactRef) (Context, error) {
	resp, err := c.do(ctx, http.MethodGet, "/api/contacts/"+ref.Get()+"/context", nil, nil)
	if err != nil {
		return Context{}, err
	}
	defer drainClose(resp)

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return Context{}, ErrNoContext
	case http.StatusUnauthorized, http.StatusForbidden:
		return Context{}, ErrUnauthorized
	default:
		// Local variable, not a call argument: the registry scan needs to
		// see the code (see the same note in client.go).
		family := statusFamily(resp.StatusCode)

		return Context{}, errorfamily.Newf(family, "crm.context",
			"crm: context failed with status %d", resp.StatusCode)
	}

	var buf bytes.Buffer

	// The same readCap + crm.too_large verdict as the lookup read (the
	// two CRM read sites are one fact: an oversized answer is an
	// upstream fault, never a process balloon).
	if _, err := buf.ReadFrom(io.LimitReader(resp.Body, readCap+1)); err != nil {
		return Context{}, errorfamily.WrapTransientf(err, "crm.context_read", "crm: read context response")
	}
	if buf.Len() > readCap {
		return Context{}, errorfamily.NewTransient("crm.too_large", "crm: context response exceeds the read cap")
	}

	var parsed contextWire
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		return Context{}, errorfamily.WrapTransientf(err, "crm.context_decode", "crm: decode context response")
	}

	return parsed.toContext(), nil
}

// toContext maps the wire shape onto the seam's type. Optional fields degrade
// individually: a malformed timestamp or a negative count costs that one chip,
// never the whole strip, because the phone must render whatever arrived.
func (w contextWire) toContext() Context {
	out := Context{
		Company:      w.Company,
		DealCount:    max(w.OpenDealCount, len(w.OpenDeals)),
		WonDealCount: max(w.WonDealCount, len(w.WonDeals)),
		OpenTasks:    max(w.OpenTasks, 0),
	}

	// Deal and dealWire are field-identical by construction (S1016), so the
	// mapping is a conversion: a new wire field must be added to the seam's
	// Deal first, which keeps the two shapes from drifting silently.
	for _, deal := range w.OpenDeals {
		out.Deals = append(out.Deals, Deal(deal))
	}

	for _, deal := range w.WonDeals {
		out.WonDeals = append(out.WonDeals, Deal(deal))
	}

	if w.NextTask != nil && w.NextTask.Title != "" {
		task := &Task{Title: w.NextTask.Title, Overdue: w.NextTask.Overdue}
		if due, err := time.Parse(time.RFC3339, w.NextTask.DueAt); err == nil {
			task.DueAt = due
		}

		out.NextTask = task
	}

	if at, err := time.Parse(time.RFC3339, w.LastActivityAt); err == nil {
		out.LastActivity = at
	}

	return out
}

// Context cache tuning. The strip is read once per opened conversation, and
// the facts it shows move far faster than a contact's name: a deal changes
// stage, a task gets completed. So the positive window is deliberately short,
// and a MISS ("not published", "contact gone") is remembered longer — asking a
// CRM without the endpoint on every page view would be the loudest possible
// way to poll a missing product.
const (
	contextTTL        = 2 * time.Minute
	contextAbsentTTL  = 15 * time.Minute
	contextMaxEntries = 256
)

// contextEntry is one cached answer. absent is the "nothing to say" state: no
// context published, the contact is gone, or the CRM refused the token.
type contextEntry struct {
	context Context
	absent  bool
	fetched time.Time
}

// ContextOf resolves the CRM's published context for one contact, memoized for
// a short window. nil/false means "nothing to say" and covers every
// degradation: seam off, no contact, endpoint not published, CRM unreachable.
//
// No single-flight here on purpose: a page holds ONE contact's strip, so there
// is no fan-out to join, and the names single-flight exists precisely because
// a list page resolves tens of numbers.
func (r *Resolver) ContextOf(ctx context.Context, ref ContactRef) (*Context, bool) {
	context, _, ok := r.contextOf(ctx, ref)

	return context, ok
}

// ContextOfCached is ContextOf with the served-from verdict: fromCache
// is true when the answer came from the TTL cache, so the strip's facts
// may be up to the context TTL old (T11.4, the contacts mesh review —
// the operator sees the freshness instead of guessing). ok behaves like
// ContextOf's.
func (r *Resolver) ContextOfCached(ctx context.Context, ref ContactRef) (*Context, bool, bool) {
	return r.contextOf(ctx, ref)
}

// contextOf is the shared lookup core: (context, fromCache, ok).
func (r *Resolver) contextOf(ctx context.Context, ref ContactRef) (*Context, bool, bool) {
	if !r.Enabled() || ref.Get() == "" {
		return nil, false, false
	}

	if entry, fresh := r.cachedContext(ref.Get()); fresh {
		if entry.absent {
			return nil, false, false
		}

		out := entry.context

		return &out, true, true
	}

	parsed, err := r.client.ContactContext(ctx, ref)

	switch {
	case err == nil:
		r.rememberContext(ref.Get(), contextEntry{context: parsed, fetched: time.Now()})

		return &parsed, false, true
	case errors.Is(err, ErrNoContext):
		r.rememberContext(ref.Get(), contextEntry{absent: true, fetched: time.Now()})
	case errors.Is(err, ErrUnauthorized):
		// A revoked token is a real condition the health leg names loudly;
		// the strip stays silent and stops asking for a while.
		r.log.Debug("crm: context unauthorized; no strip", "ref", ref)

		r.rememberContext(ref.Get(), contextEntry{absent: true, fetched: time.Now()})
	default:
		// Transport/shape failures are NOT cached: the next open retries.
		r.log.Debug("crm: context failed; no strip", "ref", ref, "error", err)
	}

	return nil, false, false
}

func (r *Resolver) cachedContext(ref string) (contextEntry, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	entry, ok := r.contexts[ref]
	if !ok {
		return contextEntry{}, false
	}

	ttl := contextTTL
	if entry.absent {
		ttl = contextAbsentTTL
	}

	if time.Since(entry.fetched) > ttl {
		delete(r.contexts, ref)

		return contextEntry{}, false
	}

	return entry, true
}

func (r *Resolver) rememberContext(ref string, entry contextEntry) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Same bound-and-reset policy as the name cache: a decoration memo, not a
	// store worth an LRU.
	if len(r.contexts) >= contextMaxEntries {
		r.contexts = make(map[string]contextEntry, contextMaxEntries)
	}

	r.contexts[ref] = entry
}
