package infrastructure_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/infrastructure/failover_strategies"
	userManagerEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/user_manager"
	"github.com/isaac-olle/gas-backoffice/internal/shared/logger"
	"github.com/isaac-olle/gas-backoffice/internal/shared/workers"
	"github.com/stretchr/testify/require"
)

type failedEventsFunc func(context.Context, event.Event, string, error) error

type subscriberErrorsNoop struct{}

func (subscriberErrorsNoop) RecordFailure(context.Context, string, string, int, error) error {
	return nil
}

func newInMemoryBus(
	subscribers map[event.Type][]event.Subscriber, pool *workers.Pool,
	failed event.FailedEventsRepository, maxRetries int, retryDelay time.Duration, log logger.Logger,
) (*infrastructure.InMemoryEventBus, *infrastructure.InMemorySubscriberRegistry) {
	registry := infrastructure.NewInMemorySubscriberRegistry()
	for _, typedSubscribers := range subscribers {
		for _, subscriber := range typedSubscribers {
			if err := registry.Register(subscriber); err != nil {
				panic(err)
			}
		}
	}
	finalFailover := failover_strategies.NewFinalFailover(log)
	sender := infrastructure.NewInMemorySubscriberSender(pool)
	saveFailed := failover_strategies.NewSaveFailed(failed)
	failover := failover_strategies.NewRetry(maxRetries, retryDelay, subscriberErrorsNoop{}, registry, sender, saveFailed, finalFailover)
	bus := infrastructure.NewInMemoryEventBus(registry, sender, failover, finalFailover)
	return bus, registry
}

func (f failedEventsFunc) RecordFailure(ctx context.Context, evt event.Event, subscriberID string, cause error) error {
	return f(ctx, evt, subscriberID, cause)
}

func (failedEventsFunc) ReplayCutoff(context.Context) (time.Time, error) { return time.Time{}, nil }

func (failedEventsFunc) Pull(context.Context, time.Time) (*event.FailedEvent, error) { return nil, nil }

func TestInMemoryAddSubscriberReceivesEveryEventType(t *testing.T) {
	t.Parallel()

	bus, registry := newInMemoryBus(nil, workers.NewPool(2), nil, 0, 0, logger.DummyLogger{})
	received := make(chan event.Type, 2)
	require.NoError(t, registry.Register(event.NewInMemoryAddSubscriber("audit", func(_ context.Context, e event.Event) error {
		received <- e.Type()
		return nil
	})))

	created := userManagerEvents.NewSubscriptionMemberAdded("subscription", "user", "member")
	removed := userManagerEvents.NewSubscriptionMemberRemoved("subscription", "user")
	require.NoError(t, bus.Publish(t.Context(), []event.Event{created, removed}))
	require.NoError(t, bus.GracefulStop(t.Context()))
	require.Len(t, received, 2)
	require.ElementsMatch(t, []event.Type{created.Type(), removed.Type()}, []event.Type{<-received, <-received})
}

func TestInMemoryPublishesWithoutWaitingAndRecordsOnlyExhaustedRetries(t *testing.T) {
	t.Parallel()

	firstFailure := errors.New("first subscriber failed")
	secondFailure := errors.New("second subscriber failed")
	release := make(chan struct{})
	firstStarted, secondStarted := make(chan struct{}), make(chan struct{})
	firstRetried := make(chan struct{})
	firstCalls, secondCalls := 0, 0
	recorded := make(chan error, 1)
	evt := userManagerEvents.NewSubscriptionMemberRemoved("subscription", "user")
	failed := failedEventsFunc(func(_ context.Context, failedEvent event.Event, _ string, err error) error {
		if failedEvent.Id() == evt.Id() {
			recorded <- err
		}
		return nil
	})
	bus, registry := newInMemoryBus(nil, workers.NewPool(2), failed, 2, 0, logger.DummyLogger{})
	require.NoError(t, registry.Register(event.NewInMemorySubscriber("first", func(ctx context.Context, _ userManagerEvents.SubscriptionMemberRemoved) error {
		firstCalls++
		if firstCalls == 1 {
			close(firstStarted)
			<-release
			return firstFailure
		}
		close(firstRetried)
		return nil
	})))
	require.NoError(t, registry.Register(event.NewInMemorySubscriber("second", func(context.Context, userManagerEvents.SubscriptionMemberRemoved) error {
		secondCalls++
		if secondCalls == 1 {
			close(secondStarted)
			<-release
		}
		return secondFailure
	})))
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	published := make(chan error, 1)
	go func() { published <- bus.Publish(ctx, []event.Event{evt}) }()

	for _, ready := range []<-chan struct{}{firstStarted, secondStarted} {
		select {
		case <-ready:
		case <-ctx.Done():
			close(release)
			t.Fatal("both subscribers should start while handlers are blocked")
		}
	}
	select {
	case err := <-published:
		close(release)
		require.NoError(t, err)
	case <-ctx.Done():
		close(release)
		t.Fatal("Publish waited for the subscribers")
	}
	select {
	case <-firstRetried:
	case <-ctx.Done():
		t.Fatal("first subscriber was not retried")
	}
	var recordedErr error
	select {
	case recordedErr = <-recorded:
	case <-ctx.Done():
		t.Fatal("exhausted subscriber failure was not recorded")
	}
	require.NoError(t, bus.GracefulStop(t.Context()))

	require.Equal(t, 2, firstCalls)
	require.Equal(t, 3, secondCalls)
	require.ErrorIs(t, recordedErr, secondFailure)
	require.NotErrorIs(t, recordedErr, firstFailure)
}

