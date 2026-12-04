package logout_test

import (
	"context"
	"errors"
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/application/logout"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/stretchr/testify/require"
)

type logoutSessions struct {
	auth.SessionRepository
	got ids.SessionId
	err error
}

func (s *logoutSessions) Logout(_ context.Context, id ids.SessionId) error {
	s.got = id
	return s.err
}

type sessionResolver struct {
	id  ids.SessionId
	err error
}

func (s sessionResolver) Resolve(context.Context, string, string) (ids.SessionId, error) {
	return s.id, s.err
}

type logoutCSRF struct {
	gotID    ids.SessionId
	gotToken string
	err      error
}

func (c *logoutCSRF) Verify(_ context.Context, id ids.SessionId, token string) error {
	c.gotID, c.gotToken = id, token
	return c.err
}

func TestLogout(t *testing.T) {
	t.Parallel()
	sessionID := ids.NewSessionId()
	for _, tt := range []struct {
		name                         string
		resolveErr, csrfErr, repoErr error
	}{
		{name: "revokes the resolved session"},
		{name: "wraps repository failures", repoErr: errors.New("write failed")},
		{name: "leaves the session active when CSRF fails", csrfErr: errors.New("invalid CSRF token")},
		{name: "ignores expired or stale session tokens", resolveErr: errors.New("invalid session token")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &logoutSessions{err: tt.repoErr}
			csrf := &logoutCSRF{err: tt.csrfErr}
			service := logout.NewService(repo, sessionResolver{id: sessionID, err: tt.resolveErr}, csrf)
			err := service.Logout(context.Background(), logout.NewCommand("access", "refresh", "csrf"))

			if tt.resolveErr != nil {
				require.NoError(t, err)
				require.True(t, csrf.gotID.IsEmpty())
				require.True(t, repo.got.IsEmpty())
				return
			}
			require.Equal(t, sessionID, csrf.gotID)
			require.Equal(t, "csrf", csrf.gotToken)
			if tt.csrfErr != nil {
				require.ErrorIs(t, err, tt.csrfErr)
				require.True(t, repo.got.IsEmpty())
				return
			}
			require.Equal(t, tt.repoErr != nil, err != nil)
			require.Equal(t, sessionID, repo.got)
		})
	}
}
