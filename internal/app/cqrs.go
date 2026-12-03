// CqrsService adapts the go-cqrs-lite system composition root to the
// container's lifecycle contract (SUPERB plan Phase 1; the composition
// contract is docs/planning/2026-11-08_cqrs-composition-contract.md).
// system.New does NOT replace this package's injector — it runs INSIDE
// it as ONE named eager service, exactly like "sqlite" and "metaengine":
// the container keeps owning object lifetime, the System keeps owning
// its internal engines, and system.db stays engine-owned (the two-file
// spirit: its DDL never meets webphone's hand ladder).
package app

import (
	"context"
	"database/sql"
	"log/slog"
	"path/filepath"
	"sync"
	"time"

	"github.com/larsartmann/go-cqrs-lite/projectionhost/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
	"github.com/larsartmann/go-error-family"
	"github.com/samber/do/v2"
	_ "modernc.org/sqlite" // registers the "sqlite" driver for the DLQ handle

	"github.com/larsartmann/webphone/internal/config"
	cqrsdomain "github.com/larsartmann/webphone/internal/cqrs"
	"github.com/larsartmann/webphone/internal/server/platform"
)

// cqrsGracefulCloseBound caps GracefulClose's drain at shutdown: the
// HTTP drain has already waited out in-flight dispatches, so this bound
// only guards a wedged projection worker from stretching restarts.
const cqrsGracefulCloseBound = 10 * time.Second

// cqrsDLQThreshold is the per-event failure count before a poison
// event is dead-lettered and the checkpoint advances past it.
const cqrsDLQThreshold = 3

// CqrsService adapts *system.System to the container's lifecycle
// contract. Shutdown runs GracefulClose (drain, then close) and closes
// the DLQ's own database handle; both are idempotent at this seam.
type CqrsService struct {
	Sys *system.System
	// DLQ is the poison-event store wired into the projection host;
	// readable for the operator surface later phases own (A12+).
	DLQ projectionhost.DeadLetterStore

	dlqDB *sql.DB
	log   *slog.Logger

	startMu         sync.Mutex
	started         bool
	shutdown        bool
	shutdownM       sync.Mutex
	dialsOnce       sync.Once
	dials           *cqrsdomain.DialWindows
	snippetsOnce    sync.Once
	snippets        *cqrsdomain.Snippets
	enrollOnce      sync.Once
	enroll          *cqrsdomain.EnrollTokens
	auditOnce       sync.Once
	audit           *cqrsdomain.AgentAudit
	pushOnce        sync.Once
	pushDevices     *cqrsdomain.PushDevices
	threadsOnce     sync.Once
	threads         *cqrsdomain.Threads
	faxesOnce       sync.Once
	faxes           *cqrsdomain.Faxes
	contactsOnce    sync.Once
	contacts        *cqrsdomain.Contacts
	transcriptsOnce sync.Once
	transcripts     *cqrsdomain.Transcripts
	notesOnce       sync.Once
	notes           *cqrsdomain.Notes
	reviewsOnce     sync.Once
	reviews         *cqrsdomain.Reviews
	obs             *observabilitySeam
}

// NewCqrs builds the system composition root over <dataDir>/system.db:
// ONE sqlite engine, TWO instances on it (source-of-truth + projections
// — journal, projections, dedup, checkpoints, snapshots and DLQ all in
// the one file, the spike-proven topology), WAL pragmas matching
// webphone's sqlite posture. The domain carries the dial aggregate
// since Phase 2 (SUPERB): commands, decider, and the journal
// projections the gate reads.
func NewCqrs(cfg config.Config, log *slog.Logger) (*CqrsService, error) {
	decl := cqrsdomain.FullDomain()
	return newCqrs(cfg, log, decl)
}

