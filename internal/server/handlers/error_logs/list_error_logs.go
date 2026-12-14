package error_logs

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/error_logs"
	errorLogList "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/error_logs/application/list"
	"github.com/isaac-olle/gas-backoffice/internal/server/handlers/helpers"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
)

type ListErrorLogsHandler struct {
	queryBus query.Bus
}

func NewListErrorLogsHandler(queryBus query.Bus) *ListErrorLogsHandler {
	return &ListErrorLogsHandler{queryBus: queryBus}
}

func (h *ListErrorLogsHandler) Execute(c *gin.Context) (any, error) {
	page, scope, err := helpers.ParseListPage(c, "errors")
	if err != nil {
		return nil, err
	}
	result, err := query.DispatchTyped[criteria.Page[error_logs.ErrorLog]](c.Request.Context(), h.queryBus,
		errorLogList.NewQuery(page))
	if err != nil {
		return nil, err
	}
	return helpers.MakeListPage(result, page, scope, func(row error_logs.ErrorLog) error_logs.ErrorLog {
		return row
	}, func(row error_logs.ErrorLog) criteria.PageKey {
		key := criteria.PageKey{ID: row.ErrorId}
		if row.OccurredAt != nil {
			key.Value = row.OccurredAt.Format(time.RFC3339Nano)
		}
		return key
	})
}

func (h *ListErrorLogsHandler) Success(c *gin.Context, result any) error {
	c.JSON(http.StatusOK, result)
	return nil
}

func (h *ListErrorLogsHandler) Default(c *gin.Context) {
	c.Status(http.StatusInternalServerError)
}
