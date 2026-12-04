package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	pg "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresFailedEventsRepository struct {
	postgres *pg.PostgresRepository[event.Primitives]
}

func NewPostgresFailedEventsRepository(pool *pgxpool.Pool) *PostgresFailedEventsRepository {
	return &PostgresFailedEventsRepository{postgres: pg.NewPostgresRepository[event.Primitives](pool)}
}

func (r *PostgresFailedEventsRepository) RecordFailure(ctx context.Context, metadata event.Primitives, payload json.RawMessage, cause error) error {
	err := r.postgres.Save(ctx, `
		INSERT INTO events.failed_events (event_id, event_name, aggregate_id, payload, author_id, author_role, occurred_at, error_message)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), NULLIF($6, ''), $7, $8)
		ON CONFLICT (event_id) DO UPDATE SET
			error_message = EXCLUDED.error_message,
			failed_at = EXCLUDED.failed_at`,
		metadata.ID, metadata.Type, metadata.AggregateID, payload, metadata.AuthorId, metadata.AuthorRole, metadata.OccurredOn, cause.Error())
	if err != nil {
		return fmt.Errorf("record failed event %s: %w", metadata.ID, err)
	}
	return nil
}
