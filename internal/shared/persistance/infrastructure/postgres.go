package infrastructure

import (
	"context"
	"errors"
	"fmt"

	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func (r *PostgresRepository[T]) querier(ctx context.Context) Querier {
	if tx, ok := TxFromContext(ctx); ok {
		return tx
	}
	return r.db
}

type PostgresRepository[T any] struct {
	db *pgxpool.Pool
}

func NewPostgresRepository[T any](db *pgxpool.Pool) *PostgresRepository[T] {
	return &PostgresRepository[T]{db: db}
}

func (r *PostgresRepository[T]) DB() *pgxpool.Pool { return r.db }

// Exec executes a statement through the pool or the transaction carried by ctx.
func (r *PostgresRepository[T]) Exec(ctx context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	return r.querier(ctx).Exec(ctx, query, args...)
}

// Query executes a query through the pool or the transaction carried by ctx.
func (r *PostgresRepository[T]) Query(ctx context.Context, query string, args ...any) (pgx.Rows, error) {
	return r.querier(ctx).Query(ctx, query, args...)
}

// QueryRow executes a row query through the pool or the transaction carried by ctx.
func (r *PostgresRepository[T]) QueryRow(ctx context.Context, query string, args ...any) pgx.Row {
	return r.querier(ctx).QueryRow(ctx, query, args...)
}

func (r *PostgresRepository[T]) Save(ctx context.Context, query string, args ...any) error {
	_, err := r.querier(ctx).Exec(ctx, query, args...)
	return err
}

// Insert expects an INSERT with ON CONFLICT (id) DO NOTHING.
func (r *PostgresRepository[T]) Insert(ctx context.Context, query string, args ...any) error {
	tag, err := r.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return persistance.ErrAlreadyExists
	}
	return nil
}

// InsertWithActiveParent expects a parent query that locks the active owner and an insert that selects from active_parent.
func (r *PostgresRepository[T]) InsertWithActiveParent(ctx context.Context, parentQuery, insertQuery string, args ...any) error {
	query := "WITH active_parent AS MATERIALIZED (" + parentQuery + "), inserted AS (" + insertQuery +
		" ON CONFLICT (id) DO NOTHING RETURNING 1) SELECT EXISTS (SELECT 1 FROM active_parent), EXISTS (SELECT 1 FROM inserted)"
	return r.InsertAssigned(ctx, query, args...)
}

// InsertAssigned consumes an atomic statement reporting whether the active parent
// existed and whether the new ID was inserted with its subscription assignment.
func (r *PostgresRepository[T]) InsertAssigned(ctx context.Context, query string, args ...any) error {
	var parentExists, inserted bool
	if err := r.QueryRow(ctx, query, args...).Scan(&parentExists, &inserted); err != nil {
		return SubscriptionNameError(err)
	}
	if !parentExists {
		return persistance.ErrParentUnavailable
	}
	if !inserted {
		return persistance.ErrAlreadyExists
	}
	return nil
}

// SaveWithResult behaves like Save but also returns the driver's CommandTag,
// so callers that need to inspect RowsAffected() (e.g. optimistic-concurrency
// upserts) can do so without the generic Save/Delete helpers having to change
// shape for every other repository.
func (r *PostgresRepository[T]) SaveWithResult(ctx context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	return r.querier(ctx).Exec(ctx, query, args...)
}

func (r *PostgresRepository[T]) Delete(ctx context.Context, query string, args ...any) error {
	_, err := r.querier(ctx).Exec(ctx, query, args...)
	return err
}

func (r *PostgresRepository[T]) SoftDelete(ctx context.Context, query string, args ...any) error {
	tag, err := r.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return persistance.ErrAlreadyDeleted
	}
	return nil
}

func (r *PostgresRepository[T]) Find(ctx context.Context, query string, fromRow func(pgx.Row) (T, error), args ...any) (T, error) {
	row := r.querier(ctx).QueryRow(ctx, query, args...)
	return fromRow(row)
}

func (r *PostgresRepository[T]) FindMany(ctx context.Context, query string, fromRow func(pgx.Row) (T, error), args ...any) ([]T, error) {
	rows, err := r.querier(ctx).Query(ctx, query, args...)
	if err != nil {
		var zero []T
		return zero, fmt.Errorf("error fetching rows: %w", err)
	}
	defer rows.Close()
	results := make([]T, 0)
	for rows.Next() {
		result, err := fromRow(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, result)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rows: %w", err)
	}
	return results, nil
}

func (r *PostgresRepository[T]) WithTx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	if err = fn(tx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("error committing transaction: %w", err)
	}
	return nil
}

// SubscriptionNameError maps the unique active-name indexes to a domain-neutral conflict.
func SubscriptionNameError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "clients_subscription_name_unique", "protected_resources_subscription_name_unique", "scopes_name_protected_resource_id_unique":
			return fmt.Errorf("%w: %w", persistance.ErrDuplicateName, err)
		}
	}
	return err
}
