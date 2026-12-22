package backoffice

import (
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/aggregate"
)

const ScopeCreatedType event.Type = "backoffice.scope.created"

type ScopeCreated struct {
	Name                string
	ProtectedResourceId string
	SubscriptionId      string
	event.BaseEvent
}

func (e ScopeCreated) Type() event.Type { return ScopeCreatedType }

func NewScopeCreated(aggregateId, name, protectedResourceId, subscriptionId string) ScopeCreated {
	return ScopeCreated{
		Name:                name,
		ProtectedResourceId: protectedResourceId,
		SubscriptionId:      subscriptionId,
		BaseEvent: event.NewEvent(
			aggregateId,
			ScopeCreatedType,
			false,
			map[string]any{"name": name, "protected_resource_id": protectedResourceId, "subscription_id": subscriptionId},
			aggregate.Scope,
		),
	}
}
