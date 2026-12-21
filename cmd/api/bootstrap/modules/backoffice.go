package modules

import (
	"context"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/application/authenticate"
	sessionExchangeToken "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/application/create_session"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/application/get_csrf_token"
	sessionInitiate "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/application/initiate_login"
	authLogout "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/application/logout"
	sessionRefresh "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/application/refresh_session"
	authDomainServices "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/domain_services"
	authInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/infrastructure/helpers/oidc"
	userProjectionInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth/infrastructure/user_projection"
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
	subscriptionEventHandlers "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/subscriptions/application/_event_handlers"
	subscriptionAddMember "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/subscriptions/application/add_member"
	subscriptionCreate "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/subscriptions/application/create"
	subscriptionList "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/subscriptions/application/list"
	subscriptionRemoveMember "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/subscriptions/application/remove_member"
	subscriptionSoftDelete "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/subscriptions/application/soft_delete"
	subscriptionUpdateName "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/subscriptions/application/update_name"
	subscriptionDomainServices "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/subscriptions/domain_services"
	subscriptionInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/subscriptions/infrastructure"
	userEventHandlers "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/users/application/_event_handlers"
	userChangeName "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/users/application/change_name"
	userCreateTenant "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/users/application/create_user"
	userGet "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/users/application/get"
	userHardDelete "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/users/application/hard_delete"
	userList "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/users/application/list"
	userSoftDelete "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/users/application/soft_delete"
	userDomainServices "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/users/domain_services"
	userInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/users/infrastructure"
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
	subscriberRegistry event2.SubscriberRegistry, encrypter persistance.Encrypter, sessionRepo auth.SessionRepository, uow persistance.UnitOfWork,
	backofficeClientId, backofficeProtectedResourceId,
	backofficeClientRedirectUri string, backofficeClientSecret string, tokenEndpoint string,
	authorizeEndpoint string, jwksEndpoint string,
) auth.SessionTokenResolver {
	clientTotals := clientInfra.NewPostgresTotalsRepository(totalsRepository)
	prTotals := prInfra.NewPostgresTotalsRepository(totalsRepository)
	userTotals := userInfra.NewPostgresTotalsRepository(totalsRepository)
	subscriptionTotals := subscriptionInfra.NewPostgresTotalsRepository(totalsRepository)

	userRepo := userInfra.NewPostgresUserRepository(pool)
	subscriptionRepo := subscriptionInfra.NewPostgresRepository(pool)
	prRepo := prInfra.NewPostgresProtectedResourceRepository(pool)
	clientRepo := clientInfra.NewPostgresClientRepository(pool)
	scopeRepo := scopeInfra.NewPostgresScopeRepository(pool)
	clientProjectionRepo := scopeInfra.NewClientProjectionRepository(pool)
	idpRepo := idpInfra.NewPostgresIdentityProviderRepository(pool)

	userFinder := userDomainServices.NewUserFinder(userRepo)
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

	// tenants
	cmdBus.Register(userCreateTenant.CommandType, userCreateTenant.NewCommandHandler(userCreateTenant.NewService(userRepo, evtBus)))
	cmdBus.Register(userChangeName.CommandType, userChangeName.NewCommandHandler(userChangeName.NewService(userFinder, userRepo, evtBus)))
	cmdBus.Register(userSoftDelete.CommandType, userSoftDelete.NewCommandHandler(userSoftDelete.NewService(userFinder, userRepo, evtBus)))
	cmdBus.Register(userHardDelete.CommandType, userHardDelete.NewCommandHandler(userHardDelete.NewService(userFinder, userRepo, evtBus)))

	// subscriptions
	cmdBus.Register(subscriptionCreate.CommandType, subscriptionCreate.NewCommandHandler(subscriptionCreate.NewService(subscriptionRepo, evtBus)))
	cmdBus.Register(subscriptionAddMember.CommandType, subscriptionAddMember.NewCommandHandler(subscriptionAddMember.NewService(subscriptionRepo, evtBus)))
	cmdBus.Register(subscriptionRemoveMember.CommandType, subscriptionRemoveMember.NewCommandHandler(subscriptionRemoveMember.NewService(subscriptionRepo, evtBus)))
	cmdBus.Register(subscriptionUpdateName.CommandType, subscriptionUpdateName.NewCommandHandler(subscriptionUpdateName.NewService(subscriptionRepo, evtBus)))
	subscriptionFinder := subscriptionDomainServices.NewSubscriptionFinder(subscriptionRepo)
	cmdBus.Register(subscriptionSoftDelete.CommandType,
		subscriptionSoftDelete.NewCommandHandler(subscriptionSoftDelete.NewService(subscriptionFinder, subscriptionRepo, evtBus)))

	// identity providers
	cmdBus.Register(idpCreate.CommandType, idpCreate.NewCommandHandler(idpCreate.NewService(idpRepo, evtBus, encrypter)))

	// error logs

	// get queries
	qryBus.Register(userGet.QueryType, userGet.NewQueryHandler(userGet.NewService(userFinder)))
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
	qryBus.Register(userList.QueryType, userList.NewQueryHandler(userList.NewService(userRepo, userTotals)))
	qryBus.Register(prList.QueryType, prList.NewQueryHandler(prList.NewService(prRepo, subscriptionAuthorizer, prTotals)))
	qryBus.Register(clientList.QueryType, clientList.NewQueryHandler(clientList.NewService(clientRepo, subscriptionAuthorizer, clientTotals)))
	qryBus.Register(subscriptionList.QueryType, subscriptionList.NewQueryHandler(subscriptionList.NewService(subscriptionRepo, subscriptionAuthorizer, subscriptionTotals)))

	// event handlers
	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[backoffice.ClientCreated](
		"increment-client-totals", clientEventHandlers.NewIncrementClientTotalsOnClientCreated(clientTotals, uow).Handle))
	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[backoffice.ClientDeleted](
		"decrement-client-totals", clientEventHandlers.NewDecrementClientTotalsOnClientDeleted(clientTotals, uow).Handle))

	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[backoffice.ProtectedResourceCreated](
		"increment-protected-resource-totals", prEventHandlers.NewIncrementProtectedResourceTotalsOnProtectedResourceCreated(prTotals, uow).Handle))
	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[backoffice.ProtectedResourceDeleted](
		"decrement-protected-resource-totals", prEventHandlers.NewDecrementProtectedResourceTotalsOnProtectedResourceDeleted(prTotals, uow).Handle))

	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[backoffice.UserCreated](
		"increment-user-totals", userEventHandlers.NewIncrementUserTotalOnUserCreated(userTotals, userRepo).Handle))
	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[backoffice.UserDeleted](
		"decrement-user-totals", userEventHandlers.NewDecrementUserTotalOnUserDeleted(userTotals).Handle))

	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[backoffice.SubscriptionCreated](
		"increment-subscription-totals", subscriptionEventHandlers.NewIncrementSubscriptionTotalOnSubscriptionCreated(subscriptionTotals).Handle))
	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[backoffice.SubscriptionDeleted](
		"decrement-subscription-totals", subscriptionEventHandlers.NewDecrementSubscriptionTotalOnSubscriptionDeleted(subscriptionTotals).Handle))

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
	subscriptionMemberProjection := subscriptionEventHandlers.NewMemberProjectionHandler(pool)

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
	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[backoffice.SubscriptionMemberAdded]("project-member-added", subscriptionMemberProjection.Add))
	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[backoffice.SubscriptionMemberRemoved]("project-member-removed", subscriptionMemberProjection.Remove))

	idpConfigRepo := authInfra.NewPostgresIdpConfigRepository(pool)

	codeVerifierGenerator := oidc.NewRandomCodeVerifierGenerator()
	stateEncoder := oidc.NewStateEncoder(auth.LoginStateTTL, encrypter)
	requestBuilder := oidc.NewRequestBuilder(codeVerifierGenerator, stateEncoder)
	authorizer := authInfra.NewOidcAuthorizer(
		requestBuilder, authorizeEndpoint, backofficeClientId, backofficeClientRedirectUri,
	)
	qryBus.Register(sessionInitiate.QueryType, sessionInitiate.NewQueryHandler(sessionInitiate.NewService(idpConfigRepo, authorizer)))

	idTokenVerifier := authInfra.NewGasIdTokenVerifier(jwksEndpoint, backofficeProtectedResourceId, backofficeClientId)
	tokenClient := authInfra.NewHttpTokenEndpointClient(tokenEndpoint, backofficeClientId, backofficeClientSecret, backofficeClientRedirectUri, idTokenVerifier)
	userProjectionRepo := userProjectionInfra.NewUserProjectionRepository(pool)
	tokenGenerator := authInfra.NewBusTokenGenerator(qryBus, backofficeProtectedResourceId)
	csrfTokenGenerator := authInfra.RandomCSRFTokenGenerator{}
	qryBus.Register(sessionExchangeToken.QueryType,
		sessionExchangeToken.NewQueryHandler(sessionExchangeToken.NewService(tokenClient,
			stateEncoder,
			userProjectionRepo,
			tokenGenerator,
			tokenGenerator,
			csrfTokenGenerator,
			sessionRepo,
			evtBus)))
	refreshTokenVerifier := authInfra.NewRefreshTokenVerifier(qryBus, backofficeProtectedResourceId)
	accessTokenVerifier := authInfra.NewAccessTokenVerifier(qryBus, backofficeProtectedResourceId)
	sessionResolver := authDomainServices.NewSessionTokenResolver(accessTokenVerifier, refreshTokenVerifier, sessionRepo)
	userProjectionFinder := authDomainServices.NewUserProjectionFinder(userProjectionRepo)
	refreshService := sessionRefresh.NewService(sessionResolver, tokenGenerator, tokenGenerator, sessionRepo, userProjectionFinder, evtBus)
	qryBus.Register(sessionRefresh.QueryType, sessionRefresh.NewQueryHandler(refreshService))
	qryBus.Register(get_csrf_token.QueryType, get_csrf_token.NewQueryHandler(get_csrf_token.NewService(sessionRepo, csrfTokenGenerator, sessionResolver)))
	cmdBus.Register(authLogout.CommandType, authLogout.NewCommandHandler(authLogout.NewService(sessionRepo)))

	authenticationService := authenticate.NewService(sessionResolver, userProjectionFinder)
	qryBus.Register(authenticate.QueryType, authenticate.NewQueryHandler(authenticationService))
	return sessionResolver
}
