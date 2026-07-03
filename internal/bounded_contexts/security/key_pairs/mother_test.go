package key_pairs_test

import (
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

// newKeyPairMother creates a valid KeyPair with random IDs for use in tests.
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
