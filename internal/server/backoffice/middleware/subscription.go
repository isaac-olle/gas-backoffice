package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/server/backoffice/middleware/subscription"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

// SubscriptionMiddleware resolves the subscription through the injected resolver and requires it
// to be the one the authenticated client owns. Backoffice callers are machine clients of a single
// subscription, so ownership is the only authorization. Resource-specific loading is delegated to
// the resolver; the middleware itself only compares the resolved subscription with the owner.
func SubscriptionMiddleware(resolve subscription.Resolver) gin.HandlerFunc {
	return func(c *gin.Context) {
		subscriptionId, err := resolve.Resolve(c.Request.Context(), c)
		if err != nil {
			_ = c.Error(err)
			c.Abort()
			return
		}

		owner, ok := vo.SubscriptionOwnerFromContext(c.Request.Context())
		if !ok || owner != subscriptionId {
			_ = c.Error(app_errors.ForbiddenError("FORBIDDEN_SUBSCRIPTION"))
			c.Abort()
			return
		}

		c.Request = c.Request.WithContext(ids.WithSubscriptionId(c.Request.Context(), subscriptionId))
		c.Next()
	}
}
