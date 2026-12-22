package soft_delete_test

import (
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/application/soft_delete"
	ids2 "github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/stretchr/testify/require"
)

// ownerSubscription is the subscription the default command or query acts for; resources that must
// be accessible are created in it.
var ownerSubscription = ids2.NewSubscriptionId()

// ── Command Mother ─────────────────────────────────────────────────────────────

type commandOpt func(*commandBuilder)

type commandBuilder struct {
	clientId string
	owner    ids2.SubscriptionId
}

func withClientId(id string) commandOpt {
	return func(b *commandBuilder) { b.clientId = id }
}

func withOwner(owner ids2.SubscriptionId) commandOpt {
	return func(b *commandBuilder) { b.owner = owner }
}

func aCommand(t *testing.T, opts ...commandOpt) *soft_delete.Command {
	t.Helper()
	b := &commandBuilder{
		clientId: ids2.NewClientId().String(),
		owner:    ownerSubscription,
	}
	for _, o := range opts {
		o(b)
	}
	return soft_delete.NewCommand(b.clientId, b.owner)
}

// ── Client Mother ──────────────────────────────────────────────────────────────

func aClient(t *testing.T, subscriptionId ids2.SubscriptionId) (*clients.Client, ids2.ClientId) {
	t.Helper()
	clientId := ids2.NewClientId()
	c, err := clients.NewClient(
		clientId,
		"valid-client",
		clients.NewOwnership(subscriptionId),
		nil,
		nil,
		false,
		false,
	)
	require.NoError(t, err)
	c.PullDomainEvents() // clear creation event
	return c, clientId
}
