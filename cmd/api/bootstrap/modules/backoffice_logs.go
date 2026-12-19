package modules

import (
	errorLogCreate "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/error_logs/application/create"
	errorLogList "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/error_logs/application/list"
	errorLogInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/error_logs/infrastructure"
	eventLogHandlers "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/event_logs/application/_event_handlers"
	eventLogList "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/event_logs/application/list"
	eventLogInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/event_logs/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/command"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/logger"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
	pg "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterBackofficeLogs(
	pool *pgxpool.Pool, totalsRepository *pg.TotalsRepository, cmdBus command.Bus, qryBus query.Bus,
	subscribers event.SubscriberRegistry, uow persistance.UnitOfWork, log logger.Logger,
) {
	eventTotals := pg.NewPostgresTotalsRepository(totalsRepository, "events", "audit_events")
	errorTotals := pg.NewPostgresTotalsRepository(totalsRepository, "public", "errors")
	eventLogs := eventLogInfra.NewPostgresEventLogRepository(pool, eventTotals)
	errorLogs := errorLogInfra.NewPostgresErrorLogRepository(pool, errorTotals)

	qryBus.Register(eventLogList.QueryType, eventLogList.NewQueryHandler(eventLogList.NewService(eventLogs)))
	cmdBus.Register(errorLogCreate.CommandType, errorLogCreate.NewCommandHandler(errorLogCreate.NewService(errorLogs, errorTotals, log)))
	qryBus.Register(errorLogList.QueryType, errorLogList.NewQueryHandler(errorLogList.NewService(errorLogs)))
	audit := eventLogHandlers.NewRecordAuditEvent(eventLogs, eventTotals, uow)
	RegisterInMemorySubscriber(subscribers, event.NewInMemoryAddSubscriber("record-audit-event", audit.Handle))
}
