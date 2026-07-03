package verify_jwt_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/hex"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs"
)

// Generate a fresh RSA key pair for the tests in this package.
var stubPrivKeyHex, stubPubKeyHex = newRSAFixtureHex()

func newRSAFixtureHex() (string, string) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	privateDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		panic(err)
	}
	publicDER, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		panic(err)
	}
	return hex.EncodeToString(privateDER), hex.EncodeToString(publicDER)
}

// mockTokenVerifier stubs key_pairs.TokenVerifier.
type mockTokenVerifier struct {
	claims     *key_pairs.TokenClaims
	err        error
	gotToken   string
	gotKeyPair *key_pairs.KeyPair
}

func (m *mockTokenVerifier) Verify(_ context.Context, token string, kp *key_pairs.KeyPair) (*key_pairs.TokenClaims, error) {
	m.gotToken = token
	m.gotKeyPair = kp
	return m.claims, m.err
}

// mockJwtDecoder stubs key_pairs.JwtDecoder.
type mockJwtDecoder struct {
	kid      string
	err      error
	gotToken string
}

func (m *mockJwtDecoder) ExtractKeyId(_ context.Context, token string) (string, error) {
	m.gotToken = token
	return m.kid, m.err
}

// newKeyPairMother builds a valid KeyPair with fresh random IDs.
func newKeyPairMother(t *testing.T) *key_pairs.KeyPair {
	t.Helper()
	kp, err := key_pairs.NewKeyPair(
		uuid.New().String(),
		uuid.New().String(),
		"RS256",
		stubPrivKeyHex,
		stubPubKeyHex,
	)
	require.NoError(t, err)
	return kp
}

// newValidClaimsMother builds a valid TokenClaims struct.
func newValidClaimsMother(t *testing.T, issuer string) *key_pairs.TokenClaims {
	t.Helper()
	claims, err := key_pairs.NewTokenClaims(map[string]any{
		"sub":  uuid.New().String(),
		"iss":  issuer,
		"aud":  issuer,
		"role": "admin",
	})
	require.NoError(t, err)
	return claims
}
