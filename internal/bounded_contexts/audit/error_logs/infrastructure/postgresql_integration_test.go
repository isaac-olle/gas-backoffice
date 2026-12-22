//go:build integration

package infrastructure_test

import (
	"context"
	totalsInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals/infrastructure"
	"testing"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/error_logs"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/error_logs/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	pginfra "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/isaac-olle/gas-backoffice/test/integrationtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegrationPostgresErrorLogRepository(t *testing.T) {
	t.Parallel()
	pool := integrationtest.Postgres(t)
	tx, err := pool.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback(context.Background()) })
	ctx := pginfra.ContextWithTx(t.Context(), tx)
	totals := totalsInfra.NewPostgresTotalsRepository(totalsInfra.NewTotalsRepository(pool), "audit", "errors")
	repo := infrastructure.NewPostgresErrorLogRepository(pool, totals)
	log := error_logs.ErrorLog{
		AuthorId: "integration-author", AuthorRole: "subscription_user",
		ErrorId: "integration-" + time.Now().UTC().Format("20060102150405.000000000"),
		Type:    "bad_request", Code: "INTEGRATION_TEST", Description: "repository round trip",
		Details: map[string]any{"component": "integration"}, Cause: []string{"root cause"},
		StackTrace: []string{"frame"}, RequestId: "integration-request", OccurredAt: ptr(time.Now().UTC()),
	}
	inserted, err := repo.Save(ctx, log)
	require.NoError(t, err)
	require.True(t, inserted)
	inserted, err = repo.Save(ctx, log)
	require.NoError(t, err)
	require.False(t, inserted)

	page, err := repo.List(ctx, criteria.PageRequest{Limit: 100})
	latest := page.Items
	require.NoError(t, err)
	var persisted *error_logs.ErrorLog
	for i := range latest {
		if latest[i].ErrorId == log.ErrorId {
			persisted = &latest[i]
			break
		}
	}
	require.NotNil(t, persisted)
	assert.Equal(t, log.Code, persisted.Code)
	assert.Equal(t, log.Cause, persisted.Cause)
	assert.Equal(t, []any{"frame"}, persisted.StackTrace)
	assert.Equal(t, log.RequestId, persisted.RequestId)
	assert.Equal(t, log.AuthorId, persisted.AuthorId)
	assert.Equal(t, log.AuthorRole, persisted.AuthorRole)
	assert.Equal(t, "integration", persisted.Details["component"])
}

func ptr[T any](value T) *T { return &value }
