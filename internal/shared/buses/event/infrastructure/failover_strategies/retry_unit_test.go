package failover_strategies_test

import (
	"context"
	"errors"
	"testing"

	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/infrastructure/failover_strategies"
	userManagerEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/user_manager"
	"github.com/stretchr/testify/require"
)

type recordFailureFunc func(context.Context, string, string, int, error) error

func (f recordFailureFunc) RecordFailure(ctx context.Context, eventID, subscriberID string, attempt int, cause error) error {
	return f(ctx, eventID, subscriberID, attempt, cause)
}

type retrySenderFunc func(context.Context, event.Event, event.Subscriber, func(error)) error

func (f retrySenderFunc) SendToSubscriber(ctx context.Context, evt event.Event, sub event.Subscriber, done func(error)) error {
	return f(ctx, evt, sub, done)
}

type strategyFunc func(context.Context, event.Event, string, error) error

func (f strategyFunc) ManageEvent(ctx context.Context, evt event.Event, id string, cause error) error {
	return f(ctx, evt, id, cause)
}

func TestRetryStopsWhenRecordingFails(t *testing.T) {
	t.Parallel()

	evt := userManagerEvents.NewSubscriptionMemberRemoved("subscription", "user")
	cause := errors.New("subscriber failed")
	recordErr := errors.New("cannot record failure")
	var attempts []int
	repo := recordFailureFunc(func(_ context.Context, eventID, subscriberID string, attempt int, got error) error {
		require.Equal(t, evt.Id(), eventID)
		require.Equal(t, "audit", subscriberID)
		require.ErrorIs(t, got, cause)
		attempts = append(attempts, attempt)
		return recordErr
	})
	retry := failover_strategies.NewRetry(1, 0, repo, nil, nil, nil, nil)

	require.ErrorIs(t, retry.ManageEvent(t.Context(), evt, "audit", cause), recordErr)
	require.ErrorIs(t, retry.ManageEvent(t.Context(), evt, "audit", cause), recordErr)
	require.Equal(t, []int{1, 1}, attempts)
}

func TestRetryReportsClosedSenderToFinalFailoverAfterFailedAttempt(t *testing.T) {
	t.Parallel()

	evt := userManagerEvents.NewSubscriptionMemberRemoved("subscription", "user")
	sub := event.NewInMemorySubscriber("audit", func(context.Context, userManagerEvents.SubscriptionMemberRemoved) error {
		return nil
	})
	registry := infrastructure.NewInMemorySubscriberRegistry()
	require.NoError(t, registry.Register(sub))
	var attempts []int
	repo := recordFailureFunc(func(_ context.Context, _, _ string, attempt int, _ error) error {
		attempts = append(attempts, attempt)
		return nil
	})
	var complete func(error)
	var sent int
	sender := retrySenderFunc(func(_ context.Context, got event.Event, target event.Subscriber, done func(error)) error {
		require.Equal(t, evt.Id(), got.Id())
		require.Same(t, sub, target)
		sent++
		if sent == 2 {
			return infrastructure.ErrEventBusClosed
		}
		complete = done
		return nil
	})
	var reported []error
	final := strategyFunc(func(_ context.Context, got event.Event, id string, cause error) error {
		require.Equal(t, evt.Id(), got.Id())
		require.Equal(t, sub.ID(), id)
		reported = append(reported, cause)
		return nil
	})
	retry := failover_strategies.NewRetry(2, 0, repo, registry, sender, nil, final)

	require.NoError(t, retry.ManageEvent(t.Context(), evt, sub.ID(), errors.New("initial attempt failed")))
	require.NotNil(t, complete)
	complete(errors.New("retry failed"))
	require.Equal(t, []int{1, 2}, attempts)
	require.Len(t, reported, 1)
	require.ErrorIs(t, reported[0], infrastructure.ErrEventBusClosed)
}
