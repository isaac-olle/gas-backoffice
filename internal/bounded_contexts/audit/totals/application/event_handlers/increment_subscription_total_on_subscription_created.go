package event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals"
	userManagerEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/user_manager"
)

type IncrementSubscriptionTotalOnSubscriptionCreated struct {
	totals totals.Repository
}

func NewIncrementSubscriptionTotalOnSubscriptionCreated(repository totals.Repository) *IncrementSubscriptionTotalOnSubscriptionCreated {
	return &IncrementSubscriptionTotalOnSubscriptionCreated{totals: repository}
}

func (h *IncrementSubscriptionTotalOnSubscriptionCreated) Handle(ctx context.Context, _ userManagerEvents.SubscriptionCreated) error {
	return h.totals.Increment(ctx, totals.TableSubscriptions, totals.GroupGlobal, "")
}
