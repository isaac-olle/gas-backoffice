package domain_services

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
)

type UserProjectionFinder struct {
	userProjections auth.UserProjectionRepository
}

func NewUserProjectionFinder(userProjections auth.UserProjectionRepository) *UserProjectionFinder {
	return &UserProjectionFinder{userProjections: userProjections}
}

func (f *UserProjectionFinder) Find(ctx context.Context, session *auth.Session) (*auth.CurrentAuthorization, error) {
	projection, err := f.userProjections.FindUser(ctx, session)
	if err != nil {
		return nil, app_errors.InternalError(auth.ErrUserProjectionLookupFailed).WithCause(err, false)
	}
	if projection == nil {
		return nil, app_errors.NotFoundError(auth.ErrUserNotFound)
	}
	return projection, nil
}
