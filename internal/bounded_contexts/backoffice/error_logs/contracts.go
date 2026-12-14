package error_logs

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
)

type Repository interface {
	Save(ctx context.Context, errorLog ErrorLog) error
}

type ListRepository interface {
	Page(context.Context, criteria.PageRequest) (criteria.Page[ErrorLog], error)
}
