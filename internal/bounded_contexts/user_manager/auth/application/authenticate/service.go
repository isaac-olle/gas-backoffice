package authenticate

import (
	"context"
	"errors"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth"
	authDomainServices "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/domain_services"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
)

type Service struct {
	resolver             auth.SessionTokenResolver
	userProjectionFinder *authDomainServices.UserProjectionFinder
}

func NewService(resolver auth.SessionTokenResolver, userProjectionFinder *authDomainServices.UserProjectionFinder) *Service {
	return &Service{resolver: resolver, userProjectionFinder: userProjectionFinder}
}

func (s *Service) Authenticate(ctx context.Context, qry *Query) (any, error) {
	session, err := s.resolver.ResolveAccessToken(ctx, qry.token, qry.csrfToken, qry.requireCSRF)
	if err != nil {
		var appErr *app_errors.AppError
		if errors.As(err, &appErr) && appErr.Type == app_errors.ForbiddenErrorType {
			return nil, err
		}
		return nil, app_errors.UnauthorizedError("INVALID_ACCESS_TOKEN").WithCause(err, false)
	}

	projection, err := s.userProjectionFinder.Find(ctx, session)
	if err != nil {
		var appErr *app_errors.AppError
		if errors.As(err, &appErr) && appErr.Type == app_errors.NotFoundErrorType {
			return nil, app_errors.UnauthorizedError("INVALID_AUTHOR")
		}
		return nil, err
	}
	authContext := session.BuildAuthContext(projection)
	return authContext, nil
}
