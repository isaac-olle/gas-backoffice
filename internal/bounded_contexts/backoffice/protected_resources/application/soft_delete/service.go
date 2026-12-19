package soft_delete

import (
	"context"
	"errors"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/domain_services"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	sharedDomainServices "github.com/isaac-olle/gas-backoffice/internal/shared/domain_services"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources"
)

type Service struct {
	prFinder   *domain_services.ProtectedResourceFinder
	repository protected_resources.Repository
	eventBus   event.Bus
	authorizer *sharedDomainServices.SubscriptionAuthorizer
}

func NewService(prFinder *domain_services.ProtectedResourceFinder, repository protected_resources.Repository, eventBus event.Bus, authorizer *sharedDomainServices.SubscriptionAuthorizer) *Service {
	return &Service{prFinder: prFinder, repository: repository, eventBus: eventBus, authorizer: authorizer}
}

func (s *Service) SoftDelete(ctx context.Context, cmd *Command) error {
	pr, err := s.prFinder.Find(ctx, cmd.protectedResourceId)
	if err != nil {
		return app_errors.AddTrace(err)
	}

	if err = s.authorizer.Check(pr, cmd.author); err != nil {
		return app_errors.AddTrace(err)
	}

	if pr.IsSystemResource() {
		return app_errors.ForbiddenError(protected_resources.ErrSystemResource).
			WithDescription("protected resource is a system resource and cannot be deleted")
	}

	pr.Delete()

	if err = s.repository.SoftDelete(ctx, cmd.protectedResourceId); errors.Is(err, persistance.ErrAlreadyDeleted) {
		return nil
	} else if err != nil {
		return app_errors.InternalError(protected_resources.ErrProtectedResourceNotSaved).WithCause(
			err, false)

	}

	return app_errors.AddTrace(s.eventBus.Publish(ctx, pr.PullDomainEvents()))
}
