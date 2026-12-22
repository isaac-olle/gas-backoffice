package modules

import (
	errorLogCreate "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/error_logs/application/create"
	errorLogList "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/error_logs/application/list"
	errorLogInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/error_logs/infrastructure"
	eventLogHandlers "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/event_logs/application/event_handlers"
	eventLogList "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/event_logs/application/list"
	eventLogInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/event_logs/infrastructure"
	totalHandlers "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals/application/event_handlers"
	totalGet "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals/application/get"
	totalsInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/command"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/events/backoffice"
	userManagerEvents "github.com/isaac-olle/gas-backoffice/internal/shared/events/user_manager"
	"github.com/isaac-olle/gas-backoffice/internal/shared/logger"
	"github.com/isaac-olle/gas-backoffice/internal/shared/persistance"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterAudit(
	pool *pgxpool.Pool, totalsRepository *totalsInfra.TotalsRepository, cmdBus command.Bus, qryBus query.Bus,
	subscribers event.SubscriberRegistry, uow persistance.UnitOfWork, log logger.Logger,
) {
	eventTotals := totalsInfra.NewPostgresTotalsRepository(totalsRepository, "audit", "audit_events")
	errorTotals := totalsInfra.NewPostgresTotalsRepository(totalsRepository, "audit", "errors")
	eventLogs := eventLogInfra.NewPostgresEventLogRepository(pool, eventTotals)
	errorLogs := errorLogInfra.NewPostgresErrorLogRepository(pool, errorTotals)

	qryBus.Register(eventLogList.QueryType, eventLogList.NewQueryHandler(eventLogList.NewService(eventLogs)))
	qryBus.Register(totalGet.QueryType, totalGet.NewQueryHandler(totalGet.NewService(totalsRepository)))
	cmdBus.Register(errorLogCreate.CommandType, errorLogCreate.NewCommandHandler(errorLogCreate.NewService(errorLogs, errorTotals, uow)))
	qryBus.Register(errorLogList.QueryType, errorLogList.NewQueryHandler(errorLogList.NewService(errorLogs)))
	audit := eventLogHandlers.NewRecordAuditEvent(eventLogs, eventTotals, uow)
	RegisterInMemorySubscriber(subscribers, event.NewInMemoryAddSubscriber("record-audit-event", audit.Handle))

	registerLifecycleTotals(subscribers, totalsRepository, totalsInfra.NewUserAuthorRepository(pool), uow)
}

// registerLifecycleTotals keeps the list counters of the other contexts in step with their lifecycle events.
func registerLifecycleTotals(
	subscribers event.SubscriberRegistry, totals *totalsInfra.TotalsRepository,
	authors *totalsInfra.UserAuthorRepository, uow persistance.UnitOfWork,
) {
	RegisterInMemorySubscriber(subscribers, event.NewInMemorySubscriber[backoffice.ClientCreated](
		"increment-client-totals", totalHandlers.NewIncrementClientTotalsOnClientCreated(totals, uow).Handle))
	RegisterInMemorySubscriber(subscribers, event.NewInMemorySubscriber[backoffice.ClientDeleted](
		"decrement-client-totals", totalHandlers.NewDecrementClientTotalsOnClientDeleted(totals, uow).Handle))

	RegisterInMemorySubscriber(subscribers, event.NewInMemorySubscriber[backoffice.ProtectedResourceCreated](
		"increment-protected-resource-totals", totalHandlers.NewIncrementProtectedResourceTotalsOnProtectedResourceCreated(totals, uow).Handle))
	RegisterInMemorySubscriber(subscribers, event.NewInMemorySubscriber[backoffice.ProtectedResourceDeleted](
		"decrement-protected-resource-totals", totalHandlers.NewDecrementProtectedResourceTotalsOnProtectedResourceDeleted(totals, uow).Handle))

	RegisterInMemorySubscriber(subscribers, event.NewInMemorySubscriber[userManagerEvents.UserCreated](
		"increment-user-totals", totalHandlers.NewIncrementUserTotalOnUserCreated(totals, authors).Handle))
	RegisterInMemorySubscriber(subscribers, event.NewInMemorySubscriber[userManagerEvents.UserDeleted](
		"decrement-user-totals", totalHandlers.NewDecrementUserTotalOnUserDeleted(totals).Handle))

	RegisterInMemorySubscriber(subscribers, event.NewInMemorySubscriber[userManagerEvents.SubscriptionCreated](
		"increment-subscription-totals", totalHandlers.NewIncrementSubscriptionTotalOnSubscriptionCreated(totals).Handle))
	RegisterInMemorySubscriber(subscribers, event.NewInMemorySubscriber[userManagerEvents.SubscriptionDeleted](
		"decrement-subscription-totals", totalHandlers.NewDecrementSubscriptionTotalOnSubscriptionDeleted(totals).Handle))
}
