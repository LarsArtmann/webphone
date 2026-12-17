// Package routing serves the call-routing page: a reference of every
// phone number and the exact hops a call takes there. The deployment
// renders the page outside the webphone, from its dial plan, because the
// numbers and the people behind them are the deployment's data; the
// webphone only reads the two files and serves them behind its session.
package routing

import (
	"log/slog"
	"net/http"
	"os"
	"path/filepath"

	"github.com/a-h/templ"

	"github.com/larsartmann/webphone/internal/errwrap"
)

// File names inside the page directory.
const (
	FragmentName   = "routing.html"
	StylesheetName = "routing.css"
)

// Page is one loaded routing page: an HTML fragment and its stylesheet.
type Page struct {
	fragment   []byte
	stylesheet []byte
}

// Load reads the page's two files from dir once, at boot. An empty dir
// means no page: (nil, nil). A directory that misses a file is an error,
// never a half page.
func Load(dir string) (*Page, error) {
	if dir == "" {
		return nil, nil
	}

	fragment, err := read(dir, FragmentName)
	if err != nil {
		return nil, err
	}

	stylesheet, err := read(dir, StylesheetName)
	if err != nil {
		return nil, err
	}

	return &Page{fragment: fragment, stylesheet: stylesheet}, nil
}

// Fragment is the page's HTML, built by the deployment from its own dial
// plan: trusted like the binary, so the shell renders it unescaped.
func (p *Page) Fragment() []byte { return p.fragment }

// Stylesheet is the fragment's CSS, scoped under the page's own class.
func (p *Page) Stylesheet() []byte { return p.stylesheet }

// Component is the fragment as an unescaped component, or an empty one
// without a page.
func Component(page *Page) templ.Component {
	if page == nil {
		return templ.Raw("")
	}

	return templ.Raw(string(page.Fragment()))
}

// StylesheetHandler serves the page's stylesheet, or a plain 404 without
// a page. Its URL carries no version, so the bytes are never stored: a
// new deployment's page never meets the previous deployment's CSS.
func StylesheetHandler(page *Page) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if page == nil {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")

		if _, err := w.Write(page.Stylesheet()); err != nil {
			slog.WarnContext(r.Context(), "routing stylesheet write failed", "error", err)
		}
	})
}

func read(dir, name string) ([]byte, error) {
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return nil, errwrap.Errorf("read routing page %s: %w", name, err)
	}

	return raw, nil
}
