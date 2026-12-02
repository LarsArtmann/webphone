> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation, not at my request. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

**TL;DR**
A non-empty `DomainConfig.Schema` decorates `sys.eventStore`, and `System.trimBackend` type-asserts `*EventAdapter`, so `TrimStream`/`TrimJournalBefore` answer `ErrTrimUnavailable` on every system that declares schemas. **Ask:** make `trimBackend` resolve the engine adapter through the decorator.

## Problem

At system v4.19.1, declaring event schemas turns journal trimming off:

```go
// system/v4@v4.19.1/trim.go:27-34
func (s *System) trimBackend() (metaengine.StreamLogBackend, string, error) {
	ad, ok := s.eventStore.(*EventAdapter)
	if !ok {
		return nil, "", fmt.Errorf("%w: event store %T is not the engine adapter", ErrTrimUnavailable, s.eventStore)
	}

	return ad.Backend, ad.Collection, nil
}
```

`applySchemaDeclaration` replaces `sys.eventStore` after construction:

```go
// system/v4@v4.19.1/schema.go:40
sys.eventStore = event.DecorateStore(sys.eventStore, sink, chain.SourceTransform())
```

`event.DecorateStore` returns `*decoratedStore` (event/v4@v4.15.3/store_middleware.go:41-51), a plain `event.Store` wrapper. It forwards `Journal`, `SeekableJournal`, `StreamingSource` and friends, but it is not an `*EventAdapter`, so the assertion fails and the GDPR erasure arm (`TrimStream`) is unreachable.

## Repro

A system over the sqlite engine with one `SchemaEvent` declaration:

```go
decl := system.DomainConfig{Schema: []schema.EventSchema{schema.Event("user.created", 1)}}
sys, _ := system.New(ctx, decl, deployment)
_, err := sys.TrimStream(ctx, ref)
// errors.Is(err, system.ErrTrimUnavailable) == true
```

Without the `Schema` line the same call trims.

## Why the consumer cannot work around it

- Validating the declarations without arming them means no upcasting, no fingerprint stamping.
- `DomainConfig.ProjectionTypeDecoder` is not a substitute (it only wraps the projections store).
- The cache wrapper (`NewCachedEventStore`, `instances/roles.go:185-190`) is a second non-`*EventAdapter` value `s.eventStore` can hold, so the same assertion is fragile there too.

## Suggested change

Either keep the inner adapter on the `System` when `applySchemaDeclaration` decorates the store, or let `trimBackend` unwrap through an `interface{ Unwrap() event.Store }` walk until it reaches the adapter. A test that declares one schema and then trims one stream pins both paths.

## Where this bites

webphone declares 30 journal event types across 11 aggregates and trims per aggregate for retention. It currently validates the declarations at composition and clears `Schema` before `system.New` (webphone `internal/cqrs/domain.go`), which keeps trimming alive but leaves the schema features unarmed.

💘 Generated with Crush
