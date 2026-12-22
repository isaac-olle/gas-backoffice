package infrastructure

import (
	"context"
	"fmt"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	pginfra "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresResourceProjection keeps user_manager.subscription_resources up to date with jsonb
// set and remove operations, so replaying an event leaves the same result.
type PostgresResourceProjection struct {
	postgres *pginfra.PostgresRepository[*subscriptions.Subscription]
}

func NewPostgresResourceProjection(db *pgxpool.Pool) *PostgresResourceProjection {
	return &PostgresResourceProjection{postgres: pginfra.NewPostgresRepository[*subscriptions.Subscription](db)}
}

func (r *PostgresResourceProjection) AssignClient(ctx context.Context, subscription ids.SubscriptionId, client ids.ClientId, name string) error {
	return r.exec(ctx, `UPDATE user_manager.subscription_resources SET clients = clients || jsonb_build_object($2::text, $3::text) WHERE subscription_id = $1`,
		subscription.String(), client.String(), name)
}

func (r *PostgresResourceProjection) ReleaseClient(ctx context.Context, subscription ids.SubscriptionId, client ids.ClientId) error {
	return r.exec(ctx, `UPDATE user_manager.subscription_resources SET clients = clients - $2::text WHERE subscription_id = $1`,
		subscription.String(), client.String())
}

func (r *PostgresResourceProjection) AssignProtectedResource(ctx context.Context, subscription ids.SubscriptionId, resource ids.ProtectedResourceId, name string) error {
	return r.exec(ctx, `UPDATE user_manager.subscription_resources SET protected_resources = protected_resources || jsonb_build_object($2::text, $3::text) WHERE subscription_id = $1`,
		subscription.String(), resource.String(), name)
}

func (r *PostgresResourceProjection) ReleaseProtectedResource(ctx context.Context, subscription ids.SubscriptionId, resource ids.ProtectedResourceId) error {
	return r.exec(ctx, `UPDATE user_manager.subscription_resources SET protected_resources = protected_resources - $2::text WHERE subscription_id = $1`,
		subscription.String(), resource.String())
}

func (r *PostgresResourceProjection) AssignScope(ctx context.Context, subscription ids.SubscriptionId, scope ids.ScopeId, resource ids.ProtectedResourceId, name string) error {
	return r.exec(ctx, `UPDATE user_manager.subscription_resources
		SET scopes = scopes || jsonb_build_object($2::text, jsonb_build_object('protected_resource_id', $3::text, 'name', $4::text))
		WHERE subscription_id = $1`, subscription.String(), scope.String(), resource.String(), name)
}

func (r *PostgresResourceProjection) ReleaseScope(ctx context.Context, subscription ids.SubscriptionId, scope ids.ScopeId) error {
	return r.exec(ctx, `UPDATE user_manager.subscription_resources SET scopes = scopes - $2::text WHERE subscription_id = $1`,
		subscription.String(), scope.String())
}

func (r *PostgresResourceProjection) exec(ctx context.Context, query string, args ...any) error {
	tag, err := r.postgres.SaveWithResult(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("update subscription resources: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("subscription resources row not found for subscription %v", args[0])
	}
	return nil
}
