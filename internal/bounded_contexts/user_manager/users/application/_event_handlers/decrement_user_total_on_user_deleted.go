package _event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/users"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
)

type DecrementUserTotalOnUserDeleted struct {
	totals users.TotalsRepository
}

func NewDecrementUserTotalOnUserDeleted(totals users.TotalsRepository) *DecrementUserTotalOnUserDeleted {
	return &DecrementUserTotalOnUserDeleted{totals: totals}
}

func (h *DecrementUserTotalOnUserDeleted) Handle(ctx context.Context, e backoffice.UserDeleted) error {
	return h.totals.Decrement(ctx, "author", e.AuthorID)
}
