package _event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	backofficeEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
)

type AssignScopeOnScopeCreated struct {
	projection subscriptions.ResourceProjection
}

func NewAssignScopeOnScopeCreated(projection subscriptions.ResourceProjection) *AssignScopeOnScopeCreated {
	return &AssignScopeOnScopeCreated{projection: projection}
}

func (h *AssignScopeOnScopeCreated) Handle(ctx context.Context, e backofficeEvents.ScopeCreated) error {
	subscription, err := ids.NewSubscriptionIdFromString(e.SubscriptionId)
	if err != nil {
		return err
	}
	scope, err := ids.NewScopeIdFromString(e.AggregateID())
	if err != nil {
		return err
	}
	resource, err := ids.NewProtectedResourceIdFromString(e.ProtectedResourceId)
	if err != nil {
		return err
	}
	return h.projection.AssignScope(ctx, subscription, scope, resource, e.Name)
}
