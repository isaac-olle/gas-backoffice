package soft_delete_test

import (
	"context"
	"errors"
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions/application/soft_delete"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions/domain_services"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	eventmocks "github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/mocks"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	userManagerEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/user_manager"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type deleteRepository struct {
	subscription *subscriptions.Subscription
	err          error
	deletes      int
}

func (r *deleteRepository) SearchById(context.Context, ids.SubscriptionId) (*subscriptions.Subscription, error) {
	return r.subscription, nil
}

func (r *deleteRepository) SoftDelete(context.Context, *subscriptions.Subscription) error {
	r.deletes++
	return r.err
}

func TestSoftDelete(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name        string
		role        vo.Role
		system      bool
		repoErr     error
		wantErrType app_errors.ErrorType
		wantWrites  int
	}{
		{name: "soft deletes and publishes one event", role: vo.SystemAdministratorRole, wantWrites: 1},
		{name: "protects system subscriptions", role: vo.SystemAdministratorRole, system: true, wantErrType: app_errors.ForbiddenErrorType},
		{name: "requires system administrator", role: vo.SubscriptionUserRole, wantErrType: app_errors.ForbiddenErrorType},
		{name: "publishes nothing on concurrent modification", role: vo.SystemAdministratorRole, repoErr: persistance.ErrConcurrentModification, wantErrType: app_errors.ConflictErrorType, wantWrites: 1},
		{name: "publishes nothing on write failure", role: vo.SystemAdministratorRole, repoErr: errors.New("db error"), wantErrType: app_errors.InternalErrorType, wantWrites: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			subID, ownerID := ids.NewSubscriptionId(), ids.NewUserId()
			author, err := vo.NewUserAuthorFromString(ownerID.String(), ownerID.String(), tt.role)
			require.NoError(t, err)
			subscription, err := subscriptions.NewSubscription(subID, "Subscription", ownerID, tt.system)
			require.NoError(t, err)
			subscription.PullDomainEvents()
			repo := &deleteRepository{subscription: subscription, err: tt.repoErr}
			bus := eventmocks.NewMockBus(t)
			if tt.wantErrType == "" {
				bus.EXPECT().Publish(mock.Anything, mock.MatchedBy(func(events []event.Event) bool {
					return repo.deletes == 1 && len(events) == 1 &&
						events[0].Type() == userManagerEvents.SubscriptionDeletedType && events[0].AggregateID() == subID.String()
				})).Once()
			}
			service := soft_delete.NewService(domain_services.NewSubscriptionFinder(repo), repo, bus)
			err = service.SoftDelete(context.Background(), soft_delete.NewCommand(subID, author))
			if tt.wantErrType != "" {
				var appErr *app_errors.AppError
				require.ErrorAs(t, err, &appErr)
				require.Equal(t, tt.wantErrType, appErr.Type)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, tt.wantWrites, repo.deletes)
		})
	}
}
