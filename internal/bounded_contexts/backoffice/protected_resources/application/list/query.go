package list

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
)

const QueryType query.Type = "query.backoffice.protected_resource.list"

// Query lists protected resources visible to the caller's allowed
// subscriptions.
type Query struct {
	page   criteria.PageRequest
	author *vo.UserAuthor
}

func NewQuery(author *vo.UserAuthor, page criteria.PageRequest) *Query {
	return &Query{page: page, author: author}
}

func (q *Query) Type() query.Type { return QueryType }

type QueryHandler struct{ service *Service }

func NewQueryHandler(service *Service) *QueryHandler {
	return &QueryHandler{service: service}
}

func (h *QueryHandler) Handle(ctx context.Context, qry query.Query) (any, error) {
	return query.Process[*Query, context.Context](ctx, qry, h.service.List)
}
