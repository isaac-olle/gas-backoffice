package user_manager

import (
	event2 "github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
)

type subscriptionCreatedBuilder struct{}

func NewSubscriptionCreatedBuilder() event2.PrimitiveEventBuilder {
	return &subscriptionCreatedBuilder{}
}
func (b *subscriptionCreatedBuilder) Build(p *event2.Primitives) (event2.Event, error) {
	return SubscriptionCreated{Name: str(p.Data, "name"), CreatedBy: str(p.Data, "created_by"), BaseEvent: event2.FromPrimitivesBase(p)}, nil
}

type subscriptionMemberAddedBuilder struct{}

func NewSubscriptionMemberAddedBuilder() event2.PrimitiveEventBuilder {
	return &subscriptionMemberAddedBuilder{}
}
func (b *subscriptionMemberAddedBuilder) Build(p *event2.Primitives) (event2.Event, error) {
	return SubscriptionMemberAdded{UserId: str(p.Data, "user_id"), SubscriptionRole: str(p.Data, "subscription_role"), BaseEvent: event2.FromPrimitivesBase(p)}, nil
}

type subscriptionMemberRemovedBuilder struct{}

func NewSubscriptionMemberRemovedBuilder() event2.PrimitiveEventBuilder {
	return &subscriptionMemberRemovedBuilder{}
}
func (b *subscriptionMemberRemovedBuilder) Build(p *event2.Primitives) (event2.Event, error) {
	return SubscriptionMemberRemoved{UserId: str(p.Data, "user_id"), BaseEvent: event2.FromPrimitivesBase(p)}, nil
}

// ── Admin ───────────────────────────────────────────────────────────────────

type userCreatedBuilder struct{}

func NewUserCreatedBuilder() event2.PrimitiveEventBuilder { return &userCreatedBuilder{} }
func (b *userCreatedBuilder) Build(p *event2.Primitives) (event2.Event, error) {
	return UserCreated{
		Name:      str(p.Data, "name"),
		BaseEvent: event2.FromPrimitivesBase(p),
	}, nil
}

type userDeletedBuilder struct{}

func NewUserDeletedBuilder() event2.PrimitiveEventBuilder { return &userDeletedBuilder{} }
func (b *userDeletedBuilder) Build(p *event2.Primitives) (event2.Event, error) {
	return UserDeleted{
		AuthorID:  str(p.Data, "author_id"),
		BaseEvent: event2.FromPrimitivesBase(p),
	}, nil
}

type userNameChangedBuilder struct{}

func NewUserNameChangedBuilder() event2.PrimitiveEventBuilder { return &userNameChangedBuilder{} }
func (b *userNameChangedBuilder) Build(p *event2.Primitives) (event2.Event, error) {
	return UserNameChanged{
		Name:      str(p.Data, "name"),
		BaseEvent: event2.FromPrimitivesBase(p),
	}, nil
}

// ── Session ───────────────────────────────────────────────────────────────────

type sessionCreatedBuilder struct{}

func NewSessionCreatedBuilder() event2.PrimitiveEventBuilder { return &sessionCreatedBuilder{} }
func (b *sessionCreatedBuilder) Build(p *event2.Primitives) (event2.Event, error) {
	return SessionCreated{
		BaseEvent: event2.FromPrimitivesBase(p),
	}, nil
}

// ── Client ────────────────────────────────────────────────────────────────────

func str(data map[string]any, key string) string {
	v, _ := data[key].(string)
	return v
}
