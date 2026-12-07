package infrastructure_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/stretchr/testify/require"
)

type refreshClaimsBus struct {
	query.Bus
	claims map[string]any
}

func (b refreshClaimsBus) Dispatch(context.Context, query.Query) (any, error) {
	return b.claims, nil
}

type currentRefreshToken struct {
	sessionID ids.SessionId
	tokenID   ids.RefreshTokenId
	expiresAt time.Time
	err       error
}

func (r currentRefreshToken) FindCurrentRefreshTokenExpiry(_ context.Context, sessionID ids.SessionId, tokenID ids.RefreshTokenId) (time.Time, error) {
	if r.sessionID != sessionID || r.tokenID != tokenID {
		return time.Time{}, r.err
	}
	return r.expiresAt, r.err
}

func (currentRefreshToken) RotateRefreshToken(context.Context, ids.SessionId, ids.RefreshTokenId, ids.RefreshTokenId) (bool, error) {
	panic("verification does not rotate refresh tokens")
}

func TestRefreshTokenVerifierChecksCurrentTokenID(t *testing.T) {
	t.Parallel()

	sessionID := ids.NewSessionId()
	tokenID := ids.NewRefreshTokenId()
	userID := ids.NewUserId().String()
	expiresAt := time.Now().Add(time.Hour)
	for _, tt := range []struct {
		name        string
		jti         any
		expectedErr string
		repoErr     error
	}{
		{name: "current token", jti: tokenID.String()},
		{name: "stale token", jti: ids.NewRefreshTokenId().String(), expectedErr: "no longer current"},
		{name: "malformed ID", jti: "malformed", expectedErr: "invalid jti claim"},
		{name: "legacy token", expectedErr: "invalid jti claim"},
		{name: "persistence error", jti: tokenID.String(), expectedErr: "database unavailable", repoErr: errors.New("database unavailable")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			claims := map[string]any{"sid": sessionID.String(), "sub": userID, "picture": ""}
			if tt.jti != nil {
				claims["jti"] = tt.jti
			}
			verifier := infrastructure.NewRefreshTokenVerifier(refreshClaimsBus{claims: claims}, "gas",
				currentRefreshToken{sessionID: sessionID, tokenID: tokenID, expiresAt: expiresAt, err: tt.repoErr})
			result, err := verifier.Verify(context.Background(), "refresh-token")
			if tt.expectedErr != "" {
				require.ErrorContains(t, err, tt.expectedErr)
				require.Nil(t, result)
				return
			}
			require.NoError(t, err)
			require.Equal(t, sessionID, result.SessionID)
			require.Equal(t, tokenID, result.TokenID)
			require.Equal(t, userID, result.UserID)
			require.Equal(t, expiresAt, result.SessionExpiresAt)
		})
	}
}
