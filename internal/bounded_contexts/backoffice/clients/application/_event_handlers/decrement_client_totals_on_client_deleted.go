package _event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type DecrementClientTotalsOnClientDeleted struct {
	totals clients.TotalsRepository
	uow    persistance.UnitOfWork
}

func NewDecrementClientTotalsOnClientDeleted(totals clients.TotalsRepository, uow persistance.UnitOfWork) *DecrementClientTotalsOnClientDeleted {
	return &DecrementClientTotalsOnClientDeleted{totals: totals, uow: uow}
}

func (h *DecrementClientTotalsOnClientDeleted) Handle(ctx context.Context, e backoffice.ClientDeleted) error {
	return h.uow.Do(ctx, func(txCtx context.Context) error {
		if err := h.totals.Decrement(txCtx, "global", ""); err != nil {
			return err
		}
		return h.totals.Decrement(txCtx, "subscription", e.SubscriptionId)
	})
}
