package get_csrf_token_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/application/get_csrf_token"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/domain_services"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
	"github.com/stretchr/testify/require"
)

type accessCookieVerifier struct {
	auth.AccessTokenVerifier
	id ids.SessionId
	p  auth.SessionPrimitives
}

func (v accessCookieVerifier) VerifyAccess(_ context.Context, token string) (auth.AccessTokenClaims, error) {
	if token != "access" {
		return auth.AccessTokenClaims{}, errors.New("expired access token")
	}
	subject, _ := ids.NewUserIdFromString(v.p.UserId)
	role, _ := vo.NewRole(v.p.Role)
	return auth.AccessTokenClaims{
		SessionID: v.id, TokenID: ids.TokenId{Uuid: v.id.Uuid}, Subject: subject,
		Role: role, Picture: v.p.Picture, Scopes: v.p.Scopes,
	}, nil
}

type refreshCookieVerifier struct {
	id      ids.SessionId
	current ids.TokenId
}

func (v refreshCookieVerifier) Verify(_ context.Context, token string) (*auth.RefreshTokenClaims, error) {
	tokenID := v.current
	if token == "stale" {
		tokenID = ids.NewTokenId()
	}
	return &auth.RefreshTokenClaims{SessionID: v.id, TokenID: tokenID}, nil
}

type csrfSessions struct {
	auth.SessionRepository
	lookedUp ids.SessionId
	reads    int
	saves    int
	p        auth.SessionPrimitives
	saveErr  error
}

func (r *csrfSessions) SearchById(_ context.Context, id ids.SessionId) (*auth.Session, error) {
	r.lookedUp = id
	r.reads++
	p := r.p
	p.SessionId = id.String()
	p.AccessToken = auth.AccessTokenPrimitives{JTI: id.String(), ExpiresAt: p.ExpiresAt}
	p.RefreshToken.ExpiresAt = p.ExpiresAt
	return auth.SessionFromPrimitives(p)
}

func (r *csrfSessions) Save(_ context.Context, session *auth.Session) error {
	r.saves++
	if errors.Is(r.saveErr, persistance.ErrConcurrentModification) {
		r.p.CSRFToken = "other-request"
		return r.saveErr
	}
	r.p = *session.ToPrimitives()
	return r.saveErr
}

type csrfGenerator struct{}

func (csrfGenerator) GenerateCSRFToken() string { return "new-token" }

func TestGetCSRFTokenResolvesSession(t *testing.T) {
	t.Parallel()
	accessID, refreshID, current := ids.NewSessionId(), ids.NewSessionId(), ids.NewTokenId()
	for _, tt := range []struct {
		name, access, refresh string
		sessionID             ids.SessionId
		wantErr               bool
	}{
		{name: "prefers the access token", access: "access", refresh: "current", sessionID: accessID},
		{name: "falls back to the current refresh token", access: "expired", refresh: "current", sessionID: refreshID},
		{name: "rejects a stale signed refresh token", access: "expired", refresh: "stale", sessionID: refreshID, wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			sessions := &csrfSessions{p: csrfSessionState(current, "csrf-token")}
			resolver := domain_services.NewSessionTokenResolver(accessCookieVerifier{id: accessID, p: sessions.p}, refreshCookieVerifier{id: refreshID, current: current}, sessions)
			service := get_csrf_token.NewService(sessions, csrfGenerator{}, resolver)
			result, err := service.Get(context.Background(), get_csrf_token.NewQuery(tt.access, tt.refresh))
			require.Equal(t, tt.sessionID, sessions.lookedUp)
			require.Zero(t, sessions.saves)
			if tt.wantErr {
				require.Error(t, err)
				require.Nil(t, result)
				return
			}
			require.NoError(t, err)
			require.Equal(t, "csrf-token", result)
		})
	}
}

func TestGetCSRFTokenInitializesSession(t *testing.T) {
	t.Parallel()
	id := ids.NewSessionId()
	for _, tt := range []struct {
		name    string
		saveErr error
		token   string
		reads   int
	}{
		{name: "persists the initialized aggregate", token: "new-token", reads: 1},
		{name: "reloads after a concurrent initialization", saveErr: persistance.ErrConcurrentModification, token: "other-request", reads: 2},
		{name: "propagates persistence errors", saveErr: errors.New("database unavailable"), reads: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			sessions := &csrfSessions{p: csrfSessionState(ids.NewTokenId(), ""), saveErr: tt.saveErr}
			resolver := domain_services.NewSessionTokenResolver(accessCookieVerifier{id: id, p: sessions.p}, nil, sessions)
			service := get_csrf_token.NewService(sessions, csrfGenerator{}, resolver)
			result, err := service.Get(context.Background(), get_csrf_token.NewQuery("access", ""))
			require.Equal(t, tt.reads, sessions.reads)
			require.Equal(t, 1, sessions.saves)
			if tt.token == "" {
				var appErr *app_errors.AppError
				require.ErrorAs(t, err, &appErr)
				require.Equal(t, app_errors.InternalErrorType, appErr.Type)
				require.Len(t, appErr.Cause, 1)
				require.ErrorIs(t, appErr.Cause[0], tt.saveErr)
				require.Nil(t, result)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.token, result)
			require.Equal(t, tt.token, sessions.p.CSRFToken)
		})
	}
}

func csrfSessionState(refreshTokenID ids.TokenId, csrfToken string) auth.SessionPrimitives {
	userID := ids.NewUserId().String()
	expiresAt := time.Now().Add(time.Hour)
	return auth.SessionPrimitives{
		UserId: userID, Role: vo.SubscriptionUserRole.String(), CSRFToken: csrfToken,
		RefreshToken: auth.RefreshTokenPrimitives{JTI: refreshTokenID.String(), ExpiresAt: expiresAt},
		ExpiresAt:    expiresAt, Version: 1,
	}
}
