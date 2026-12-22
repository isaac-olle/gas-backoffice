package list_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/application/list"
	clientmocks "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/mocks"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type totalsStub struct {
	clients.TotalsRepository
	subscriptionIDs []string
}

func (r *totalsStub) BySubscriptions(_ context.Context, ids []string) (int64, error) {
	r.subscriptionIDs = ids
	return 7, nil
}

func TestList(t *testing.T) {
	t.Parallel()

	subscriptionId := ids.NewSubscriptionId()
	ownerFilter := func() *criteria.Criteria {
		return &criteria.Criteria{Filters: []criteria.Filter{
			{Field: "subscription_id", Operator: criteria.AnyOf, Value: []string{subscriptionId.String()}},
		}}
	}

	tests := []struct {
		desc       string
		wantFilter *criteria.Criteria
		repoErr    error
		wantCode   app_errors.ErrorCode
	}{
		{
			desc:       "filters clients by the owner subscription",
			wantFilter: ownerFilter(),
		},
		{
			desc:       "wraps repository errors",
			wantFilter: ownerFilter(),
			repoErr:    fmt.Errorf("db error"),
			wantCode:   clients.ErrClientsNotListed,
		},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()
			repo := clientmocks.NewMockRepository(t)
			expected := []*clients.Client{}
			page := criteria.PageRequest{Limit: 25}
			totals := &totalsStub{}
			tc.wantFilter.Page = &page
			repo.EXPECT().Matching(mock.Anything, *tc.wantFilter).Return(expected, tc.repoErr)

			result, err := list.NewService(repo, totals).List(context.Background(), list.NewQuery(subscriptionId, page))

			if tc.wantCode != "" {
				var appErr *app_errors.AppError
				require.ErrorAs(t, err, &appErr)
				assert.Equal(t, tc.wantCode, appErr.Code)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.wantFilter.Filters[0].Value, totals.subscriptionIDs)
			assert.Equal(t, criteria.Page[*clients.Client]{Items: expected, Total: 7}, result)
		})
	}
}
