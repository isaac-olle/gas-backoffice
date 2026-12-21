package domain_services

import (
	"context"
	"strings"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
)

type SessionTokenResolver struct {
	access   auth.AccessTokenVerifier
	refresh  auth.RefreshTokenVerifier
	sessions auth.SessionRepository
}

func NewSessionTokenResolver(access auth.AccessTokenVerifier, refresh auth.RefreshTokenVerifier, sessions auth.SessionRepository) *SessionTokenResolver {
	return &SessionTokenResolver{access: access, refresh: refresh, sessions: sessions}
}

func (s *SessionTokenResolver) ResolveAccessToken(ctx context.Context, accessToken, csrfToken string, requireCSRF bool) (*auth.Session, error) {
	claims, err := s.access.VerifyAccess(ctx, accessToken)
	if err != nil {
		return nil, app_errors.UnauthorizedError("INVALID_SESSION_TOKEN").WithCause(err, false)
	}
	session, err := s.sessions.SearchById(ctx, claims.SessionID)
	if err != nil {
		return nil, err
	}
	if session == nil {
		return nil, app_errors.UnauthorizedError("INVALID_SESSION_TOKEN")
	}
	if err := session.EnsureTokenActive(claims.TokenID, auth.AccessTokenType); err != nil {
		return nil, err
	}
	claims.Scopes = strings.Fields(claims.Scope)
	if err := session.EnsureAccessClaimsMatch(claims); err != nil {
		return nil, err
	}
	if requireCSRF {
		if err := session.VerifyCSRFToken(csrfToken); err != nil {
			return nil, err
		}
	}
	return session, nil
}

func (s *SessionTokenResolver) ResolveRefreshToken(ctx context.Context, refreshToken, csrfToken string, requireCSRF bool) (*auth.Session, error) {
	claims, err := s.refresh.Verify(ctx, refreshToken)
	if err != nil {
		return nil, app_errors.UnauthorizedError(auth.ErrInvalidRefreshToken).WithCause(err, false)
	}
	session, err := s.sessions.SearchById(ctx, claims.SessionID)
	if err != nil {
		return nil, err
	}
	if session == nil {
		return nil, app_errors.UnauthorizedError(auth.ErrInvalidRefreshToken)
	}
	if err := session.EnsureCurrentRefreshToken(claims.TokenID); err != nil {
		return nil, err
	}
	if requireCSRF {
		if err := session.VerifyCSRFToken(csrfToken); err != nil {
			return nil, err
		}
	}
	return session, nil
}
