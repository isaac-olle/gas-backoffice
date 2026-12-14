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

	owner, firstScope, secondScope := uuid.NewString(), uuid.NewString(), uuid.NewString()
	first, second := uuid.NewString(), uuid.NewString()
	if first > second {
		first, second = second, first
	}
	_, err = tx.Exec(ctx, "INSERT INTO backoffice.users (id, name) VALUES ($1, 'Owner')", owner)
	require.NoError(t, err)
	_, err = tx.Exec(ctx, "INSERT INTO backoffice.subscriptions (id, name, owner_id) VALUES ($1, 'First', $3), ($2, 'Second', $3)",
		firstScope, secondScope, owner)
	require.NoError(t, err)
	_, err = tx.Exec(ctx, "INSERT INTO backoffice.clients (id, name, subscription_id) VALUES ($1, 'Same', $3), ($2, 'Same', $4)",
		first, second, firstScope, secondScope)
	require.NoError(t, err)

	totals := infrastructure.NewPostgresTotalsRepository(pg.NewTotalsStore(pool))
	created := handlers.NewIncrementClientTotalsOnClientCreated(totals)
	deleted := handlers.NewDecrementClientTotalsOnClientDeleted(totals)
	firstCreated := backoffice.NewClientCreated(first, "Same", firstScope)
	secondCreated := backoffice.NewClientCreated(second, "Same", secondScope)
	require.NoError(t, created.Handle(ctx, firstCreated))
	require.NoError(t, created.Handle(ctx, firstCreated))
	require.NoError(t, created.Handle(ctx, secondCreated))

	checkTotal := func(expected int64, scopes ...string) {
		t.Helper()
		total, err := totals.Scoped(ctx, scopes)
		require.NoError(t, err)
		require.Equal(t, expected, total)
	}
	checkTotal(1, firstScope, firstScope)
	checkTotal(2, firstScope, secondScope)
	checkTotal(0, uuid.NewString())

	clientRepo := infrastructure.NewPostgresClientRepository(pool)
	filter := criteria.Criteria{
		Filters: []criteria.Filter{{Field: "subscription_id", Operator: criteria.AnyOf, Value: []string{firstScope, secondScope}}},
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
	require.NoError(t, deleted.Handle(ctx, backoffice.NewClientDeleted(first, firstScope)))
	require.NoError(t, created.Handle(ctx, backoffice.NewClientCreated(first, "Same", firstScope)))
	checkTotal(0, firstScope)
	checkTotal(1, firstScope, secondScope)
}
