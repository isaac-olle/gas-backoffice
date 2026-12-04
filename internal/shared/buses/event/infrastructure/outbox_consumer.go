package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	event2 "github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"

	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	shared_logger "github.com/isaac-olle/gas-backoffice/internal/shared/logger"
	pg "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
)

const defaultBatchSize = 100
const maxConsecutiveErrors = 3

type eventDispatcher interface {
	Dispatch(context.Context, event2.Event) error
}

// Consumer polls the outbox table periodically and dispatches pending
// events to subscribers via the InMemoryEventBus.
type Consumer struct {
	outboxRepo        event2.OutboxRepository
	failedEvents      event2.FailedEventsRepository
	inner             eventDispatcher
	registry          *event2.BuilderRegistry
	interval          time.Duration
	batchSize         int
	logger            shared_logger.Logger
	consecutiveErrors int
}

func NewOutboxConsumer(
	outboxRepo event2.OutboxRepository,
	failedEvents event2.FailedEventsRepository,
	inner eventDispatcher,
	registry *event2.BuilderRegistry,
	interval time.Duration,
	logger shared_logger.Logger,
) *Consumer {
	return &Consumer{
		outboxRepo:   outboxRepo,
		failedEvents: failedEvents,
		inner:        inner,
		registry:     registry,
		interval:     interval,
		batchSize:    defaultBatchSize,
		logger:       logger,
	}
}

// Run starts the polling loop. Blocks until ctx is cancelled.
func (c *Consumer) Run(ctx context.Context) {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.Poll(ctx)
		}
	}
}

// Poll pulls one batch of pending outbox events and dispatches each to
// subscribers. Exported so it can be driven directly in tests without waiting
// on the ticker.
func (c *Consumer) Poll(ctx context.Context) {
	for range c.batchSize {
		var eventID string
		var failure error
		consumed, err := c.outboxRepo.ConsumeNext(ctx, func(ctx context.Context, metadata event2.Primitives, payload json.RawMessage) error {
			eventID = metadata.ID
			var storageErr error
			failure, storageErr = c.consume(ctx, metadata, payload)
			return storageErr
		})
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			c.logPollError(err)
			return
		}
		c.consecutiveErrors = 0
		if !consumed {
			return
		}
		if failure != nil {
			c.logger.Error("outbox consumer: failed event recorded",
				shared_logger.Field{Key: "event_id", Value: eventID},
				shared_logger.Field{Key: "error", Value: failure.Error()})
		}
	}
}

func (c *Consumer) consume(ctx context.Context, metadata event2.Primitives, payload json.RawMessage) (failure, storageErr error) {
	tx, ok := pg.TxFromContext(ctx)
	if !ok {
		return nil, fmt.Errorf("consume %s: missing outbox transaction", metadata.ID)
	}
	if _, err := tx.Exec(ctx, "SAVEPOINT outbox_delivery"); err != nil {
		return nil, fmt.Errorf("create delivery savepoint: %w", err)
	}

	failure = c.dispatch(ctx, metadata, payload)
	if failure == nil {
		if _, failure = tx.Exec(ctx, "RELEASE SAVEPOINT outbox_delivery"); failure == nil {
			return nil, nil
		}
		failure = fmt.Errorf("release delivery savepoint: %w", failure)
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if _, err := tx.Exec(ctx, "ROLLBACK TO SAVEPOINT outbox_delivery"); err != nil {
		return nil, fmt.Errorf("roll back subscriber writes: %w", err)
	}
	return failure, c.failedEvents.RecordFailure(ctx, metadata, payload, failure)
}

func (c *Consumer) logPollError(err error) {
	c.consecutiveErrors++
	if c.consecutiveErrors >= maxConsecutiveErrors {
		c.logger.Fatal("outbox consumer: too many consecutive infrastructure failures, shutting down",
			shared_logger.Field{Key: "error", Value: err.Error()},
			shared_logger.Field{Key: "consecutive_errors", Value: c.consecutiveErrors})
	}
	c.logger.Error("outbox consumer: unable to process next event",
		shared_logger.Field{Key: "error", Value: err.Error()})
}

func (c *Consumer) dispatch(ctx context.Context, metadata event2.Primitives, payload json.RawMessage) (err error) {
	defer func() {
		if value := recover(); value != nil {
			err = fmt.Errorf("dispatch event %s panicked: %v", metadata.Type, value)
		}
	}()
	var p event2.Primitives
	if err = json.Unmarshal(payload, &p); err != nil {
		return fmt.Errorf("decode event %s: %w", metadata.Type, err)
	}
	p.ID = metadata.ID
	p.Type = metadata.Type
	p.AggregateID = metadata.AggregateID
	p.OccurredOn = metadata.OccurredOn
	p.AuthorId = metadata.AuthorId
	p.AuthorRole = metadata.AuthorRole
	evt, err := c.registry.Build(&p)
	if err != nil {
		return fmt.Errorf("build outbox event %s: %w", p.Type, err)
	}
	return c.inner.Dispatch(c.withAuthor(ctx, &p), evt)
}

// withAuthor rebuilds the vo.Author that published this event (persisted
// alongside it in the outbox row) and injects it into ctx, so handlers that
// write to the database still get the right author_id/author_role. Events
// published without an author (e.g. system-generated) pass ctx through as-is.
func (c *Consumer) withAuthor(ctx context.Context, p *event2.Primitives) context.Context {
	if p.AuthorId == "" {
		return ctx
	}
	role, err := vo.NewRole(p.AuthorRole)
	if err != nil {
		c.logger.Error("outbox consumer: invalid author role",
			shared_logger.Field{Key: "event_id", Value: p.ID},
			shared_logger.Field{Key: "author_role", Value: p.AuthorRole},
			shared_logger.Field{Key: "error", Value: err.Error()},
		)
		return ctx
	}
	// The outbox only persists author_id/author_role (all subscribers need for
	// auditing), so the rebuilt author carries no AdminId.
	authorId, err := ids.NewUserIdFromString(p.AuthorId)
	if err != nil {
		c.logger.Error("outbox consumer: invalid author id",
			shared_logger.Field{Key: "event_id", Value: p.ID},
			shared_logger.Field{Key: "author_id", Value: p.AuthorId},
			shared_logger.Field{Key: "error", Value: err.Error()},
		)
		return ctx
	}
	return vo.WithAuthor(ctx, &vo.UserAuthor{Id: authorId, Role: role})
}
