package list_test

import (
	"context"
	"errors"
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/subscriptions"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/subscriptions/application/list"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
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

func (r *listRepositoryStub) Global(context.Context) (int64, error) {
	r.globalRead = true
	return 25, nil
}

func TestList(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		all     bool
		ids     []ids.SubscriptionId
		result  []subscriptions.Summary
		repoErr error
		wantErr bool
	}{
		{name: "lists all subscriptions", all: true, result: []subscriptions.Summary{{Id: "one"}}},
		{name: "lists selected subscriptions", ids: []ids.SubscriptionId{ids.NewSubscriptionId()}, result: []subscriptions.Summary{{Id: "selected"}}},
		{name: "wraps repository errors", repoErr: errors.New("query failed"), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &listRepositoryStub{result: tt.result, err: tt.repoErr}
			got, err := list.NewService(repo, repo).List(context.Background(), list.NewQuery(tt.all, tt.ids, criteria.PageRequest{Limit: 50}))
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
