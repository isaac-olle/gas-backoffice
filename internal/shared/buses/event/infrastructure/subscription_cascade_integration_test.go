//go:build integration

package infrastructure_test

import (
	"context"
	"encoding/base64"
	"testing"
	"time"

	"github.com/isaac-olle/gas-backoffice/cmd/api/bootstrap/modules"
	authInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients"
	clientinfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/infrastructure"
	deleteSubscription "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/subscriptions/application/soft_delete"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs"
	keyPairInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs/infrastructure"
	commandinfra "github.com/isaac-olle/gas-backoffice/internal/shared/buses/command/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/application/audit"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/application/outbox"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/infrastructure"
	queryinfra "github.com/isaac-olle/gas-backoffice/internal/shared/buses/query/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/security"
	"github.com/isaac-olle/gas-backoffice/internal/shared/logger"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
	pg "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/isaac-olle/gas-backoffice/test/integrationtest"
	"github.com/stretchr/testify/require"
)

func TestIntegrationSubscriptionDeletionCascadesThroughOutbox(t *testing.T) {
	pool := integrationtest.Postgres(t)
	ctx := context.Background()
	owner, rawSubscription := integrationtest.BackofficeSubscription(t, pool)
	subscriptionID, err := ids.NewSubscriptionIdFromString(rawSubscription)
	require.NoError(t, err)
	clientID, resourceID, scopeID := ids.NewClientId(), ids.NewProtectedResourceId(), ids.NewScopeId()
	secretID, assertionID, keyPairID := ids.NewClientSecretId(), ids.NewClientAssertionKeyId(), ids.NewKeyPairId()
	type cascadeRow struct {
		table     string
		id        string
		eventType event.Type
	}
	children := []cascadeRow{
		{"backoffice.clients", clientID.String(), backoffice.ClientDeletedType},
		{"backoffice.protected_resources", resourceID.String(), backoffice.ProtectedResourceDeletedType},
		{"backoffice.scopes", scopeID.String(), backoffice.ScopeDeletedType},
		{"security.client_secrets", secretID.String(), security.ClientSecretDeletedType},
		{"security.client_assertion_keys", assertionID.String(), security.ClientAssertionKeyDeletedType},
		{"security.key_pairs", keyPairID.String(), security.KeyPairDeletedType},
	}
	t.Cleanup(func() {
		aggregateIDs := []string{rawSubscription}
		for _, child := range children {
			_, _ = pool.Exec(ctx, "DELETE FROM "+child.table+" WHERE id = $1", child.id)
			aggregateIDs = append(aggregateIDs, child.id)
		}
		_, _ = pool.Exec(ctx, "DELETE FROM events.outbox_event_bus WHERE aggregate_id = ANY($1)", aggregateIDs)
		_, _ = pool.Exec(ctx, "DELETE FROM events.failed_events WHERE aggregate_id = ANY($1)", aggregateIDs)
		_, _ = pool.Exec(ctx, "DELETE FROM events.audit_events WHERE aggregate_id = ANY($1)", aggregateIDs)
	})
	_, err = pool.Exec(ctx, "INSERT INTO backoffice.clients (id,name,subscription_id) VALUES ($1,'Client',$2)", clientID.String(), rawSubscription)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, "INSERT INTO backoffice.protected_resources (id,name,subscription_id) VALUES ($1,'Resource',$2)", resourceID.String(), rawSubscription)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, "INSERT INTO backoffice.scopes (id,name,protected_resource_id,subscription_id,enabled) VALUES ($1,'read',$2,$3,FALSE)",
		scopeID.String(), resourceID.String(), rawSubscription)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, "INSERT INTO security.client_secrets (id,client_id,subscription_id,secret_hash) VALUES ($1,$2,$3,'hash')",
		secretID.String(), clientID.String(), rawSubscription)
	require.NoError(t, err)
	privateKey, publicKey, err := keyPairInfra.NewPEMKeyGenerator().Generate("RS256")
	require.NoError(t, err)
	_, err = pool.Exec(ctx, "INSERT INTO security.client_assertion_keys (id,client_id,subscription_id,algorithm,public_key) VALUES ($1,$2,$3,'RS256',$4)",
		assertionID.String(), clientID.String(), rawSubscription, []byte(publicKey))
	require.NoError(t, err)
	encrypter, err := pg.NewAESEncrypter(base64.StdEncoding.EncodeToString(make([]byte, 32)))
	require.NoError(t, err)
	keyPair, err := key_pairs.NewKeyPair(keyPairID.String(), resourceID.String(), "RS256", privateKey, publicKey)
	require.NoError(t, err)
	require.NoError(t, keyPairInfra.NewPostgresKeyPairRepository(pool, encrypter).Insert(ctx, keyPair))

	log := logger.DummyLogger{}
	repo := infrastructure.NewOutboxRepository(pool)
	eventBus := outbox.NewEventBus(repo, log)
	subs := modules.NewSubscriptionManager()
	subs.AddInMemorySubscription(audit.NewSubscriber(infrastructure.NewPostgresAuditRepository(pool)))
	commands := commandinfra.NewTransactionalCommandBus(commandinfra.NewCommandBus(), pg.NewPostgresUnitOfWork(pool))
	queries := queryinfra.NewQueryBus()
	sessionStore := authInfra.NewPostgresSessionRepository(pool, encrypter)
	modules.RegisterBackoffice(pool, commands, queries, eventBus, subs, encrypter, sessionStore, "", "", "", "", "", "", "")
	modules.RegisterSecurity(pool, commands, queries, eventBus, subs, encrypter, "https://gas.example/oidc/token")
	registry := event.NewBuilderRegistry()
	modules.RegisterEventBuilders(registry)
	failedEvents := infrastructure.NewPostgresFailedEventsRepository(pool)
	consumer := infrastructure.NewOutboxConsumer(repo, failedEvents, subs.Build(), registry, time.Second, log)

	author, err := vo.NewUserAuthorFromString(owner, owner, vo.SystemAdministratorRole)
	require.NoError(t, err)
	require.NoError(t, commands.Dispatch(vo.WithAuthor(ctx, author), deleteSubscription.NewCommand(subscriptionID, author)))

	lateClient, err := clients.NewClient(ids.NewClientId(), "Late Client", clients.NewOwnership(subscriptionID), nil, nil, false, false)
	require.NoError(t, err)
	require.ErrorIs(t, clientinfra.NewPostgresClientRepository(pool).Insert(ctx, lateClient), persistance.ErrParentUnavailable)
	consumer.Poll(ctx)
	consumer.Poll(ctx)

	for _, row := range append(children, cascadeRow{"backoffice.subscriptions", rawSubscription, backoffice.SubscriptionDeletedType}) {
		var deleted bool
		require.NoError(t, pool.QueryRow(ctx, "SELECT deleted_at IS NOT NULL FROM "+row.table+" WHERE id = $1", row.id).Scan(&deleted))
		require.True(t, deleted, row.table)
		var count int
		require.NoError(t, pool.QueryRow(ctx, "SELECT COUNT(*) FROM events.audit_events WHERE aggregate_id = $1 AND event_type = $2",
			row.id, row.eventType.String()).Scan(&count))
		require.Equal(t, 1, count, row.table)
	}
}
