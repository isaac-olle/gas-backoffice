package list

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	sharedDomainServices "github.com/isaac-olle/gas-backoffice/internal/shared/domain_services"
)

// Service lists protected resources visible to the caller's allowed
// subscriptions.
type Service struct {
	totals     protected_resources.TotalsRepository
	repository protected_resources.Repository
	authorizer *sharedDomainServices.SubscriptionAuthorizer
}

func NewService(repository protected_resources.Repository, authorizer *sharedDomainServices.SubscriptionAuthorizer, totals protected_resources.TotalsRepository) *Service {
	return &Service{totals: totals, repository: repository, authorizer: authorizer}
}

func (s *Service) List(ctx context.Context, qry *Query) (any, error) {
	filterCriteria := criteria.Criteria{Page: &qry.page}
	allowed, allowAll, err := s.authorizer.AllowedSubscriptionIDs(qry.author)
	if err != nil {
		return nil, app_errors.AddTrace(err)
	}
	if !allowAll && len(allowed) == 0 {
		return criteria.Page[*protected_resources.ProtectedResource]{}, nil
	}
	rawAllowed := make([]string, len(allowed))
	for i, subscriptionID := range allowed {
		rawAllowed[i] = subscriptionID.String()
	}
	if !allowAll {
		filterCriteria.Filters = []criteria.Filter{{Field: "subscription_id", Operator: criteria.AnyOf, Value: rawAllowed}}
	}
	result, err := s.repository.Matching(ctx, filterCriteria)
	if err != nil {
		return nil, app_errors.InternalError(protected_resources.ErrProtectedResourcesNotListed).WithCause(err, false)
	}
	var total int64
	if allowAll {
		total, err = s.totals.Total(ctx, "global", "")
	} else {
		total, err = s.totals.BySubscriptions(ctx, rawAllowed)
	}
	if err != nil {
		return nil, app_errors.InternalError(protected_resources.ErrProtectedResourcesNotListed).WithCause(err, false)
	}
	return criteria.Page[*protected_resources.ProtectedResource]{Items: result, Total: total}, nil
}
