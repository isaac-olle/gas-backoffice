package infrastructure

import (
	"context"
	"errors"
	"sync"

	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
)

var ErrEventBusClosed = errors.New("in-memory event bus is closed")

type admissionState uint8

const (
	admissionOpen admissionState = iota
	admissionClosed
)

// InMemoryEventBus coordinates publication, subscriber selection, and failure policy.
// SubscriberSender owns execution and delivery lifecycle; the bus does not implement it.
type InMemoryEventBus struct {
	mu            sync.Mutex
	subscribers   event.SubscriberRegistry
	sender        *InMemorySubscriberSender
	failover      event.FailoverStrategy
	finalFailover event.FailoverStrategy
	admission     admissionState
}

// NewInMemoryEventBus receives a separately constructed sender and failover strategy.
func NewInMemoryEventBus(
	subscribers event.SubscriberRegistry,
	sender *InMemorySubscriberSender,
	failover event.FailoverStrategy,
	finalFailover event.FailoverStrategy,
) *InMemoryEventBus {
	if subscribers == nil {
		subscribers = NewInMemorySubscriberRegistry()
	}
	return &InMemoryEventBus{
		subscribers:   subscribers,
		sender:        sender,
		failover:      failover,
		finalFailover: finalFailover,
	}
}

func (b *InMemoryEventBus) Publish(ctx context.Context, events []event.Event) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.admission != admissionOpen {
		return ErrEventBusClosed
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	deliveryCtx := context.WithoutCancel(ctx)
	for _, evt := range events {
		for _, sub := range b.subscribers.FindByType(evt.Type()) {
			err := b.sender.SendToSubscriber(deliveryCtx, evt, sub, func(attemptErr error) {
				if attemptErr != nil {
					b.handleFailure(deliveryCtx, evt, sub.ID(), attemptErr)
				}
			})
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (b *InMemoryEventBus) handleFailure(ctx context.Context, evt event.Event, subscriberID string, cause error) {
	if b.failover == nil {
		if b.finalFailover != nil {
			_ = b.finalFailover.ManageEvent(ctx, evt, subscriberID, cause)
		}
		return
	}
	if err := b.failover.ManageEvent(ctx, evt, subscriberID, cause); err != nil && b.finalFailover != nil {
		_ = b.finalFailover.ManageEvent(ctx, evt, subscriberID, err)
	}
}

// CloseAdmission rejects new publications and retries while accepted attempts drain.
func (b *InMemoryEventBus) CloseAdmission() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.admission == admissionClosed {
		return
	}
	b.admission = admissionClosed
	b.sender.CloseAdmission()
}

func (b *InMemoryEventBus) GracefulStop(ctx context.Context) error {
	b.CloseAdmission()
	return b.sender.Shutdown(ctx)
}
