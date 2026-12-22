package authenticators

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/protocol/session"
	verifyjwt "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs/application/verify_jwt"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

// ClientPolicy is the part of a context's rules that is specific to it: which authenticated clients
// it accepts. It may enrich the context, for example with the subscription the client operates on.
type ClientPolicy interface {
	Allow(ctx context.Context, client ids.ClientId) (context.Context, error)
}

// Machine applies the rules of a bounded context to a client-credentials access token issued by
// protocol. The token must be signed for the context's protected resource (issuer), carry the
// context's own URL as audience, and belong to a client its policy accepts. The scopes of the token
// are placed in the context so routes can require them.
type Machine struct {
	queries  query.Bus
	issuer   string
	audience string
	policy   ClientPolicy
}

func NewMachine(queries query.Bus, issuer, audience string, policy ClientPolicy) Machine {
	return Machine{queries: queries, issuer: issuer, audience: audience, policy: policy}
}

func (a Machine) Verify(ctx context.Context, token string) (context.Context, error) {
	qry := verifyjwt.NewQuery(token).
		WithExpectedClaim("iss", a.issuer).
		WithExpectedClaim("aud", a.audience).
		WithExpectedClaim("typ", session.MachineAccessTokenType).
		WithVerifyExpiration().
		WithClaimsToReturn(map[string]any{"client_id": nil, "sub": nil, "scope": nil})
	claims, err := query.DispatchTyped[map[string]any](ctx, a.queries, qry)
	if err != nil {
		return nil, app_errors.UnauthorizedError("INVALID_ACCESS_TOKEN")
	}
	rawClient, _ := claims["client_id"].(string)
	subject, _ := claims["sub"].(string)
	client, err := ids.NewClientIdFromString(rawClient)
	if err != nil || subject != rawClient {
		return nil, app_errors.UnauthorizedError("INVALID_CLIENT_ACTOR")
	}
	rawScopes, _ := claims["scope"].(string)
	return a.policy.Allow(vo.WithScopes(ctx, vo.ParseScopes(rawScopes)), client)
}
