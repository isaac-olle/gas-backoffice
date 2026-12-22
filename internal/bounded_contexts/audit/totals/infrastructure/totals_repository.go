package infrastructure

import (
	"context"
	"errors"
	"fmt"

	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
	pg "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TotalsRepository reads and adjusts counters in backoffice.totals.
type TotalsRepository struct {
	db *pg.PostgresRepository[struct{}]
}

func NewTotalsRepository(pool *pgxpool.Pool) *TotalsRepository {
	return &TotalsRepository{db: pg.NewPostgresRepository[struct{}](pool)}
}

func (r *TotalsRepository) Total(ctx context.Context, table, groupType, groupID string) (int64, error) {
	var total int64
	err := r.db.QueryRow(ctx, `SELECT total FROM backoffice.totals
		WHERE table_name = $1 AND group_type = $2 AND group_id = $3`, table, groupType, groupID).Scan(&total)
	if groupType != "global" && errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, fmt.Errorf("%w: %s: %w", persistance.ErrTotalNotFound, table, err)
	}
	return total, err
}

func (r *TotalsRepository) ByGroups(ctx context.Context, table, groupType string, groupIDs []string) (int64, error) {
	if len(groupIDs) == 0 {
		return 0, nil
	}
	var total int64
	err := r.db.QueryRow(ctx, `SELECT COALESCE(SUM(total), 0)::bigint FROM backoffice.totals
		WHERE table_name = $1 AND group_type = $2 AND group_id = ANY($3)`, table, groupType, groupIDs).Scan(&total)
	return total, err
}

func (r *TotalsRepository) Increment(ctx context.Context, table, groupType, groupID string) error {
	if groupType == "global" {
		tag, err := r.db.Exec(ctx, `UPDATE backoffice.totals SET total = total + 1
			WHERE table_name = $1 AND group_type = $2 AND group_id = $3`, table, groupType, groupID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("missing global counter for %s", table)
		}
		return nil
	}
	_, err := r.db.Exec(ctx, `INSERT INTO backoffice.totals (table_name, group_type, group_id, total)
		VALUES ($1, $2, $3, 1)
		ON CONFLICT (table_name, group_type, group_id) DO UPDATE SET total = totals.total + 1`, table, groupType, groupID)
	return err
}

func (r *TotalsRepository) Decrement(ctx context.Context, table, groupType, groupID string) error {
	if groupType == "global" {
		tag, err := r.db.Exec(ctx, `UPDATE backoffice.totals SET total = total - 1
			WHERE table_name = $1 AND group_type = $2 AND group_id = $3`, table, groupType, groupID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("missing global counter for %s", table)
		}
		return nil
	}
	_, err := r.db.Exec(ctx, `INSERT INTO backoffice.totals (table_name, group_type, group_id, total)
		VALUES ($1, $2, $3, -1)
		ON CONFLICT (table_name, group_type, group_id) DO UPDATE SET total = totals.total - 1`, table, groupType, groupID)
	return err
}
