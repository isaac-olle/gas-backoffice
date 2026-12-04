package security

import (
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/aggregate"
)

const ClientAssertionKeyDeletedType event.Type = "security.client_assertion_key.deleted"

type ClientAssertionKeyDeleted struct{ event.BaseEvent }

func NewClientAssertionKeyDeleted(id string) ClientAssertionKeyDeleted {
	return ClientAssertionKeyDeleted{BaseEvent: event.NewEvent(id, ClientAssertionKeyDeletedType, false, nil, aggregate.ClientAssertionKey)}
}

type client_assertion_keyDeletedBuilder struct{}

func NewClientAssertionKeyDeletedBuilder() event.PrimitiveEventBuilder {
	return client_assertion_keyDeletedBuilder{}
}

func (client_assertion_keyDeletedBuilder) Build(p *event.Primitives) (event.Event, error) {
	return ClientAssertionKeyDeleted{BaseEvent: event.FromPrimitivesBase(p)}, nil
}
