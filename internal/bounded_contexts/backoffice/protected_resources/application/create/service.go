package create

import (
	"context"
	"errors"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources"
	prDomainServices "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/domain_services"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type Service struct {
	duplicateNameChecker *prDomainServices.DuplicateNameChecker
	repository           protected_resources.Repository
	eventBus             event.Bus
}

func NewService(duplicateNameChecker *prDomainServices.DuplicateNameChecker, repository protected_resources.Repository, eventBus event.Bus) *Service {
	return &Service{duplicateNameChecker: duplicateNameChecker, repository: repository, eventBus: eventBus}
}

func (s *Service) Create(ctx context.Context, cmd *Command) error {
	pr, err := protected_resources.NewProtectedResourceWithURL(cmd.id, cmd.name, cmd.ownership, cmd.isSystem, cmd.url)
	if err != nil {
		return app_errors.BadRequestError(protected_resources.ErrProtectedResourceNotCreated).
			WithDescription("failed to create protected resource").WithCause(err, false)
	}

	if err = s.duplicateNameChecker.Check(ctx, cmd.name, cmd.ownership.SubscriptionId.String()); err != nil {
		return app_errors.AddTrace(err)
	}

	if err = s.repository.Insert(ctx, pr); err != nil {
		if errors.Is(err, persistance.ErrDuplicateName) {
			return app_errors.ConflictError(protected_resources.ErrProtectedResourceDuplicateName)
		}
		if errors.Is(err, persistance.ErrParentUnavailable) {
			return app_errors.NotFoundError(protected_resources.ErrProtectedResourceNotSaved).WithDescription("active subscription not found")
		}
		if errors.Is(err, persistance.ErrAlreadyExists) {
			return app_errors.ConflictError(protected_resources.ErrProtectedResourceNotSaved).
				WithDescription("id already exists")
		}
		return app_errors.InternalError(protected_resources.ErrProtectedResourceNotSaved).
			WithDescription("failed to save protected resource").WithCause(err, false)
	}

	return app_errors.AddTrace(s.eventBus.Publish(ctx, pr.PullDomainEvents()))
}
