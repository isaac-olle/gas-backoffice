package infrastructure

import (
	"context"
	"errors"
	"fmt"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresClientRepository struct {
	postgres *infrastructure.PostgresRepository[*clients.Client]
}

func NewPostgresClientRepository(db *pgxpool.Pool) *PostgresClientRepository {
	return &PostgresClientRepository{
		postgres: infrastructure.NewPostgresRepository[*clients.Client](db),
	}
}

func (r *PostgresClientRepository) Insert(ctx context.Context, client *clients.Client) error {
	p := client.ToPrimitives()
	authorId, authorRole := authorPrimitives(ctx)
	query := `
		INSERT INTO backoffice.clients (
			id, name, subscription_id, enabled, public, allowed_grant_types, redirect_uris,
			assertion_key_ids, secret_ids, allowed_scopes, author_id, author_role, version,
			managed_resource_id, is_system
		)
		SELECT $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15 FROM active_parent
	`
	return r.postgres.InsertWithActiveParent(ctx, `SELECT 1 FROM user_manager.subscriptions WHERE id = $3 AND deleted_at IS NULL FOR SHARE`, query,
		p.Id, p.Name, p.SubscriptionId, p.Enabled, p.Public, p.AllowedGrantTypes,
		p.RedirectUris, p.AssertionKeyIds, p.SecretIds, p.AllowedScopes, authorId, authorRole, p.Version, p.ManagedResourceId, p.IsSystem)
}

func (r *PostgresClientRepository) Save(ctx context.Context, client *clients.Client) error {
	p := client.ToPrimitives()
	query := `
		UPDATE backoffice.clients
		SET name = $3, enabled = $4, public = $5, allowed_grant_types = $6,
			redirect_uris = $7, assertion_key_ids = $8, secret_ids = $9, allowed_scopes = $10,
			version = version + 1
		WHERE id = $1 AND subscription_id = $2 AND version = $11 AND deleted_at IS NULL
	`
	tag, err := r.postgres.SaveWithResult(ctx, query,
		p.Id, p.SubscriptionId, p.Name, p.Enabled, p.Public, p.AllowedGrantTypes,
		p.RedirectUris, p.AssertionKeyIds, p.SecretIds, p.AllowedScopes, p.Version)
	if err != nil {
		return fmt.Errorf("error saving client: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return persistance.ErrConcurrentModification
	}
	return nil
}

func authorPrimitives(ctx context.Context) (string, string) {
	author, ok := vo.AuthorFromContext(ctx)
	if !ok {
		return "", ""
	}
	p := author.ToPrimitives()
	return p.Id, p.Role
}

func (r *PostgresClientRepository) SearchById(ctx context.Context, id ids.ClientId) (*clients.Client, error) {
	query := `SELECT id, name, subscription_id, enabled, public, is_system,
		allowed_grant_types, redirect_uris, assertion_key_ids, secret_ids, allowed_scopes, version, author_id, author_role, managed_resource_id
		FROM backoffice.clients WHERE id = $1 AND deleted_at IS NULL`
	return r.postgres.Find(ctx, query, r.fromRow, id.String())
}

func (r *PostgresClientRepository) Matching(ctx context.Context, c criteria.Criteria) ([]*clients.Client, error) {
	where, args, err := c.ToPostgresql(1)
	if err != nil {
		return nil, err
	}
	query := `SELECT id, name, subscription_id, enabled, public, is_system,
		allowed_grant_types, redirect_uris, assertion_key_ids, secret_ids, allowed_scopes, version, author_id, author_role, managed_resource_id
		FROM backoffice.clients WHERE deleted_at IS NULL`
	if where != "" {
		query += " AND " + where
	}
	query, args = infrastructure.AppendNamePage(query, args, c.Page)
	return r.postgres.FindMany(ctx, query, r.fromRow, args...)
}

func (r *PostgresClientRepository) SoftDelete(ctx context.Context, id ids.ClientId) error {
	query := `UPDATE backoffice.clients SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`
	return r.postgres.SoftDelete(ctx, query, id.String())
}

func (r *PostgresClientRepository) HardDelete(ctx context.Context, id ids.ClientId) error {
	query := `DELETE FROM backoffice.clients WHERE id = $1`
	return r.postgres.Delete(ctx, query, id.String())
}

func (r *PostgresClientRepository) fromRow(row pgx.Row) (*clients.Client, error) {
	var p clients.ClientPrimitives
	err := row.Scan(&p.Id,
		&p.Name,
		&p.SubscriptionId,
		&p.Enabled,
		&p.Public,
		&p.IsSystem,
		&p.AllowedGrantTypes,
		&p.RedirectUris,
		&p.AssertionKeyIds,
		&p.SecretIds,
		&p.AllowedScopes,
		&p.Version,
		&p.AuthorId,
		&p.AuthorRole, &p.ManagedResourceId)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("error scanning client: %w", err)
	}
	return clients.FromPrimitives(p)
}
