package failover_strategies

import (
	"context"
	"sync"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
)

// Retry schedules another attempt, then delegates terminal failure.
type Retry struct {
	mu               sync.Mutex
	attempts         map[retryKey]int
	subscriberErrors event.SubscriberErrorsRepository
	registry         event.SubscriberRegistry
	sender           event.SubscriberSender
	next             event.FailoverStrategy
	finalFailover    event.FailoverStrategy
	maxRetries       int
	retryDelay       time.Duration
}

type retryKey struct {
	eventID      string
	subscriberID string
}

func NewRetry(
	maxRetries int, retryDelay time.Duration, subscriberErrors event.SubscriberErrorsRepository,
	registry event.SubscriberRegistry, sender event.SubscriberSender, next event.FailoverStrategy,
	finalFailover event.FailoverStrategy,
) *Retry {
	return &Retry{
		attempts:         make(map[retryKey]int),
		subscriberErrors: subscriberErrors,
		registry:         registry,
		sender:           sender,
		next:             next,
		finalFailover:    finalFailover,
		maxRetries:       maxRetries,
		retryDelay:       retryDelay,
	}
}

// ManageEvent records each failure that leads to another retry before scheduling it.
// The sender's completion callback re-enters this method for a failed retry attempt.
// Errors returned during the initial call go to the bus's final strategy; errors from
// later asynchronous attempts are sent to finalFailover here. Exhausted retries go to next.
func (r *Retry) ManageEvent(ctx context.Context, evt event.Event, subscriberID string, cause error) error {
	key := retryKey{eventID: evt.Id(), subscriberID: subscriberID}
	r.mu.Lock()
	attempt := r.attempts[key] + 1
	if attempt > r.maxRetries {
		delete(r.attempts, key)
		r.mu.Unlock()
		return r.next.ManageEvent(ctx, evt, subscriberID, cause)
	}
	r.attempts[key] = attempt
	r.mu.Unlock()

	if recordErr := r.subscriberErrors.RecordFailure(ctx, key.eventID, key.subscriberID, attempt, cause); recordErr != nil {
		// Failover can re-enter Retry for this event/subscriber. Keep cleanup safe
		// when nested failure paths reach the same terminal state.
		r.clear(key)
		return recordErr
	}

	sub, err := r.registry.FindByID(evt.Type(), subscriberID)
	if err != nil {
		r.clear(key)
		return err
	}
	if r.retryDelay > 0 {
		time.Sleep(r.retryDelay)
	}
	if err := r.sender.SendToSubscriber(ctx, evt, sub, func(attemptErr error) {
		if attemptErr == nil {
			r.clear(key)
			return
		}
		if manageErr := r.ManageEvent(ctx, evt, subscriberID, attemptErr); manageErr != nil && r.finalFailover != nil {
			_ = r.finalFailover.ManageEvent(ctx, evt, subscriberID, manageErr)
		}
	}); err != nil {
		r.clear(key)
		return err
	}
	return nil
}

func (r *Retry) clear(key retryKey) {
	r.mu.Lock()
	// Deleting a missing map key is intentionally harmless: nested failover and
	// completion/error paths can request cleanup for the same delivery.
	delete(r.attempts, key)
	r.mu.Unlock()
}
