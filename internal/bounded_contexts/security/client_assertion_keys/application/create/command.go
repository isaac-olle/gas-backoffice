package create

import (
	"context"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/command"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

const CommandType command.Type = "command.security.client_assertion_key.create"

const defaultAlgorithm = "RS256"

type Command struct {
	id        ids.ClientAssertionKeyId
	clientId  ids.ClientId
	algorithm string
	publicKey string
	owner     ids.SubscriptionId
}

func NewCommand(id ids.ClientAssertionKeyId, clientId ids.ClientId, algorithm, publicKey string, owner ...ids.SubscriptionId) *Command {
	var o ids.SubscriptionId
	if len(owner) > 0 {
		o = owner[0]
	}
	return &Command{id: id, clientId: clientId, algorithm: algorithm, publicKey: publicKey, owner: o}
}

func NewDefaultCommand(id ids.ClientAssertionKeyId, clientId ids.ClientId, publicKey string) *Command {
	return NewCommand(id, clientId, defaultAlgorithm, publicKey)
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
	return command.Process[*Command, context.Context](ctx, cmd, h.service.Create)
}
