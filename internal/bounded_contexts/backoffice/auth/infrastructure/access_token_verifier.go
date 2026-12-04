package infrastructure

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth"
	verifyJWT "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs/application/verify_jwt"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
)

type AccessTokenVerifier struct {
	bus    query.Bus
	issuer string
}

func NewAccessTokenVerifier(bus query.Bus, issuer string) *AccessTokenVerifier {
	return &AccessTokenVerifier{bus: bus, issuer: issuer}
}

func (v *AccessTokenVerifier) VerifyAccess(ctx context.Context, token string) (auth.AccessTokenClaims, error) {
	claims, err := v.verify(ctx, token, "sub", "sid", "system_role", "memberships", "picture")
	if err != nil {
		return auth.AccessTokenClaims{}, err
	}
	var result auth.AccessTokenClaims
	result.SessionID, _ = claims["sid"].(string)
	result.Subject, _ = claims["sub"].(string)
	result.Role, _ = claims["system_role"].(string)
	result.Picture, _ = claims["picture"].(string)
	result.Scope, _ = claims["scope"].(string)
	rawMemberships, _ := claims["memberships"].([]any)
	for _, raw := range rawMemberships {
		fields, _ := raw.(map[string]any)
		id, _ := fields["subscription_id"].(string)
		role, _ := fields["subscription_role"].(string)
		result.Memberships = append(result.Memberships, auth.AccessTokenMembership{SubscriptionID: id, Role: role})
	}
	return result, nil
}

func (v *AccessTokenVerifier) VerifyAccessSession(ctx context.Context, token string) (string, error) {
	claims, err := v.verify(ctx, token, "sid")
	id, _ := claims["sid"].(string)
	return id, err
}

func (v *AccessTokenVerifier) verify(ctx context.Context, token string, names ...string) (map[string]any, error) {
	claims := make(map[string]any, len(names))
	for _, name := range names {
		claims[name] = nil
	}
	return query.DispatchTyped[map[string]any](ctx, v.bus, verifyJWT.NewQuery(token).
		WithExpectedClaim("iss", v.issuer).
		WithExpectedClaim("aud", v.issuer).
		WithExpectedClaim(auth.TokenTypeClaim, auth.AccessTokenType).
		WithVerifyExpiration().
		WithClaimsToReturn(claims))
}
