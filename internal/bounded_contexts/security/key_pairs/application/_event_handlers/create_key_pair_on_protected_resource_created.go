package _event_handlers

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	backofficeevents "github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs/application/create"
)

type CreateKeyPairOnProtectedResourceCreatedEventHandler struct {
	repository key_pairs.ProtectedResourceRepository
	service    *create.Service
}

func NewCreateKeyPairOnProtectedResourceCreatedEventHandler(
	repository key_pairs.ProtectedResourceRepository,
	service *create.Service,
) *CreateKeyPairOnProtectedResourceCreatedEventHandler {
	return &CreateKeyPairOnProtectedResourceCreatedEventHandler{repository: repository, service: service}
}

func (h *CreateKeyPairOnProtectedResourceCreatedEventHandler) Handle(ctx context.Context, evt backofficeevents.ProtectedResourceCreated) error {
	resourceID, err := ids.NewProtectedResourceIdFromString(evt.AggregateID())
	if err != nil {
		return app_errors.BadRequestError(key_pairs.ErrKeyPairNotCreated).WithCause(err, false)
	}
	active, err := h.repository.SearchActiveProtectedResource(ctx, resourceID)
	if err != nil {
		return app_errors.InternalError(key_pairs.ErrKeyPairNotCreated).WithCause(err, false)
	}
	if !active {
		return nil
	}
	keyPairID := ids.NewKeyPairId()
	return h.service.Create(ctx, create.NewCommand(keyPairID.String(), resourceID.String(), "RS256"))
}
