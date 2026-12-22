package pull_failed_events_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	pull "github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/application/pull_failed_events"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	userManagerEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/user_manager"
	"github.com/isaac-olle/gas-backoffice/internal/shared/logger"
	"github.com/stretchr/testify/require"
)

type failedRepository struct {
	deliveries []*event.FailedEvent
	cutoff     time.Time
	bounds     []time.Time
	err        error
	pulls      int
}

func (r *failedRepository) ReplayCutoff(context.Context) (time.Time, error) { return r.cutoff, nil }

func (r *failedRepository) Pull(_ context.Context, cutoff time.Time) (*event.FailedEvent, error) {
	r.pulls++
	r.bounds = append(r.bounds, cutoff)
	if r.err != nil || len(r.deliveries) == 0 {
		return nil, r.err
	}
	delivery := r.deliveries[0]
	r.deliveries = r.deliveries[1:]
	return delivery, nil
}

func (*failedRepository) RecordFailure(context.Context, event.Event, string, error) error {
	panic("unexpected RecordFailure")
}

type senderFunc func(context.Context, event.Event, event.Subscriber, func(error)) error

func (f senderFunc) SendToSubscriber(ctx context.Context, evt event.Event, sub event.Subscriber, done func(error)) error {
	return f(ctx, evt, sub, done)
}

type failoverFunc func(context.Context, event.Event, string, error) error

func (f failoverFunc) ManageEvent(ctx context.Context, evt event.Event, id string, err error) error {
	return f(ctx, evt, id, err)
}

func TestPullFailedDelivery(t *testing.T) {
	t.Parallel()

	readErr := errors.New("cannot pull delivery")
	scheduleErr := errors.New("cannot schedule delivery")
	handlerErr := errors.New("subscriber failed")
	for _, tt := range []struct {
		name        string
		empty       bool
		readErr     error
		missing     bool
		scheduleErr error
		handlerErr  error
		wantSend    bool
		wantFailure bool
	}{
		{name: "delivers only to the failed subscriber", wantSend: true},
		{name: "no pending delivery", empty: true},
		{name: "repository failure", readErr: readErr},
		{name: "missing subscriber", missing: true, wantFailure: true},
		{name: "rejected by sender", scheduleErr: scheduleErr, wantSend: true, wantFailure: true},
		{name: "subscriber failure", handlerErr: handlerErr, wantSend: true, wantFailure: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			evt := userManagerEvents.NewSubscriptionMemberRemoved("subscription", "user")
			author := &vo.UserAuthor{Id: ids.NewUserId(), Role: vo.SystemAdministratorRole}
			delivery := &event.FailedEvent{Event: evt, SubscriberID: "target", Author: author}
			repo := &failedRepository{deliveries: []*event.FailedEvent{delivery}, err: tt.readErr}
			if tt.empty {
				repo.deliveries = nil
			}
			registry := infrastructure.NewInMemorySubscriberRegistry()
			handler := func(context.Context, userManagerEvents.SubscriptionMemberRemoved) error { return nil }
			require.NoError(t, registry.Register(event.NewInMemorySubscriber("other", handler)))
			target := event.NewInMemorySubscriber("target", handler)
			if !tt.missing {
				require.NoError(t, registry.Register(target))
			}

			var sent, failed int
			sender := senderFunc(func(ctx context.Context, got event.Event, sub event.Subscriber, done func(error)) error {
				sent++
				require.Same(t, target, sub)
				require.Equal(t, evt.Id(), got.Id())
				gotAuthor, ok := vo.AuthorFromContext(ctx)
				require.True(t, ok)
				require.Equal(t, author.ToPrimitives(), gotAuthor.ToPrimitives())
				if tt.scheduleErr != nil {
					return tt.scheduleErr
				}
				done(tt.handlerErr)
				return nil
			})
			failover := failoverFunc(func(ctx context.Context, got event.Event, subscriberID string, cause error) error {
				failed++
				require.Equal(t, evt.Id(), got.Id())
				require.Equal(t, "target", subscriberID)
				gotAuthor, ok := vo.AuthorFromContext(ctx)
				require.True(t, ok)
				require.Equal(t, author.ToPrimitives(), gotAuthor.ToPrimitives())
				switch {
				case tt.missing:
					_, err := registry.FindByID(evt.Type(), "target")
					require.EqualError(t, cause, err.Error())
				case tt.scheduleErr != nil:
					require.ErrorIs(t, cause, tt.scheduleErr)
				default:
					require.ErrorIs(t, cause, tt.handlerErr)
				}
				return nil
			})

			pull.NewService(repo, registry, sender, failover, logger.DummyLogger{}).Pull(t.Context())
			if tt.empty || tt.readErr != nil {
				require.Equal(t, 1, repo.pulls)
			} else {
				require.Equal(t, 2, repo.pulls)
			}
			require.LessOrEqual(t, sent, 1)
			require.LessOrEqual(t, failed, 1)
			require.Equal(t, tt.wantSend, sent == 1)
			require.Equal(t, tt.wantFailure, failed == 1)
		})
	}
}

func TestPullSchedulesEveryDeliveryWithTheSameCutoff(t *testing.T) {
	t.Parallel()
	first := userManagerEvents.NewSubscriptionMemberRemoved("subscription", "first")
	second := userManagerEvents.NewSubscriptionMemberRemoved("subscription", "second")
	repo := &failedRepository{
		cutoff: time.Unix(100, 0),
		deliveries: []*event.FailedEvent{
			{Event: first, SubscriberID: "target"},
			{Event: second, SubscriberID: "target"},
		},
	}
	registry := infrastructure.NewInMemorySubscriberRegistry()
	require.NoError(t, registry.Register(event.NewInMemorySubscriber("target", func(context.Context, userManagerEvents.SubscriptionMemberRemoved) error {
		return nil
	})))
	var scheduled []string
	sender := senderFunc(func(_ context.Context, evt event.Event, sub event.Subscriber, _ func(error)) error {
		require.Equal(t, "target", sub.ID())
		scheduled = append(scheduled, evt.Id())
		return nil
	})

	pull.NewService(repo, registry, sender, nil, logger.DummyLogger{}).Pull(t.Context())
	require.Equal(t, []string{first.Id(), second.Id()}, scheduled)
	require.Equal(t, []time.Time{repo.cutoff, repo.cutoff, repo.cutoff}, repo.bounds)
}
