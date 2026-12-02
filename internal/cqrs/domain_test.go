package cqrs

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/schema/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"

	"github.com/larsartmann/webphone/internal/domain"
)

type mergeEvoView struct {
	ID string `json:"id"`
}

func decoderA(string, []byte) (any, error) { return nil, nil }

func decoderB(event.Event) (any, error) { return nil, nil }

func TestDomainMergeCarriesEveryField(t *testing.T) {
	var order []string
	first := system.DomainConfig{
		Commands:    func(*system.System) { order = append(order, "commands-1") },
		Queries:     func(*system.System) { order = append(order, "queries-1") },
		Timers:      func(*system.System) { order = append(order, "timers-1") },
		Projections: []system.ProjectionDeclaration{system.Lookup[mergeEvoView]("a").Done()},
		Evolutions: []system.EvolutionSpec{
			system.OnEvolution(system.Evolve[mergeEvoView]("evo_a"), "merge.a", struct{}{}).Done(),
		},
		Events:                  []event.Type{"merge.a"},
		Schema:                  []schema.EventSchema{schema.Event("merge.a", 1)},
		Middleware:              []command.Middleware{func(command.Handler) command.Handler { return nil }},
		StampSchemaFingerprints: true,
		ProjectionDecoder:       decoderA,
		ShutdownDependencies: []system.ShutdownDependency{
			{Before: "projections", After: "primary"},
		},
	}
	second := system.DomainConfig{
		Commands:                  func(*system.System) { order = append(order, "commands-2") },
		Projections:               []system.ProjectionDeclaration{system.Lookup[mergeEvoView]("b").Done()},
		Events:                    []event.Type{"merge.b"},
		DisableCoeffectValidation: true,
		ProjectionEventDecoder:    decoderB,
		ProjectionHostOptions:     nil,
	}

	merged := Domain(first, second)

	typ := reflect.TypeOf(system.DomainConfig{})
	value := reflect.ValueOf(merged)
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		switch field.Name {
		case "ProjectionHostOptions", "ProjectionTypeDecoder", "CheckpointStore":
			continue
		case "Schema":
			if value.Field(i).IsZero() {
				continue
			}
			t.Error("DomainConfig.Schema must be validated, not armed (the trim surfaces need the raw store)")
			continue
		}
		if value.Field(i).IsZero() {
			t.Errorf("DomainConfig.%s dropped by Domain", field.Name)
		}
	}

	merged.Commands(nil)
	merged.Queries(nil)
	merged.Timers(nil)
	if got, want := strings.Join(order, ","), "commands-1,commands-2,queries-1,timers-1"; got != want {
		t.Errorf("handler order = %q, want %q", got, want)
	}
	if !merged.StampSchemaFingerprints || !merged.DisableCoeffectValidation {
		t.Error("flags must OR across decls")
	}
	if len(merged.Projections) != 2 || len(merged.Events) != 2 {
		t.Errorf("slice fields must concatenate: projections=%d events=%d", len(merged.Projections), len(merged.Events))
	}
}

// TestDomainMergeRejectsDoubleSetSingles pins the fail-fast miswire: two
// decls naming a decoder or checkpoint store panic at composition.
func TestDomainMergeRejectsDoubleSetSingles(t *testing.T) {
	cases := map[string]func() system.DomainConfig{
		"ProjectionDecoder": func() system.DomainConfig {
			return Domain(
				system.DomainConfig{ProjectionDecoder: decoderA},
				system.DomainConfig{ProjectionDecoder: decoderA},
			)
		},
		"ProjectionEventDecoder": func() system.DomainConfig {
			return Domain(
				system.DomainConfig{ProjectionEventDecoder: decoderB},
				system.DomainConfig{ProjectionEventDecoder: decoderB},
			)
		},
	}
	for name, merge := range cases {
		func() {
			defer func() {
				r := recover()
				if r == nil {
					t.Errorf("%s: expected a panic", name)
					return
				}
				if msg, ok := r.(string); !ok || !strings.Contains(msg, name) {
					t.Errorf("%s: panic = %v, want it to name the field", name, r)
				}
			}()
			_ = merge()
		}()
	}
}

