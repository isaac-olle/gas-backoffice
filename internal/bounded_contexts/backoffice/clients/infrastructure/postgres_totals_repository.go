package infrastructure

import (
	"context"

	pg "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
)

type PostgresTotalsRepository struct {
	totalsRepository *pg.TotalsRepository
}

func NewPostgresTotalsRepository(totalsRepository *pg.TotalsRepository) *PostgresTotalsRepository {
	return &PostgresTotalsRepository{totalsRepository: totalsRepository}
}

func (r *PostgresTotalsRepository) Increment(ctx context.Context, groupType, groupID string) error {
	return r.totalsRepository.Increment(ctx, "clients", groupType, groupID)
}

func (r *PostgresTotalsRepository) Decrement(ctx context.Context, groupType, groupID string) error {
	return r.totalsRepository.Decrement(ctx, "clients", groupType, groupID)
}

func (r *PostgresTotalsRepository) Total(ctx context.Context, groupType, groupID string) (int64, error) {
	return r.totalsRepository.Total(ctx, "clients", groupType, groupID)
}

func (r *PostgresTotalsRepository) BySubscriptions(ctx context.Context, subscriptionIDs []string) (int64, error) {
	return r.totalsRepository.ByGroups(ctx, "clients", "subscription", subscriptionIDs)
}
