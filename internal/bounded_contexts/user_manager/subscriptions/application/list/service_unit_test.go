package list_test

import (
	"context"
	"errors"
	"testing"

	sharedDomainServices "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/domain_services"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions/application/list"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/stretchr/testify/require"
)

type listRepositoryStub struct {
	subscriptions.TotalsRepository
	globalRead bool
	result     []subscriptions.Summary
	err        error
	gotIDs     []ids.SubscriptionId
	gotAll     bool
}

func (r *listRepositoryStub) Page(_ context.Context, ids []ids.SubscriptionId, all bool, _ criteria.PageRequest) (criteria.Page[subscriptions.Summary], error) {
	r.gotIDs, r.gotAll = ids, all
	return criteria.Page[subscriptions.Summary]{Items: r.result, Total: int64(len(r.result))}, r.err
}

func (r *listRepositoryStub) Total(context.Context, string, string) (int64, error) {
	r.globalRead = true
	return 25, nil
}

func TestList(t *testing.T) {
	t.Parallel()
	adminID := ids.NewUserId()
	admin, err := vo.NewUserAuthorFromString(adminID.String(), adminID.String(), vo.SystemAdministratorRole)
	require.NoError(t, err)
	subscriptionID := ids.NewSubscriptionId()
	member, err := vo.NewUserAuthorWithMemberships(ids.NewUserId().String(), ids.NewUserId().String(), vo.SubscriptionUserRole,
		[]vo.SubscriptionMembership{{SubscriptionId: subscriptionID, SubscriptionRole: vo.UserSubscriptionRole}})
	require.NoError(t, err)
	tests := []struct {
		name    string
		author  *vo.UserAuthor
		all     bool
		ids     []ids.SubscriptionId
		result  []subscriptions.Summary
		repoErr error
		wantErr bool
	}{
		{name: "lists all subscriptions", author: admin, all: true, result: []subscriptions.Summary{{Id: "one"}}},
		{name: "lists selected subscriptions", author: member, ids: []ids.SubscriptionId{subscriptionID}, result: []subscriptions.Summary{{Id: "selected"}}},
		{name: "wraps repository errors", author: admin, all: true, repoErr: errors.New("query failed"), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &listRepositoryStub{result: tt.result, err: tt.repoErr}
			got, err := list.NewService(repo, sharedDomainServices.NewSubscriptionAuthorizer(), repo).List(context.Background(), list.NewQuery(tt.author, criteria.PageRequest{Limit: 50}))
			require.Equal(t, tt.wantErr, err != nil)
			if tt.wantErr {
				return
			}
			wantTotal := int64(len(tt.result))
			if tt.all {
				wantTotal = 25
			}
			require.Equal(t, criteria.Page[subscriptions.Summary]{Items: tt.result, Total: wantTotal}, got)
			require.Equal(t, tt.all, repo.globalRead)
			require.Equal(t, tt.ids, repo.gotIDs)
			require.Equal(t, tt.all, repo.gotAll)
		})
	}
}
