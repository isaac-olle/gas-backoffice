package refresh_session_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/application/refresh_session"
	authDomainServices "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/domain_services"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
	"github.com/stretchr/testify/require"
)

type refreshVerifierStub struct {
	claims *auth.RefreshTokenClaims
	err    error
	token  string
}

type refreshResolverStub struct {
	verifier *refreshVerifierStub
	sessions *refreshSessions
}

func (r *refreshResolverStub) ResolveAccessToken(context.Context, string, string, bool) (*auth.Session, error) {
	return nil, errors.New("not used")
}

func (r *refreshResolverStub) ResolveRefreshToken(ctx context.Context, token, csrf string, requireCSRF bool) (*auth.Session, error) {
	claims, err := r.verifier.Verify(ctx, token)
	if err != nil {
		return nil, err
	}
	session, err := r.sessions.SearchById(ctx, claims.SessionID)
	if err != nil || session == nil {
		return session, err
	}
	if err := session.EnsureCurrentRefreshToken(claims.TokenID); err != nil {
		return nil, err
	}
	if requireCSRF {
		if err := session.VerifyCSRFToken(csrf); err != nil {
			return nil, err
		}
	}
	return session, nil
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

func (r *refreshAuthorization) FindByEmail(context.Context, string) (*auth.UserProjection, error) {
	return nil, nil
}

func (r *refreshAuthorization) FindUser(_ context.Context, session *auth.Session) (*auth.CurrentAuthorization, error) {
	id, _ := ids.NewUserIdFromString(session.ToPrimitives().UserId)
	r.userID = id
	if r.err != nil {
		return nil, r.err
	}
	if r.role == "" {
		return nil, app_errors.NotFoundError(auth.ErrUserNotFound)
	}
	return &auth.CurrentAuthorization{UserId: id, Role: r.role, Memberships: r.memberships}, nil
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

type refreshSessions struct {
	auth.SessionRepository
	id      ids.SessionId
	session *auth.Session
	saved   *auth.Session
	loadErr error
	saveErr error
}

func (r *refreshSessions) SearchById(_ context.Context, id ids.SessionId) (*auth.Session, error) {
	r.id = id
	return r.session, r.loadErr
}

func (r *refreshSessions) Save(_ context.Context, session *auth.Session) error {
	r.saved = session
	return r.saveErr
}

type refreshBus struct{ events int }

func (b *refreshBus) Publish(_ context.Context, e []event.Event) error {
	b.events += len(e)
	return nil
}

func TestRefresh(t *testing.T) {
	t.Parallel()
	userID := ids.NewUserId()
	valid := auth.RefreshTokenClaims{SessionID: ids.NewSessionId(), TokenID: ids.NewTokenId(), UserID: userID, Picture: "picture"}
	memberships := []vo.SubscriptionMembership{vo.NewSubscriptionMembership(ids.NewSubscriptionId(), vo.UserSubscriptionRole)}
	tests := []struct {
		name                                                                 string
		verifyErr, accessErr, refreshErr, saveErr, loadErr, authorizationErr error
		invalidCSRF, expired, missingSession, stale, userMissing, wantErr    bool
		memberships                                                          []vo.SubscriptionMembership
	}{
		{name: "rotates tokens with current permissions", memberships: memberships},
		{name: "rotates tokens after all memberships are revoked"},
		{name: "rejects an invalid CSRF token", invalidCSRF: true, wantErr: true},
		{name: "rejects invalid refresh tokens", verifyErr: errors.New("invalid token"), wantErr: true},
		{name: "rejects an expired session", expired: true, wantErr: true},
		{name: "rejects a stale refresh token", stale: true, wantErr: true},
		{name: "rejects a revoked session", missingSession: true, wantErr: true},
		{name: "wraps session lookup errors", loadErr: errors.New("lookup failed"), wantErr: true},
		{name: "rejects a missing or deleted user", userMissing: true, wantErr: true},
		{name: "rejects authorization lookup errors", authorizationErr: errors.New("lookup failed"), wantErr: true},
		{name: "wraps access token generation errors", accessErr: errors.New("sign failed"), wantErr: true},
		{name: "wraps refresh token generation errors", refreshErr: errors.New("sign failed"), wantErr: true},
		{name: "rejects a concurrent refresh that already rotated", saveErr: persistance.ErrConcurrentModification, wantErr: true},
		{name: "wraps token rotation persistence errors", saveErr: errors.New("update failed"), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			claims := valid
			expiry := time.Now().Add(20 * time.Minute)
			if tt.expired {
				expiry = time.Now().Add(-time.Second)
			}
			previousAccessID := ids.NewTokenId()
			previousAccessExpiry := expiry.Add(-time.Minute)
			p := auth.SessionPrimitives{
				SessionId: valid.SessionID.String(), UserId: valid.UserID.String(), Role: vo.SubscriptionUserRole.String(),
				AccessToken:  auth.AccessTokenPrimitives{JTI: previousAccessID.String(), ExpiresAt: previousAccessExpiry},
				RefreshToken: auth.RefreshTokenPrimitives{JTI: valid.TokenID.String(), ExpiresAt: expiry},
				CSRFToken:    "csrf-token", ExpiresAt: expiry, Version: 2,
			}
			if tt.stale {
				p.RefreshToken.JTI = ids.NewTokenId().String()
			}
			session, err := auth.SessionFromPrimitives(p)
			require.NoError(t, err)
			if tt.missingSession {
				session = nil
			}
			csrf := "csrf-token"
			if tt.invalidCSRF {
				csrf = "wrong-token"
			}
			verifier := &refreshVerifierStub{claims: &claims, err: tt.verifyErr}
			access, refresh, bus := &refreshAccessGenerator{err: tt.accessErr}, &refreshTokenGenerator{err: tt.refreshErr}, &refreshBus{}
			sessions := &refreshSessions{session: session, loadErr: tt.loadErr, saveErr: tt.saveErr}
			authorization := &refreshAuthorization{role: vo.SubscriptionUserRole, memberships: tt.memberships, err: tt.authorizationErr}
			if tt.userMissing {
				authorization.role = ""
			}
			finder := authDomainServices.NewUserProjectionFinder(authorization)
			svc := refresh_session.NewService(&refreshResolverStub{verifier: verifier, sessions: sessions}, access, refresh, sessions, finder, bus)
			result, err := svc.Refresh(context.Background(), refresh_session.NewQuery("refresh-token", csrf))
			require.Equal(t, "refresh-token", verifier.token)
			require.Equal(t, tt.wantErr, err != nil)
			if tt.wantErr {
				require.Nil(t, result)
				require.Zero(t, bus.events)
				if tt.saveErr == nil {
					require.Nil(t, sessions.saved)
				}
				return
			}
			got := result.(refresh_session.Result)
			require.Equal(t, "access-token", got.AccessToken)
			require.Equal(t, "refresh-token", got.RefreshToken)
			require.Equal(t, expiry, got.SessionExpiresAt)
			require.Equal(t, expiry, got.AccessExpiresAt)
			require.Equal(t, userID, authorization.userID)
			require.Equal(t, valid.SessionID, sessions.id)
			require.Same(t, session, sessions.saved)
			require.Same(t, session, access.session)
			require.Same(t, session, refresh.session)
			require.NotEqual(t, valid.TokenID.String(), session.ToPrimitives().RefreshToken.JTI)
			require.Error(t, session.EnsureTokenActive(previousAccessID, auth.AccessTokenType))
			currentAccessID, err := ids.NewTokenIdFromString(session.ToPrimitives().AccessToken.JTI)
			require.NoError(t, err)
			require.NoError(t, session.EnsureTokenActive(currentAccessID, auth.AccessTokenType))
			require.Equal(t, tt.memberships, session.ToPrimitives().Memberships)
			require.Equal(t, 1, bus.events)
		})
	}
}
