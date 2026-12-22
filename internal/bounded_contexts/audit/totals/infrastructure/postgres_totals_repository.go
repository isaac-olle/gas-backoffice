package infrastructure

import (
	"context"
	"fmt"

	pg "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/jackc/pgx/v5"
)

// PostgresTotalsRepository maintains the global total for a source table.
type PostgresTotalsRepository struct {
	totalsRepository *TotalsRepository
	schema           string
	table            string
}

func NewPostgresTotalsRepository(totalsRepository *TotalsRepository, schema, table string) *PostgresTotalsRepository {
	return &PostgresTotalsRepository{totalsRepository: totalsRepository, schema: schema, table: table}
}

func (r *PostgresTotalsRepository) Total(ctx context.Context, groupType, groupID string) (int64, error) {
	return r.totalsRepository.Total(ctx, r.table, groupType, groupID)
}

func (r *PostgresTotalsRepository) Increment(ctx context.Context, groupType, groupID string) error {
	if groupType != "global" || groupID != "" {
		return fmt.Errorf("%s only supports the global counter", r.table)
	}
	// A future batching design could reduce writes to this counter. See ADR-015.
	return r.totalsRepository.Increment(ctx, r.table, groupType, groupID)
}

func (r *PostgresTotalsRepository) Decrement(ctx context.Context, groupType, groupID string) error {
	if groupType != "global" || groupID != "" {
		return fmt.Errorf("%s only supports the global counter", r.table)
	}
	if _, active := pg.TxFromContext(ctx); active {
		return fmt.Errorf("decrement %s total after the source transaction commits", r.table)
	}
	return r.totalsRepository.Decrement(ctx, r.table, groupType, groupID)
}

// Recount repairs the counter while source writes and pending increments are paused.
func (r *PostgresTotalsRepository) Recount(ctx context.Context) error {
	source := pgx.Identifier{r.schema, r.table}.Sanitize()
	_, err := r.totalsRepository.db.Exec(ctx, `INSERT INTO backoffice.totals (table_name, group_type, group_id, total)
		SELECT $1, 'global', '', COUNT(*) FROM `+source+`
		ON CONFLICT (table_name, group_type, group_id) DO UPDATE SET total = excluded.total`, r.table)
	return err
}
