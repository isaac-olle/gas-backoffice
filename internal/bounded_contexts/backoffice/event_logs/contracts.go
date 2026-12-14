package event_logs

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
)

type ListRepository interface {
	Page(context.Context, criteria.PageRequest) (criteria.Page[EventLog], error)
}
