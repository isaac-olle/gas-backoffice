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

// Service grants the client of a new protected resource the management scopes. It is the same
// grant any client receives: the scopes already exist (the seed creates them) and the client is
// added to each one, so a concurrent grant on the same scope fails with the usual conflict.
type Service struct {
	repository  scopes.Repository
	events      event.Bus
	gasResource string
	names       []string
}

func NewService(repository scopes.Repository, events event.Bus, gasResource string, names []string) *Service {
	return &Service{repository: repository, events: events, gasResource: gasResource, names: slices.Clone(names)}
}

func (s *Service) Create(ctx context.Context, cmd *Command) error {
	for _, name := range s.names {
		if err := s.grant(ctx, name, cmd.client); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) grant(ctx context.Context, name string, client ids.ClientId) error {
	existing, err := s.repository.Matching(ctx, criteria.Criteria{Filters: []criteria.Filter{
		{Field: "protected_resource_id", Operator: criteria.Equals, Value: s.gasResource},
		{Field: "name", Operator: criteria.Equals, Value: name},
	}})
	if err != nil {
		return app_errors.InternalError("GAS_SCOPE_LOOKUP_FAILED").WithCause(err, false)
	}
	if len(existing) == 0 {
		return app_errors.InternalError("GAS_SCOPE_MISSING").WithDescription(name)
	}
	scope := existing[0]
	if !scope.IsSystemResource() || !scope.IsEnabled() {
		return app_errors.ConflictError("INVALID_GAS_SCOPE_DEFINITION").WithDescription(name)
	}
	scope.AddAllowedClient(client)
	if err := s.repository.Save(ctx, scope); err != nil {
		return app_errors.InternalError("GAS_SCOPE_WRITE_FAILED").WithCause(err, false)
	}
	return app_errors.AddTrace(s.events.Publish(ctx, scope.PullDomainEvents()))
}
