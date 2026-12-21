package create_scopes_for_pr_client

import (
	"context"
	"slices"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

type Service struct {
	repository  scopes.Repository
	events      event.Bus
	gasResource string
	names       []string
	lockCatalog func(context.Context, string) (ids.SubscriptionId, error)
}

func NewService(repository scopes.Repository, events event.Bus, gasResource string, names []string,
	lockCatalog func(context.Context, string) (ids.SubscriptionId, error)) *Service {
	return &Service{repository: repository, events: events, gasResource: gasResource, names: slices.Clone(names), lockCatalog: lockCatalog}
}

func (s *Service) Create(ctx context.Context, cmd *Command) error {
	subscription, err := s.lockCatalog(ctx, s.gasResource)
	if err != nil {
		return app_errors.InternalError("GAS_SCOPE_CATALOG_UNAVAILABLE").WithCause(err, false)
	}
	resource, err := ids.NewProtectedResourceIdFromString(s.gasResource)
	if err != nil {
		return app_errors.InternalError("INVALID_GAS_RESOURCE").WithCause(err, false)
	}
	ownership := scopes.NewOwnershipFromVos(resource, subscription)
	for _, name := range s.names {
		if err := s.ensureScope(ctx, ownership, name, cmd.client); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) ensureScope(ctx context.Context, ownership scopes.Ownership, name string, client ids.ClientId) error {
	existing, err := s.repository.Matching(ctx, criteria.Criteria{Filters: []criteria.Filter{
		{Field: "protected_resource_id", Operator: criteria.Equals, Value: ownership.ProtectedResourceId.String()},
		{Field: "name", Operator: criteria.Equals, Value: name},
	}})
	if err != nil {
		return app_errors.InternalError("GAS_SCOPE_LOOKUP_FAILED").WithCause(err, false)
	}
	var scope *scopes.Scope
	if len(existing) == 0 {
		scope, err = scopes.NewScope(ids.NewScopeId(), name, ownership, true)
		if err != nil {
			return app_errors.AddTrace(err)
		}
		scope.AddAllowedClient(client)
		err = s.repository.Insert(ctx, scope)
	} else {
		scope = existing[0]
		if !scope.IsSystemResource() || !scope.IsEnabled() || scope.SubscriptionId() != ownership.SubscriptionId {
			return app_errors.ConflictError("INVALID_GAS_SCOPE_DEFINITION").WithDescription(name)
		}
		scope.AddAllowedClient(client)
		err = s.repository.Save(ctx, scope)
	}
	if err != nil {
		return app_errors.InternalError("GAS_SCOPE_WRITE_FAILED").WithCause(err, false)
	}
	return app_errors.AddTrace(s.events.Publish(ctx, scope.PullDomainEvents()))
}
