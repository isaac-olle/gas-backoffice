package infrastructure

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	event2 "github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	persistance "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository persists domain events into the events.outbox_event_bus table and
// exposes them for the poller to consume.
type Repository struct {
	postgres *persistance.PostgresRepository[event2.Event]
}

func NewOutboxRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{
		postgres: persistance.NewPostgresRepository[event2.Event](pool),
	}
}

// Save inserts domain events into the outbox.
// Participates in the ambient transaction from ctx if present.
// The author is extracted from ctx if available.
func (r *Repository) Save(ctx context.Context, events []event2.Event) error {
	var authorId, authorRole *string
	if author, ok := vo.AuthorFromContext(ctx); ok {
		p := author.ToPrimitives()
		authorId = &p.Id
		authorRole = &p.Role
	}

	for _, evt := range events {
		p := evt.Primitives()
		payload, err := json.Marshal(p)
		if err != nil {
			return fmt.Errorf("marshal event payload: %w", err)
		}
		if err = r.postgres.Save(ctx,
			`INSERT INTO events.outbox_event_bus (event_id, event_name, aggregate_id, payload, occurred_at, author_id, author_role)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			p.ID, p.Type, p.AggregateID, payload, p.OccurredOn, authorId, authorRole,
		); err != nil {
			return fmt.Errorf("insert outbox event %s: %w", p.ID, err)
		}
	}
	return nil
}

func (r *Repository) ConsumeNext(ctx context.Context, consume func(context.Context, event2.Primitives, json.RawMessage) error) (bool, error) {
	tx, err := r.postgres.DB().Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("begin outbox transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	var metadata event2.Primitives
	var payload json.RawMessage
	err = tx.QueryRow(ctx,
		`SELECT event_id, event_name, aggregate_id, payload, occurred_at, COALESCE(author_id, ''), COALESCE(author_role, '')
		 FROM events.outbox_event_bus
		 ORDER BY inserted_at, event_id
		 LIMIT 1
		 FOR UPDATE SKIP LOCKED`,
	).Scan(&metadata.ID, &metadata.Type, &metadata.AggregateID, &payload, &metadata.OccurredOn, &metadata.AuthorId, &metadata.AuthorRole)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("query outbox: %w", err)
	}

	if err = consume(persistance.ContextWithTx(ctx, tx), metadata, payload); err != nil {
		return false, err
	}
	if _, err = tx.Exec(ctx, "DELETE FROM events.outbox_event_bus WHERE event_id = $1", metadata.ID); err != nil {
		return false, fmt.Errorf("remove consumed outbox event: %w", err)
	}
	if err = tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("commit outbox transaction: %w", err)
	}
	return true, nil
}
