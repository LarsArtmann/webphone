package cqrs

import (
	"fmt"
	"reflect"

	"github.com/larsartmann/go-cqrs-lite/schema/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// domainChainFields register handlers on the System in declaration order;
// domainAppendFields concatenate; domainSingleFields may be set by ONE decl
// only (two decls setting a decoder or a checkpoint store is a miswire);
// domainFlagFields OR across decls.
var (
	domainChainFields  = []string{"Commands", "Queries", "Timers"}
	domainAppendFields = []string{"Projections", "Evolutions", "Events", "Schema", "Middleware", "ProjectionHostOptions", "ShutdownDependencies"}
	domainSingleFields = []string{"ProjectionDecoder", "ProjectionTypeDecoder", "ProjectionEventDecoder", "CheckpointStore"}
	domainFlagFields   = []string{"StampSchemaFingerprints", "DisableCoeffectValidation"}
)

// Domain merges DomainConfig shares so that every field survives the merge:
// commands, queries and timers run in declaration order, the slice fields
// concatenate, the flags OR, and a single-owner field (decoders, checkpoint
// store) set by more than one decl panics at composition (fail-fast
// miswire, DO-1) — the composition root's one-call assembly of the
// aggregate family.
func Domain(decls ...system.DomainConfig) system.DomainConfig {
	merged := system.DomainConfig{}
	for _, d := range decls {
		for _, name := range domainChainFields {
			incoming := reflect.ValueOf(d).FieldByName(name)
			if incoming.IsNil() {
				continue
			}
			prev := reflect.ValueOf(merged).FieldByName(name).Interface().(func(*system.System))
			next := incoming.Interface().(func(*system.System))
			reflect.ValueOf(&merged).Elem().FieldByName(name).Set(reflect.ValueOf(func(sys *system.System) {
				if prev != nil {
					prev(sys)
				}
				next(sys)
			}))
		}
		for _, name := range domainAppendFields {
			field := reflect.ValueOf(&merged).Elem().FieldByName(name)
			field.Set(reflect.AppendSlice(field, reflect.ValueOf(d).FieldByName(name)))
		}
		for _, name := range domainFlagFields {
			if reflect.ValueOf(d).FieldByName(name).Bool() {
				reflect.ValueOf(&merged).Elem().FieldByName(name).SetBool(true)
			}
		}
		for _, name := range domainSingleFields {
			incoming := reflect.ValueOf(d).FieldByName(name)
			if incoming.IsZero() {
				continue
			}
			target := reflect.ValueOf(&merged).Elem().FieldByName(name)
			if !target.IsZero() {
				panic(fmt.Sprintf("cqrs: DomainConfig.%s set by more than one decl", name))
			}
			target.Set(incoming)
		}
	}
	// Every journal schema declaration is VALIDATED at composition (the
	// boot-time contract behind rule E021) and none is handed to
	// system.New: at system v4.19 a declared Schema decorates the event
	// store, and the trim surfaces (TrimStream, the GDPR erasure arm) only
	// accept the raw engine adapter. Upstream ask: trimBackend must resolve
	// through the decorator. Until it ships, Domain clears Schema, and a
	// composition sets it only when it never trims the journal.
	for _, declare := range journalSchemas {
		merged.Schema = append(merged.Schema, declare()...)
	}
	if _, err := schema.Declare(merged.Schema...); err != nil {
		panic("cqrs: event schema declarations: " + err.Error()) //cqrs-lint:ignore(C009) boot-time fail-fast on a composition miswire (DO-1; the decl comment owns the why)
	}
	merged.Schema = nil
	return merged
}
