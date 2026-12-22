//go:build integration

package infrastructure_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
	"github.com/isaac-olle/gas-backoffice/test/integrationtest"
)

func TestIntegrationPostgresScopeRepository(t *testing.T) {
	t.Parallel()
	pool := integrationtest.Postgres(t)
	ctx := context.Background()
	_, rawSubscriptionID := integrationtest.BackofficeSubscription(t, pool)
	subscriptionID, err := ids.NewSubscriptionIdFromString(rawSubscriptionID)
	require.NoError(t, err)
	protectedResourceID := ids.NewProtectedResourceId()
	err = integrationtest.InsertProtectedResource(ctx, pool, protectedResourceID.String(), "Scope Parent", subscriptionID.String())
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM backoffice.protected_resources WHERE id=$1`, protectedResourceID.String())
	})

	repo := infrastructure.NewPostgresScopeRepository(pool)
	id := ids.NewScopeId()
	t.Cleanup(func() { _ = repo.HardDelete(ctx, id) })
	ownership := scopes.NewOwnershipFromVos(protectedResourceID, subscriptionID)
	scope, err := scopes.NewScope(id, "Integration Scope", ownership, false)
	require.NoError(t, err)
	clientID := ids.NewClientId()
	require.NoError(t, repo.Insert(ctx, scope))
	require.ErrorIs(t, repo.Insert(ctx, scope), persistance.ErrAlreadyExists)
	scope.AddAllowedClient(clientID)
	require.NoError(t, repo.Save(ctx, scope))
	require.ErrorIs(t, repo.Save(ctx, scope), persistance.ErrConcurrentModification)

	loaded, err := repo.SearchById(ctx, id)
	require.NoError(t, err)
	require.NotNil(t, loaded)
	assert.Equal(t, protectedResourceID, loaded.ParentProtectedResourceId())
	assert.Equal(t, subscriptionID, loaded.SubscriptionId())
	assert.Equal(t, []string{clientID.String()}, loaded.ToPrimitives().AllowedClientIds)

	matched, err := repo.Matching(ctx, criteria.Criteria{Filters: []criteria.Filter{{Field: "id", Operator: criteria.Equals, Value: id.String()}}})
	require.NoError(t, err)
	require.Len(t, matched, 1)
	missing, err := repo.SearchById(ctx, ids.NewScopeId())
	require.NoError(t, err)
	assert.Nil(t, missing)

	// Hard deletion publishes the event before its subscriber cleans up the scopes.
	_, err = pool.Exec(ctx, "DELETE FROM backoffice.protected_resources WHERE id = $1", protectedResourceID.String())
	require.NoError(t, err)
	children, err := repo.FindByDeletedResource(ctx, protectedResourceID, subscriptionID)
	require.NoError(t, err)
	require.Len(t, children, 1)
	assert.Equal(t, id, children[0].Id())
	assert.Equal(t, subscriptionID, children[0].SubscriptionId())

	require.NoError(t, repo.SoftDelete(ctx, id))
	deleted, err := repo.SearchById(ctx, id)
	require.NoError(t, err)
	assert.Nil(t, deleted)
}

func TestIntegrationPostgresClientProjectionRepository(t *testing.T) {
	t.Parallel()
	pool := integrationtest.Postgres(t)
	ctx := context.Background()
	_, rawSubscriptionID := integrationtest.BackofficeSubscription(t, pool)
	subscriptionID, err := ids.NewSubscriptionIdFromString(rawSubscriptionID)
	require.NoError(t, err)
	clientID := ids.NewClientId()
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM backoffice.clients WHERE id=$1`, clientID.String()) })
	err = integrationtest.InsertClient(ctx, pool, clientID.String(), "Projection Client", subscriptionID.String())
	require.NoError(t, err)

	repo := infrastructure.NewClientProjectionRepository(pool)
	projection, err := repo.FindClientProjection(ctx, clientID)
	require.NoError(t, err)
	require.NotNil(t, projection)
	assert.Equal(t, clientID, projection.ClientId)
	assert.Equal(t, subscriptionID, projection.SubscriptionId)

	missing, err := repo.FindClientProjection(ctx, ids.NewClientId())
	require.NoError(t, err)
	assert.Nil(t, missing)

	_, err = pool.Exec(ctx, `UPDATE backoffice.clients SET deleted_at=NOW() WHERE id=$1`, clientID.String())
	require.NoError(t, err)
	deleted, err := repo.FindClientProjection(ctx, clientID)
	require.NoError(t, err)
	assert.Nil(t, deleted)
}
