package _event_handlers

import (
	"context"
	"errors"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/client_assertion_keys"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type SoftDeleteClientAssertionKeysOnClientDeletedEventHandler struct {
	repository client_assertion_keys.Repository
	eventBus   event.Bus
}

func NewSoftDeleteClientAssertionKeysOnClientDeletedEventHandler(repository client_assertion_keys.Repository, eventBus event.Bus) *SoftDeleteClientAssertionKeysOnClientDeletedEventHandler {
	return &SoftDeleteClientAssertionKeysOnClientDeletedEventHandler{repository: repository, eventBus: eventBus}
}

func (h *SoftDeleteClientAssertionKeysOnClientDeletedEventHandler) Handle(ctx context.Context, evt backoffice.ClientDeleted) error {
	ownerID, err := ids.NewClientIdFromString(evt.AggregateID())
	if err != nil {
		return app_errors.BadRequestError(client_assertion_keys.ErrClientAssertionKeyNotFound).WithCause(err, false)
	}
	children, err := h.repository.Matching(ctx, criteria.Criteria{Filters: []criteria.Filter{
		{Field: "client_id", Operator: criteria.Equals, Value: ownerID.String()},
	}})
	if err != nil {
		return app_errors.InternalError(client_assertion_keys.ErrClientAssertionKeyNotSaved).WithDescription("failed to find client assertion keys for deletion").WithCause(err, false)
	}
	for _, child := range children {
		child.Delete()
		err = h.repository.SoftDelete(ctx, child.Id())
		if errors.Is(err, persistance.ErrAlreadyDeleted) {
			continue
		}
		if err != nil {
			return app_errors.InternalError(client_assertion_keys.ErrClientAssertionKeyNotSaved).WithDescription("failed to soft delete client assertion keys").WithCause(err, false)
		}
		if err := h.eventBus.Publish(ctx, child.PullDomainEvents()); err != nil {
			return app_errors.AddTrace(err)
		}
	}
	return nil
}
