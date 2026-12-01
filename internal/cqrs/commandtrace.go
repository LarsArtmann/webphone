package cqrs

import (
	"context"

	"github.com/larsartmann/cqrs-htmx/v4"
	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-error-family"
)

// newTracedCommand builds a command on a stream with the request context's
// tracing metadata (request id, correlation id) stamped onto it, so journal
// and audit surfaces can tie a command back to the HTTP request that caused
// it. A context without request enrichment yields a plain command.
func newTracedCommand(ctx context.Context, name string, streamID id.StreamID) (*command.BasicCommand, error) {
	base, err := command.New(command.Type(name), streamID, cqrshtmx.CommandOptionsFromContext(ctx)...)
	if err != nil {
		return nil, errorfamily.WrapInfrastructuref(err, "cqrs.command_build", "build %s", name)
	}

	return base, nil
}
