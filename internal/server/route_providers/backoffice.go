package route_providers

import (
	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth"
	authHandlers "github.com/isaac-olle/gas-backoffice/internal/server/handlers/auth"
	clientHandlers "github.com/isaac-olle/gas-backoffice/internal/server/handlers/clients"
	errorLogHandlers "github.com/isaac-olle/gas-backoffice/internal/server/handlers/error_logs"
	eventLogHandlers "github.com/isaac-olle/gas-backoffice/internal/server/handlers/event_logs"
	"github.com/isaac-olle/gas-backoffice/internal/server/handlers/helpers"
	idpHandlers "github.com/isaac-olle/gas-backoffice/internal/server/handlers/identity_providers"
	prHandlers "github.com/isaac-olle/gas-backoffice/internal/server/handlers/protected_resources"
	scopeHandlers "github.com/isaac-olle/gas-backoffice/internal/server/handlers/scopes"
	securityHandlers "github.com/isaac-olle/gas-backoffice/internal/server/handlers/security"
	subscriptionHandlers "github.com/isaac-olle/gas-backoffice/internal/server/handlers/subscriptions"
	userHandlers "github.com/isaac-olle/gas-backoffice/internal/server/handlers/users"
	"github.com/isaac-olle/gas-backoffice/internal/server/middlewares"
	"github.com/isaac-olle/gas-backoffice/internal/server/middlewares/path_params"
	"github.com/isaac-olle/gas-backoffice/internal/server/middlewares/subscription"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/command"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	"github.com/isaac-olle/gas-backoffice/internal/shared/logger"
)

type Backoffice struct {
	log             logger.Logger
	executor        *middlewares.HandlerMiddleware
	queryBus        query.Bus
	commandExecutor command.CommandExecutor
	sessionResolver auth.SessionTokenResolver
	allowedOrigins  []string
	cookieOrigins   []string
	gasAudience     string
}

func NewBackoffice(
	executor *middlewares.HandlerMiddleware,
	queryBus query.Bus,
	commandExecutor command.CommandExecutor,
	sessionResolver auth.SessionTokenResolver,
	allowedOrigins, cookieOrigins []string,
	gasAudience string, log logger.Logger,
) *Backoffice {
	return &Backoffice{log: log, executor: executor, queryBus: queryBus, commandExecutor: commandExecutor,
		sessionResolver: sessionResolver, allowedOrigins: allowedOrigins, cookieOrigins: cookieOrigins, gasAudience: gasAudience}
}

func (p *Backoffice) Register(root *gin.RouterGroup) {
	v1 := root.Group("/v1")
	backoffice := v1.Group("/backoffice")
	p.registerLogin(backoffice)
	backoffice.GET("/scopes/:scope_id",
		middlewares.CookieAuthentication(p.queryBus, p.allowedOrigins, p.cookieOrigins),
		middlewares.ManagementBearerAuthentication(p.queryBus, p.gasAudience, p.allowedOrigins, p.cookieOrigins),
		middlewares.ManagementScopeMiddleware(vo.ScopeScopesRead), path_params.ScopeIdParam(),
		p.executor.Run(scopeHandlers.NewGetScopeHandler(p.queryBus, ids.ScopeIdFromContext, helpers.AuthorFromContext)),
	)

	api := backoffice.Group("", middlewares.RequireAllowedOrigin(p.allowedOrigins))
	p.registerAuth(api)
	p.registerAdmins(api)
	p.registerUsers(api)
	p.registerSubscriptions(api)
	p.registerSubscriptionResources(api)
	p.registerIdentityProviders(api)
	p.registerErrorLogs(api)
	p.registerEventLogs(api)
}

func (p *Backoffice) registerLogin(g *gin.RouterGroup) {
	g.GET("/auth/login", p.executor.Run(authHandlers.NewLoginHandler(p.queryBus, p.log)))
}

func (p *Backoffice) registerAuth(g *gin.RouterGroup) {
	auth := g.Group("/auth", middlewares.RequireAllowedOrigin(p.cookieOrigins))
	auth.POST("/callback", p.executor.Run(authHandlers.NewCallbackHandler(p.queryBus, p.log)))
	auth.GET("/csrf", p.executor.Run(authHandlers.NewCSRFHandler(p.queryBus)))
	auth.POST("/refresh", p.executor.Run(authHandlers.NewRefreshHandler(p.queryBus)))
	auth.POST("/logout", middlewares.SessionAuthentication(p.sessionResolver),
		p.executor.Run(authHandlers.NewLogoutHandler(p.commandExecutor)))
}

