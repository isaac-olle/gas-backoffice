package soft_delete

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/command"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

const CommandType command.Type = "command.backoffice.subscription.soft_delete"

type Command struct {
	id     ids.SubscriptionId
	author *vo.UserAuthor
}

func NewCommand(id ids.SubscriptionId, author *vo.UserAuthor) *Command {
	return &Command{id: id, author: author}
}

func (*Command) Type() command.Type { return CommandType }

type CommandHandler struct{ service *Service }

func NewCommandHandler(service *Service) *CommandHandler { return &CommandHandler{service: service} }

func (h *CommandHandler) Handle(ctx context.Context, cmd command.Command) error {
	return command.Process[*Command, context.Context](ctx, cmd, h.service.SoftDelete)
}
