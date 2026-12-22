package totals

import "github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"

const (
	ErrTotalTableNameRequired app_errors.ErrorCode = "TOTAL_TABLE_NAME_REQUIRED"
	ErrTotalGroupTypeRequired app_errors.ErrorCode = "TOTAL_GROUP_TYPE_REQUIRED"
	ErrTotalsCountersRequired app_errors.ErrorCode = "TOTALS_COUNTERS_REQUIRED"
	ErrTotalsTooManyCounters  app_errors.ErrorCode = "TOTALS_TOO_MANY_COUNTERS"
	ErrTotalsGroupIdMismatch  app_errors.ErrorCode = "TOTALS_GROUP_ID_MISMATCH"
	ErrTotalNotFound          app_errors.ErrorCode = "TOTAL_NOT_FOUND"
	ErrTotalNotRead           app_errors.ErrorCode = "TOTAL_NOT_READ"
)

// MaxCounters is the most counters one request can read.
const MaxCounters = 50
