package audit

import (
	"github.com/gin-gonic/gin"
	errorLogHandlers "github.com/isaac-olle/gas-backoffice/internal/server/audit/handlers/error_logs"
	eventLogHandlers "github.com/isaac-olle/gas-backoffice/internal/server/audit/handlers/event_logs"
	totalHandlers "github.com/isaac-olle/gas-backoffice/internal/server/audit/handlers/totals"
	auditmw "github.com/isaac-olle/gas-backoffice/internal/server/audit/middleware"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/middlewares"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
)

// apiPath is the base path of every audit endpoint.
const apiPath = "/v1/audit"

// RouteProvider registers the audit endpoints: event logs, error logs and totals.
type RouteProvider struct {
	executor       *middlewares.HandlerMiddleware
	queryBus       query.Bus
	authentication *auditmw.Authentication
}

// NewRouteProvider registers audit behind a Bearer token that only the Gas User Manager client
// can obtain (see the client policy wired in the composition root).
func NewRouteProvider(executor *middlewares.HandlerMiddleware, queryBus query.Bus, access *auditmw.Authentication) *RouteProvider {
	return &RouteProvider{executor: executor, queryBus: queryBus, authentication: access}
}

func (p *RouteProvider) Register(root *gin.RouterGroup) {
	routes := root.Group(apiPath, p.authentication.OnlyClients())
	p.registerErrorLogs(routes)
	p.registerEventLogs(routes)
	p.registerTotals(routes)
}

func (p *RouteProvider) registerErrorLogs(g *gin.RouterGroup) {
	e := g.Group("/errors")
	e.GET("", middlewares.ScopeMiddleware(vo.ScopeAuditReadErrors), p.executor.Run(errorLogHandlers.NewListErrorLogsHandler(p.queryBus)))
}

func (p *RouteProvider) registerEventLogs(g *gin.RouterGroup) {
	e := g.Group("/events")
	e.GET("", middlewares.ScopeMiddleware(vo.ScopeAuditReadEvents), p.executor.Run(eventLogHandlers.NewListEventLogsHandler(p.queryBus)))
}

func (p *RouteProvider) registerTotals(g *gin.RouterGroup) {
	g.GET("/totals", middlewares.ScopeMiddleware(vo.ScopeAuditReadTotals), p.executor.Run(totalHandlers.NewGetTotalHandler(p.queryBus)))
}
