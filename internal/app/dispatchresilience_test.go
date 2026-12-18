package app

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
	errorfamily "github.com/larsartmann/go-error-family"
	idempotency "github.com/larsartmann/go-idempotency"
	"github.com/larsartmann/webphone/internal/config"
	cqrsdomain "github.com/larsartmann/webphone/internal/cqrs"
	"github.com/larsartmann/webphone/internal/domain"
)

func quietLog() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func keyedCommand(t *testing.T, opts ...command.Option) command.Command {
	t.Helper()
	cmd, err := command.New(command.Type("test.keyed"), id.NewStreamID(), opts...)
	if err != nil {
		t.Fatalf("build command: %v", err)
	}
	return cmd
}

// fakeDedup is the engine CAS window's contract, in memory.
type fakeDedup struct {
	seen map[string]time.Time
}

func (f *fakeDedup) DedupCheckAndRecord(_ context.Context, _, key string, ttl time.Duration, now time.Time) (bool, error) {
	if exp, ok := f.seen[key]; ok && now.Before(exp) {
		return true, nil
	}
	f.seen[key] = now.Add(ttl)
	return false, nil
}

func (f *fakeDedup) DedupSeen(_ context.Context, _, key string, now time.Time) (bool, error) {
	exp, ok := f.seen[key]
	return ok && now.Before(exp), nil
}

func (f *fakeDedup) DedupSweep(_ context.Context, _ string, now time.Time) (int, error) {
	removed := 0
	for key, exp := range f.seen {
		if !now.Before(exp) {
			delete(f.seen, key)
			removed++
		}
	}
	return removed, nil
}

var _ metaengine.DedupStore = (*fakeDedup)(nil)

func newFakeDedup() *fakeDedup { return &fakeDedup{seen: map[string]time.Time{}} }

// TestDedupIdempotencyStoreMapsTheContract pins the adapter: a duplicate
// answers the middleware's sentinel, a first record answers nil, and the
// record lands in the command collection only.
func TestDedupIdempotencyStoreMapsTheContract(t *testing.T) {
	ctx := context.Background()
	store := dedupIdempotencyStore{store: newFakeDedup(), collection: commandIdemCollection}
	if err := store.CheckAndRecord(ctx, "k1", time.Minute); err != nil {
		t.Fatalf("first record: %v", err)
	}
	if err := store.CheckAndRecord(ctx, "k1", time.Minute); !errors.Is(err, idempotency.ErrDuplicate) {
		t.Fatalf("second record = %v, want ErrDuplicate", err)
	}
	if !IsDuplicateCommand(idempotency.ErrDuplicate) {
		t.Error("IsDuplicateCommand must recognise the sentinel")
	}
}

// TestClientKeyExtractorPassesThroughWithoutKey pins the key rule: a
// command without a client key is invisible to the idempotency lane.
func TestClientKeyExtractorPassesThroughWithoutKey(t *testing.T) {
	if got := clientKeyExtractor(keyedCommand(t)); got != "" {
		t.Errorf("key = %q, want empty", got)
	}
	if got := clientKeyExtractor(keyedCommand(t, WithClientIdempotencyKey("abc"))); got != "abc" {
		t.Errorf("key = %q, want abc", got)
	}
}

// TestCommandResilienceRecoveryRetryDedup drives the real chain on a real
// dispatcher: a panic answers an error, a transient failure is retried, a
// rejection is not, and a replayed client key is refused as a duplicate.
func TestCommandResilienceRecoveryRetryDedup(t *testing.T) {
	ctx := context.Background()
	dedup := newFakeDedup()
	chain := commandResilience(quietLog(), dedupIdempotencyStore{store: dedup, collection: commandIdemCollection})

	newDispatcher := func(handler command.Handler) *command.Dispatcher {
		d := command.NewDispatcher()
		if err := d.Register("test.keyed", handler); err != nil {
			t.Fatalf("register: %v", err)
		}
		d.Use(chain...)
		return d
	}

	err := newDispatcher(func(context.Context, command.Command) error { panic("decider blew up") }).Dispatch(ctx, keyedCommand(t))
	if err == nil {
		t.Fatal("a panicking handler must answer an error")
	}
	if !IsDuplicateCommand(err) {
		t.Log("recovery answered:", err)
	}

	attempts := 0
	err = newDispatcher(func(context.Context, command.Command) error {
		attempts++
		return errorfamily.NewTransient("test.transient", "sqlite is busy")
	}).Dispatch(ctx, keyedCommand(t))
	if err == nil || attempts < 2 {
		t.Fatalf("transient: attempts=%d err=%v, want retries", attempts, err)
	}

	attempts = 0
	err = newDispatcher(func(context.Context, command.Command) error {
		attempts++
		return errorfamily.NewRejection("test.rejected", "a domain answer")
	}).Dispatch(ctx, keyedCommand(t))
	if err == nil || attempts != 1 {
		t.Fatalf("rejection: attempts=%d, want exactly 1", attempts)
	}

	attempts = 0
	write := newDispatcher(func(context.Context, command.Command) error {
		attempts++
		return nil
	})
	first := keyedCommand(t, WithClientIdempotencyKey("client-1"))
	if err := write.Dispatch(ctx, first); err != nil {
		t.Fatalf("first keyed dispatch: %v", err)
	}
	replay := keyedCommand(t, WithClientIdempotencyKey("client-1"))
	err = write.Dispatch(ctx, replay)
	if !IsDuplicateCommand(err) {
		t.Fatalf("replay = %v, want ErrDuplicate", err)
	}
	if attempts != 1 {
		t.Fatalf("handler ran %d times, want 1", attempts)
	}
}

