package auth_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/application/logout"
	"github.com/isaac-olle/gas-backoffice/internal/server/handlers/auth"
	"github.com/isaac-olle/gas-backoffice/internal/server/handlers/handlerstest"
	"github.com/isaac-olle/gas-backoffice/internal/server/middlewares/authenticators"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestLogoutHandlerDispatchesSessionCookiesAndCSRF(t *testing.T) {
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
			c.Request.Header.Set("X-CSRF-Token", "csrf-token")
			c.Request.AddCookie(&http.Cookie{Name: authenticators.AccessTokenCookieName, Value: "access"})
			c.Request.AddCookie(&http.Cookie{Name: authenticators.RefreshTokenCookieName, Value: "refresh"})

			_, err := handler.Execute(c)
			commands.AssertCalled(t, "SingleExecution", mock.Anything, logout.NewCommand("access", "refresh", "csrf-token"))
			if tt.serviceErr != nil {
				require.ErrorIs(t, err, tt.serviceErr)
				require.Empty(t, c.Writer.Header().Values("Set-Cookie"))
				return
			}
			require.NoError(t, err)
			require.NoError(t, handler.Success(c, nil))
			require.Equal(t, http.StatusNoContent, c.Writer.Status())
			require.Contains(t, w.Header().Get("Set-Cookie"), authenticators.AccessTokenCookieName+"=")
		})
	}
}
