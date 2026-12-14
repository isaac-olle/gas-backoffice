package infrastructure

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	pg "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
)

type PostgresTotalsRepository struct {
	store *pg.TotalsStore
}

func NewPostgresTotalsRepository(store *pg.TotalsStore) *PostgresTotalsRepository {
	return &PostgresTotalsRepository{store: store}
}

func (r *PostgresTotalsRepository) Sync(ctx context.Context, eventID, aggregateID string) error {
	return r.store.SyncMember(ctx, "users", eventID, aggregateID)
}

func (r *PostgresTotalsRepository) ByAuthor(ctx context.Context, authorID ids.UserId) (int64, error) {
	return r.store.Scoped(ctx, "users", "author", []string{authorID.String()})
}
