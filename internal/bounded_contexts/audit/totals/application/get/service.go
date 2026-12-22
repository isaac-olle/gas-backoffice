package get

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

// Service reads counters of the totals projection.
type Service struct {
	repository totals.Repository
}

func NewService(repository totals.Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) Get(ctx context.Context, q *Query) (any, error) {
	if len(q.counters) == 0 {
		return nil, app_errors.BadRequestError(totals.ErrTotalsCountersRequired).WithDescription("at least one counter is required")
	}
	if len(q.counters) > totals.MaxCounters {
		return nil, app_errors.BadRequestError(totals.ErrTotalsTooManyCounters).
			WithDescription(fmt.Sprintf("at most %d counters can be requested", totals.MaxCounters))
	}
	errArr := app_errors.NewEmptyErrorArray()
	for i, counter := range q.counters {
		if strings.TrimSpace(counter.TableName) == "" {
			errArr.AddError(app_errors.BadRequestError(totals.ErrTotalTableNameRequired).
				WithDescription(fmt.Sprintf("table_name is required (counter %d)", i)))
		}
		if strings.TrimSpace(counter.GroupType) == "" {
			errArr.AddError(app_errors.BadRequestError(totals.ErrTotalGroupTypeRequired).
				WithDescription(fmt.Sprintf("group_type is required (counter %d)", i)))
		}
	}
	if errArr.HasErrors() {
		return nil, errArr
	}

	result := make([]totals.Total, 0, len(q.counters))
	for _, counter := range q.counters {
		value, err := s.repository.Total(ctx, counter.TableName, counter.GroupType, counter.GroupID)
		if errors.Is(err, persistance.ErrTotalNotFound) {
			return nil, app_errors.NotFoundError(totals.ErrTotalNotFound).
				WithDescription(fmt.Sprintf("no global total for table_name %q", counter.TableName))
		}
		if err != nil {
			return nil, app_errors.InternalError(totals.ErrTotalNotRead).WithCause(err, false)
		}
		result = append(result, totals.Total{
			TableName: counter.TableName, GroupType: counter.GroupType, GroupId: counter.GroupID, Total: value,
		})
	}
	return result, nil
}
