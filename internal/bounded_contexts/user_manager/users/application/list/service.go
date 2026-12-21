package list

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/users"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
)

// Service lists general users created by the caller.
type Service struct {
	totals     users.TotalsRepository
	repository users.Repository
}

func NewService(repository users.Repository, totals users.TotalsRepository) *Service {
	return &Service{totals: totals, repository: repository}
}

func (s *Service) List(ctx context.Context, qry *Query) (any, error) {
	result, err := s.repository.Matching(ctx, criteria.Criteria{
		Page:    &qry.page,
		Filters: []criteria.Filter{{Field: "author_id", Operator: criteria.Equals, Value: qry.adminId.String()}},
	})
	if err != nil {
		return nil, app_errors.InternalError(users.ErrUsersNotListed).WithCause(err, false)
	}
	total, err := s.totals.Total(ctx, "author", qry.adminId.String())
	if err != nil {
		return nil, app_errors.InternalError(users.ErrUsersNotListed).WithCause(err, false)
	}
	return criteria.Page[*users.User]{Items: result, Total: total}, nil
}