// Dials builds (once) the dispatch-backed dial-gate service — the SAME
// surface the engine-backed store exposed, now answering from the
// journal's decisions.
func (s *CqrsService) Dials() *cqrsdomain.DialWindows {
	s.dialsOnce.Do(func() { s.dials = cqrsdomain.NewDialWindows(s.Sys) })
	return s.dials
}

// SnippetsSvc builds (once) the dispatch-backed snippet service.
func (s *CqrsService) SnippetsSvc() *cqrsdomain.Snippets {
	s.snippetsOnce.Do(func() { s.snippets = cqrsdomain.NewSnippets(s.Sys) })
	return s.snippets
}

// EnrollSvc builds (once) the dispatch-backed enrollment-token store
// — the seam the userauth door consumes (SUPERB Phase 3, A22).
func (s *CqrsService) EnrollSvc() *cqrsdomain.EnrollTokens {
	s.enrollOnce.Do(func() { s.enroll = cqrsdomain.NewEnrollTokens(s.Sys) })
	return s.enroll
}

// AgentAuditSvc builds (once) the dispatch-backed agent-audit store
// — the dual-write target of the agentAudit journal line (SUPERB
// Phase 3, A23).
func (s *CqrsService) AgentAuditSvc() *cqrsdomain.AgentAudit {
	s.auditOnce.Do(func() { s.audit = cqrsdomain.NewAgentAudit(s.Sys) })
	return s.audit
}

// PushDevicesSvc builds (once) the dispatch-backed registered-device
// store — the ring lane's fan-out source (SUPERB Phase 3, A24).
func (s *CqrsService) PushDevicesSvc() *cqrsdomain.PushDevices {
	s.pushOnce.Do(func() { s.pushDevices = cqrsdomain.NewPushDevices(s.Sys) })
	return s.pushDevices
}

// ThreadsSvc builds (once) the dispatch-backed thread store (the core
// streams, SUPERB Phase 5): the same contract the SQL store served,
// answered by the journal.
func (s *CqrsService) ThreadsSvc() *cqrsdomain.Threads {
	s.threadsOnce.Do(func() { s.threads = cqrsdomain.NewThreads(s.Sys) })
	return s.threads
}

// FaxesSvc builds (once) the dispatch-backed fax store — the SAME
// surface the engine-backed store exposed, now answering from the
// journal's decisions (SUPERB Phase 6, A39).
func (s *CqrsService) FaxesSvc() *cqrsdomain.Faxes {
	s.faxesOnce.Do(func() { s.faxes = cqrsdomain.NewFaxes(s.Sys) })
	return s.faxes
}

// ContactsSvc builds (once) the dispatch-backed personal-contacts
// store (SUPERB Phase 4, A26).
func (s *CqrsService) ContactsSvc() *cqrsdomain.Contacts {
	s.contactsOnce.Do(func() { s.contacts = cqrsdomain.NewContacts(s.Sys) })
	return s.contacts
}

// TranscriptsSvc builds (once) the dispatch-backed transcript store
// (SUPERB Phase 4, A27).
func (s *CqrsService) TranscriptsSvc() *cqrsdomain.Transcripts {
	s.transcriptsOnce.Do(func() { s.transcripts = cqrsdomain.NewTranscripts(s.Sys) })
	return s.transcripts
}

// NotesSvc builds (once) the dispatch-backed post-call-note store
// (SUPERB Phase 4, A28).
func (s *CqrsService) NotesSvc() *cqrsdomain.Notes {
	s.notesOnce.Do(func() { s.notes = cqrsdomain.NewNotes(s.Sys) })
	return s.notes
}

// ReviewsSvc builds (once) the dispatch-backed post-call-review
// store (SUPERB Phase 4, A28).
func (s *CqrsService) ReviewsSvc() *cqrsdomain.Reviews {
	s.reviewsOnce.Do(func() { s.reviews = cqrsdomain.NewReviews(s.Sys) })
	return s.reviews
}

