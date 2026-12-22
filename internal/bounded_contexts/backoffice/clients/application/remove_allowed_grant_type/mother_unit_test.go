package remove_allowed_grant_type_test

import (
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/application/remove_allowed_grant_type"
	ids2 "github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/stretchr/testify/require"
)

// ownerSubscription is the subscription the default command acts for; resources that must be
// accessible are created in it.
var ownerSubscription = ids2.NewSubscriptionId()

type commandOpt func(*commandBuilder)

type commandBuilder struct {
	clientId  ids2.ClientId
	owner     ids2.SubscriptionId
	grantType string
}

func withGrantType(grantType string) commandOpt {
	return func(b *commandBuilder) { b.grantType = grantType }
}

func withOwner(owner ids2.SubscriptionId) commandOpt {
	return func(b *commandBuilder) { b.owner = owner }
}

func aCommand(t *testing.T, opts ...commandOpt) *remove_allowed_grant_type.Command {
	t.Helper()
	b := &commandBuilder{
		clientId:  ids2.NewClientId(),
		owner:     ownerSubscription,
		grantType: "client_credentials",
	}
	for _, o := range opts {
		o(b)
	}
	return remove_allowed_grant_type.NewCommand(b.clientId, b.grantType, b.owner)
}

func aClientWithGrantType(t *testing.T, subscriptionId ids2.SubscriptionId, grantType string) (*clients.Client, ids2.ClientId) {
	t.Helper()
	clientId := ids2.NewClientId()
	c, err := clients.NewClient(
		clientId,
		"valid-client",
		clients.NewOwnership(subscriptionId),
		nil,
		[]string{grantType},
		false,
		false,
	)
	require.NoError(t, err)
	c.PullDomainEvents()
	return c, clientId
}
