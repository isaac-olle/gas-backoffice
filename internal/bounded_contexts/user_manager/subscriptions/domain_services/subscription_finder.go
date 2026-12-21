package domain_services

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

type SubscriptionFinder struct {
	repository subscriptions.SoftDeleteRepository
}

func NewSubscriptionFinder(repository subscriptions.SoftDeleteRepository) *SubscriptionFinder {
	return &SubscriptionFinder{repository: repository}
}

func (f *SubscriptionFinder) Find(ctx context.Context, id ids.SubscriptionId) (*subscriptions.Subscription, error) {
	subscription, err := f.repository.SearchById(ctx, id)
	if err != nil {
		return nil, app_errors.InternalError(subscriptions.ErrSubscriptionNotFound).WithCause(err, false)
	}
	if subscription == nil {
		return nil, app_errors.NotFoundError(subscriptions.ErrSubscriptionNotFound)
	}
	return subscription, nil
}
