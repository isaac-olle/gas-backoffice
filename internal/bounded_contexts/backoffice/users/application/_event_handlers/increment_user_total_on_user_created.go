package _event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/users"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
)

type IncrementUserTotalOnUserCreated struct {
	totals users.TotalsRepository
}

func NewIncrementUserTotalOnUserCreated(totals users.TotalsRepository) *IncrementUserTotalOnUserCreated {
	return &IncrementUserTotalOnUserCreated{totals: totals}
}

func (h *IncrementUserTotalOnUserCreated) Handle(ctx context.Context, e backoffice.UserCreated) error {
	return h.totals.Sync(ctx, e.Id(), e.AggregateID())
}
