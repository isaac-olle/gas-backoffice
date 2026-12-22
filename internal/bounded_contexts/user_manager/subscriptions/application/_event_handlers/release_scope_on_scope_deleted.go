package _event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	backofficeEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
)

type ReleaseScopeOnScopeDeleted struct {
	projection subscriptions.ResourceProjection
}

func NewReleaseScopeOnScopeDeleted(projection subscriptions.ResourceProjection) *ReleaseScopeOnScopeDeleted {
	return &ReleaseScopeOnScopeDeleted{projection: projection}
}

func (h *ReleaseScopeOnScopeDeleted) Handle(ctx context.Context, e backofficeEvents.ScopeDeleted) error {
	subscription, err := ids.NewSubscriptionIdFromString(e.SubscriptionId)
	if err != nil {
		return err
	}
	scope, err := ids.NewScopeIdFromString(e.AggregateID())
	if err != nil {
		return err
	}
	return h.projection.ReleaseScope(ctx, subscription, scope)
}
