package _event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
)

type DecrementSubscriptionTotalOnSubscriptionDeleted struct {
	totals subscriptions.TotalsRepository
}

func NewDecrementSubscriptionTotalOnSubscriptionDeleted(totals subscriptions.TotalsRepository) *DecrementSubscriptionTotalOnSubscriptionDeleted {
	return &DecrementSubscriptionTotalOnSubscriptionDeleted{totals: totals}
}

func (h *DecrementSubscriptionTotalOnSubscriptionDeleted) Handle(ctx context.Context, _ backoffice.SubscriptionDeleted) error {
	return h.totals.Decrement(ctx, "global", "")
}
