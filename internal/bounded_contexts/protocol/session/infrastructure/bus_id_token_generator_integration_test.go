//go:build integration

package infrastructure_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/protocol/session/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs"
	signing "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs/application/generate_jwt_by_pr_id"
	keyservices "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs/domain_services"
	keymocks "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs/mocks"
	"github.com/stretchr/testify/mock"
)

func TestIntegrationBusIDTokenGenerator_GenerateIDToken(t *testing.T) {
	t.Parallel()

	t.Run("returns query bus errors", func(t *testing.T) {
		t.Parallel()
		gen := infrastructure.NewBusIDTokenGenerator(&mockQueryBus{err: assert.AnError})

		claims := newResolvedTokenClaims(t)
		_, err := gen.GenerateIDToken(context.Background(), claims)

		require.Error(t, err)
	})

	t.Run("dispatches to query bus when authenticated user is resolved", func(t *testing.T) {
		t.Parallel()
		bus := &mockQueryBus{result: "signed-id-token"}
		gen := infrastructure.NewBusIDTokenGenerator(bus)

		token, err := gen.GenerateIDToken(context.Background(), newResolvedTokenClaims(t))

		require.NoError(t, err)
		assert.Equal(t, "signed-id-token", token)
	})
}

func TestIntegrationBusIDTokenGeneratorEmailVerification(t *testing.T) {
	t.Parallel()

	verified, unverified := true, false
	for _, tt := range []struct {
		name      string
		scope     string
		idpValue  *bool
		wantClaim bool
	}{
		{name: "verified email", scope: "openid email", idpValue: &verified, wantClaim: true},
		{name: "unverified email", scope: "openid email", idpValue: &unverified, wantClaim: true},
		{name: "provider omitted the claim", scope: "openid email"},
		{name: "email scope was not requested", scope: "openid profile", idpValue: &verified},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			claims := newResolvedTokenClaims(t)
			claims.Scope, claims.EmailVerified = tt.scope, tt.idpValue
			repo := keymocks.NewMockRepository(t)
			repo.EXPECT().SearchByProtectedResourceId(mock.Anything, mock.Anything).Return(&key_pairs.KeyPair{}, nil).Once()
			signer := &capturedTokenSigner{}
			bus := tokenSigningBus{handler: signing.NewQueryHandler(signing.NewService(keyservices.NewKeyPairFinder(repo), signer))}

			_, err := infrastructure.NewBusIDTokenGenerator(bus).GenerateIDToken(context.Background(), claims)
			require.NoError(t, err)
			value, present := signer.spec.ExtraClaims["email_verified"]
			require.Equal(t, tt.wantClaim, present)
			if present {
				assert.Equal(t, *tt.idpValue, value)
			}
		})
	}
}
