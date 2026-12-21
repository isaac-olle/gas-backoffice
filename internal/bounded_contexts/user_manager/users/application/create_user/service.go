package create_user

import (
	"context"
	"errors"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/users"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

type Service struct {
	repository users.Repository
	eventBus   event.Bus
}

func NewService(repository users.Repository, eventBus event.Bus) *Service {
	return &Service{repository: repository, eventBus: eventBus}
}

func (s *Service) Create(ctx context.Context, cmd *Command) error {
	user, err := users.NewUser(cmd.userId, cmd.name, cmd.email, cmd.role, cmd.isSystem)
	if err != nil {
		return app_errors.BadRequestError(users.ErrUserNotCreated).
			WithDescription("failed to create user").WithCause(err, false)
	}

	if err = s.repository.Insert(ctx, user); err != nil {
		if errors.Is(err, persistance.ErrAlreadyExists) {
			return app_errors.ConflictError(users.ErrUserNotSaved).
				WithDescription("id already exists")
		}
		return app_errors.InternalError(users.ErrUserNotSaved).
			WithDescription("failed to save user").WithCause(err, false)
	}

	return app_errors.AddTrace(s.eventBus.Publish(ctx, user.PullDomainEvents()))
}
