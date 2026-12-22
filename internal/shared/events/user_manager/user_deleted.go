package user_manager

import (
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/aggregate"
)

const UserDeletedType event.Type = "user_manager.user.deleted"

type UserDeleted struct {
	AuthorID string
	event.BaseEvent
}

func (e UserDeleted) Type() event.Type { return UserDeletedType }

func NewUserDeleted(aggregateId string, authorIDs ...string) UserDeleted {
	authorID := ""
	if len(authorIDs) > 0 {
		authorID = authorIDs[0]
	}
	return UserDeleted{
		AuthorID: authorID,
		BaseEvent: event.NewEvent(
			aggregateId,
			UserDeletedType,
			false,
			map[string]any{"author_id": authorID},
			aggregate.User,
		),
	}
}
