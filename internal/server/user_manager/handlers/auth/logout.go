package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	logoutSession "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/application/logout"
	authentication "github.com/isaac-olle/gas-backoffice/internal/server/user_manager/middleware"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/command"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

type LogoutHandler struct{ commands command.CommandExecutor }

func NewLogoutHandler(commands command.CommandExecutor) *LogoutHandler {
	return &LogoutHandler{commands: commands}
}

func (h *LogoutHandler) Execute(c *gin.Context) (any, error) {
	sessionID, ok := ids.SessionIdFromContext(c.Request.Context())
	if !ok {
		return nil, nil
	}
	return nil, h.commands.SingleExecution(c.Request.Context(), logoutSession.NewCommand(sessionID))
}

func (h *LogoutHandler) Success(c *gin.Context, _ any) error {
	c.SetSameSite(http.SameSiteNoneMode)
	c.SetCookie(authentication.AccessTokenCookieName, "", -1, "/", "", true, true)
	setRefreshCookie(c, "", -1)
	c.Status(http.StatusNoContent)
	return nil
}

func (h *LogoutHandler) Default(c *gin.Context) { c.Status(http.StatusNoContent) }
