package push

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json/v2"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/larsartmann/go-error-family"
	"github.com/larsartmann/webphone/internal/httpclient"
)

// FCM HTTP v1 wire: a service account (JSON key file) mints a
// short-lived OAuth2 access token via a signed JWT grant, and each
// send POSTs one message to the project's messages:send endpoint with
// the device's registration token as the address. Both round trips
// live in this file; no Google SDK dependency — the wire is two POSTs
// and an RS256 signature, all stdlib.
const (
	// fcmRequestTimeout bounds one send (token exchange or publish).
	fcmRequestTimeout = 10 * time.Second
	// fcmSendURLTemplate is the messages:send endpoint; %s is the
	// project id from the service account.
	fcmSendURLTemplate = "https://fcm.googleapis.com/v1/projects/%s/messages:send"
	// fcmScope is the one OAuth2 scope Firebase messaging needs.
	fcmScope = "https://www.googleapis.com/auth/firebase.messaging"
	// fcmGrantType is the JWT-bearer grant (RFC 7523).
	fcmGrantType = "urn:ietf:params:oauth:grant-type:jwt-bearer"
	// tokenExpirySlack refreshes the cached access token this long
	// before its exp (clock skew + a send in flight at the boundary).
	tokenExpirySlack = 60 * time.Second
	// jwtLifetime is the assertion's validity window.
	jwtLifetime = time.Hour
	// fcmBodyLimit bounds how much of an error body is buffered for
	// classification before the socket is returned.
	fcmBodyLimit = 64 << 10
)

// serviceAccount is the subset of Google's service-account JSON the
// sender needs.
// brandid-lint:ignore(BD003) Google wire shape: project ids are foreign cloud vocabulary, decoded verbatim (strong-id wire ruling)
type serviceAccount struct {
	ProjectID   string `json:"project_id"`
	ClientEmail string `json:"client_email"`
	PrivateKey  string `json:"private_key"`
	TokenURI    string `json:"token_uri"`
}

// FcmSender publishes ring facts over FCM HTTP v1.
type FcmSender struct {
	project  string
	email    string
	key      *rsa.PrivateKey
	tokenURI string
	sendURL  string
	client   *http.Client

	mu          sync.Mutex
	tokenValue  string
	tokenExpiry time.Time
	inflight    chan tokenResult
}

// tokenResult is the single-flight handoff: every goroutine that
// arrives while one grant exchange is running shares its outcome
// instead of stacking its own network attempt behind the mutex
// (sso.providerFor's shape).
type tokenResult struct {
	token string
	err   error
}

// NewFcmSender loads the service-account credentials file and builds
// the sender. A missing or malformed file fails closed (Rejection):
// a half-configured FCM lane must refuse the boot, not the first ring.
// An empty path means "not configured".
func NewFcmSender(credentialsFile string) (*FcmSender, error) {
	if credentialsFile == "" {
		return &FcmSender{}, nil
	}
	raw, err := os.ReadFile(credentialsFile)
	if err != nil {
		return nil, errorfamily.WrapRejectionf(err, "config.push.fcm", "read fcm credentials file %q", credentialsFile)
	}
	var account serviceAccount
	if err := json.Unmarshal(raw, &account); err != nil {
		return nil, errorfamily.WrapRejectionf(err, "config.push.fcm", "parse fcm credentials file %q", credentialsFile)
	}
	switch {
	case account.ProjectID == "":
		return nil, errorfamily.NewRejection("config.push.fcm", fmt.Sprintf("fcm credentials file %q lacks project_id", credentialsFile))
	case account.ClientEmail == "":
		return nil, errorfamily.NewRejection("config.push.fcm", fmt.Sprintf("fcm credentials file %q lacks client_email", credentialsFile))
	case account.PrivateKey == "":
		return nil, errorfamily.NewRejection("config.push.fcm", fmt.Sprintf("fcm credentials file %q lacks private_key", credentialsFile))
	case account.TokenURI == "":
		return nil, errorfamily.NewRejection("config.push.fcm", fmt.Sprintf("fcm credentials file %q lacks token_uri", credentialsFile))
	}

	block, _ := pem.Decode([]byte(account.PrivateKey))
	if block == nil {
		return nil, errorfamily.NewRejection("config.push.fcm", fmt.Sprintf("fcm private_key in %q is not PEM", credentialsFile))
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, errorfamily.WrapRejectionf(err, "config.push.fcm", "fcm private_key in %q is not PKCS#8", credentialsFile)
	}
	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, errorfamily.NewRejection("config.push.fcm", fmt.Sprintf("fcm private_key in %q is %T, want RSA", credentialsFile, key))
	}

	return &FcmSender{
		project:  account.ProjectID,
		email:    account.ClientEmail,
		key:      rsaKey,
		tokenURI: account.TokenURI,
		sendURL:  fmt.Sprintf(fcmSendURLTemplate, account.ProjectID),
		client:   httpclient.Isolated(fcmRequestTimeout),
	}, nil
}

