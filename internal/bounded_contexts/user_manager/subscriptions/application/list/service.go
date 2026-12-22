package list

import (
	"context"
	sharedDomainServices "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/domain_services"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
)

type Service struct {
	authorizer *sharedDomainServices.SubscriptionAuthorizer
	repository subscriptions.ListRepository
	totals     subscriptions.TotalsRepository
}

func NewService(repository subscriptions.ListRepository, authorizer *sharedDomainServices.SubscriptionAuthorizer, totals subscriptions.TotalsRepository) *Service {
	return &Service{repository: repository, authorizer: authorizer, totals: totals}
}

func (s *Service) List(ctx context.Context, q *Query) (any, error) {
	allowed, allowAll, err := s.authorizer.AllowedSubscriptionIDs(q.author)
	if err != nil {
		return nil, app_errors.AddTrace(err)
	}
	result, err := s.repository.Page(ctx, allowed, allowAll, q.page)
	if err != nil {
		return nil, app_errors.InternalError(subscriptions.ErrSubscriptionsNotListed).WithCause(err, false)
	}
	if allowAll {
		result.Total, err = s.totals.Total(ctx, "global", "")
		if err != nil {
			return nil, app_errors.InternalError(subscriptions.ErrSubscriptionsNotListed).WithCause(err, false)
		}
	}
	return result, nil
}
