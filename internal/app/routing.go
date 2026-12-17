package app

import (
	"log/slog"

	"github.com/larsartmann/webphone/internal/config"
	"github.com/larsartmann/webphone/internal/routing"
)

// newRoutingPage loads the deployment's call-routing page, or returns nil
// when none is configured. A configured page that cannot be read is
// logged as an ERROR and leaves the tab off: the page is a reference,
// and a reference must never take the phone down.
func newRoutingPage(cfg config.Config) *routing.Page {
	if !cfg.Routing.Enabled() {
		return nil
	}

	page, err := routing.Load(cfg.Routing.PageDir)
	if err != nil {
		slog.Error(
			"webphone: routing page not loaded; the Routing tab stays off",
			"error", err,
			"dir", cfg.Routing.PageDir,
		)

		return nil
	}

	return page
}
