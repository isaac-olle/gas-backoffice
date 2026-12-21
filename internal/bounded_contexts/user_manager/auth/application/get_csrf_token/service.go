package get_csrf_token

import (
	"context"
	"errors"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type Service struct {
	sessions  auth.SessionRepository
	generator auth.CSRFTokenGenerator
	resolver  auth.SessionTokenResolver
}

func NewService(sessions auth.SessionRepository, generator auth.CSRFTokenGenerator, resolver auth.SessionTokenResolver) *Service {
	return &Service{sessions: sessions, generator: generator, resolver: resolver}
}

func (s *Service) Get(ctx context.Context, qry *Query) (any, error) {
	for range 3 {
		session, err := s.resolver.ResolveAccessToken(ctx, qry.accessToken, "", false)
		if err != nil {
			var appErr *app_errors.AppError
			if errors.As(err, &appErr) && appErr.Type == app_errors.UnauthorizedErrorType {
				session, err = s.resolver.ResolveRefreshToken(ctx, qry.refreshToken, "", false)
			}
		}
		if err != nil {
			var appErr *app_errors.AppError
			if errors.As(err, &appErr) && appErr.Type == app_errors.UnauthorizedErrorType {
				return nil, err
			}
			return nil, app_errors.InternalError("CSRF_TOKEN_LOOKUP_FAILED").WithCause(err, false)
		}
		if session == nil {
			return nil, app_errors.UnauthorizedError("SESSION_REVOKED")
		}
		token, changed := session.InitializeCSRFToken(s.generator)
		if token == "" {
			return nil, app_errors.UnauthorizedError("SESSION_REVOKED")
		}
		if !changed {
			return token, nil
		}
		err = s.sessions.Save(ctx, session)
		if errors.Is(err, persistance.ErrConcurrentModification) {
			continue
		}
		if err != nil {
			return nil, app_errors.InternalError("CSRF_TOKEN_LOOKUP_FAILED").WithCause(err, false)
		}
		return token, nil
	}
	return nil, app_errors.ConflictError("CSRF_TOKEN_LOOKUP_FAILED").WithCause(persistance.ErrConcurrentModification, false)
}
