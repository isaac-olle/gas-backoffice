package middleware

import (
	"context"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/application/authenticate"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/middlewares/authentication"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

// AccessTokenCookieName is the HttpOnly cookie the login callback stores the access token in.
const AccessTokenCookieName = "access_token"
const RefreshTokenCookieName = "refresh_token"

// Authentication holds the rules of the user manager: the caller is a browser of an allowed origin
// with a session cookie, mutating requests carry the CSRF token, and the session must be active.
// The shared JWTAuthenticator applies them.
type Authentication struct {
	jwt                           authentication.JWTAuthenticator
	queries                       query.Bus
	allowedOrigins, cookieOrigins []string
}

func NewAuthentication(jwt authentication.JWTAuthenticator, queries query.Bus, allowedOrigins, cookieOrigins []string) *Authentication {
	return &Authentication{jwt: jwt, queries: queries, allowedOrigins: allowedOrigins, cookieOrigins: cookieOrigins}
}

// OnlyUsers authenticates a user session and then runs roleMiddleware, when given.
func (a *Authentication) OnlyUsers(roleMiddleware gin.HandlerFunc) gin.HandlerFunc {
	return authentication.Access(func(c *gin.Context) error {
		if !hasOrigin(c, a.allowedOrigins) || !hasOrigin(c, a.cookieOrigins) {
			return app_errors.ForbiddenError("ORIGIN_NOT_ALLOWED")
		}
		token, err := cookieToken(c)
		if err != nil {
			return err
		}
		method := c.Request.Method
		requireCSRF := method != http.MethodGet && method != http.MethodHead && method != http.MethodOptions
		csrfToken := c.GetHeader("X-CSRF-Token")
		return a.jwt.Authenticate(c, token, func(ctx context.Context, token string) (context.Context, error) {
			return a.verify(ctx, token, csrfToken, requireCSRF)
		})
	}, roleMiddleware)
}

// verify resolves the session behind the token and puts the caller in the context.
func (a *Authentication) verify(ctx context.Context, token, csrfToken string, requireCSRF bool) (context.Context, error) {
	session, err := query.DispatchTyped[vo.AuthContext](ctx, a.queries, authenticate.NewQuery(token, csrfToken, requireCSRF))
	if err != nil {
		return nil, err
	}
	ctx = vo.WithAuthContext(ctx, session)
	ctx = vo.WithAuthor(ctx, session.UserAuthor())
	ctx = ids.WithSessionId(ctx, session.SessionId())
	if session.Picture() != "" {
		ctx = vo.WithPicture(ctx, session.Picture())
	}
	if scopes := session.Scopes(); len(scopes) > 0 {
		ctx = vo.WithScopes(ctx, scopes)
	}
	return ctx, nil
}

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
