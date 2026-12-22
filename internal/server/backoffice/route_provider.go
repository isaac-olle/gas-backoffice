package backoffice

import (
	"github.com/gin-gonic/gin"
	clientHandlers "github.com/isaac-olle/gas-backoffice/internal/server/backoffice/handlers/clients"
	idpHandlers "github.com/isaac-olle/gas-backoffice/internal/server/backoffice/handlers/identity_providers"
	prHandlers "github.com/isaac-olle/gas-backoffice/internal/server/backoffice/handlers/protected_resources"
	scopeHandlers "github.com/isaac-olle/gas-backoffice/internal/server/backoffice/handlers/scopes"
	securityHandlers "github.com/isaac-olle/gas-backoffice/internal/server/backoffice/handlers/security"
	backofficemw "github.com/isaac-olle/gas-backoffice/internal/server/backoffice/middleware"
	"github.com/isaac-olle/gas-backoffice/internal/server/backoffice/middleware/path_params"
	"github.com/isaac-olle/gas-backoffice/internal/server/backoffice/middleware/subscription"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/helpers"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/middlewares"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/command"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

// apiPath is the base path of every backoffice endpoint.
const apiPath = "/v1/backoffice"

// RouteProvider registers the backoffice endpoints: protected resources, scopes, clients and identity providers.
type RouteProvider struct {
	executor        *middlewares.HandlerMiddleware
	queryBus        query.Bus
	commandExecutor command.CommandExecutor
	authentication  *backofficemw.Authentication
}

func NewRouteProvider(
	executor *middlewares.HandlerMiddleware, queryBus query.Bus, commandExecutor command.CommandExecutor,
	access *backofficemw.Authentication,
) *RouteProvider {
	return &RouteProvider{executor: executor, queryBus: queryBus, commandExecutor: commandExecutor, authentication: access}
}

func (p *RouteProvider) Register(root *gin.RouterGroup) {
	routes := root.Group(apiPath)
	p.registerSubscriptionResources(routes)
	p.registerIdentityProviders(routes)
}

func (p *RouteProvider) registerSubscriptionResources(g *gin.RouterGroup) {
	resources := g.Group("")
	resources.Use(p.authentication.OnlyClients())
	resources.GET("/protected-resources", middlewares.ScopeMiddleware(vo.ScopeProtectedResourcesList), p.executor.Run(prHandlers.NewListProtectedResourcesHandler(p.queryBus)))
	resources.GET("/clients", middlewares.ScopeMiddleware(vo.ScopeClientsList), p.executor.Run(clientHandlers.NewListClientsHandler(p.queryBus)))

	s := resources.Group("/subscriptions/:subscription_id")
	s.Use(backofficemw.SubscriptionMiddleware(subscription.NewPathResolver("subscription_id")))
	prCreate := s.Group("/protected-resources/:protected_resource_id")
	prCreate.Use(path_params.ProtectedResourceIdParam())
	prCreate.PUT(
		"",
		middlewares.ScopeMiddleware(vo.ScopeProtectedResourcesCreate),
		p.executor.Run(prHandlers.NewCreateProtectedResourceHandler(p.commandExecutor, ids.ProtectedResourceIdFromContext, ids.SubscriptionIdFromContext)),
	)
	scopeCreate := s.Group("/protected-resources/:protected_resource_id/scopes/:scope_id")
	scopeCreate.Use(path_params.ProtectedResourceIdParam(), path_params.ScopeIdParam())
	scopeCreate.PUT(
		"",
		middlewares.ScopeMiddleware(vo.ScopeScopesCreate),
		p.executor.Run(scopeHandlers.NewCreateScopeHandler(p.commandExecutor, p.queryBus, ids.ProtectedResourceIdFromContext, ids.ScopeIdFromContext)),
	)
	clientCreate := s.Group("/clients/:client_id")
	clientCreate.Use(path_params.ClientIdParam())
	clientCreate.PUT(
		"",
		middlewares.ScopeMiddleware(vo.ScopeClientsCreate),
		p.executor.Run(clientHandlers.NewCreateClientHandler(p.commandExecutor, ids.ClientIdFromContext, ids.SubscriptionIdFromContext)),
	)
	clientChildren := s.Group("/clients/:client_id")
	clientChildren.Use(path_params.ClientIdParam())
	clientChildren.PUT("/assertion-keys/:assertion_key_id", path_params.ClientAssertionKeyIdParam(), middlewares.ScopeMiddleware(vo.ScopeClientAssertionKeysCreate),
		p.executor.Run(securityHandlers.NewCreateClientAssertionKeyHandler(p.commandExecutor, ids.ClientIdFromContext, ids.ClientAssertionKeyIdFromContext)))
	clientChildren.PUT("/secrets/:secret_id", path_params.ClientSecretIdParam(), middlewares.ScopeMiddleware(vo.ScopeClientSecretsCreate),
		p.executor.Run(securityHandlers.NewCreateClientSecretHandler(p.commandExecutor, ids.ClientIdFromContext, ids.ClientSecretIdFromContext)))

	pr := resources.Group("/protected-resources/:protected_resource_id")
	pr.Use(path_params.ProtectedResourceIdParam())
	pr.GET(
		"",
		middlewares.ScopeMiddleware(vo.ScopeProtectedResourcesRead),
		p.executor.Run(prHandlers.NewGetProtectedResourceHandler(p.queryBus, ids.ProtectedResourceIdFromContext, helpers.SubscriptionOwnerFromContext)),
	)
	pr.PATCH(
		"/name",
		middlewares.ScopeMiddleware(vo.ScopeProtectedResourcesRename),
		p.executor.Run(prHandlers.NewUpdateProtectedResourceNameHandler(p.commandExecutor, ids.ProtectedResourceIdFromContext)),
	)
	pr.PATCH(
		"/url",
		middlewares.ScopeMiddleware(vo.ScopeProtectedResourcesUpdateURL),
		p.executor.Run(prHandlers.NewUpdateProtectedResourceURLHandler(p.commandExecutor, ids.ProtectedResourceIdFromContext)),
	)
	pr.DELETE(
		"",
		middlewares.ScopeMiddleware(vo.ScopeProtectedResourcesDelete),
		p.executor.Run(prHandlers.NewSoftDeleteProtectedResourceHandler(p.commandExecutor, ids.ProtectedResourceIdFromContext)),
	)

	scope := resources.Group("/scopes/:scope_id")
	scope.Use(path_params.ScopeIdParam())
	scope.GET("", middlewares.ScopeMiddleware(vo.ScopeScopesRead), p.executor.Run(scopeHandlers.NewGetScopeHandler(p.queryBus, ids.ScopeIdFromContext, helpers.SubscriptionOwnerFromContext)))
	scope.DELETE("", middlewares.ScopeMiddleware(vo.ScopeScopesDelete), p.executor.Run(scopeHandlers.NewSoftDeleteScopeHandler(p.commandExecutor, ids.ScopeIdFromContext)))
	scope.PATCH("/enable", middlewares.ScopeMiddleware(vo.ScopeScopesEnable), p.executor.Run(scopeHandlers.NewEnableScopeHandler(p.commandExecutor, ids.ScopeIdFromContext)))
	scope.PATCH("/disable", middlewares.ScopeMiddleware(vo.ScopeScopesDisable), p.executor.Run(scopeHandlers.NewDisableScopeHandler(p.commandExecutor, ids.ScopeIdFromContext)))
	scope.POST("/allowed-clients/:client_id", path_params.ClientIdParam(), middlewares.ScopeMiddleware(vo.ScopeScopesAddAllowedClient),
		p.executor.Run(scopeHandlers.NewAddScopeAllowedClientHandler(p.commandExecutor, ids.ScopeIdFromContext, ids.ClientIdFromContext)))
	scope.DELETE("/allowed-clients/:client_id", path_params.ClientIdParam(), middlewares.ScopeMiddleware(vo.ScopeScopesRemoveAllowedClient),
		p.executor.Run(scopeHandlers.NewRemoveScopeAllowedClientHandler(p.commandExecutor, ids.ScopeIdFromContext, ids.ClientIdFromContext)))

	client := resources.Group("/clients/:client_id")
	client.Use(path_params.ClientIdParam())
	client.GET("", middlewares.ScopeMiddleware(vo.ScopeClientsRead), p.executor.Run(clientHandlers.NewGetClientHandler(p.queryBus, ids.ClientIdFromContext, helpers.SubscriptionOwnerFromContext)))
	client.DELETE("", middlewares.ScopeMiddleware(vo.ScopeClientsDelete), p.executor.Run(clientHandlers.NewSoftDeleteClientHandler(p.commandExecutor, ids.ClientIdFromContext)))
	client.POST("/grant-types", middlewares.ScopeMiddleware(vo.ScopeClientsAddFlow), p.executor.Run(clientHandlers.NewAddAllowedGrantTypeHandler(p.commandExecutor, ids.ClientIdFromContext)))
	client.DELETE(
		"/grant-types",
		middlewares.ScopeMiddleware(vo.ScopeClientsRemoveFlow),
		p.executor.Run(clientHandlers.NewRemoveAllowedGrantTypeHandler(p.commandExecutor, ids.ClientIdFromContext)),
	)
	client.POST("/redirect-uris", middlewares.ScopeMiddleware(vo.ScopeClientsAddRedirectUri), p.executor.Run(clientHandlers.NewAddRedirectUriHandler(p.commandExecutor, ids.ClientIdFromContext)))
}

func (p *RouteProvider) registerIdentityProviders(g *gin.RouterGroup) {
	idp := g.Group("/identity-providers")
	idp.Use(p.authentication.OnlyClients())
	idp.POST("", middlewares.ScopeMiddleware(vo.ScopeIdentityProvidersCreate), p.executor.Run(idpHandlers.NewCreateIdentityProviderHandler(p.commandExecutor)))
}
