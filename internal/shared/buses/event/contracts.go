package event

import (
	"context"
	"encoding/json"
)

type Bus interface {
	Publish(context.Context, []Event)
}

type AuditRepository interface {
	Save(ctx context.Context, r AuditRecord) error
}

type OutboxRepository interface {
	Save(ctx context.Context, events []Event) error
	// ConsumeNext supplies the row metadata and original payload, then removes the row on success.
	ConsumeNext(ctx context.Context, consume func(context.Context, Primitives, json.RawMessage) error) (bool, error)
}

type FailedEventsRepository interface {
	RecordFailure(ctx context.Context, metadata Primitives, payload json.RawMessage, cause error) error
}
