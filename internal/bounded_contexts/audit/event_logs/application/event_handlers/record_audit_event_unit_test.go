package _event_handlers_test

import (
	"context"
	"errors"
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/event_logs"
	handlers "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/event_logs/application/event_handlers"
	userManagerEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/user_manager"
	"github.com/stretchr/testify/require"
)

type auditRows struct {
	event_logs.Repository
	save func(context.Context, event_logs.EventLog) (bool, error)
}

func (r auditRows) Save(ctx context.Context, row event_logs.EventLog) (bool, error) {
	return r.save(ctx, row)
}

type auditTotal struct {
	event_logs.TotalsRepository
	increment func(context.Context, string, string) error
}

func (r auditTotal) Increment(ctx context.Context, groupType, groupID string) error {
	return r.increment(ctx, groupType, groupID)
}

type auditWork func(context.Context, func(context.Context) error) error

func (w auditWork) Do(ctx context.Context, fn func(context.Context) error) error { return w(ctx, fn) }

func TestRecordAuditEventCountsOnlyNewRowsInTheSameUnitOfWork(t *testing.T) {
	t.Parallel()

	saveErr := errors.New("cannot save audit row")
	incrementErr := errors.New("cannot increment audit total")
	for _, tt := range []struct {
		name        string
		inserted    bool
		saveErr     error
		totalErr    error
		increments  int
		expectedErr error
	}{
		{name: "new row", inserted: true, increments: 1},
		{name: "duplicate row"},
		{name: "insert fails", saveErr: saveErr, expectedErr: saveErr},
		{name: "increment fails", inserted: true, totalErr: incrementErr, increments: 1, expectedErr: incrementErr},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			txCtx, cancel := context.WithCancel(ctx)
			defer cancel()
			evt := userManagerEvents.NewSubscriptionMemberRemoved("subscription", "user")
			var saves, increments, units int
			repo := auditRows{save: func(got context.Context, row event_logs.EventLog) (bool, error) {
				saves++
				require.Same(t, txCtx, got)
				require.Equal(t, evt.Id(), row.EventId)
				return tt.inserted, tt.saveErr
			}}
			total := auditTotal{increment: func(got context.Context, groupType, groupID string) error {
				increments++
				require.Same(t, txCtx, got)
				require.Equal(t, "global", groupType)
				require.Empty(t, groupID)
				return tt.totalErr
			}}
			uow := auditWork(func(got context.Context, run func(context.Context) error) error {
				units++
				require.Equal(t, ctx, got)
				return run(txCtx)
			})

			err := handlers.NewRecordAuditEvent(repo, total, uow).Handle(ctx, evt)
			require.ErrorIs(t, err, tt.expectedErr)
			require.Equal(t, 1, saves)
			require.Equal(t, 1, units)
			require.Equal(t, tt.increments, increments)
		})
	}
}
