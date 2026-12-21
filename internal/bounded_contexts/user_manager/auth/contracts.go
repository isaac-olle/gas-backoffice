package auth

import (
	"context"
	"crypto/sha256"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/vos"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
)

const (
	TokenTypeClaim   = "typ"
	AccessTokenType  = "backoffice_access"
	RefreshTokenType = "backoffice_refresh"
	LoginStateTTL    = 10 * time.Minute
)

type SessionRepository interface {
	persistance.Repository[*Session, ids.SessionId]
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
	SessionID ids.SessionId
	TokenID   ids.TokenId
	UserID    ids.UserId
	Picture   string
}

type RefreshTokenVerifier interface {
	Verify(ctx context.Context, token string) (*RefreshTokenClaims, error)
}

type AccessTokenClaims struct {
	SessionID   ids.SessionId
	TokenID     ids.TokenId
	Subject     ids.UserId
	Role        vo.Role
	Memberships []vo.SubscriptionMembership
	Picture     string
	Scope       string
	Scopes      []string
}

type AccessTokenVerifier interface {
	VerifyAccess(ctx context.Context, token string) (AccessTokenClaims, error)
}

type SessionTokenResolver interface {
	ResolveAccessToken(ctx context.Context, accessToken, csrfToken string, requireCSRF bool) (*Session, error)
	ResolveRefreshToken(ctx context.Context, refreshToken, csrfToken string, requireCSRF bool) (*Session, error)
}
