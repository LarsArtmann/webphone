package cqrs

import (
	"fmt"
	"reflect"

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
	return merged
}
