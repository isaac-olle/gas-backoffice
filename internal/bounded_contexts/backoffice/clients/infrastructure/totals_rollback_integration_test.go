//go:build integration

package infrastructure_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	clientHandlers "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/application/_event_handlers"
	resourceHandlers "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/application/_event_handlers"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	pg "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/isaac-olle/gas-backoffice/test/integrationtest"
	"github.com/stretchr/testify/require"
)

type totalsFailingOnSubscription struct {
	repo  *pg.TotalsRepository
	table string
	err   error
}

func (r totalsFailingOnSubscription) Total(ctx context.Context, group, id string) (int64, error) {
	return r.repo.Total(ctx, r.table, group, id)
}

func (r totalsFailingOnSubscription) BySubscriptions(ctx context.Context, ids []string) (int64, error) {
	return r.repo.ByGroups(ctx, r.table, "subscription", ids)
}

func (r totalsFailingOnSubscription) Increment(ctx context.Context, group, id string) error {
	if group == "subscription" {
		return r.err
	}
	return r.repo.Increment(ctx, r.table, group, id)
}

func (r totalsFailingOnSubscription) Decrement(ctx context.Context, group, id string) error {
	if group == "subscription" {
		return r.err
	}
	return r.repo.Decrement(ctx, r.table, group, id)
}

func TestIntegrationGlobalTotalRollsBackWhenSubscriptionAdjustmentFails(t *testing.T) {
	pool := integrationtest.Postgres(t)
	uow := pg.NewPostgresUnitOfWork(pool)
	repo := pg.NewTotalsRepository(pool)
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
			return clientHandlers.NewIncrementClientTotalsOnClientCreated(totals, uow).
				Handle(ctx, backoffice.NewClientCreated("client", "name", "subscription"))
		}},
		{"client deleted", func(ctx context.Context) error {
			return clientHandlers.NewDecrementClientTotalsOnClientDeleted(totals, uow).
				Handle(ctx, backoffice.NewClientDeleted("client", "subscription"))
		}},
		{"resource created", func(ctx context.Context) error {
			return resourceHandlers.NewIncrementProtectedResourceTotalsOnProtectedResourceCreated(totals, uow).
				Handle(ctx, backoffice.NewProtectedResourceCreated("resource", "name", "subscription"))
		}},
		{"resource deleted", func(ctx context.Context) error {
			return resourceHandlers.NewDecrementProtectedResourceTotalsOnProtectedResourceDeleted(totals, uow).
				Handle(ctx, backoffice.NewProtectedResourceDeleted("resource", "subscription"))
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			require.ErrorIs(t, tt.handle(t.Context()), groupErr)
			total, err := totals.Total(t.Context(), "global", "")
			require.NoError(t, err)
			require.EqualValues(t, 10, total)
		})
	}
}
