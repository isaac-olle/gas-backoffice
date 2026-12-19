package graceful_shutdown

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"
)

var ErrShutdownTimeout = errors.New("shutdown deadline exceeded")

// Participant stops accepting work and waits for its shutdown to finish.
type Participant interface {
	GracefulStop(context.Context) error
}

// Pool waits for all participants to finish shutdown.
type Pool struct {
	done   chan struct{}
	result error
}

// NewPool starts listening for application cancellation with a fixed set of participants.
func NewPool(applicationContext context.Context, timeout time.Duration, participants ...Participant) *Pool {
	p := &Pool{done: make(chan struct{})}
	participants = slices.Clone(participants)
	go func() {
		<-applicationContext.Done()
		ctx, cancel := context.WithTimeout(context.WithoutCancel(applicationContext), timeout)
		defer cancel()
		p.result = stop(ctx, participants)
		close(p.done)
	}()
	return p
}

func stop(ctx context.Context, participants []Participant) error {
	results := make(chan error, len(participants))
	for _, participant := range participants {
		go func() {
			err := participant.GracefulStop(ctx)
			if err != nil {
				err = fmt.Errorf("stop %T: %w", participant, err)
			}
			results <- err
		}()
	}

	var failures []error
	for range participants {
		select {
		case err := <-results:
			if err != nil {
				failures = append(failures, err)
			}
		case <-ctx.Done():
			return errors.Join(append(failures, ErrShutdownTimeout, ctx.Err())...)
		}
	}
	if ctx.Err() != nil {
		failures = append(failures, ErrShutdownTimeout, ctx.Err())
	}
	return errors.Join(failures...)
}

// Wait returns the shutdown result once all participants finish or the deadline expires.
func (p *Pool) Wait(ctx context.Context) error {
	select {
	case <-p.done:
		return p.result
	case <-ctx.Done():
		return ctx.Err()
	}
}
