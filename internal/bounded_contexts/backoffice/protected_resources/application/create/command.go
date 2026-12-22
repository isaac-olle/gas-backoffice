package create

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/command"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

const CommandType command.Type = "command.backoffice.protected_resource.create"

type Command struct {
	id        ids.ProtectedResourceId
	name      string
	url       string
	ownership protected_resources.Ownership
	isSystem  bool
}

func NewCommand(
	id ids.ProtectedResourceId,
	name string,
	ownership protected_resources.Ownership,
	isSystem bool,
) *Command {
	return &Command{id: id, name: name, ownership: ownership, isSystem: isSystem}
}

func (c *Command) Type() command.Type { return CommandType }

func (c *Command) WithURL(rawURL string) *Command {
	c.url = rawURL
	return c
}

type CommandHandler struct {
	service *Service
}

func NewCommandHandler(service *Service) *CommandHandler {
	return &CommandHandler{service: service}
}

func (h *CommandHandler) Handle(ctx context.Context, cmd command.Command) error {
	return command.Process[*Command, context.Context](ctx, cmd, h.service.Create)
}
