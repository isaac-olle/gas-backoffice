package modules

import (
	event2 "github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	eventInfra "github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/infrastructure"
)

type SubscriptionManager struct {
	subscriptions map[event2.Type][]event2.Subscriber
}

func NewSubscriptionManager() *SubscriptionManager {
	return &SubscriptionManager{
		subscriptions: make(map[event2.Type][]event2.Subscriber),
	}
}

func (sm *SubscriptionManager) AddInMemorySubscription(subscriber event2.Subscriber) {
	t := subscriber.SubscribedTo()
	sm.subscriptions[t] = append(sm.subscriptions[t], subscriber)
}

func (sm *SubscriptionManager) Build() *eventInfra.InMemoryEventBus {
	return eventInfra.NewInMemoryEventBus(sm.subscriptions)
}
