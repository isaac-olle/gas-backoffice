//go:build integration

package infrastructure_test

import (
	"context"
	"testing"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/protocol/session/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/client_assertion_keys"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegrationBusClientAssertionVerifier_Verify(t *testing.T) {
	t.Parallel()

	t.Run("returns errors from assertion verification", func(t *testing.T) {
		t.Parallel()
		verifier := infrastructure.NewBusClientAssertionVerifier(&mockQueryBus{err: assert.AnError})

		clientID, err := verifier.Verify(context.Background(), "assertion")
		require.ErrorIs(t, err, assert.AnError)
		require.Empty(t, clientID)
	})

	t.Run("returns an error when the result has an unexpected type", func(t *testing.T) {
		t.Parallel()
		verifier := infrastructure.NewBusClientAssertionVerifier(&mockQueryBus{result: "not-claims"})

		clientID, err := verifier.Verify(context.Background(), "assertion")
		require.Error(t, err)
		require.Empty(t, clientID)
	})

	for _, tt := range []struct {
		name      string
		expiresIn time.Duration
	}{
		{name: "expired assertion", expiresIn: -time.Minute},
		{name: "assertion valid beyond the replay window", expiresIn: 6 * time.Minute},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			claims := client_assertion_keys.VerifiedAssertion{
				ClientID: ids.NewClientId(), JWTID: "assertion-id", ExpiresAt: time.Now().Add(tt.expiresIn),
			}
			verifier := infrastructure.NewBusClientAssertionVerifier(&mockQueryBus{result: claims})

			clientID, err := verifier.Verify(context.Background(), "assertion")
			require.Error(t, err)
			require.Empty(t, clientID)
		})
	}

	t.Run("accepts only one concurrent use of the same jti", func(t *testing.T) {
		t.Parallel()
		claims := client_assertion_keys.VerifiedAssertion{
			ClientID: ids.NewClientId(), JWTID: "assertion-id", ExpiresAt: time.Now().Add(time.Minute),
		}
		verifier := infrastructure.NewBusClientAssertionVerifier(&mockQueryBus{result: claims})

		type result struct {
			clientID string
			err      error
		}
		start := make(chan struct{})
		results := make(chan result, 2)
		for range 2 {
			go func() {
				<-start
				clientID, err := verifier.Verify(context.Background(), "assertion")
				results <- result{clientID, err}
			}()
		}
		close(start)

		accepted := 0
		for range 2 {
			got := <-results
			if got.err != nil {
				require.Empty(t, got.clientID)
				continue
			}
			accepted++
			require.Equal(t, claims.ClientID.String(), got.clientID)
		}
		require.Equal(t, 1, accepted)
	})
}
