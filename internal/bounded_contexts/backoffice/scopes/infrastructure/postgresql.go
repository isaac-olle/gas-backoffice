package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresScopeRepository struct {
	postgres *infrastructure.PostgresRepository[*scopes.Scope]
}

func NewPostgresScopeRepository(db *pgxpool.Pool) *PostgresScopeRepository {
	return &PostgresScopeRepository{
		postgres: infrastructure.NewPostgresRepository[*scopes.Scope](db),
	}
}

func (r *PostgresScopeRepository) Insert(ctx context.Context, scope *scopes.Scope) error {
	p := scope.ToPrimitives()
	query := `
		INSERT INTO backoffice.scopes (id, name, protected_resource_id, subscription_id, allowed_client_ids, is_system, enabled, version)
		SELECT $1, $2, $3, $4, $5, $6, $7, $8 FROM active_parent
	`
	return r.postgres.InsertWithActiveParent(ctx,
		`SELECT 1 FROM backoffice.protected_resources WHERE id = $3 AND subscription_id = $4 AND deleted_at IS NULL FOR SHARE`, query,
		p.Id, p.Name, p.ProtectedResourceId, p.SubscriptionId, p.AllowedClientIds, p.IsSystem, p.Enabled, p.Version)
}

func (r *PostgresScopeRepository) Save(ctx context.Context, scope *scopes.Scope) error {
	p := scope.ToPrimitives()
	query := `
		UPDATE backoffice.scopes
		SET name = $4, allowed_client_ids = $5, enabled = $6, version = version + 1
		WHERE id = $1 AND subscription_id = $2 AND protected_resource_id = $3 AND version = $7 AND deleted_at IS NULL
	`
	tag, err := r.postgres.SaveWithResult(ctx, query,
		p.Id, p.SubscriptionId, p.ProtectedResourceId, p.Name, p.AllowedClientIds, p.Enabled, p.Version)
	if err != nil {
		return fmt.Errorf("error saving scope: %w", infrastructure.SubscriptionNameError(err))
	}
	if tag.RowsAffected() == 0 {
		return persistance.ErrConcurrentModification
	}
	return nil
}

const scopeSelect = `SELECT id, name, protected_resource_id, subscription_id, allowed_client_ids,
    is_system, enabled, version
    FROM backoffice.scopes
    WHERE deleted_at IS NULL`

// The deletion event carries the ownership even after the parent row has been physically removed.
func (r *PostgresScopeRepository) FindByDeletedResource(ctx context.Context, resource ids.ProtectedResourceId, subscription ids.SubscriptionId) ([]*scopes.Scope, error) {
	const query = scopeSelect + ` AND protected_resource_id = $1 AND subscription_id = $2`
	return r.postgres.FindMany(ctx, query, r.fromRow, resource.String(), subscription.String())
}

func (r *PostgresScopeRepository) SearchById(ctx context.Context, id ids.ScopeId) (*scopes.Scope, error) {
	query := scopeSelect + ` AND id = $1`
	return r.postgres.Find(ctx, query, r.fromRow, id.String())
}

func (r *PostgresScopeRepository) Matching(ctx context.Context, c criteria.Criteria) ([]*scopes.Scope, error) {
	where, args, err := c.ToPostgresql(1)
	if err != nil {
		return nil, err
	}
	query := scopeSelect
	if where != "" {
		query += " AND " + where
	}
	return r.postgres.FindMany(ctx, query, r.fromRow, args...)
}

func (r *PostgresScopeRepository) FindByAllowedClientId(ctx context.Context, clientId ids.ClientId) ([]*scopes.Scope, error) {
	query := scopeSelect + ` AND $1 = ANY(allowed_client_ids)`
	return r.postgres.FindMany(ctx, query, r.fromRow, clientId.String())
}

func (r *PostgresScopeRepository) SoftDelete(ctx context.Context, id ids.ScopeId) error {
	query := `UPDATE backoffice.scopes SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`
	return r.postgres.SoftDelete(ctx, query, id.String())
}

func (r *PostgresScopeRepository) HardDelete(ctx context.Context, id ids.ScopeId) error {
	query := `DELETE FROM backoffice.scopes WHERE id = $1`
	return r.postgres.Delete(ctx, query, id.String())
}

func (r *PostgresScopeRepository) fromRow(row pgx.Row) (*scopes.Scope, error) {
	var p scopes.ScopePrimitives
	err := row.Scan(&p.Id, &p.Name, &p.ProtectedResourceId, &p.SubscriptionId, &p.AllowedClientIds, &p.IsSystem, &p.Enabled, &p.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("error scanning scope: %w", err)
	}
	return scopes.FromPrimitives(p)
}