func TestInMemoryShutdownRejectsPublicationsAndWaitsForAcceptedDeliveries(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		bus, registry := newInMemoryBus(nil, workers.NewPool(1), nil, 0, 0, logger.DummyLogger{})
		release := make(chan struct{})
		received := make(chan string, 3)
		require.NoError(t, registry.Register(event.NewInMemoryAddSubscriber("audit", func(_ context.Context, evt event.Event) error {
			<-release
			received <- evt.Id()
			return nil
		})))
		first := userManagerEvents.NewSubscriptionMemberRemoved("subscription", "first")
		second := userManagerEvents.NewSubscriptionMemberRemoved("subscription", "second")
		ctx, cancel := context.WithCancel(t.Context())
		require.NoError(t, bus.Publish(ctx, []event.Event{first, second}))
		cancel()

		shutdownDone := make(chan error, 1)
		go func() { shutdownDone <- bus.GracefulStop(t.Context()) }()
		synctest.Wait()
		returnedEarly := false
		var shutdownErr error
		select {
		case shutdownErr = <-shutdownDone:
			returnedEarly = true
		default:
		}
		late := userManagerEvents.NewSubscriptionMemberRemoved("subscription", "late")
		publishErr := bus.Publish(t.Context(), []event.Event{late})
		close(release)
		require.False(t, returnedEarly, "shutdown returned before accepted deliveries finished: %v", shutdownErr)
		require.NoError(t, <-shutdownDone)
		require.ErrorIs(t, publishErr, infrastructure.ErrEventBusClosed)
		require.Len(t, received, 2)
		require.ElementsMatch(t, []string{first.Id(), second.Id()}, []string{<-received, <-received})
		require.ErrorIs(t, bus.Publish(t.Context(), []event.Event{late}), infrastructure.ErrEventBusClosed)
		require.NoError(t, bus.GracefulStop(t.Context()))
	})
}

func TestInMemoryShutdownRejectsEventsImmediately(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		bus, registry := newInMemoryBus(nil, workers.NewPool(1), nil,
			0, 0, logger.DummyLogger{})
		release := make(chan struct{})
		require.NoError(t, registry.Register(event.NewInMemorySubscriber("audit", func(context.Context, userManagerEvents.SubscriptionMemberRemoved) error {
			<-release
			return nil
		})))
		shutdownDone := make(chan error, 1)
		go func() { shutdownDone <- bus.GracefulStop(t.Context()) }()
		synctest.Wait()
		evt := userManagerEvents.NewSubscriptionMemberRemoved("subscription", "user")
		require.ErrorIs(t, bus.Publish(t.Context(), []event.Event{evt}), infrastructure.ErrEventBusClosed)
		require.NoError(t, <-shutdownDone)
		close(release)
	})
}

func TestInMemoryShutdownWaitsForFailureWriteInProgress(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		writing := make(chan string, 1)
		allowWrite := make(chan struct{})
		writeFailure := errors.New("database unavailable")
		failed := failedEventsFunc(func(_ context.Context, _ event.Event, subscriberID string, _ error) error {
			writing <- subscriberID
			<-allowWrite
			return writeFailure
		})
		bus, registry := newInMemoryBus(nil, workers.NewPool(1), failed,
			3, time.Hour, logger.DummyLogger{})
		attempts := 0
		require.NoError(t, registry.Register(event.NewInMemorySubscriber("audit", func(context.Context, userManagerEvents.SubscriptionMemberRemoved) error {
			attempts++
			return errors.New("audit unavailable")
		})))
		evt := userManagerEvents.NewSubscriptionMemberRemoved("subscription", "user")
		require.NoError(t, bus.Publish(t.Context(), []event.Event{evt}))
		require.Equal(t, "audit", <-writing)
		shutdownDone := make(chan error, 1)
		go func() { shutdownDone <- bus.GracefulStop(t.Context()) }()
		synctest.Wait()
		select {
		case err := <-shutdownDone:
			close(allowWrite)
			t.Fatalf("delivery finished before failure was recorded: %v", err)
		default:
		}
		close(allowWrite)
		require.NoError(t, <-shutdownDone)
		require.Equal(t, 4, attempts)
	})
}

func TestInMemoryShutdownFinishesRetryAlreadyQueuedInWorkerPool(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		workerOccupied := make(chan struct{})
		release := make(chan struct{})
		first := userManagerEvents.NewSubscriptionMemberRemoved("subscription", "first")
		second := userManagerEvents.NewSubscriptionMemberRemoved("subscription", "second")
		var failedEvent string
		failed := failedEventsFunc(func(_ context.Context, evt event.Event, _ string, _ error) error {
			failedEvent = evt.Id()
			return nil
		})
		bus, registry := newInMemoryBus(nil, workers.NewPool(1), failed,
			1, time.Second, logger.DummyLogger{})
		attempts := 0
		require.NoError(t, registry.Register(event.NewInMemoryAddSubscriber("audit", func(_ context.Context, evt event.Event) error {
			if evt.Id() == first.Id() {
				attempts++
				return errors.New("audit unavailable")
			}
			close(workerOccupied)
			<-release
			return nil
		})))
		require.NoError(t, bus.Publish(t.Context(), []event.Event{first}))
		synctest.Wait()
		require.NoError(t, bus.Publish(t.Context(), []event.Event{second}))
		<-workerOccupied
		time.Sleep(2 * time.Second)
		synctest.Wait()

		shutdownDone := make(chan error, 1)
		go func() { shutdownDone <- bus.GracefulStop(t.Context()) }()
		close(release)
		require.NoError(t, <-shutdownDone)
		require.Equal(t, first.Id(), failedEvent)
		require.Equal(t, 2, attempts)
	})
}
