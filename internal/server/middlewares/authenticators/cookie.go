package authenticators

import (
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
)

// AccessTokenCookieName is the HttpOnly cookie the backoffice login callback
// stores the access token in.
const AccessTokenCookieName = "access_token"
const RefreshTokenCookieName = "refresh_token"

type CookieAuthenticator struct {
	allowedOrigins []string
}

func NewCookieAuthenticator(allowedOrigins []string) *CookieAuthenticator {
	return &CookieAuthenticator{allowedOrigins: slices.Clone(allowedOrigins)}
}

func (a *CookieAuthenticator) CanProcess(c *gin.Context) bool {
	origins := c.Request.Header.Values("Origin")
	return len(origins) == 1 && origins[0] != "" && slices.Contains(a.allowedOrigins, origins[0])
}

func (a *CookieAuthenticator) Token(c *gin.Context) (string, error) {
	token, err := c.Cookie(AccessTokenCookieName)
	if err != nil || token == "" {
		return "", app_errors.UnauthorizedError("MISSING_TOKEN").WithDescription("missing access token cookie")
	}
	return token, nil
}