// Enabled reports whether the transport is configured.
func (s *FcmSender) Enabled() bool { return s != nil && s.project != "" }

// Describe names the transport for logs.
func (s *FcmSender) Describe() string { return string(TransportFcm) }

// fcmMessage is the messages:send body. Data (not notification) is
// deliberate: the shell owns its CallStyle rendering; a stock FCM
// notification payload would double-ring with a shade entry the shell
// never styled.
type fcmMessage struct {
	Message struct {
		Token   string            `json:"token"`
		Data    map[string]string `json:"data"`
		Android struct {
			Priority string `json:"priority"`
		} `json:"android"`
	} `json:"message"`
}

// ringFcmPayload builds the messages:send body for one ring fact — the
// pure half of Send, shared with the wire-fixture renderer so the pinned
// consumer contract can never diverge from the sent wire.
func ringFcmPayload(target string, ring Ring) fcmMessage {
	priority := "NORMAL"
	if ring.Event == EventRing {
		priority = "HIGH"
	}
	var body fcmMessage
	body.Message.Token = target
	body.Message.Data = map[string]string{
		"event":   string(ring.Event),
		"from":    ring.From,
		"call_id": ring.CallID,
	}
	body.Message.Android.Priority = priority
	return body
}

// draftFcmPayload builds the messages:send body for one draft-ready
// fact (NORMAL priority — good news is not urgent). Pure, like
// ringFcmPayload, for the same fixture-truth reason.
func draftFcmPayload(target string, draft Draft) fcmMessage {
	var body fcmMessage
	body.Message.Token = target
	body.Message.Data = map[string]string{
		"event":    string(draft.Event),
		"contact":  draft.Contact,
		"draft_id": draft.DraftID,
	}
	body.Message.Android.Priority = "NORMAL"
	return body
}

// send is the ONE FcmSender operation: the disabled gate, the token
// fetch, the marshal (the SAME error code every lane shares — this is
// one seam, not two) and the round trip. Send and SendDraft differ
// only in their payload builder, so the operation is the one home and
// the senders are its one-liner callers.
func (s *FcmSender) send(ctx context.Context, target string, body fcmMessage) error {
	if !s.Enabled() {
		return ErrDisabled
	}
	accessToken, err := s.fetchAccessToken(ctx)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return errorfamily.WrapInfrastructuref(err, "push.fcm_send", "encode fcm message")
	}
	return s.post(ctx, payload, accessToken)
}

// Send ships one ring fact to the device's registration token.
func (s *FcmSender) Send(ctx context.Context, target string, ring Ring) error {
	return s.send(ctx, target, ringFcmPayload(target, ring))
}

// SendDraft ships one draft-ready fact (NORMAL priority — good news
// is not urgent; the shell owns the rendering).
func (s *FcmSender) SendDraft(ctx context.Context, target string, draft Draft) error {
	return s.send(ctx, target, draftFcmPayload(target, draft))
}

