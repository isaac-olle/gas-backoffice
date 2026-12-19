package persistance

import (
	"context"
	"fmt"

	pg "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresSubscriberErrorsRepository struct {
	postgres *pg.PostgresRepository[struct{}]
}

func NewPostgresSubscriberErrorsRepository(pool *pgxpool.Pool) *PostgresSubscriberErrorsRepository {
	return &PostgresSubscriberErrorsRepository{postgres: pg.NewPostgresRepository[struct{}](pool)}
}

func (r *PostgresSubscriberErrorsRepository) RecordFailure(
	ctx context.Context, eventID, subscriberID string, attempt int, cause error,
) error {
	if err := r.postgres.Save(ctx, `
		INSERT INTO events.subscriber_errors (event_id, subscriber_id, attempt, cause)
		VALUES ($1, $2, $3, $4)`, eventID, subscriberID, attempt, cause.Error()); err != nil {
		return fmt.Errorf("record subscriber error for event %s and subscriber %s: %w", eventID, subscriberID, err)
	}
	return nil
}