// CQRSMetrics exposes the observability seam's Prometheus families for
// the /metrics exposition; nil when observability is off (a true nil
// interface, the typed-nil lesson).
func (s *CqrsService) CQRSMetrics() platform.MetricsAppender {
	if s.obs == nil {
		return nil
	}
	return s.obs
}

// afterSystemComposed lets a test fail a build right after the System
// composed — the last step no config can make fail deterministically.
var afterSystemComposed func(*system.System) error

// newCqrs is the construction seam tests (and, from Phase 2 on, the
// real domain registration) ride: same deployment shape, swappable
// domain config.
func newCqrs(cfg config.Config, log *slog.Logger, domain system.DomainConfig) (*CqrsService, error) {
	ctx := context.Background()
	dsn := filepath.Join(cfg.DataDir, "system.db")

	// The DLQ store needs a *sql.DB the System never exposes (engines
	// own their handles), so it rides a second modernc connection to
	// the SAME file — WAL absorbs the second writer and the table is
	// projectionhost's own DDL, not webphone SQL. Opened BEFORE
	// system.New because ProjectionHostOptions are consumed during
	// construction; modernc creates the file if the System has not yet.
	dlqDB, err := sql.Open("sqlite", dsn+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, errorfamily.WrapInfrastructuref(err, "cqrs.dlq", "open dead-letter handle on %s", dsn)
	}
	dlq, err := projectionhost.NewSQLiteDeadLetterStore(ctx, dlqDB)
	if err != nil {
		_ = dlqDB.Close() //cqrs-lint:ignore(C023) deliberate cleanup idiom: best-effort close; the primary error/drain owns reporting
		return nil, errorfamily.WrapInfrastructuref(err, "cqrs.dlq", "bootstrap dead-letter store")
	}

	deployment := cqrsdomain.SQLiteDeployment(dsn)

	domain.ProjectionHostOptions = append(domain.ProjectionHostOptions,
		// The host writes through the logging decorator (poison landings
		// WARN); the raw store stays on CqrsService.DLQ for the admin
		// reads (boot depth check, future replay tooling).
		projectionhost.WithDeadLetterStore(loggingDeadLetterStore{DeadLetterStore: dlq, log: log}, cqrsDLQThreshold),
		projectionhost.WithLogger(log),
	)

	sys, err := system.New(ctx, domain, deployment)
	if err != nil {
		_ = dlqDB.Close() //cqrs-lint:ignore(C023) deliberate cleanup idiom: best-effort close; the primary error/drain owns reporting
		return nil, errorfamily.WrapInfrastructuref(err, "cqrs.open", "compose system over %s", dsn)
	}
	// The container cannot clean up a provider that errored, so every
	// later failure closes the composed System and its handle here.
	fail := func(err error) error {
		_ = sys.GracefulClose(ctx) //cqrs-lint:ignore(C023) deliberate cleanup idiom: best-effort close; the primary error owns reporting
		_ = dlqDB.Close()          //cqrs-lint:ignore(C023) deliberate cleanup idiom: best-effort close; the primary error owns reporting
		return err
	}
	if err := hardenDispatch(sys, log); err != nil {
		return nil, fail(errorfamily.WrapInfrastructuref(err, "cqrs.dispatch_middleware", "install the command resilience chain"))
	}
	obs, err := buildObservability(cfg.Observability, log)
	if err != nil {
		return nil, fail(err)
	}
	if obs != nil {
		if err := obs.install(sys); err != nil {
			if shutdownErr := obs.Shutdown(ctx); shutdownErr != nil {
				log.Warn("observability shutdown after a failed install", "error", shutdownErr)
			}
			return nil, fail(err)
		}
	}
	if afterSystemComposed != nil {
		if err := afterSystemComposed(sys); err != nil {
			return nil, fail(err)
		}
	}
	if domain.Commands == nil && len(domain.Projections) == 0 {
		log.Warn("cqrs hollow root", "reason", "phase 1 plumbing — first aggregate lands in phase 2")
	}
	return &CqrsService{Sys: sys, DLQ: dlq, dlqDB: dlqDB, log: log, obs: obs}, nil
}

