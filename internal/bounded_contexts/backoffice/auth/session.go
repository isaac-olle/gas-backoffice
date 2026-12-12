package auth

import (
	"crypto/subtle"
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
	accessTokenId   ids.TokenId
	refreshTokenId  ids.TokenId
	userId          ids.UserId
	expiresAt       time.Time
	accessExpiresAt time.Time
	role            vo.Role
	memberships     []vo.SubscriptionMembership
	picture         string
	scopes          []string
	csrfToken       string
	version         int
	*aggregate.Root
}

type SessionDeadlines struct {
	AccessToken time.Time
	Session     time.Time
}

func NewSession(userIdString, roleString string) (*Session, error) {
	return newSession(userIdString, roleString, "", nil)
}

func NewSessionWithMembershipsAndPicture(
	userIdString, roleString, picture string,
	memberships []vo.SubscriptionMembership,
	csrfTokenGenerator CSRFTokenGenerator,
) (*Session, error) {
	session, err := newSession(userIdString, roleString, picture, memberships)
	if err != nil {
		return nil, err
	}
	session.InitializeCSRFToken(csrfTokenGenerator)
	return session, nil
}

func newSession(userIdString, roleString, picture string, memberships []vo.SubscriptionMembership) (*Session, error) {
	now := time.Now()
	session, err := buildSession(ids.NewSessionId(), userIdString, roleString, picture, memberships, now.Add(SessionTTL))
	if err != nil {
		return nil, err
	}
	session.accessExpiresAt = accessExpiry(now, session.expiresAt)
	session.accessTokenId = ids.NewTokenId()
	session.refreshTokenId = ids.NewTokenId()
	session.version = 1
	session.recordIssued()
	return session, nil
}

func buildSession(
	sessionId ids.SessionId,
	userIdString, roleString, picture string,
	memberships []vo.SubscriptionMembership,
	expiresAt time.Time,
) (*Session, error) {
	errorArray := app_errors.NewEmptyErrorArray()

	userId, err := ids.NewUserIdFromString(userIdString)
	if err != nil {
		errorArray.AddError(err)
	}

	role, err := vo.NewRole(roleString)
	if err != nil {
		errorArray.AddError(err)
	}
	if errorArray.HasErrors() {
		return nil, app_errors.BadRequestError(ErrCannotCreateLoginSession).
			WithDescription("session constructor has failed").
			WithCause(errorArray, true)
	}

	return &Session{
		Root:        aggregate.NewRoot(sessionAggregateName),
		sessionId:   sessionId,
		userId:      userId,
		expiresAt:   expiresAt,
		role:        role,
		memberships: memberships,
		picture:     picture,
	}, nil
}

func (s *Session) recordIssued() {
	s.Record(backoffice.NewSessionCreated(s.sessionId.String(), s.userId.String(), s.role.String(), s.expiresAt))
}

func accessExpiry(now, sessionExpiry time.Time) time.Time {
	if deadline := now.Add(AccessTokenTTL); deadline.Before(sessionExpiry) {
		return deadline
	}
	return sessionExpiry
}

func (s *Session) InitializeCSRFToken(generator CSRFTokenGenerator) (token string, updated bool) {
	if s.csrfToken != "" {
		return s.csrfToken, false
	}
	s.csrfToken = generator.GenerateCSRFToken()
	return s.csrfToken, s.csrfToken != ""
}

func (s *Session) VerifyCSRFToken(presented string) error {
	if presented == "" || subtle.ConstantTimeCompare([]byte(s.csrfToken), []byte(presented)) != 1 {
		return app_errors.ForbiddenError(ErrInvalidCSRFToken)
	}
	return nil
}

func (s *Session) EnsureAccessClaimsMatch(claims AccessTokenClaims) error {
	if s.sessionId != claims.SessionID || s.accessTokenId != claims.TokenID || s.userId != claims.Subject || s.role != claims.Role || s.picture != claims.Picture || !equalSessionScopes(s.scopes, claims.Scopes) {
		return app_errors.UnauthorizedError(ErrInvalidSessionToken).WithDescription("corrupt access_token please retry again")
	}
	return nil
}

func equalSessionScopes(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (s *Session) EnsureTokenActive(id ids.TokenId, tokenType string) error {
	switch tokenType {
	case AccessTokenType:
		if !id.IsEmpty() && id == s.accessTokenId && s.accessExpiresAt.After(time.Now()) {
			return nil
		}
	case RefreshTokenType:
		if !id.IsEmpty() && id == s.refreshTokenId && s.expiresAt.After(time.Now()) {
			return nil
		}
	}
	return app_errors.UnauthorizedError(ErrInvalidSessionToken)
}

func (s *Session) EnsureCurrentRefreshToken(id ids.TokenId) error {
	if id != s.refreshTokenId {
		return app_errors.UnauthorizedError(ErrInvalidRefreshToken)
	}
	if err := s.EnsureTokenActive(id, RefreshTokenType); err != nil {
		return app_errors.UnauthorizedError(ErrInvalidRefreshToken)
	}
	return nil
}

func (s *Session) RotateRefreshToken(role vo.Role, memberships []vo.SubscriptionMembership) error {
	if err := s.EnsureCurrentRefreshToken(s.refreshTokenId); err != nil {
		return err
	}
	now := time.Now()
	s.accessTokenId = ids.NewTokenId()
	s.refreshTokenId = ids.NewTokenId()
	s.role = role
	s.memberships = memberships
	s.subscriptionIds = make([]ids.SubscriptionId, 0, len(memberships))
	for _, membership := range memberships {
		s.subscriptionIds = append(s.subscriptionIds, membership.SubscriptionId)
	}
	s.accessExpiresAt = accessExpiry(now, s.expiresAt)
	s.recordIssued()
	return nil
}

// Id returns the session ID for the request context.
func (s *Session) Id() ids.SessionId {
	return s.sessionId
}

func (s *Session) Deadlines() SessionDeadlines {
	return SessionDeadlines{AccessToken: s.accessExpiresAt, Session: s.expiresAt}
}

func (s *Session) BuildAuthContext(projection *CurrentAuthorization) vo.AuthContext {
	return vo.NewAuthContext(projection.UserId, projection.AdminId, projection.Role, projection.Memberships, s.sessionId, s.picture, s.scopes)
}
