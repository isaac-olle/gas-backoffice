package list

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/event_logs"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
)

// Service lists the most recent events recorded by the audit subscriber.
type Service struct {
	repository event_logs.ListRepository
}

func NewService(repository event_logs.ListRepository) *Service {
	return &Service{repository: repository}
}

func (s *Service) List(ctx context.Context, q *Query) (any, error) {
	result, err := s.repository.Page(ctx, q.page)
	if err != nil {
		return nil, app_errors.InternalError(event_logs.ErrEventLogsNotListed).WithCause(err, false)
	}
	return result, nil
}
