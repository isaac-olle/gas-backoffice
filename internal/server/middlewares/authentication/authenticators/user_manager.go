package authenticators

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/application/authenticate"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

// UserManager resolves JWTs issued for user manager sessions.
type UserManager struct {
	queries query.Bus
}

func NewUserManager(queries query.Bus) UserManager {
	return UserManager{queries: queries}
}

func (a UserManager) Verify(ctx context.Context, token, csrfToken string, requireCSRF bool) (context.Context, error) {
	session, err := query.DispatchTyped[vo.AuthContext](ctx, a.queries, authenticate.NewQuery(token, csrfToken, requireCSRF))
	if err != nil {
		return nil, err
	}

	ctx = vo.WithAuthContext(ctx, session)
	ctx = vo.WithAuthor(ctx, session.UserAuthor())
	ctx = ids.WithSessionId(ctx, session.SessionId())
	if session.Picture() != "" {
		ctx = vo.WithPicture(ctx, session.Picture())
	}
	if scopes := session.Scopes(); len(scopes) > 0 {
		ctx = vo.WithScopes(ctx, scopes)
	}
	return ctx, nil
}
