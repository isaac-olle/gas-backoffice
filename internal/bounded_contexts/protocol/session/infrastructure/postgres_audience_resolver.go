package infrastructure

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresAudienceResolver reads the URL of a protected resource from backoffice. The URL is the
// audience of its access tokens and must equal the base URL the serving context validates.
type PostgresAudienceResolver struct{ pool *pgxpool.Pool }

func NewPostgresAudienceResolver(pool *pgxpool.Pool) *PostgresAudienceResolver {
	return &PostgresAudienceResolver{pool: pool}
}

func (r *PostgresAudienceResolver) Audience(ctx context.Context, protectedResourceId string) (string, error) {
	var url string
	err := r.pool.QueryRow(ctx,
		`SELECT url FROM backoffice.protected_resources WHERE id = $1 AND deleted_at IS NULL`, protectedResourceId).Scan(&url)
	if err != nil {
		return "", fmt.Errorf("read protected resource %s url: %w", protectedResourceId, err)
	}
	if url == "" {
		return "", fmt.Errorf("protected resource %s has no url to use as token audience", protectedResourceId)
	}
	return url, nil
}