func (p *Backoffice) registerAdmins(g *gin.RouterGroup) {
	a := g.Group("/users/:user_id")
	a.Use(middlewares.Authentication(p.queryBus, p.cookieOrigins), middlewares.RoleMiddleware(vo.SystemAdministratorRole), path_params.UserIdParam())
	a.PUT("", p.executor.Run(userHandlers.NewCreateUserHandler(p.commandExecutor, ids.UserIdFromContext, helpers.UserIdFromAuthor)))
	a.GET("", p.executor.Run(userHandlers.NewGetUserHandler(p.queryBus, ids.UserIdFromContext, helpers.AuthorFromContext)))
	a.DELETE("", p.executor.Run(userHandlers.NewSoftDeleteUserHandler(p.commandExecutor, ids.UserIdFromContext, helpers.AuthorFromContext)))
	a.PATCH("/name", p.executor.Run(userHandlers.NewChangeUserNameHandler(p.commandExecutor, ids.UserIdFromContext, helpers.AuthorFromContext)))
}

func (p *Backoffice) registerUsers(g *gin.RouterGroup) {
	u := g.Group("/users")
	u.Use(middlewares.Authentication(p.queryBus, p.cookieOrigins), middlewares.RoleMiddleware(vo.SystemAdministratorRole, vo.SubscriptionUserRole), path_params.UserIdFromAuthor())
	u.GET("", middlewares.RoleMiddleware(vo.SystemAdministratorRole), p.executor.Run(userHandlers.NewListUsersHandler(p.queryBus, ids.UserIdFromContext)))
	u.GET("/me", p.executor.Run(userHandlers.NewGetCurrentUserHandler(p.queryBus, helpers.AuthorFromContext)))
	u.DELETE("", p.executor.Run(userHandlers.NewSoftDeleteUserHandler(p.commandExecutor, ids.UserIdFromContext, helpers.AuthorFromContext)))
	u.PATCH("/name", p.executor.Run(userHandlers.NewChangeUserNameHandler(p.commandExecutor, ids.UserIdFromContext, helpers.AuthorFromContext)))
}

func (p *Backoffice) registerSubscriptions(g *gin.RouterGroup) {
	r := g.Group("/subscriptions")
	r.Use(middlewares.Authentication(p.queryBus, p.cookieOrigins))
	h := subscriptionHandlers.NewHandler(p.commandExecutor, helpers.AuthorFromContext)
	r.GET("", p.executor.Run(subscriptionHandlers.NewListHandler(p.queryBus, helpers.AuthorFromContext)))
	r.Use(middlewares.RoleMiddleware(vo.SystemAdministratorRole))
	r.POST("", p.executor.Run(h))
	r.PUT("/:subscription_id", p.executor.Run(subscriptionHandlers.NewUpdateNameHandler(p.commandExecutor, helpers.AuthorFromContext)))
	r.DELETE("/:subscription_id", path_params.SubscriptionIdParam(),
		p.executor.Run(subscriptionHandlers.NewSoftDeleteHandler(p.commandExecutor, ids.SubscriptionIdFromContext, helpers.AuthorFromContext)))
	r.POST("/:subscription_id/members/:user_id", p.executor.Run(h))
	r.DELETE("/:subscription_id/members/:user_id", p.executor.Run(h))
}

