package verify_assertion

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/client_assertion_keys"
)

type Service struct {
	assertionVerifier client_assertion_keys.AssertionVerifier
}

func NewService(assertionVerifier client_assertion_keys.AssertionVerifier) *Service {
	return &Service{assertionVerifier: assertionVerifier}
}

func (s *Service) VerifyAssertion(ctx context.Context, qry *Query) (any, error) {
	return s.assertionVerifier.Verify(ctx, qry.assertion)
}
