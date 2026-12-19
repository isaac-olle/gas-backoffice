//go:build integration

package infrastructure_test

import (
	"context"
	"errors"
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/event_logs"
	handlers "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/event_logs/application/_event_handlers"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/event_logs/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	pg "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/isaac-olle/gas-backoffice/test/integrationtest"
	"github.com/stretchr/testify/require"
)

type failingAuditIncrement struct {
	event_logs.TotalsRepository
	err error
}

func (r failingAuditIncrement) Increment(context.Context, string, string) error { return r.err }

func TestIntegrationAuditHandlerRecordsAndCountsTheSameEventOnce(t *testing.T) {
	pool := integrationtest.Postgres(t)
	tx, err := pool.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback(context.Background()) })
	ctx := pg.ContextWithTx(t.Context(), tx)
	totals := pg.NewPostgresTotalsRepository(pg.NewTotalsRepository(pool), "events", "audit_events")
	rows := infrastructure.NewPostgresEventLogRepository(pool, totals)
	handler := handlers.NewRecordAuditEvent(rows, totals, pg.NewPostgresUnitOfWork(pool))
	evt := backoffice.NewSubscriptionMemberRemoved(ids.NewSubscriptionId().String(), ids.NewUserId().String())

	before, err := totals.Total(ctx, "global", "")
	require.NoError(t, err)
	for range 2 {
		require.NoError(t, handler.Handle(ctx, evt))
	}
	after, err := totals.Total(ctx, "global", "")
	require.NoError(t, err)
	require.Equal(t, before+1, after)
	var count int
	require.NoError(t, tx.QueryRow(ctx, "SELECT count(*) FROM events.audit_events WHERE event_id = $1", evt.Id()).Scan(&count))
	require.Equal(t, 1, count)
}

func TestIntegrationAuditHandlerRollsBackRowWhenIncrementFails(t *testing.T) {
	pool := integrationtest.Postgres(t)
	totals := pg.NewPostgresTotalsRepository(pg.NewTotalsRepository(pool), "events", "audit_events")
	rows := infrastructure.NewPostgresEventLogRepository(pool, totals)
	incrementErr := errors.New("audit total update failed")
	handler := handlers.NewRecordAuditEvent(rows, failingAuditIncrement{TotalsRepository: totals, err: incrementErr}, pg.NewPostgresUnitOfWork(pool))
	evt := backoffice.NewSubscriptionMemberRemoved(ids.NewSubscriptionId().String(), ids.NewUserId().String())
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), "DELETE FROM events.audit_events WHERE event_id = $1", evt.Id())
	})

	require.ErrorIs(t, handler.Handle(t.Context(), evt), incrementErr)
	var count int
	require.NoError(t, pool.QueryRow(t.Context(), "SELECT count(*) FROM events.audit_events WHERE event_id = $1", evt.Id()).Scan(&count))
	require.Zero(t, count)
}
