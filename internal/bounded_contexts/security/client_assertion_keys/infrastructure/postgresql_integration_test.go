//go:build integration

package infrastructure_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/pem"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/client_assertion_keys"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/client_assertion_keys/domain_services"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/client_assertion_keys/infrastructure"
	keyPairInfrastructure "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
	"github.com/isaac-olle/gas-backoffice/test/integrationtest"
)

const integrationPublicKey = `-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEArRj90RkbqGVRcp1xYi63
L+ZKaqMi3IVFhm6adSM+SNJsdiEkcMjrXu8iKlxN19kfJFN/fDlKwZuDgdKLq2/X
QqKpQHItF6kgNbuzfkNWbLkzebWn5sokC9BqgStH4Inob5Plg8T4v2Po7JIn8098
bGtxNPLObG/+heX7JQNZDyocWpQWD4G4BrvgimfKGH4azvBmLHR4dayCrii7GR2I
W1kY4MmhX84TNLCqFnzZdd0GswyGJHVnyrpUvEJFaHmr+97I8vDBvFPJ2w2dEXN1
+BC5dJHqmLjr6qV+6Dqq56Gn8DcestRxtiS20np4Z2cMSCgqtgp1l1zHSjMO/rGX
WQIDAQAB
-----END PUBLIC KEY-----
`

func TestIntegrationPostgresClientAssertionKeyRepository(t *testing.T) {
	t.Parallel()
	pool := integrationtest.Postgres(t)
	ctx := context.Background()
	_, rawSubscriptionID := integrationtest.BackofficeSubscription(t, pool)
	subscriptionID, err := ids.NewSubscriptionIdFromString(rawSubscriptionID)
	require.NoError(t, err)
	repo := infrastructure.NewPostgresClientAssertionKeyRepository(pool)
	clientID := integrationtest.BackofficeClient(t, pool, subscriptionID)
	keyID := ids.NewClientAssertionKeyId()
	t.Cleanup(func() { _ = repo.HardDelete(ctx, keyID) })

	key, err := client_assertion_keys.NewClientAssertionKeyForSubscription(keyID, clientID, subscriptionID, "RS256", integrationPublicKey)
	require.NoError(t, err)
	require.NoError(t, repo.Insert(ctx, key))
	require.ErrorIs(t, repo.Insert(ctx, key), persistance.ErrAlreadyExists)

	byID, err := repo.SearchById(ctx, keyID)
	require.NoError(t, err)
	require.NotNil(t, byID)
	assert.Equal(t, "RS256", byID.ToPrimitives().Algorithm)
	assert.Equal(t, []byte(integrationPublicKey), byID.ToPrimitives().PublicKey)

	byClient, err := repo.FindByClientId(ctx, clientID)
	require.NoError(t, err)
	require.NotNil(t, byClient)
	assert.Equal(t, keyID.String(), byClient.ToPrimitives().Id)

	require.NoError(t, repo.SoftDelete(ctx, keyID))
	missing, err := repo.SearchById(ctx, keyID)
	require.NoError(t, err)
	assert.Nil(t, missing)
}

func TestIntegrationJwtAssertionVerifierWithPostgresKeyRepository(t *testing.T) {
	t.Parallel()
	pool := integrationtest.Postgres(t)
	ctx := context.Background()
	_, rawSubscriptionID := integrationtest.BackofficeSubscription(t, pool)
	subscriptionID, err := ids.NewSubscriptionIdFromString(rawSubscriptionID)
	require.NoError(t, err)
	clientID := integrationtest.BackofficeClient(t, pool, subscriptionID)
	keyID := ids.NewClientAssertionKeyId()
	privatePEM, publicPEM, err := keyPairInfrastructure.NewPEMKeyGenerator().Generate("ES256")
	require.NoError(t, err)
	key, err := client_assertion_keys.NewClientAssertionKeyForSubscription(keyID, clientID, subscriptionID, "ES256", publicPEM)
	require.NoError(t, err)
	repo := infrastructure.NewPostgresClientAssertionKeyRepository(pool)
	t.Cleanup(func() { _ = repo.HardDelete(ctx, keyID) })
	require.NoError(t, repo.Insert(ctx, key))

	block, _ := pem.Decode([]byte(privatePEM))
	require.NotNil(t, block)
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	require.NoError(t, err)
	privateKey, ok := parsed.(*ecdsa.PrivateKey)
	require.True(t, ok)
	wrongPrivatePEM, _, err := keyPairInfrastructure.NewPEMKeyGenerator().Generate("ES256")
	require.NoError(t, err)
	wrongBlock, _ := pem.Decode([]byte(wrongPrivatePEM))
	require.NotNil(t, wrongBlock)
	wrongParsed, err := x509.ParsePKCS8PrivateKey(wrongBlock.Bytes)
	require.NoError(t, err)
	wrongPrivateKey, ok := wrongParsed.(*ecdsa.PrivateKey)
	require.True(t, ok)

	const audience = "https://gas.example/oidc/token"
	verifier := infrastructure.NewJwtAssertionVerifier(domain_services.NewClientAssertionKeyFinder(repo), audience)
	expiresAt := time.Now().Add(time.Minute).Truncate(time.Second)
	for _, tt := range []struct {
		name     string
		change   string
		value    any
		wrongKey bool
		wantErr  bool
	}{
		{name: "accepts all required claims"},
		{name: "accepts an audience array", change: "aud", value: []string{audience}},
		{name: "rejects a different issuer", change: "iss", value: "different-client", wantErr: true},
		{name: "rejects a different audience", change: "aud", value: "https://other.example/oidc/token", wantErr: true},
		{name: "requires an audience", change: "aud", wantErr: true},
		{name: "rejects an expired assertion", change: "exp", value: time.Now().Add(-time.Minute).Unix(), wantErr: true},
		{name: "requires an expiration", change: "exp", wantErr: true},
		{name: "requires a jti", change: "jti", wantErr: true},
		{name: "rejects the wrong signature", wrongKey: true, wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			claims := jwt.MapClaims{
				"iss": clientID.String(), "sub": clientID.String(), "aud": audience, "jti": "assertion-id", "exp": expiresAt.Unix(),
			}
			if tt.change != "" {
				if tt.value == nil {
					delete(claims, tt.change)
				} else {
					claims[tt.change] = tt.value
				}
			}
			signingKey := privateKey
			if tt.wrongKey {
				signingKey = wrongPrivateKey
			}
			signed, err := jwt.NewWithClaims(jwt.SigningMethodES256, claims).SignedString(signingKey)
			require.NoError(t, err)
			verified, err := verifier.Verify(ctx, signed)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, clientID, verified.ClientID)
			assert.Equal(t, "assertion-id", verified.JWTID)
			assert.True(t, expiresAt.Equal(verified.ExpiresAt))
		})
	}
}
