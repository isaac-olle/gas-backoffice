package event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type IncrementClientTotalsOnClientCreated struct {
	totals totals.Repository
	uow    persistance.UnitOfWork
}

func NewIncrementClientTotalsOnClientCreated(repository totals.Repository, uow persistance.UnitOfWork) *IncrementClientTotalsOnClientCreated {
	return &IncrementClientTotalsOnClientCreated{totals: repository, uow: uow}
}

func (h *IncrementClientTotalsOnClientCreated) Handle(ctx context.Context, e backoffice.ClientCreated) error {
	return h.uow.Do(ctx, func(txCtx context.Context) error {
		if err := h.totals.Increment(txCtx, totals.TableClients, totals.GroupGlobal, ""); err != nil {
			return err
		}
		return h.totals.Increment(txCtx, totals.TableClients, totals.GroupSubscription, e.SubscriptionId)
	})
}
