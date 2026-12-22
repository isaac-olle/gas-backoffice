package get

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
)

const QueryType query.Type = "query.audit.total.get"

// Counter identifies one counter. GroupID is empty for the global counter.
type Counter struct {
	TableName string
	GroupType string
	GroupID   string
}

// Query asks for one or more counters, answered in the same order.
type Query struct {
	counters []Counter
}

func NewQuery(counters ...Counter) *Query {
	return &Query{counters: counters}
}

func (q *Query) Type() query.Type { return QueryType }

type QueryHandler struct{ service *Service }

func NewQueryHandler(service *Service) *QueryHandler {
	return &QueryHandler{service: service}
}

func (h *QueryHandler) Handle(ctx context.Context, qry query.Query) (any, error) {
	return query.Process[*Query, context.Context](ctx, qry, h.service.Get)
}
