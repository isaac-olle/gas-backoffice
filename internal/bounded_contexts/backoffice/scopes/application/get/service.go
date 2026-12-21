package get

import (
	"context"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"slices"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes/domain_services"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	sharedDomainServices "github.com/isaac-olle/gas-backoffice/internal/shared/domain_services"
)

type Service struct {
	scopeFinder   *domain_services.ScopeFinder
	authorizer    *sharedDomainServices.SubscriptionAuthorizer
	machineAccess func(context.Context, ids.ClientId, ids.ProtectedResourceId) (bool, error)
}

func NewService(scopeFinder *domain_services.ScopeFinder, authorizer *sharedDomainServices.SubscriptionAuthorizer) *Service {
	return &Service{scopeFinder: scopeFinder, authorizer: authorizer}
}

func (s *Service) WithMachineAccess(check func(context.Context, ids.ClientId, ids.ProtectedResourceId) (bool, error)) *Service {
	s.machineAccess = check
	return s
}

func (s *Service) Get(ctx context.Context, qry *Query) (any, error) {
	if qry.client != (ids.ClientId{}) && !slices.Contains(qry.scopes, vo.ScopeScopesRead) {
		return nil, app_errors.ForbiddenError("INSUFFICIENT_SCOPE")
	}
	scope, err := s.scopeFinder.Find(ctx, qry.scopeId)
	if err != nil {
		return nil, app_errors.AddTrace(err)
	}

	if qry.client != (ids.ClientId{}) {
		if s.machineAccess == nil {
			return nil, app_errors.ForbiddenError("MACHINE_ACCESS_FORBIDDEN")
		}
		allowed, err := s.machineAccess(ctx, qry.client, scope.ParentProtectedResourceId())
		if err != nil {
			return nil, app_errors.InternalError("MACHINE_ACCESS_LOOKUP_FAILED").WithCause(err, false)
		}
		if !allowed {
			return nil, app_errors.ForbiddenError("MACHINE_ACCESS_FORBIDDEN")
		}
		return scope, nil
	}

	if err = s.authorizer.Check(scope, qry.author); err != nil {
		return nil, app_errors.AddTrace(err)
	}
	return scope, nil
}
