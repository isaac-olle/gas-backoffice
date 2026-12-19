package infrastructure

import (
	"context"
	"fmt"
	"sync"

	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/workers"
)

// InMemorySubscriberSender schedules subscriber attempts and tracks them for shutdown.
// It knows how to execute one attempt, but leaves retry and terminal-failure policy to its caller.
type InMemorySubscriberSender struct {
	mu               sync.Mutex
	pool             *workers.Pool
	closed           bool
	activeDeliveries int
	readyToClose     chan struct{}
}

func NewInMemorySubscriberSender(pool *workers.Pool) *InMemorySubscriberSender {
	return &InMemorySubscriberSender{
		pool:         pool,
		readyToClose: make(chan struct{}),
	}
}

func (s *InMemorySubscriberSender) SendToSubscriber(
	ctx context.Context,
	evt event.Event,
	sub event.Subscriber,
	onComplete func(error),
) error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return ErrEventBusClosed
	}
	s.activeDeliveries++
	s.mu.Unlock()

	s.pool.Process(ctx, func(workerCtx context.Context) {
		defer s.finishDelivery()
		attemptErr := runSubscriber(workerCtx, evt, sub)
		if onComplete != nil {
			onComplete(attemptErr)
		}
	})
	return nil
}

func runSubscriber(ctx context.Context, evt event.Event, sub event.Subscriber) (err error) {
	defer func() {
		if value := recover(); value != nil {
			err = fmt.Errorf("subscriber %s panicked: %v", sub.ID(), value)
		}
	}()
	if err = sub.On(ctx, evt); err != nil {
		return fmt.Errorf("dispatch %s to subscriber %s: %w", evt.Type(), sub.ID(), err)
	}
	return nil
}

func (s *InMemorySubscriberSender) CloseAdmission() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	s.closed = true
	s.reportIfDrained()
}

func (s *InMemorySubscriberSender) Shutdown(ctx context.Context) error {
	s.CloseAdmission()
	select {
	case <-s.readyToClose:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *InMemorySubscriberSender) finishDelivery() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.activeDeliveries--
	s.reportIfDrained()
}

func (s *InMemorySubscriberSender) reportIfDrained() {
	if s.closed && s.activeDeliveries == 0 {
		select {
		case <-s.readyToClose:
		default:
			close(s.readyToClose)
		}
	}
}

var _ event.SubscriberSender = (*InMemorySubscriberSender)(nil)
