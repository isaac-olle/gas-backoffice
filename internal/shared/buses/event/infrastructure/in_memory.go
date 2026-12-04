package infrastructure

import (
	"context"
	"fmt"
	"slices"
	"sync"

	event2 "github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
)

type InMemoryEventBus struct {
	mu          sync.RWMutex
	subscribers map[event2.Type][]event2.Subscriber
}

func NewInMemoryEventBus(subscribers map[event2.Type][]event2.Subscriber) *InMemoryEventBus {
	return &InMemoryEventBus{
		subscribers: subscribers,
	}
}

func (b *InMemoryEventBus) Register(subscriber event2.Subscriber) {
	b.mu.Lock()
	defer b.mu.Unlock()
	t := subscriber.SubscribedTo()
	b.subscribers[t] = append(b.subscribers[t], subscriber)
}

func (b *InMemoryEventBus) Dispatch(ctx context.Context, evt event2.Event) error {
	b.mu.RLock()
	subs := slices.Concat(b.subscribers[event2.AllTypes], b.subscribers[evt.Type()])
	b.mu.RUnlock()
	for _, sub := range subs {
		if err := sub.On(ctx, evt); err != nil {
			return fmt.Errorf("dispatch %s to %T: %w", evt.Type(), sub, err)
		}
	}
	return nil
}
