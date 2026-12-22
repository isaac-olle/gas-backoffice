package middleware

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/middlewares/authentication"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/middlewares/authentication/authenticators"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

// AuthenticationRules are the rules of the backoffice context.
type AuthenticationRules struct {
	// ProtectedResourceId signs the tokens issued for backoffice (the "iss" claim).
	ProtectedResourceId string
	// URL is backoffice's own URL, which every token must carry as "aud".
	URL string
	// Subscription is the GAS subscription that owns every operation of the request. The scopes a route
	// requires belong to the GAS protected resource and only clients of that subscription can hold them.
	Subscription ids.SubscriptionId
}

// Authentication authenticates backoffice callers with a Bearer token. The shared
// JWTAuthenticator applies the rules above and the policy below.
type Authentication struct {
	jwt      authentication.JWTAuthenticator
	verifier authenticators.Machine
}

func NewAuthentication(jwt authentication.JWTAuthenticator, queries query.Bus, rules AuthenticationRules) *Authentication {
	policy := subscriptionOwner{subscription: rules.Subscription}
	return &Authentication{
		jwt:      jwt,
		verifier: authenticators.NewMachine(queries, rules.ProtectedResourceId, rules.URL, policy),
	}
}

// OnlyClients requires a valid backoffice access token issued by protocol for backoffice.
func (a *Authentication) OnlyClients() gin.HandlerFunc { return a.jwt.Bearer(a.verifier.Verify) }

// subscriptionOwner makes the GAS subscription the owner of the request's operations.
type subscriptionOwner struct{ subscription ids.SubscriptionId }

func (p subscriptionOwner) Allow(ctx context.Context, _ ids.ClientId) (context.Context, error) {
	return vo.WithSubscriptionOwner(ctx, p.subscription), nil
}
