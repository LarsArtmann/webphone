package cqrs

import (
	"context"
	"testing"

	"github.com/larsartmann/cqrs-htmx/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
)

func TestNewTracedCommandCarriesRequestContext(t *testing.T) {
	streamID, err := id.ParseStreamID("1001")
	if err != nil {
		t.Fatalf("parse stream id: %v", err)
	}
	requestID, err := cqrshtmx.ParseRequestID("01JABCDEFGH0123456789ABCDEF")
	if err != nil {
		t.Fatalf("parse request id: %v", err)
	}
	correlationID, err := cqrshtmx.ParseCorrelationID("01JABCDEFGH9876543210FEDCBA")
	if err != nil {
		t.Fatalf("parse correlation id: %v", err)
	}
	ctx := cqrshtmx.WithRequestID(context.Background(), requestID)
	ctx = cqrshtmx.WithCorrelationID(ctx, correlationID)

	traced, err := newTracedCommand(ctx, "thread.flag", streamID)
	if err != nil {
		t.Fatalf("build traced command: %v", err)
	}
	if got := traced.Metadata().RequestID; got != requestID {
		t.Errorf("RequestID = %v, want %v", got, requestID)
	}
	if got := traced.Metadata().CorrelationID; got != correlationID {
		t.Errorf("CorrelationID = %v, want %v", got, correlationID)
	}

	plain, err := newTracedCommand(context.Background(), "thread.flag", streamID)
	if err != nil {
		t.Fatalf("build plain command: %v", err)
	}
	if !plain.Metadata().RequestID.IsZero() || !plain.Metadata().CorrelationID.IsZero() {
		t.Errorf("un-enriched context stamped metadata: %+v", plain.Metadata())
	}
	if plain.Type() != "thread.flag" || plain.StreamID() != streamID {
		t.Errorf("command identity = %s/%s, want thread.flag/%s", plain.Type(), plain.StreamID(), streamID)
	}
}
