package get

import (
	"context"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"slices"
)

const QueryType query.Type = "query.backoffice.scope.get"

type Query struct {
	scopeId ids.ScopeId
	author  *vo.UserAuthor
	client  ids.ClientId
	scopes  []string
}

func NewQuery(scopeId ids.ScopeId, author *vo.UserAuthor) *Query {
	return &Query{scopeId: scopeId, author: author}
}

func NewMachineQuery(scopeId ids.ScopeId, client ids.ClientId, scopes []string) *Query {
	return &Query{scopeId: scopeId, client: client, scopes: slices.Clone(scopes)}
}

func (q *Query) Type() query.Type { return QueryType }

type QueryHandler struct{ service *Service }

func NewQueryHandler(service *Service) *QueryHandler {
	return &QueryHandler{service: service}
}

func (h *QueryHandler) Handle(ctx context.Context, qry query.Query) (any, error) {
	return query.Process[*Query, context.Context](ctx, qry, h.service.Get)
}
