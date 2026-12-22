package modules

import (
	totalsInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals/infrastructure"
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
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/security"
	userManagerEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/user_manager"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterBackoffice(
	pool *pgxpool.Pool, totalsRepository *totalsInfra.TotalsRepository, cmdBus command.Bus, qryBus query.Bus, evtBus event2.Bus,
	subscriberRegistry event2.SubscriberRegistry, encrypter persistance.Encrypter, uow persistance.UnitOfWork,
	backofficeProtectedResourceId string, gasSubscription ids.SubscriptionId,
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
	clientCreator := clientCreate.NewService(clientDuplicateChecker, clientRepo, evtBus)
	cmdBus.Register(clientCreate.CommandType, clientCreate.NewCommandHandler(clientCreator))
	cmdBus.Register(clientCreateForPR.CommandType, clientCreateForPR.NewCommandHandler(clientCreateForPR.NewService(clientCreator, gasSubscription)))
	managementScopes := []string{
		vo.ScopeClientsCreate, vo.ScopeClientsRead, vo.ScopeClientsDelete,
		vo.ScopeScopesCreate, vo.ScopeScopesRead, vo.ScopeScopesDelete,
		vo.ScopeScopesAddAllowedClient, vo.ScopeScopesRemoveAllowedClient,
	}
	cmdBus.Register(scopeProvision.CommandType, scopeProvision.NewCommandHandler(
		scopeProvision.NewService(scopeRepo, evtBus, backofficeProtectedResourceId, managementScopes),
	))
	cmdBus.Register(clientAddAllowedGrantType.CommandType, clientAddAllowedGrantType.NewCommandHandler(clientAddAllowedGrantType.NewService(clientFinder, clientRepo, evtBus)))
	cmdBus.Register(clientRemoveAllowedGrantType.CommandType,
		clientRemoveAllowedGrantType.NewCommandHandler(clientRemoveAllowedGrantType.NewService(clientFinder,
			clientRepo,
			evtBus)))
	cmdBus.Register(clientAddRedirectUri.CommandType, clientAddRedirectUri.NewCommandHandler(clientAddRedirectUri.NewService(clientFinder, clientRepo, evtBus)))
	cmdBus.Register(clientSoftDelete.CommandType, clientSoftDelete.NewCommandHandler(clientSoftDelete.NewService(clientFinder, clientRepo, evtBus)))
	cmdBus.Register(clientHardDelete.CommandType, clientHardDelete.NewCommandHandler(clientHardDelete.NewService(clientFinder, clientRepo, evtBus)))

	// protected resources
	cmdBus.Register(prCreate.CommandType, prCreate.NewCommandHandler(prCreate.NewService(prDuplicateChecker, prRepo, evtBus)))
	cmdBus.Register(prUpdateName.CommandType, prUpdateName.NewCommandHandler(prUpdateName.NewService(prFinder, prDuplicateChecker, prRepo, evtBus)))
	cmdBus.Register(prUpdateURL.CommandType, prUpdateURL.NewCommandHandler(prUpdateURL.NewService(prFinder, prRepo, evtBus)))
	cmdBus.Register(prSoftDelete.CommandType, prSoftDelete.NewCommandHandler(prSoftDelete.NewService(prFinder, prRepo, evtBus)))
	cmdBus.Register(prHardDelete.CommandType, prHardDelete.NewCommandHandler(prHardDelete.NewService(prFinder, prRepo, evtBus)))

	// scopes
	cmdBus.Register(scopeCreate.CommandType, scopeCreate.NewCommandHandler(scopeCreate.NewService(scopeDuplicateChecker, scopeRepo, evtBus)))
	cmdBus.Register(scopeAddAllowedClient.CommandType,
		scopeAddAllowedClient.NewCommandHandler(scopeAddAllowedClient.NewService(scopeFinder,
			scopeRepo,
			evtBus,
			clientProjectionFinder)))
	cmdBus.Register(scopeRemoveAllowedClient.CommandType,
		scopeRemoveAllowedClient.NewCommandHandler(scopeRemoveAllowedClient.NewService(scopeFinder,
			scopeRepo,
			evtBus,
			clientProjectionFinder)))
	cmdBus.Register(scopeSoftDelete.CommandType, scopeSoftDelete.NewCommandHandler(scopeSoftDelete.NewService(scopeFinder, scopeRepo, evtBus)))
	cmdBus.Register(scopeHardDelete.CommandType, scopeHardDelete.NewCommandHandler(scopeHardDelete.NewService(scopeFinder, scopeRepo, evtBus)))
	cmdBus.Register(scopeEnable.CommandType, scopeEnable.NewCommandHandler(scopeEnable.NewService(scopeFinder, scopeRepo, evtBus)))
	cmdBus.Register(scopeDisable.CommandType, scopeDisable.NewCommandHandler(scopeDisable.NewService(scopeFinder, scopeRepo, evtBus)))

	// identity providers
	cmdBus.Register(idpCreate.CommandType, idpCreate.NewCommandHandler(idpCreate.NewService(idpRepo, evtBus, encrypter)))

	// get queries
	qryBus.Register(prGet.QueryType, prGet.NewQueryHandler(prGet.NewService(prFinder)))
	scopeReader := scopeGet.NewService(scopeFinder)
	qryBus.Register(scopeGet.QueryType, scopeGet.NewQueryHandler(scopeReader))
	qryBus.Register(clientGet.QueryType, clientGet.NewQueryHandler(clientGet.NewService(clientFinder)))
	qryBus.Register(prCheckOwnership.QueryType, prCheckOwnership.NewQueryHandler(prCheckOwnership.NewService(prFinder)))
	qryBus.Register(idpGet.QueryType, idpGet.NewQueryHandler(idpGet.NewService(idpFinder)))
	qryBus.Register(prList.QueryType, prList.NewQueryHandler(prList.NewService(prRepo, prTotals)))
	qryBus.Register(clientList.QueryType, clientList.NewQueryHandler(clientList.NewService(clientRepo, clientTotals)))

	// event handlers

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
	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[userManagerEvents.SubscriptionDeleted]("delete-subscription-clients", deleteClientsOnSubscriptionDeleted.Handle))
	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[userManagerEvents.SubscriptionDeleted]("delete-subscription-resources", deleteResourcesOnSubscriptionDeleted.Handle))

}
