package authentication

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

// ResolveLogoutSession resolves the current session from either browser token
// and validates its CSRF token before exposing the session ID to the handler.
// Invalid or absent sessions continue without an ID so logout remains idempotent.
func ResolveLogoutSession(resolver auth.SessionTokenResolver) gin.HandlerFunc {
	return func(c *gin.Context) {
		accessToken, _ := c.Cookie(AccessTokenCookieName)
		refreshToken, _ := c.Cookie(RefreshTokenCookieName)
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
