package users

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/users"
	userList "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/users/application/list"
	"github.com/isaac-olle/gas-backoffice/internal/server/handlers/helpers"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

type ListUsersHandler struct {
	queryBus query.Bus
	userId   func(context.Context) (ids.UserId, bool)
}

func NewListUsersHandler(queryBus query.Bus, userId func(context.Context) (ids.UserId, bool)) *ListUsersHandler {
	return &ListUsersHandler{queryBus: queryBus, userId: userId}
}

func (h *ListUsersHandler) Execute(c *gin.Context) (any, error) {
	userId, ok := h.userId(c.Request.Context())
	if !ok {
		return nil, app_errors.InternalError("MISSING_USER_ID")
	}
	page, scope, err := helpers.ParseListPage(c, "users/"+userId.String())
	if err != nil {
		return nil, err
	}
	result, err := query.DispatchTyped[criteria.Page[*users.User]](c.Request.Context(), h.queryBus,
		userList.NewQuery(userId, page))
	if err != nil {
		return nil, err
	}
	return helpers.MakeListPage(result, page, scope, func(row *users.User) users.UserPrimitives {
		return row.ToPrimitives()
	}, func(row users.UserPrimitives) criteria.PageKey {
		return criteria.PageKey{Value: row.Name, ID: row.Id}
	})
}

func (h *ListUsersHandler) Success(c *gin.Context, result any) error {
	c.JSON(http.StatusOK, result)
	return nil
}

func (h *ListUsersHandler) Default(c *gin.Context) {
	c.Status(http.StatusInternalServerError)
}
