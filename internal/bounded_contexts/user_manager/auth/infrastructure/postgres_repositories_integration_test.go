//go:build integration

package infrastructure_test

import (
	"context"
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	authDomain "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/infrastructure"
	userProjection "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/infrastructure/user_projection"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/vos"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/users"
	userInfrastructure "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/users/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	persistanceInfra "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/isaac-olle/gas-backoffice/test/integrationtest"
)

func TestIntegrationPostgresSessionRepository(t *testing.T) {
	t.Parallel()
	pool := integrationtest.Postgres(t)
	encrypter, err := persistanceInfra.NewAESEncrypter(base64.StdEncoding.EncodeToString(make([]byte, 32)))
	require.NoError(t, err)
	repo := infrastructure.NewPostgresSessionRepository(pool, encrypter)
	otherRepo := infrastructure.NewPostgresSessionRepository(pool, encrypter)
	checkSessionRepository(t, repo, otherRepo,
		func(ctx context.Context, id ids.SessionId) (string, error) {
			var encrypted string
			err := pool.QueryRow(ctx, `SELECT csrf_token FROM user_manager.sessions WHERE id = $1`, id.String()).Scan(&encrypted)
			return encrypted, err
		},
		func(ctx context.Context, id ids.SessionId) error {
			_, err := pool.Exec(ctx, `UPDATE user_manager.sessions SET expires_at = NOW() - INTERVAL '1 second' WHERE id = $1`, id.String())
			return err
		})
}

func TestIntegrationPostgresSessionRepositoryIgnoresLegacySessions(t *testing.T) {
	t.Parallel()
	pool := integrationtest.Postgres(t)
	ctx := t.Context()
	id := ids.NewSessionId()
	t.Cleanup(func() {
		_, err := pool.Exec(context.Background(), `DELETE FROM user_manager.sessions WHERE id = $1`, id.String())
		assert.NoError(t, err)
	})
	_, err := pool.Exec(ctx, `
		INSERT INTO user_manager.sessions (id, user_id, user_role, refresh_token_id)
		VALUES ($1, $2, $3, $4::text::uuid)
	`, id.String(), ids.NewUserId().String(), vo.SubscriptionUserRole.String(), ids.NewTokenId().String())
	require.NoError(t, err)

	encrypter, err := persistanceInfra.NewAESEncrypter(base64.StdEncoding.EncodeToString(make([]byte, 32)))
	require.NoError(t, err)
	repo := infrastructure.NewPostgresSessionRepository(pool, encrypter)
	session, err := repo.SearchById(ctx, id)
	require.NoError(t, err)
	require.Nil(t, session)

	matches, err := repo.Matching(ctx, criteria.Criteria{Filters: []criteria.Filter{
		{Field: "id", Operator: criteria.Equals, Value: id.String()},
	}})
	require.NoError(t, err)
	require.Empty(t, matches)
}

func TestIntegrationPostgresIdpConfigRepository(t *testing.T) {
	t.Parallel()
	pool := integrationtest.Postgres(t)
	ctx := context.Background()
	id := ids.NewIdentityProviderId().String()
	referenceName := "google"
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM backoffice.identity_providers WHERE id=$1`, id) })
	_, err := pool.Exec(ctx, `INSERT INTO backoffice.identity_providers (id,reference_name,name,issuer,client_id,authorization_endpoint,token_endpoint,jwks_uri) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, id, referenceName, "Integration IdP", "https://issuer.example/"+id, "client", "https://issuer.example/auth", "https://issuer.example/token", "https://issuer.example/jwks")
	require.NoError(t, err)

	repo := infrastructure.NewPostgresIdpConfigRepository(pool)
	idpReferenceName, err := vos.NewFromString(referenceName)
	require.NoError(t, err)
	config, err := repo.FindByReferenceName(ctx, idpReferenceName)
	require.NoError(t, err)
	require.NotNil(t, config)
	assert.Equal(t, referenceName, config.IdpReferenceName)

	_, err = pool.Exec(ctx, `UPDATE backoffice.identity_providers SET enabled=FALSE WHERE id=$1`, id)
	require.NoError(t, err)
	config, err = repo.FindByReferenceName(ctx, idpReferenceName)
	require.NoError(t, err)
	assert.Nil(t, config)
}