// post is the ONE messages:send round trip: the status mapping every
// lane shares.
func (s *FcmSender) post(ctx context.Context, payload []byte, accessToken string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.sendURL, bytes.NewReader(payload))
	if err != nil {
		return errorfamily.WrapInfrastructuref(err, "push.fcm_send", "build fcm request")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := s.client.Do(req)
	if err != nil {
		return errorfamily.WrapInfrastructuref(err, "push.fcm_send", "publish to fcm")
	}
	errorBody, _ := io.ReadAll(io.LimitReader(resp.Body, fcmBodyLimit))
	_ = resp.Body.Close() //nolint:erraudit // best-effort socket return; the body is drained

	if statusOK(resp.StatusCode) {
		return nil
	}
	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		// The minted access token was refused — Google may revoke a
		// grant early (or the host clock drifts). Without invalidation
		// every send until the nominal expiry would replay the same
		// poisoned token, so drop the cache and let the next send mint
		// a fresh grant.
		s.mu.Lock()
		s.tokenValue = ""
		s.tokenExpiry = time.Time{}
		s.mu.Unlock()
		if resp.StatusCode == http.StatusForbidden && fcmRegistrationUnusable(errorBody) {
			// These two documented 403 codes are DEVICE-scoped: the
			// registration token belongs to another sender project, so
			// THIS server can never deliver to it no matter how fresh
			// the grant is — the fan prunes it like any dead
			// registration. Any other 403 (IAM scope, API-disabled) is
			// server config and must not mass-prune the registry.
			return errorfamily.WrapInfrastructuref(ErrUnregistered, "push.fcm_send", "fcm registration is not reachable from this sender (%d)", resp.StatusCode)
		}
		return errorfamily.WrapRejectionf(ErrUnauthorized, "push.fcm_send", "fcm rejected the access token (%d)", resp.StatusCode)
	case resp.StatusCode == http.StatusNotFound || strings.Contains(string(errorBody), fcmUnregisteredMarker):
		return errorfamily.WrapInfrastructuref(ErrUnregistered, "push.fcm_send", "fcm reports the device token dead (%d)", resp.StatusCode)
	default:
		return errorfamily.Newf(errorfamily.Infrastructure, "push.fcm_send", "fcm answered %d", resp.StatusCode)
	}
}

// fcmRegistrationUnusable reports whether the error body carries one of
// FCM's two documented 403 codes that mean the REGISTRATION (not the
// grant) is unusable from this sender: SENDER_ID_MISMATCH (token minted
// by another sender project) and THIRD_PARTY_PERMISSION_DENIED (web-push
// registration not authorized for this sender). The codes ride the
// error.details / error.message shapes, which is why the match is a
// case-insensitive substring over the drained body.
func fcmRegistrationUnusable(errorBody []byte) bool {
	body := strings.ToLower(string(errorBody))
	return strings.Contains(body, "sender_id_mismatch") ||
		strings.Contains(body, "third_party_permission_denied")
}

// fcmUnregisteredMarker is the error reason FCM carries for a dead
// registration token (the 404 lane and the 200-with-error body variant
// both use it; the 404 status alone already decides, the marker
// catches the rest).
const fcmUnregisteredMarker = "UNREGISTERED"

