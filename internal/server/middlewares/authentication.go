package middlewares

import (
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/application/authenticate"
	"github.com/isaac-olle/gas-backoffice/internal/server/middlewares/authenticators"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

// Authentication uses an explicit Bearer token when provided. Requests from
// cookieOrigins can otherwise authenticate with the HttpOnly access cookie.
func Authentication(queries query.Bus, cookieOrigins []string) gin.HandlerFunc {
	bearer := authenticators.NewBearerAuthenticator()
	cookie := authenticators.NewCookieAuthenticator()

	return func(c *gin.Context) {
		var transport authenticators.Authenticator
		switch {
		case bearer.CanProcess(c):
			transport = bearer
		case slices.Contains(cookieOrigins, c.GetHeader("Origin")) && cookie.CanProcess(c):
			transport = cookie
		default:
			_ = c.Error(app_errors.UnauthorizedError("MISSING_TOKEN"))
			c.Abort()
			return
		}

		token, err := transport.Token(c)
		if err != nil {
			_ = c.Error(err)
			c.Abort()
			return
		}
		method := c.Request.Method
		requireCSRF := transport == cookie && method != http.MethodGet && method != http.MethodHead && method != http.MethodOptions
		qry := authenticate.NewQuery(token, c.GetHeader("X-CSRF-Token"), requireCSRF)
		authContext, err := query.DispatchTyped[vo.AuthContext](c.Request.Context(), queries, qry)
		if err != nil {
			_ = c.Error(err)
			c.Abort()
			return
		}

		ctx := vo.WithAuthContext(c.Request.Context(), authContext)
		ctx = vo.WithAuthor(ctx, authContext.UserAuthor())
		ctx = ids.WithSessionId(ctx, authContext.SessionId())
		if authContext.Picture() != "" {
			ctx = vo.WithPicture(ctx, authContext.Picture())
		}
		if len(authContext.Scopes()) > 0 {
			ctx = vo.WithScopes(ctx, authContext.Scopes())
		}
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
