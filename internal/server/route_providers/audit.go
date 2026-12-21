package route_providers

import (
	"github.com/gin-gonic/gin"
	errorLogHandlers "github.com/isaac-olle/gas-backoffice/internal/server/handlers/error_logs"
	eventLogHandlers "github.com/isaac-olle/gas-backoffice/internal/server/handlers/event_logs"
	"github.com/isaac-olle/gas-backoffice/internal/server/middlewares"
	"github.com/isaac-olle/gas-backoffice/internal/server/middlewares/authentication"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
)

type Audit struct {
	executor             *middlewares.HandlerMiddleware
	queryBus             query.Bus
	requireAdministrator gin.HandlerFunc
}

func NewAudit(executor *middlewares.HandlerMiddleware, queryBus query.Bus, users *authentication.UserManager) *Audit {
	return &Audit{
		executor: executor, queryBus: queryBus,
		requireAdministrator: users.OnlyUsers(middlewares.RoleMiddleware(vo.SystemAdministratorRole)),
	}
}

func (p *Audit) Register(root *gin.RouterGroup) {
	routes := root.Group(backofficeAPIPath, p.requireAdministrator)
	p.registerErrorLogs(routes)
	p.registerEventLogs(routes)
}

func (p *Audit) registerErrorLogs(g *gin.RouterGroup) {
	e := g.Group("/errors")
	e.GET("", p.executor.Run(errorLogHandlers.NewListErrorLogsHandler(p.queryBus)))
}

func (p *Audit) registerEventLogs(g *gin.RouterGroup) {
	e := g.Group("/events")
	e.GET("", p.executor.Run(eventLogHandlers.NewListEventLogsHandler(p.queryBus)))
}
