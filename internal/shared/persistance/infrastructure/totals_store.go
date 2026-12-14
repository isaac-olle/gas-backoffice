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
	err := s.db.QueryRow(ctx, `SELECT total FROM backoffice.totals WHERE table_name = $1 AND group_type = 'global' AND group_id = ''`, table).Scan(&total)
	return total, err
}

func (s *TotalsStore) ByGroups(ctx context.Context, table, groupType string, groupIDs []string) (int64, error) {
	if len(groupIDs) == 0 {
		return 0, nil
	}
	var total int64
	err := s.db.QueryRow(ctx, `SELECT COALESCE(SUM(total), 0)::bigint FROM backoffice.totals
		WHERE table_name = $1 AND group_type = $2 AND group_id = ANY($3)`, table, groupType, groupIDs).Scan(&total)
	return total, err
}

// SyncMember compares the persisted row with the most recent projected state.
// The lock serializes reconciliation for the same record. Reading the current
// row makes repeats, out-of-order events and backfill overlap safe.
func (s *TotalsStore) SyncMember(ctx context.Context, table, aggregateID string) error {
	if _, ok := TxFromContext(ctx); !ok {
		return fmt.Errorf("refresh %s total: missing outbox transaction", table)
	}
	groupType, column, global, err := totalSource(table)
	if err != nil {
		return err
	}
	if _, err := s.db.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, "backoffice.totals/"+table+"/"+aggregateID); err != nil {
		return err
	}
	var oldGroup, newGroup string
	oldErr := s.db.QueryRow(ctx, `SELECT group_id FROM backoffice.totals_members WHERE table_name=$1 AND aggregate_id=$2`,
		table, aggregateID).Scan(&oldGroup)
	newErr := s.db.QueryRow(ctx, `SELECT `+column+` FROM backoffice.`+table+` WHERE id=$1 AND deleted_at IS NULL`,
		aggregateID).Scan(&newGroup)
	for _, lookupErr := range []error{oldErr, newErr} {
		if lookupErr != nil && !errors.Is(lookupErr, pgx.ErrNoRows) {
			return lookupErr
		}
	}
	wasActive, isActive := oldErr == nil, newErr == nil
	if wasActive == isActive && oldGroup == newGroup {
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
	if groupType != "" {
		if err := s.adjustGroups(ctx, table, groupType, oldGroup, newGroup, wasActive, isActive); err != nil {
			return err
		}
	}
	if !isActive {
		_, err = s.db.Exec(ctx, `DELETE FROM backoffice.totals_members WHERE table_name=$1 AND aggregate_id=$2`, table, aggregateID)
		return err
	}
	_, err = s.db.Exec(ctx, `INSERT INTO backoffice.totals_members (table_name, aggregate_id, group_id) VALUES ($1,$2,$3)
		ON CONFLICT (table_name, aggregate_id) DO UPDATE SET group_id = excluded.group_id`, table, aggregateID, newGroup)
	return err
}

func totalSource(table string) (groupType, column string, global bool, err error) {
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

func (s *TotalsStore) adjustGroups(ctx context.Context, table, groupType, oldGroup, newGroup string, wasActive, isActive bool) error {
	if isActive && wasActive && newGroup < oldGroup {
		if err := s.adjust(ctx, table, groupType, newGroup, 1); err != nil {
			return err
		}
		return s.adjust(ctx, table, groupType, oldGroup, -1)
	}
	if wasActive {
		if err := s.adjust(ctx, table, groupType, oldGroup, -1); err != nil {
			return err
		}
	}
	if isActive {
		return s.adjust(ctx, table, groupType, newGroup, 1)
	}
	return nil
}

func (s *TotalsStore) adjust(ctx context.Context, table, groupType, groupID string, delta int) error {
	if delta < 0 || groupType == "global" {
		tag, err := s.db.Exec(ctx, `UPDATE backoffice.totals SET total = total + $4
			WHERE table_name=$1 AND group_type=$2 AND group_id=$3`, table, groupType, groupID, delta)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("missing counter for %s/%s/%s", table, groupType, groupID)
		}
		return nil
	}
	_, err := s.db.Exec(ctx, `INSERT INTO backoffice.totals (table_name, group_type, group_id, total)
		VALUES ($1,$2,$3,$4)
		ON CONFLICT (table_name, group_type, group_id) DO UPDATE SET total = totals.total + excluded.total`,
		table, groupType, groupID, delta)
	return err
}
