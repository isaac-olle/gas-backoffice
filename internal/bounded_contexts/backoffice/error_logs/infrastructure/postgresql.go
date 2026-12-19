package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/error_logs"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresErrorLogRepository struct {
	postgres *infrastructure.PostgresRepository[error_logs.ErrorLog]
	totals   error_logs.TotalsRepository
}

func NewPostgresErrorLogRepository(db *pgxpool.Pool, totals error_logs.TotalsRepository) *PostgresErrorLogRepository {
	return &PostgresErrorLogRepository{
		postgres: infrastructure.NewPostgresRepository[error_logs.ErrorLog](db),
		totals:   totals,
	}
}

func (r *PostgresErrorLogRepository) Save(ctx context.Context, errorLog error_logs.ErrorLog) (bool, error) {
	query := `
		INSERT INTO public.errors (error_id, type, code, description, details, cause, stack_trace, request_id, occurred_at,
			author_id, author_role)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NULLIF($10, ''), NULLIF($11, ''))
		ON CONFLICT (error_id) DO NOTHING
	`
	details, err := json.Marshal(errorLog.Details)
	if err != nil {
		return false, fmt.Errorf("marshal error log details: %w", err)
	}
	stackTrace, err := json.Marshal(errorLog.StackTrace)
	if err != nil {
		return false, fmt.Errorf("marshal error log stack trace: %w", err)
	}

	tag, err := r.postgres.Exec(ctx, query,
		errorLog.ErrorId, errorLog.Type, errorLog.Code, errorLog.Description,
		details, errorLog.Cause, stackTrace, errorLog.RequestId, errorLog.OccurredAt,
		errorLog.AuthorId, errorLog.AuthorRole,
	)
	return tag.RowsAffected() == 1, err
}

func (r *PostgresErrorLogRepository) List(ctx context.Context, page criteria.PageRequest) (criteria.Page[error_logs.ErrorLog], error) {
	var result criteria.Page[error_logs.ErrorLog]
	query, args, err := infrastructure.AppendLogPage(`SELECT error_id, type, code, description, details, cause, stack_trace, request_id, occurred_at,
		COALESCE(author_id, ''), COALESCE(author_role, '') FROM public.errors WHERE TRUE`, "error_id", page)
	if err != nil {
		return result, err
	}
	result.Items, err = r.postgres.FindMany(ctx, query, r.fromRow, args...)
	if err != nil {
		return result, err
	}
	result.Total, err = r.totals.Total(ctx, "global", "")
	return result, err
}

func (r *PostgresErrorLogRepository) fromRow(row pgx.Row) (error_logs.ErrorLog, error) {
	var e error_logs.ErrorLog
	var requestId *string
	if err := row.Scan(&e.ErrorId, &e.Type, &e.Code, &e.Description, &e.Details, &e.Cause, &e.StackTrace, &requestId, &e.OccurredAt,
		&e.AuthorId, &e.AuthorRole); err != nil {
		return error_logs.ErrorLog{}, fmt.Errorf("error scanning error log: %w", err)
	}
	if requestId != nil {
		e.RequestId = *requestId
	}
	return e, nil
}
