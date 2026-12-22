package create_for_pr

import (
	"context"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/application/create"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/vos"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

type Service struct {
	create          *create.Service
	gasSubscription ids.SubscriptionId
}

func NewService(createClient *create.Service, gasSubscription ids.SubscriptionId) *Service {
	return &Service{create: createClient, gasSubscription: gasSubscription}
}

func (s *Service) Create(ctx context.Context, cmd *Command) error {
	return s.create.Create(ctx, create.NewCommand(cmd.id, cmd.name, clients.NewOwnership(s.gasSubscription), []string{vos.ClientCredentialsGrantType}, nil, false, false))
}
