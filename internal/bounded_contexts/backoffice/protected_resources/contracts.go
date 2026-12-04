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
