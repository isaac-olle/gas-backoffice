package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	ids2 "github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/client_assertion_keys"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresClientAssertionKeyRepository struct {
	postgres *infrastructure.PostgresRepository[*client_assertion_keys.ClientAssertionKey]
}

func NewPostgresClientAssertionKeyRepository(db *pgxpool.Pool) *PostgresClientAssertionKeyRepository {
	return &PostgresClientAssertionKeyRepository{
		postgres: infrastructure.NewPostgresRepository[*client_assertion_keys.ClientAssertionKey](db),
	}
}

func (r *PostgresClientAssertionKeyRepository) Save(ctx context.Context, cak *client_assertion_keys.ClientAssertionKey) error {
	return r.Insert(ctx, cak)
}

func (r *PostgresClientAssertionKeyRepository) Insert(ctx context.Context, cak *client_assertion_keys.ClientAssertionKey) error {
	p := cak.ToPrimitives()
	authorId, authorRole := authorPrimitives(ctx)
	query := `
		INSERT INTO security.client_assertion_keys (id, client_id, subscription_id, algorithm, public_key, author_id, author_role)
		SELECT $1, $2, $3, $4, $5, $6, $7 FROM active_parent
	`
	return r.postgres.InsertWithActiveParent(ctx,
		`SELECT 1 FROM backoffice.clients WHERE id = $2 AND subscription_id = $3 AND deleted_at IS NULL FOR SHARE`,
		query, p.Id, p.ClientId, p.SubscriptionId, p.Algorithm, p.PublicKey, authorId, authorRole)
}

func (r *PostgresClientAssertionKeyRepository) SearchById(ctx context.Context, id ids2.ClientAssertionKeyId) (*client_assertion_keys.ClientAssertionKey, error) {
	query := `SELECT id, client_id, subscription_id, algorithm, public_key FROM security.client_assertion_keys WHERE id = $1 AND deleted_at IS NULL`
	return r.postgres.Find(ctx, query, r.fromRow, id.String())
}

func (r *PostgresClientAssertionKeyRepository) Matching(ctx context.Context, c criteria.Criteria) ([]*client_assertion_keys.ClientAssertionKey, error) {
	where, args, err := c.ToPostgresql(1)
	if err != nil {
		return nil, err
	}
	query := "SELECT id, client_id, subscription_id, algorithm, public_key FROM security.client_assertion_keys WHERE deleted_at IS NULL"
	if where != "" {
		query += " AND " + where
	}
	return r.postgres.FindMany(ctx, query, r.fromRow, args...)
}

func (r *PostgresClientAssertionKeyRepository) SoftDelete(ctx context.Context, id ids2.ClientAssertionKeyId) error {
	query := `UPDATE security.client_assertion_keys SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`
	return r.postgres.SoftDelete(ctx, query, id.String())
}

func (r *PostgresClientAssertionKeyRepository) HardDelete(ctx context.Context, id ids2.ClientAssertionKeyId) error {
	query := `DELETE FROM security.client_assertion_keys WHERE id = $1`
	return r.postgres.Delete(ctx, query, id.String())
}

func (r *PostgresClientAssertionKeyRepository) FindByClientId(ctx context.Context, clientID ids2.ClientId) (*client_assertion_keys.ClientAssertionKey, error) {
	query := `SELECT id, client_id, subscription_id, algorithm, public_key FROM security.client_assertion_keys WHERE client_id = $1 AND deleted_at IS NULL`
	return r.postgres.Find(ctx, query, r.fromRow, clientID.String())
}

func authorPrimitives(ctx context.Context) (string, string) {
	author, ok := vo.AuthorFromContext(ctx)
	if !ok {
		return "", ""
	}
	p := author.ToPrimitives()
	return p.Id, p.Role
}

func (r *PostgresClientAssertionKeyRepository) fromRow(row pgx.Row) (*client_assertion_keys.ClientAssertionKey, error) {
	var p client_assertion_keys.ClientAssertionKeyPrimitives
	err := row.Scan(&p.Id, &p.ClientId, &p.SubscriptionId, &p.Algorithm, &p.PublicKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("error scanning client assertion key: %w", err)
	}
	return client_assertion_keys.FromPrimitives(p)
}
