package server

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/larsartmann/webphone/internal/routing"
)

const routingFixture = `<div class="wp-routing"><h2>Call routing</h2><p>+1 202 555 0147 rings 1000.</p></div>`

const routingFixtureCSS = ".wp-routing { color: inherit; }"

// routingPage writes a two-file routing page into a fresh directory and
// loads it, the way the composition root hands one over.
func routingPage(t *testing.T) *routing.Page {
	t.Helper()

	dir := t.TempDir()

	for name, body := range map[string]string{routing.FragmentName: routingFixture, routing.StylesheetName: routingFixtureCSS} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	page, err := routing.Load(dir)
	if err != nil {
		t.Fatal(err)
	}

	return page
}

// TestRoutingPage pins the routing tab: it exists only when the
// deployment handed a page over (otherwise 404 and no nav entry), and it
// answers behind the session — the deep link renders the shell around
// the fragment and links the stylesheet, the partial is the panel with
// the fragment, the stylesheet route serves CSS, and every tab's nav
// carries the entry.
func TestRoutingPage(t *testing.T) {
	t.Parallel()

	ts := newTestServerWithPhoneAPI(t, "", func(deps *Deps) { deps.Routing = routingPage(t) })
	anonymous := clientFor(t, ts)

	resp, body := anonymous.do(http.MethodGet, "/routing", nil, "")
	if strings.Contains(string(body), "wp-routing") {
		t.Fatalf("anonymous /routing answered %d with the page", resp.StatusCode)
	}

	resp, body = anonymous.do(http.MethodGet, "/partials/routing", nil, "")
	if resp.StatusCode == http.StatusOK || strings.Contains(string(body), "wp-routing") {
		t.Fatalf("anonymous /partials/routing answered %d with the page", resp.StatusCode)
	}

	c := clientFor(t, ts)
	c.login("1000", "secret")

	resp, body = c.do(http.MethodGet, "/routing", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /routing: %d %s", resp.StatusCode, body)
	}

	for _, want := range []string{
		routingFixture,
		`<link rel="stylesheet" href="/routing.css">`,
		`<section class="wp-panel" id="routing-panel" aria-label="Routing">`,
		`data-tab="routing"`,
		`aria-current="page"`,
		`<span class="wp-nav-label">Routing</span>`,
	} {
		if !strings.Contains(string(body), want) {
			t.Fatalf("GET /routing lacks %q", want)
		}
	}

	resp, body = c.do(http.MethodGet, "/partials/routing", nil, "")
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), routingFixture) ||
		!strings.Contains(string(body), `id="routing-panel"`) {
		t.Fatalf("GET /partials/routing: %d %q", resp.StatusCode, body)
	}

	resp, body = c.do(http.MethodGet, "/routing.css", nil, "")
	if resp.StatusCode != http.StatusOK || string(body) != routingFixtureCSS {
		t.Fatalf("GET /routing.css: %d %q", resp.StatusCode, body)
	}

	if got := resp.Header.Get("Content-Type"); got != "text/css; charset=utf-8" {
		t.Fatalf("GET /routing.css Content-Type %q", got)
	}

	resp, body = c.do(http.MethodGet, "/settings", nil, "")
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), `data-tab="routing"`) {
		t.Fatalf("another tab's nav lacks the routing entry: %d", resp.StatusCode)
	}
}

func TestRoutingPageAbsentWithoutPage(t *testing.T) {
	t.Parallel()

	c := clientFor(t, newTestServer(t))
	c.login("1000", "secret")

	for _, path := range []string{"/routing", "/partials/routing", "/routing.css"} {
		resp, body := c.do(http.MethodGet, path, nil, "")
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("GET %s answered %d %s without a configured page", path, resp.StatusCode, body)
		}
	}

	resp, body := c.do(http.MethodGet, "/settings", nil, "")
	if resp.StatusCode != http.StatusOK || strings.Contains(string(body), `data-tab="routing"`) ||
		strings.Contains(string(body), "/routing.css") {
		t.Fatalf("the shell carries routing markup without a page: %d", resp.StatusCode)
	}
}
