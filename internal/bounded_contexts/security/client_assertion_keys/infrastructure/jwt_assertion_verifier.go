package infrastructure

import (
	"context"

	"github.com/golang-jwt/jwt/v5"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/client_assertion_keys"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/client_assertion_keys/domain_services"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	sharedJwt "github.com/isaac-olle/gas-backoffice/internal/shared/crypto/jwt"
	"github.com/isaac-olle/gas-backoffice/internal/shared/crypto/key_factory"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

type JwtAssertionVerifier struct {
	finder   *domain_services.ClientAssertionKeyFinder
	audience string
}

func NewJwtAssertionVerifier(finder *domain_services.ClientAssertionKeyFinder, audience string) *JwtAssertionVerifier {
	return &JwtAssertionVerifier{finder: finder, audience: audience}
}

func (v *JwtAssertionVerifier) Verify(ctx context.Context, assertion string) (client_assertion_keys.VerifiedAssertion, error) {
	raw := jwt.MapClaims{}
	unverified, _, err := jwt.NewParser().ParseUnverified(assertion, raw)
	if err != nil {
		return client_assertion_keys.VerifiedAssertion{}, app_errors.UnauthorizedError(client_assertion_keys.ErrInvalidClientAssertion).
			WithDescription("cannot parse assertion JWT")
	}

	sub, ok := raw["sub"].(string)
	if !ok || sub == "" {
		return client_assertion_keys.VerifiedAssertion{}, app_errors.UnauthorizedError(client_assertion_keys.ErrInvalidClientAssertion).
			WithDescription("assertion must contain sub claim with client_id")
	}

	clientID, err := ids.NewClientIdFromString(sub)
	if err != nil {
		return client_assertion_keys.VerifiedAssertion{}, app_errors.UnauthorizedError(client_assertion_keys.ErrInvalidClientAssertion).
			WithDescription("invalid client_id in sub claim")
	}

	assertionKey, err := v.finder.FindByClientId(ctx, clientID)
	if err != nil {
		return client_assertion_keys.VerifiedAssertion{}, err
	}

	p := assertionKey.ToPrimitives()
	if unverified.Method.Alg() != p.Algorithm {
		return client_assertion_keys.VerifiedAssertion{}, app_errors.UnauthorizedError(client_assertion_keys.ErrInvalidClientAssertion).
			WithDescription("assertion algorithm does not match the registered key")
	}
	verifyingKey, err := key_factory.NewVerifyingKeyFromPEM(p.PublicKey, p.Algorithm)
	if err != nil {
		return client_assertion_keys.VerifiedAssertion{}, app_errors.UnauthorizedError(client_assertion_keys.ErrInvalidClientAssertion).
			WithDescription("invalid assertion key").WithCause(err, false)
	}

	claims, err := verifyingKey.VerifyString(assertion)
	if err != nil {
		return client_assertion_keys.VerifiedAssertion{}, app_errors.UnauthorizedError(client_assertion_keys.ErrInvalidClientAssertion).
			WithDescription("assertion signature verification failed").WithCause(err, false)
	}

	if v.audience == "" {
		return client_assertion_keys.VerifiedAssertion{}, app_errors.InternalError(client_assertion_keys.ErrInvalidClientAssertion).
			WithDescription("client assertion audience is not configured")
	}
	verifier := sharedJwt.NewClaimsVerifier().
		WithExpectedClaim("iss", sub).
		WithExpectedClaim("aud", v.audience).
		WithRequiredStringClaim("jti").
		WithVerifyExpiration()
	if err := verifier.Verify(claims); err != nil {
		return client_assertion_keys.VerifiedAssertion{}, app_errors.UnauthorizedError(client_assertion_keys.ErrInvalidClientAssertion).
			WithDescription("invalid assertion claims").WithCause(err, false)
	}
	jwtID, _ := claims["jti"].(string)
	expiresAt, err := jwt.MapClaims(claims).GetExpirationTime()
	if err != nil || expiresAt == nil {
		return client_assertion_keys.VerifiedAssertion{}, app_errors.UnauthorizedError(client_assertion_keys.ErrInvalidClientAssertion).
			WithDescription("assertion must contain a valid exp claim")
	}
	return client_assertion_keys.VerifiedAssertion{ClientID: clientID, JWTID: jwtID, ExpiresAt: expiresAt.Time}, nil
}
