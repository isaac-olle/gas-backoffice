package authentication

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/application/authenticate"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/protocol/session"
	verifyjwt "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs/application/verify_jwt"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

type Actors int

const (
	UsersOnly Actors = iota
	UsersAndClients
)

type Middleware struct {
	queries                       query.Bus
	audience                      string
	allowedOrigins, cookieOrigins []string
}

func New(queries query.Bus, audience string, allowedOrigins, cookieOrigins []string) *Middleware {
	return &Middleware{queries: queries, audience: audience, allowedOrigins: allowedOrigins, cookieOrigins: cookieOrigins}
}

func (a *Middleware) Access(actors Actors) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := a.authenticate(c, actors); err != nil {
			_ = c.Error(err)
			c.Abort()
			return
		}
		c.Next()
	}
}

func (a *Middleware) authenticate(c *gin.Context, actors Actors) error {
	cookieOrigin := hasOrigin(c, a.cookieOrigins)
	useCookie := cookieOrigin
	if actors == UsersAndClients {
		// On shared routes a present cookie takes precedence over every bearer.
		_, err := c.Request.Cookie(AccessTokenCookieName)
		useCookie = err == nil
		if useCookie && (!cookieOrigin || !hasOrigin(c, a.allowedOrigins)) {
			return app_errors.ForbiddenError("ORIGIN_NOT_ALLOWED")
		}
	}
	if useCookie {
		token, err := cookieToken(c)
		if err != nil {
			return err
		}
		method := c.Request.Method
		return a.session(c, token, method != http.MethodGet && method != http.MethodHead && method != http.MethodOptions)
	}
	token, err := BearerToken(c)
	if err != nil {
		return err
	}
	if actors == UsersAndClients {
		return a.managementBearer(c, token)
	}
	return a.session(c, token, false)
}

func (a *Middleware) session(c *gin.Context, token string, requireCSRF bool) error {
	qry := authenticate.NewQuery(token, c.GetHeader("X-CSRF-Token"), requireCSRF)
	authContext, err := query.DispatchTyped[vo.AuthContext](c.Request.Context(), a.queries, qry)
	if err != nil {
		return err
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
	return nil
}

func (a *Middleware) managementBearer(c *gin.Context, token string) error {
	ctx := c.Request.Context()
	claims, err := query.DispatchTyped[map[string]any](ctx, a.queries, verifyjwt.NewQuery(token).
		WithExpectedClaim("iss", a.audience).
		WithExpectedClaim("aud", a.audience).
		WithExpectedClaim("typ", session.MachineAccessTokenType).
		WithVerifyExpiration().
		WithClaimsToReturn(map[string]any{"client_id": nil, "sub": nil, "scope": nil}))
	if err != nil {
		// Keep the existing backoffice bearer flow for admitted non-cookie browser origins.
		if hasOrigin(c, a.allowedOrigins) && !hasOrigin(c, a.cookieOrigins) {
			return a.session(c, token, false)
		}
		return app_errors.UnauthorizedError("INVALID_ACCESS_TOKEN")
	}
	rawClient, _ := claims["client_id"].(string)
	subject, _ := claims["sub"].(string)
	rawScopes, _ := claims["scope"].(string)
	client, err := ids.NewClientIdFromString(rawClient)
	if err != nil || subject != rawClient {
		return app_errors.UnauthorizedError("INVALID_CLIENT_ACTOR")
	}
	ctx = vo.WithClientActor(ctx, client)
	c.Request = c.Request.WithContext(vo.WithScopes(ctx, vo.ParseScopes(rawScopes)))
	return nil
}
