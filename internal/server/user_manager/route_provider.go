package user_manager

import (
	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/helpers"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/middlewares"
	authHandlers "github.com/isaac-olle/gas-backoffice/internal/server/user_manager/handlers/auth"
	subscriptionHandlers "github.com/isaac-olle/gas-backoffice/internal/server/user_manager/handlers/subscriptions"
	userHandlers "github.com/isaac-olle/gas-backoffice/internal/server/user_manager/handlers/users"
	usermanagermw "github.com/isaac-olle/gas-backoffice/internal/server/user_manager/middleware"
	"github.com/isaac-olle/gas-backoffice/internal/server/user_manager/middleware/path_params"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/command"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

// apiPath is the base path of every user_manager endpoint.
const apiPath = "/v1/user_manager"

// RouteProvider registers the user_manager endpoints: login, users and subscriptions.
type RouteProvider struct {
	executor        *middlewares.HandlerMiddleware
	queryBus        query.Bus
	commandExecutor command.CommandExecutor
	authentication  *usermanagermw.Authentication
	sessionResolver auth.SessionTokenResolver
	allowedOrigins  []string
	cookieOrigins   []string
}

func NewRouteProvider(
	executor *middlewares.HandlerMiddleware, queryBus query.Bus, commandExecutor command.CommandExecutor,
	access *usermanagermw.Authentication, sessionResolver auth.SessionTokenResolver, allowedOrigins, cookieOrigins []string,
) *RouteProvider {
	return &RouteProvider{
		executor: executor, queryBus: queryBus, commandExecutor: commandExecutor,
		authentication: access, sessionResolver: sessionResolver, allowedOrigins: allowedOrigins, cookieOrigins: cookieOrigins,
	}
}

func (p *RouteProvider) Register(root *gin.RouterGroup) {
	routes := root.Group(apiPath)
	p.registerLogin(routes)
	p.registerAuth(routes)
	p.registerAdmins(routes)
	p.registerUsers(routes)
	p.registerSubscriptions(routes)
}

func (p *RouteProvider) registerLogin(g *gin.RouterGroup) {
	g.GET("/auth/login", p.executor.Run(authHandlers.NewLoginHandler(p.queryBus)))
}

func (p *RouteProvider) registerAuth(g *gin.RouterGroup) {
	auth := g.Group("/auth",
		usermanagermw.RequireAllowedOrigin(p.allowedOrigins),
		usermanagermw.RequireAllowedOrigin(p.cookieOrigins),
	)
	auth.POST("/callback", p.executor.Run(authHandlers.NewCallbackHandler(p.queryBus)))
	auth.GET("/csrf", p.executor.Run(authHandlers.NewCSRFHandler(p.queryBus)))
	auth.POST("/refresh", p.executor.Run(authHandlers.NewRefreshHandler(p.queryBus)))
	auth.POST("/logout", usermanagermw.ResolveLogoutSession(p.sessionResolver),
		p.executor.Run(authHandlers.NewLogoutHandler(p.commandExecutor)))
}

func (p *RouteProvider) registerAdmins(g *gin.RouterGroup) {
	a := g.Group("/users/:user_id")
	a.Use(p.authentication.OnlyUsers(middlewares.RoleMiddleware(vo.SystemAdministratorRole)), path_params.UserIdParam())
	a.PUT("", p.executor.Run(userHandlers.NewCreateUserHandler(p.commandExecutor, ids.UserIdFromContext, helpers.UserIdFromAuthor)))
	a.GET("", p.executor.Run(userHandlers.NewGetUserHandler(p.queryBus, ids.UserIdFromContext, helpers.AuthorFromContext)))
	a.DELETE("", p.executor.Run(userHandlers.NewSoftDeleteUserHandler(p.commandExecutor, ids.UserIdFromContext, helpers.AuthorFromContext)))
	a.PATCH("/name", p.executor.Run(userHandlers.NewChangeUserNameHandler(p.commandExecutor, ids.UserIdFromContext, helpers.AuthorFromContext)))
}

func (p *RouteProvider) registerUsers(g *gin.RouterGroup) {
	u := g.Group("/users")
	u.Use(p.authentication.OnlyUsers(middlewares.RoleMiddleware(vo.SystemAdministratorRole, vo.SubscriptionUserRole)), path_params.UserIdFromAuthor())
	u.GET("", middlewares.RoleMiddleware(vo.SystemAdministratorRole), p.executor.Run(userHandlers.NewListUsersHandler(p.queryBus, ids.UserIdFromContext)))
	u.GET("/me", p.executor.Run(userHandlers.NewGetCurrentUserHandler(p.queryBus, helpers.AuthorFromContext)))
	u.DELETE("", p.executor.Run(userHandlers.NewSoftDeleteUserHandler(p.commandExecutor, ids.UserIdFromContext, helpers.AuthorFromContext)))
	u.PATCH("/name", p.executor.Run(userHandlers.NewChangeUserNameHandler(p.commandExecutor, ids.UserIdFromContext, helpers.AuthorFromContext)))
}

func (p *RouteProvider) registerSubscriptions(g *gin.RouterGroup) {
	r := g.Group("/subscriptions")
	r.Use(p.authentication.OnlyUsers(nil))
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
