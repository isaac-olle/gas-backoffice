package totals

import "context"

// Repository reads and adjusts the counters of the totals projection.
type Repository interface {
	Total(ctx context.Context, tableName, groupType, groupID string) (int64, error)
	Increment(ctx context.Context, tableName, groupType, groupID string) error
	Decrement(ctx context.Context, tableName, groupType, groupID string) error
}

// UserAuthorRepository reads the creator of a user, which groups the users counter.
type UserAuthorRepository interface {
	UserAuthor(ctx context.Context, userID string) (string, error)
}
