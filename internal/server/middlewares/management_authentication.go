package middlewares

import (
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/protocol/session"
	verifyjwt "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs/application/verify_jwt"
	"github.com/isaac-olle/gas-backoffice/internal/server/middlewares/authenticators"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

// CookieAuthentication handles the browser session when a cookie is present.
func CookieAuthentication(queries query.Bus, allowedOrigins, cookieOrigins []string) gin.HandlerFunc {
	cookies := authenticators.NewCookieAuthenticator(cookieOrigins)
	authenticate := Authentication(queries, cookieOrigins)
	return func(c *gin.Context) {
		if _, err := c.Request.Cookie(authenticators.AccessTokenCookieName); err != nil {
			c.Next()
			return
		}
		origin := c.GetHeader("Origin")
		if origin == "null" || !slices.Contains(allowedOrigins, origin) || !cookies.CanProcess(c) {
			_ = c.Error(app_errors.ForbiddenError("ORIGIN_NOT_ALLOWED"))
			c.Abort()
			return
		}
		authenticate(c)
	}
}

// ManagementBearerAuthentication handles requests not resolved by cookie authentication.
func ManagementBearerAuthentication(queries query.Bus, audience string, allowedOrigins, cookieOrigins []string) gin.HandlerFunc {
	bearer := authenticators.NewBearerAuthenticator()
	userBearer := Authentication(queries, cookieOrigins)
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		if _, ok := vo.AuthContextFromContext(ctx); ok {
			c.Next()
			return
		}
		token, err := bearer.Token(c)
		if err != nil {
			_ = c.Error(err)
			c.Abort()
			return
		}

		claims, err := query.DispatchTyped[map[string]any](ctx, queries, verifyjwt.NewQuery(token).
			WithExpectedClaim("iss", audience).
			WithExpectedClaim("aud", audience).
			WithExpectedClaim("typ", session.MachineAccessTokenType).
			WithVerifyExpiration().
			WithClaimsToReturn(map[string]any{"client_id": nil, "sub": nil, "scope": nil}))
		if err != nil {
			// Keep the existing backoffice bearer flow for admitted non-cookie browser origins.
			origins := c.Request.Header.Values("Origin")
			if len(origins) == 1 && slices.Contains(allowedOrigins, origins[0]) && !slices.Contains(cookieOrigins, origins[0]) {
				userBearer(c)
				return
			}
			_ = c.Error(app_errors.UnauthorizedError("INVALID_ACCESS_TOKEN"))
			c.Abort()
			return
		}
		rawClient, _ := claims["client_id"].(string)
		subject, _ := claims["sub"].(string)
		rawScopes, _ := claims["scope"].(string)
		client, err := ids.NewClientIdFromString(rawClient)
		if err != nil || subject != rawClient {
			_ = c.Error(app_errors.UnauthorizedError("INVALID_CLIENT_ACTOR"))
			c.Abort()
			return
		}
		ctx = vo.WithClientActor(ctx, client)
		c.Request = c.Request.WithContext(vo.WithScopes(ctx, vo.ParseScopes(rawScopes)))
		c.Next()
	}
}

// ManagementScopeMiddleware applies the route's policy to its authenticated actor.
func ManagementScopeMiddleware(scope string) gin.HandlerFunc {
	machine := ScopeMiddleware(scope)
	user := RoleMiddleware(vo.SystemAdministratorRole, vo.SubscriptionUserRole)
	return func(c *gin.Context) {
		if _, ok := vo.ClientActorFromContext(c.Request.Context()); ok {
			machine(c)
			return
		}
		user(c)
	}
}
