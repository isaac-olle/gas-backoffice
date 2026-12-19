package _event_handlers

import (
	"context"
	"errors"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type SoftDeleteKeyPairsOnProtectedResourceDeletedEventHandler struct {
	repository key_pairs.Repository
	eventBus   event.Bus
}

func NewSoftDeleteKeyPairsOnProtectedResourceDeletedEventHandler(repository key_pairs.Repository, eventBus event.Bus) *SoftDeleteKeyPairsOnProtectedResourceDeletedEventHandler {
	return &SoftDeleteKeyPairsOnProtectedResourceDeletedEventHandler{repository: repository, eventBus: eventBus}
}

func (h *SoftDeleteKeyPairsOnProtectedResourceDeletedEventHandler) Handle(ctx context.Context, evt backoffice.ProtectedResourceDeleted) error {
	ownerID, err := ids.NewProtectedResourceIdFromString(evt.AggregateID())
	if err != nil {
		return app_errors.BadRequestError(key_pairs.ErrKeyPairNotFound).WithCause(err, false)
	}
	children, err := h.repository.Matching(ctx, criteria.Criteria{Filters: []criteria.Filter{
		{Field: "protected_resource_id", Operator: criteria.Equals, Value: ownerID.String()},
	}})
	if err != nil {
		return app_errors.InternalError(key_pairs.ErrKeyPairNotSaved).WithDescription("failed to find key pairs for deletion").WithCause(err, false)
	}
	for _, child := range children {
		child.Delete()
		err = h.repository.SoftDelete(ctx, child.Id())
		if errors.Is(err, persistance.ErrAlreadyDeleted) {
			continue
		}
		if err != nil {
			return app_errors.InternalError(key_pairs.ErrKeyPairNotSaved).WithDescription("failed to soft delete key pairs").WithCause(err, false)
		}
		if err := h.eventBus.Publish(ctx, child.PullDomainEvents()); err != nil {
			return app_errors.AddTrace(err)
		}
	}
	return nil
}
