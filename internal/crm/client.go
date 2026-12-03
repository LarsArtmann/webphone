// Package crm is the server-side client for the OPTIONAL Ledger CRM
// integration: caller-name enrichment (lookup by phone number) and
// call-activity logging (one call_logged event on the contact's journal).
// A client without a configured base URL is "disabled": every call returns
// ErrDisabled and the server renders raw numbers instead of names.
package crm

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	id "github.com/larsartmann/go-branded-id"
	"github.com/larsartmann/go-error-family"

	"github.com/larsartmann/webphone/internal/domain"
)

// Sentinel families (family-adoption train, 2026-09-30), mirroring
// the pbx seam: disabled is Infrastructure (nil deps), a rejected
// bearer token and a no-match lookup are Rejections. The sentinels
// keep their errors.New identity — errIsMiss compares by equality.
func init() {
	errorfamily.RegisterClassifications(map[error]errorfamily.Family{
		ErrDisabled:     errorfamily.Infrastructure,
		ErrUnauthorized: errorfamily.Rejection,
		ErrNotFound:     errorfamily.Rejection,
	})
}

// ErrDisabled is returned when no CRM is configured.
var ErrDisabled = errors.New("crm not configured")

// ErrUnauthorized is returned when the CRM rejected the bearer token
// (HTTP 401/403): the integration is half-configured and must surface.
var ErrUnauthorized = errors.New("crm rejected the bearer token")

// ErrNotFound is returned when the CRM holds no contact for the number.
var ErrNotFound = errors.New("crm has no contact for this number")

// requestTimeout bounds every CRM round-trip. The integration is
// best-effort decoration around the phone: a slow CRM must never make a
// tab render hang.
const requestTimeout = 3 * time.Second

// readCap bounds one buffered CRM answer (1 MiB). The lookup and
// context payloads are small JSON; anything bigger is an upstream
// fault and answers crm.too_large (Transient) instead of buffering
// without bound.
const readCap = 1 << 20

// healthMemoTTL is how long a SUCCESSFUL health probe is remembered. The
// dashboard evaluates a batch every second, which used to mean one
// authenticated request per second against the CRM; now it means at
// most one per healthMemoTTL. Failures are never remembered, so a dead
// CRM fails the very next probe and a revoked token the first one after
// the memo expires (the health timer polls /healthz once a minute).
const healthMemoTTL = 10 * time.Second

// Client talks to one Ledger CRM machine API (mounted with -api-token).
// branching-flow COMPOSITION_mixin (baselined): the client-chokepoint
// idiom (same shape as pbx/asr on purpose — the do() chokepoint
// doctrine).
type Client struct {
	base   *url.URL
	token  string
	client *http.Client

	healthTTL time.Duration // how long a SUCCESSFUL probe is remembered
	healthMu  sync.Mutex    // guards healthOK
	healthOK  time.Time     // last SUCCESSFUL probe; zero = none remembered
}

// NewClient builds the client; baseURL like "http://127.0.0.1:8080". An
// empty baseURL means "disabled": every call returns ErrDisabled. caFile
// (optional) is a PEM bundle that vouches for the CRM vhost's TLS chain.
func NewClient(baseURL, token, caFile string) (*Client, error) { //nolint:branching-flow // single composition-root caller; both-or-neither validated at boot
	if baseURL == "" {
		return &Client{}, nil
	}

	parsed, err := url.Parse(baseURL)
	if err != nil {
		return nil, errorfamily.WrapRejectionf(err, "crm.url", "parse crm url %q", baseURL)
	}

	httpClient, err := newHTTPClient(caFile)
	if err != nil {
		return nil, err
	}

	return &Client{
		base:      parsed,
		token:     token,
		client:    httpClient,
		healthTTL: healthMemoTTL,
	}, nil
}

// Enabled reports whether a CRM is wired up.
func (c *Client) Enabled() bool { return c != nil && c.base != nil }

// ContactRefBrand brands Ledger CRM contact identifiers.
type ContactRefBrand struct{}

// Name implements the id.Brand interface.
func (ContactRefBrand) Name() string { return "ContactRef" }

// ContactRef is one Ledger CRM contact's OWN opaque id. The CRM owns the
// format and validity — webphone only carries it from a lookup back into
// LogCall, so a phone number or a webphone contact id cannot be mistaken
// for one.
type ContactRef = id.ID[ContactRefBrand, string]

// NewContactRef wraps a CRM-provided contact id verbatim (no validation:
// the wire shape is the CRM's contract).
func NewContactRef(raw string) ContactRef { return id.NewID[ContactRefBrand](raw) }

