package logout_test

import (
	"context"
	"errors"
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/application/logout"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/stretchr/testify/require"
)

type logoutSessions struct {
	auth.SessionRepository
	got ids.SessionId
	err error
}

func (s *logoutSessions) HardDelete(_ context.Context, id ids.SessionId) error {
	s.got = id
	return s.err
}

func TestLogout(t *testing.T) {
	t.Parallel()
	sessionID := ids.NewSessionId()
	for _, tt := range []struct {
		name    string
		repoErr error
		wantErr bool
	}{
		{name: "deletes the authenticated session"},
		{name: "wraps repository failures", repoErr: errors.New("delete failed"), wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &logoutSessions{err: tt.repoErr}
			service := logout.NewService(repo)
			err := service.Logout(context.Background(), logout.NewCommand(sessionID))
			require.Equal(t, tt.wantErr, err != nil)
			require.Equal(t, sessionID, repo.got)
		})
	}
}
