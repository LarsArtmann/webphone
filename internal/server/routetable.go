package server

import (
	"net/http"
	"reflect"
	"runtime"
	"strings"

	"github.com/larsartmann/httputil/endpoints"
)

// routeTable is a ServeMux whose every registration is also recorded in
// the endpoints Registry: one declaration per route mounts it AND lists
// it, so GET /endpoints can never drift from what the mux serves. The
// explicit registration rows stay exactly where they were (the B007
// ruling in New): the table only observes them.
type routeTable struct {
	*http.ServeMux
	routes *endpoints.Registry
}

func newRouteTable(routes *endpoints.Registry) routeTable {
	return routeTable{ServeMux: http.NewServeMux(), routes: routes}
}

// Handle mounts and records a route. A pattern ServeMux rejects is
// boot-fatal, exactly as the raw ServeMux panic was.
func (t routeTable) Handle(pattern string, handler http.Handler) {
	t.Describe(pattern, handler, handlerName(handler))
}

func (t routeTable) HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request)) {
	t.Handle(pattern, http.HandlerFunc(handler))
}

// Describe is Handle with a human summary for handlers whose identity a
// bare function name cannot tell (middleware-wrapped composites).
func (t routeTable) Describe(pattern string, handler http.Handler, summary string) {
	if err := t.routes.Handle(t.ServeMux, pattern, handler, summary); err != nil {
		panic(err) //cqrs-lint:ignore(C009) boot-time fail-fast on a miswritten route pattern (DO-1; the raw ServeMux panic it replaced behaved the same)
	}
}

// handlerName names a handler function for the listing (its package and
// function, e.g. "server.(*handlers).page"); a handler that is not a
// plain function (a middleware composite) has no honest name and lists
// without a summary.
func handlerName(handler http.Handler) string {
	fn, ok := handler.(http.HandlerFunc)
	if !ok {
		return ""
	}
	full := runtime.FuncForPC(reflect.ValueOf(fn).Pointer()).Name()
	_, name, found := strings.Cut(full, "webphone/internal/")
	if !found {
		return full
	}
	return name
}