func TestIntegrationPostgresUserProjectionRepository(t *testing.T) {
	t.Parallel()
	pool := integrationtest.Postgres(t)
	ctx := context.Background()
	repo := userProjection.NewUserProjectionRepository(pool)
	id := ids.NewUserId()
	email := "projection-" + id.String() + "@example.test"
	user, err := users.NewSubscriptionUser(id, "Projection User", email)
	require.NoError(t, err)
	_, rawSubscriptionID := integrationtest.BackofficeSubscription(t, pool)
	subscriptionID, err := ids.NewSubscriptionIdFromString(rawSubscriptionID)
	require.NoError(t, err)
	membership := vo.NewSubscriptionMembership(subscriptionID, vo.UserSubscriptionRole)
	user.AddMembership(membership)
	adminID := ids.NewUserId()
	author, err := vo.NewUserAuthorFromString(adminID.String(), adminID.String(), vo.SystemAdministratorRole)
	require.NoError(t, err)
	ctx = vo.WithAuthor(ctx, author)
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM user_manager.users WHERE id=$1`, id.String()) })
	userRepo := userInfrastructure.NewPostgresUserRepository(pool)
	require.NoError(t, userRepo.Insert(ctx, user))
	_, err = pool.Exec(ctx, `INSERT INTO user_manager.subscription_members (subscription_id, user_id) VALUES ($1, $2)`, rawSubscriptionID, id.String())
	require.NoError(t, err)

	projection, err := repo.FindByEmail(ctx, email)
	require.NoError(t, err)
	require.NotNil(t, projection)
	assert.Equal(t, id.String(), projection.UserId)
	assert.Equal(t, adminID.String(), projection.AdminId)
	assert.Equal(t, vo.SubscriptionUserRole.String(), projection.SystemRole)
	assert.Equal(t, []vo.SubscriptionMembership{membership}, projection.Memberships)

	authorizationSession, err := authDomain.NewSession(id.String(), vo.SubscriptionUserRole.String())
	require.NoError(t, err)
	currentAuthorization, err := repo.FindUser(ctx, authorizationSession)
	require.NoError(t, err)
	require.NotNil(t, currentAuthorization)
	assert.Equal(t, id, currentAuthorization.UserId)
	assert.Equal(t, vo.SubscriptionUserRole, currentAuthorization.Role)
	assert.Equal(t, []vo.SubscriptionMembership{membership}, currentAuthorization.Memberships)
	_, err = pool.Exec(ctx, `DELETE FROM user_manager.subscription_members WHERE subscription_id = $1 AND user_id = $2`, rawSubscriptionID, id.String())
	require.NoError(t, err)
	currentAuthorization, err = repo.FindUser(ctx, authorizationSession)
	require.NoError(t, err)
	assert.Empty(t, currentAuthorization.Memberships)
	projection, err = repo.FindByEmail(ctx, email)
	require.NoError(t, err)
	assert.Empty(t, projection.Memberships)
	var cachedMemberships int
	require.NoError(t, pool.QueryRow(ctx, `SELECT jsonb_array_length(memberships) FROM user_manager.users WHERE id = $1`, id.String()).Scan(&cachedMemberships))
	assert.Equal(t, 1, cachedMemberships)

	require.NoError(t, userRepo.SoftDelete(ctx, id))
	currentAuthorization, err = repo.FindUser(ctx, authorizationSession)
	require.NoError(t, err)
	assert.Nil(t, currentAuthorization)

	_, err = repo.FindByEmail(ctx, "missing-"+email)
	assert.Error(t, err)
}
