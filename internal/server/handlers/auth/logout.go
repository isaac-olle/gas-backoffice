package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	logoutSession "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/application/logout"
	"github.com/isaac-olle/gas-backoffice/internal/server/middlewares/authenticators"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/command"
)

type LogoutHandler struct{ commands command.CommandExecutor }

func NewLogoutHandler(commands command.CommandExecutor) *LogoutHandler {
	return &LogoutHandler{commands: commands}
}

func (h *LogoutHandler) Execute(c *gin.Context) (any, error) {
	accessToken, _ := c.Cookie(authenticators.AccessTokenCookieName)
	refreshToken, _ := c.Cookie(authenticators.RefreshTokenCookieName)
	return nil, h.commands.SingleExecution(c.Request.Context(), logoutSession.NewCommand(accessToken, refreshToken, c.GetHeader("X-CSRF-Token")))
}

func (h *LogoutHandler) Success(c *gin.Context, _ any) error {
	c.SetSameSite(http.SameSiteNoneMode)
	c.SetCookie(authenticators.AccessTokenCookieName, "", -1, "/", "", true, true)
	setRefreshCookie(c, "", -1)
	c.Status(http.StatusNoContent)
	return nil
}

func (h *LogoutHandler) Default(c *gin.Context) { c.Status(http.StatusNoContent) }
