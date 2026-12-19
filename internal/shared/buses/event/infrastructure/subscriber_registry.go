package infrastructure

import (
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
)

var ErrSubscriberNotFound = errors.New("event subscriber not found")

type InMemorySubscriberRegistry struct {
	mu          sync.RWMutex
	subscribers map[event.Type][]event.Subscriber
}

func NewInMemorySubscriberRegistry() *InMemorySubscriberRegistry {
	return &InMemorySubscriberRegistry{subscribers: make(map[event.Type][]event.Subscriber)}
}

func (r *InMemorySubscriberRegistry) Register(sub event.Subscriber) error {
	if sub == nil || sub.ID() == "" {
		return errors.New("event subscriber ID is empty")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	t := sub.SubscribedTo()
	for registeredType, subscribers := range r.subscribers {
		if registeredType != t && registeredType != event.AllTypes && t != event.AllTypes {
			continue
		}
		for _, existing := range subscribers {
			if existing.ID() == sub.ID() {
				return fmt.Errorf("duplicate event subscriber ID: %s", sub.ID())
			}
		}
	}
	r.subscribers[t] = append(r.subscribers[t], sub)
	return nil
}

func (r *InMemorySubscriberRegistry) FindByID(t event.Type, id string) (event.Subscriber, error) {
	for _, sub := range r.FindByType(t) {
		if sub.ID() == id {
			return sub, nil
		}
	}
	return nil, fmt.Errorf("%w: %q for %s", ErrSubscriberNotFound, id, t)
}

func (r *InMemorySubscriberRegistry) FindByType(t event.Type) []event.Subscriber {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if t == event.AllTypes {
		return slices.Clone(r.subscribers[t])
	}
	return slices.Concat(r.subscribers[event.AllTypes], r.subscribers[t])
}
