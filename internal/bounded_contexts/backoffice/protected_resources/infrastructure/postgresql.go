package infrastructure

import (
	"context"
	"errors"
	"fmt"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresProtectedResourceRepository struct {
	postgres *infrastructure.PostgresRepository[*protected_resources.ProtectedResource]
}

func NewPostgresProtectedResourceRepository(db *pgxpool.Pool) *PostgresProtectedResourceRepository {
	return &PostgresProtectedResourceRepository{
		postgres: infrastructure.NewPostgresRepository[*protected_resources.ProtectedResource](db),
	}
}

func (r *PostgresProtectedResourceRepository) Insert(ctx context.Context, pr *protected_resources.ProtectedResource) error {
	p := pr.ToPrimitives()
	authorId, authorRole := authorPrimitives(ctx)
	query := `
		INSERT INTO backoffice.protected_resources (id, name, subscription_id, is_system, enabled, scope_ids, author_id, author_role, version, url)
		SELECT $1, $2, $3, $4, $5, $6, $7, $8, $9, $10 FROM active_parent
	`
	return r.postgres.InsertWithActiveParent(ctx, `SELECT 1 FROM user_manager.subscriptions WHERE id = $3 AND deleted_at IS NULL FOR SHARE`, query,
		p.Id, p.Name, p.SubscriptionId, p.IsSystem, p.Enabled, p.ScopeIds, authorId, authorRole, p.Version, p.URL)
}

func (r *PostgresProtectedResourceRepository) Save(ctx context.Context, pr *protected_resources.ProtectedResource) error {
	p := pr.ToPrimitives()
	query := `
		UPDATE backoffice.protected_resources
		SET name = $3, url = $4, enabled = $5, scope_ids = $6, version = version + 1
		WHERE id = $1 AND subscription_id = $2 AND version = $7 AND deleted_at IS NULL
	`
	tag, err := r.postgres.SaveWithResult(ctx, query,
		p.Id, p.SubscriptionId, p.Name, p.URL, p.Enabled, p.ScopeIds, p.Version)
	if err != nil {
		return fmt.Errorf("error saving protected resource: %w", err)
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

func (r *PostgresProtectedResourceRepository) SearchById(ctx context.Context, id ids.ProtectedResourceId) (*protected_resources.ProtectedResource, error) {
	query := `SELECT id, name, subscription_id, is_system, enabled, scope_ids, version, author_id, author_role, url FROM backoffice.protected_resources WHERE id = $1 AND deleted_at IS NULL`
	return r.postgres.Find(ctx, query, r.fromRow, id.String())
}

func (r *PostgresProtectedResourceRepository) SearchByIdIncludingDeleted(ctx context.Context, id ids.ProtectedResourceId) (*protected_resources.ProtectedResource, bool, error) {
	const query = `SELECT id, name, subscription_id, is_system, enabled, scope_ids, version, author_id, author_role, url,
		deleted_at IS NOT NULL AS is_deleted FROM backoffice.protected_resources WHERE id = $1`
	var isDeleted bool
	resource, err := readProtectedResource(r.postgres.QueryRow(ctx, query, id.String()), &isDeleted)
	return resource, isDeleted, err
}

func (r *PostgresProtectedResourceRepository) Matching(ctx context.Context, c criteria.Criteria) ([]*protected_resources.ProtectedResource, error) {
	where, args, err := c.ToPostgresql(1)
	if err != nil {
		return nil, err
	}
	query := `SELECT id, name, subscription_id, is_system, enabled, scope_ids, version, author_id, author_role, url FROM backoffice.protected_resources WHERE deleted_at IS NULL`
	if where != "" {
		query += " AND " + where
	}
	query, args = infrastructure.AppendNamePage(query, args, c.Page)
	return r.postgres.FindMany(ctx, query, r.fromRow, args...)
}

func (r *PostgresProtectedResourceRepository) SoftDelete(ctx context.Context, id ids.ProtectedResourceId) error {
	query := `UPDATE backoffice.protected_resources SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`
	return r.postgres.SoftDelete(ctx, query, id.String())
}

func (r *PostgresProtectedResourceRepository) HardDelete(ctx context.Context, id ids.ProtectedResourceId) error {
	query := `DELETE FROM backoffice.protected_resources WHERE id = $1`
	return r.postgres.Delete(ctx, query, id.String())
}

func (r *PostgresProtectedResourceRepository) fromRow(row pgx.Row) (*protected_resources.ProtectedResource, error) {
	return readProtectedResource(row, nil)
}

func readProtectedResource(row pgx.Row, isDeleted *bool) (*protected_resources.ProtectedResource, error) {
	var p protected_resources.ProtectedResourcePrimitives
	destinations := []any{&p.Id, &p.Name, &p.SubscriptionId, &p.IsSystem, &p.Enabled, &p.ScopeIds, &p.Version, &p.AuthorId, &p.AuthorRole, &p.URL}
	if isDeleted != nil {
		destinations = append(destinations, isDeleted)
	}
	err := row.Scan(destinations...)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("error scanning protected resource: %w", err)
	}
	return protected_resources.FromPrimitives(p)
}
