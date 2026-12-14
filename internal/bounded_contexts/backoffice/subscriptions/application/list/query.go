package list

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

const QueryType query.Type = "query.backoffice.subscription.list"

type Query struct {
	page            criteria.PageRequest
	all             bool
	subscriptionIds []ids.SubscriptionId
}

func NewQuery(all bool, subscriptionIds []ids.SubscriptionId, page criteria.PageRequest) *Query {
	return &Query{page: page, all: all, subscriptionIds: subscriptionIds}
}

func (q *Query) Type() query.Type { return QueryType }

type QueryHandler struct{ service *Service }

func NewQueryHandler(service *Service) *QueryHandler { return &QueryHandler{service: service} }

func (h *QueryHandler) Handle(ctx context.Context, qry query.Query) (any, error) {
	return query.Process[*Query, context.Context](ctx, qry, h.service.List)
}
