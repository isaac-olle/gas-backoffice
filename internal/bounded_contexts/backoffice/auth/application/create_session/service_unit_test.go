package create_session_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/application/create_session"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/domain/user_projection"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/stretchr/testify/require"
)

type createSessionDecoder struct {
	verifier    string
	bindingHash auth.LoginBindingHash
	err         error
}

func (d *createSessionDecoder) DecodeState(string) (auth.AuthorizationState, error) {
	return auth.AuthorizationState{CodeVerifier: d.verifier, IdpReferenceName: "google", LoginBindingHash: d.bindingHash}, d.err
}

type createSessionTokenClient struct {
	result           auth.TokenExchangeResult
	err              error
	code, verifier   string
	idpReferenceName string
}

func (c *createSessionTokenClient) ExchangeCode(_ context.Context, code, verifier, idpReferenceName string) (auth.TokenExchangeResult, error) {
	c.code, c.verifier = code, verifier
	c.idpReferenceName = idpReferenceName
	return c.result, c.err
}

type createSessionProjectionRepo struct {
	projection *user_projection.UserProjection
	err        error
	email      string
}

func (r *createSessionProjectionRepo) FindByEmail(_ context.Context, email string) (*user_projection.UserProjection, error) {
	r.email = email
	return r.projection, r.err
}

type createSessionTokenGenerator struct {
	token string
	err   error
	calls int
}

func (g *createSessionTokenGenerator) Generate(context.Context, *auth.Session) (string, error) {
	g.calls++
	return g.token, g.err
}

type createSessionRefreshGenerator struct {
	token string
	err   error
	calls int
}

func (g *createSessionRefreshGenerator) GenerateRefreshToken(context.Context, *auth.Session) (string, error) {
	g.calls++
	return g.token, g.err
}

type createSessionCSRFGenerator struct{}

func (createSessionCSRFGenerator) GenerateCSRFToken() string { return "csrf-token" }

type createSessionRepository struct {
	saveErr error
	saved   int
	session *auth.Session
}

func (r *createSessionRepository) SaveSession(_ context.Context, session *auth.Session) error {
	r.saved++
	r.session = session
	return r.saveErr
}
func (*createSessionRepository) IsActive(context.Context, ids.SessionId) (bool, error) {
	return true, nil
}
func (*createSessionRepository) Logout(context.Context, ids.SessionId) error { return nil }

type createSessionBus struct{ events int }

func (b *createSessionBus) Publish(_ context.Context, e []event.Event) { b.events += len(e) }

