package _event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type IncrementProtectedResourceTotalsOnProtectedResourceCreated struct {
	totals protected_resources.TotalsRepository
	uow    persistance.UnitOfWork
}

func NewIncrementProtectedResourceTotalsOnProtectedResourceCreated(
	totals protected_resources.TotalsRepository, uow persistance.UnitOfWork,
) *IncrementProtectedResourceTotalsOnProtectedResourceCreated {
	return &IncrementProtectedResourceTotalsOnProtectedResourceCreated{totals: totals, uow: uow}
}

func (h *IncrementProtectedResourceTotalsOnProtectedResourceCreated) Handle(ctx context.Context, e backoffice.ProtectedResourceCreated) error {
	return h.uow.Do(ctx, func(txCtx context.Context) error {
		if err := h.totals.Increment(txCtx, "global", ""); err != nil {
			return err
		}
		return h.totals.Increment(txCtx, "subscription", e.SubscriptionId)
	})
}
