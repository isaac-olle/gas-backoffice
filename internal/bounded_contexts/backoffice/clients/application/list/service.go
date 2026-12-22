package list

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
)

// Service lists clients visible to the caller's subscription.
type Service struct {
	totals     clients.TotalsRepository
	repository clients.Repository
}

func NewService(repository clients.Repository, totals clients.TotalsRepository) *Service {
	return &Service{totals: totals, repository: repository}
}

func (s *Service) List(ctx context.Context, qry *Query) (any, error) {
	rawOwner := []string{qry.owner.String()}
	filterCriteria := criteria.Criteria{
		Page:    &qry.page,
		Filters: []criteria.Filter{{Field: "subscription_id", Operator: criteria.AnyOf, Value: rawOwner}},
	}
	result, err := s.repository.Matching(ctx, filterCriteria)
	if err != nil {
		return nil, app_errors.InternalError(clients.ErrClientsNotListed).WithCause(err, false)
	}
	total, err := s.totals.BySubscriptions(ctx, rawOwner)
	if err != nil {
		return nil, app_errors.InternalError(clients.ErrClientsNotListed).WithCause(err, false)
	}
	return criteria.Page[*clients.Client]{Items: result, Total: total}, nil
}
