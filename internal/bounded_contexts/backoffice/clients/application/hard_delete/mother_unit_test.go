package hard_delete_test

import (
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/application/hard_delete"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

// ownerSubscription is the subscription the default command or query acts for; resources that must
// be accessible are created in it.
var ownerSubscription = ids.NewSubscriptionId()

// ── Command Mother ─────────────────────────────────────────────────────────────

type commandOpt func(*commandBuilder)

type commandBuilder struct {
	clientId string
	owner    ids.SubscriptionId
}

func withClientId(id string) commandOpt {
	return func(b *commandBuilder) { b.clientId = id }
}

func withOwner(owner ids.SubscriptionId) commandOpt {
	return func(b *commandBuilder) { b.owner = owner }
}

func aCommand(t *testing.T, opts ...commandOpt) *hard_delete.Command {
	t.Helper()
	b := &commandBuilder{
		clientId: ids.NewClientId().String(),
		owner:    ownerSubscription,
	}
	for _, o := range opts {
		o(b)
	}
	return hard_delete.NewCommand(b.clientId, b.owner)
}
