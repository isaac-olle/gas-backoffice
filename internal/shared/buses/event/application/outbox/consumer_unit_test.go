package outbox_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/application/outbox"
	userManagerEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/user_manager"
	"github.com/stretchr/testify/require"
)

type pendingEvents struct {
	pending []event.Event
	err     error
	onPop   func()
}

func (r *pendingEvents) Save(_ context.Context, events []event.Event) error {
	r.pending = append(r.pending, events...)
	return nil
}

func (r *pendingEvents) Pull(context.Context) (*event.OutboxMessage, error) {
	if r.err != nil || len(r.pending) == 0 {
		return nil, r.err
	}
	evt := r.pending[0]
	r.pending = r.pending[1:]
	if r.onPop != nil {
		r.onPop()
	}
	return &event.OutboxMessage{Event: evt}, nil
}

type eventBus struct {
	published []event.Event
	err       error
}

func (b *eventBus) Publish(ctx context.Context, events []event.Event) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if b.err != nil {
		return b.err
	}
	b.published = append(b.published, events...)
	return nil
}

func TestOutboxConsumerPublishesUpToBatchSize(t *testing.T) {
	t.Parallel()
	first := userManagerEvents.NewSubscriptionMemberRemoved("subscription", "first")
	second := userManagerEvents.NewSubscriptionMemberRemoved("subscription", "second")
	repo := &pendingEvents{pending: []event.Event{first, second}}
	bus := &eventBus{}
	consumer := outbox.NewOutboxConsumer(t.Context(), repo, bus, nil, time.Second, 1, nil)

	require.NoError(t, consumer.Poll(t.Context()))
	require.Equal(t, []event.Event{first}, bus.published)
	require.Equal(t, []event.Event{second}, repo.pending)
}

func TestOutboxConsumerHandsOffCurrentClaimOnShutdown(t *testing.T) {
	t.Parallel()
	first := userManagerEvents.NewSubscriptionMemberRemoved("subscription", "first")
	second := userManagerEvents.NewSubscriptionMemberRemoved("subscription", "second")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	repo := &pendingEvents{pending: []event.Event{first, second}, onPop: cancel}
	bus := &eventBus{}
	consumer := outbox.NewOutboxConsumer(ctx, repo, bus, nil, time.Second, 2, nil)

	require.NoError(t, consumer.Poll(ctx))
	require.Equal(t, []event.Event{first}, bus.published)
	require.Equal(t, []event.Event{second}, repo.pending)
}

func TestOutboxConsumerReturnsFetchAndPublishErrors(t *testing.T) {
	t.Parallel()

	evt := userManagerEvents.NewSubscriptionMemberRemoved("subscription", "user")
	publishErr := errors.New("bus could not accept event")
	bus := &eventBus{err: publishErr}
	repo := &pendingEvents{pending: []event.Event{evt}, err: event.ErrCorruptEvent}
	consumer := outbox.NewOutboxConsumer(t.Context(), repo, bus, nil, time.Second, 1, nil)

	require.ErrorIs(t, consumer.Poll(t.Context()), event.ErrCorruptEvent)
	require.Empty(t, bus.published)

	repo.err = nil
	require.ErrorIs(t, consumer.Poll(t.Context()), publishErr)
	require.Empty(t, bus.published)
	require.Equal(t, []event.Event{evt}, repo.pending)
}

func TestOutboxConsumerWaitsForRunningBeforePolling(t *testing.T) {
	t.Parallel()

	for _, start := range []bool{true, false} {
		name := "shutdown before server ready"
		if start {
			name = "server ready starts polling"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				serverReady := make(chan struct{})
				evt := userManagerEvents.NewSubscriptionMemberRemoved("subscription", "user")
				repo := &pendingEvents{pending: []event.Event{evt}}
				bus := &eventBus{}
				consumer := outbox.NewOutboxConsumer(t.Context(), repo, bus, serverReady, time.Hour, 1, nil)

				time.Sleep(2 * time.Hour)
				synctest.Wait()
				require.Empty(t, bus.published)
				if start {
					close(serverReady)
					synctest.Wait()
					require.Equal(t, []event.Event{evt}, bus.published)
				}
				require.NoError(t, consumer.GracefulStop(t.Context()))
				if !start {
					require.Empty(t, bus.published)
				}
			})
		})
	}
}
