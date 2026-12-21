package auth

import (
	"context"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

type UserProjection struct {
	UserId      string
	Email       string
	SystemRole  string
	AdminId     string
	Memberships []vo.SubscriptionMembership
}

type UserProjectionRepository interface {
	FindByEmail(ctx context.Context, email string) (*UserProjection, error)
	FindUser(ctx context.Context, session *Session) (*CurrentAuthorization, error)
}

type CurrentAuthorization struct {
	UserId      ids.UserId
	AdminId     ids.UserId
	Role        vo.Role
	Memberships []vo.SubscriptionMembership
}
