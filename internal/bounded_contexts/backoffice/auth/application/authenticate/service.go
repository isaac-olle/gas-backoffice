package authenticate

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

type Result struct {
	Author  *vo.UserAuthor
	Picture string
	Scopes  []string
}

type Service struct {
	tokens   auth.AccessTokenVerifier
	sessions auth.SessionRepository
	csrf     auth.CSRFTokenVerifier
}

func NewService(tokens auth.AccessTokenVerifier, sessions auth.SessionRepository, csrf auth.CSRFTokenVerifier) *Service {
	return &Service{tokens: tokens, sessions: sessions, csrf: csrf}
}

func (s *Service) Authenticate(ctx context.Context, qry *Query) (any, error) {
	claims, err := s.tokens.VerifyAccess(ctx, qry.token)
	if err != nil {
		return nil, err
	}
	if claims.SessionID == "" {
		return nil, app_errors.UnauthorizedError("MISSING_SESSION_ID")
	}
	sessionID, err := ids.NewSessionIdFromString(claims.SessionID)
	if err != nil {
		return nil, app_errors.UnauthorizedError("INVALID_SESSION_ID").WithCause(err, false)
	}
	active, err := s.sessions.IsActive(ctx, sessionID)
	if err != nil || !active {
		return nil, app_errors.UnauthorizedError("SESSION_REVOKED")
	}
	if qry.requireCSRF {
		if err := s.csrf.Verify(ctx, sessionID, qry.csrfToken); err != nil {
			return nil, err
		}
	}

	if claims.Role == "" {
		return nil, app_errors.UnauthorizedError("MISSING_SYSTEM_ROLE")
	}
	memberships, err := extractMemberships(claims.Memberships)
	if err != nil {
		return nil, err
	}
	role, err := vo.RoleFromSystemRoleClaim(claims.Role)
	if err != nil {
		return nil, app_errors.UnauthorizedError("INVALID_SYSTEM_ROLE").WithCause(err, false)
	}
	author, err := vo.NewUserAuthorWithMemberships(claims.Subject, claims.Subject, role, memberships)
	if err != nil {
		return nil, app_errors.UnauthorizedError("INVALID_AUTHOR").WithCause(err, false)
	}
	return Result{Author: author, Picture: claims.Picture, Scopes: vo.ParseScopes(claims.Scope)}, nil
}

func extractMemberships(values []auth.AccessTokenMembership) ([]vo.SubscriptionMembership, error) {
	memberships := make([]vo.SubscriptionMembership, 0, len(values))
	for _, membership := range values {
		if membership.SubscriptionID == "" || membership.Role == "" {
			return nil, app_errors.UnauthorizedError("INVALID_MEMBERSHIP")
		}
		id, err := ids.NewSubscriptionIdFromString(membership.SubscriptionID)
		if err != nil {
			return nil, app_errors.UnauthorizedError("INVALID_MEMBERSHIP").WithCause(err, false)
		}
		role, err := vo.NewSubscriptionRole(membership.Role)
		if err != nil {
			return nil, app_errors.UnauthorizedError("INVALID_MEMBERSHIP").WithCause(err, false)
		}
		memberships = append(memberships, vo.NewSubscriptionMembership(id, role))
	}
	return memberships, nil
}