func TestExchange(t *testing.T) {
	t.Parallel()
	const loginBinding = "login-binding"
	validProjection := &user_projection.UserProjection{UserId: ids.NewUserId().String(), Email: "ada@example.com", SystemRole: "system_administrator", AdminId: ids.NewUserId().String()}
	tests := []struct {
		name                                                                   string
		decoderErr, exchangeErr, projectionErr, saveErr, accessErr, refreshErr error
		projection                                                             *user_projection.UserProjection
		unverifiedEmail                                                        bool
		wantErr                                                                bool
	}{
		{name: "creates a session and returns both tokens", projection: validProjection},
		{name: "rejects undecodable state", decoderErr: errors.New("invalid state"), projection: validProjection, wantErr: true},
		{name: "wraps token exchange errors", exchangeErr: errors.New("exchange failed"), projection: validProjection, wantErr: true},
		{name: "rejects an unverified email that matches an administrator", projection: validProjection, unverifiedEmail: true, wantErr: true},
		{name: "rejects users without a projection", projectionErr: errors.New("not a member"), projection: validProjection, wantErr: true},
		{name: "rejects invalid projection identifiers and roles", projection: &user_projection.UserProjection{UserId: "bad-id", SystemRole: "bad-role", AdminId: "bad-id"}, wantErr: true},
		{name: "wraps session persistence errors", projection: validProjection, saveErr: errors.New("save failed"), wantErr: true},
		{name: "wraps access token generation errors", projection: validProjection, accessErr: errors.New("sign failed"), wantErr: true},
		{name: "wraps refresh token generation errors", projection: validProjection, refreshErr: errors.New("sign failed"), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			decoder := &createSessionDecoder{verifier: "pkce-verifier", bindingHash: sha256.Sum256([]byte(loginBinding)), err: tt.decoderErr}
			client := &createSessionTokenClient{
				result: auth.TokenExchangeResult{Email: "ada@example.com", Picture: "picture-url", EmailVerified: !tt.unverifiedEmail},
				err:    tt.exchangeErr,
			}
			projection := &createSessionProjectionRepo{projection: tt.projection, err: tt.projectionErr}
			access := &createSessionTokenGenerator{token: "access-token", err: tt.accessErr}
			refresh := &createSessionRefreshGenerator{token: "refresh-token", err: tt.refreshErr}
			sessions, bus := &createSessionRepository{saveErr: tt.saveErr}, &createSessionBus{}
			service := create_session.NewService(client, decoder, projection, access, refresh, createSessionCSRFGenerator{}, sessions, bus)
			result, err := service.Exchange(context.Background(), create_session.NewQuery("auth-code", "encoded-state", loginBinding))
			require.Equal(t, tt.wantErr, err != nil)
			if tt.wantErr {
				require.Nil(t, result)
				require.Zero(t, bus.events)
				if tt.unverifiedEmail {
					var appError *app_errors.AppError
					require.ErrorAs(t, err, &appError)
					require.Equal(t, app_errors.ForbiddenErrorType, appError.Type)
					require.Empty(t, projection.email)
					require.Zero(t, sessions.saved)
					require.Zero(t, access.calls)
					require.Zero(t, refresh.calls)
				}
				return
			}
			got, ok := result.(create_session.Result)
			require.True(t, ok)
			require.Equal(t, "access-token", got.AccessToken)
			require.Equal(t, "refresh-token", got.RefreshToken)
			require.Equal(t, "csrf-token", got.CSRFToken)
			require.Equal(t, sessions.session.AccessExpiresAt(), got.AccessExpiresAt)
			require.Equal(t, sessions.session.ExpiresAt(), got.SessionExpiresAt)
			require.Equal(t, auth.SessionTTL-auth.AccessTokenTTL, got.SessionExpiresAt.Sub(got.AccessExpiresAt))
			require.Equal(t, "pkce-verifier", client.verifier)
			require.Equal(t, "google", client.idpReferenceName)
			require.Equal(t, "ada@example.com", projection.email)
			require.Equal(t, 1, sessions.saved)
			require.Equal(t, "csrf-token", sessions.session.ToPrimitives().CSRFToken)
			require.Equal(t, 1, bus.events)
		})
	}
}

func TestExchangeRejectsCallbackWithoutMatchingBrowserCookie(t *testing.T) {
	t.Parallel()

	const loginBinding = "login-binding"
	for _, tt := range []struct {
		name   string
		cookie string
	}{
		{name: "missing cookie"},
		{name: "cookie from another login", cookie: "different-binding"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			client := &createSessionTokenClient{}
			decoder := &createSessionDecoder{verifier: "pkce-verifier", bindingHash: sha256.Sum256([]byte(loginBinding))}
			service := create_session.NewService(client, decoder, nil, nil, nil, nil, nil, nil)

			result, err := service.Exchange(context.Background(), create_session.NewQuery("auth-code", "encoded-state", tt.cookie))

			require.Nil(t, result)
			var appError *app_errors.AppError
			require.ErrorAs(t, err, &appError)
			require.Equal(t, app_errors.BadRequestErrorType, appError.Type)
			require.Equal(t, auth.ErrCannotExchangeToken, appError.Code)
			require.Empty(t, client.code)
		})
	}
}
