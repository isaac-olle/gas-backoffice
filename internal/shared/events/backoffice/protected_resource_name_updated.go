package backoffice

import (
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/aggregate"
)

const ProtectedResourceNameUpdatedType event.Type = "backoffice.protected_resource.name_updated"

type ProtectedResourceNameUpdated struct {
	Name           string
	SubscriptionId string
	event.BaseEvent
}

func (e ProtectedResourceNameUpdated) Type() event.Type { return ProtectedResourceNameUpdatedType }

func NewProtectedResourceNameUpdated(aggregateId, name, subscriptionId string) ProtectedResourceNameUpdated {
	return ProtectedResourceNameUpdated{
		Name:           name,
		SubscriptionId: subscriptionId,
		BaseEvent: event.NewEvent(
			aggregateId,
			ProtectedResourceNameUpdatedType,
			false,
			map[string]any{"name": name, "subscription_id": subscriptionId},
			aggregate.ProtectedResource,
		),
	}
}
