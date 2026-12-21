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

// Backoffice verifies client-credentials tokens issued by protocol for GAS Backoffice.
type Backoffice struct {
	queries  query.Bus
	audience string
}

func NewBackoffice(queries query.Bus, audience string) Backoffice {
	return Backoffice{queries: queries, audience: audience}
}

func (a Backoffice) Verify(ctx context.Context, token string) (context.Context, error) {
	qry := verifyjwt.NewQuery(token).
		WithExpectedClaim("iss", a.audience).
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
	rawScopes, _ := claims["scope"].(string)
	client, err := ids.NewClientIdFromString(rawClient)
	if err != nil || subject != rawClient {
		return nil, app_errors.UnauthorizedError("INVALID_CLIENT_ACTOR")
	}
	return vo.WithScopes(vo.WithClientActor(ctx, client), vo.ParseScopes(rawScopes)), nil
}
