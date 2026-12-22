package modules

import (
	totalsInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/application/authenticate"
	sessionExchangeToken "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/application/create_session"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/application/get_csrf_token"
	sessionInitiate "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/application/initiate_login"
	authLogout "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/application/logout"
	sessionRefresh "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/application/refresh_session"
	authDomainServices "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/domain_services"
	authInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/infrastructure/helpers/oidc"
	userProjectionInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/infrastructure/user_projection"
	sharedDomainServices "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/domain_services"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions"
	subscriptionEventHandlers "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions/application/_event_handlers"
	subscriptionAddMember "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions/application/add_member"
	subscriptionCreate "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions/application/create"
	subscriptionList "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions/application/list"
	subscriptionRemoveMember "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions/application/remove_member"
	subscriptionSoftDelete "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions/application/soft_delete"
	subscriptionUpdateName "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions/application/update_name"
	subscriptionDomainServices "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions/domain_services"
	subscriptionInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/subscriptions/infrastructure"
	userChangeName "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/users/application/change_name"
	userCreateTenant "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/users/application/create_user"
	userGet "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/users/application/get"
	userHardDelete "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/users/application/hard_delete"
	userList "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/users/application/list"
	userSoftDelete "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/users/application/soft_delete"
	userDomainServices "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/users/domain_services"
	userInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/users/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/command"
	event2 "github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	backofficeEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	userManagerEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/user_manager"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterUserManager(
	pool *pgxpool.Pool, totalsRepository *totalsInfra.TotalsRepository, cmdBus command.Bus, qryBus query.Bus, evtBus event2.Bus,
	subscriberRegistry event2.SubscriberRegistry, encrypter persistance.Encrypter, uow persistance.UnitOfWork,
	backofficeClientId, backofficeProtectedResourceId, backofficeClientRedirectUri, backofficeClientSecret, sessionAudience string,
	tokenEndpoint, authorizeEndpoint, jwksEndpoint string,
) auth.SessionTokenResolver {
	sessionRepo := authInfra.NewPostgresSessionRepository(pool, encrypter)
	subscriptionAuthorizer := sharedDomainServices.NewSubscriptionAuthorizer()
	userTotals := userInfra.NewPostgresTotalsRepository(totalsRepository)
	subscriptionTotals := subscriptionInfra.NewPostgresTotalsRepository(totalsRepository)
	userRepo := userInfra.NewPostgresUserRepository(pool)
	subscriptionRepo := subscriptionInfra.NewPostgresRepository(pool)
	userFinder := userDomainServices.NewUserFinder(userRepo)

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

	qryBus.Register(userGet.QueryType, userGet.NewQueryHandler(userGet.NewService(userFinder)))
	qryBus.Register(userList.QueryType, userList.NewQueryHandler(userList.NewService(userRepo, userTotals)))
	qryBus.Register(subscriptionList.QueryType, subscriptionList.NewQueryHandler(subscriptionList.NewService(subscriptionRepo, subscriptionAuthorizer, subscriptionTotals)))

	subscriptionMemberProjection := subscriptionEventHandlers.NewMemberProjectionHandler(pool)
	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[userManagerEvents.SubscriptionMemberAdded]("project-member-added", subscriptionMemberProjection.Add))
	RegisterInMemorySubscriber(subscriberRegistry, event2.NewInMemorySubscriber[userManagerEvents.SubscriptionMemberRemoved]("project-member-removed", subscriptionMemberProjection.Remove))

	registerResourceProjection(subscriberRegistry, subscriptionInfra.NewPostgresResourceProjection(pool))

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
	tokenGenerator := authInfra.NewBusTokenGenerator(qryBus, backofficeProtectedResourceId, sessionAudience)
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
	refreshTokenVerifier := authInfra.NewRefreshTokenVerifier(qryBus, backofficeProtectedResourceId, sessionAudience)
	accessTokenVerifier := authInfra.NewAccessTokenVerifier(qryBus, backofficeProtectedResourceId, sessionAudience)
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

// registerResourceProjection keeps the subscription resource read model in step with Backoffice events.
func registerResourceProjection(registry event2.SubscriberRegistry, projection subscriptions.ResourceProjection) {
	assignClient := subscriptionEventHandlers.NewAssignClientOnClientCreated(projection)
	releaseClient := subscriptionEventHandlers.NewReleaseClientOnClientDeleted(projection)
	assignResource := subscriptionEventHandlers.NewAssignProtectedResourceOnProtectedResourceCreated(projection)
	renameResource := subscriptionEventHandlers.NewAssignProtectedResourceOnProtectedResourceNameUpdated(projection)
	releaseResource := subscriptionEventHandlers.NewReleaseProtectedResourceOnProtectedResourceDeleted(projection)
	assignScope := subscriptionEventHandlers.NewAssignScopeOnScopeCreated(projection)
	releaseScope := subscriptionEventHandlers.NewReleaseScopeOnScopeDeleted(projection)
	RegisterInMemorySubscriber(registry, event2.NewInMemorySubscriber[backofficeEvents.ClientCreated]("assign-client-on-created", assignClient.Handle))
	RegisterInMemorySubscriber(registry, event2.NewInMemorySubscriber[backofficeEvents.ClientDeleted]("release-client-on-deleted", releaseClient.Handle))
	RegisterInMemorySubscriber(registry, event2.NewInMemorySubscriber[backofficeEvents.ProtectedResourceCreated]("assign-resource-on-created", assignResource.Handle))
	RegisterInMemorySubscriber(registry, event2.NewInMemorySubscriber[backofficeEvents.ProtectedResourceNameUpdated]("assign-resource-on-renamed", renameResource.Handle))
	RegisterInMemorySubscriber(registry, event2.NewInMemorySubscriber[backofficeEvents.ProtectedResourceDeleted]("release-resource-on-deleted", releaseResource.Handle))
	RegisterInMemorySubscriber(registry, event2.NewInMemorySubscriber[backofficeEvents.ScopeCreated]("assign-scope-on-created", assignScope.Handle))
	RegisterInMemorySubscriber(registry, event2.NewInMemorySubscriber[backofficeEvents.ScopeDeleted]("release-scope-on-deleted", releaseScope.Handle))
}
