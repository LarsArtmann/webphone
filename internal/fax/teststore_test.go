package fax_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/larsartmann/webphone/internal/cqrs"
)

// newTestFaxes boots a throwaway system with the fax domain over a
// temp dir and returns its dispatch-backed fax store (the journal
// backend replaced the engine-backed readmodels store behind the same
// contract when the fax twins dissolved).
func newTestFaxes(t *testing.T) *cqrs.Faxes {
	t.Helper()
	sys, err := cqrs.NewFaxesSystem(context.Background(), filepath.Join(t.TempDir(), "system.db"))
	if err != nil {
		t.Fatalf("boot fax system: %v", err)
	}
	t.Cleanup(func() { _ = sys.GracefulClose(context.Background()) })
	return cqrs.NewFaxes(sys)
}
