package server

import (
	"log/slog"
	"net/http"

	"github.com/a-h/templ"

	"github.com/larsartmann/webphone/internal/routing"
	"github.com/larsartmann/webphone/internal/web/views"
)

// The deployment's call-routing page (internal/routing): read-only files
// behind the session, registered only when the composition root handed a
// page over.

func (h *handlers) partialRouting(w http.ResponseWriter, r *http.Request) {
	h.partial(w, r, views.TabRouting)
}

// routingComponent is the page's fragment, unescaped: the bytes come from
// the deployment's own read-only directory and are trusted like the
// binary itself.
func routingComponent(page *routing.Page) templ.Component {
	if page == nil {
		return templ.Raw("")
	}

	return templ.Raw(string(page.Fragment()))
}

// routingStylesheet serves the fragment's stylesheet. Its URL carries no
// version, so the bytes are never stored: a new deployment's page never
// meets the previous deployment's CSS.
func (h *handlers) routingStylesheet(w http.ResponseWriter, r *http.Request) {
	if h.deps.Routing == nil {
		h.notFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")

	if _, err := w.Write(h.deps.Routing.Stylesheet()); err != nil {
		slog.WarnContext(r.Context(), "routing stylesheet write failed", "error", err)
	}
}
