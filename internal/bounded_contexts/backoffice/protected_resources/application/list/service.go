package list

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
)

// Service lists the protected resources owned by the caller's subscription.
type Service struct {
	totals     protected_resources.TotalsRepository
	repository protected_resources.Repository
}

func NewService(repository protected_resources.Repository, totals protected_resources.TotalsRepository) *Service {
	return &Service{totals: totals, repository: repository}
}

func (s *Service) List(ctx context.Context, qry *Query) (any, error) {
	owner := []string{qry.owner.String()}
	filterCriteria := criteria.Criteria{
		Page:    &qry.page,
		Filters: []criteria.Filter{{Field: "subscription_id", Operator: criteria.AnyOf, Value: owner}},
	}
	result, err := s.repository.Matching(ctx, filterCriteria)
	if err != nil {
		return nil, app_errors.InternalError(protected_resources.ErrProtectedResourcesNotListed).WithCause(err, false)
	}
	total, err := s.totals.BySubscriptions(ctx, owner)
	if err != nil {
		return nil, app_errors.InternalError(protected_resources.ErrProtectedResourcesNotListed).WithCause(err, false)
	}
	return criteria.Page[*protected_resources.ProtectedResource]{Items: result, Total: total}, nil
}
