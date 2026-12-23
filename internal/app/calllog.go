package app

import (
	"log/slog"

	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"

	"github.com/larsartmann/webphone/internal/calllog"
	"github.com/larsartmann/webphone/internal/config"
	"github.com/larsartmann/webphone/internal/crm"
)

// calllogClaimsCollection is the engine dedup collection holding the
// phone call-log ingest's settled refs: the SAME CAS home as the hooks
// and command windows (system.db), its own namespace. A claim is
// recorded for good, because the sync app resends its whole unsynced
// tail until a request answers 200, so "already settled" must outlive
// every window.
const calllogClaimsCollection = "webphone.calllog"

// newCallLog builds the phone call-log ingest for the configured device.
// It rides the CRM seam (the calls journal into the CRM) and the CAS
// dedup window (its claims). An unset block yields nil, which
// the hook answers with 404: an unset seam is declared, never discovered
// as a failed sync.
func newCallLog(cfg config.Config, seam *crm.Resolver, dedup metaengine.DedupStore, log *slog.Logger) *calllog.Service {
	if cfg.CallLog.Device == "" {
		return nil
	}

	claims := dedupIdempotencyStore{store: dedup, collection: calllogClaimsCollection}

	return calllog.New(calllog.Options{
		Device: cfg.CallLog.Device,
		Token:  cfg.CallLog.Token,
		CRM:    seam,
		Claims: claims,
		Log:    log,
	})
}
