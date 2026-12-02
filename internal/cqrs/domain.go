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
				// Deliberate fail-fast at composition: a decl conflict is a
				// programming error in the composition root (DO-1), not a
				// runtime state a caller could recover from.
				//cqrs-lint:ignore(C009) composition-root invariant: two decls naming one single-set field is a miswire, caught at boot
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
	set := system.Schemas()
	for _, add := range journalSchemaAdders {
		set = add(set)
	}
	built, err := set.Build()
	if err != nil {
		panic("cqrs: build event schema declarations: " + err.Error()) //cqrs-lint:ignore(C009) boot-time fail-fast on a composition miswire (DO-1; the decl comment owns the why)
	}
	merged.Schema = built.Declarations()
	if _, err := schema.Declare(merged.Schema...); err != nil {
		panic("cqrs: event schema declarations: " + err.Error()) //cqrs-lint:ignore(C009) boot-time fail-fast on a composition miswire (DO-1; the decl comment owns the why)
	}
	// The projection decoder is the FREE half of the same declarations: it
	// decodes payloads by declared Go type instead of reflection-free
	// generic JSON, and it does not decorate the event store (only Schema
	// does), so the trim arm stays reachable.
	if merged.ProjectionTypeDecoder == nil {
		merged.ProjectionTypeDecoder = built.TypeDecoder()
	}
	merged.Schema = nil
	return merged
}

// SQLiteDeployment is the ONE journal boot recipe: ONE sqlite engine, TWO
// instances on it (source-of-truth + projections — journal, projections,
// dedup, checkpoints, snapshots and DLQ all in the one file), WAL pragmas
// matching webphone's sqlite posture. Every composer (production and
// test) boots through it.
func SQLiteDeployment(dsn string) system.DeploymentConfig {
	return system.DeploymentConfig{
		Engines: map[string]system.EngineConfig{
			"db": {Driver: "sqlite", DSN: dsn, Pragmas: []string{"wal"}},
		},
		Instances: []system.InstanceConfig{
			{Role: system.RoleSourceOfTruth, Engine: "db", Durability: system.DurabilityNormal},
			{Role: system.RoleProjections, Engine: "db", Durability: system.DurabilityNormal},
		},
	}
}

// FullDomain is the production aggregate family: every decl, once, in
// ONE list — what the composition root boots and what the seam tests
// assert against.
func FullDomain() system.DomainConfig {
	return Domain(
		DialDomainDecl(), SnippetsDomainDecl(), EnrollDomainDecl(), AgentAuditDomainDecl(),
		PushDevicesDomainDecl(), ThreadsDomainDecl(), FaxesDomainDecl(), ContactsDomainDecl(),
		TranscriptsDomainDecl(), NotesDomainDecl(), ReviewsDomainDecl(),
	)
}
