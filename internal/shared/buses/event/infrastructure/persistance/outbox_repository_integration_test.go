//go:build integration

package persistance_test

import (
	"context"
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	eventPersistance "github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/infrastructure/persistance"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	userManagerEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/user_manager"
	"github.com/isaac-olle/gas-backoffice/test/integrationtest"
	"github.com/stretchr/testify/require"
)

func TestIntegrationPullRemovesAndRestoresEvent(t *testing.T) {
	pool := integrationtest.Postgres(t)
	ctx := t.Context()
	evt := userManagerEvents.NewSubscriptionMemberRemoved(ids.NewSubscriptionId().String(), ids.NewUserId().String())
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), "DELETE FROM events.outbox_event_bus WHERE event_id = $1", evt.Id())
	})
	registry := event.NewBuilderRegistry()
	registry.Register(userManagerEvents.SubscriptionMemberRemovedType, userManagerEvents.NewSubscriptionMemberRemovedBuilder())
	repository := eventPersistance.NewOutboxRepository(pool, registry)
	require.NoError(t, repository.Save(ctx, []event.Event{evt}))

	pulled, err := repository.Pull(ctx)
	require.NoError(t, err)
	require.Equal(t, evt.Id(), pulled.Event.Id())
	var remains bool
	require.NoError(t, pool.QueryRow(ctx,
		"SELECT EXISTS (SELECT 1 FROM events.outbox_event_bus WHERE event_id = $1)", evt.Id(),
	).Scan(&remains))
	require.False(t, remains)
}

func TestIntegrationPullReportsCorruptEvent(t *testing.T) {
	pool := integrationtest.Postgres(t)
	ctx := t.Context()
	evt := userManagerEvents.NewSubscriptionMemberRemoved(ids.NewSubscriptionId().String(), ids.NewUserId().String())
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), "DELETE FROM events.outbox_event_bus WHERE event_id = $1", evt.Id())
	})
	registry := event.NewBuilderRegistry()
	registry.Register(userManagerEvents.SubscriptionMemberRemovedType, userManagerEvents.NewSubscriptionMemberRemovedBuilder())
	repository := eventPersistance.NewOutboxRepository(pool, registry)
	require.NoError(t, repository.Save(ctx, []event.Event{evt}))
	_, err := pool.Exec(ctx, `UPDATE events.outbox_event_bus SET payload = '{"data":[]}' WHERE event_id = $1`, evt.Id())
	require.NoError(t, err)

	pulled, err := repository.Pull(ctx)
	require.Nil(t, pulled)
	require.ErrorIs(t, err, event.ErrCorruptEvent)
}