// Person is the CRM's answer for one phone number: the opaque contact
// reference the CRM owns, plus the name it publishes for display.
//
// The ref is why this type exists instead of a bare name. A name alone
// named people the phone could never REACH — no deep link into the CRM,
// no second fact to ask for. The seam's original projection
// (number → name) destroyed identity at the boundary, and no amount of
// view work could recover it.
type Person struct {
	Ref  ContactRef
	Name string
}

// do is the single disabled-policy and request home (the same chokepoint
// shape as pbx.Client.do): every CRM call funnels through here, so an
// unconfigured CRM fails every method with ErrDisabled before any URL or
// request is built, and no caller can forget the bearer header.
func (c *Client) do(
	ctx context.Context, method, path string, query url.Values, body []byte,
) (*http.Response, error) {
	if !c.Enabled() {
		return nil, ErrDisabled
	}

	target := c.base.JoinPath(path).String()
	if len(query) > 0 {
		target += "?" + query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, method, target, bytes.NewReader(body))
	if err != nil {
		return nil, errorfamily.WrapInfrastructuref(err, "crm.request", "crm: build request")
	}

	req.Header.Set("Authorization", "Bearer "+c.token)
	// Accept is not decoration: the CRM's machine API shares an origin with its
	// HUMAN UI in some deployments, and a content-negotiating proxy is free to
	// answer HTML when the client does not ask for JSON. Without this header a
	// 200 HTML page would reach the decoder and surface as a decode error that
	// reads like a CRM bug (pinned by TestContactContextRequestShapeIsPinned).
	req.Header.Set("Accept", "application/json")
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, errorfamily.WrapTransientf(err, "crm.transport", "crm: request")
	}

	return resp, nil
}

// lookupResponse is the CRM's GET /api/contacts/by-phone wire shape.
type lookupResponse struct {
	Results []struct {
		ID        string   `json:"id"`
		FirstName string   `json:"first_name,omitempty"`
		LastName  string   `json:"last_name,omitempty"`
		Email     string   `json:"email"`
		Phones    []string `json:"phones,omitempty"`
	} `json:"results"`
}

// LookupByPhone resolves a phone number to the first matching CRM contact.
// ErrNotFound on zero matches; the number travels verbatim because the
// CRM owns the whole matching contract (digit normalization, trunk and
// country-code suffix tolerance).
func (c *Client) LookupByPhone(ctx context.Context, number string) (Person, error) {
	resp, err := c.do(ctx, http.MethodGet, "/api/contacts/by-phone",
		url.Values{"number": {number}}, nil)
	if err != nil {
		return Person{}, err
	}
	defer drainClose(resp)

	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return Person{}, ErrUnauthorized
	case resp.StatusCode != http.StatusOK:
		// The family rides a LOCAL variable on purpose: the error-code
		// registry scans constructor shapes and cannot see a code whose
		// family argument is a function call (the statusFamily extraction
		// red-ed TestErrorCodeRegistryIsFresh once already).
		family := statusFamily(resp.StatusCode)

		return Person{}, errorfamily.Newf(family, "crm.http",
			"crm: lookup failed with status %d", resp.StatusCode)
	}

	var buf bytes.Buffer

	// readCap bounds the buffered answer (the same cap at both CRM read
	// sites): the lookup/context payloads are small JSON, so anything
	// bigger is an upstream fault — it must not balloon the process, and
	// it gets its own Transient verdict (crm.too_large) rather than a
	// confusing truncation-induced decode error.
	if _, err := buf.ReadFrom(io.LimitReader(resp.Body, readCap+1)); err != nil {
		return Person{}, errorfamily.WrapTransientf(err, "crm.read", "crm: read response")
	}
	if buf.Len() > readCap {
		return Person{}, errorfamily.NewTransient("crm.too_large", "crm: lookup response exceeds the read cap")
	}

	var parsed lookupResponse
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		return Person{}, errorfamily.WrapTransientf(err, "crm.decode", "crm: decode lookup response")
	}

	if len(parsed.Results) == 0 {
		return Person{}, ErrNotFound
	}

	first := parsed.Results[0]
	name := strings.TrimSpace(first.FirstName + " " + first.LastName)
	if name == "" {
		name = first.Email
	}

	return Person{Ref: NewContactRef(first.ID), Name: name}, nil
}

// healthProbeNumber is the health probe's lookup argument: a
// syntactically valid number that never matches a real contact (the
// reserved +42 fictional range). The probe must be AUTHENTICATED —
// its whole point is catching a revoked token within one poll cycle —
// so it rides the real lookup endpoint and expects 200-with-no-results.
const healthProbeNumber = "+42990000000"

// The health probe's verdict codes (the /healthz leg names them in its
// 503 body; the Settings tri-state classifies the row by them).
const (
	HealthCodeUnauthorized = "crm.health.unauthorized"
	HealthCodeFailed       = "crm.health.failed"
)

