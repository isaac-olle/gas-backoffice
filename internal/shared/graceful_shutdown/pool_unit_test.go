package graceful_shutdown_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	graceful "github.com/isaac-olle/gas-backoffice/internal/shared/graceful_shutdown"
	"github.com/stretchr/testify/require"
)

type participantFunc func(context.Context) error

func (f participantFunc) GracefulStop(ctx context.Context) error { return f(ctx) }

func TestPoolNotifiesEveryListenerAndWaitsForAll(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	started := make(chan string, 2)
	release := make(chan struct{})
	failure := errors.New("could not close")
	var participants []graceful.Participant
	for _, name := range []string{"consumer", "bus"} {
		participants = append(participants, participantFunc(func(context.Context) error {
			started <- name
			<-release
			if name == "bus" {
				return failure
			}
			return nil
		}))
	}
	pool := graceful.NewPool(ctx, time.Hour, participants...)
	cancel()
	require.ElementsMatch(t, []string{"consumer", "bus"}, []string{<-started, <-started})
	waitErr := pool.Wait(ctx)
	close(release)
	require.ErrorIs(t, waitErr, context.Canceled)
	require.ErrorIs(t, pool.Wait(t.Context()), failure)
}

func TestPoolRunsListenersOnlyOnce(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	var calls atomic.Int32
	pool := graceful.NewPool(ctx, time.Hour, participantFunc(func(context.Context) error {
		calls.Add(1)
		return nil
	}))
	cancel()
	require.NoError(t, pool.Wait(t.Context()))
	require.NoError(t, pool.Wait(t.Context()))
	require.EqualValues(t, 1, calls.Load())
}

func TestPoolTimesOutWhenParticipantRemainsBlocked(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		release := make(chan struct{})
		defer close(release)
		pool := graceful.NewPool(ctx, time.Second, participantFunc(func(context.Context) error {
			<-release
			return nil
		}))
		cancel()

		err := pool.Wait(t.Context())
		require.ErrorIs(t, err, graceful.ErrShutdownTimeout)
		require.ErrorIs(t, err, context.DeadlineExceeded)
	})
}
