package verify_assertion_test

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/client_assertion_keys"
)

// mockAssertionVerifier stubs client_assertion_keys.AssertionVerifier.
type mockAssertionVerifier struct {
	claims client_assertion_keys.VerifiedAssertion
	err    error
}

func (m *mockAssertionVerifier) Verify(_ context.Context, _ string) (client_assertion_keys.VerifiedAssertion, error) {
	return m.claims, m.err
}
