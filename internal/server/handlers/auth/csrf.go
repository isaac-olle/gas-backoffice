package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/application/get_csrf_token"
	"github.com/isaac-olle/gas-backoffice/internal/server/middlewares/authenticators"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
)

type CSRFHandler struct{ queries query.Bus }

func NewCSRFHandler(queries query.Bus) *CSRFHandler { return &CSRFHandler{queries: queries} }

func (h *CSRFHandler) Execute(c *gin.Context) (any, error) {
	accessToken, _ := c.Cookie(authenticators.AccessTokenCookieName)
	refreshToken, _ := c.Cookie(authenticators.RefreshTokenCookieName)
	return h.queries.Dispatch(c.Request.Context(), get_csrf_token.NewQuery(accessToken, refreshToken))
}

func (h *CSRFHandler) Success(c *gin.Context, result any) error {
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"csrf_token": result})
	return nil
}

func (h *CSRFHandler) Default(c *gin.Context) {
	c.Status(http.StatusInternalServerError)
}
