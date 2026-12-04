//go:build integration

package infrastructure_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/application/audit"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	"github.com/isaac-olle/gas-backoffice/internal/shared/logger"
	pg "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/isaac-olle/gas-backoffice/test/integrationtest"
	"github.com/stretchr/testify/require"
)

func TestIntegrationConsumerStoresCompleteFailedEventAndRemovesItFromOutbox(t *testing.T) {
	t.Parallel()
	pool := integrationtest.Postgres(t)
	ctx := context.Background()
	evt := backoffice.NewSubscriptionMemberRemoved(ids.NewSubscriptionId().String(), ids.NewUserId().String())
	eventID := evt.Primitives().ID
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, "DELETE FROM events.outbox_event_bus WHERE event_id = $1", eventID)
		_, _ = pool.Exec(ctx, "DELETE FROM events.failed_events WHERE event_id = $1", eventID)
		_, _ = pool.Exec(ctx, "DELETE FROM events.audit_events WHERE event_id = $1", eventID)
	})
	userID := ids.NewUserId().String()
	author, err := vo.NewUserAuthorFromString(userID, userID, vo.SystemAdministratorRole)
	require.NoError(t, err)
	outbox := infrastructure.NewOutboxRepository(pool)
	require.NoError(t, outbox.Save(vo.WithAuthor(ctx, author), []event.Event{evt}))

	registry := event.NewBuilderRegistry()
	registry.Register(backoffice.SubscriptionMemberRemovedType, backoffice.NewSubscriptionMemberRemovedBuilder())
	bus := infrastructure.NewInMemoryEventBus(make(map[event.Type][]event.Subscriber))
	bus.Register(audit.NewSubscriber(infrastructure.NewPostgresAuditRepository(pool)))
	attempts := 0
	bus.Register(event.NewInMemorySubscriber(func(deliveryCtx context.Context, delivered backoffice.SubscriptionMemberRemoved) error {
		require.Equal(t, eventID, delivered.Primitives().ID)
		attempts++
		tx, ok := pg.TxFromContext(deliveryCtx)
		require.True(t, ok)
		_, err := tx.Exec(deliveryCtx, "SELECT 1/0")
		require.Error(t, err)
		return err
	}))
	failedEvents := infrastructure.NewPostgresFailedEventsRepository(pool)
	consumer := infrastructure.NewOutboxConsumer(outbox, failedEvents, bus, registry, time.Second, logger.DummyLogger{})

	consumer.Poll(ctx)
	var queued, audited bool
	require.NoError(t, pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM events.outbox_event_bus WHERE event_id = $1)", eventID).Scan(&queued))
	require.False(t, queued)
	require.NoError(t, pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM events.audit_events WHERE event_id = $1)", eventID).Scan(&audited))
	require.False(t, audited)
	var errorMessage, failedEventName, failedAggregateID, failedAuthorID, failedAuthorRole string
	var failedPayload []byte
	var occurredAt time.Time
	require.NoError(t, pool.QueryRow(ctx, `SELECT error_message, event_name, aggregate_id, payload, occurred_at, author_id, author_role
		FROM events.failed_events WHERE event_id = $1`, eventID).
		Scan(&errorMessage, &failedEventName, &failedAggregateID, &failedPayload, &occurredAt, &failedAuthorID, &failedAuthorRole))
	require.Contains(t, errorMessage, "division by zero")
	require.Equal(t, backoffice.SubscriptionMemberRemovedType.String(), failedEventName)
	require.Equal(t, evt.AggregateID(), failedAggregateID)
	require.Equal(t, userID, failedAuthorID)
	require.Equal(t, vo.SystemAdministratorRole.String(), failedAuthorRole)
	require.WithinDuration(t, evt.OccurredOn(), occurredAt, time.Microsecond)
	expectedPayload, err := json.Marshal(evt.Primitives())
	require.NoError(t, err)
	require.JSONEq(t, string(expectedPayload), string(failedPayload))
	consumer.Poll(ctx)
	require.Equal(t, 1, attempts)
}
