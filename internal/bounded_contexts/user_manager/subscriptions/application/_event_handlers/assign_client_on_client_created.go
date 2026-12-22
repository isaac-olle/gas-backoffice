package _event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	backofficeEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
)

type AssignClientOnClientCreated struct {
	projection subscriptions.ResourceProjection
}

func NewAssignClientOnClientCreated(projection subscriptions.ResourceProjection) *AssignClientOnClientCreated {
	return &AssignClientOnClientCreated{projection: projection}
}

func (h *AssignClientOnClientCreated) Handle(ctx context.Context, e backofficeEvents.ClientCreated) error {
	subscription, err := ids.NewSubscriptionIdFromString(e.SubscriptionId)
	if err != nil {
		return err
	}
	client, err := ids.NewClientIdFromString(e.AggregateID())
	if err != nil {
		return err
	}
	return h.projection.AssignClient(ctx, subscription, client, e.Name)
}
