package subscriptions

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions/application/soft_delete"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/command"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

type SoftDeleteHandler struct {
	commands command.CommandExecutor
	id       func(context.Context) (ids.SubscriptionId, bool)
	author   func(context.Context) (*vo.UserAuthor, bool)
}

func NewSoftDeleteHandler(
	commands command.CommandExecutor,
	id func(context.Context) (ids.SubscriptionId, bool),
	author func(context.Context) (*vo.UserAuthor, bool),
) *SoftDeleteHandler {
	return &SoftDeleteHandler{commands: commands, id: id, author: author}
}

func (h *SoftDeleteHandler) Execute(c *gin.Context) (any, error) {
	ctx := c.Request.Context()
	id, ok := h.id(ctx)
	if !ok {
		return nil, app_errors.BadRequestError("INVALID_SUBSCRIPTION_ID")
	}
	author, ok := h.author(ctx)
	if !ok {
		return nil, app_errors.UnauthorizedError("MISSING_AUTHOR")
	}
	return nil, h.commands.SingleExecution(ctx, soft_delete.NewCommand(id, author))
}

func (*SoftDeleteHandler) Success(c *gin.Context, _ any) error {
	c.Status(http.StatusNoContent)
	return nil
}

func (*SoftDeleteHandler) Default(c *gin.Context) { c.Status(http.StatusInternalServerError) }
