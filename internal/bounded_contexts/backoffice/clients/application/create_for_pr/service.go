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
	gasSubscription func(context.Context) (ids.SubscriptionId, error)
}

func NewService(createClient *create.Service, gasSubscription func(context.Context) (ids.SubscriptionId, error)) *Service {
	return &Service{create: createClient, gasSubscription: gasSubscription}
}

func (s *Service) Create(ctx context.Context, cmd *Command) error {
	subscription, err := s.gasSubscription(ctx)
	if err != nil {
		return err
	}
	input := create.NewCommand(cmd.id, cmd.name, clients.NewOwnership(subscription), []string{vos.ClientCredentialsGrantType}, nil, false, false)
	return s.create.Create(ctx, input.WithManagedResource(cmd.resource))
}
