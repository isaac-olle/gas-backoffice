package _event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	backofficeEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
)

type AssignProtectedResourceOnProtectedResourceNameUpdated struct {
	projection subscriptions.ResourceProjection
}

func NewAssignProtectedResourceOnProtectedResourceNameUpdated(projection subscriptions.ResourceProjection) *AssignProtectedResourceOnProtectedResourceNameUpdated {
	return &AssignProtectedResourceOnProtectedResourceNameUpdated{projection: projection}
}

func (h *AssignProtectedResourceOnProtectedResourceNameUpdated) Handle(ctx context.Context, e backofficeEvents.ProtectedResourceNameUpdated) error {
	subscription, err := ids.NewSubscriptionIdFromString(e.SubscriptionId)
	if err != nil {
		return err
	}
	resource, err := ids.NewProtectedResourceIdFromString(e.AggregateID())
	if err != nil {
		return err
	}
	return h.projection.AssignProtectedResource(ctx, subscription, resource, e.Name)
}
