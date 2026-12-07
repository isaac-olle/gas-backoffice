package refresh_session

import (
	"context"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

type Result struct {
	AccessToken      string
	RefreshToken     string
	AccessExpiresAt  time.Time
	SessionExpiresAt time.Time
}

type Service struct {
	refreshTokenVerifier  auth.RefreshTokenVerifier
	accessTokenGenerator  auth.TokenGenerator
	refreshTokenGenerator auth.RefreshTokenGenerator
	csrfVerifier          auth.CSRFTokenVerifier
	refreshTokens         auth.RefreshTokenRepository
	authorization         auth.RefreshAuthorizationRepository
	eventBus              event.Bus
}

func NewService(refreshTokenVerifier auth.RefreshTokenVerifier,
	accessTokenGenerator auth.TokenGenerator,
	refreshTokenGenerator auth.RefreshTokenGenerator,
	csrfVerifier auth.CSRFTokenVerifier,
	refreshTokens auth.RefreshTokenRepository,
	authorization auth.RefreshAuthorizationRepository,
	eventBus event.Bus) *Service {
	return &Service{refreshTokenVerifier: refreshTokenVerifier,
		accessTokenGenerator:  accessTokenGenerator,
		refreshTokenGenerator: refreshTokenGenerator,
		csrfVerifier:          csrfVerifier,
		refreshTokens:         refreshTokens,
		authorization:         authorization,
		eventBus:              eventBus}
}

func (s *Service) Refresh(ctx context.Context, qry *Query) (any, error) {
	claims, err := s.refreshTokenVerifier.Verify(ctx, qry.refreshToken)
	if err != nil {
		return nil, app_errors.UnauthorizedError(auth.ErrInvalidRefreshToken).WithCause(err, false)
	}

	userID, err := ids.NewUserIdFromString(claims.UserID)
	if err != nil {
		return nil, app_errors.UnauthorizedError(auth.ErrInvalidRefreshToken).WithCause(err, false)
	}
	if s.csrfVerifier != nil {
		if err := s.csrfVerifier.Verify(ctx, claims.SessionID, qry.csrfToken); err != nil {
			return nil, err
		}
	}

	role, memberships, err := s.authorization.FindCurrentAuthorization(ctx, userID)
	if err != nil {
		return nil, app_errors.InternalError(auth.ErrCannotCreateLoginSession).WithCause(err, false)
	}
	if role == "" {
		return nil, app_errors.UnauthorizedError(auth.ErrInvalidRefreshToken)
	}

	session, err := auth.RefreshSession(claims.SessionID, claims.UserID, role.String(), claims.UserID, claims.Picture, memberships, claims.SessionExpiresAt)
	if err != nil {
		return nil, app_errors.UnauthorizedError(auth.ErrInvalidRefreshToken).WithCause(err, false)
	}
	accessToken, err := s.accessTokenGenerator.Generate(ctx, session)
	if err != nil {
		return nil, app_errors.InternalError(auth.ErrCannotCreateLoginSession).WithCause(err, false)
	}
	refreshToken, err := s.refreshTokenGenerator.GenerateRefreshToken(ctx, session)
	if err != nil {
		return nil, app_errors.InternalError(auth.ErrCannotCreateLoginSession).WithCause(err, false)
	}
	rotated, err := s.refreshTokens.RotateRefreshToken(ctx, claims.SessionID, claims.TokenID, session.RefreshTokenId())
	if err != nil {
		return nil, app_errors.InternalError(auth.ErrCannotCreateLoginSession).WithCause(err, false)
	}
	if !rotated {
		return nil, app_errors.UnauthorizedError(auth.ErrInvalidRefreshToken)
	}
	s.eventBus.Publish(ctx, session.PullDomainEvents())
	return Result{
		AccessToken: accessToken, RefreshToken: refreshToken,
		AccessExpiresAt: session.AccessExpiresAt(), SessionExpiresAt: session.ExpiresAt(),
	}, nil
}
