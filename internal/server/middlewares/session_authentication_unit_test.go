package middlewares_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth"
	"github.com/isaac-olle/gas-backoffice/internal/server/middlewares"
	"github.com/isaac-olle/gas-backoffice/internal/server/middlewares/authenticators"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/stretchr/testify/require"
)

type logoutSessionResolver struct {
	session                   *auth.Session
	err                       error
	accessToken, refreshToken string
}

func (r *logoutSessionResolver) ResolveAccessToken(_ context.Context, accessToken, csrfToken string, requireCSRF bool) (*auth.Session, error) {
	r.accessToken = accessToken
	if requireCSRF && r.session != nil {
		if err := r.session.VerifyCSRFToken(csrfToken); err != nil {
			return nil, err
		}
	}
	return r.session, r.err
}

func (r *logoutSessionResolver) ResolveRefreshToken(_ context.Context, refreshToken, csrfToken string, _ bool) (*auth.Session, error) {
	r.refreshToken = refreshToken
	if r.err != nil || r.session == nil {
		return r.session, r.err
	}
	if err := r.session.VerifyCSRFToken(csrfToken); err != nil {
		return nil, err
	}
	return r.session, r.err
}

func TestSessionAuthentication(t *testing.T) {
	t.Parallel()
	userID := ids.NewUserId().String()
	sessionID := ids.NewSessionId()
	expiresAt := time.Now().Add(time.Hour)
	session, err := auth.SessionFromPrimitives(auth.SessionPrimitives{
		SessionId: sessionID.String(), UserId: userID, Role: vo.SubscriptionUserRole.String(),
		CSRFToken: "csrf", ExpiresAt: expiresAt, Version: 1,
		AccessToken:  auth.AccessTokenPrimitives{JTI: ids.NewTokenId().String(), ExpiresAt: expiresAt},
		RefreshToken: auth.RefreshTokenPrimitives{JTI: ids.NewTokenId().String(), ExpiresAt: expiresAt},
	})
	require.NoError(t, err)
	for _, tt := range []struct {
		name             string
		session          *auth.Session
		resolveErr       error
		csrf             string
		wantNext, wantID bool
		wantRefresh      bool
	}{
		{name: "accepts a current session from either cookie", session: session, csrf: "csrf", wantNext: true, wantID: true},
		{name: "continues idempotent logout without a session", wantNext: true},
		{name: "continues idempotent logout for invalid tokens", resolveErr: app_errors.UnauthorizedError("INVALID_SESSION_TOKEN"), wantNext: true, wantRefresh: true},
		{name: "rejects an invalid CSRF token", session: session, csrf: "wrong"},
		{name: "aborts on session store errors", resolveErr: errors.New("Valkey unavailable")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			resolver := &logoutSessionResolver{session: tt.session, err: tt.resolveErr}
			reached := false
			var gotID ids.SessionId
			router := gin.New()
			router.POST("/logout", middlewares.SessionAuthentication(resolver), func(c *gin.Context) {
				reached = true
				gotID, _ = ids.SessionIdFromContext(c.Request.Context())
				c.Status(http.StatusNoContent)
			})
			req := httptest.NewRequest(http.MethodPost, "/logout", nil)
			req.AddCookie(&http.Cookie{Name: authenticators.AccessTokenCookieName, Value: "access"})
			req.AddCookie(&http.Cookie{Name: authenticators.RefreshTokenCookieName, Value: "refresh"})
			req.Header.Set("X-CSRF-Token", tt.csrf)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			require.Equal(t, "access", resolver.accessToken)
			if tt.wantRefresh {
				require.Equal(t, "refresh", resolver.refreshToken)
			} else {
				require.Empty(t, resolver.refreshToken)
			}
			require.Equal(t, tt.wantNext, reached)
			require.Equal(t, tt.wantID, !gotID.IsEmpty())
			if tt.wantID {
				require.Equal(t, sessionID, gotID)
			}
		})
	}
}
