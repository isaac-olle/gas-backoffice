package authentication

import (
	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/server/middlewares/authentication/authenticators"
)

type Backoffice struct {
	authenticator JWTAuthenticator
	verifier      authenticators.Backoffice
	users         *UserManager
}

func NewBackoffice(authenticator JWTAuthenticator, verifier authenticators.Backoffice, users *UserManager) *Backoffice {
	return &Backoffice{authenticator: authenticator, verifier: verifier, users: users}
}

func (a *Backoffice) OnlyUsers(roleMiddleware gin.HandlerFunc) gin.HandlerFunc {
	return a.users.OnlyUsers(roleMiddleware)
}

func (a *Backoffice) OnlyClients() gin.HandlerFunc {
	return access(func(c *gin.Context) error {
		token, err := BearerToken(c)
		if err != nil {
			return err
		}
		return a.authenticator.authenticate(c, token, a.verifier.Verify)
	}, nil)
}
