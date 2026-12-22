package auth

import (
	"time"

	"github.com/gin-gonic/gin"
	authentication "github.com/isaac-olle/gas-backoffice/internal/server/user_manager/middleware"
)

const refreshCookiePath = "/v1/user_manager/auth"

func setSessionCookies(c *gin.Context, accessToken, refreshToken string, accessExpiresAt, sessionExpiresAt time.Time) {
	now := time.Now()
	c.SetCookie(authentication.AccessTokenCookieName, accessToken, cookieMaxAge(now, accessExpiresAt), "/", "", true, true)
	setRefreshCookie(c, refreshToken, cookieMaxAge(now, sessionExpiresAt))
}

func cookieMaxAge(now, expiresAt time.Time) int {
	seconds := int(expiresAt.Sub(now) / time.Second)
	if seconds < 1 {
		return -1
	}
	return seconds
}

func setRefreshCookie(c *gin.Context, token string, maxAge int) {
	c.SetCookie(authentication.RefreshTokenCookieName, token, maxAge, refreshCookiePath, "", true, true)
	// Clear the cookie issued by deployments that used the root path.
	c.SetCookie(authentication.RefreshTokenCookieName, "", -1, "/", "", true, true)
}