// Start boots the projection workers and managed timers, ONCE:
// system.Start is once-only (ErrAlreadyStarted), so the adapter latches
// it — a second App.Start must not red-tip the System.
func (s *CqrsService) Start(ctx context.Context) error {
	s.startMu.Lock()
	defer s.startMu.Unlock()
	if s.started {
		return nil
	}
	if err := s.Sys.Start(ctx); err != nil {
		return errorfamily.WrapInfrastructuref(err, "cqrs.start", "start system workers")
	}
	s.started = true
	warnDLQDepth(ctx, s.DLQ, s.log)
	return nil
}

// Shutdown drains the System (GracefulClose under a 10s bound: workers
// first, then engines) and closes the DLQ handle. Idempotent at this
// seam; the container cascade owns when it runs (App.Shutdown →
// injector.Shutdown), always AFTER the HTTP drain.
func (s *CqrsService) Shutdown() error {
	s.shutdownM.Lock()
	defer s.shutdownM.Unlock()
	if s.shutdown {
		return nil
	}
	s.shutdown = true

	ctx, cancel := context.WithTimeout(context.Background(), cqrsGracefulCloseBound)
	defer cancel()
	err := s.Sys.GracefulClose(ctx)
	if closeErr := s.dlqDB.Close(); closeErr != nil {
		s.log.Warn("cqrs dead-letter handle close failed", "error", closeErr)
	}
	// The providers flush AFTER the system drained (traces last: a late
	// span still lands).
	if obsErr := s.obs.Shutdown(ctx); obsErr != nil {
		s.log.Warn("cqrs observability shutdown failed", "error", obsErr)
	}
	return err
}

// HealthCheck is the journal's verdict: a FAILED projection worker
// (terminal), then the system's own health. Deliberately nothing about
// "lag": WorkerState.Lag is the time since the last processed event, so
// a quiet system would read as stale.
func (s *CqrsService) HealthCheck(ctx context.Context) error {
	if err := cqrsWorkerTriage(s.Sys.WorkerStatus()); err != nil {
		return err
	}
	if err := s.Sys.HealthCheck(ctx); err != nil {
		return errorfamily.WrapInfrastructuref(err, "cqrs.engine", "system engine health")
	}
	return nil
}

// cqrsWorkerTriage names a worker that exhausted its restart budget —
// the operator's way from a 503 body to the wedged component. It runs
// first so the alarm carries this package's code and message; every
// other status (idle, running, live, backoff, draining, stopped) is a
// phase or a transient a 60 s alarm must not page on.
func cqrsWorkerTriage(workers []projectionhost.WorkerState) error {
	for _, w := range workers {
		if w.Status == projectionhost.WorkerFailed {
			return errorfamily.Newf(errorfamily.Infrastructure, "cqrs.worker_failed",
				"projection worker %q failed (last error: %s)", w.Name, w.LastError)
		}
	}
	return nil
}

// isShutdown reports whether the shutdown latch has fired (test
// observability into the cascade's reach).
func (s *CqrsService) isShutdown() bool {
	s.shutdownM.Lock()
	defer s.shutdownM.Unlock()
	return s.shutdown
}

// cqrsProviderName is the injector name the probe discovers health by
// (contract §2: named "cqrs", eager, fail-fast).
const cqrsProviderName = "cqrs"

// registerCqrs wires the named provider; called from New so the
// registration sits beside its siblings in the composition root.
func registerCqrs(injector do.Injector, cfg config.Config, log *slog.Logger) {
	//samber-linter:allow hw-4 eagerly resolved via InvokeNamed in New
	do.ProvideNamed(injector, cqrsProviderName, func(do.Injector) (*CqrsService, error) {
		return NewCqrs(cfg, log)
	})
}
