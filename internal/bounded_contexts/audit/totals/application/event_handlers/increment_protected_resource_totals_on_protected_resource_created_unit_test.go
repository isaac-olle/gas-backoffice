package event_handlers_test

import (
	"context"
	"errors"
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals"
	handlers "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals/application/event_handlers"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIncrementProtectedResourceTotalsOnProtectedResourceCreated(t *testing.T) {
	t.Parallel()

	t.Run("adjusts the global and subscription counters in one transaction", func(t *testing.T) {
		t.Parallel()
		txCtx, cancel := context.WithCancel(t.Context())
		defer cancel()
		spy := &totalsSpy{}
		uow := &unitOfWork{txCtx: txCtx}

		err := handlers.NewIncrementProtectedResourceTotalsOnProtectedResourceCreated(spy, uow).Handle(t.Context(), backoffice.NewProtectedResourceCreated("id", "name", "subscription-id"))

		require.NoError(t, err)
		assert.Equal(t, 1, uow.calls)
		assert.Equal(t, []adjustment{
			{"increment", totals.TableProtectedResources, totals.GroupGlobal, ""},
			{"increment", totals.TableProtectedResources, totals.GroupSubscription, "subscription-id"},
		}, spy.got)
		for _, ctx := range spy.gotCtx {
			assert.Same(t, txCtx, ctx)
		}
	})

	t.Run("returns the subscription counter failure", func(t *testing.T) {
		t.Parallel()
		groupErr := errors.New("subscription total update failed")
		spy := &totalsSpy{failGroup: totals.GroupSubscription, err: groupErr}

		err := handlers.NewIncrementProtectedResourceTotalsOnProtectedResourceCreated(spy, &unitOfWork{txCtx: t.Context()}).Handle(t.Context(), backoffice.NewProtectedResourceCreated("id", "name", "subscription-id"))

		require.ErrorIs(t, err, groupErr)
	})
}
