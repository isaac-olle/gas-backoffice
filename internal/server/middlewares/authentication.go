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
		result, err := query.DispatchTyped[authenticate.Result](c.Request.Context(), queries, qry)
		if err != nil {
			_ = c.Error(err)
			c.Abort()
			return
		}

		ctx := vo.WithAuthor(c.Request.Context(), result.Author)
		if result.Picture != "" {
			ctx = vo.WithPicture(ctx, result.Picture)
		}
		if len(result.Scopes) > 0 {
			ctx = vo.WithScopes(ctx, result.Scopes)
		}
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
