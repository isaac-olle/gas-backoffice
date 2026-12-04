package verify_assertion_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/client_assertion_keys"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/client_assertion_keys/application/verify_assertion"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

func TestVerifyClientAssertionService(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		assertion      string
		verifierClaims client_assertion_keys.VerifiedAssertion
		verifierErr    error
		wantErr        bool
	}{
		{
			name:           "returns the verified assertion claims",
			assertion:      "some.jwt",
			verifierClaims: client_assertion_keys.VerifiedAssertion{ClientID: ids.NewClientId(), JWTID: "assertion-id", ExpiresAt: time.Now().Add(time.Minute)},
		},
		{
			name:        "returns error when verifier rejects assertion",
			assertion:   "bad.jwt",
			verifierErr: errors.New("bad signature"),
			wantErr:     true,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			verifier := &mockAssertionVerifier{claims: tc.verifierClaims, err: tc.verifierErr}
			svc := verify_assertion.NewService(verifier)

			result, err := svc.VerifyAssertion(context.Background(), verify_assertion.NewQuery(tc.assertion))

			if tc.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)

			assert.Equal(t, tc.verifierClaims, result)
		})
	}
}
