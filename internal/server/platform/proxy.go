package platform

import (
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/larsartmann/webphone/internal/server/hooks"
)

// proxyPhoneAPI forwards the island's /phone-api/* calls to the configured
// upstream, injecting Basic auth from the server session. The island's
// panels (voicemail, history) keep working byte-for-byte: same paths, same
// JSON, no password in the browser beyond the island's own memory copy.
func (p *Hub) ProxyPhoneAPI(w http.ResponseWriter, r *http.Request) {
	sess, ok := p.server.RequireSession(w, r)
	if !ok {
		return
	}
	if !p.deps.PhoneAPI.Enabled() {
		w.Header().Set("Retry-After", hooks.RetryAfterHint)
		http.Error(w, "phone api not configured", http.StatusServiceUnavailable)
		return
	}

	rest := strings.TrimPrefix(r.URL.Path, "/phone-api")
	upstream := p.deps.PhoneAPI.UpstreamURL(rest, r.URL.RawQuery)

	req, err := http.NewRequestWithContext(r.Context(), r.Method, upstream, nil)
	if err != nil {
		http.Error(w, "build upstream request", http.StatusBadGateway)
		return
	}
	req.SetBasicAuth(sess.Extension.String(), sess.Password)
	req.Header.Set("Accept", "application/json")
	// The browser's media element asks for a byte range (Safari refuses to
	// play a 200-full-body stream; Chrome seeks through 206s). The upstream
	// answers single-range 206s, so the header must reach it and the range
	// response headers must reach the browser.
	if rangeHeader := r.Header.Get("Range"); rangeHeader != "" {
		req.Header.Set("Range", rangeHeader)
	}
	if r.Body != nil && r.Body != http.NoBody {
		req.Body = io.NopCloser(io.LimitReader(r.Body, 1<<20))
	}

	resp, err := p.deps.PhoneAPI.HTTPClient().Do(req)
	if err != nil {
		http.Error(w, "phone api unreachable", http.StatusBadGateway)
		return
	}
	defer func() { _ = resp.Body.Close() }() //nolint:erraudit // read-side close on defer; nothing left to act on

	for _, name := range []string{"Content-Type", "Cache-Control", "Accept-Ranges", "Content-Range"} {
		if value := resp.Header.Get(name); value != "" {
			w.Header().Set(name, value)
		}
	}
	w.WriteHeader(resp.StatusCode)
	if _, err := io.Copy(w, resp.Body); err != nil {
		slog.WarnContext(r.Context(), "phone api proxy stream broke mid-response",
			"error", err, "upstream_status", resp.StatusCode)
	}

	// The island polls its voicemail after registration and after each
	// ended call — exactly when a deposit may have landed. Forwarding
	// the poll's message-list read (and every write) as a "voicemail"
	// nudge keeps an open voicemail tab live without any server-side
	// polling of the PBX. Two reads stay silent because they cannot
	// change what the panel shows: the summary count (the island's poll
	// fires it beside the list read — nudging both re-fetched the panel
	// twice per poll) and the audio byte stream (a media element pulls
	// several ranges per playback, and each one used to re-fetch the
	// panel mid-listen). The nudge carries no payload; the panel
	// re-fetches its partial on receipt.
	if resp.StatusCode >= 200 && resp.StatusCode < 300 && voicemailNudges(r.Method, rest) {
		p.server.NotifyVoicemail(sess.Extension)
	}
}

// voicemailNudges reports whether a proxied voicemail response means "the
// mailbox may look different now": the message list and every write do,
// the count probe and the audio stream do not.
func voicemailNudges(method, rest string) bool {
	if !strings.HasPrefix(rest, "/voicemail/") {
		return false
	}
	if method != http.MethodGet {
		return true
	}
	return !strings.HasSuffix(rest, "/summary") && !strings.HasSuffix(rest, "/audio")
}
