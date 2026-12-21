package auth_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/application/create_session"
	authHandlers "github.com/isaac-olle/gas-backoffice/internal/server/handlers/auth"
	"github.com/isaac-olle/gas-backoffice/internal/server/middlewares/authenticators"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/logger"
)

type stubQueryBus struct {
	result     any
	err        error
	dispatched bool
	lastQuery  query.Query
}

func (s *stubQueryBus) Dispatch(_ context.Context, qry query.Query) (any, error) {
	s.dispatched = true
	s.lastQuery = qry
	return s.result, s.err
}

func (s *stubQueryBus) Register(query.Type, query.Handler) {}

func TestCallbackHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		body         string
		dispatchErr  error
		wantErr      bool
		wantDispatch bool
	}{
		{
			name:    "invalid_json",
			body:    `{`,
			wantErr: true,
		},
		{
			name:    "missing_code",
			body:    `{"state":"xyz"}`,
			wantErr: true,
		},
		{
			name:    "missing_state",
			body:    `{"code":"google-code"}`,
			wantErr: true,
		},
		{
			name:         "dispatch_error",
			body:         `{"code":"google-code","state":"xyz"}`,
			dispatchErr:  errors.New("create session failed"),
			wantErr:      true,
			wantDispatch: true,
		},
		{
			name:         "success",
			body:         `{"idp_reference_name":"google","code":"google-code","state":"xyz"}`,
			wantDispatch: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			now := time.Now()
			bus := &stubQueryBus{result: create_session.Result{
				AccessToken: "the-token", RefreshToken: "refresh-token", CSRFToken: "csrf-token",
				AccessExpiresAt: now.Add(time.Hour), SessionExpiresAt: now.Add(8 * time.Hour),
			}, err: tt.dispatchErr}
			h := authHandlers.NewCallbackHandler(bus, logger.DummyLogger{})

			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request, _ = http.NewRequest(http.MethodPost, "/v1/backoffice/auth/callback", strings.NewReader(tt.body))
			c.Request.Header.Set("Content-Type", "application/json")
			c.Request.AddCookie(&http.Cookie{Name: "__Host-backoffice_login", Value: "login-binding"})

			result, err := h.Execute(c)
			assert.Equal(t, tt.wantDispatch, bus.dispatched)
			if tt.wantDispatch {
				assert.Equal(t, create_session.NewQuery("google-code", "xyz", "login-binding"), bus.lastQuery)
			}
			if tt.wantErr {
				assert.Error(t, err)
				assert.Empty(t, c.Writer.Header().Values("Set-Cookie"))
				return
			}
			require.NoError(t, err)
			require.NoError(t, h.Success(c, result))
			assert.Equal(t, http.StatusOK, w.Code)
			assert.Equal(t, "no-store", w.Header().Get("Cache-Control"))
			assert.JSONEq(t, `{"csrf_token":"csrf-token"}`, w.Body.String())
			assert.Contains(t, w.Header().Get("Set-Cookie"), authenticators.AccessTokenCookieName+"=the-token")
			require.Len(t, w.Result().Cookies(), 4)
			assert.InDelta(t, 3600, w.Result().Cookies()[0].MaxAge, 5)
			assert.InDelta(t, 28800, w.Result().Cookies()[1].MaxAge, 5)
			bindingCleared := false
			for _, cookie := range w.Result().Cookies() {
				assert.Equal(t, http.SameSiteNoneMode, cookie.SameSite)
				assert.True(t, cookie.Secure)
				assert.True(t, cookie.HttpOnly)
				if cookie.Name == "__Host-backoffice_login" {
					bindingCleared = true
					assert.Empty(t, cookie.Value)
					assert.Equal(t, -1, cookie.MaxAge)
					assert.Equal(t, "/", cookie.Path)
					assert.Empty(t, cookie.Domain)
				}
			}
			assert.True(t, bindingCleared)
		})
	}
}

func TestCallbackHandler_Default(t *testing.T) {
	t.Parallel()

	h := authHandlers.NewCallbackHandler(&stubQueryBus{}, logger.DummyLogger{})
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodPost, "/v1/backoffice/auth/callback", nil)

	h.Default(c)

	assert.Equal(t, http.StatusInternalServerError, c.Writer.Status())
}
