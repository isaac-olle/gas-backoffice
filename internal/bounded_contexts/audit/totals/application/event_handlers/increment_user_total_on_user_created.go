package event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals"
	userManagerEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/user_manager"
)

type IncrementUserTotalOnUserCreated struct {
	totals  totals.Repository
	authors totals.UserAuthorRepository
}

func NewIncrementUserTotalOnUserCreated(repository totals.Repository, authors totals.UserAuthorRepository) *IncrementUserTotalOnUserCreated {
	return &IncrementUserTotalOnUserCreated{totals: repository, authors: authors}
}

func (h *IncrementUserTotalOnUserCreated) Handle(ctx context.Context, e userManagerEvents.UserCreated) error {
	authorID, err := h.authors.UserAuthor(ctx, e.AggregateID())
	if err != nil {
		return err
	}
	return h.totals.Increment(ctx, totals.TableUsers, totals.GroupAuthor, authorID)
}
