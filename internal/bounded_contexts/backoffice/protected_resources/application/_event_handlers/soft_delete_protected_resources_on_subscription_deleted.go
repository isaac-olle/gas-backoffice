package _event_handlers

import (
	"context"
	"errors"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	userManagerEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/user_manager"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type SoftDeleteProtectedResourcesOnSubscriptionDeletedEventHandler struct {
	repository protected_resources.Repository
	eventBus   event.Bus
}

func NewSoftDeleteProtectedResourcesOnSubscriptionDeletedEventHandler(repository protected_resources.Repository, eventBus event.Bus) *SoftDeleteProtectedResourcesOnSubscriptionDeletedEventHandler {
	return &SoftDeleteProtectedResourcesOnSubscriptionDeletedEventHandler{repository: repository, eventBus: eventBus}
}

func (h *SoftDeleteProtectedResourcesOnSubscriptionDeletedEventHandler) Handle(ctx context.Context, evt userManagerEvents.SubscriptionDeleted) error {
	ownerID, err := ids.NewSubscriptionIdFromString(evt.AggregateID())
	if err != nil {
		return app_errors.BadRequestError(protected_resources.ErrProtectedResourceNotFound).WithCause(err, false)
	}
	children, err := h.repository.Matching(ctx, criteria.Criteria{Filters: []criteria.Filter{
		{Field: "subscription_id", Operator: criteria.Equals, Value: ownerID.String()},
	}})
	if err != nil {
		return app_errors.InternalError(protected_resources.ErrProtectedResourceNotSaved).WithDescription("failed to find protected resources for deletion").WithCause(err, false)
	}
	for _, child := range children {
		child.Delete()
		err = h.repository.SoftDelete(ctx, child.Id())
		if errors.Is(err, persistance.ErrAlreadyDeleted) {
			continue
		}
		if err != nil {
			return app_errors.InternalError(protected_resources.ErrProtectedResourceNotSaved).WithDescription("failed to soft delete protected resources").WithCause(err, false)
		}
		if err := h.eventBus.Publish(ctx, child.PullDomainEvents()); err != nil {
			return app_errors.AddTrace(err)
		}
	}
	return nil
}
