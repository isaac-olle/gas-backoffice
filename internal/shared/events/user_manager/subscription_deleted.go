package user_manager

import (
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/aggregate"
)

const SubscriptionDeletedType event.Type = "user_manager.subscription.deleted"

type SubscriptionDeleted struct{ event.BaseEvent }

func (e SubscriptionDeleted) Type() event.Type { return SubscriptionDeletedType }

func NewSubscriptionDeleted(id string) SubscriptionDeleted {
	return SubscriptionDeleted{BaseEvent: event.NewEvent(id, SubscriptionDeletedType, false, nil, aggregate.Name("backoffice.subscription"))}
}

type subscriptionDeletedBuilder struct{}

func NewSubscriptionDeletedBuilder() event.PrimitiveEventBuilder { return subscriptionDeletedBuilder{} }

func (subscriptionDeletedBuilder) Build(p *event.Primitives) (event.Event, error) {
	return SubscriptionDeleted{BaseEvent: event.FromPrimitivesBase(p)}, nil
}
