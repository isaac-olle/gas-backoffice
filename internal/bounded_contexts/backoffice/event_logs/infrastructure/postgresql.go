package infrastructure

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/event_logs"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresEventLogRepository struct {
	postgres *infrastructure.PostgresRepository[event_logs.EventLog]
	totals   *infrastructure.TotalsStore
}

func NewPostgresEventLogRepository(pool *pgxpool.Pool, totals *infrastructure.TotalsStore) *PostgresEventLogRepository {
	return &PostgresEventLogRepository{postgres: infrastructure.NewPostgresRepository[event_logs.EventLog](pool), totals: totals}
}

func (r *PostgresEventLogRepository) Page(ctx context.Context, page criteria.PageRequest) (criteria.Page[event_logs.EventLog], error) {
	var result criteria.Page[event_logs.EventLog]
	query, args, err := infrastructure.AppendLogPage(`SELECT event_id::text AS event_id_text, event_type, aggregate_id, aggregate_type,
		author_id, author_role, payload, occurred_at, recorded_at FROM events.audit_events WHERE TRUE`, "event_id", page)
	if err != nil {
		return result, err
	}
	result.Items, err = r.postgres.FindMany(ctx, query, func(row pgx.Row) (event_logs.EventLog, error) {
		var record event_logs.EventLog
		err := row.Scan(&record.EventId, &record.EventType, &record.AggregateId, &record.AggregateType,
			&record.AuthorId, &record.AuthorRole, &record.Payload, &record.OccurredAt, &record.RecordedAt)
		return record, err
	}, args...)
	if err != nil {
		return result, err
	}
	result.Total, err = r.totals.Global(ctx, "audit_events")
	return result, err
}