func (p *Backoffice) registerSubscriptionResources(g *gin.RouterGroup) {
	resources := g.Group("")
	resources.Use(middlewares.Authentication(p.queryBus, p.cookieOrigins), middlewares.RoleMiddleware(vo.SystemAdministratorRole, vo.SubscriptionUserRole))
	resources.GET("/protected-resources", p.executor.Run(prHandlers.NewListProtectedResourcesHandler(p.queryBus)))
	resources.GET("/clients", p.executor.Run(clientHandlers.NewListClientsHandler(p.queryBus)))

	s := resources.Group("/subscriptions/:subscription_id")
	s.Use(middlewares.SubscriptionMiddleware(subscription.NewPathResolver("subscription_id")))
	prCreate := s.Group("/protected-resources/:protected_resource_id")
	prCreate.Use(path_params.ProtectedResourceIdParam())
	prCreate.PUT("", p.executor.Run(prHandlers.NewCreateProtectedResourceHandler(p.commandExecutor, ids.ProtectedResourceIdFromContext, ids.SubscriptionIdFromContext)))
	scopeCreate := s.Group("/protected-resources/:protected_resource_id/scopes/:scope_id")
	scopeCreate.Use(path_params.ProtectedResourceIdParam(), path_params.ScopeIdParam())
	scopeCreate.PUT("", p.executor.Run(scopeHandlers.NewCreateScopeHandler(p.commandExecutor, p.queryBus, ids.ProtectedResourceIdFromContext, ids.ScopeIdFromContext)))
	clientCreate := s.Group("/clients/:client_id")
	clientCreate.Use(path_params.ClientIdParam())
	clientCreate.PUT("", p.executor.Run(clientHandlers.NewCreateClientHandler(p.commandExecutor, ids.ClientIdFromContext, ids.SubscriptionIdFromContext)))
	clientChildren := s.Group("/clients/:client_id")
	clientChildren.Use(path_params.ClientIdParam())
	clientChildren.PUT("/assertion-keys/:assertion_key_id", path_params.ClientAssertionKeyIdParam(),
		p.executor.Run(securityHandlers.NewCreateClientAssertionKeyHandler(p.commandExecutor, ids.ClientIdFromContext, ids.ClientAssertionKeyIdFromContext)))
	clientChildren.PUT("/secrets/:secret_id", path_params.ClientSecretIdParam(),
		p.executor.Run(securityHandlers.NewCreateClientSecretHandler(p.commandExecutor, ids.ClientIdFromContext, ids.ClientSecretIdFromContext)))

	pr := resources.Group("/protected-resources/:protected_resource_id")
	pr.Use(path_params.ProtectedResourceIdParam())
	pr.GET("", p.executor.Run(prHandlers.NewGetProtectedResourceHandler(p.queryBus, ids.ProtectedResourceIdFromContext, helpers.AuthorFromContext)))
	pr.PATCH("/name", p.executor.Run(prHandlers.NewUpdateProtectedResourceNameHandler(p.commandExecutor, ids.ProtectedResourceIdFromContext)))
	pr.PATCH("/url", p.executor.Run(prHandlers.NewUpdateProtectedResourceURLHandler(p.commandExecutor, ids.ProtectedResourceIdFromContext)))
	pr.DELETE("", p.executor.Run(prHandlers.NewSoftDeleteProtectedResourceHandler(p.commandExecutor, ids.ProtectedResourceIdFromContext)))

	scope := resources.Group("/scopes/:scope_id")
	scope.Use(path_params.ScopeIdParam())
	scope.DELETE("", p.executor.Run(scopeHandlers.NewSoftDeleteScopeHandler(p.commandExecutor, ids.ScopeIdFromContext)))
	scope.PATCH("/enable", p.executor.Run(scopeHandlers.NewEnableScopeHandler(p.commandExecutor, ids.ScopeIdFromContext)))
	scope.PATCH("/disable", p.executor.Run(scopeHandlers.NewDisableScopeHandler(p.commandExecutor, ids.ScopeIdFromContext)))
	scope.POST("/allowed-clients/:client_id", path_params.ClientIdParam(),
		p.executor.Run(scopeHandlers.NewAddScopeAllowedClientHandler(p.commandExecutor, ids.ScopeIdFromContext, ids.ClientIdFromContext)))
	scope.DELETE("/allowed-clients/:client_id", path_params.ClientIdParam(),
		p.executor.Run(scopeHandlers.NewRemoveScopeAllowedClientHandler(p.commandExecutor, ids.ScopeIdFromContext, ids.ClientIdFromContext)))

	client := resources.Group("/clients/:client_id")
	client.Use(path_params.ClientIdParam())
	client.GET("", p.executor.Run(clientHandlers.NewGetClientHandler(p.queryBus, ids.ClientIdFromContext, helpers.AuthorFromContext)))
	client.DELETE("", p.executor.Run(clientHandlers.NewSoftDeleteClientHandler(p.commandExecutor, ids.ClientIdFromContext)))
	client.POST("/grant-types", p.executor.Run(clientHandlers.NewAddAllowedGrantTypeHandler(p.commandExecutor, ids.ClientIdFromContext)))
	client.DELETE("/grant-types", p.executor.Run(clientHandlers.NewRemoveAllowedGrantTypeHandler(p.commandExecutor, ids.ClientIdFromContext)))
	client.POST("/redirect-uris", p.executor.Run(clientHandlers.NewAddRedirectUriHandler(p.commandExecutor, ids.ClientIdFromContext)))
}

func (p *Backoffice) registerIdentityProviders(g *gin.RouterGroup) {
	idp := g.Group("/identity-providers")
	idp.Use(middlewares.Authentication(p.queryBus, p.cookieOrigins), middlewares.RoleMiddleware(vo.SystemAdministratorRole))
	idp.POST("", p.executor.Run(idpHandlers.NewCreateIdentityProviderHandler(p.commandExecutor)))
}

func (p *Backoffice) registerErrorLogs(g *gin.RouterGroup) {
	e := g.Group("/errors")
	e.Use(middlewares.Authentication(p.queryBus, p.cookieOrigins), middlewares.RoleMiddleware(vo.SystemAdministratorRole))
	e.GET("", p.executor.Run(errorLogHandlers.NewListErrorLogsHandler(p.queryBus)))
}

func (p *Backoffice) registerEventLogs(g *gin.RouterGroup) {
	e := g.Group("/events")
	e.Use(middlewares.Authentication(p.queryBus, p.cookieOrigins), middlewares.RoleMiddleware(vo.SystemAdministratorRole))
	e.GET("", p.executor.Run(eventLogHandlers.NewListEventLogsHandler(p.queryBus)))
}
