package _event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
)

type DecrementProtectedResourceTotalsOnProtectedResourceDeleted struct {
	totals protected_resources.TotalsRepository
}

func NewDecrementProtectedResourceTotalsOnProtectedResourceDeleted(totals protected_resources.TotalsRepository) *DecrementProtectedResourceTotalsOnProtectedResourceDeleted {
	return &DecrementProtectedResourceTotalsOnProtectedResourceDeleted{totals: totals}
}

func (h *DecrementProtectedResourceTotalsOnProtectedResourceDeleted) Handle(ctx context.Context, e backoffice.ProtectedResourceDeleted) error {
	return h.totals.Sync(ctx, e.Id(), e.AggregateID())
}
