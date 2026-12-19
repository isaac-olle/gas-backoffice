package event

import "github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"

// OutboxMessage is an event read from the outbox with its publishing author.
type OutboxMessage struct {
	Event  Event
	Author *vo.UserAuthor
}
