package persistance

import "context"

// TotalsRepository reads and maintains totals.
type TotalsRepository interface {
	Total(ctx context.Context, groupType, groupID string) (int64, error)
	Increment(ctx context.Context, groupType, groupID string) error
	Decrement(ctx context.Context, groupType, groupID string) error
}
