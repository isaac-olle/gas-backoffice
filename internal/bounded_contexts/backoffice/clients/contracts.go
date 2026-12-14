package clients

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type Repository interface {
	persistance.Repository[*Client, ids.ClientId]
}

// TotalsRepository reconciles and reads the list count projection.
type TotalsRepository interface {
	Sync(ctx context.Context, aggregateID string) error
	Global(ctx context.Context) (int64, error)
	BySubscriptions(ctx context.Context, subscriptionIDs []string) (int64, error)
}
