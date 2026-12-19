package persistance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	pg "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresFailedEventsRepository struct {
	postgres *pg.PostgresRepository[event.Primitives]
	builders *event.BuilderRegistry
}

func NewPostgresFailedEventsRepository(pool *pgxpool.Pool, builders *event.BuilderRegistry) *PostgresFailedEventsRepository {
	return &PostgresFailedEventsRepository{postgres: pg.NewPostgresRepository[event.Primitives](pool), builders: builders}
}

func (r *PostgresFailedEventsRepository) RecordFailure(ctx context.Context, evt event.Event, subscriberID string, cause error) error {
	p := evt.Primitives()
	payload, err := json.Marshal(p)
	if err != nil {
		return fmt.Errorf("marshal failed event %s: %w", p.ID, err)
	}
	err = r.postgres.Save(ctx, `
		INSERT INTO events.failed_events (event_id, subscriber_id, event_name, aggregate_id, payload, author_id, author_role, occurred_at, error_message)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), NULLIF($7, ''), $8, $9)
		ON CONFLICT (event_id, subscriber_id) DO UPDATE SET
			error_message = events.failed_events.error_message || E'\n' || EXCLUDED.error_message,
			failed_at = clock_timestamp()`,
		p.ID, subscriberID, p.Type, p.AggregateID, payload, p.AuthorId, p.AuthorRole, p.OccurredOn,
		cause.Error())
	if err != nil {
		return fmt.Errorf("record failed event %s: %w", p.ID, err)
	}
	return nil
}

func (r *PostgresFailedEventsRepository) ReplayCutoff(ctx context.Context) (time.Time, error) {
	var cutoff time.Time
	err := r.postgres.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&cutoff)
	return cutoff, err
}

func (r *PostgresFailedEventsRepository) Pull(ctx context.Context, before time.Time) (*event.FailedEvent, error) {
	var primitives event.Primitives
	var subscriberID string
	err := r.postgres.QueryRow(ctx, `
		DELETE FROM events.failed_events
		WHERE (event_id, subscriber_id) = (
			SELECT event_id, subscriber_id FROM events.failed_events
			WHERE failed_at < $1
			ORDER BY failed_at, event_id, subscriber_id
			LIMIT 1 FOR UPDATE SKIP LOCKED
		)
		RETURNING payload, subscriber_id, COALESCE(author_id, ''), COALESCE(author_role, '')`,
		before,
	).Scan(&primitives, &subscriberID, &primitives.AuthorId, &primitives.AuthorRole)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	var scanErr pgx.ScanArgError
	if errors.As(err, &scanErr) && scanErr.ColumnIndex == 0 {
		return nil, fmt.Errorf("%w: %v", event.ErrCorruptEvent, err)
	}
	if err != nil {
		return nil, fmt.Errorf("pull failed event delivery: %w", err)
	}
	if primitives.ID == "" {
		return nil, fmt.Errorf("%w: failed event payload has no event ID", event.ErrCorruptEvent)
	}
	evt, err := r.builders.Build(&primitives)
	if err != nil {
		return nil, fmt.Errorf("%w %s: %w", event.ErrCorruptEvent, primitives.ID, err)
	}
	if evt == nil {
		return nil, fmt.Errorf("%w %s: builder returned no event", event.ErrCorruptEvent, primitives.ID)
	}
	message := &event.FailedEvent{Event: evt, SubscriberID: subscriberID}
	if primitives.AuthorId == "" {
		return message, nil
	}
	role, err := vo.NewRole(primitives.AuthorRole)
	if err != nil {
		return nil, fmt.Errorf("%w %s: invalid author role: %w", event.ErrCorruptEvent, primitives.ID, err)
	}
	authorID, err := ids.NewUserIdFromString(primitives.AuthorId)
	if err != nil {
		return nil, fmt.Errorf("%w %s: invalid author ID: %w", event.ErrCorruptEvent, primitives.ID, err)
	}
	message.Author = &vo.UserAuthor{Id: authorID, Role: role}
	return message, nil
}