// fetchAccessToken returns a cached OAuth2 access token, minting a
// fresh JWT-bearer grant when the cached one is stale. The mint is
// SINGLE-FLIGHT: valid-cache readers pass without waiting, joiners
// wait on the buffered channel, and only the leader exchanges — the
// mutex never spans the network round-trip (a held-lock mint could
// serialize a whole fan behind one grant).
func (s *FcmSender) fetchAccessToken(ctx context.Context) (string, error) {
	for {
		s.mu.Lock()
		if s.tokenValue != "" && time.Now().Before(s.tokenExpiry.Add(-tokenExpirySlack)) {
			tok := s.tokenValue
			s.mu.Unlock()
			return tok, nil
		}
		if s.inflight != nil {
			ch := s.inflight
			s.mu.Unlock()
			res := <-ch
			// The leader hands its result to ONE parked joiner (direct
			// channel handoff) and then CLOSES the channel, so every
			// other joiner wakes from the close holding the ZERO
			// result — returning that would ship an empty token with a
			// nil error. A real result (non-empty token, or an error)
			// is the handoff; the zero result means "missed it" and
			// the loop re-reads the cache the leader filled. A missed
			// FAILURE leaves the cache empty, so that joiner mints
			// again itself — bounded by the concurrent caller set.
			if res.token != "" || res.err != nil {
				return res.token, res.err
			}
			continue
		}
		ch := make(chan tokenResult, 1)
		s.inflight = ch
		s.mu.Unlock()

		token, expiry, err := s.exchangeToken(ctx)

		s.mu.Lock()
		s.inflight = nil
		if err == nil {
			s.tokenValue = token
			s.tokenExpiry = expiry
		}
		s.mu.Unlock()
		ch <- tokenResult{token: token, err: err}
		close(ch)
		return token, err
	}
}

// exchangeToken runs the JWT-bearer grant WITHOUT holding any lock —
// the single-flight leader's network leg.
func (s *FcmSender) exchangeToken(ctx context.Context) (string, time.Time, error) {
	assertion, expiry, err := s.signedJWT()
	if err != nil {
		return "", time.Time{}, err
	}
	form := url.Values{
		"grant_type": {fcmGrantType},
		"assertion":  {assertion},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.tokenURI, strings.NewReader(form.Encode()))
	if err != nil {
		return "", time.Time{}, errorfamily.WrapInfrastructuref(err, "push.fcm_token", "build token request")
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := s.client.Do(req)
	if err != nil {
		return "", time.Time{}, errorfamily.WrapInfrastructuref(err, "push.fcm_token", "exchange fcm access token")
	}
	grantBody, _ := io.ReadAll(io.LimitReader(resp.Body, fcmBodyLimit))
	_ = resp.Body.Close() //nolint:erraudit // best-effort socket return; the body is drained

	var grant struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if resp.StatusCode == http.StatusOK {
		if err := json.Unmarshal(grantBody, &grant); err != nil {
			return "", time.Time{}, errorfamily.WrapInfrastructuref(err, "push.fcm_token", "decode fcm token grant")
		}
	}
	if resp.StatusCode != http.StatusOK || grant.AccessToken == "" {
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			return "", time.Time{}, errorfamily.WrapRejectionf(ErrUnauthorized, "push.fcm_token", "fcm token endpoint rejected the service account (%d)", resp.StatusCode)
		}
		return "", time.Time{}, errorfamily.Newf(errorfamily.Infrastructure, "push.fcm_token", "fcm token endpoint answered %d", resp.StatusCode)
	}
	if grant.ExpiresIn <= 0 {
		grant.ExpiresIn = int(time.Until(expiry).Seconds())
	}
	return grant.AccessToken, time.Now().Add(time.Duration(grant.ExpiresIn) * time.Second), nil
}

// signedJWT mints the RS256 assertion for the JWT-bearer grant and
// returns it with its expiry.
func (s *FcmSender) signedJWT() (string, time.Time, error) {
	now := time.Now()
	expiry := now.Add(jwtLifetime)
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256","typ":"JWT"}`))
	claims, err := json.Marshal(map[string]any{
		"iss":   s.email,
		"scope": fcmScope,
		"aud":   s.tokenURI,
		"iat":   now.Unix(),
		"exp":   expiry.Unix(),
	})
	if err != nil {
		return "", time.Time{}, errorfamily.WrapInfrastructuref(err, "push.fcm_token", "encode jwt claims")
	}
	signingInput := header + "." + base64.RawURLEncoding.EncodeToString(claims)
	digest := sha256.Sum256([]byte(signingInput))
	signature, err := rsa.SignPKCS1v15(rand.Reader, s.key, crypto.SHA256, digest[:])
	if err != nil {
		return "", time.Time{}, errorfamily.WrapInfrastructuref(err, "push.fcm_token", "sign jwt")
	}
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(signature), expiry, nil
}
