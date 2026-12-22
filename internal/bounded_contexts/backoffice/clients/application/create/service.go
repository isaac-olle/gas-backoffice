package create

import (
	"context"
	"errors"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients"
	clientDomainServices "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/domain_services"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type Service struct {
	duplicateNameChecker *clientDomainServices.DuplicateNameChecker
	repository           clients.Repository
	eventBus             event.Bus
}

func NewService(duplicateNameChecker *clientDomainServices.DuplicateNameChecker, repository clients.Repository, eventBus event.Bus) *Service {
	return &Service{duplicateNameChecker: duplicateNameChecker, repository: repository, eventBus: eventBus}
}

func (s *Service) Create(ctx context.Context, cmd *Command) error {
	client, err := clients.NewClient(cmd.clientID, cmd.name, cmd.ownership, cmd.redirectUris, cmd.allowedGrantTypes, cmd.public, cmd.isSystem)
	if err != nil {
		return app_errors.BadRequestError(clients.ErrClientNotCreated).
			WithDescription("failed to create client").WithCause(err, false)
	}
	if err = s.duplicateNameChecker.Check(ctx, cmd.name, cmd.ownership.SubscriptionId.String()); err != nil {
		return app_errors.AddTrace(err)
	}

	if err = s.repository.Insert(ctx, client); err != nil {
		if errors.Is(err, persistance.ErrDuplicateName) {
			return app_errors.ConflictError(clients.ErrClientDuplicateName)
		}
		if errors.Is(err, persistance.ErrParentUnavailable) {
			return app_errors.NotFoundError(clients.ErrClientNotSaved).WithDescription("active subscription not found")
		}
		if errors.Is(err, persistance.ErrAlreadyExists) {
			return app_errors.ConflictError(clients.ErrClientNotSaved).
				WithDescription("id already exists")
		}
		return app_errors.InternalError(clients.ErrClientNotSaved).
			WithDescription("failed to save client").WithCause(err, false)
	}

	return app_errors.AddTrace(s.eventBus.Publish(ctx, client.PullDomainEvents()))
}
