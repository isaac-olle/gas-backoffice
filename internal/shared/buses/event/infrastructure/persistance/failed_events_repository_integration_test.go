//go:build integration

package persistance_test

import (
	"context"
	"errors"
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	pull "github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/application/pull_failed_events"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/infrastructure/failover_strategies"
	eventpg "github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/infrastructure/persistance"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	userManagerEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/user_manager"
	"github.com/isaac-olle/gas-backoffice/internal/shared/logger"
	pg "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/isaac-olle/gas-backoffice/test/integrationtest"
	"github.com/stretchr/testify/require"
)

func TestIntegrationFailedEventsPullsEachSubscriberInFailureOrder(t *testing.T) {
	pool := integrationtest.Postgres(t)
	tx, err := pool.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback(context.Background()) })
	ctx := pg.ContextWithTx(t.Context(), tx)

	builders := event.NewBuilderRegistry()
	builders.Register(userManagerEvents.SubscriptionMemberRemovedType, userManagerEvents.NewSubscriptionMemberRemovedBuilder())
	repo := eventpg.NewPostgresFailedEventsRepository(pool, builders)
	authorID := ids.NewUserId()
	raw := userManagerEvents.NewSubscriptionMemberRemoved(ids.NewSubscriptionId().String(), ids.NewUserId().String()).Primitives()
	evt, err := builders.Build(raw)
	require.NoError(t, err)

	// The author the event was published with travels in the delivery context, not in the event.
	ctx = vo.WithAuthor(ctx, &vo.UserAuthor{Id: authorID, Role: vo.SystemAdministratorRole})
	cause := errors.New("subscriber failed")
	require.NoError(t, repo.RecordFailure(ctx, evt, "a-later", cause))
	require.NoError(t, repo.RecordFailure(ctx, evt, "z-earlier", cause))
	// Fixed timestamps make the ordering assertion independent of insertion order and clock precision.
	_, err = tx.Exec(ctx, `
		UPDATE events.failed_events
		SET failed_at = CASE WHEN subscriber_id = 'z-earlier'
			THEN '1900-01-01'::timestamptz ELSE '1900-01-02'::timestamptz END
		WHERE event_id = $1`, evt.Id())
	require.NoError(t, err)

	cutoff, err := repo.ReplayCutoff(ctx)
	require.NoError(t, err)
	for _, id := range []string{"z-earlier", "a-later"} {
		delivery, pullErr := repo.Pull(ctx, cutoff)
		require.NoError(t, pullErr)
		require.NotNil(t, delivery)
		require.Equal(t, id, delivery.SubscriberID)
		require.Equal(t, evt.Id(), delivery.Event.Id())
		require.Equal(t, evt.Data(), delivery.Event.Data())
		require.NotNil(t, delivery.Author)
		require.Equal(t, authorID, delivery.Author.Id)
		require.Equal(t, vo.SystemAdministratorRole, delivery.Author.Role)
	}
	var remaining int
	require.NoError(t, tx.QueryRow(ctx, "SELECT count(*) FROM events.failed_events WHERE event_id = $1", evt.Id()).Scan(&remaining))
	require.Zero(t, remaining)
}

type immediateReplaySender struct{}

func (immediateReplaySender) SendToSubscriber(ctx context.Context, evt event.Event, sub event.Subscriber, done func(error)) error {
	done(sub.On(ctx, evt))
	return nil
}

func TestIntegrationFailedEventsReplayDrainsQueueAndDefersNewFailures(t *testing.T) {
	pool := integrationtest.Postgres(t)
	tx, err := pool.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback(context.Background()) })
	ctx := pg.ContextWithTx(t.Context(), tx)
	builders := event.NewBuilderRegistry()
	builders.Register(userManagerEvents.SubscriptionMemberRemovedType, userManagerEvents.NewSubscriptionMemberRemovedBuilder())
	repo := eventpg.NewPostgresFailedEventsRepository(pool, builders)
	registry := infrastructure.NewInMemorySubscriberRegistry()
	first := userManagerEvents.NewSubscriptionMemberRemoved(ids.NewSubscriptionId().String(), ids.NewUserId().String())
	second := userManagerEvents.NewSubscriptionMemberRemoved(ids.NewSubscriptionId().String(), ids.NewUserId().String())
	handlerErr := errors.New("first delivery failed again")
	var scheduled []string
	require.NoError(t, registry.Register(event.NewInMemorySubscriber("first", func(_ context.Context, evt userManagerEvents.SubscriptionMemberRemoved) error {
		require.Equal(t, first.Id(), evt.Id())
		scheduled = append(scheduled, "first")
		if len(scheduled) == 1 {
			return handlerErr
		}
		return nil
	})))
	require.NoError(t, registry.Register(event.NewInMemorySubscriber("second", func(_ context.Context, evt userManagerEvents.SubscriptionMemberRemoved) error {
		require.Equal(t, second.Id(), evt.Id())
		scheduled = append(scheduled, "second")
		return nil
	})))
	require.NoError(t, repo.RecordFailure(ctx, first, "first", handlerErr))
	require.NoError(t, repo.RecordFailure(ctx, second, "second", handlerErr))
	_, err = tx.Exec(ctx, `UPDATE events.failed_events
		SET failed_at = CASE WHEN event_id = $1
			THEN '1900-01-01'::timestamptz ELSE '1900-01-02'::timestamptz END
		WHERE event_id IN ($1, $2)`, first.Id(), second.Id())
	require.NoError(t, err)

	service := pull.NewService(repo, registry, immediateReplaySender{}, failover_strategies.NewSaveFailed(repo), logger.DummyLogger{})
	service.Pull(ctx)
	require.Equal(t, []string{"first", "second"}, scheduled)
	var remaining int
	require.NoError(t, tx.QueryRow(ctx, "SELECT count(*) FROM events.failed_events WHERE event_id = $1", first.Id()).Scan(&remaining))
	require.Equal(t, 1, remaining)

	service.Pull(ctx)
	require.Equal(t, []string{"first", "second", "first"}, scheduled)
	require.NoError(t, tx.QueryRow(ctx, "SELECT count(*) FROM events.failed_events WHERE event_id IN ($1, $2)", first.Id(), second.Id()).Scan(&remaining))
	require.Zero(t, remaining)
}
