package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	backofficeAuth "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth"
	logoutSession "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/application/logout"
	verifyJwt "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs/application/verify_jwt"
	"github.com/isaac-olle/gas-backoffice/internal/server/middlewares/authenticators"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/command"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

type LogoutHandler struct {
	commands            command.CommandExecutor
	queries             query.Bus
	issuer              string
	cookieAuthenticator *authenticators.CookieAuthenticator
}

func NewLogoutHandler(commands command.CommandExecutor, queries query.Bus, issuer string, cookieAuthenticator *authenticators.CookieAuthenticator) *LogoutHandler {
	return &LogoutHandler{commands: commands, queries: queries, issuer: issuer, cookieAuthenticator: cookieAuthenticator}
}

func (h *LogoutHandler) Execute(c *gin.Context) (any, error) {
	sessionID, ok := h.sessionID(c, authenticators.AccessTokenCookieName, backofficeAuth.AccessTokenType)
	if !ok {
		sessionID, ok = h.sessionID(c, authenticators.RefreshTokenCookieName, backofficeAuth.RefreshTokenType)
	}
	if !ok {
		return nil, nil
	}
	if err := h.cookieAuthenticator.VerifyCSRF(c, sessionID.String()); err != nil {
		return nil, err
	}
	return nil, h.commands.SingleExecution(c.Request.Context(), logoutSession.NewCommand(sessionID))
}

func (h *LogoutHandler) sessionID(c *gin.Context, cookieName, tokenType string) (ids.SessionId, bool) {
	token, err := c.Cookie(cookieName)
	if err != nil || token == "" {
		return ids.SessionId{}, false
	}
	qry := verifyJwt.NewQuery(token).
		WithExpectedClaim("iss", h.issuer).
		WithExpectedClaim("aud", h.issuer).
		WithExpectedClaim(backofficeAuth.TokenTypeClaim, tokenType).
		WithVerifyExpiration().
		WithClaimsToReturn(map[string]any{"sid": nil})
	claims, err := query.DispatchTyped[map[string]any](c.Request.Context(), h.queries, qry)
	if err != nil {
		return ids.SessionId{}, false
	}
	raw, ok := claims["sid"].(string)
	if !ok {
		return ids.SessionId{}, false
	}
	sessionID, err := ids.NewSessionIdFromString(raw)
	return sessionID, err == nil
}

func (h *LogoutHandler) Success(c *gin.Context, _ any) error {
	c.SetSameSite(http.SameSiteNoneMode)
	c.SetCookie(authenticators.AccessTokenCookieName, "", -1, "/", "", true, true)
	setRefreshCookie(c, "", -1)
	c.Status(http.StatusNoContent)
	return nil
}

func (h *LogoutHandler) Default(c *gin.Context) { c.Status(http.StatusNoContent) }
