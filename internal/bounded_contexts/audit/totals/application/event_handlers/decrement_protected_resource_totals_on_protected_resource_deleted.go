package event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type DecrementProtectedResourceTotalsOnProtectedResourceDeleted struct {
	totals totals.Repository
	uow    persistance.UnitOfWork
}

func NewDecrementProtectedResourceTotalsOnProtectedResourceDeleted(
	repository totals.Repository, uow persistance.UnitOfWork,
) *DecrementProtectedResourceTotalsOnProtectedResourceDeleted {
	return &DecrementProtectedResourceTotalsOnProtectedResourceDeleted{totals: repository, uow: uow}
}

func (h *DecrementProtectedResourceTotalsOnProtectedResourceDeleted) Handle(ctx context.Context, e backoffice.ProtectedResourceDeleted) error {
	return h.uow.Do(ctx, func(txCtx context.Context) error {
		if err := h.totals.Decrement(txCtx, totals.TableProtectedResources, totals.GroupGlobal, ""); err != nil {
			return err
		}
		return h.totals.Decrement(txCtx, totals.TableProtectedResources, totals.GroupSubscription, e.SubscriptionId)
	})
}
