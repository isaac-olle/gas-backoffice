package _event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type IncrementClientTotalsOnClientCreated struct {
	totals clients.TotalsRepository
	uow    persistance.UnitOfWork
}

func NewIncrementClientTotalsOnClientCreated(totals clients.TotalsRepository, uow persistance.UnitOfWork) *IncrementClientTotalsOnClientCreated {
	return &IncrementClientTotalsOnClientCreated{totals: totals, uow: uow}
}

func (h *IncrementClientTotalsOnClientCreated) Handle(ctx context.Context, e backoffice.ClientCreated) error {
	return h.uow.Do(ctx, func(txCtx context.Context) error {
		if err := h.totals.Increment(txCtx, "global", ""); err != nil {
			return err
		}
		return h.totals.Increment(txCtx, "subscription", e.SubscriptionId)
	})
}
