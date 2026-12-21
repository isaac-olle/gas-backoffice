package authentication

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/server/middlewares/authentication/authenticators"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
)

type UserManager struct {
	authenticator                 JWTAuthenticator
	verifier                      authenticators.UserManager
	allowedOrigins, cookieOrigins []string
}

func NewUserManager(authenticator JWTAuthenticator, verifier authenticators.UserManager, allowedOrigins, cookieOrigins []string) *UserManager {
	return &UserManager{authenticator: authenticator, verifier: verifier, allowedOrigins: allowedOrigins, cookieOrigins: cookieOrigins}
}

func (a *UserManager) OnlyUsers(roleMiddleware gin.HandlerFunc) gin.HandlerFunc {
	return access(func(c *gin.Context) error {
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

		verify := func(ctx context.Context, token string) (context.Context, error) {
			return a.verifier.Verify(ctx, token, csrfToken, requireCSRF)
		}
		return a.authenticator.authenticate(c, token, verify)
	}, roleMiddleware)
}
