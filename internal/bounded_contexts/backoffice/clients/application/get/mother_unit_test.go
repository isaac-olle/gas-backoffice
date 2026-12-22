package get_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/application/get"
	ids2 "github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

// ownerSubscription is the subscription the default query acts for.
var ownerSubscription = ids2.NewSubscriptionId()

// ── Query Mother ───────────────────────────────────────────────────────────────

type queryOpt func(*queryBuilder)

type queryBuilder struct {
	clientId string
	owner    ids2.SubscriptionId
}

func withClientId(id string) queryOpt {
	return func(b *queryBuilder) { b.clientId = id }
}

func withOwner(owner ids2.SubscriptionId) queryOpt {
	return func(b *queryBuilder) { b.owner = owner }
}

func aQuery(t *testing.T, opts ...queryOpt) *get.Query {
	t.Helper()
	b := &queryBuilder{
		clientId: uuid.New().String(),
		owner:    ownerSubscription,
	}
	for _, o := range opts {
		o(b)
	}
	return get.NewQuery(b.clientId, b.owner)
}

// ── Client Mother ──────────────────────────────────────────────────────────────

func aClientWithId(t *testing.T, name string, subscriptionId ids2.SubscriptionId) (*clients.Client, ids2.ClientId) {
	t.Helper()
	clientId := ids2.NewClientId()
	c, err := clients.NewClient(
		clientId,
		name,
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
