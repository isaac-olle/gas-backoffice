package error_logs

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type Repository interface {
	Save(ctx context.Context, errorLog ErrorLog) (inserted bool, err error)
	List(context.Context, criteria.PageRequest) (criteria.Page[ErrorLog], error)
}

// TotalsRepository maintains and reads the total for this log.
type TotalsRepository interface {
	persistance.TotalsRepository
}