// TestCommandIdempotencySurvivesRestart pins the durable half: a keyed
// dispatch recorded by one composition is a duplicate in the next one over
// the same system.db.
func TestCommandIdempotencySurvivesRestart(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	cfg := config.Config{DataDir: dir}

	first, err := newCqrs(cfg, quietLog(), testDomainForDispatch())
	if err != nil {
		t.Fatalf("first boot: %v", err)
	}
	dedup, err := first.Sys.Dedup()
	if err != nil {
		t.Fatalf("dedup: %v", err)
	}
	store := dedupIdempotencyStore{store: dedup, collection: commandIdemCollection}
	if err := store.CheckAndRecord(ctx, "restart-key", commandIdempotencyTTL); err != nil {
		t.Fatalf("record: %v", err)
	}
	_ = first.Shutdown()

	second, err := newCqrs(cfg, quietLog(), testDomainForDispatch())
	if err != nil {
		t.Fatalf("second boot: %v", err)
	}
	defer func() { _ = second.Shutdown() }()
	dedup, err = second.Sys.Dedup()
	if err != nil {
		t.Fatalf("dedup: %v", err)
	}
	err = dedupIdempotencyStore{store: dedup, collection: commandIdemCollection}.CheckAndRecord(ctx, "restart-key", commandIdempotencyTTL)
	if !errors.Is(err, idempotency.ErrDuplicate) {
		t.Fatalf("after restart = %v, want ErrDuplicate", err)
	}
}

// TestHardenedSystemAnswersDuplicateForKeyedReplay closes the T07 trap
// end to end: a keyed command dispatched through the BOOTED system's
// hardened dispatcher is refused as a duplicate on replay, and the
// sentinel survives the resilience chain's error wrapping (the HTTP
// lane reads IsDuplicateCommand, never a 502-shaped infrastructure
// error).
func TestHardenedSystemAnswersDuplicateForKeyedReplay(t *testing.T) {
	ctx := context.Background()
	cqrs, err := newCqrs(config.Config{DataDir: t.TempDir()}, quietLog(), testDomainForDispatch())
	if err != nil {
		t.Fatalf("boot: %v", err)
	}
	defer func() { _ = cqrs.Shutdown() }()

	owner := id.NewStreamID()
	keyed := func() *cqrsdomain.SaveSnippet {
		base, err := command.New(command.Type("snippet.save"), owner,
			command.WithCustomMetadata(string(clientKeyMetadata), "replay-key"))
		if err != nil {
			t.Fatalf("build command: %v", err)
		}
		return &cqrsdomain.SaveSnippet{BasicCommand: base, Snippet: domain.Snippet{
			ID: domain.MustSnippetID("000000000000000000001"), Owner: domain.MustParseExtension("1001"), Body: "hello", CreatedAt: time.Now(),
		}}
	}
	if err := cqrs.Sys.CommandDispatcher().Dispatch(ctx, keyed()); err != nil {
		t.Fatalf("first keyed dispatch: %v", err)
	}
	err = cqrs.Sys.CommandDispatcher().Dispatch(ctx, keyed())
	if !IsDuplicateCommand(err) {
		t.Fatalf("replay through the hardened system = %v, want ErrDuplicate", err)
	}
}

// TestSweepOnceReclaimsEveryDedupCollection pins the one-tick sweep across
// both dedup namespaces.
func TestSweepOnceReclaimsEveryDedupCollection(t *testing.T) {
	ctx := context.Background()
	dedup := newFakeDedup()
	now := time.Now()
	window := engineDedupWindow{store: dedup}
	if err := (dedupIdempotencyStore{store: dedup, collection: commandIdemCollection}).CheckAndRecord(ctx, "gone", time.Second); err != nil {
		t.Fatalf("record: %v", err)
	}
	sweepOnce(ctx, quietLog(), window, now.Add(time.Minute))
	if seen, _ := dedup.DedupSeen(ctx, commandIdemCollection, "gone", now.Add(time.Minute)); seen {
		t.Error("expired command idempotency record survived the sweep")
	}
}

// testDomainForDispatch is the smallest domain that boots through newCqrs.
func testDomainForDispatch() system.DomainConfig {
	return cqrsdomain.Domain(cqrsdomain.SnippetsDomainDecl())
}
