package remove_allowed_client

import (
	"context"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/command"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

const CommandType command.Type = "command.backoffice.scope.remove_allowed_client"

type Command struct {
	scopeId  string
	clientId string
	owner    ids.SubscriptionId
}

func NewCommand(scopeId, clientId string, owner ...ids.SubscriptionId) *Command {
	var a ids.SubscriptionId
	if len(owner) > 0 {
		a = owner[0]
	}
	return &Command{scopeId: scopeId, clientId: clientId, owner: a}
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
	return command.Process[*Command, context.Context](ctx, cmd, h.service.RemoveAllowedClient)
}
