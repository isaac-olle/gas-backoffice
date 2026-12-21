package scopes

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes"
	scopeGet "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes/application/get"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

type GetScopeHandler struct {
	queryBus query.Bus
	scopeId  func(context.Context) (ids.ScopeId, bool)
	author   func(context.Context) (*vo.UserAuthor, bool)
}

func NewGetScopeHandler(
	queryBus query.Bus,
	scopeId func(context.Context) (ids.ScopeId, bool),
	author func(context.Context) (*vo.UserAuthor, bool),
) *GetScopeHandler {
	return &GetScopeHandler{queryBus: queryBus, scopeId: scopeId, author: author}
}

func (h *GetScopeHandler) Execute(c *gin.Context) (any, error) {
	scopeId, ok := h.scopeId(c.Request.Context())
	if !ok {
		return nil, app_errors.InternalError("MISSING_SCOPE_ID")
	}
	ctx := c.Request.Context()
	var request *scopeGet.Query
	if client, ok := vo.ClientActorFromContext(ctx); ok {
		grants, _ := vo.ScopesFromContext(ctx)
		request = scopeGet.NewMachineQuery(scopeId, client, grants)
	} else {
		author, ok := h.author(ctx)
		if !ok {
			return nil, app_errors.UnauthorizedError("MISSING_AUTHOR")
		}
		request = scopeGet.NewQuery(scopeId, author)
	}
	scope, err := query.DispatchTyped[*scopes.Scope](ctx, h.queryBus, request)
	if err != nil {
		return nil, err
	}
	return scope.ToPrimitives(), nil
}

func (h *GetScopeHandler) Success(c *gin.Context, result any) error {
	c.JSON(http.StatusOK, result)
	return nil
}

func (h *GetScopeHandler) Default(c *gin.Context) {
	c.Status(http.StatusInternalServerError)
}
