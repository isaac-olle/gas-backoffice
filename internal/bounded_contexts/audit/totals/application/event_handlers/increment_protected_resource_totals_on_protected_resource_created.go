package event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type IncrementProtectedResourceTotalsOnProtectedResourceCreated struct {
	totals totals.Repository
	uow    persistance.UnitOfWork
}

func NewIncrementProtectedResourceTotalsOnProtectedResourceCreated(
	repository totals.Repository, uow persistance.UnitOfWork,
) *IncrementProtectedResourceTotalsOnProtectedResourceCreated {
	return &IncrementProtectedResourceTotalsOnProtectedResourceCreated{totals: repository, uow: uow}
}

func (h *IncrementProtectedResourceTotalsOnProtectedResourceCreated) Handle(ctx context.Context, e backoffice.ProtectedResourceCreated) error {
	return h.uow.Do(ctx, func(txCtx context.Context) error {
		if err := h.totals.Increment(txCtx, totals.TableProtectedResources, totals.GroupGlobal, ""); err != nil {
			return err
		}
		return h.totals.Increment(txCtx, totals.TableProtectedResources, totals.GroupSubscription, e.SubscriptionId)
	})
}
