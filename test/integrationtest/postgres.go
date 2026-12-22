// Package integrationtest contains helpers shared by integration tests.
package integrationtest

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients"
	clientInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources"
	prInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Postgres returns a connection to a database migrated with deploy/golang-migrate.
// TEST_POSTGRES_DSN must point to a migrated, disposable test database.
func Postgres(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Fatal("set TEST_POSTGRES_DSN to a migrated, disposable PostgreSQL test database")
	}

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("create PostgreSQL pool: %v", err)
	}
	if err = pool.Ping(context.Background()); err != nil {
		pool.Close()
		t.Fatalf("connect to PostgreSQL test database: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// BackofficeSubscription creates and cleans up a user and subscription for repository tests.
func BackofficeSubscription(t *testing.T, pool *pgxpool.Pool) (ownerID, subscriptionID string) {
	t.Helper()
	ownerID = uuid.NewString()
	subscriptionID = uuid.NewString()
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `INSERT INTO user_manager.users (id,name,email) VALUES ($1,$2,$3)`, ownerID, "Integration Owner", "owner-"+ownerID+"@example.test"); err != nil {
		t.Fatalf("insert integration owner: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO user_manager.subscriptions (id,name,owner_id) VALUES ($1,$2,$3)`, subscriptionID, "Integration Subscription", ownerID); err != nil {
		_, _ = pool.Exec(ctx, `DELETE FROM user_manager.users WHERE id=$1`, ownerID)
		t.Fatalf("insert integration subscription: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM user_manager.subscriptions WHERE id=$1`, subscriptionID)
		_, _ = pool.Exec(ctx, `DELETE FROM user_manager.users WHERE id=$1`, ownerID)
	})
	return ownerID, subscriptionID
}

// BackofficeClient creates an active client in the given subscription.
func BackofficeClient(t *testing.T, pool *pgxpool.Pool, subscriptionID ids.SubscriptionId) ids.ClientId {
	t.Helper()
	ctx := context.Background()
	clientID := ids.NewClientId()
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM backoffice.clients WHERE id = $1`, clientID.String())
	})
	if err := InsertClient(ctx, pool, clientID.String(), "Integration Client", subscriptionID.String()); err != nil {
		t.Fatalf("insert integration client: %v", err)
	}
	return clientID
}

// ProtectedResource creates a protected resource with its required subscription.
func ProtectedResource(t *testing.T, pool *pgxpool.Pool) (subscriptionID, protectedResourceID string) {
	t.Helper()
	_, subscriptionID = BackofficeSubscription(t, pool)
	protectedResourceID = uuid.NewString()
	if err := InsertProtectedResource(context.Background(), pool, protectedResourceID, "Integration Resource", subscriptionID); err != nil {
		t.Fatalf("insert integration protected resource: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM backoffice.protected_resources WHERE id=$1`, protectedResourceID)
	})
	return subscriptionID, protectedResourceID
}

func InsertClient(ctx context.Context, pool *pgxpool.Pool, rawID, name, rawSubscription string) error {
	id, err := ids.NewClientIdFromString(rawID)
	if err != nil {
		return err
	}
	sub, err := ids.NewSubscriptionIdFromString(rawSubscription)
	if err != nil {
		return err
	}
	client, err := clients.NewClient(id, name, clients.NewOwnership(sub), nil, []string{"client_credentials"}, false, false)
	if err != nil {
		return err
	}
	return clientInfra.NewPostgresClientRepository(pool).Insert(ctx, client)
}

func InsertProtectedResource(ctx context.Context, pool *pgxpool.Pool, rawID, name, rawSubscription string) error {
	id, err := ids.NewProtectedResourceIdFromString(rawID)
	if err != nil {
		return err
	}
	sub, err := ids.NewSubscriptionIdFromString(rawSubscription)
	if err != nil {
		return err
	}
	resource, err := protected_resources.NewProtectedResource(id, name, protected_resources.NewOwnership(sub), false)
	if err != nil {
		return err
	}
	return prInfra.NewPostgresProtectedResourceRepository(pool).Insert(ctx, resource)
}
