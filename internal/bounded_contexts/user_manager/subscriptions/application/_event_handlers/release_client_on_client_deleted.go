package _event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	backofficeEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
)

type ReleaseClientOnClientDeleted struct {
	projection subscriptions.ResourceProjection
}

func NewReleaseClientOnClientDeleted(projection subscriptions.ResourceProjection) *ReleaseClientOnClientDeleted {
	return &ReleaseClientOnClientDeleted{projection: projection}
}

func (h *ReleaseClientOnClientDeleted) Handle(ctx context.Context, e backofficeEvents.ClientDeleted) error {
	subscription, err := ids.NewSubscriptionIdFromString(e.SubscriptionId)
	if err != nil {
		return err
	}
	client, err := ids.NewClientIdFromString(e.AggregateID())
	if err != nil {
		return err
	}
	return h.projection.ReleaseClient(ctx, subscription, client)
}
