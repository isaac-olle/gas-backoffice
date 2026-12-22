//go:build integration

package infrastructure_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals/infrastructure"
	pg "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/isaac-olle/gas-backoffice/test/integrationtest"
	"github.com/stretchr/testify/require"
)

func TestIntegrationTotalsApplyDecrementBeforeIncrement(t *testing.T) {
	pool := integrationtest.Postgres(t)
	tx, err := pool.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback(context.Background()) })
	ctx := pg.ContextWithTx(t.Context(), tx)
	repo := infrastructure.NewTotalsRepository(pool)
	table := "integration_" + uuid.NewString()

	_, err = tx.Exec(ctx, `INSERT INTO backoffice.totals (table_name, group_type, group_id, total)
		VALUES ($1, 'global', '', 0), ($1, 'subscription', 'existing', 0)`, table)
	require.NoError(t, err)

	for _, group := range []struct{ kind, id string }{
		{"global", ""}, {"subscription", "existing"}, {"subscription", "new"},
	} {
		require.NoError(t, repo.Decrement(ctx, table, group.kind, group.id))
		total, err := repo.Total(ctx, table, group.kind, group.id)
		require.NoError(t, err)
		require.EqualValues(t, -1, total)
		require.NoError(t, repo.Increment(ctx, table, group.kind, group.id))
		total, err = repo.Total(ctx, table, group.kind, group.id)
		require.NoError(t, err)
		require.Zero(t, total)
	}
}
