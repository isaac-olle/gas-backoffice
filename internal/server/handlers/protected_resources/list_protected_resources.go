package protected_resources

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources"
	prList "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/application/list"
	"github.com/isaac-olle/gas-backoffice/internal/server/handlers/helpers"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
)

type ListProtectedResourcesHandler struct {
	queryBus query.Bus
}

func NewListProtectedResourcesHandler(queryBus query.Bus) *ListProtectedResourcesHandler {
	return &ListProtectedResourcesHandler{queryBus: queryBus}
}

func (h *ListProtectedResourcesHandler) Execute(c *gin.Context) (any, error) {
	author, ok := vo.AuthorFromContext(c.Request.Context())
	if !ok {
		return nil, app_errors.UnauthorizedError("MISSING_AUTHOR")
	}
	page, scope, err := helpers.ParseListPage(c, "protected-resources")
	if err != nil {
		return nil, err
	}
	result, err := query.DispatchTyped[criteria.Page[*protected_resources.ProtectedResource]](c.Request.Context(), h.queryBus,
		prList.NewQuery(author, page))
	if err != nil {
		return nil, err
	}
	return helpers.MakeListPage(result, page, scope, func(row *protected_resources.ProtectedResource) protected_resources.ProtectedResourcePrimitives {
		return row.ToPrimitives()
	}, func(row protected_resources.ProtectedResourcePrimitives) criteria.PageKey {
		return criteria.PageKey{Value: row.Name, ID: row.Id}
	})
}

func (h *ListProtectedResourcesHandler) Success(c *gin.Context, result any) error {
	c.JSON(http.StatusOK, result)
	return nil
}

func (h *ListProtectedResourcesHandler) Default(c *gin.Context) {
	c.Status(http.StatusInternalServerError)
}
