package modules

import (
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/protocol"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/security"
	userManagerEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/user_manager"
)

func RegisterEventBuilders(registry *event.BuilderRegistry) {
	registry.Register(userManagerEvents.UserCreatedType, userManagerEvents.NewUserCreatedBuilder())
	registry.Register(userManagerEvents.UserDeletedType, userManagerEvents.NewUserDeletedBuilder())
	registry.Register(userManagerEvents.UserNameChangedType, userManagerEvents.NewUserNameChangedBuilder())
	registry.Register(userManagerEvents.SessionCreatedType, userManagerEvents.NewSessionCreatedBuilder())
	registry.Register(userManagerEvents.SubscriptionCreatedType, userManagerEvents.NewSubscriptionCreatedBuilder())
	registry.Register(userManagerEvents.SubscriptionDeletedType, userManagerEvents.NewSubscriptionDeletedBuilder())
	registry.Register(userManagerEvents.SubscriptionMemberAddedType, userManagerEvents.NewSubscriptionMemberAddedBuilder())
	registry.Register(userManagerEvents.SubscriptionMemberRemovedType, userManagerEvents.NewSubscriptionMemberRemovedBuilder())
	registry.Register(backoffice.ClientCreatedType, backoffice.NewClientCreatedBuilder())
	registry.Register(backoffice.ClientDeletedType, backoffice.NewClientDeletedBuilder())
	registry.Register(backoffice.ClientEnabledType, backoffice.NewClientEnabledBuilder())
	registry.Register(backoffice.ClientDisabledType, backoffice.NewClientDisabledBuilder())
	registry.Register(backoffice.ClientGrantTypeAddedType, backoffice.NewClientGrantTypeAddedBuilder())
	registry.Register(backoffice.ClientRedirectUriAddedType, backoffice.NewClientRedirectUriAddedBuilder())
	registry.Register(backoffice.ClientGrantTypeRemovedType, backoffice.NewClientGrantTypeRemovedBuilder())
	registry.Register(backoffice.ProtectedResourceCreatedType, backoffice.NewProtectedResourceCreatedBuilder())
	registry.Register(backoffice.ProtectedResourceDeletedType, backoffice.NewProtectedResourceDeletedBuilder())
	registry.Register(backoffice.ProtectedResourceEnabledType, backoffice.NewProtectedResourceEnabledBuilder())
	registry.Register(backoffice.ProtectedResourceDisabledType, backoffice.NewProtectedResourceDisabledBuilder())
	registry.Register(backoffice.ProtectedResourceNameUpdatedType, backoffice.NewProtectedResourceNameUpdatedBuilder())
	registry.Register(backoffice.ProtectedResourceURLUpdatedType, backoffice.NewProtectedResourceURLUpdatedBuilder())
	registry.Register(backoffice.ScopeCreatedType, backoffice.NewScopeCreatedBuilder())
	registry.Register(backoffice.ScopeDeletedType, backoffice.NewScopeDeletedBuilder())
	registry.Register(backoffice.ScopeEnabledType, backoffice.NewScopeEnabledBuilder())
	registry.Register(backoffice.ScopeDisabledType, backoffice.NewScopeDisabledBuilder())
	registry.Register(backoffice.ScopeClientAddedType, backoffice.NewScopeClientAddedBuilder())
	registry.Register(backoffice.ScopeClientRemovedType, backoffice.NewScopeClientRemovedBuilder())
	registry.Register(backoffice.IdentityProviderCreatedType, backoffice.NewIdentityProviderCreatedBuilder())
	registry.Register(protocol.SessionCreatedType, protocol.NewSessionCreatedBuilder())
	registry.Register(protocol.SessionAuthenticatedType, protocol.NewSessionAuthenticatedBuilder())
	registry.Register(protocol.ClientCredentialsSessionCreatedType, protocol.NewClientCredentialsSessionCreatedBuilder())
	registry.Register(security.ClientAssertionKeyCreatedType, security.NewClientAssertionKeyCreatedBuilder())
	registry.Register(security.ClientSecretCreatedType, security.NewClientSecretCreatedBuilder())
	registry.Register(security.KeyPairCreatedType, security.NewKeyPairCreatedBuilder())
	registry.Register(security.KeyPairDeletedType, security.NewKeyPairDeletedBuilder())
	registry.Register(security.ClientAssertionKeyDeletedType, security.NewClientAssertionKeyDeletedBuilder())
	registry.Register(security.ClientSecretDeletedType, security.NewClientSecretDeletedBuilder())
}
