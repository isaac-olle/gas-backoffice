package auth

import (
	"context"
	"crypto/sha256"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/vos"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

const (
	TokenTypeClaim   = "typ"
	AccessTokenType  = "backoffice_access"
	RefreshTokenType = "backoffice_refresh"
	LoginStateTTL    = 10 * time.Minute
)

// SessionRepository persists the server-side state that makes JWT sessions
// revocable. Access and refresh tokens share the same session ID.
type SessionRepository interface {
	SaveSession(context.Context, *Session) error
	IsActive(context.Context, ids.SessionId) (bool, error)
	Logout(context.Context, ids.SessionId) error
}

type RefreshTokenRepository interface {
	// FindCurrentRefreshTokenExpiry returns a zero time if the token or its session is no longer active.
	FindCurrentRefreshTokenExpiry(ctx context.Context, sessionID ids.SessionId, tokenID ids.RefreshTokenId) (time.Time, error)
	RotateRefreshToken(ctx context.Context, sessionID ids.SessionId, current, replacement ids.RefreshTokenId) (bool, error)
}

type IdpConnector interface {
	Connect(ctx context.Context, idp *IdpConfig, bindingHash LoginBindingHash) (string, error)
}

type LoginBindingHash [sha256.Size]byte

type AuthorizationState struct {
	CodeVerifier     string
	IdpReferenceName string
	LoginBindingHash LoginBindingHash
}

type StateDecoder interface {
	DecodeState(state string) (AuthorizationState, error)
}

type IdpConfigRepository interface {
	FindByReferenceName(ctx context.Context, referenceName vos.IdpReferenceName) (*IdpConfig, error)
}

type TokenExchangeResult struct {
	Sub           string
	Email         string
	Picture       string
	EmailVerified bool
}

type TokenEndpointClient interface {
	ExchangeCode(ctx context.Context, code, codeVerifier, idpReferenceName string) (TokenExchangeResult, error)
}

type TokenGenerator interface {
	Generate(ctx context.Context, session *Session) (string, error)
}

type RefreshTokenGenerator interface {
	GenerateRefreshToken(ctx context.Context, session *Session) (string, error)
}

type RefreshTokenClaims struct {
	SessionID        ids.SessionId
	TokenID          ids.RefreshTokenId
	UserID           string
	Picture          string
	SessionExpiresAt time.Time
}

type RefreshTokenVerifier interface {
	Verify(ctx context.Context, token string) (*RefreshTokenClaims, error)
}

type AccessTokenMembership struct {
	SubscriptionID string
	Role           string
}

type AccessTokenClaims struct {
	SessionID   string
	Subject     string
	Role        string
	Memberships []AccessTokenMembership
	Picture     string
	Scope       string
}

type AccessTokenVerifier interface {
	VerifyAccess(ctx context.Context, token string) (AccessTokenClaims, error)
	VerifyAccessSession(ctx context.Context, token string) (string, error)
}

type SessionTokenResolver interface {
	Resolve(ctx context.Context, accessToken, refreshToken string) (ids.SessionId, error)
}

type RefreshAuthorizationRepository interface {
	// FindCurrentAuthorization returns an empty role when the user is missing or deleted.
	FindCurrentAuthorization(ctx context.Context, userID ids.UserId) (vo.Role, []vo.SubscriptionMembership, error)
}

type CSRFTokenVerifier interface {
	Verify(context.Context, ids.SessionId, string) error
}
