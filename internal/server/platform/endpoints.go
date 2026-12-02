package platform

import "net/http"

// Endpoints fences the route listing to the loopback peer through the
// machine-surface prologue every internal surface shares: the listing
// documents the attack surface (every pattern the mux serves), so it is
// an operator surface, never a public one.
func (p *Hub) Endpoints(listing http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !machineSurface(w, r, http.NotFound, true) { //nolint:branching-flow // always-enabled surface: the listing has no seam to be off
			return
		}
		listing.ServeHTTP(w, r)
	})
}
