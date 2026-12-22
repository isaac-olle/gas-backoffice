//go:build integration

package modules_test

import (
	"context"
	totalsInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals/infrastructure"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/isaac-olle/gas-backoffice/cmd/api/bootstrap/modules"
	errorLogCreate "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/error_logs/application/create"
	commandInfra "github.com/isaac-olle/gas-backoffice/internal/shared/buses/command/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	outboxapp "github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/application/outbox"
	eventInfra "github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/infrastructure/failover_strategies"
	eventPersistance "github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/infrastructure/persistance"
	queryInfra "github.com/isaac-olle/gas-backoffice/internal/shared/buses/query/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	"github.com/isaac-olle/gas-backoffice/internal/shared/logger"
	pg "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/workers"
	"github.com/isaac-olle/gas-backoffice/test/integrationtest"
	"github.com/stretchr/testify/require"
)

func TestIntegrationLogTotalsIncrement(t *testing.T) {
	t.Parallel()

	pool := integrationtest.Postgres(t)
	ctx := t.Context()
	commands := commandInfra.NewCommandBus()
	subscribers := eventInfra.NewInMemorySubscriberRegistry()
	log := logger.DummyLogger{}
	modules.RegisterAudit(pool, totalsInfra.NewTotalsRepository(pool), commands, queryInfra.NewQueryBus(), subscribers, pg.NewPostgresUnitOfWork(pool), log)
	registry := event.NewBuilderRegistry()
	modules.RegisterEventBuilders(registry)
	outbox := eventPersistance.NewOutboxRepository(pool, registry)
	finalFailover := failover_strategies.NewFinalFailover(log)
	sender := eventInfra.NewInMemorySubscriberSender(workers.NewPool(10))
	failover := failover_strategies.NewRetry(0, 0,
		eventPersistance.NewPostgresSubscriberErrorsRepository(pool), subscribers, sender,
		failover_strategies.NewSaveFailed(eventPersistance.NewPostgresFailedEventsRepository(pool, registry)), finalFailover)
	bus := eventInfra.NewInMemoryEventBus(subscribers, sender, failover, finalFailover)
	consumer := outboxapp.NewOutboxConsumer(ctx, outbox, bus, nil, time.Second, 100, log)

	audit := backoffice.NewClientDeleted(uuid.NewString(), uuid.NewString())
	errorID := uuid.NewString()
	occurredAt := time.Now()
	createError := errorLogCreate.NewCommand(errorID, "internal", "TOTAL_TEST", "", nil, []string{}, nil, "", &occurredAt)
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), "DELETE FROM events.outbox_event_bus WHERE event_id = $1", audit.Id())
		_, _ = pool.Exec(context.Background(), "DELETE FROM events.failed_events WHERE event_id = $1", audit.Id())
		_, _ = pool.Exec(context.Background(), "DELETE FROM audit.audit_events WHERE event_id = $1", audit.Id())
		_, _ = pool.Exec(context.Background(), "DELETE FROM audit.errors WHERE error_id = $1", errorID)
	})

	require.NoError(t, outbox.Save(ctx, []event.Event{audit}))
	require.NoError(t, consumer.Poll(ctx))
	require.NoError(t, bus.GracefulStop(ctx))
	for range 2 {
		require.NoError(t, commands.Dispatch(ctx, createError))
	}

	var auditExists, errorExists bool
	require.NoError(t, pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM audit.audit_events WHERE event_id = $1),
		EXISTS (SELECT 1 FROM audit.errors WHERE error_id = $2)`, audit.Id(), errorID).Scan(&auditExists, &errorExists))
	require.True(t, auditExists)
	require.True(t, errorExists)

	require.Eventually(t, func() bool {
		var auditMatches, errorsMatch bool
		err := pool.QueryRow(ctx, `SELECT
			(SELECT total FROM backoffice.totals WHERE table_name = 'audit_events' AND group_type = 'global' AND group_id = '')
				= (SELECT COUNT(*) FROM audit.audit_events),
			(SELECT total FROM backoffice.totals WHERE table_name = 'errors' AND group_type = 'global' AND group_id = '')
				= (SELECT COUNT(*) FROM audit.errors)`).Scan(&auditMatches, &errorsMatch)
		return err == nil && auditMatches && errorsMatch
	}, 5*time.Second, 25*time.Millisecond)
}
