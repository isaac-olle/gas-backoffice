package _event_handlers

import (
	"context"
	"errors"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	userManagerEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/user_manager"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type SoftDeleteClientsOnSubscriptionDeletedEventHandler struct {
	repository clients.Repository
	eventBus   event.Bus
}

func NewSoftDeleteClientsOnSubscriptionDeletedEventHandler(repository clients.Repository, eventBus event.Bus) *SoftDeleteClientsOnSubscriptionDeletedEventHandler {
	return &SoftDeleteClientsOnSubscriptionDeletedEventHandler{repository: repository, eventBus: eventBus}
}

func (h *SoftDeleteClientsOnSubscriptionDeletedEventHandler) Handle(ctx context.Context, evt userManagerEvents.SubscriptionDeleted) error {
	ownerID, err := ids.NewSubscriptionIdFromString(evt.AggregateID())
	if err != nil {
		return app_errors.BadRequestError(clients.ErrClientNotFound).WithCause(err, false)
	}
	children, err := h.repository.Matching(ctx, criteria.Criteria{Filters: []criteria.Filter{
		{Field: "subscription_id", Operator: criteria.Equals, Value: ownerID.String()},
	}})
	if err != nil {
		return app_errors.InternalError(clients.ErrClientNotSaved).WithDescription("failed to find clients for deletion").WithCause(err, false)
	}
	for _, child := range children {
		child.Delete()
		err = h.repository.SoftDelete(ctx, child.Id())
		if errors.Is(err, persistance.ErrAlreadyDeleted) {
			continue
		}
		if err != nil {
			return app_errors.InternalError(clients.ErrClientNotSaved).WithDescription("failed to soft delete clients").WithCause(err, false)
		}
		if err := h.eventBus.Publish(ctx, child.PullDomainEvents()); err != nil {
			return app_errors.AddTrace(err)
		}
	}
	return nil
}
