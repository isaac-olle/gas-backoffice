package event

import (
	"context"
	"errors"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
)

var ErrCorruptEvent = errors.New("corrupt outbox event")

type Bus interface {
	Publish(context.Context, []Event) error
}

// SubscriberSender schedules one delivery attempt for one subscriber.
type SubscriberSender interface {
	// SendToSubscriber returns an error only when the sender cannot accept the delivery.
	// After an accepted attempt finishes, onComplete is called once with its result.
	SendToSubscriber(context.Context, Event, Subscriber, func(error)) error
}

type SubscriberRegistry interface {
	Register(Subscriber) error
	FindByID(Type, string) (Subscriber, error)
	FindByType(Type) []Subscriber
}

// FailoverStrategy handles a failed delivery; its error reports failure to manage it.
type FailoverStrategy interface {
	ManageEvent(context.Context, Event, string, error) error
}

type OutboxRepository interface {
	Save(ctx context.Context, events []Event) error
	Pull(context.Context) (*OutboxMessage, error)
}

type FailedEventsRepository interface {
	RecordFailure(ctx context.Context, evt Event, subscriberID string, cause error) error
	ReplayCutoff(context.Context) (time.Time, error)
	// Pull removes the oldest delivery that failed before the replay cutoff.
	Pull(ctx context.Context, before time.Time) (*FailedEvent, error)
}

// FailedEvent is one event delivery that exhausted its retries for a subscriber.
type FailedEvent struct {
	Event        Event
	SubscriberID string
	Author       *vo.UserAuthor
}

// SubscriberErrorsRepository records each failed delivery attempt.
type SubscriberErrorsRepository interface {
	RecordFailure(ctx context.Context, eventID, subscriberID string, attempt int, cause error) error
}
