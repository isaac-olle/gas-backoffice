package generate_jwt_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/hex"
	"testing"
	"time"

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

// mockTokenGenerator stubs the JWT token generator.
type mockTokenGenerator struct {
	token      string
	err        error
	gotKeyPair *key_pairs.KeyPair
	gotClaims  map[string]any
}

func (m *mockTokenGenerator) Generate(_ context.Context, claims map[string]any, kp *key_pairs.KeyPair, _ time.Duration) (string, error) {
	m.gotKeyPair = kp
	m.gotClaims = claims
	return m.token, m.err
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
