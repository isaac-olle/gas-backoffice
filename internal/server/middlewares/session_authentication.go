package middlewares

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth"
	"github.com/isaac-olle/gas-backoffice/internal/server/middlewares/authenticators"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

// SessionAuthentication resolves the current session from either browser token
// and validates its CSRF token before exposing the session ID to the handler.
// Invalid or absent sessions continue without an ID so logout remains idempotent.
func SessionAuthentication(resolver auth.SessionTokenResolver) gin.HandlerFunc {
	return func(c *gin.Context) {
		accessToken, _ := c.Cookie(authenticators.AccessTokenCookieName)
		refreshToken, _ := c.Cookie(authenticators.RefreshTokenCookieName)
		session, err := resolver.ResolveAccessToken(c.Request.Context(), accessToken, c.GetHeader("X-CSRF-Token"), true)
		if err != nil {
			var appErr *app_errors.AppError
			if errors.As(err, &appErr) && appErr.Type == app_errors.UnauthorizedErrorType {
				session, err = resolver.ResolveRefreshToken(c.Request.Context(), refreshToken, c.GetHeader("X-CSRF-Token"), true)
			}
		}
		if err != nil {
			var appErr *app_errors.AppError
			if errors.As(err, &appErr) && appErr.Type == app_errors.UnauthorizedErrorType {
				c.Next()
				return
			}
			_ = c.Error(err)
			c.Abort()
			return
		}
		if session == nil {
			c.Next()
			return
		}
		c.Request = c.Request.WithContext(ids.WithSessionId(c.Request.Context(), session.Id()))
		c.Next()
	}
}
