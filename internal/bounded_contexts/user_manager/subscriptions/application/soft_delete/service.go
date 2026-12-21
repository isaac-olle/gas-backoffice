package soft_delete

import (
	"context"
	"errors"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions/domain_services"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type Service struct {
	finder     *domain_services.SubscriptionFinder
	repository subscriptions.SoftDeleteRepository
	eventBus   event.Bus
}

func NewService(finder *domain_services.SubscriptionFinder, repository subscriptions.SoftDeleteRepository, eventBus event.Bus) *Service {
	return &Service{finder: finder, repository: repository, eventBus: eventBus}
}

func (s *Service) SoftDelete(ctx context.Context, cmd *Command) error {
	subscription, err := s.finder.Find(ctx, cmd.id)
	if err != nil {
		return app_errors.AddTrace(err)
	}
	if cmd.author == nil || !cmd.author.Role.IsSystemAdministrator() {
		return app_errors.ForbiddenError(subscriptions.ErrSubscriptionDeleteForbidden)
	}
	if err = subscription.Delete(); err != nil {
		return app_errors.AddTrace(err)
	}
	if err = s.repository.SoftDelete(ctx, subscription); err != nil {
		if errors.Is(err, persistance.ErrConcurrentModification) {
			return app_errors.ConflictError(subscriptions.ErrSubscriptionConcurrentModification).WithCause(err, false)
		}
		return app_errors.InternalError(subscriptions.ErrSubscriptionNotSaved).WithCause(err, false)
	}
	return app_errors.AddTrace(s.eventBus.Publish(ctx, subscription.PullDomainEvents()))
}
