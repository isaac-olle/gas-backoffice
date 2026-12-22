package enable_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes/application/enable"
	ids2 "github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/stretchr/testify/require"
)

type commandOpt func(*commandBuilder)

type commandBuilder struct {
	scopeId string
	owner   ids2.SubscriptionId
}

func withScopeId(scopeId string) commandOpt {
	return func(b *commandBuilder) { b.scopeId = scopeId }
}

func withOwner(owner ids2.SubscriptionId) commandOpt {
	return func(b *commandBuilder) { b.owner = owner }
}

func aCommand(t *testing.T, opts ...commandOpt) *enable.Command {
	t.Helper()
	b := &commandBuilder{
		scopeId: uuid.New().String(),
		owner:   ids2.NewSubscriptionId(),
	}
	for _, o := range opts {
		o(b)
	}
	return enable.NewCommand(b.scopeId, b.owner)
}

// aDisabledScope builds a non-system, disabled Scope aggregate owned by the given protected resource/subscription.
func aDisabledScope(t *testing.T, scopeId ids2.ScopeId, prId ids2.ProtectedResourceId, subscriptionId ids2.SubscriptionId) *scopes.Scope {
	t.Helper()
	ownership := scopes.NewOwnershipFromVos(prId, subscriptionId)
	scope, err := scopes.NewScope(scopeId, "read:users", ownership, false)
	require.NoError(t, err)
	scope.Disable()
	scope.PullDomainEvents()
	return scope
}
