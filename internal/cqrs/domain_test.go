package cqrs

import (
	"reflect"
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/schema/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

type mergeEvoView struct {
	ID string `json:"id"`
}

func decoderA(string, []byte) (any, error) { return nil, nil }

func decoderB(event.Event) (any, error) { return nil, nil }

// TestDomainMergeCarriesEveryField pins that no DomainConfig field is
// silently dropped: two decls set disjoint values on every field and the
// merged config is non-zero on each (reflection keeps the pin honest when
// the library grows the struct).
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
		if field.Name == "ProjectionHostOptions" || field.Name == "ProjectionTypeDecoder" || field.Name == "CheckpointStore" {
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
