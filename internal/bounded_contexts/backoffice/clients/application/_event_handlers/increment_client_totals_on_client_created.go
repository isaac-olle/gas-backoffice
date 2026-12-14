package _event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
)

type IncrementClientTotalsOnClientCreated struct {
	totals clients.TotalsRepository
}

func NewIncrementClientTotalsOnClientCreated(totals clients.TotalsRepository) *IncrementClientTotalsOnClientCreated {
	return &IncrementClientTotalsOnClientCreated{totals: totals}
}

func (h *IncrementClientTotalsOnClientCreated) Handle(ctx context.Context, e backoffice.ClientCreated) error {
	return h.totals.Sync(ctx, e.Id(), e.AggregateID())
}
