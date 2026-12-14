package _event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
)

type IncrementProtectedResourceTotalsOnProtectedResourceCreated struct {
	totals protected_resources.TotalsRepository
}

func NewIncrementProtectedResourceTotalsOnProtectedResourceCreated(totals protected_resources.TotalsRepository) *IncrementProtectedResourceTotalsOnProtectedResourceCreated {
	return &IncrementProtectedResourceTotalsOnProtectedResourceCreated{totals: totals}
}

func (h *IncrementProtectedResourceTotalsOnProtectedResourceCreated) Handle(ctx context.Context, e backoffice.ProtectedResourceCreated) error {
	return h.totals.Sync(ctx, e.Id(), e.AggregateID())
}
