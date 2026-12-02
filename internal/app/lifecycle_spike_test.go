package app

import (
	"context"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/commandlifecycle/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
	"github.com/larsartmann/webphone/internal/config"
	cqrsdomain "github.com/larsartmann/webphone/internal/cqrs"
	"github.com/larsartmann/webphone/internal/domain"
)

// TestCommandLifecycleSpikeMeasuresJournalGrowth is the T13 SPIKE
// (2026-12-02 leverage train): it wires the library's command lifecycle
// recorder over the production composition, runs a small workload and
// PINS the measured numbers so the GO/NO-GO ruling reads facts:
//
//   - two lifecycle events per successful command (received, completed),
//   - ONE journal stream PER COMMAND (stream type CommandLifecycle/<id>),
//
// so lifecycle history grows with command count, never with aggregate
// count — and no aggregate's retention trim reaches those streams.
func TestCommandLifecycleSpikeMeasuresJournalGrowth(t *testing.T) {
	ctx := context.Background()
	svc, err := newCqrs(config.Config{DataDir: t.TempDir()}, quietLog(), testDomainForDispatch())
	if err != nil {
		t.Fatalf("boot: %v", err)
	}
	defer svc.Shutdown()
	lifecycle := system.WithCommandLifecycle(svc.Sys.EventStore())
	svc.Sys.UseCommandMiddleware(lifecycle.OuterMiddleware, lifecycle.AttemptMiddleware)

	snippets := cqrsdomain.NewSnippets(svc.Sys)
	owner, err := domain.ParseExtension("1001")
	if err != nil {
		t.Fatalf("owner: %v", err)
	}
	const commands = 10
	for range commands {
		if err := snippets.Save(ctx, domain.Snippet{ID: domain.GenerateSnippetID(), Owner: owner}); err != nil {
			t.Fatalf("save: %v", err)
		}
	}
	journal, ok := svc.Sys.EventStore().(event.Journal)
	if !ok {
		t.Fatal("event store is not a Journal")
	}
	events, err := journal.ReadAll(ctx)
	if err != nil {
		t.Fatalf("read journal: %v", err)
	}
	counts := map[string]int{}
	streams := map[string]bool{}
	payloadBytes := 0
	for _, evt := range events {
		counts[string(evt.Type())]++
		streams[evt.StreamID().Get()] = true
		payloadBytes += len(evt.Payload())
	}
	if counts[string(commandlifecycle.TypeReceived)] != commands || counts[string(commandlifecycle.TypeCompleted)] != commands {
		t.Fatalf("lifecycle events = %v, want %d received + %d completed", counts, commands, commands)
	}
	// Every lifecycle stream holds exactly its own command's events.
	if len(streams) != 2*commands {
		t.Fatalf("journal streams = %d, want %d (one aggregate + one lifecycle stream per command)", len(streams), 2*commands)
	}
	t.Logf("T13 spike: %d commands -> %d journal events, %d streams, %d payload bytes (~%d bytes/command)",
		commands, len(events), len(streams), payloadBytes, payloadBytes/commands)
}
