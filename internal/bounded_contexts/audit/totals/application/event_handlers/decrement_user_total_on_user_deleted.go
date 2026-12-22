package event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals"
	userManagerEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/user_manager"
)

type DecrementUserTotalOnUserDeleted struct {
	totals totals.Repository
}

func NewDecrementUserTotalOnUserDeleted(repository totals.Repository) *DecrementUserTotalOnUserDeleted {
	return &DecrementUserTotalOnUserDeleted{totals: repository}
}

func (h *DecrementUserTotalOnUserDeleted) Handle(ctx context.Context, e userManagerEvents.UserDeleted) error {
	return h.totals.Decrement(ctx, totals.TableUsers, totals.GroupAuthor, e.AuthorID)
}
