package authentication

import (
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
)

// AccessTokenCookieName is the HttpOnly cookie the backoffice login callback
// stores the access token in.
const AccessTokenCookieName = "access_token"
const RefreshTokenCookieName = "refresh_token"

func hasOrigin(c *gin.Context, allowed []string) bool {
	origins := c.Request.Header.Values("Origin")
	return len(origins) == 1 && origins[0] != "" && origins[0] != "null" && slices.Contains(allowed, origins[0])
}

func cookieToken(c *gin.Context) (string, error) {
	token, err := c.Cookie(AccessTokenCookieName)
	if err != nil || token == "" {
		return "", app_errors.UnauthorizedError("MISSING_TOKEN").WithDescription("missing access token cookie")
	}
	return token, nil
}

func BearerToken(c *gin.Context) (string, error) {
	headers := c.Request.Header.Values("Authorization")
	if len(headers) == 0 {
		return "", app_errors.UnauthorizedError("MISSING_TOKEN").WithDescription("missing bearer token")
	}
	parts := strings.Fields(headers[0])
	if len(headers) != 1 || len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", app_errors.UnauthorizedError("INVALID_AUTHORIZATION_HEADER").WithDescription("expected Authorization: Bearer <token>")
	}
	return parts[1], nil
}
