package outbox

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/logger"
)

// Consumer pulls outgoing events and publishes them to the delivery bus.
type Consumer struct {
	outboxRepo         event.OutboxRepository
	eventBus           event.Bus
	cancel             context.CancelFunc
	done               chan struct{}
	interval           time.Duration
	batchSize          int
	logger             logger.Logger
	failedEventsPuller interface{ Pull(context.Context) }
}

func NewOutboxConsumer(
	ctx context.Context, outboxRepo event.OutboxRepository, eventBus event.Bus, serverReady <-chan struct{},
	interval time.Duration, batchSize int, log logger.Logger,
	failedEventsPuller ...interface{ Pull(context.Context) },
) *Consumer {
	runCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	consumer := &Consumer{
		outboxRepo: outboxRepo, eventBus: eventBus, cancel: cancel, done: make(chan struct{}),
		interval: interval, batchSize: batchSize, logger: log,
	}
	if len(failedEventsPuller) > 0 {
		consumer.failedEventsPuller = failedEventsPuller[0]
	}
	if serverReady == nil {
		close(consumer.done)
	} else {
		go func() {
			defer close(consumer.done)
			select {
			case <-runCtx.Done():
				return
			case <-serverReady:
				if runCtx.Err() == nil {
					consumer.run(runCtx)
				}
			}
		}()
	}
	return consumer
}

// GracefulStop stops polling and waits for any in-flight handoff to finish.
func (c *Consumer) GracefulStop(ctx context.Context) error {
	c.cancel()
	select {
	case <-c.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (c *Consumer) run(ctx context.Context) {
	if c.failedEventsPuller != nil {
		c.failedEventsPuller.Pull(ctx)
	}
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	//TODO el for si que es sempre pero el ticker.C no se que fa
	for {
		if err := c.Poll(ctx); err != nil && ctx.Err() == nil {
			c.logger.Error("outbox consumer: polling failed", logger.Field{Key: "error", Value: err.Error()})
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C: //TODO entendre aixo
		}
	}
}

// Poll publishes up to one batch of outgoing events.
func (c *Consumer) Poll(ctx context.Context) error {
	for range c.batchSize {
		select {
		case <-ctx.Done():
			return nil
		default:
		}
		pullCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		message, err := c.outboxRepo.Pull(pullCtx)
		cancel()
		if err != nil {
			return fmt.Errorf("pull next outbox event: %w", err)
		}
		if message == nil {
			return nil
		}
		deliveryCtx := context.WithoutCancel(ctx)
		if message.Author != nil {
			deliveryCtx = vo.WithAuthor(deliveryCtx, message.Author)
		}
		if err := c.eventBus.Publish(deliveryCtx, []event.Event{message.Event}); err != nil {
			if requeueErr := c.outboxRepo.Save(deliveryCtx, []event.Event{message.Event}); requeueErr != nil {
				return errors.Join(
					fmt.Errorf("publish outbox event %s: %w", message.Event.Id(), err),
					fmt.Errorf("requeue outbox event %s: %w", message.Event.Id(), requeueErr),
				)
			}
			return fmt.Errorf("publish outbox event %s; requeued for retry: %w", message.Event.Id(), err)
		}
	}
	return nil
}
