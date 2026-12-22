package auth_test

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/application/refresh_session"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/handlerstest"
	"github.com/isaac-olle/gas-backoffice/internal/server/user_manager/handlers/auth"
	authentication "github.com/isaac-olle/gas-backoffice/internal/server/user_manager/middleware"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
)

func TestRefreshHandler_Execute(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		token   string
		busErr  error
		wantErr bool
	}{
		{name: "missing refresh token", wantErr: true},
		{name: "query error", token: "refresh-token", busErr: errors.New("query failed"), wantErr: true},
		{name: "success", token: "refresh-token"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			expiresAt := time.Now().Add(20 * time.Minute)
			queries := handlerstest.NewQueryBus(refresh_session.Result{
				AccessToken: "access-token", RefreshToken: "new-refresh-token", AccessExpiresAt: expiresAt, SessionExpiresAt: expiresAt,
			}, tt.busErr)
			h := auth.NewRefreshHandler(queries)
			_, c := handlerstest.NewCtx(http.MethodPost, nil)
			if tt.token != "" {
				c.Request.AddCookie(&http.Cookie{Name: authentication.RefreshTokenCookieName, Value: tt.token})
			}
			result, err := h.Execute(c)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Empty(t, c.Writer.Header().Values("Set-Cookie"))
				return
			}
			require.NoError(t, err)
			require.NoError(t, h.Success(c, result))
			assert.Equal(t, http.StatusNoContent, c.Writer.Status())
			cookies := (&http.Response{Header: c.Writer.Header()}).Cookies()
			require.Len(t, cookies, 3)
			assert.Equal(t, authentication.AccessTokenCookieName, cookies[0].Name)
			assert.Equal(t, "access-token", cookies[0].Value)
			assert.Equal(t, "/", cookies[0].Path)
			assert.Equal(t, authentication.RefreshTokenCookieName, cookies[1].Name)
			assert.Equal(t, "new-refresh-token", cookies[1].Value)
			assert.Equal(t, "/v1/user_manager/auth", cookies[1].Path)
			assert.InDelta(t, 1200, cookies[0].MaxAge, 5)
			assert.Equal(t, cookies[0].MaxAge, cookies[1].MaxAge)
			assert.Equal(t, authentication.RefreshTokenCookieName, cookies[2].Name)
			assert.Equal(t, "/", cookies[2].Path)
			assert.Equal(t, -1, cookies[2].MaxAge)
			for _, cookie := range cookies {
				assert.True(t, cookie.HttpOnly)
				assert.True(t, cookie.Secure)
				assert.Equal(t, http.SameSiteNoneMode, cookie.SameSite)
			}
		})
	}
}

func TestRefreshHandlerMissingTokenCause(t *testing.T) {
	for _, emptyCookie := range []bool{false, true} {
		name, reason := "missing cookie", "missing"
		if emptyCookie {
			name, reason = "empty cookie", "empty"
		}
		t.Run(name, func(t *testing.T) {
			_, ctx := handlerstest.NewCtx(http.MethodPost, nil)
			if emptyCookie {
				ctx.Request.AddCookie(&http.Cookie{Name: authentication.RefreshTokenCookieName, Value: ""})
			}
			_, err := auth.NewRefreshHandler(nil).Execute(ctx)
			var appError *app_errors.AppError
			require.ErrorAs(t, err, &appError)
			require.Equal(t, app_errors.ErrorCode("MISSING_REFRESH_TOKEN"), appError.Code)
			require.Equal(t, reason, appError.Details["reason"])
			require.Len(t, appError.PublicCauses(), 1)
			require.Contains(t, appError.PublicCauses()[0], "refresh_token")
		})
	}
}
