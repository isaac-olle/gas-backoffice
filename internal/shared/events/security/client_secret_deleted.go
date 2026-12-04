package security

import (
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/aggregate"
)

const ClientSecretDeletedType event.Type = "security.client_secret.deleted"

type ClientSecretDeleted struct{ event.BaseEvent }

func NewClientSecretDeleted(id string) ClientSecretDeleted {
	return ClientSecretDeleted{BaseEvent: event.NewEvent(id, ClientSecretDeletedType, false, nil, aggregate.ClientSecret)}
}

type client_secretDeletedBuilder struct{}

func NewClientSecretDeletedBuilder() event.PrimitiveEventBuilder {
	return client_secretDeletedBuilder{}
}

func (client_secretDeletedBuilder) Build(p *event.Primitives) (event.Event, error) {
	return ClientSecretDeleted{BaseEvent: event.FromPrimitivesBase(p)}, nil
}
