//go:build integration

package infrastructure_test

import (
	"context"
	"encoding/base64"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/infrastructure"
	userProjection "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/infrastructure/user_projection"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/vos"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/users"
	userInfrastructure "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/users/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	persistanceInfra "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/isaac-olle/gas-backoffice/test/integrationtest"
)

func TestIntegrationPostgresSessionRepository(t *testing.T) {
	t.Parallel()
	pool := integrationtest.Postgres(t)
	ctx := context.Background()
	encrypter, err := persistanceInfra.NewAESEncrypter(base64.StdEncoding.EncodeToString(make([]byte, 32)))
	require.NoError(t, err)
	repo := infrastructure.NewPostgresSessionRepository(pool, encrypter)
	session, err := auth.NewSessionWithMembershipsAndPicture(
		ids.NewUserId().String(), vo.SubscriptionUserRole.String(), ids.NewUserId().String(), "", nil, infrastructure.RandomCSRFTokenGenerator{},
	)
	require.NoError(t, err)
	sessionID, err := ids.NewSessionIdFromString(session.ToPrimitives().SessionId)
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM backoffice.sessions WHERE id=$1`, sessionID.String()) })

	require.NoError(t, repo.SaveSession(ctx, session))
	var encryptedCSRFToken string
	require.NoError(t, pool.QueryRow(ctx, `SELECT csrf_token FROM backoffice.sessions WHERE id=$1`, sessionID.String()).Scan(&encryptedCSRFToken))
	assert.NotEqual(t, session.ToPrimitives().CSRFToken, encryptedCSRFToken)
	decryptedCSRFToken, err := encrypter.Decrypt(encryptedCSRFToken)
	require.NoError(t, err)
	assert.Equal(t, session.ToPrimitives().CSRFToken, decryptedCSRFToken)
	active, err := repo.IsActive(ctx, sessionID)
	require.NoError(t, err)
	assert.True(t, active)

	expiresAt, err := repo.FindCurrentRefreshTokenExpiry(ctx, sessionID, session.RefreshTokenId())
	require.NoError(t, err)
	require.WithinDuration(t, session.ExpiresAt(), expiresAt, time.Microsecond)

	type rotationResult struct {
		replacement ids.RefreshTokenId
		rotated     bool
		err         error
	}
	results := make(chan rotationResult, 2)
	start := make(chan struct{})
	for range 2 {
		go func() {
			replacement := ids.NewRefreshTokenId()
			<-start
			rotated, rotateErr := repo.RotateRefreshToken(ctx, sessionID, session.RefreshTokenId(), replacement)
			results <- rotationResult{replacement, rotated, rotateErr}
		}()
	}
	close(start)
	first, second := <-results, <-results
	require.NoError(t, first.err)
	require.NoError(t, second.err)
	require.NotEqual(t, first.rotated, second.rotated)
	var currentID ids.RefreshTokenId
	for _, result := range []rotationResult{first, second} {
		deadline, err := repo.FindCurrentRefreshTokenExpiry(ctx, sessionID, result.replacement)
		require.NoError(t, err)
		if result.rotated {
			currentID = result.replacement
			assert.True(t, deadline.Equal(expiresAt))
		} else {
			assert.True(t, deadline.IsZero())
		}
	}
	deadline, err := repo.FindCurrentRefreshTokenExpiry(ctx, sessionID, session.RefreshTokenId())
	require.NoError(t, err)
	assert.True(t, deadline.IsZero())

	_, err = pool.Exec(ctx, `UPDATE backoffice.sessions SET created_at = NOW() - INTERVAL '9 hours' WHERE id = $1`, sessionID.String())
	require.NoError(t, err)
	active, err = repo.IsActive(ctx, sessionID)
	require.NoError(t, err)
	assert.False(t, active)
	deadline, err = repo.FindCurrentRefreshTokenExpiry(ctx, sessionID, currentID)
	require.NoError(t, err)
	assert.True(t, deadline.IsZero())
	rotated, err := repo.RotateRefreshToken(ctx, sessionID, currentID, ids.NewRefreshTokenId())
	require.NoError(t, err)
	assert.False(t, rotated)
	csrf, err := repo.FindActiveCSRFToken(ctx, sessionID)
	require.NoError(t, err)
	assert.Empty(t, csrf)
	_, err = pool.Exec(ctx, `UPDATE backoffice.sessions SET created_at = NOW() WHERE id = $1`, sessionID.String())
	require.NoError(t, err)

	require.NoError(t, repo.Logout(ctx, sessionID))
	active, err = repo.IsActive(ctx, sessionID)
	require.NoError(t, err)
	assert.False(t, active)
	for _, result := range []rotationResult{first, second} {
		rotated, rotateErr := repo.RotateRefreshToken(ctx, sessionID, result.replacement, ids.NewRefreshTokenId())
		require.NoError(t, rotateErr)
		assert.False(t, rotated)
	}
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
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM backoffice.users WHERE id=$1`, id.String()) })
	userRepo := userInfrastructure.NewPostgresUserRepository(pool)
	require.NoError(t, userRepo.Insert(ctx, user))
	_, err = pool.Exec(ctx, `INSERT INTO backoffice.subscription_members (subscription_id, user_id) VALUES ($1, $2)`, rawSubscriptionID, id.String())
	require.NoError(t, err)

	projection, err := repo.FindByEmail(ctx, email)
	require.NoError(t, err)
	require.NotNil(t, projection)
	assert.Equal(t, id.String(), projection.UserId)
	assert.Equal(t, adminID.String(), projection.AdminId)
	assert.Equal(t, vo.SubscriptionUserRole.String(), projection.SystemRole)
	assert.Equal(t, []vo.SubscriptionMembership{membership}, projection.Memberships)

	role, memberships, err := repo.FindCurrentAuthorization(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, vo.SubscriptionUserRole, role)
	assert.Equal(t, []vo.SubscriptionMembership{membership}, memberships)
	_, err = pool.Exec(ctx, `DELETE FROM backoffice.subscription_members WHERE subscription_id = $1 AND user_id = $2`, rawSubscriptionID, id.String())
	require.NoError(t, err)
	_, memberships, err = repo.FindCurrentAuthorization(ctx, id)
	require.NoError(t, err)
	assert.Empty(t, memberships)
	projection, err = repo.FindByEmail(ctx, email)
	require.NoError(t, err)
	assert.Empty(t, projection.Memberships)
	assert.Empty(t, projection.SubscriptionIds)
	var cachedMemberships int
	require.NoError(t, pool.QueryRow(ctx, `SELECT jsonb_array_length(memberships) FROM backoffice.users WHERE id = $1`, id.String()).Scan(&cachedMemberships))
	assert.Equal(t, 1, cachedMemberships)

	require.NoError(t, userRepo.SoftDelete(ctx, id))
	role, memberships, err = repo.FindCurrentAuthorization(ctx, id)
	require.NoError(t, err)
	assert.Empty(t, role)
	assert.Empty(t, memberships)

	_, err = repo.FindByEmail(ctx, "missing-"+email)
	assert.Error(t, err)
}
