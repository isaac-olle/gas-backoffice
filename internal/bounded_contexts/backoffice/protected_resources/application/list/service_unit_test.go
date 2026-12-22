package list_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/application/list"
	prmocks "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/mocks"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type totalsStub struct {
	protected_resources.TotalsRepository
	subscriptionIDs []string
	err             error
}

func (r *totalsStub) BySubscriptions(_ context.Context, ids []string) (int64, error) {
	r.subscriptionIDs = ids
	return 7, r.err
}

func TestList(t *testing.T) {
	t.Parallel()

	tests := []struct {
		desc      string
		repoErr   error
		totalsErr error
		wantCode  app_errors.ErrorCode
	}{
		{desc: "filters by the owner subscription and returns its total"},
		{desc: "wraps repository errors", repoErr: fmt.Errorf("db error"), wantCode: protected_resources.ErrProtectedResourcesNotListed},
		{desc: "wraps totals errors", totalsErr: fmt.Errorf("db error"), wantCode: protected_resources.ErrProtectedResourcesNotListed},
	}
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()
			owner := ids.NewSubscriptionId()
			repo := prmocks.NewMockRepository(t)
			expected := []*protected_resources.ProtectedResource{}
			page := criteria.PageRequest{Limit: 25}
			totals := &totalsStub{err: tc.totalsErr}
			wantFilter := criteria.Criteria{Page: &page, Filters: []criteria.Filter{
				{Field: "subscription_id", Operator: criteria.AnyOf, Value: []string{owner.String()}},
			}}
			repo.EXPECT().Matching(mock.Anything, wantFilter).Return(expected, tc.repoErr)

			result, err := list.NewService(repo, totals).List(context.Background(), list.NewQuery(owner, page))

			if tc.wantCode != "" {
				var appErr *app_errors.AppError
				require.ErrorAs(t, err, &appErr)
				assert.Equal(t, tc.wantCode, appErr.Code)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, []string{owner.String()}, totals.subscriptionIDs)
			assert.Equal(t, criteria.Page[*protected_resources.ProtectedResource]{Items: expected, Total: 7}, result)
		})
	}
}
