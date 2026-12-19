package bootstrap

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/server"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/application/outbox"
	graceful "github.com/isaac-olle/gas-backoffice/internal/shared/graceful_shutdown"
	"github.com/isaac-olle/gas-backoffice/internal/shared/logger"
	"github.com/stretchr/testify/require"
)

type shutdownParticipant func(context.Context) error

func (f shutdownParticipant) GracefulStop(ctx context.Context) error { return f(ctx) }

type shutdownOutbox struct{ pulls atomic.Int32 }

func (*shutdownOutbox) Save(context.Context, []event.Event) error { return nil }

func (r *shutdownOutbox) Pull(context.Context) (*event.OutboxMessage, error) {
	r.pulls.Add(1)
	return nil, nil
}

func TestRunWaitsForParticipantsAfterCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	log := logger.DummyLogger{}
	srv := server.New(0, time.Second, nil, nil, log, nil, nil, nil)
	ready := make(chan struct{})
	started, release := make(chan struct{}), make(chan struct{})
	participant := shutdownParticipant(func(ctx context.Context) error {
		close(started)
		select {
		case <-release:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	result := make(chan error, 1)
	go func() { result <- run(ctx, srv, ready, 2*time.Second, log, participant) }()

	waitForShutdownSignal(t, ctx, ready)
	cancel()
	waitCtx, stopWaiting := context.WithTimeout(t.Context(), 5*time.Second)
	defer stopWaiting()
	waitForShutdownSignal(t, waitCtx, started)
	select {
	case err := <-result:
		t.Fatalf("run returned before the participant finished: %v", err)
	default:
	}
	close(release)
	require.NoError(t, waitForRunResult(t, waitCtx, result))
}

func TestRunReturnsWhenParticipantExceedsShutdownDeadline(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	log := logger.DummyLogger{}
	srv := server.New(0, time.Second, nil, nil, log, nil, nil, nil)
	ready, release := make(chan struct{}), make(chan struct{})
	defer close(release)
	participant := shutdownParticipant(func(context.Context) error {
		<-release
		return nil
	})
	result := make(chan error, 1)
	go func() { result <- run(ctx, srv, ready, 100*time.Millisecond, log, participant) }()

	waitForShutdownSignal(t, ctx, ready)
	cancel()
	waitCtx, stopWaiting := context.WithTimeout(t.Context(), 5*time.Second)
	defer stopWaiting()
	require.ErrorIs(t, waitForRunResult(t, waitCtx, result), graceful.ErrShutdownTimeout)
}

func TestRunStopsConsumerWhenHTTPListenFails(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	log := logger.DummyLogger{}
	srv := server.New(65536, time.Second, nil, nil, log, nil, nil, nil)
	ready := make(chan struct{})
	repo := &shutdownOutbox{}
	consumer := outbox.NewOutboxConsumer(ctx, repo, nil, ready, time.Second, 1, log)
	result := make(chan error, 1)
	go func() { result <- run(ctx, srv, ready, time.Second, log, consumer) }()

	runErr := waitForRunResult(t, ctx, result)
	require.ErrorContains(t, runErr, "listen on")
	require.NotErrorIs(t, runErr, graceful.ErrShutdownTimeout)
	require.Zero(t, repo.pulls.Load())
}

func waitForShutdownSignal(t *testing.T, ctx context.Context, signal <-chan struct{}) {
	t.Helper()
	select {
	case <-signal:
	case <-ctx.Done():
		t.Fatal("timed out waiting for signal")
	}
}

func waitForRunResult(t *testing.T, ctx context.Context, result <-chan error) error {
	t.Helper()
	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		t.Fatal("timed out waiting for run to return")
		return nil
	}
}
