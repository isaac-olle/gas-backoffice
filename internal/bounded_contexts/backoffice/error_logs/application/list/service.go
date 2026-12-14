package list

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/error_logs"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
)

// Service lists the most recent errors persisted by the error manager.
type Service struct {
	repository error_logs.ListRepository
}

func NewService(repository error_logs.ListRepository) *Service {
	return &Service{repository: repository}
}

func (s *Service) List(ctx context.Context, q *Query) (any, error) {
	result, err := s.repository.Page(ctx, q.page)
	if err != nil {
		return nil, app_errors.InternalError(error_logs.ErrErrorLogsNotListed).WithCause(err, false)
	}
	return result, nil
}
