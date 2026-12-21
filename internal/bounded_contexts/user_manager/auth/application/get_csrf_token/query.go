package get_csrf_token

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
)

const QueryType query.Type = "query.backoffice.auth.get_csrf_token"

type Query struct {
	accessToken  string
	refreshToken string
}

func NewQuery(accessToken, refreshToken string) *Query {
	return &Query{accessToken: accessToken, refreshToken: refreshToken}
}

func (q *Query) Type() query.Type { return QueryType }

type QueryHandler struct{ service *Service }

func NewQueryHandler(service *Service) *QueryHandler { return &QueryHandler{service: service} }

func (h *QueryHandler) Handle(ctx context.Context, qry query.Query) (any, error) {
	return query.Process[*Query, context.Context](ctx, qry, h.service.Get)
}
