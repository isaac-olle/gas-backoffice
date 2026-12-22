package infrastructure

import (
	"context"
	"fmt"

	verifyJwt "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs/application/verify_jwt"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

type RefreshTokenVerifier struct {
	queryBus query.Bus
	issuer   string
	audience string
}

func NewRefreshTokenVerifier(queryBus query.Bus, issuer, audience string) *RefreshTokenVerifier {
	return &RefreshTokenVerifier{queryBus: queryBus, issuer: issuer, audience: audience}
}

func (v *RefreshTokenVerifier) Verify(ctx context.Context, token string) (*auth.RefreshTokenClaims, error) {
	claims, err := query.DispatchTyped[map[string]any](ctx, v.queryBus,
		verifyJwt.NewQuery(token).
			WithExpectedClaim("iss", v.issuer).
			WithExpectedClaim("aud", v.audience).
			WithExpectedClaim(auth.TokenTypeClaim, auth.RefreshTokenType).
			WithVerifyExpiration().
			WithClaimsToReturn(map[string]any{
				"sub":     nil,
				"sid":     nil,
				"jti":     nil,
				"picture": nil,
			}),
	)
	if err != nil {
		return nil, err
	}

	rawUserID, ok := claims["sub"].(string)
	if !ok || rawUserID == "" {
		return nil, fmt.Errorf("refresh token has an invalid sub claim")
	}
	userID, err := ids.NewUserIdFromString(rawUserID)
	if err != nil {
		return nil, fmt.Errorf("refresh token has an invalid sub claim: %w", err)
	}
	sessionIDRaw, ok := claims["sid"].(string)
	if !ok || sessionIDRaw == "" {
		return nil, fmt.Errorf("refresh token has an invalid sid claim")
	}
	sessionID, err := ids.NewSessionIdFromString(sessionIDRaw)
	if err != nil {
		return nil, fmt.Errorf("refresh token has an invalid sid claim: %w", err)
	}
	rawTokenID, _ := claims["jti"].(string)
	tokenID, err := ids.NewTokenIdFromString(rawTokenID)
	if err != nil {
		return nil, fmt.Errorf("refresh token has an invalid jti claim: %w", err)
	}
	picture, _ := claims["picture"].(string)
	return &auth.RefreshTokenClaims{SessionID: sessionID, TokenID: tokenID, UserID: userID, Picture: picture}, nil
}

var _ auth.RefreshTokenVerifier = (*RefreshTokenVerifier)(nil)
