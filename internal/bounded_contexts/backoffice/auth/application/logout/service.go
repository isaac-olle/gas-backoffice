package logout

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
)

type Service struct {
	sessions auth.SessionRepository
	resolver auth.SessionTokenResolver
	csrf     auth.CSRFTokenVerifier
}

func NewService(sessions auth.SessionRepository, resolver auth.SessionTokenResolver, csrf auth.CSRFTokenVerifier) *Service {
	return &Service{sessions: sessions, resolver: resolver, csrf: csrf}
}

func (s *Service) Logout(ctx context.Context, cmd *Command) error {
	sessionID, err := s.resolver.Resolve(ctx, cmd.accessToken, cmd.refreshToken)
	if err != nil {
		return nil
	}
	if err := s.csrf.Verify(ctx, sessionID, cmd.csrfToken); err != nil {
		return err
	}
	if err := s.sessions.Logout(ctx, sessionID); err != nil {
		return app_errors.InternalError(auth.ErrCannotLogoutSession).WithCause(err, false)
	}
	return nil
}
