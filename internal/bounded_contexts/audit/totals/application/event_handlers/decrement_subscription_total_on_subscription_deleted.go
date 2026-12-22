package event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals"
	userManagerEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/user_manager"
)

type DecrementSubscriptionTotalOnSubscriptionDeleted struct {
	totals totals.Repository
}

func NewDecrementSubscriptionTotalOnSubscriptionDeleted(repository totals.Repository) *DecrementSubscriptionTotalOnSubscriptionDeleted {
	return &DecrementSubscriptionTotalOnSubscriptionDeleted{totals: repository}
}

func (h *DecrementSubscriptionTotalOnSubscriptionDeleted) Handle(ctx context.Context, _ userManagerEvents.SubscriptionDeleted) error {
	return h.totals.Decrement(ctx, totals.TableSubscriptions, totals.GroupGlobal, "")
}
