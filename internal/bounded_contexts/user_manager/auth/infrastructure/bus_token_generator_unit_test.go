package infrastructure_test

import (
	"context"
	"testing"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs"
	generateJWT "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs/application/generate_jwt_by_pr_id"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs/domain_services"
	keyPairInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs/infrastructure"
	keyPairMocks "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs/mocks"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth"
	authInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/infrastructure"
	queryInfra "github.com/isaac-olle/gas-backoffice/internal/shared/buses/query/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type tokenSpecRecorder struct {
	specs []key_pairs.TokenSpec
}

func (r *tokenSpecRecorder) Generate(_ context.Context, _ string, spec key_pairs.TokenSpec, _ *key_pairs.KeyPair, _ time.Duration) (string, error) {
	r.specs = append(r.specs, spec)
	return "signed-token", nil
}

func TestBusTokenGeneratorSignsDistinctAccessAndRefreshTypes(t *testing.T) {
	t.Parallel()

	resourceID := ids.NewProtectedResourceId()
	privateKey, publicKey, err := keyPairInfra.NewPEMKeyGenerator().Generate("ES256")
	require.NoError(t, err)
	keyPair, err := key_pairs.NewKeyPair(ids.NewKeyPairId().String(), resourceID.String(), "ES256", privateKey, publicKey)
	require.NoError(t, err)
	repository := keyPairMocks.NewMockRepository(t)
	repository.EXPECT().SearchByProtectedResourceId(mock.Anything, resourceID).Return(keyPair, nil).Twice()
	signer := &tokenSpecRecorder{}
	bus := queryInfra.NewQueryBus()
	bus.Register(generateJWT.QueryType, generateJWT.NewQueryHandler(generateJWT.NewService(domain_services.NewKeyPairFinder(repository), signer)))
	generator := authInfra.NewBusTokenGenerator(bus, resourceID.String(), "https://user-manager.example")
	userID := ids.NewUserId().String()
	session, err := auth.NewSession(userID, vo.SubscriptionUserRole.String())
	require.NoError(t, err)

	_, err = generator.Generate(context.Background(), session)
	require.NoError(t, err)
	_, err = generator.GenerateRefreshToken(context.Background(), session)
	require.NoError(t, err)

	require.Len(t, signer.specs, 2)
	require.Equal(t, "backoffice_access", signer.specs[0].ExtraClaims["typ"])
	require.Equal(t, "backoffice_refresh", signer.specs[1].ExtraClaims["typ"])
	p := session.ToPrimitives()
	require.Equal(t, p.AccessToken.JTI, signer.specs[0].JTI)
	require.Equal(t, p.RefreshToken.JTI, signer.specs[1].JTI)
	require.Equal(t, userID, signer.specs[0].Sub)
	require.Equal(t, vo.SubscriptionUserRole.String(), signer.specs[0].ExtraClaims["system_role"])
	require.Equal(t, vo.SubscriptionUserRole.String(), signer.specs[1].ExtraClaims["system_role"])
}
