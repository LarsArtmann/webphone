package cqrs

import (
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
	"github.com/larsartmann/go-cqrs-lite/schema/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"

	"github.com/larsartmann/webphone/internal/domain"
)

// journalSchemaVersion is the CURRENT wire version of every journal event:
// each event type's declaration starts here; a payload change bumps its
// declaration and adds the upcast op from the prior version.
const journalSchemaVersion event.SchemaVersion = 1

// journalSchemas is every aggregate's declarations in one list — what
// Domain validates at composition.
var journalSchemas = []func() []schema.EventSchema{
	threadSchema, faxSchema, transcriptSchema, contactSchema, dialSchema, enrollSchema,
	noteSchema, reviewSchema, agentAuditSchema, snippetSchema, pushDeviceSchema,
}

// The per-aggregate schema declarations (the payload contracts behind each
// `*StreamEventTypes` vocabulary). Declared from day one (owner default,
// locked rule E021): the wire name derives from the Go type on both sides,
// so a declaration cannot drift from what the decider emits.

func threadSchema() []schema.EventSchema {
	set := system.Schemas()
	set = system.SchemaEvent[domain.MessageAppended](set, schemaType[domain.MessageAppended](), journalSchemaVersion)
	set = system.SchemaEvent[domain.AttachmentStored](set, schemaType[domain.AttachmentStored](), journalSchemaVersion)
	set = system.SchemaEvent[domain.OutboundAdvanced](set, schemaType[domain.OutboundAdvanced](), journalSchemaVersion)
	set = system.SchemaEvent[domain.ThreadFlagSet](set, schemaType[domain.ThreadFlagSet](), journalSchemaVersion)
	set = system.SchemaEvent[domain.ThreadUnreadCleared](set, schemaType[domain.ThreadUnreadCleared](), journalSchemaVersion)
	set = system.SchemaEvent[domain.ThreadDeleted](set, schemaType[domain.ThreadDeleted](), journalSchemaVersion)
	set = system.SchemaEvent[domain.MessageRemoved](set, schemaType[domain.MessageRemoved](), journalSchemaVersion)
	set = system.SchemaEvent[domain.AttachmentRemoved](set, schemaType[domain.AttachmentRemoved](), journalSchemaVersion)
	return builtSchema(set)
}

func faxSchema() []schema.EventSchema {
	set := system.Schemas()
	set = system.SchemaEvent[domain.FaxReceipted](set, schemaType[domain.FaxReceipted](), journalSchemaVersion)
	set = system.SchemaEvent[domain.FaxStatusAdvanced](set, schemaType[domain.FaxStatusAdvanced](), journalSchemaVersion)
	set = system.SchemaEvent[domain.FaxExpunged](set, schemaType[domain.FaxExpunged](), journalSchemaVersion)
	return builtSchema(set)
}

func transcriptSchema() []schema.EventSchema {
	set := system.Schemas()
	set = system.SchemaEvent[domain.TranscriptAppended](set, schemaType[domain.TranscriptAppended](), journalSchemaVersion)
	set = system.SchemaEvent[domain.TranscriptExpunged](set, schemaType[domain.TranscriptExpunged](), journalSchemaVersion)
	return builtSchema(set)
}

func contactSchema() []schema.EventSchema {
	set := system.Schemas()
	set = system.SchemaEvent[domain.ContactSaved](set, schemaType[domain.ContactSaved](), journalSchemaVersion)
	set = system.SchemaEvent[domain.ContactDeleted](set, schemaType[domain.ContactDeleted](), journalSchemaVersion)
	return builtSchema(set)
}

func dialSchema() []schema.EventSchema {
	set := system.Schemas()
	set = system.SchemaEvent[domain.DialAttempted](set, schemaType[domain.DialAttempted](), journalSchemaVersion)
	set = system.SchemaEvent[domain.DialOverrideSaved](set, schemaType[domain.DialOverrideSaved](), journalSchemaVersion)
	set = system.SchemaEvent[domain.DialWindowExpunged](set, schemaType[domain.DialWindowExpunged](), journalSchemaVersion)
	set = system.SchemaEvent[domain.DialOverrideExpunged](set, schemaType[domain.DialOverrideExpunged](), journalSchemaVersion)
	return builtSchema(set)
}

func enrollSchema() []schema.EventSchema {
	set := system.Schemas()
	set = system.SchemaEvent[domain.EnrollTokenMinted](set, schemaType[domain.EnrollTokenMinted](), journalSchemaVersion)
	set = system.SchemaEvent[domain.EnrollTokenBurned](set, schemaType[domain.EnrollTokenBurned](), journalSchemaVersion)
	return builtSchema(set)
}

func noteSchema() []schema.EventSchema {
	set := system.Schemas()
	set = system.SchemaEvent[domain.CallNoteSaved](set, schemaType[domain.CallNoteSaved](), journalSchemaVersion)
	set = system.SchemaEvent[domain.CallNoteDeleted](set, schemaType[domain.CallNoteDeleted](), journalSchemaVersion)
	return builtSchema(set)
}

func reviewSchema() []schema.EventSchema {
	set := system.Schemas()
	set = system.SchemaEvent[domain.CallReviewSaved](set, schemaType[domain.CallReviewSaved](), journalSchemaVersion)
	return builtSchema(set)
}

func agentAuditSchema() []schema.EventSchema {
	set := system.Schemas()
	set = system.SchemaEvent[domain.AgentAuditAppended](set, schemaType[domain.AgentAuditAppended](), journalSchemaVersion)
	set = system.SchemaEvent[domain.AgentAuditExpunged](set, schemaType[domain.AgentAuditExpunged](), journalSchemaVersion)
	return builtSchema(set)
}

func snippetSchema() []schema.EventSchema {
	set := system.Schemas()
	set = system.SchemaEvent[domain.SnippetSaved](set, schemaType[domain.SnippetSaved](), journalSchemaVersion)
	set = system.SchemaEvent[domain.SnippetDeleted](set, schemaType[domain.SnippetDeleted](), journalSchemaVersion)
	return builtSchema(set)
}

func pushDeviceSchema() []schema.EventSchema {
	set := system.Schemas()
	set = system.SchemaEvent[domain.PushDeviceRegistered](set, schemaType[domain.PushDeviceRegistered](), journalSchemaVersion)
	set = system.SchemaEvent[domain.PushDeviceRemoved](set, schemaType[domain.PushDeviceRemoved](), journalSchemaVersion)
	return builtSchema(set)
}

// schemaType is the wire name of a journal event's Go payload type — the
// same derivation the decider and the `*StreamEventTypes` vocabularies use.
func schemaType[T any]() event.Type {
	return event.Type(metaengine.EventTypeName(*new(T)))
}

// builtSchema finishes a per-aggregate set. Duplicate types inside one set
// are a composition miswire, so it panics (fail-fast, DO-1); the library
// validates the declarations again at boot.
func builtSchema(set *system.SchemaSet) []schema.EventSchema {
	decls, err := set.Build()
	if err != nil {
		panic("cqrs: build event schema declarations: " + err.Error()) //cqrs-lint:ignore(C009) boot-time fail-fast on a composition miswire (DO-1; the decl comment owns the why)
	}
	return decls.Declarations()
}
