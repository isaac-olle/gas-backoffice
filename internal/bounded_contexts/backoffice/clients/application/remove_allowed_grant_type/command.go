package remove_allowed_grant_type

import (
	"context"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/command"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

const CommandType command.Type = "command.backoffice.client.remove_allowed_grant_type"

type Command struct {
	clientId  ids.ClientId
	grantType string
	owner     ids.SubscriptionId
}

func NewCommand(clientId ids.ClientId, grantType string, owner ...ids.SubscriptionId) *Command {
	var o ids.SubscriptionId
	if len(owner) > 0 {
		o = owner[0]
	}
	return &Command{clientId: clientId, grantType: grantType, owner: o}
}

func (c *Command) Type() command.Type { return CommandType }

type CommandHandler struct {
	service *Service
}

func NewCommandHandler(service *Service) *CommandHandler {
	return &CommandHandler{service: service}
}

func (h *CommandHandler) Handle(ctx context.Context, cmd command.Command) error {
	if c, ok := cmd.(*Command); ok {
		c.owner, _ = vo.SubscriptionOwnerFromContext(ctx)
	}
	return command.Process[*Command, context.Context](ctx, cmd, h.service.Remove)
}
