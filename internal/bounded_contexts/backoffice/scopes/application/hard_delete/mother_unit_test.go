package hard_delete_test

import (
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes/application/hard_delete"
	ids2 "github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/stretchr/testify/require"
)

type commandOpt func(*commandBuilder)

type commandBuilder struct {
	scopeId ids2.ScopeId
	owner   ids2.SubscriptionId
}

func withScopeId(scopeId ids2.ScopeId) commandOpt {
	return func(b *commandBuilder) { b.scopeId = scopeId }
}

func withOwner(owner ids2.SubscriptionId) commandOpt {
	return func(b *commandBuilder) { b.owner = owner }
}

func aCommand(t *testing.T, opts ...commandOpt) *hard_delete.Command {
	t.Helper()
	b := &commandBuilder{
		scopeId: ids2.NewScopeId(),
		owner:   ids2.NewSubscriptionId(),
	}
	for _, o := range opts {
		o(b)
	}
	return hard_delete.NewCommand(b.scopeId, b.owner)
}

// aScope builds a scope owned by a random protected resource/subscription, returning
// its id alongside the ownership ids so a matching Command can be built.
func aScope(t *testing.T) (*scopes.Scope, ids2.ScopeId, ids2.ProtectedResourceId, ids2.SubscriptionId) {
	t.Helper()
	scopeId := ids2.NewScopeId()
	prId := ids2.NewProtectedResourceId()
	subscriptionId := ids2.NewSubscriptionId()
	ownership := scopes.NewOwnershipFromVos(prId, subscriptionId)
	scope, err := scopes.NewScope(scopeId, "read:users", ownership, false)
	require.NoError(t, err)
	scope.PullDomainEvents()
	return scope, scopeId, prId, subscriptionId
}
