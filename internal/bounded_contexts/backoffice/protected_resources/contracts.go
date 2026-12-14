package protected_resources

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type Repository interface {
	persistance.Repository[*ProtectedResource, ids.ProtectedResourceId]
	// SearchByIdIncludingDeleted returns the resource and its soft-deletion state.
	// A missing row returns nil, false, nil.
	SearchByIdIncludingDeleted(context.Context, ids.ProtectedResourceId) (*ProtectedResource, bool, error)
}

// TotalsRepository reconciles and reads the list count projection.
type TotalsRepository interface {
	Sync(ctx context.Context, eventID, aggregateID string) error
	Global(ctx context.Context) (int64, error)
	Scoped(ctx context.Context, subscriptionIDs []string) (int64, error)
}
