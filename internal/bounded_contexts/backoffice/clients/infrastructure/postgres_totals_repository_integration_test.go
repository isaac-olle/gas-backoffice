//go:build integration

package infrastructure_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	handlers "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/application/_event_handlers"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	pg "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/isaac-olle/gas-backoffice/test/integrationtest"
	"github.com/stretchr/testify/require"
)

func TestIntegrationClientTotalsAndPagination(t *testing.T) {
	t.Parallel()

	pool := integrationtest.Postgres(t)
	ctx := t.Context()
	tx, err := pool.Begin(ctx)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback(context.Background()) })
	ctx = pg.ContextWithTx(ctx, tx)

	owner, firstSubscription, secondSubscription := uuid.NewString(), uuid.NewString(), uuid.NewString()
	first, second := uuid.NewString(), uuid.NewString()
	if first > second {
		first, second = second, first
	}
	_, err = tx.Exec(ctx, "INSERT INTO backoffice.users (id, name) VALUES ($1, 'Owner')", owner)
	require.NoError(t, err)
	_, err = tx.Exec(ctx, "INSERT INTO backoffice.subscriptions (id, name, owner_id) VALUES ($1, 'First', $3), ($2, 'Second', $3)",
		firstSubscription, secondSubscription, owner)
	require.NoError(t, err)
	_, err = tx.Exec(ctx, "INSERT INTO backoffice.clients (id, name, subscription_id) VALUES ($1, 'Same', $3), ($2, 'Same', $4)",
		first, second, firstSubscription, secondSubscription)
	require.NoError(t, err)

	totals := infrastructure.NewPostgresTotalsRepository(pg.NewTotalsStore(pool))
	created := handlers.NewIncrementClientTotalsOnClientCreated(totals)
	deleted := handlers.NewDecrementClientTotalsOnClientDeleted(totals)
	firstCreated := backoffice.NewClientCreated(first, "Same", firstSubscription)
	secondCreated := backoffice.NewClientCreated(second, "Same", secondSubscription)
	require.NoError(t, created.Handle(ctx, firstCreated))
	require.NoError(t, created.Handle(ctx, firstCreated))
	require.NoError(t, created.Handle(ctx, secondCreated))

	checkTotal := func(expected int64, subscriptionIDs ...string) {
		t.Helper()
		total, err := totals.BySubscriptions(ctx, subscriptionIDs)
		require.NoError(t, err)
		require.Equal(t, expected, total)
	}
	checkTotal(1, firstSubscription, firstSubscription)
	checkTotal(2, firstSubscription, secondSubscription)
	checkTotal(0, uuid.NewString())

	clientRepo := infrastructure.NewPostgresClientRepository(pool)
	filter := criteria.Criteria{
		Filters: []criteria.Filter{{Field: "subscription_id", Operator: criteria.AnyOf, Value: []string{firstSubscription, secondSubscription}}},
		Page:    &criteria.PageRequest{Limit: 1},
	}
	rows, err := clientRepo.Matching(ctx, filter)
	require.NoError(t, err)
	require.Len(t, rows, 2)
	require.Equal(t, first, rows[0].ToPrimitives().Id)
	filter.Page.After = &criteria.PageKey{Value: "Same", ID: first}
	rows, err = clientRepo.Matching(ctx, filter)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, second, rows[0].ToPrimitives().Id)

	firstID, err := ids.NewClientIdFromString(first)
	require.NoError(t, err)
	require.NoError(t, clientRepo.SoftDelete(ctx, firstID))
	firstDeleted := backoffice.NewClientDeleted(first, firstSubscription)
	require.NoError(t, deleted.Handle(ctx, firstDeleted))
	require.NoError(t, deleted.Handle(ctx, firstDeleted))
	require.NoError(t, created.Handle(ctx, firstCreated))
	checkTotal(0, firstSubscription)
	checkTotal(1, firstSubscription, secondSubscription)
}
