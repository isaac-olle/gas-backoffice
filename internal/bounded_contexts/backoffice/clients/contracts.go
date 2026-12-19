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
	persistance.TotalsRepository
	BySubscriptions(ctx context.Context, subscriptionIDs []string) (int64, error)
}
