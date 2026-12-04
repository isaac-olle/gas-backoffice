package get_csrf_token_test

import (
	"context"
	"errors"
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/application/get_csrf_token"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/domain_services"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/stretchr/testify/require"
)

type accessCookieVerifier struct {
	auth.AccessTokenVerifier
	id ids.SessionId
}

func (v accessCookieVerifier) VerifyAccessSession(_ context.Context, token string) (string, error) {
	if token != "access" {
		return "", errors.New("expired access token")
	}
	return v.id.String(), nil
}

type refreshCookieVerifier struct {
	id ids.SessionId
}

func (v refreshCookieVerifier) Verify(_ context.Context, token string) (*auth.RefreshTokenClaims, error) {
	if token != "current" {
		return nil, errors.New("stale refresh token")
	}
	return &auth.RefreshTokenClaims{SessionID: v.id}, nil
}

type csrfSessions struct {
	get_csrf_token.SessionTokens
	lookedUp ids.SessionId
}

func (r *csrfSessions) FindActiveCSRFToken(_ context.Context, id ids.SessionId) (string, error) {
	r.lookedUp = id
	return "csrf-token", nil
}

func TestGetCSRFTokenResolvesSession(t *testing.T) {
	t.Parallel()
	accessID, refreshID := ids.NewSessionId(), ids.NewSessionId()
	resolver := domain_services.NewSessionTokenResolver(accessCookieVerifier{id: accessID}, refreshCookieVerifier{id: refreshID})
	for _, tt := range []struct {
		name, access, refresh string
		sessionID             ids.SessionId
	}{
		{name: "prefers the access token", access: "access", refresh: "current", sessionID: accessID},
		{name: "falls back to the current refresh token", access: "expired", refresh: "current", sessionID: refreshID},
		{name: "rejects a stale refresh token", access: "expired", refresh: "stale"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			sessions := &csrfSessions{}
			service := get_csrf_token.NewService(sessions, nil, resolver)
			result, err := service.Get(context.Background(), get_csrf_token.NewQuery(tt.access, tt.refresh))
			require.Equal(t, tt.sessionID, sessions.lookedUp)
			if tt.sessionID.IsEmpty() {
				require.Error(t, err)
				require.Nil(t, result)
				return
			}
			require.NoError(t, err)
			require.Equal(t, "csrf-token", result)
		})
	}
}
