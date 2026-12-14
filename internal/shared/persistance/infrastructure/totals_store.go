package infrastructure

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TotalsStore persists the backoffice count projections.
type TotalsStore struct {
	db *PostgresRepository[struct{}]
}

func NewTotalsStore(pool *pgxpool.Pool) *TotalsStore {
	return &TotalsStore{db: NewPostgresRepository[struct{}](pool)}
}

func (s *TotalsStore) Global(ctx context.Context, table string) (int64, error) {
	var total int64
	err := s.db.QueryRow(ctx, `SELECT total FROM backoffice.totals WHERE table_name = $1 AND scope_type = 'global' AND scope_id = ''`, table).Scan(&total)
	return total, err
}

func (s *TotalsStore) Scoped(ctx context.Context, table, scope string, ids []string) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	var total int64
	err := s.db.QueryRow(ctx, `SELECT COALESCE(SUM(total), 0)::bigint FROM backoffice.totals
		WHERE table_name = $1 AND scope_type = $2 AND scope_id = ANY($3)`, table, scope, ids).Scan(&total)
	return total, err
}

// SyncMember compares the persisted row with the most recent projected state.
// Reading the current row makes older events, cascades and the backfill overlap safe.
func (s *TotalsStore) SyncMember(ctx context.Context, table, eventID, aggregateID string) error {
	if _, ok := TxFromContext(ctx); !ok {
		return fmt.Errorf("refresh %s total: missing outbox transaction", table)
	}
	scopeType, column, global, err := totalSource(table)
	if err != nil {
		return err
	}
	tag, err := s.db.Exec(ctx, `INSERT INTO backoffice.totals_processed_events (event_id)
		VALUES ($1::text::uuid) ON CONFLICT DO NOTHING`, eventID)
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}
	if _, err := s.db.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, "backoffice.totals/"+table+"/"+aggregateID); err != nil {
		return err
	}
	var oldScope, newScope string
	oldErr := s.db.QueryRow(ctx, `SELECT scope_id FROM backoffice.totals_members WHERE table_name=$1 AND aggregate_id=$2`,
		table, aggregateID).Scan(&oldScope)
	newErr := s.db.QueryRow(ctx, `SELECT `+column+` FROM backoffice.`+table+` WHERE id=$1 AND deleted_at IS NULL`,
		aggregateID).Scan(&newScope)
	for _, lookupErr := range []error{oldErr, newErr} {
		if lookupErr != nil && !errors.Is(lookupErr, pgx.ErrNoRows) {
			return lookupErr
		}
	}
	wasActive, isActive := oldErr == nil, newErr == nil
	if wasActive == isActive && oldScope == newScope {
		return nil
	}
	if global && wasActive != isActive {
		delta := -1
		if isActive {
			delta = 1
		}
		if err := s.adjust(ctx, table, "global", "", delta); err != nil {
			return err
		}
	}
	if scopeType != "" {
		if err := s.adjustScopes(ctx, table, scopeType, oldScope, newScope, wasActive, isActive); err != nil {
			return err
		}
	}
	if !isActive {
		_, err = s.db.Exec(ctx, `DELETE FROM backoffice.totals_members WHERE table_name=$1 AND aggregate_id=$2`, table, aggregateID)
		return err
	}
	_, err = s.db.Exec(ctx, `INSERT INTO backoffice.totals_members (table_name, aggregate_id, scope_id) VALUES ($1,$2,$3)
		ON CONFLICT (table_name, aggregate_id) DO UPDATE SET scope_id = excluded.scope_id`, table, aggregateID, newScope)
	return err
}

func totalSource(table string) (scopeType, column string, global bool, err error) {
	switch table {
	case "clients", "protected_resources":
		return "subscription", "subscription_id", true, nil
	case "users":
		return "author", "author_id", false, nil
	case "subscriptions":
		return "", "''", true, nil
	default:
		return "", "", false, fmt.Errorf("unsupported totals source %q", table)
	}
}

func (s *TotalsStore) adjustScopes(ctx context.Context, table, scopeType, oldScope, newScope string, wasActive, isActive bool) error {
	if isActive && wasActive && newScope < oldScope {
		if err := s.adjust(ctx, table, scopeType, newScope, 1); err != nil {
			return err
		}
		return s.adjust(ctx, table, scopeType, oldScope, -1)
	}
	if wasActive {
		if err := s.adjust(ctx, table, scopeType, oldScope, -1); err != nil {
			return err
		}
	}
	if isActive {
		return s.adjust(ctx, table, scopeType, newScope, 1)
	}
	return nil
}

func (s *TotalsStore) adjust(ctx context.Context, table, scopeType, scopeID string, delta int) error {
	if delta < 0 || scopeType == "global" {
		tag, err := s.db.Exec(ctx, `UPDATE backoffice.totals SET total = total + $4
			WHERE table_name=$1 AND scope_type=$2 AND scope_id=$3`, table, scopeType, scopeID, delta)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("missing counter for %s/%s/%s", table, scopeType, scopeID)
		}
		return nil
	}
	_, err := s.db.Exec(ctx, `INSERT INTO backoffice.totals (table_name, scope_type, scope_id, total)
		VALUES ($1,$2,$3,$4)
		ON CONFLICT (table_name, scope_type, scope_id) DO UPDATE SET total = totals.total + excluded.total`,
		table, scopeType, scopeID, delta)
	return err
}
