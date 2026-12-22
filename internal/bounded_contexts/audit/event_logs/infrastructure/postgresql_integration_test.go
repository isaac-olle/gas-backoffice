//go:build integration

package infrastructure_test

import (
	"context"
	"encoding/json"
	totalsInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals/infrastructure"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/event_logs"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/event_logs/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	pginfra "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/isaac-olle/gas-backoffice/test/integrationtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Verify that records written by the existing audit subscriber's repository
// can be read through the backoffice projection, including nullable authors.
func TestIntegrationPostgresEventLogRepository(t *testing.T) {
	pool := integrationtest.Postgres(t)
	tx, err := pool.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback(context.Background()) })
	ctx := pginfra.ContextWithTx(t.Context(), tx)
	totals := totalsInfra.NewPostgresTotalsRepository(totalsInfra.NewTotalsRepository(pool), "audit", "audit_events")
	repo := infrastructure.NewPostgresEventLogRepository(pool, totals)
	author, role := "integration-author", "system_administrator"
	older := event_logs.EventLog{
		EventId: uuid.NewString(), EventType: "integration.created", AggregateId: uuid.NewString(),
		AggregateType: "integration", AuthorId: &author, AuthorRole: &role,
		Payload:    []byte(`{"component":"integration"}`),
		OccurredAt: time.Date(2200, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	newer := older
	newer.EventId = uuid.NewString()
	newer.AuthorId, newer.AuthorRole = nil, nil
	newer.OccurredAt = older.OccurredAt.Add(time.Second)
	inserted, err := repo.Save(ctx, older)
	require.NoError(t, err)
	require.True(t, inserted)
	inserted, err = repo.Save(ctx, older)
	require.NoError(t, err)
	require.False(t, inserted)
	inserted, err = repo.Save(ctx, newer)
	require.NoError(t, err)
	require.True(t, inserted)
	page, err := repo.List(ctx, criteria.PageRequest{Limit: 1})
	logs := page.Items
	require.NoError(t, err)
	require.Len(t, logs, 2)
	assert.Equal(t, newer.EventId, logs[0].EventId)
	assert.Nil(t, logs[0].AuthorId)
	assert.Nil(t, logs[0].AuthorRole)
	assert.Equal(t, older.EventId, logs[1].EventId)
	assert.Equal(t, older.EventType, logs[1].EventType)
	assert.Equal(t, older.AggregateId, logs[1].AggregateId)
	assert.Equal(t, older.AggregateType, logs[1].AggregateType)
	assert.Equal(t, &author, logs[1].AuthorId)
	assert.Equal(t, &role, logs[1].AuthorRole)
	assert.True(t, older.OccurredAt.Equal(logs[1].OccurredAt))
	assert.False(t, logs[1].RecordedAt.IsZero())
	assert.JSONEq(t, string(older.Payload), string(logs[1].Payload))
	body, err := json.Marshal(logs[1])
	require.NoError(t, err)
	var response map[string]any
	require.NoError(t, json.Unmarshal(body, &response))
	assert.Equal(t, map[string]any{"component": "integration"}, response["payload"])
	assert.Equal(t, older.EventId, response["event_id"])
	next, err := repo.List(ctx, criteria.PageRequest{Limit: 1, After: &criteria.PageKey{Value: logs[0].OccurredAt.Format(time.RFC3339Nano), ID: logs[0].EventId}})
	require.NoError(t, err)
	require.NotEmpty(t, next.Items)
	assert.Equal(t, older.EventId, next.Items[0].EventId)
}
