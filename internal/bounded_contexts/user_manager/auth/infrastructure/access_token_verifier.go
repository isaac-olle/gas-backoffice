package infrastructure

import (
	"context"
	"fmt"
	"strings"

	verifyJWT "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs/application/verify_jwt"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

type AccessTokenVerifier struct {
	bus      query.Bus
	issuer   string
	audience string
}

func NewAccessTokenVerifier(bus query.Bus, issuer, audience string) *AccessTokenVerifier {
	return &AccessTokenVerifier{bus: bus, issuer: issuer, audience: audience}
}

func (v *AccessTokenVerifier) VerifyAccess(ctx context.Context, token string) (auth.AccessTokenClaims, error) {
	claims, err := v.verify(ctx, token, "sub", "sid", "jti", "system_role", "memberships", "picture", "scope")
	if err != nil {
		return auth.AccessTokenClaims{}, err
	}
	var result auth.AccessTokenClaims
	rawSessionID, _ := claims["sid"].(string)
	result.SessionID, err = ids.NewSessionIdFromString(rawSessionID)
	if err != nil {
		return auth.AccessTokenClaims{}, fmt.Errorf("access token has invalid sid claim: %w", err)
	}
	rawTokenID, _ := claims["jti"].(string)
	result.TokenID, err = ids.NewTokenIdFromString(rawTokenID)
	if err != nil {
		return auth.AccessTokenClaims{}, fmt.Errorf("access token has invalid jti claim: %w", err)
	}
	rawSubject, _ := claims["sub"].(string)
	result.Subject, err = ids.NewUserIdFromString(rawSubject)
	if err != nil {
		return auth.AccessTokenClaims{}, fmt.Errorf("access token has invalid sub claim: %w", err)
	}
	rawRole, _ := claims["system_role"].(string)
	result.Role, err = vo.RoleFromSystemRoleClaim(rawRole)
	if err != nil {
		return auth.AccessTokenClaims{}, fmt.Errorf("access token has invalid system_role claim: %w", err)
	}
	result.Picture, _ = claims["picture"].(string)
	result.Scope, _ = claims["scope"].(string)
	if result.Scope != "" {
		result.Scopes = strings.Fields(result.Scope)
	}
	rawMemberships, ok := claims["memberships"].([]any)
	if !ok {
		return auth.AccessTokenClaims{}, fmt.Errorf("access token has invalid memberships claim")
	}
	for _, raw := range rawMemberships {
		fields, ok := raw.(map[string]any)
		if !ok {
			return auth.AccessTokenClaims{}, fmt.Errorf("access token has invalid membership entry")
		}
		rawID, _ := fields["subscription_id"].(string)
		subscriptionID, err := ids.NewSubscriptionIdFromString(rawID)
		if err != nil {
			return auth.AccessTokenClaims{}, fmt.Errorf("access token has invalid membership subscription_id: %w", err)
		}
		rawSubscriptionRole, _ := fields["subscription_role"].(string)
		subscriptionRole, err := vo.NewSubscriptionRole(rawSubscriptionRole)
		if err != nil {
			return auth.AccessTokenClaims{}, fmt.Errorf("access token has invalid membership subscription_role: %w", err)
		}
		result.Memberships = append(result.Memberships, vo.NewSubscriptionMembership(subscriptionID, subscriptionRole))
	}
	return result, nil
}

func (v *AccessTokenVerifier) verify(ctx context.Context, token string, names ...string) (map[string]any, error) {
	claims := make(map[string]any, len(names))
	for _, name := range names {
		claims[name] = nil
	}
	return query.DispatchTyped[map[string]any](ctx, v.bus, verifyJWT.NewQuery(token).
		WithExpectedClaim("iss", v.issuer).
		WithExpectedClaim("aud", v.audience).
		WithExpectedClaim(auth.TokenTypeClaim, auth.AccessTokenType).
		WithVerifyExpiration().
		WithClaimsToReturn(claims))
}
