package _event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
)

type IncrementSubscriptionTotalOnSubscriptionCreated struct {
	totals subscriptions.TotalsRepository
}

func NewIncrementSubscriptionTotalOnSubscriptionCreated(totals subscriptions.TotalsRepository) *IncrementSubscriptionTotalOnSubscriptionCreated {
	return &IncrementSubscriptionTotalOnSubscriptionCreated{totals: totals}
}

func (h *IncrementSubscriptionTotalOnSubscriptionCreated) Handle(ctx context.Context, _ backoffice.SubscriptionCreated) error {
	return h.totals.Increment(ctx, "global", "")
}
