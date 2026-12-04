package security

import (
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/aggregate"
)

const KeyPairDeletedType event.Type = "security.key_pair.deleted"

type KeyPairDeleted struct{ event.BaseEvent }

func NewKeyPairDeleted(id string) KeyPairDeleted {
	return KeyPairDeleted{BaseEvent: event.NewEvent(id, KeyPairDeletedType, false, nil, aggregate.KeyPair)}
}

type key_pairDeletedBuilder struct{}

func NewKeyPairDeletedBuilder() event.PrimitiveEventBuilder { return key_pairDeletedBuilder{} }

func (key_pairDeletedBuilder) Build(p *event.Primitives) (event.Event, error) {
	return KeyPairDeleted{BaseEvent: event.FromPrimitivesBase(p)}, nil
}
