package _event_handlers

import (
	"context"
	"errors"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type SoftDeleteScopesOnProtectedResourceDeletedEventHandler struct {
	repository scopes.Repository
	eventBus   event.Bus
}

func NewSoftDeleteScopesOnProtectedResourceDeletedEventHandler(repository scopes.Repository, eventBus event.Bus) *SoftDeleteScopesOnProtectedResourceDeletedEventHandler {
	return &SoftDeleteScopesOnProtectedResourceDeletedEventHandler{repository: repository, eventBus: eventBus}
}

func (h *SoftDeleteScopesOnProtectedResourceDeletedEventHandler) Handle(ctx context.Context, evt backoffice.ProtectedResourceDeleted) error {
	ownerID, err := ids.NewProtectedResourceIdFromString(evt.AggregateID())
	if err != nil {
		return app_errors.BadRequestError(scopes.ErrScopeNotFound).WithCause(err, false)
	}
	subscription, err := ids.NewSubscriptionIdFromString(evt.SubscriptionId)
	if err != nil {
		return app_errors.BadRequestError(scopes.ErrScopeNotFound).WithCause(err, false)
	}
	children, err := h.repository.FindByDeletedResource(ctx, ownerID, subscription)
	if err != nil {
		return app_errors.InternalError(scopes.ErrScopeNotSaved).WithDescription("failed to find scopes for deletion").WithCause(err, false)
	}
	for _, child := range children {
		child.Delete()
		err = h.repository.SoftDelete(ctx, child.Id())
		if errors.Is(err, persistance.ErrAlreadyDeleted) {
			continue
		}
		if err != nil {
			return app_errors.InternalError(scopes.ErrScopeNotSaved).WithDescription("failed to soft delete scopes").WithCause(err, false)
		}
		if err := h.eventBus.Publish(ctx, child.PullDomainEvents()); err != nil {
			return app_errors.AddTrace(err)
		}
	}
	return nil
}
