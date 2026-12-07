package infrastructure

import (
	"context"
	"fmt"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth"
	verifyJwt "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs/application/verify_jwt"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

type RefreshTokenVerifier struct {
	queryBus query.Bus
	issuer   string
	tokens   auth.RefreshTokenRepository
}

func NewRefreshTokenVerifier(queryBus query.Bus, issuer string, tokens auth.RefreshTokenRepository) *RefreshTokenVerifier {
	return &RefreshTokenVerifier{queryBus: queryBus, issuer: issuer, tokens: tokens}
}

func (v *RefreshTokenVerifier) Verify(ctx context.Context, token string) (*auth.RefreshTokenClaims, error) {
	claims, err := query.DispatchTyped[map[string]any](ctx, v.queryBus,
		verifyJwt.NewQuery(token).
			WithExpectedClaim("iss", v.issuer).
			WithExpectedClaim("aud", v.issuer).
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

	userID, ok := claims["sub"].(string)
	if !ok || userID == "" {
		return nil, fmt.Errorf("refresh token has an invalid sub claim")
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
	tokenID, err := ids.NewRefreshTokenIdFromString(rawTokenID)
	if err != nil {
		return nil, fmt.Errorf("refresh token has an invalid jti claim: %w", err)
	}
	expiresAt, err := v.tokens.FindCurrentRefreshTokenExpiry(ctx, sessionID, tokenID)
	if err != nil {
		return nil, err
	}
	if expiresAt.IsZero() {
		return nil, fmt.Errorf("refresh token is no longer current")
	}

	picture, _ := claims["picture"].(string)
	return &auth.RefreshTokenClaims{
		SessionID: sessionID, TokenID: tokenID, UserID: userID, Picture: picture, SessionExpiresAt: expiresAt,
	}, nil
}

var _ auth.RefreshTokenVerifier = (*RefreshTokenVerifier)(nil)
