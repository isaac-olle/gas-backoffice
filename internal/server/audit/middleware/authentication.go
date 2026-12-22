package middleware

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/middlewares/authentication"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/middlewares/authentication/authenticators"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

const ErrClientNotAllowed app_errors.ErrorCode = "CLIENT_NOT_ALLOWED"

// AuthenticationRules are the rules of the audit context.
type AuthenticationRules struct {
	// ProtectedResourceId signs the tokens issued for audit (the "iss" claim).
	ProtectedResourceId string
	// URL is audit's own URL, which every token must carry as "aud".
	URL string
	// Client is the only client audit accepts: the Gas User Manager client.
	Client ids.ClientId
}

// Authentication authenticates audit callers with a Bearer token. Audit accepts a single client,
// so the rule is an equality on the token's client; the shared JWTAuthenticator applies it.
type Authentication struct {
	jwt      authentication.JWTAuthenticator
	verifier authenticators.Machine
}

func NewAuthentication(jwt authentication.JWTAuthenticator, queries query.Bus, rules AuthenticationRules) *Authentication {
	return &Authentication{
		jwt:      jwt,
		verifier: authenticators.NewMachine(queries, rules.ProtectedResourceId, rules.URL, onlyClient{allowed: rules.Client}),
	}
}

// OnlyClients requires a valid audit access token issued to the accepted client.
func (a *Authentication) OnlyClients() gin.HandlerFunc { return a.jwt.Bearer(a.verifier.Verify) }

type onlyClient struct{ allowed ids.ClientId }

func (p onlyClient) Allow(ctx context.Context, client ids.ClientId) (context.Context, error) {
	if client != p.allowed {
		return nil, app_errors.ForbiddenError(ErrClientNotAllowed)
	}
	return ctx, nil
}
