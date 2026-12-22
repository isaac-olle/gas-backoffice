package clients

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients"
	clientList "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/application/list"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/helpers"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
)

type ListClientsHandler struct {
	queryBus query.Bus
}

func NewListClientsHandler(queryBus query.Bus) *ListClientsHandler {
	return &ListClientsHandler{queryBus: queryBus}
}

func (h *ListClientsHandler) Execute(c *gin.Context) (any, error) {
	owner, ok := helpers.SubscriptionOwnerFromContext(c.Request.Context())
	if !ok {
		return nil, app_errors.UnauthorizedError("MISSING_SUBSCRIPTION_OWNER")
	}
	page, scope, err := helpers.ParseListPage(c, "clients")
	if err != nil {
		return nil, err
	}
	result, err := query.DispatchTyped[criteria.Page[*clients.Client]](c.Request.Context(), h.queryBus,
		clientList.NewQuery(owner, page))
	if err != nil {
		return nil, err
	}
	return helpers.MakeListPage(result, page, scope, func(row *clients.Client) clients.ClientPrimitives {
		return row.ToPrimitives()
	}, func(row clients.ClientPrimitives) criteria.PageKey {
		return criteria.PageKey{Value: row.Name, ID: row.Id}
	})
}

func (h *ListClientsHandler) Success(c *gin.Context, result any) error {
	c.JSON(http.StatusOK, result)
	return nil
}

func (h *ListClientsHandler) Default(c *gin.Context) {
	c.Status(http.StatusInternalServerError)
}
