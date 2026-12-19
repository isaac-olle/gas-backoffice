package event

import "context"

type Subscriber interface {
	ID() string
	On(context.Context, Event) error
	SubscribedTo() Type
}

type BaseSubscriber[T Event] struct {
	id           string
	handler      func(ctx context.Context, event T) error
	subscribedTo Type
}

func NewBaseSubscriber[T Event](id string, handler func(ctx context.Context, event T) error) *BaseSubscriber[T] {
	var zero T
	return &BaseSubscriber[T]{
		id:           id,
		handler:      handler,
		subscribedTo: zero.Type(),
	}
}

func (s *BaseSubscriber[T]) ID() string { return s.id }

func (s *BaseSubscriber[T]) On(ctx context.Context, evt Event) error {
	typedEvt, ok := evt.(T)
	if !ok {
		return nil
	}
	return s.handler(ctx, typedEvt)
}

func (s *BaseSubscriber[T]) SubscribedTo() Type {
	return s.subscribedTo
}

type InMemorySubscriber[T Event] struct {
	*BaseSubscriber[T]
}

func NewInMemorySubscriber[T Event](id string, handler func(ctx context.Context, event T) error) *InMemorySubscriber[T] {
	return &InMemorySubscriber[T]{NewBaseSubscriber[T](id, handler)}
}

// NewInMemoryAddSubscriber registers a handler for every event type.
func NewInMemoryAddSubscriber(id string, handler func(context.Context, Event) error) *InMemorySubscriber[Event] {
	return &InMemorySubscriber[Event]{
		BaseSubscriber: &BaseSubscriber[Event]{id: id, handler: handler, subscribedTo: AllTypes},
	}
}
