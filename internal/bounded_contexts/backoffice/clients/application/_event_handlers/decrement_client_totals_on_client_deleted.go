package _event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
)

type DecrementClientTotalsOnClientDeleted struct {
	totals clients.TotalsRepository
}

func NewDecrementClientTotalsOnClientDeleted(totals clients.TotalsRepository) *DecrementClientTotalsOnClientDeleted {
	return &DecrementClientTotalsOnClientDeleted{totals: totals}
}

func (h *DecrementClientTotalsOnClientDeleted) Handle(ctx context.Context, e backoffice.ClientDeleted) error {
	return h.totals.Sync(ctx, e.Id(), e.AggregateID())
}
