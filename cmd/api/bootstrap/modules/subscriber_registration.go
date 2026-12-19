package modules

import (
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
)

func RegisterInMemorySubscriber(registry event.SubscriberRegistry, subscriber event.Subscriber) {
	if err := registry.Register(subscriber); err != nil {
		panic(err)
	}
}
