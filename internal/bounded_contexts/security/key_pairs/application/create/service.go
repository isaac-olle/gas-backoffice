package create

import (
	"context"
	"errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs"
)

type Service struct {
	repository   key_pairs.Repository
	eventBus     event.Bus
	keyGenerator key_pairs.KeyGenerator
}

func NewService(repository key_pairs.Repository, eventBus event.Bus, keyGenerator key_pairs.KeyGenerator) *Service {
	return &Service{repository: repository, eventBus: eventBus, keyGenerator: keyGenerator}
}

func (s *Service) Create(ctx context.Context, cmd *Command) error {
	privateKeyPEM, publicKeyPEM, err := s.keyGenerator.Generate(cmd.algorithm)
	if err != nil {
		return app_errors.InternalError(key_pairs.ErrKeyPairNotCreated).
			WithDescription("failed to generate key pair").WithCause(

			err, false)

	}

	keyPair, err := key_pairs.NewKeyPair(cmd.id, cmd.protectedResourceId, cmd.algorithm, privateKeyPEM, publicKeyPEM)
	if err != nil {
		return app_errors.BadRequestError(key_pairs.ErrKeyPairNotCreated).
			WithDescription("failed to create key pair").WithCause(

			err, false)

	}

	if err = s.repository.Insert(ctx, keyPair); err != nil {
		if errors.Is(err, persistance.ErrParentUnavailable) {
			return app_errors.NotFoundError(key_pairs.ErrKeyPairNotSaved).WithDescription("active protected resource not found")
		}
		if errors.Is(err, persistance.ErrAlreadyExists) {
			return app_errors.ConflictError(key_pairs.ErrKeyPairNotSaved).
				WithDescription("id already exists")
		}
		return app_errors.InternalError(key_pairs.ErrKeyPairNotSaved).
			WithDescription("failed to save key pair").WithCause(

			err, false)

	}

	return app_errors.AddTrace(s.eventBus.Publish(ctx, keyPair.PullDomainEvents()))
}
