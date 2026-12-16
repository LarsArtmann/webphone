// Thread-aggregate registration and boot (SUPERB Phase 5): the
// decider/state/commands live in threads.go; this file owns the
// system-side wiring — decider + command registration, the D8
// snapshot strategy, the shared dispatch helper, and the public
// boot used by the composition root and tests.
package cqrs

import (
	"context"
	"fmt"
	"time"

	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/decider/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	_ "github.com/larsartmann/go-cqrs-lite/metaengine/sqliteengine/v4" // registers the "sqlite" engine driver at init (the ONE registration home: every system boot — prod root, tests — rides this package's graph since the readmodels engine retired)
	"github.com/larsartmann/go-cqrs-lite/projectionhost/v4"
	"github.com/larsartmann/go-cqrs-lite/snapshot/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
	errorfamily "github.com/larsartmann/go-error-family"
)

// D8's snapshot strategy for the thread aggregate: a phone thread is
// hundreds of events, not millions, and the state carries the full id
// lists — snapshots bound the fold cost. The A38 perf data resolved the
// numbers: 200 bounds the tail replay of long-lived threads, and
// hot-read streams snapshot sooner via ReadPressure (threshold 50) — a
// thread dispatched into daily rides BOTH edges.
const (
	snapshotEveryNEvents          = 200
	snapshotReadPressureThreshold = 50
)

// boundedSnapshotStrategy is the shared shape: EveryNEvents OR
// read-pressure, whichever fires first (a non-positive N or a bad
// threshold panics loudly at boot).
func boundedSnapshotStrategy(aggregate string, everyN, readPressure int) snapshot.SnapshotStrategy {
	every, err := snapshot.EveryNEvents(everyN)
	if err != nil {
		panic(fmt.Sprintf("cqrs: %s snapshot strategy: %v", aggregate, err)) //cqrs-lint:ignore(C009) package-var initialization: a bad constant has no caller to return to, fail loudly at boot (DO-1)
	}
	rp, err := snapshot.NewReadPressure(readPressure, snapshot.WithInnerStrategy(every))
	if err != nil {
		panic(fmt.Sprintf("cqrs: %s snapshot strategy: %v", aggregate, err)) //cqrs-lint:ignore(C009) package-var initialization: a bad constant has no caller to return to, fail loudly at boot (DO-1)
	}
	return rp
}

// threadSnapshotStrategy is the resolved D8 strategy (the A38 perf numbers above).
var threadSnapshotStrategy = boundedSnapshotStrategy("thread", snapshotEveryNEvents, snapshotReadPressureThreshold)

// RegisterThreads wires the thread aggregate into a System (D8: the
// conservative snapshot strategy bounds the id-list fold cost of
// long-lived threads).
func RegisterThreads(sys *system.System) error {
	if err := system.RegisterDecider[threadState](sys, ThreadsStreamType, decider.Decider[threadState]{
		Initial: threadState{}.initial(),
		Apply:   decider.StrictApply(applyThreadState, threadStreamEventTypes),
	}, system.WithSnapshotStrategy(threadSnapshotStrategy)); err != nil {
		return errorfamily.WrapInfrastructuref(err, "cqrs.thread_register", "register thread decider")
	}
	if err := registerThreadCommands(sys); err != nil {
		return err
	}
	return nil
}

