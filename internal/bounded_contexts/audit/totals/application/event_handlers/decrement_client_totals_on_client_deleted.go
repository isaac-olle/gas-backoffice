package event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type DecrementClientTotalsOnClientDeleted struct {
	totals totals.Repository
	uow    persistance.UnitOfWork
}

func NewDecrementClientTotalsOnClientDeleted(repository totals.Repository, uow persistance.UnitOfWork) *DecrementClientTotalsOnClientDeleted {
	return &DecrementClientTotalsOnClientDeleted{totals: repository, uow: uow}
}

func (h *DecrementClientTotalsOnClientDeleted) Handle(ctx context.Context, e backoffice.ClientDeleted) error {
	return h.uow.Do(ctx, func(txCtx context.Context) error {
		if err := h.totals.Decrement(txCtx, totals.TableClients, totals.GroupGlobal, ""); err != nil {
			return err
		}
		return h.totals.Decrement(txCtx, totals.TableClients, totals.GroupSubscription, e.SubscriptionId)
	})
}
