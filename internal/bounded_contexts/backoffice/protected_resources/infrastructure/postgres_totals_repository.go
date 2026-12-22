package infrastructure

import (
	"context"

	totalsInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals/infrastructure"
)

type PostgresTotalsRepository struct {
	totalsRepository *totalsInfra.TotalsRepository
}

func NewPostgresTotalsRepository(totalsRepository *totalsInfra.TotalsRepository) *PostgresTotalsRepository {
	return &PostgresTotalsRepository{totalsRepository: totalsRepository}
}

func (r *PostgresTotalsRepository) Increment(ctx context.Context, groupType, groupID string) error {
	return r.totalsRepository.Increment(ctx, "protected_resources", groupType, groupID)
}

func (r *PostgresTotalsRepository) Decrement(ctx context.Context, groupType, groupID string) error {
	return r.totalsRepository.Decrement(ctx, "protected_resources", groupType, groupID)
}

func (r *PostgresTotalsRepository) Total(ctx context.Context, groupType, groupID string) (int64, error) {
	return r.totalsRepository.Total(ctx, "protected_resources", groupType, groupID)
}

func (r *PostgresTotalsRepository) BySubscriptions(ctx context.Context, subscriptionIDs []string) (int64, error) {
	return r.totalsRepository.ByGroups(ctx, "protected_resources", "subscription", subscriptionIDs)
}
