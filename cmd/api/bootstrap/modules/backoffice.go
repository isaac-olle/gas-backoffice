package modules

import (
	"context"
	clientEventHandlers "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/application/_event_handlers"
	clientAddAllowedGrantType "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/application/add_allowed_grant_type"
	clientAddRedirectUri "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/application/add_redirect_uri"
	clientCreate "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/application/create"
	clientCreateForPR "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/application/create_for_pr"
	clientGet "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/application/get"
	clientHardDelete "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/application/hard_delete"
	clientList "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/application/list"
	clientRemoveAllowedGrantType "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/application/remove_allowed_grant_type"
	clientSoftDelete "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/application/soft_delete"
	clientDomainServices "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/domain_services"
	clientInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/clients/infrastructure"
	idpCreate "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/identity_providers/application/create"
	idpGet "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/identity_providers/application/get"
	idpDomainServices "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/identity_providers/domain_services"
	idpInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/identity_providers/infrastructure"
	prEventHandlers "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/application/_event_handlers"
	prCheckOwnership "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/application/check_ownership"
	prCreate "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/application/create"
	prGet "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/application/get"
	prHardDelete "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/application/hard_delete"
	prList "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/application/list"
	prSoftDelete "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/application/soft_delete"
	prUpdateName "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/application/update_name"
	prUpdateURL "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/application/update_url"
	prDomainServices "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/domain_services"
	prInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/protected_resources/infrastructure"
	scopeEventHandlers "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes/application/_event_handlers"
	scopeAddAllowedClient "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes/application/add_allowed_client"
	scopeCreate "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes/application/create"
	scopeProvision "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes/application/create_scopes_for_pr_client"
	scopeDisable "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes/application/disable"
	scopeEnable "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes/application/enable"
	scopeGet "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes/application/get"
	scopeHardDelete "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes/application/hard_delete"
	scopeRemoveAllowedClient "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes/application/remove_allowed_client"
	scopeSoftDelete "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes/application/soft_delete"
	scopeDomainServices "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes/domain_services"
	scopeInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/scopes/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/command"
	event2 "github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	sharedDomainServices "github.com/isaac-olle/gas-backoffice/internal/shared/domain_services"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/security"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
	postgresInfra "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterBackoffice(
	pool *pgxpool.Pool, totalsRepository *postgresInfra.TotalsRepository, cmdBus command.Bus, qryBus query.Bus, evtBus event2.Bus,
	subscriberRegistry event2.SubscriberRegistry, encrypter persistance.Encrypter, uow persistance.UnitOfWork,
	backofficeProtectedResourceId string,
) {
	clientTotals := clientInfra.NewPostgresTotalsRepository(totalsRepository)
	prTotals := prInfra.NewPostgresTotalsRepository(totalsRepository)

	prRepo := prInfra.NewPostgresProtectedResourceRepository(pool)
	clientRepo := clientInfra.NewPostgresClientRepository(pool)
	scopeRepo := scopeInfra.NewPostgresScopeRepository(pool)
	clientProjectionRepo := scopeInfra.NewClientProjectionRepository(pool)
	idpRepo := idpInfra.NewPostgresIdentityProviderRepository(pool)

	prFinder := prDomainServices.NewProtectedResourceFinder(prRepo)
	scopeFinder := scopeDomainServices.NewScopeFinder(scopeRepo)
	clientProjectionFinder := scopeDomainServices.NewClientProjectionFinder(clientProjectionRepo)
	clientFinder := clientDomainServices.NewClientFinder(clientRepo)
	idpFinder := idpDomainServices.NewIdentityProviderFinder(idpRepo)

	clientDuplicateChecker := clientDomainServices.NewDuplicateNameChecker(clientRepo)
	prDuplicateChecker := prDomainServices.NewDuplicateNameChecker(prRepo)
	scopeDuplicateChecker := scopeDomainServices.NewDuplicateNameChecker(scopeRepo)

	// clients
	subscriptionAuthorizer := sharedDomainServices.NewSubscriptionAuthorizer()
	clientCreator := clientCreate.NewService(clientDuplicateChecker, clientRepo, evtBus)
	cmdBus.Register(clientCreate.CommandType, clientCreate.NewCommandHandler(clientCreator))
	cmdBus.Register(clientCreateForPR.CommandType, clientCreateForPR.NewCommandHandler(clientCreateForPR.NewService(clientCreator,
		func(ctx context.Context) (ids.SubscriptionId, error) {
			return scopeRepo.LockCatalog(ctx, backofficeProtectedResourceId)
		},
	)))
	managementScopes := []string{
		vo.ScopeClientsCreate, vo.ScopeClientsRead, vo.ScopeClientsDelete,
		vo.ScopeScopesCreate, vo.ScopeScopesRead, vo.ScopeScopesDelete,
		vo.ScopeScopesAddAllowedClient, vo.ScopeScopesRemoveAllowedClient,
	}
	cmdBus.Register(scopeProvision.CommandType, scopeProvision.NewCommandHandler(
		scopeProvision.NewService(scopeRepo, evtBus, backofficeProtectedResourceId, managementScopes, scopeRepo.LockCatalog),
	))
	cmdBus.Register(clientAddAllowedGrantType.CommandType, clientAddAllowedGrantType.NewCommandHandler(clientAddAllowedGrantType.NewService(clientFinder, clientRepo, evtBus, subscriptionAuthorizer)))
	cmdBus.Register(clientRemoveAllowedGrantType.CommandType,
		clientRemoveAllowedGrantType.NewCommandHandler(clientRemoveAllowedGrantType.NewService(clientFinder,
			clientRepo,
			evtBus,
			subscriptionAuthorizer)))
	cmdBus.Register(clientAddRedirectUri.CommandType, clientAddRedirectUri.NewCommandHandler(clientAddRedirectUri.NewService(clientFinder, clientRepo, evtBus, subscriptionAuthorizer)))
	cmdBus.Register(clientSoftDelete.CommandType, clientSoftDelete.NewCommandHandler(clientSoftDelete.NewService(clientFinder, clientRepo, evtBus, subscriptionAuthorizer)))
	cmdBus.Register(clientHardDelete.CommandType, clientHardDelete.NewCommandHandler(clientHardDelete.NewService(clientFinder, clientRepo, evtBus, subscriptionAuthorizer)))

	// protected resources
	cmdBus.Register(prCreate.CommandType, prCreate.NewCommandHandler(prCreate.NewService(prDuplicateChecker, prRepo, evtBus)))
	cmdBus.Register(prUpdateName.CommandType, prUpdateName.NewCommandHandler(prUpdateName.NewService(prFinder, prDuplicateChecker, prRepo, evtBus, subscriptionAuthorizer)))
	cmdBus.Register(prUpdateURL.CommandType, prUpdateURL.NewCommandHandler(prUpdateURL.NewService(prFinder, prRepo, evtBus, subscriptionAuthorizer)))
	cmdBus.Register(prSoftDelete.CommandType, prSoftDelete.NewCommandHandler(prSoftDelete.NewService(prFinder, prRepo, evtBus, subscriptionAuthorizer)))
	cmdBus.Register(prHardDelete.CommandType, prHardDelete.NewCommandHandler(prHardDelete.NewService(prFinder, prRepo, evtBus, subscriptionAuthorizer)))

	// scopes
	cmdBus.Register(scopeCreate.CommandType, scopeCreate.NewCommandHandler(scopeCreate.NewService(scopeDuplicateChecker, scopeRepo, evtBus)))
	cmdBus.Register(scopeAddAllowedClient.CommandType,
		scopeAddAllowedClient.NewCommandHandler(scopeAddAllowedClient.NewService(scopeFinder,
			scopeRepo,
			evtBus,
			clientProjectionFinder,
			subscriptionAuthorizer)))
	cmdBus.Register(scopeRemoveAllowedClient.CommandType,
		scopeRemoveAllowedClient.NewCommandHandler(scopeRemoveAllowedClient.NewService(scopeFinder,
			scopeRepo,
			evtBus,
			clientProjectionFinder,
			subscriptionAuthorizer)))
	cmdBus.Register(scopeSoftDelete.CommandType, scopeSoftDelete.NewCommandHandler(scopeSoftDelete.NewService(scopeFinder, scopeRepo, evtBus, subscriptionAuthorizer)))
	cmdBus.Register(scopeHardDelete.CommandType, scopeHardDelete.NewCommandHandler(scopeHardDelete.NewService(scopeFinder, scopeRepo, evtBus, subscriptionAuthorizer)))
	cmdBus.Register(scopeEnable.CommandType, scopeEnable.NewCommandHandler(scopeEnable.NewService(scopeFinder, scopeRepo, evtBus, subscriptionAuthorizer)))
	cmdBus.Register(scopeDisable.CommandType, scopeDisable.NewCommandHandler(scopeDisable.NewService(scopeFinder, scopeRepo, evtBus, subscriptionAuthorizer)))

	// identity providers
	cmdBus.Register(idpCreate.CommandType, idpCreate.NewCommandHandler(idpCreate.NewService(idpRepo, evtBus, encrypter)))

	// get queries
	qryBus.Register(prGet.QueryType, prGet.NewQueryHandler(prGet.NewService(prFinder, subscriptionAuthorizer)))
	scopeReader := scopeGet.NewService(scopeFinder, subscriptionAuthorizer).WithMachineAccess(
		func(ctx context.Context, client ids.ClientId, resource ids.ProtectedResourceId) (bool, error) {
			return scopeRepo.CanReadAsManager(ctx, backofficeProtectedResourceId, client, resource)
		},
	)
	qryBus.Register(scopeGet.QueryType, scopeGet.NewQueryHandler(scopeReader))
	qryBus.Register(clientGet.QueryType, clientGet.NewQueryHandler(clientGet.NewService(clientFinder, subscriptionAuthorizer)))
	qryBus.Register(prCheckOwnership.QueryType, prCheckOwnership.NewQueryHandler(prCheckOwnership.NewService(prFinder)))
	qryBus.Register(idpGet.QueryType, idpGet.NewQueryHandler(idpGet.NewService(idpFinder)))
	qryBus.Register(prList.QueryType, prList.NewQueryHandler(prList.NewService(prRepo, subscriptionAuthorizer, prTotals)))
	qryBus.Register(clientList.QueryType, clientList.NewQueryHandler(clientList.NewService(clientRepo, subscriptionAuthorizer, clientTotals)))

	// event handlers
	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[backoffice.ClientCreated](
		"increment-client-totals", clientEventHandlers.NewIncrementClientTotalsOnClientCreated(clientTotals, uow).Handle))
	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[backoffice.ClientDeleted](
		"decrement-client-totals", clientEventHandlers.NewDecrementClientTotalsOnClientDeleted(clientTotals, uow).Handle))

	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[backoffice.ProtectedResourceCreated](
		"increment-protected-resource-totals", prEventHandlers.NewIncrementProtectedResourceTotalsOnProtectedResourceCreated(prTotals, uow).Handle))
	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[backoffice.ProtectedResourceDeleted](
		"decrement-protected-resource-totals", prEventHandlers.NewDecrementProtectedResourceTotalsOnProtectedResourceDeleted(prTotals, uow).Handle))

	addKeyHandler := clientEventHandlers.NewAddKeyOnClientAssertionKeyCreatedEventHandler(clientRepo)
	addSecretHandler := clientEventHandlers.NewAddSecretOnClientSecretCreatedEventHandler(clientRepo)
	addAllowedScopeHandler := clientEventHandlers.NewAddAllowedScopeOnScopeClientAddedEventHandler(clientRepo)
	removeAllowedScopeHandler := clientEventHandlers.NewRemoveAllowedScopeOnScopeClientRemovedEventHandler(clientRepo)
	addScopeIdOnScopeCreated := prEventHandlers.NewAddScopeIdOnScopeCreatedEventHandler(prFinder, prRepo)
	removeScopeIdOnScopeDeleted := prEventHandlers.NewRemoveScopeIdOnScopeDeletedEventHandler(prFinder, prRepo)
	removeClientFromScopesOnClientDeleted := scopeEventHandlers.NewRemoveClientFromScopesOnClientDeletedEventHandler(scopeRepo, evtBus)
	deleteScopesOnPRDeleted := scopeEventHandlers.NewSoftDeleteScopesOnProtectedResourceDeletedEventHandler(scopeRepo, evtBus)
	deleteClientsOnSubscriptionDeleted := clientEventHandlers.NewSoftDeleteClientsOnSubscriptionDeletedEventHandler(clientRepo, evtBus)
	deleteResourcesOnSubscriptionDeleted := prEventHandlers.NewSoftDeleteProtectedResourcesOnSubscriptionDeletedEventHandler(prRepo, evtBus)

	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[security.ClientAssertionKeyCreated]("add-assertion-key-to-client", addKeyHandler.Handle))
	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[security.ClientSecretCreated]("add-secret-to-client", addSecretHandler.Handle))
	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[backoffice.ScopeClientAdded]("add-allowed-scope", addAllowedScopeHandler.Handle))
	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[backoffice.ScopeClientRemoved]("remove-allowed-scope", removeAllowedScopeHandler.Handle))
	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[backoffice.ScopeCreated]("add-scope-to-resource", addScopeIdOnScopeCreated.Handle))
	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[backoffice.ScopeDeleted]("remove-scope-from-resource", removeScopeIdOnScopeDeleted.Handle))
	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[backoffice.ClientDeleted]("remove-client-from-scopes", removeClientFromScopesOnClientDeleted.Handle))
	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[backoffice.ProtectedResourceDeleted]("delete-resource-scopes", deleteScopesOnPRDeleted.Handle))
	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[backoffice.SubscriptionDeleted]("delete-subscription-clients", deleteClientsOnSubscriptionDeleted.Handle))
	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[backoffice.SubscriptionDeleted]("delete-subscription-resources", deleteResourcesOnSubscriptionDeleted.Handle))

}
