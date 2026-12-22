package infrastructure_test

import (
	"context"
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/infrastructure"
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

func TestRefreshTokenVerifierParsesTokenID(t *testing.T) {
	t.Parallel()

	sessionID := ids.NewSessionId()
	tokenID := ids.NewTokenId()
	userID := ids.NewUserId()
	for _, tt := range []struct {
		name        string
		jti         any
		sub         any
		expectedErr string
	}{
		{name: "token with a valid ID", jti: tokenID.String()},
		{name: "malformed ID", jti: "malformed", expectedErr: "invalid jti claim"},
		{name: "legacy token", expectedErr: "invalid jti claim"},
		{name: "malformed subject", jti: tokenID.String(), sub: "malformed", expectedErr: "invalid sub claim"},
		{name: "missing subject", jti: tokenID.String(), sub: "", expectedErr: "invalid sub claim"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			claims := map[string]any{"sid": sessionID.String(), "sub": userID.String(), "picture": ""}
			if tt.sub != nil {
				claims["sub"] = tt.sub
			}
			if tt.jti != nil {
				claims["jti"] = tt.jti
			}
			verifier := infrastructure.NewRefreshTokenVerifier(refreshClaimsBus{claims: claims}, "gas", "https://user-manager.example")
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
		})
	}
}
