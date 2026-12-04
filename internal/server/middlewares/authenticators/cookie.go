package authenticators

import (
	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
)

// AccessTokenCookieName is the HttpOnly cookie the backoffice login callback
// stores the access token in.
const AccessTokenCookieName = "access_token"
const RefreshTokenCookieName = "refresh_token"

type CookieAuthenticator struct{}

func NewCookieAuthenticator() *CookieAuthenticator {
	return &CookieAuthenticator{}
}

func (a *CookieAuthenticator) CanProcess(c *gin.Context) bool {
	_, err := c.Request.Cookie(AccessTokenCookieName)
	return err == nil
}

func (a *CookieAuthenticator) Token(c *gin.Context) (string, error) {
	token, err := c.Cookie(AccessTokenCookieName)
	if err != nil || token == "" {
		return "", app_errors.UnauthorizedError("MISSING_TOKEN").WithDescription("missing access token cookie")
	}
	return token, nil
}
