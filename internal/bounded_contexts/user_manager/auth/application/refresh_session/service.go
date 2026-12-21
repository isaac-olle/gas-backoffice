package refresh_session

import (
	"context"
	"errors"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth"
	authDomainServices "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/domain_services"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type Result struct {
	AccessToken      string
	RefreshToken     string
	AccessExpiresAt  time.Time
	SessionExpiresAt time.Time
}

type Service struct {
	resolver              auth.SessionTokenResolver
	accessTokenGenerator  auth.TokenGenerator
	refreshTokenGenerator auth.RefreshTokenGenerator
	sessions              auth.SessionRepository
	userProjectionFinder  *authDomainServices.UserProjectionFinder
	eventBus              event.Bus
}

func NewService(resolver auth.SessionTokenResolver,
	accessTokenGenerator auth.TokenGenerator,
	refreshTokenGenerator auth.RefreshTokenGenerator,
	sessions auth.SessionRepository,
	userProjectionFinder *authDomainServices.UserProjectionFinder,
	eventBus event.Bus) *Service {
	return &Service{resolver: resolver,
		accessTokenGenerator:  accessTokenGenerator,
		refreshTokenGenerator: refreshTokenGenerator,
		sessions:              sessions,
		userProjectionFinder:  userProjectionFinder,
		eventBus:              eventBus}
}

func (s *Service) Refresh(ctx context.Context, qry *Query) (any, error) {
	session, err := s.resolver.ResolveRefreshToken(ctx, qry.refreshToken, qry.csrfToken, true)
	if err != nil {
		return nil, err
	}
	if session == nil {
		return nil, app_errors.UnauthorizedError(auth.ErrInvalidRefreshToken)
	}

	authorization, err := s.userProjectionFinder.Find(ctx, session)
	if err != nil {
		var appErr *app_errors.AppError
		if errors.As(err, &appErr) && appErr.Type == app_errors.NotFoundErrorType {
			return nil, app_errors.UnauthorizedError(auth.ErrInvalidRefreshToken)
		}
		return nil, err
	}

	if err := session.RotateRefreshToken(authorization.Role, authorization.Memberships); err != nil {
		return nil, err
	}

	accessToken, err := s.accessTokenGenerator.Generate(ctx, session)
	if err != nil {
		return nil, app_errors.InternalError(auth.ErrCannotCreateLoginSession).WithCause(err, false)
	}
	refreshToken, err := s.refreshTokenGenerator.GenerateRefreshToken(ctx, session)
	if err != nil {
		return nil, app_errors.InternalError(auth.ErrCannotCreateLoginSession).WithCause(err, false)
	}

	if err := s.sessions.Save(ctx, session); err != nil {
		if errors.Is(err, persistance.ErrConcurrentModification) {
			return nil, app_errors.UnauthorizedError(auth.ErrInvalidRefreshToken)
		}
		return nil, app_errors.InternalError(auth.ErrCannotCreateLoginSession).WithCause(err, false)
	}

	if err := s.eventBus.Publish(ctx, session.PullDomainEvents()); err != nil {
		return nil, app_errors.AddTrace(err)
	}

	deadlines := session.Deadlines()
	return Result{
		AccessToken: accessToken, RefreshToken: refreshToken,
		AccessExpiresAt: deadlines.AccessToken, SessionExpiresAt: deadlines.Session,
	}, nil
}
