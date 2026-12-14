package event_logs

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/event_logs"
	eventLogList "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/event_logs/application/list"
	"github.com/isaac-olle/gas-backoffice/internal/server/handlers/helpers"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
)

type ListEventLogsHandler struct {
	queryBus query.Bus
}

func NewListEventLogsHandler(queryBus query.Bus) *ListEventLogsHandler {
	return &ListEventLogsHandler{queryBus: queryBus}
}

func (h *ListEventLogsHandler) Execute(c *gin.Context) (any, error) {
	page, scope, err := helpers.ParseListPage(c, "events")
	if err != nil {
		return nil, err
	}
	result, err := query.DispatchTyped[criteria.Page[event_logs.EventLog]](c.Request.Context(), h.queryBus,
		eventLogList.NewQuery(page))
	if err != nil {
		return nil, err
	}
	return helpers.MakeListPage(result, page, scope, func(row event_logs.EventLog) event_logs.EventLog {
		return row
	}, func(row event_logs.EventLog) criteria.PageKey {
		return criteria.PageKey{Value: row.OccurredAt.Format(time.RFC3339Nano), ID: row.EventId}
	})
}

func (h *ListEventLogsHandler) Success(c *gin.Context, result any) error {
	c.JSON(http.StatusOK, result)
	return nil
}

func (h *ListEventLogsHandler) Default(c *gin.Context) {
	c.Status(http.StatusInternalServerError)
}
