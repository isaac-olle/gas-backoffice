package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/application/create_session"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/logger"
	"github.com/isaac-olle/gas-backoffice/internal/shared/request_id"
)

type CallbackHandler struct {
	queryBus query.Bus
	log      logger.Logger
}

func NewCallbackHandler(queryBus query.Bus, log logger.Logger) *CallbackHandler {
	return &CallbackHandler{queryBus: queryBus, log: log}
}

type callbackRequest struct {
	Code  string `json:"code" binding:"required"`
	State string `json:"state" binding:"required"`
}

func (h *CallbackHandler) Execute(c *gin.Context) (any, error) {
	var req callbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, app_errors.InvalidRequestBodyError(err)
	}
	loginBinding, err := c.Cookie(loginBindingCookieName)
	cookieStatus := "present"
	switch {
	case err != nil:
		cookieStatus = "missing"
	case loginBinding == "":
		cookieStatus = "empty"
	}
	h.log.Info("Login callback received",
		logger.Field{Key: "request_id", Value: c.GetString(request_id.Header)},
		logger.Field{Key: "host", Value: c.Request.Host},
		logger.Field{Key: "binding_cookie", Value: cookieStatus},
	)
	return h.queryBus.Dispatch(c.Request.Context(), create_session.NewQuery(req.Code, req.State, loginBinding))
}

func (h *CallbackHandler) Success(c *gin.Context, result any) error {
	res := result.(create_session.Result)
	c.SetSameSite(http.SameSiteNoneMode)
	setSessionCookies(c, res.AccessToken, res.RefreshToken, res.AccessExpiresAt, res.SessionExpiresAt)
	setLoginBindingCookie(c, "", -1)
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"csrf_token": res.CSRFToken})
	return nil
}

func (h *CallbackHandler) Default(c *gin.Context) {
	c.Status(http.StatusInternalServerError)
}
