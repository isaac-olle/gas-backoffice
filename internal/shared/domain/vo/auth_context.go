package vo

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

type authContextKey struct{}

type AuthContext struct {
	actorId       ids.UserId
	adminId       ids.UserId
	role          Role
	subscriptions []ids.SubscriptionId
	memberships   []SubscriptionMembership
	sessionId     ids.SessionId
	picture       string
	scopes        []string
}

func NewAuthContext(actorId, adminId ids.UserId, role Role, memberships []SubscriptionMembership, sessionId ids.SessionId, picture string, scopes []string) AuthContext {
	subscriptions := make([]ids.SubscriptionId, 0, len(memberships))
	for _, membership := range memberships {
		subscriptions = append(subscriptions, membership.SubscriptionId)
	}
	return AuthContext{
		actorId:       actorId,
		adminId:       adminId,
		role:          role,
		subscriptions: append([]ids.SubscriptionId(nil), subscriptions...),
		memberships:   append([]SubscriptionMembership(nil), memberships...),
		sessionId:     sessionId,
		picture:       picture,
		scopes:        append([]string(nil), scopes...),
	}
}

func (a AuthContext) ActorId() ids.UserId {
	return a.actorId
}

func (a AuthContext) Role() Role {
	return a.role
}

func (a AuthContext) Subscriptions() []ids.SubscriptionId {
	return append([]ids.SubscriptionId(nil), a.subscriptions...)
}

func (a AuthContext) SessionId() ids.SessionId { return a.sessionId }
func (a AuthContext) Picture() string          { return a.picture }
func (a AuthContext) Scopes() []string         { return append([]string(nil), a.scopes...) }

func (a AuthContext) UserAuthor() *UserAuthor {
	memberships := make(map[ids.SubscriptionId]SubscriptionRole, len(a.memberships))
	for _, membership := range a.memberships {
		memberships[membership.SubscriptionId] = membership.SubscriptionRole
	}
	return &UserAuthor{Id: a.actorId, AdminId: a.adminId, Role: a.role, Memberships: memberships}
}

func WithAuthContext(ctx context.Context, authContext AuthContext) context.Context {
	return context.WithValue(ctx, authContextKey{}, authContext)
}

func AuthContextFromContext(ctx context.Context) (AuthContext, bool) {
	authContext, ok := ctx.Value(authContextKey{}).(AuthContext)
	return authContext, ok
}
