package auth

import (
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/aggregate"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
)

const (
	SessionTTL     = 8 * time.Hour
	AccessTokenTTL = time.Hour
)

var sessionAggregateName aggregate.Name = aggregate.Session

type CSRFTokenGenerator interface {
	GenerateCSRFToken() string
}

type Session struct {
	sessionId       ids.SessionId
	refreshTokenId  ids.RefreshTokenId
	userId          ids.UserId
	adminId         ids.UserId
	expiresAt       time.Time
	accessExpiresAt time.Time
	role            vo.Role
	subscriptionIds []ids.SubscriptionId
	memberships     []vo.SubscriptionMembership
	picture         string
	csrfToken       string
	*aggregate.Root
}

func NewSession(userIdString, roleString, adminIdString string, rawSubscriptionIdArgs ...[]string) (*Session, error) {
	return newSession(userIdString, roleString, adminIdString, "", nil, rawSubscriptionIdArgs...)
}

func NewSessionWithMemberships(userIdString, roleString, adminIdString string, memberships []vo.SubscriptionMembership) (*Session, error) {
	return newSession(userIdString, roleString, adminIdString, "", memberships)
}

func NewSessionWithMembershipsAndPicture(
	userIdString, roleString, adminIdString, picture string,
	memberships []vo.SubscriptionMembership,
	csrfTokenGenerator CSRFTokenGenerator,
) (*Session, error) {
	session, err := newSession(userIdString, roleString, adminIdString, picture, memberships)
	if err != nil {
		return nil, err
	}
	session.csrfToken = csrfTokenGenerator.GenerateCSRFToken()
	return session, nil
}

func RefreshSession(sessionId ids.SessionId, userIdString, roleString, adminIdString, picture string, memberships []vo.SubscriptionMembership, expiresAt time.Time) (*Session, error) {
	now := time.Now()
	if !expiresAt.After(now) {
		return nil, app_errors.UnauthorizedError(ErrInvalidRefreshToken).
			WithDescription("the backoffice session has expired")
	}
	return newSessionWithId(sessionId, userIdString, roleString, adminIdString, picture, memberships, now, expiresAt)
}

func newSession(userIdString, roleString, adminIdString, picture string, memberships []vo.SubscriptionMembership, rawSubscriptionIdArgs ...[]string) (*Session, error) {
	sessionId := ids.NewSessionId()
	now := time.Now()
	return newSessionWithId(sessionId, userIdString, roleString, adminIdString, picture, memberships, now, now.Add(SessionTTL), rawSubscriptionIdArgs...)
}

func newSessionWithId(
	sessionId ids.SessionId,
	userIdString, roleString, adminIdString, picture string,
	memberships []vo.SubscriptionMembership,
	now, expiresAt time.Time,
	rawSubscriptionIdArgs ...[]string,
) (*Session, error) {
	accessExpiresAt := now.Add(AccessTokenTTL)
	if accessExpiresAt.After(expiresAt) {
		accessExpiresAt = expiresAt
	}

	errorArray := app_errors.NewEmptyErrorArray()

	userId, err := ids.NewUserIdFromString(userIdString)
	if err != nil {
		errorArray.AddError(err)
	}

	adminId, err := ids.NewUserIdFromString(adminIdString)
	if err != nil {
		errorArray.AddError(err)
	}

	role, err := vo.NewRole(roleString)
	if err != nil {
		errorArray.AddError(err)
	}
	var rawSubscriptionIds []string
	if len(rawSubscriptionIdArgs) > 0 {
		rawSubscriptionIds = rawSubscriptionIdArgs[0]
	}
	subscriptionIds := make([]ids.SubscriptionId, 0, len(rawSubscriptionIds))
	for _, raw := range rawSubscriptionIds {
		sid, e := ids.NewSubscriptionIdFromString(raw)
		if e != nil {
			errorArray.AddError(e)
		} else {
			subscriptionIds = append(subscriptionIds, sid)
		}
	}
	if memberships != nil {
		subscriptionIds = make([]ids.SubscriptionId, 0, len(memberships))
		for _, membership := range memberships {
			subscriptionIds = append(subscriptionIds, membership.SubscriptionId)
		}
	}

	if errorArray.HasErrors() {
		return nil, app_errors.BadRequestError(ErrCannotCreateLoginSession).
			WithDescription("session constructor has failed").
			WithCause(errorArray, true)
	}

	s := &Session{
		Root:            aggregate.NewRoot(sessionAggregateName),
		sessionId:       sessionId,
		refreshTokenId:  ids.NewRefreshTokenId(),
		userId:          userId,
		adminId:         adminId,
		expiresAt:       expiresAt,
		accessExpiresAt: accessExpiresAt,
		role:            role,
		subscriptionIds: subscriptionIds,
		memberships:     memberships,
		picture:         picture,
	}
	s.Record(backoffice.NewSessionCreated(sessionId.String(), userIdString, roleString, expiresAt))
	return s, nil
}

func (s *Session) RefreshTokenId() ids.RefreshTokenId {
	return s.refreshTokenId
}

func (s *Session) ExpiresAt() time.Time {
	return s.expiresAt
}

func (s *Session) AccessExpiresAt() time.Time {
	return s.accessExpiresAt
}
