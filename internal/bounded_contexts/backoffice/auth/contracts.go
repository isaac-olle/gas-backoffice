package auth

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/vos"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

const (
	TokenTypeClaim   = "typ"
	AccessTokenType  = "backoffice_access"
	RefreshTokenType = "backoffice_refresh"
)

// SessionRepository persists the server-side state that makes JWT sessions
// revocable. Access and refresh tokens share the same session ID.
type SessionRepository interface {
	SaveSession(context.Context, *Session) error
	IsActive(context.Context, ids.SessionId) (bool, error)
	Logout(context.Context, ids.SessionId) error
}

type RefreshTokenRepository interface {
	IsCurrentRefreshToken(ctx context.Context, sessionID ids.SessionId, tokenID ids.RefreshTokenId) (bool, error)
	RotateRefreshToken(ctx context.Context, sessionID ids.SessionId, current, replacement ids.RefreshTokenId) (bool, error)
}

type IdpConnector interface {
	Connect(ctx context.Context, idp *IdpConfig) (string, error)
}

type AuthorizationState struct {
	CodeVerifier     string
	IdpReferenceName string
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
	SessionID ids.SessionId
	TokenID   ids.RefreshTokenId
	UserID    string
	Picture   string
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
