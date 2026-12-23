package app

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
	"github.com/larsartmann/go-cqrs-lite/middleware/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
	idempotency "github.com/larsartmann/go-idempotency"
)

// commandIdemCollection is the engine dedup collection behind the
// dispatcher's keyed command idempotency — the SAME CAS home as the
// hooks and calls windows (system.db), its own namespace.
const commandIdemCollection = "command_idem"

// commandIdempotencyTTL bounds how long a client idempotency key is
// remembered; it mirrors the hooks lane's window.
const commandIdempotencyTTL = time.Hour

// clientKeyMetadata is the custom command metadata key a handler sets
// to make a dispatch idempotent across client retries: same key, same
// verdict, one journal write.
const clientKeyMetadata command.MetadataKey = "webphone.idempotency_key"

// WithClientIdempotencyKey arms keyed idempotency on a traced command.
func WithClientIdempotencyKey(key string) command.Option {
	return command.WithCustomMetadata(string(clientKeyMetadata), key)
}

// clientKeyExtractor is the idempotency middleware's key source: a
// command answers its client key, or empty for pass-through. The
// minted command id is deliberately NOT the key — every dispatch mints
// a fresh id, so it never fires, and a recorded failed attempt would
// poison the retry middleware's next attempt.
func clientKeyExtractor(cmd command.Command) string {
	carrier, ok := cmd.(interface{ Metadata() command.Metadata })
	if !ok {
		return ""
	}
	return carrier.Metadata().Custom[clientKeyMetadata]
}

// dedupIdempotencyStore adapts the engine's CAS window to the
// middleware's Store contract (the names differ; the composition root
// is the one place that may see both). collection names the keys'
// namespace on the system's one CAS home: the command window and the
// call-log ingest's claims are two namespaces on one store.
type dedupIdempotencyStore struct {
	store      metaengine.DedupStore
	collection string
}

var _ idempotency.Store = dedupIdempotencyStore{}

func (s dedupIdempotencyStore) Seen(ctx context.Context, key string) (bool, error) {
	return s.store.DedupSeen(ctx, s.collection, key, time.Now())
}

func (s dedupIdempotencyStore) Record(ctx context.Context, key string, ttl time.Duration) error {
	_, err := s.store.DedupCheckAndRecord(ctx, s.collection, key, ttl, time.Now())
	return err
}

func (s dedupIdempotencyStore) CheckAndRecord(ctx context.Context, key string, ttl time.Duration) error {
	duplicate, err := s.store.DedupCheckAndRecord(ctx, s.collection, key, ttl, time.Now())
	if err != nil {
		return err
	}
	if duplicate {
		return idempotency.ErrDuplicate
	}
	return nil
}

// IsDuplicateCommand reports a replayed client idempotency key on a
// dispatch error.
func IsDuplicateCommand(err error) bool {
	return errors.Is(err, idempotency.ErrDuplicate)
}

// commandResilience is the dispatcher middleware chain, outer to inner:
// recovery (a panicking decider answers an error, never crashes the
// request), retry (Transient failures only; a rejection is the domain's
// answer), keyed idempotency (innermost, so a retry of the SAME attempt
// never reads its own record as a duplicate).
func commandResilience(log *slog.Logger, store idempotency.Store) []command.Middleware {
	retry := middleware.DefaultRetryConfig()
	retry.OnDeadLetter = func(ctx context.Context, entry middleware.DeadLetterEntry) {
		log.Warn("command dispatch exhausted its retries",
			"command", entry.Type, "stream", entry.StreamID.String(), "error", entry.Error)
	}
	return []command.Middleware{
		middleware.CommandRecovery(middleware.WithLogger(log)),
		middleware.CommandRetry(retry, middleware.WithLogger(log)),
		middleware.CommandIdempotency(store, commandIdempotencyTTL, clientKeyExtractor),
	}
}

// hardenDispatch installs the resilience chain on a booted system's
// command dispatcher. Called right after system.New in every production
// composition; the dedup capability is asserted, not discovered.
func hardenDispatch(sys *system.System, log *slog.Logger) error {
	dedup, err := sys.Dedup()
	if err != nil {
		return err
	}
	sys.UseCommandMiddleware(commandResilience(log, dedupIdempotencyStore{store: dedup, collection: commandIdemCollection})...)
	return nil
}
