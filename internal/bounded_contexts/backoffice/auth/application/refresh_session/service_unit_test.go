package refresh_session_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/application/refresh_session"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/stretchr/testify/require"
)

type refreshVerifierStub struct {
	claims *auth.RefreshTokenClaims
	err    error
	token  string
}

func (v *refreshVerifierStub) Verify(_ context.Context, token string) (*auth.RefreshTokenClaims, error) {
	v.token = token
	return v.claims, v.err
}

type refreshAuthorization struct {
	role        vo.Role
	memberships []vo.SubscriptionMembership
	err         error
	userID      ids.UserId
}

func (r *refreshAuthorization) FindCurrentAuthorization(_ context.Context, userID ids.UserId) (vo.Role, []vo.SubscriptionMembership, error) {
	r.userID = userID
	return r.role, r.memberships, r.err
}

type refreshAccessGenerator struct {
	err     error
	session *auth.Session
}

func (g *refreshAccessGenerator) Generate(_ context.Context, session *auth.Session) (string, error) {
	g.session = session
	return "access-token", g.err
}

type refreshTokenGenerator struct {
	err     error
	session *auth.Session
}

func (g *refreshTokenGenerator) GenerateRefreshToken(_ context.Context, session *auth.Session) (string, error) {
	g.session = session
	return "refresh-token", g.err
}

type refreshTokens struct {
	rotated     bool
	err         error
	sessionID   ids.SessionId
	current     ids.RefreshTokenId
	replacement ids.RefreshTokenId
}

func (*refreshTokens) FindCurrentRefreshTokenExpiry(context.Context, ids.SessionId, ids.RefreshTokenId) (time.Time, error) {
	panic("the verifier checks the current refresh token")
}
func (r *refreshTokens) RotateRefreshToken(_ context.Context, sessionID ids.SessionId, current, replacement ids.RefreshTokenId) (bool, error) {
	r.sessionID, r.current, r.replacement = sessionID, current, replacement
	return r.rotated, r.err
}

type refreshBus struct{ events int }

type refreshCSRFVerifier struct {
	sessionID ids.SessionId
	token     string
	err       error
}

func (v *refreshCSRFVerifier) Verify(_ context.Context, id ids.SessionId, token string) error {
	v.sessionID, v.token = id, token
	return v.err
}

func (b *refreshBus) Publish(_ context.Context, e []event.Event) { b.events += len(e) }

func TestRefresh(t *testing.T) {
	t.Parallel()
	userID := ids.NewUserId()
	valid := &auth.RefreshTokenClaims{
		SessionID: ids.NewSessionId(), TokenID: ids.NewRefreshTokenId(), UserID: userID.String(),
		Picture: "picture", SessionExpiresAt: time.Now().Add(20 * time.Minute),
	}
	expired := *valid
	expired.SessionExpiresAt = time.Now().Add(-time.Second)
	memberships := []vo.SubscriptionMembership{vo.NewSubscriptionMembership(ids.NewSubscriptionId(), vo.UserSubscriptionRole)}
	tests := []struct {
		name                                        string
		claims                                      *auth.RefreshTokenClaims
		verifyErr, accessErr, refreshErr, rotateErr error
		rotationLost                                bool
		wantErr                                     bool
		csrfErr                                     error
		authorizationErr                            error
		userMissing                                 bool
		memberships                                 []vo.SubscriptionMembership
	}{
		{name: "rotates tokens with current permissions", claims: valid, memberships: memberships},
		{name: "rotates tokens after all memberships are revoked", claims: valid},
		{name: "rejects an invalid CSRF token", claims: valid, csrfErr: errors.New("invalid CSRF token"), wantErr: true},
		{name: "rejects invalid refresh tokens", claims: valid, verifyErr: errors.New("invalid token"), wantErr: true},
		{name: "rejects a session that expired after verification", claims: &expired, wantErr: true},
		{name: "rejects missing user ids", claims: &auth.RefreshTokenClaims{SessionID: ids.NewSessionId()}, wantErr: true},
		{name: "rejects malformed user ids", claims: &auth.RefreshTokenClaims{SessionID: ids.NewSessionId(), UserID: "invalid"}, wantErr: true},
		{name: "rejects a missing or deleted user", claims: valid, userMissing: true, wantErr: true},
		{name: "rejects authorization lookup errors", claims: valid, authorizationErr: errors.New("lookup failed"), wantErr: true},
		{name: "wraps access token generation errors", claims: valid, accessErr: errors.New("sign failed"), wantErr: true},
		{name: "wraps refresh token generation errors", claims: valid, refreshErr: errors.New("sign failed"), wantErr: true},
		{name: "rejects a concurrent refresh that already rotated", claims: valid, rotationLost: true, wantErr: true},
		{name: "wraps token rotation persistence errors", claims: valid, rotateErr: errors.New("update failed"), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			verifier := &refreshVerifierStub{claims: tt.claims, err: tt.verifyErr}
			access, refresh, bus := &refreshAccessGenerator{err: tt.accessErr}, &refreshTokenGenerator{err: tt.refreshErr}, &refreshBus{}
			tokens := &refreshTokens{rotated: !tt.rotationLost, err: tt.rotateErr}
			csrfVerifier := &refreshCSRFVerifier{err: tt.csrfErr}
			authorization := &refreshAuthorization{role: vo.SubscriptionUserRole, memberships: tt.memberships, err: tt.authorizationErr}
			if tt.userMissing {
				authorization.role = ""
			}
			svc := refresh_session.NewService(verifier, access, refresh, csrfVerifier, tokens, authorization, bus)
			result, err := svc.Refresh(context.Background(), refresh_session.NewQuery("refresh-token", "csrf-token"))
			require.Equal(t, tt.wantErr, err != nil)
			if tt.csrfErr != nil || !tt.wantErr {
				require.Equal(t, tt.claims.SessionID, csrfVerifier.sessionID)
				require.Equal(t, "csrf-token", csrfVerifier.token)
			}
			if tt.csrfErr != nil {
				require.ErrorIs(t, err, tt.csrfErr)
			}
			require.Equal(t, "refresh-token", verifier.token)
			if !tt.wantErr || tt.rotationLost || tt.rotateErr != nil {
				require.Equal(t, tt.claims.SessionID, tokens.sessionID)
				require.Equal(t, tt.claims.TokenID, tokens.current)
				require.Equal(t, refresh.session.RefreshTokenId(), tokens.replacement)
				require.NotEqual(t, tokens.current, tokens.replacement)
			} else {
				require.True(t, tokens.replacement.IsEmpty())
			}
			if tt.wantErr {
				require.Nil(t, result)
				require.Zero(t, bus.events)
				if tt.accessErr == nil && tt.refreshErr == nil && !tt.rotationLost && tt.rotateErr == nil {
					require.Nil(t, access.session)
					require.Nil(t, refresh.session)
				}
				return
			}
			got, ok := result.(refresh_session.Result)
			require.True(t, ok)
			require.Equal(t, "access-token", got.AccessToken)
			require.Equal(t, "refresh-token", got.RefreshToken)
			require.Equal(t, valid.SessionExpiresAt, got.SessionExpiresAt)
			require.Equal(t, valid.SessionExpiresAt, got.AccessExpiresAt)
			require.Equal(t, userID, authorization.userID)
			require.Same(t, access.session, refresh.session)
			session := access.session.ToPrimitives()
			require.Equal(t, vo.SubscriptionUserRole.String(), session.Role)
			require.Equal(t, tt.memberships, session.Memberships)
			require.Equal(t, 1, bus.events)
		})
	}
}
