package persistance

import (
	"fmt"

	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

// authorColumns reads the author an event was published with from the author_id and author_role
// columns. The author is transport metadata of the outbox and failed-event tables: it is never part
// of the event or its primitives. It returns nil when the event had no author.
func authorFromColumns(id, role string) (*vo.UserAuthor, error) {
	if id == "" {
		return nil, nil
	}
	parsedRole, err := vo.NewRole(role)
	if err != nil {
		return nil, fmt.Errorf("invalid author role: %w", err)
	}
	authorID, err := ids.NewUserIdFromString(id)
	if err != nil {
		return nil, fmt.Errorf("invalid author ID: %w", err)
	}
	// Only the author's ID and role are persisted, not AdminId.
	return &vo.UserAuthor{Id: authorID, Role: parsedRole}, nil
}