// HealthCheck is the authenticated health leg (issue #9): one cheap
// lookup round trip against the real endpoint with a never-matching
// number. 200 (even with zero results) proves reachable AND authorized;
// 401/403 names the revoked token so the operator reads the fix from
// the 503 body. Deliberately NOT routed through the Resolver: the
// negative result must never pollute the lookup cache or the
// single-flight, and the disabled case is answered by do() with
// ErrDisabled (the leg is only registered when the seam is on). A
// success is remembered for healthMemoTTL; a failure never is.
func (c *Client) HealthCheck(ctx context.Context) error {
	if c == nil {
		return ErrDisabled
	}
	if c.rememberHealthy() {
		return nil
	}
	resp, err := c.do(ctx, http.MethodGet, "/api/contacts/by-phone",
		url.Values{"number": {healthProbeNumber}}, nil)
	if err != nil {
		return err
	}
	defer drainClose(resp)

	switch resp.StatusCode {
	case http.StatusOK:
		c.noteHealthy()
		return nil
	case http.StatusUnauthorized, http.StatusForbidden:
		return errorfamily.Newf(errorfamily.Rejection, HealthCodeUnauthorized,
			"crm: the bearer token was rejected (status %d) — rotate the CRM token credential", resp.StatusCode)
	default:
		return errorfamily.Newf(errorfamily.Transient, HealthCodeFailed,
			"crm: health probe answered status %d", resp.StatusCode)
	}
}

// rememberHealthy reports whether a successful probe is still within
// healthTTL.
func (c *Client) rememberHealthy() bool {
	c.healthMu.Lock()
	defer c.healthMu.Unlock()
	return !c.healthOK.IsZero() && time.Since(c.healthOK) < c.healthTTL
}

// noteHealthy stamps a successful probe.
func (c *Client) noteHealthy() {
	c.healthMu.Lock()
	defer c.healthMu.Unlock()
	c.healthOK = time.Now()
}

// LogCall appends one call activity to the CRM contact (204 expected).
// The ref is the Person's own: only a real lookup can mint one. The
// disposition is TRANSLATED into the CRM's closed outcome vocabulary (see
// vocabulary.go): the phone's observed dispositions and the CRM's
// relationship outcomes are different closed sets, and sending ours verbatim
// made the CRM reject every answered call. The number still travels verbatim
// (the CRM owns matching), and an honest unknown arrives as "no disposition
// recorded" rather than a guessed outcome.
func (c *Client) LogCall(ctx context.Context, contactID ContactRef, direction, number string, seconds int, disposition domain.Disposition) error { //nolint:branching-flow // the number travels VERBATIM by domain intent (the CRM owns matching); direction is the CRM's wire vocabulary
	payload := struct {
		Direction string `json:"direction"`
		Number    string `json:"number"`
		Seconds   int    `json:"seconds"`
		Outcome   string `json:"outcome,omitempty"`
	}{Direction: direction, Number: number, Seconds: seconds, Outcome: crmOutcome(disposition)}

	encoded, err := json.Marshal(payload)
	if err != nil {
		return errorfamily.WrapInfrastructuref(err, "crm.encode", "crm: encode call log (contact %s)", contactID)
	}

	resp, err := c.do(ctx, http.MethodPost, "/api/contacts/"+contactID.Get()+"/calls", nil, encoded)
	if err != nil {
		return err
	}
	defer drainClose(resp)

	switch {
	case resp.StatusCode == http.StatusNoContent:
		return nil
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return ErrUnauthorized
	case resp.StatusCode >= 400 && resp.StatusCode < 500:
		// 404 (contact gone) and 400/409 (domain rejections) are CRM-side
		// answers, not our bugs — wrap them with the status so the caller
		// sees a rejection, not a transport panic.
		return errorfamily.Newf(errorfamily.Rejection, "crm.call_log.rejected", "crm: call log rejected (contact %s, status %d)", contactID, resp.StatusCode)
	default:
		return errorfamily.Newf(errorfamily.Transient, "crm.call_log.failed", "crm: call log failed (contact %s, status %d)", contactID, resp.StatusCode)
	}
}

// drainClose empties then closes the body so the connection re-enters the
// pool; a read error here is harmless (best-effort reuse).
func drainClose(resp *http.Response) {
	_, _ = io.Copy(io.Discard, resp.Body) //nolint:erraudit // best-effort drain; reuse beats the read error
	_ = resp.Body.Close()                 //nolint:erraudit // best-effort pool return
}

// statusFamily classifies an unexpected CRM status: a 4xx is the caller's
// problem (a Rejection the operator can fix), anything else is the seam being
// unwell (Transient, worth a retry). One home, so every CRM call agrees.
func statusFamily(status int) errorfamily.Family {
	if status < 500 {
		return errorfamily.Rejection
	}

	return errorfamily.Transient
}
