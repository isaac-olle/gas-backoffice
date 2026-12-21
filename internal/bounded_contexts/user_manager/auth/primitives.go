package auth

import (
	"fmt"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

type SessionPrimitives struct {
	SessionId    string
	UserId       string
	Role         string
	ExpiresAt    time.Time
	Memberships  []vo.SubscriptionMembership
	Picture      string
	Scopes       []string
	CSRFToken    string
	AccessToken  AccessTokenPrimitives  `json:"access_token"`
	RefreshToken RefreshTokenPrimitives `json:"refresh_token"`
	Version      int                    `json:"-"`
}

type AccessTokenPrimitives struct {
	JTI       string    `json:"jti"`
	ExpiresAt time.Time `json:"expires_at"`
}

type RefreshTokenPrimitives struct {
	JTI       string    `json:"jti"`
	ExpiresAt time.Time `json:"expires_at"`
}

func SessionFromPrimitives(p SessionPrimitives) (*Session, error) {
	id, err := ids.NewSessionIdFromString(p.SessionId)
	if err != nil {
		return nil, err
	}
	if p.Version < 1 || p.ExpiresAt.IsZero() {
		return nil, fmt.Errorf("invalid stored session version or deadline")
	}
	session, err := buildSession(id, p.UserId, p.Role, p.Picture, p.Memberships, p.ExpiresAt)
	if err != nil {
		return nil, err
	}
	session.accessTokenId, err = ids.NewTokenIdFromString(p.AccessToken.JTI)
	if err != nil {
		return nil, err
	}
	session.refreshTokenId, err = ids.NewTokenIdFromString(p.RefreshToken.JTI)
	if err != nil {
		return nil, err
	}
	if session.accessTokenId == session.refreshTokenId {
		return nil, fmt.Errorf("stored session reuses a token ID across token types")
	}
	if p.AccessToken.ExpiresAt.IsZero() || p.AccessToken.ExpiresAt.After(p.ExpiresAt) {
		return nil, fmt.Errorf("stored session has an invalid access token deadline")
	}
	if !p.RefreshToken.ExpiresAt.Equal(p.ExpiresAt) {
		return nil, fmt.Errorf("stored session has an invalid refresh token deadline")
	}
	session.accessExpiresAt = p.AccessToken.ExpiresAt
	session.scopes = p.Scopes
	session.version = p.Version
	session.csrfToken = p.CSRFToken
	return session, nil
}

func (s *Session) ToPrimitives() *SessionPrimitives {
	p := &SessionPrimitives{
		SessionId:    s.sessionId.String(),
		UserId:       s.userId.String(),
		Role:         s.role.String(),
		ExpiresAt:    s.expiresAt,
		Memberships:  s.memberships,
		Picture:      s.picture,
		Scopes:       s.scopes,
		CSRFToken:    s.csrfToken,
		AccessToken:  AccessTokenPrimitives{JTI: s.accessTokenId.String(), ExpiresAt: s.accessExpiresAt},
		RefreshToken: RefreshTokenPrimitives{JTI: s.refreshTokenId.String(), ExpiresAt: s.expiresAt},
		Version:      s.version,
	}
	return p
}
