package auth

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	backofficeAuth "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/application/initiate_login"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/logger"
	"github.com/isaac-olle/gas-backoffice/internal/shared/request_id"
)

const loginBindingCookieName = "__Host-backoffice_login"

type LoginHandler struct {
	queryBus query.Bus
	log      logger.Logger
}

func NewLoginHandler(queryBus query.Bus, log logger.Logger) *LoginHandler {
	return &LoginHandler{queryBus: queryBus, log: log}
}

func (h *LoginHandler) Execute(c *gin.Context) (any, error) {
	qry := initiate_login.NewQuery(c.Query("idp_reference_name"))
	return h.queryBus.Dispatch(c.Request.Context(), qry)
}

func (h *LoginHandler) Success(c *gin.Context, result any) error {
	res := result.(initiate_login.Result)
	c.Header("Cache-Control", "no-store")
	setLoginBindingCookie(c, res.LoginBinding, int(backofficeAuth.LoginStateTTL/time.Second))
	h.log.Info("Login binding cookie issued",
		logger.Field{Key: "request_id", Value: c.GetString(request_id.Header)},
		logger.Field{Key: "host", Value: c.Request.Host},
	)
	c.Redirect(http.StatusFound, res.AuthorizationURL)
	return nil
}

func setLoginBindingCookie(c *gin.Context, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: loginBindingCookieName, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteNoneMode,
	})
}

func (h *LoginHandler) Default(c *gin.Context) {
	c.Status(http.StatusInternalServerError)
}
