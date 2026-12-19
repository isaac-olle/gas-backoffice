package _event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type DecrementProtectedResourceTotalsOnProtectedResourceDeleted struct {
	totals protected_resources.TotalsRepository
	uow    persistance.UnitOfWork
}

func NewDecrementProtectedResourceTotalsOnProtectedResourceDeleted(
	totals protected_resources.TotalsRepository, uow persistance.UnitOfWork,
) *DecrementProtectedResourceTotalsOnProtectedResourceDeleted {
	return &DecrementProtectedResourceTotalsOnProtectedResourceDeleted{totals: totals, uow: uow}
}

func (h *DecrementProtectedResourceTotalsOnProtectedResourceDeleted) Handle(ctx context.Context, e backoffice.ProtectedResourceDeleted) error {
	return h.uow.Do(ctx, func(txCtx context.Context) error {
		if err := h.totals.Decrement(txCtx, "global", ""); err != nil {
			return err
		}
		return h.totals.Decrement(txCtx, "subscription", e.SubscriptionId)
	})
}
