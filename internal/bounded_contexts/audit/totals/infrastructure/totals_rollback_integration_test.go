//go:build integration

package infrastructure_test

import (
	"context"
	"errors"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals/infrastructure"
	"testing"

	"github.com/google/uuid"
	handlers "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals/application/event_handlers"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	pg "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/isaac-olle/gas-backoffice/test/integrationtest"
	"github.com/stretchr/testify/require"
)

type totalsFailingOnSubscription struct {
	repo  *infrastructure.TotalsRepository
	table string
	err   error
}

func (r totalsFailingOnSubscription) Total(ctx context.Context, _, group, id string) (int64, error) {
	return r.repo.Total(ctx, r.table, group, id)
}

func (r totalsFailingOnSubscription) Increment(ctx context.Context, _, group, id string) error {
	if group == "subscription" {
		return r.err
	}
	return r.repo.Increment(ctx, r.table, group, id)
}

func (r totalsFailingOnSubscription) Decrement(ctx context.Context, _, group, id string) error {
	if group == "subscription" {
		return r.err
	}
	return r.repo.Decrement(ctx, r.table, group, id)
}

func TestIntegrationGlobalTotalRollsBackWhenSubscriptionAdjustmentFails(t *testing.T) {
	pool := integrationtest.Postgres(t)
	uow := pg.NewPostgresUnitOfWork(pool)
	repo := infrastructure.NewTotalsRepository(pool)
	table := "integration_" + uuid.NewString()
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), "DELETE FROM backoffice.totals WHERE table_name = $1", table)
	})
	_, err := pool.Exec(t.Context(), `INSERT INTO backoffice.totals (table_name, group_type, group_id, total)
		VALUES ($1, 'global', '', 10)`, table)
	require.NoError(t, err)
	groupErr := errors.New("subscription total update failed")
	totals := totalsFailingOnSubscription{repo: repo, table: table, err: groupErr}

	for _, tt := range []struct {
		name   string
		handle func(context.Context) error
	}{
		{"client created", func(ctx context.Context) error {
			return handlers.NewIncrementClientTotalsOnClientCreated(totals, uow).
				Handle(ctx, backoffice.NewClientCreated("client", "name", "subscription"))
		}},
		{"client deleted", func(ctx context.Context) error {
			return handlers.NewDecrementClientTotalsOnClientDeleted(totals, uow).
				Handle(ctx, backoffice.NewClientDeleted("client", "subscription"))
		}},
		{"resource created", func(ctx context.Context) error {
			return handlers.NewIncrementProtectedResourceTotalsOnProtectedResourceCreated(totals, uow).
				Handle(ctx, backoffice.NewProtectedResourceCreated("resource", "name", "subscription"))
		}},
		{"resource deleted", func(ctx context.Context) error {
			return handlers.NewDecrementProtectedResourceTotalsOnProtectedResourceDeleted(totals, uow).
				Handle(ctx, backoffice.NewProtectedResourceDeleted("resource", "subscription"))
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			require.ErrorIs(t, tt.handle(t.Context()), groupErr)
			total, err := totals.Total(t.Context(), table, "global", "")
			require.NoError(t, err)
			require.EqualValues(t, 10, total)
		})
	}
}
