package auth_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/application/logout"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/handlerstest"
	"github.com/isaac-olle/gas-backoffice/internal/server/user_manager/handlers/auth"
	authentication "github.com/isaac-olle/gas-backoffice/internal/server/user_manager/middleware"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestLogoutHandlerDeletesAuthenticatedSession(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name       string
		serviceErr error
	}{
		{name: "clears cookies on success"},
		{name: "propagates the error from the service", serviceErr: errors.New("invalid CSRF token")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			commands := handlerstest.NewCommandExecutor(tt.serviceErr)
			handler := auth.NewLogoutHandler(commands)
			w, c := handlerstest.NewCtx(http.MethodPost, nil)
			sessionID := ids.NewSessionId()
			c.Request = c.Request.WithContext(ids.WithSessionId(c.Request.Context(), sessionID))

			_, err := handler.Execute(c)
			commands.AssertCalled(t, "SingleExecution", mock.Anything, logout.NewCommand(sessionID))
			if tt.serviceErr != nil {
				require.ErrorIs(t, err, tt.serviceErr)
				require.Empty(t, c.Writer.Header().Values("Set-Cookie"))
				return
			}
			require.NoError(t, err)
			require.NoError(t, handler.Success(c, nil))
			require.Equal(t, http.StatusNoContent, c.Writer.Status())
			require.Contains(t, w.Header().Get("Set-Cookie"), authentication.AccessTokenCookieName+"=")
		})
	}
}

func TestLogoutHandlerSkipsDeleteWithoutAuthenticatedSession(t *testing.T) {
	t.Parallel()
	commands := handlerstest.NewCommandExecutor(nil)
	handler := auth.NewLogoutHandler(commands)
	_, c := handlerstest.NewCtx(http.MethodPost, nil)

	_, err := handler.Execute(c)
	require.NoError(t, err)
	commands.AssertNotCalled(t, "SingleExecution", mock.Anything, mock.Anything)
	require.NoError(t, handler.Success(c, nil))
	require.Equal(t, http.StatusNoContent, c.Writer.Status())
}
