package list

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/subscriptions"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
)

type Service struct {
	repository subscriptions.ListRepository
	totals     subscriptions.TotalsRepository
}

func NewService(repository subscriptions.ListRepository, totals subscriptions.TotalsRepository) *Service {
	return &Service{repository: repository, totals: totals}
}

func (s *Service) List(ctx context.Context, q *Query) (any, error) {
	result, err := s.repository.Page(ctx, q.subscriptionIds, q.all, q.page)
	if err != nil {
		return nil, app_errors.InternalError(subscriptions.ErrSubscriptionsNotListed).WithCause(err, false)
	}
	if q.all {
		result.Total, err = s.totals.Global(ctx)
		if err != nil {
			return nil, app_errors.InternalError(subscriptions.ErrSubscriptionsNotListed).WithCause(err, false)
		}
	}
	return result, nil
}
