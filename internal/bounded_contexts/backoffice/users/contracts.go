package users

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type Repository interface {
	persistance.Repository[*User, ids.UserId]
}

// TotalsRepository reconciles and reads the list count projection.
type TotalsRepository interface {
	Sync(ctx context.Context, eventID, aggregateID string) error
	ByAuthor(ctx context.Context, authorID ids.UserId) (int64, error)
}
