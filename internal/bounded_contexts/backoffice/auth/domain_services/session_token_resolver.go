package domain_services

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

type SessionTokenResolver struct {
	access  auth.AccessTokenVerifier
	refresh auth.RefreshTokenVerifier
}

func NewSessionTokenResolver(access auth.AccessTokenVerifier, refresh auth.RefreshTokenVerifier) *SessionTokenResolver {
	return &SessionTokenResolver{access: access, refresh: refresh}
}

func (s *SessionTokenResolver) Resolve(ctx context.Context, accessToken, refreshToken string) (ids.SessionId, error) {
	if accessToken != "" {
		rawID, err := s.access.VerifyAccessSession(ctx, accessToken)
		if err == nil {
			if id, err := ids.NewSessionIdFromString(rawID); err == nil {
				return id, nil
			}
		}
	}
	if refreshToken != "" {
		claims, err := s.refresh.Verify(ctx, refreshToken)
		if err == nil {
			return claims.SessionID, nil
		}
	}
	return ids.SessionId{}, app_errors.UnauthorizedError("INVALID_SESSION_TOKEN")
}
