package app

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/larsartmann/go-health"
	"github.com/samber/do/v2"
)

// failingShutdowner is a container service that reports one shutdown
// failure — the seed for the container cascade's verdict.
type failingShutdowner struct {
	err error
}

func (f failingShutdowner) Shutdown() error { return f.err }

// TestAppShutdownRidesTheJoinProduct pins the seam the hand-rolled
// ShutdownError used to own: a failed container cascade answers the
// family-neutral join's product (errors.Join parity — one line per
// surviving cause, Unwrap() []error traversal so sentinel matching sees
// every half), and a clean cascade answers nil. The join's own format
// contract lives in errwrap's suite; this pin is that the APP seam
// rides it.
func TestAppShutdownRidesTheJoinProduct(t *testing.T) {
	alpha, beta := errors.New("alpha"), errors.New("beta")

	failing := do.New()
	do.ProvideNamedValue(failing, "alpha", failingShutdowner{err: alpha})
	do.ProvideNamedValue(failing, "beta", failingShutdowner{err: beta})

	failedApp := App{injector: failing, Probe: &health.Probe{}}
	joined := failedApp.Shutdown()
	if joined == nil {
		t.Fatal("failed cascade: want the join product, got nil")
	}
	if !errors.Is(joined, alpha) || !errors.Is(joined, beta) {
		t.Fatalf("Unwrap() []error traversal broken: %v", joined)
	}
	lines := strings.Split(joined.Error(), "\n")
	slices.Sort(lines)
	if !slices.Equal(lines, []string{"alpha", "beta"}) {
		t.Fatalf("message lines = %q, want one line per cause", lines)
	}

	clean := App{injector: do.New(), Probe: &health.Probe{}}
	if err := clean.Shutdown(); err != nil {
		t.Fatalf("clean cascade: want nil, got %v", err)
	}
}