// TestJournalSchemasDeclareEveryStreamEventType pins the boot-time contract
// behind rule E021: every type in every `*StreamEventTypes` vocabulary has a
// schema declaration in the merged Domain, so the upcast ladder is ready.
func TestJournalSchemasDeclareEveryStreamEventType(t *testing.T) {
	vocabularies := map[string][]event.Type{
		"threads":     threadStreamEventTypes,
		"faxes":       faxStreamEventTypes,
		"transcripts": transcriptStreamEventTypes,
		"contacts":    contactStreamEventTypes,
		"dial":        dialStreamEventTypes,
		"enroll":      enrollStreamEventTypes,
		"notes":       notesStreamEventTypes,
		"reviews":     reviewStreamEventTypes,
		"agentAudit":  agentAuditStreamEventTypes,
		"snippets":    snippetStreamEventTypes,
		"pushDevices": pushDeviceStreamEventTypes,
	}
	merged := Domain(ThreadsDomainDecl(), FaxesDomainDecl(), TranscriptsDomainDecl(), NotesDomainDecl(),
		ReviewsDomainDecl(), ContactsDomainDecl(), SnippetsDomainDecl(), DialDomainDecl(),
		PushDevicesDomainDecl(), AgentAuditDomainDecl(), EnrollDomainDecl())

	declared := make(map[event.Type]schema.EventSchema, len(merged.Schema))
	for _, decl := range merged.Schema {
		if _, dup := declared[decl.Type()]; dup {
			t.Errorf("event type %q declared twice", decl.Type())
		}
		declared[decl.Type()] = decl
	}
	total := 0
	for name, types := range vocabularies {
		for _, eventType := range types {
			total++
			decl, ok := declared[eventType]
			if !ok {
				t.Errorf("%s: event type %q has no schema declaration", name, eventType)
				continue
			}
			if decl.CurrentVersion() != journalSchemaVersion {
				t.Errorf("%s: event type %q declares version %d, want %d", name, eventType, decl.CurrentVersion(), journalSchemaVersion)
			}
		}
	}
	if extra := len(declared) - total; extra != 0 {
		t.Errorf("%d schema declarations name no journal event type", extra)
	}
}

// TestJournalSchemaUpcastsOlderPayloads is the upcaster smoke: a v1 payload
// stored under an older field name reads back in its declared current shape.
func TestJournalSchemaUpcastsOlderPayloads(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	eventType := schemaType[domain.MessageAppended]()
	decls, err := system.SchemaEvent[domain.MessageAppended](system.Schemas(), eventType, 2,
		schema.RenameField(eventType, 1, "body", "Body"),
	).Build()
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	decl := ThreadsDomainDecl()
	decl.Schema = decls.Declarations()
	sys, err := system.New(ctx, decl, system.DeploymentConfig{
		Engines: map[string]system.EngineConfig{
			"db": {Driver: "sqlite", DSN: "file:" + t.TempDir() + "/upcast.db", Pragmas: []string{"wal"}},
		},
		Instances: []system.InstanceConfig{
			{Role: system.RoleSourceOfTruth, Engine: "db", Durability: system.DurabilityNormal},
			{Role: system.RoleProjections, Engine: "db", Durability: system.DurabilityNormal},
		},
	})
	if err != nil {
		t.Fatalf("system.New: %v", err)
	}
	defer func() { _ = sys.Close() }()

	ref := id.NewStreamRef("Thread", id.NewStreamID())
	streamID := id.NewStreamID()
	ref = id.NewStreamRef("Thread", streamID)
	v1, err := event.NewEvent(eventType, streamID, "Thread", 1,
		[]byte(`{"body":"hello"}`), event.WithSchemaVersion(1))
	if err != nil {
		t.Fatalf("NewEvent: %v", err)
	}
	if err := sys.EventStore().Save(ctx, ref, []event.Event{v1}, 0); err != nil {
		t.Fatalf("Save: %v", err)
	}
	loaded, err := sys.EventStore().Load(ctx, ref)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(loaded) != 1 {
		t.Fatalf("loaded %d events, want 1", len(loaded))
	}
	if payload := string(loaded[0].Payload()); !strings.Contains(payload, `"Body":"hello"`) || strings.Contains(payload, `"body"`) {
		t.Fatalf("payload = %s, want the v1 field renamed to Body", payload)
	}
}

// TestDomainValidatesSchemasBeforeClearing pins the composition contract:
// the declarations reach the library's own validator (a malformed set is a
// composition miswire) and the merged config stays free of the decorator.
func TestDomainValidatesSchemasBeforeClearing(t *testing.T) {
	if len(Domain(ThreadsDomainDecl()).Schema) != 0 {
		t.Error("Domain must clear Schema (trim surfaces need the raw engine adapter)")
	}
	if _, err := schema.Declare(threadSchema()...); err != nil {
		t.Fatalf("thread schema declarations: %v", err)
	}

	defer func() {
		if recover() == nil {
			t.Error("a malformed declaration set must panic at composition")
		}
	}()
	duplicate := system.DomainConfig{Schema: []schema.EventSchema{schema.Event("dup.a", 1), schema.Event("dup.a", 2)}}
	_ = Domain(duplicate)
}
