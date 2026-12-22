package _event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	backofficeEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
)

type ReleaseProtectedResourceOnProtectedResourceDeleted struct {
	projection subscriptions.ResourceProjection
}

func NewReleaseProtectedResourceOnProtectedResourceDeleted(projection subscriptions.ResourceProjection) *ReleaseProtectedResourceOnProtectedResourceDeleted {
	return &ReleaseProtectedResourceOnProtectedResourceDeleted{projection: projection}
}

func (h *ReleaseProtectedResourceOnProtectedResourceDeleted) Handle(ctx context.Context, e backofficeEvents.ProtectedResourceDeleted) error {
	subscription, err := ids.NewSubscriptionIdFromString(e.SubscriptionId)
	if err != nil {
		return err
	}
	resource, err := ids.NewProtectedResourceIdFromString(e.AggregateID())
	if err != nil {
		return err
	}
	return h.projection.ReleaseProtectedResource(ctx, subscription, resource)
}
