package _event_handlers_test

import (
	"context"
	"errors"
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources"
	handlers "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/application/_event_handlers"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	"github.com/stretchr/testify/require"
)

type totalsSpy struct {
	protected_resources.TotalsRepository
	adjust func(context.Context, string, string, string) error
}

func (s totalsSpy) Increment(ctx context.Context, group, id string) error {
	return s.adjust(ctx, "increment", group, id)
}

func (s totalsSpy) Decrement(ctx context.Context, group, id string) error {
	return s.adjust(ctx, "decrement", group, id)
}

type totalsWork func(context.Context, func(context.Context) error) error

func (w totalsWork) Do(ctx context.Context, fn func(context.Context) error) error { return w(ctx, fn) }

func TestProtectedResourcesTotalsUseOneTransactionAndReturnGroupFailure(t *testing.T) {
	t.Parallel()

	for _, action := range []string{"increment", "decrement"} {
		t.Run(action, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			txCtx, cancel := context.WithCancel(ctx)
			defer cancel()
			groupErr := errors.New("subscription total update failed")
			var groups []string
			var calls int
			spy := totalsSpy{adjust: func(got context.Context, op, group, id string) error {
				require.Same(t, txCtx, got)
				require.Equal(t, action, op)
				groups = append(groups, group)
				if group == "subscription" {
					require.Equal(t, "subscription-id", id)
					return groupErr
				}
				require.Empty(t, id)
				return nil
			}}
			uow := totalsWork(func(got context.Context, fn func(context.Context) error) error {
				calls++
				require.Equal(t, ctx, got)
				return fn(txCtx)
			})
			var err error
			if action == "increment" {
				evt := backoffice.NewProtectedResourceCreated("id", "name", "subscription-id")
				err = handlers.NewIncrementProtectedResourceTotalsOnProtectedResourceCreated(spy, uow).Handle(ctx, evt)
			} else {
				evt := backoffice.NewProtectedResourceDeleted("id", "subscription-id")
				err = handlers.NewDecrementProtectedResourceTotalsOnProtectedResourceDeleted(spy, uow).Handle(ctx, evt)
			}
			require.ErrorIs(t, err, groupErr)
			require.Equal(t, []string{"global", "subscription"}, groups)
			require.Equal(t, 1, calls)
		})
	}
}
