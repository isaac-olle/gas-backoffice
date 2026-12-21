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
