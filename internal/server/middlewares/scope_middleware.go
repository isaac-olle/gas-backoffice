package middlewares

import (
	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
)

func ScopeMiddleware(scope string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !vo.HasScope(c.Request.Context(), scope) {
			_ = c.Error(app_errors.ForbiddenError("INSUFFICIENT_SCOPE").
				WithDescription("token does not have required scope: " + scope))
			c.Abort()
			return
		}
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
