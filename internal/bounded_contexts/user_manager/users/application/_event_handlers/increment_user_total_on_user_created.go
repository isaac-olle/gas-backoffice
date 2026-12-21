package _event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/users"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
)

type IncrementUserTotalOnUserCreated struct {
	totals  users.TotalsRepository
	authors users.UserAuthorRepository
}

func NewIncrementUserTotalOnUserCreated(totals users.TotalsRepository, authors users.UserAuthorRepository) *IncrementUserTotalOnUserCreated {
	return &IncrementUserTotalOnUserCreated{totals: totals, authors: authors}
}

func (h *IncrementUserTotalOnUserCreated) Handle(ctx context.Context, e backoffice.UserCreated) error {
	authorID, err := h.authors.UserAuthor(ctx, e.AggregateID())
	if err != nil {
		return err
	}
	return h.totals.Increment(ctx, "author", authorID)
}
