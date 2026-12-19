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
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	sharedDomainServices "github.com/isaac-olle/gas-backoffice/internal/shared/domain_services"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type totalsStub struct {
	protected_resources.TotalsRepository
	subscriptionIDs []string
}

func (r *totalsStub) Total(context.Context, string, string) (int64, error) { return 11, nil }

func (r *totalsStub) BySubscriptions(_ context.Context, ids []string) (int64, error) {
	r.subscriptionIDs = ids
	return 7, nil
}

func TestList(t *testing.T) {
	t.Parallel()

	subscriptionId := ids.NewSubscriptionId()
	subscriptionAuthor, err := vo.NewUserAuthorWithMemberships(ids.NewUserId().String(), ids.NewUserId().String(), vo.SubscriptionUserRole,
		[]vo.SubscriptionMembership{{SubscriptionId: subscriptionId, SubscriptionRole: vo.UserSubscriptionRole}})
	require.NoError(t, err)
	adminId := ids.NewUserId()
	systemAuthor, err := vo.NewUserAuthorFromString(adminId.String(), adminId.String(), vo.SystemAdministratorRole)
	require.NoError(t, err)

	tests := []struct {
		desc       string
		author     *vo.UserAuthor
		wantFilter *criteria.Criteria
		repoErr    error
		wantCode   app_errors.ErrorCode
	}{
		{
			desc:   "filters a subscription caller by allowed subscription ids",
			author: subscriptionAuthor,
			wantFilter: &criteria.Criteria{Filters: []criteria.Filter{
				{Field: "subscription_id", Operator: criteria.AnyOf, Value: []string{subscriptionId.String()}},
			}},
		},
		{
			desc:       "returns every protected resource for a system administrator without filtering",
			author:     systemAuthor,
			wantFilter: &criteria.Criteria{},
		},
		{
			desc:     "rejects a missing author",
			author:   nil,
			wantCode: "MISSING_AUTHOR",
		},
		{
			desc:       "wraps repository errors",
			author:     systemAuthor,
			wantFilter: &criteria.Criteria{},
			repoErr:    fmt.Errorf("db error"),
			wantCode:   protected_resources.ErrProtectedResourcesNotListed,
		},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()
			repo := prmocks.NewMockRepository(t)
			expected := []*protected_resources.ProtectedResource{}
			page := criteria.PageRequest{Limit: 25}
			totals := &totalsStub{}
			if tc.wantFilter != nil {
				tc.wantFilter.Page = &page
				repo.EXPECT().Matching(mock.Anything, *tc.wantFilter).Return(expected, tc.repoErr)
			}

			result, err := list.NewService(repo, sharedDomainServices.NewSubscriptionAuthorizer(), totals).List(context.Background(), list.NewQuery(tc.author, page))

			if tc.wantCode != "" {
				if appErr, ok := err.(*app_errors.AppError); ok {
					assert.Equal(t, tc.wantCode, appErr.Code)
				} else {
					require.Error(t, err)
				}
				return
			}
			require.NoError(t, err)
			wantTotal := int64(11)
			if len(tc.wantFilter.Filters) != 0 {
				wantTotal = 7
				assert.Equal(t, tc.wantFilter.Filters[0].Value, totals.subscriptionIDs)
			}
			assert.Equal(t, criteria.Page[*protected_resources.ProtectedResource]{Items: expected, Total: wantTotal}, result)
		})
	}
}
