package subscriptions

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type Repository interface {
	Save(context.Context, *Subscription) error
	SearchById(context.Context, ids.SubscriptionId) (*Subscription, error)
}

type ListRepository interface {
	Page(context.Context, []ids.SubscriptionId, bool, criteria.PageRequest) (criteria.Page[Summary], error)
}

type TotalsRepository interface {
	persistance.TotalsRepository
}

type SoftDeleteRepository interface {
	SearchById(context.Context, ids.SubscriptionId) (*Subscription, error)
	SoftDelete(context.Context, *Subscription) error
}

type Summary struct {
	Id       string `json:"id"`
	Name     string `json:"name"`
	IsSystem bool   `json:"is_system"`
}

// ResourceProjection is the read model of the resources each subscription owns. It is fed only by
// the handlers of backoffice events. Every operation is idempotent so a redelivered event is harmless.
type ResourceProjection interface {
	AssignClient(ctx context.Context, subscription ids.SubscriptionId, client ids.ClientId, name string) error
	ReleaseClient(ctx context.Context, subscription ids.SubscriptionId, client ids.ClientId) error
	AssignProtectedResource(ctx context.Context, subscription ids.SubscriptionId, resource ids.ProtectedResourceId, name string) error
	ReleaseProtectedResource(ctx context.Context, subscription ids.SubscriptionId, resource ids.ProtectedResourceId) error
	AssignScope(ctx context.Context, subscription ids.SubscriptionId, scope ids.ScopeId, resource ids.ProtectedResourceId, name string) error
	ReleaseScope(ctx context.Context, subscription ids.SubscriptionId, scope ids.ScopeId) error
}
