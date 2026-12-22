package _event_handlers_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources"
	event_handlers "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/application/_event_handlers"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/domain_services"
	prmocks "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/mocks"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	ids2 "github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	backofficeevents "github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

func TestRemoveScopeIdOnScopeDeleted(t *testing.T) {
	t.Parallel()

	newHandler := func(repo *prmocks.MockRepository) *event_handlers.RemoveScopeIdOnScopeDeletedEventHandler {
		return event_handlers.NewRemoveScopeIdOnScopeDeletedEventHandler(domain_services.NewProtectedResourceFinder(repo), repo)
	}

	t.Run("removes scope id from protected resource scope ids and saves it", func(t *testing.T) {
		t.Parallel()
		repo := prmocks.NewMockRepository(t)
		pr := aPRForEventHandlers(t, ids2.NewSubscriptionId())
		prId, err := ids2.NewProtectedResourceIdFromString(pr.ToPrimitives().Id)
		require.NoError(t, err)
		scopeId := ids2.NewScopeId()
		pr.AddScopeId(scopeId)

		evt := backofficeevents.NewScopeDeleted(scopeId.String(), prId.String(), "00000000-0000-0000-0000-000000000001")

		repo.EXPECT().SearchByIdIncludingDeleted(mock.Anything, prId).Return(pr, false, nil)
		repo.EXPECT().Save(mock.Anything, pr).Return(nil)

		require.NoError(t, newHandler(repo).Handle(context.Background(), evt))
		assert.NotContains(t, pr.ToPrimitives().ScopeIds, scopeId.String())
	})

	errCases := []struct {
		desc      string
		evt       backofficeevents.ScopeDeleted
		setupRepo func(repo *prmocks.MockRepository)
		wantCode  app_errors.ErrorCode
	}{
		{
			desc:     "rejects invalid protected resource id in event",
			evt:      backofficeevents.NewScopeDeleted(ids2.NewScopeId().String(), "not-a-uuid", "00000000-0000-0000-0000-000000000001"),
			wantCode: protected_resources.ErrProtectedResourceNotFound,
		},
		{
			desc:     "rejects invalid scope id in event",
			evt:      backofficeevents.NewScopeDeleted("not-a-uuid", ids2.NewProtectedResourceId().String(), "00000000-0000-0000-0000-000000000001"),
			wantCode: protected_resources.ErrProtectedResourceNotFound,
		},
		{
			desc: "skips a soft-deleted protected resource",
			evt:  backofficeevents.NewScopeDeleted(ids2.NewScopeId().String(), ids2.NewProtectedResourceId().String(), "00000000-0000-0000-0000-000000000001"),
			setupRepo: func(repo *prmocks.MockRepository) {
				repo.EXPECT().SearchByIdIncludingDeleted(mock.Anything, mock.Anything).Return(aPRForEventHandlers(t, ids2.NewSubscriptionId()), true, nil)
			},
		},
		{
			desc: "reports a physically missing protected resource",
			evt:  backofficeevents.NewScopeDeleted(ids2.NewScopeId().String(), ids2.NewProtectedResourceId().String(), "00000000-0000-0000-0000-000000000001"),
			setupRepo: func(repo *prmocks.MockRepository) {
				repo.EXPECT().SearchByIdIncludingDeleted(mock.Anything, mock.Anything).Return(nil, false, nil)
			},
			wantCode: protected_resources.ErrProtectedResourceNotFound,
		},
		{
			desc: "maps concurrent modification to conflict",
			evt:  backofficeevents.NewScopeDeleted(ids2.NewScopeId().String(), ids2.NewProtectedResourceId().String(), "00000000-0000-0000-0000-000000000001"),
			setupRepo: func(repo *prmocks.MockRepository) {
				repo.EXPECT().SearchByIdIncludingDeleted(mock.Anything, mock.Anything).Return(aPRForEventHandlers(t, ids2.NewSubscriptionId()), false, nil)
				repo.EXPECT().Save(mock.Anything, mock.Anything).Return(persistance.ErrConcurrentModification)
			},
			wantCode: protected_resources.ErrProtectedResourceConcurrentModification,
		},
		{
			desc: "wraps repository save failure",
			evt:  backofficeevents.NewScopeDeleted(ids2.NewScopeId().String(), ids2.NewProtectedResourceId().String(), "00000000-0000-0000-0000-000000000001"),
			setupRepo: func(repo *prmocks.MockRepository) {
				repo.EXPECT().SearchByIdIncludingDeleted(mock.Anything, mock.Anything).Return(aPRForEventHandlers(t, ids2.NewSubscriptionId()), false, nil)
				repo.EXPECT().Save(mock.Anything, mock.Anything).Return(fmt.Errorf("db error"))
			},
			wantCode: protected_resources.ErrProtectedResourceNotSaved,
		},
	}
	for _, tc := range errCases {
		tc := tc
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()
			repo := prmocks.NewMockRepository(t)
			if tc.setupRepo != nil {
				tc.setupRepo(repo)
			}
			err := newHandler(repo).Handle(context.Background(), tc.evt)
			if tc.wantCode == "" {
				require.NoError(t, err)
				return
			}
			assertErrCode(t, err, tc.wantCode)
		})
	}
}
