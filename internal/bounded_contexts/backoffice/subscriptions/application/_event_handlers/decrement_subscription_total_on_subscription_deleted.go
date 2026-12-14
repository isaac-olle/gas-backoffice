package _event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/subscriptions"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
)

type DecrementSubscriptionTotalOnSubscriptionDeleted struct {
	totals subscriptions.TotalsRepository
}

func NewDecrementSubscriptionTotalOnSubscriptionDeleted(totals subscriptions.TotalsRepository) *DecrementSubscriptionTotalOnSubscriptionDeleted {
	return &DecrementSubscriptionTotalOnSubscriptionDeleted{totals: totals}
}

func (h *DecrementSubscriptionTotalOnSubscriptionDeleted) Handle(ctx context.Context, e backoffice.SubscriptionDeleted) error {
	return h.totals.Sync(ctx, e.Id(), e.AggregateID())
}
