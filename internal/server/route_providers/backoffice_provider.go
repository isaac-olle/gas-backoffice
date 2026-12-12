package route_providers

import (
	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth"
	"github.com/isaac-olle/gas-backoffice/internal/server/middlewares"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/command"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
)

type Backoffice struct {
	executor        *middlewares.HandlerMiddleware
	queryBus        query.Bus
	commandExecutor command.CommandExecutor
	sessionResolver auth.SessionTokenResolver
	allowedOrigins  []string
	cookieOrigins   []string
}

func NewBackoffice(
	executor *middlewares.HandlerMiddleware,
	queryBus query.Bus,
	commandExecutor command.CommandExecutor,
	sessionResolver auth.SessionTokenResolver,
	allowedOrigins, cookieOrigins []string,
) *Backoffice {
	return &Backoffice{
		executor:        executor,
		queryBus:        queryBus,
		commandExecutor: commandExecutor,
		sessionResolver: sessionResolver,
		allowedOrigins:  allowedOrigins,
		cookieOrigins:   cookieOrigins,
	}
}

func (p *Backoffice) Register(root *gin.RouterGroup) {
	v1 := root.Group("/v1")
	backoffice := v1.Group("/backoffice")
	registerLogin(backoffice, p)
	g := backoffice.Group("", middlewares.RequireAllowedOrigin(p.allowedOrigins))
	registerAdmins(g, p)
	registerUsers(g, p)
	registerSubscriptions(g, p)
	registerSubscriptionResources(g, p)
	registerIdentityProviders(g, p)
	registerErrorLogs(g, p)
	registerEventLogs(g, p)
	registerAuth(g, p)
}
