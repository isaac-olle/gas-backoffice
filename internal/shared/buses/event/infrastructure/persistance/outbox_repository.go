package persistance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	pg "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository stores outgoing events until they are pulled for delivery.
type Repository struct {
	postgres *pg.PostgresRepository[event.Event]
	builders *event.BuilderRegistry
}

func NewOutboxRepository(pool *pgxpool.Pool, builders *event.BuilderRegistry) *Repository {
	return &Repository{
		postgres: pg.NewPostgresRepository[event.Event](pool),
		builders: builders,
	}
}

// Save inserts domain events into the outbox within the ambient transaction, if any.
func (r *Repository) Save(ctx context.Context, events []event.Event) error {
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

// Pull atomically removes and returns the oldest available event.
func (r *Repository) Pull(ctx context.Context) (*event.OutboxMessage, error) {
	var primitives event.Primitives
	err := r.postgres.QueryRow(ctx,
		`DELETE FROM events.outbox_event_bus
		 WHERE event_id = (
		     SELECT event_id FROM events.outbox_event_bus
		     ORDER BY inserted_at, event_id
		     LIMIT 1 FOR UPDATE SKIP LOCKED
		 )
		 RETURNING payload, COALESCE(author_id, ''), COALESCE(author_role, '')`,
	).Scan(&primitives, &primitives.AuthorId, &primitives.AuthorRole)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	var scanErr pgx.ScanArgError
	if errors.As(err, &scanErr) && scanErr.ColumnIndex == 0 {
		return nil, fmt.Errorf("%w: %v", event.ErrCorruptEvent, err)
	}
	if err != nil {
		return nil, fmt.Errorf("pull outbox event: %w", err)
	}
	if primitives.ID == "" {
		return nil, fmt.Errorf("%w: payload has no event ID", event.ErrCorruptEvent)
	}
	return r.buildMessage(&primitives)
}

func (r *Repository) buildMessage(primitives *event.Primitives) (message *event.OutboxMessage, err error) {
	defer func() {
		if value := recover(); value != nil {
			message = nil
			err = fmt.Errorf("%w: builder panicked: %v", event.ErrCorruptEvent, value)
		}
	}()
	evt, err := r.builders.Build(primitives)
	if err != nil {
		return nil, fmt.Errorf("%w %s: %w", event.ErrCorruptEvent, primitives.ID, err)
	}
	if evt == nil {
		return nil, fmt.Errorf("%w %s: builder returned no event", event.ErrCorruptEvent, primitives.ID)
	}
	message = &event.OutboxMessage{Event: evt}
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
	// The outbox persists only the author's ID and role, not AdminId.
	message.Author = &vo.UserAuthor{Id: authorID, Role: role}
	return message, nil
}
