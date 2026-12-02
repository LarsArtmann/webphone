package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestEndpointsListingRecordsTheMux pins the route listing: it is served
// on the root dispatch, lists itself, negotiates JSON and HTML, and
// refuses a non-loopback peer.
func TestEndpointsListingRecordsTheMux(t *testing.T) {
	handler := newTestServer(t).handler

	loopback := httptest.NewRequest(http.MethodGet, "http://webphone.test/endpoints", nil)
	loopback.RemoteAddr = "127.0.0.1:4000"
	json := httptest.NewRecorder()
	json.Header().Set("Accept", "application/json")
	handler.ServeHTTP(json, loopback)
	if json.Code != http.StatusOK {
		t.Fatalf("loopback JSON listing: status %d, body %s", json.Code, json.Body.String())
	}
	for _, want := range []string{`"pattern":"GET /endpoints"`, `"pattern":"GET /openapi.json"`, `/api/session`} {
		if !strings.Contains(json.Body.String(), want) {
			t.Errorf("listing lacks %s", want)
		}
	}
	if strings.Contains(json.Body.String(), "loopback-only") == false {
		t.Error("listing lacks the summary column")
	}

	html := httptest.NewRecorder()
	loopback.Header.Set("Accept", "text/html")
	loopback.RemoteAddr = "127.0.0.1:4001"
	handler.ServeHTTP(html, loopback)
	if html.Code != http.StatusOK || !strings.HasPrefix(html.Header().Get("Content-Type"), "text/html") {
		t.Errorf("HTML listing: status %d, content-type %q", html.Code, html.Header().Get("Content-Type"))
	}

	refused := httptest.NewRecorder()
	handler.ServeHTTP(refused, httptest.NewRequest(http.MethodGet, "http://203.0.113.9/endpoints", nil))
	if refused.Code != http.StatusForbidden {
		t.Errorf("non-loopback listing: status %d, want 403", refused.Code)
	}
}
