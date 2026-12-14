package infrastructure

import (
	"context"

	pg "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
)

type PostgresTotalsRepository struct {
	store *pg.TotalsStore
}

func NewPostgresTotalsRepository(store *pg.TotalsStore) *PostgresTotalsRepository {
	return &PostgresTotalsRepository{store: store}
}

func (r *PostgresTotalsRepository) Sync(ctx context.Context, eventID, aggregateID string) error {
	return r.store.SyncMember(ctx, "protected_resources", eventID, aggregateID)
}

func (r *PostgresTotalsRepository) Global(ctx context.Context) (int64, error) {
	return r.store.Global(ctx, "protected_resources")
}

func (r *PostgresTotalsRepository) Scoped(ctx context.Context, subscriptionIDs []string) (int64, error) {
	return r.store.Scoped(ctx, "protected_resources", "subscription", subscriptionIDs)
}
