package add_redirect_uri_test

import (
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/application/add_redirect_uri"
	ids2 "github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/stretchr/testify/require"
)

// ownerSubscription is the subscription the default command or query acts for; resources that must
// be accessible are created in it.
var ownerSubscription = ids2.NewSubscriptionId()

// ── Command Mother ─────────────────────────────────────────────────────────────

type commandOpt func(*commandBuilder)

type commandBuilder struct {
	clientId    ids2.ClientId
	owner       ids2.SubscriptionId
	redirectUri string
}

func withRedirectUri(uri string) commandOpt {
	return func(b *commandBuilder) { b.redirectUri = uri }
}

func withOwner(owner ids2.SubscriptionId) commandOpt {
	return func(b *commandBuilder) { b.owner = owner }
}

func aCommand(t *testing.T, opts ...commandOpt) *add_redirect_uri.Command {
	t.Helper()
	b := &commandBuilder{
		clientId:    ids2.NewClientId(),
		owner:       ownerSubscription,
		redirectUri: "https://example.com/callback",
	}
	for _, o := range opts {
		o(b)
	}
	return add_redirect_uri.NewCommand(b.clientId, b.redirectUri, b.owner)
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
