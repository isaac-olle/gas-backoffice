package infrastructure

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	shared_logger "github.com/isaac-olle/gas-backoffice/internal/shared/logger"
)

type EventBus struct {
	outboxRepo event.OutboxRepository
	logger     shared_logger.Logger
}

func NewEventBus(outboxRepo event.OutboxRepository, logger shared_logger.Logger) *EventBus {
	return &EventBus{
		outboxRepo: outboxRepo,
		logger:     logger,
	}
}

func (b *EventBus) Publish(ctx context.Context, events []event.Event) error {
	if len(events) == 0 {
		return nil
	}
	if err := b.outboxRepo.Save(ctx, events); err != nil {
		b.logger.Error("outbox: failed to save events",
			shared_logger.Field{Key: "error", Value: err.Error()},
		)
		return err
	}
	return nil
}
