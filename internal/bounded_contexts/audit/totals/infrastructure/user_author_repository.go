package infrastructure

import (
	"context"

	pg "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/jackc/pgx/v5/pgxpool"
)

// UserAuthorRepository reads the creator of a user from the user_manager projection.
type UserAuthorRepository struct {
	db *pg.PostgresRepository[struct{}]
}

func NewUserAuthorRepository(pool *pgxpool.Pool) *UserAuthorRepository {
	return &UserAuthorRepository{db: pg.NewPostgresRepository[struct{}](pool)}
}

func (r *UserAuthorRepository) UserAuthor(ctx context.Context, userID string) (string, error) {
	var authorID string
	err := r.db.QueryRow(ctx, `SELECT author_id FROM user_manager.users WHERE id = $1`, userID).Scan(&authorID)
	return authorID, err
}