func registerThreadCommands(sys *system.System) error {
	if err := system.RegisterCommand[*AppendMessage, threadState](sys, "thread.append",
		func(_ context.Context, cmd *AppendMessage) system.Op[threadState] {
			return system.Execute[threadState](context.Background(), cmd.StreamID(), ThreadsStreamType,
				func(state threadState, ver event.Version) ([]event.Event, error) {
					return decideAppendMessage(state, ver, *cmd)
				})
		}); err != nil {
		return errorfamily.WrapInfrastructuref(err, "cqrs.thread_register", "register thread.append")
	}
	if err := system.RegisterCommand[*AdvanceDelivery, threadState](sys, "thread.advance_delivery",
		func(_ context.Context, cmd *AdvanceDelivery) system.Op[threadState] {
			return system.Execute[threadState](context.Background(), cmd.StreamID(), ThreadsStreamType,
				func(state threadState, ver event.Version) ([]event.Event, error) {
					return decideAdvanceDelivery(state, ver, *cmd)
				})
		}); err != nil {
		return errorfamily.WrapInfrastructuref(err, "cqrs.thread_register", "register thread.advance_delivery")
	}
	if err := system.RegisterCommand[*SetThreadFlag, threadState](sys, "thread.set_flag",
		func(_ context.Context, cmd *SetThreadFlag) system.Op[threadState] {
			return system.Execute[threadState](context.Background(), cmd.StreamID(), ThreadsStreamType,
				func(state threadState, ver event.Version) ([]event.Event, error) {
					return decideSetThreadFlag(state, ver, *cmd)
				})
		}); err != nil {
		return errorfamily.WrapInfrastructuref(err, "cqrs.thread_register", "register thread.set_flag")
	}
	if err := system.RegisterCommand[*MarkThreadRead, threadState](sys, "thread.mark_read",
		func(_ context.Context, cmd *MarkThreadRead) system.Op[threadState] {
			return system.Execute[threadState](context.Background(), cmd.StreamID(), ThreadsStreamType,
				func(state threadState, ver event.Version) ([]event.Event, error) {
					return decideMarkThreadRead(state, ver, *cmd)
				})
		}); err != nil {
		return errorfamily.WrapInfrastructuref(err, "cqrs.thread_register", "register thread.mark_read")
	}
	if err := system.RegisterCommand[*DeleteThread, threadState](sys, "thread.delete",
		func(_ context.Context, cmd *DeleteThread) system.Op[threadState] {
			return system.Execute[threadState](context.Background(), cmd.StreamID(), ThreadsStreamType,
				func(state threadState, ver event.Version) ([]event.Event, error) {
					return decideDeleteThread(state, ver, *cmd)
				})
		}); err != nil {
		return errorfamily.WrapInfrastructuref(err, "cqrs.thread_register", "register thread.delete")
	}
	return nil
}

// dispatchThreadCommand dispatches a thread command keyed by the thread's
// stream key (the dispatchOwnerCommand twin for a non-owner key).
func dispatchThreadCommand[C command.Command](ctx context.Context, sys *system.System, name, key string,
	build func(*command.BasicCommand) C,
) error {
	streamID, err := id.ParseStreamID(key)
	if err != nil {
		return errorfamily.WrapRejectionf(err, "cqrs.thread_stream", "parse thread stream key")
	}
	return dispatchTraced(ctx, sys, name, streamID, build)
}

// testBackoff is the test boots' projection-host option: the fast
// retry ladder that settles every projection well inside a test
// budget. Production rides the host's default ladder plus the DLQ and
// logger options internal/app arms instead. One home so the ladder
// cannot drift between suites.
func testBackoff() projectionhost.HostOption {
	return projectionhost.WithBackoff(time.Millisecond, 5*time.Millisecond)
}

// bootSystem is every companion boot's shared body: arm the decl's
// extra host options, construct over the one SQLite deployment,
// Start, and close on a failed start. Callers keep their own seam's
// WrapInfrastructuref — the error registry scans each code at its
// constructor site, so the codes never move behind this signature.
func bootSystem(ctx context.Context, decl system.DomainConfig, dsn string, extra ...projectionhost.HostOption) (*system.System, error) {
	decl.ProjectionHostOptions = append(decl.ProjectionHostOptions, extra...)
	sys, err := system.New(ctx, decl, SQLiteDeployment(dsn))
	if err != nil {
		return nil, err
	}
	if err := sys.Start(ctx); err != nil {
		_ = sys.Close() //cqrs-lint:ignore(C023) deliberate cleanup idiom: best-effort close; the primary error/drain owns reporting
		return nil, err
	}
	return sys, nil
}

// NewThreadsSystem boots a minimal system over the thread aggregate at
// dsn — the batteries' boot and the seam tests' composition helper
// (production composes through internal/app's named provider).
func NewThreadsSystem(ctx context.Context, dsn string) (*system.System, error) {
	sys, err := bootSystem(ctx, Domain(ThreadsDomainDecl()), dsn, testBackoff())
	if err != nil {
		return nil, errorfamily.WrapInfrastructuref(err, "cqrs.threads_boot", "boot thread system at %s", dsn)
	}
	return sys, nil
}

// NewCoreSystem boots one system over the retention-swept core
// (threads, faxes, transcripts, notes, reviews, contacts, snippets,
// dial) — the test compositions' helper: ONE journal per composition,
// every gate over it (a second system would split-brain pushes away
// from writes).
func NewCoreSystem(ctx context.Context, dsn string) (*system.System, error) {
	decl := Domain(ThreadsDomainDecl(), FaxesDomainDecl(), TranscriptsDomainDecl(), NotesDomainDecl(), ReviewsDomainDecl(), ContactsDomainDecl(), SnippetsDomainDecl(), DialDomainDecl(), PushDevicesDomainDecl(), AgentAuditDomainDecl())
	sys, err := bootSystem(ctx, decl, dsn, testBackoff())
	if err != nil {
		return nil, errorfamily.WrapInfrastructuref(err, "cqrs.core_boot", "boot core system at %s", dsn)
	}
	return sys, nil
}
