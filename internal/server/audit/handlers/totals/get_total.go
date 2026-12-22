package totals

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals"
	totalGet "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals/application/get"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
)

// TotalsResponse lists the requested counters in request order.
type TotalsResponse struct {
	Items []totals.Total `json:"items"`
}

// GetTotalHandler reads one or more counters. The query parameters table_name, group_type and
// group_id can be repeated and are paired by position. group_id may be omitted for every
// counter (all global) or sent once per counter, empty for the global counter stored with an empty group_id.
type GetTotalHandler struct {
	queryBus query.Bus
}

func NewGetTotalHandler(queryBus query.Bus) *GetTotalHandler {
	return &GetTotalHandler{queryBus: queryBus}
}

func (h *GetTotalHandler) Execute(c *gin.Context) (any, error) {
	values := c.Request.URL.Query()
	tableNames, groupTypes, groupIDs := values["table_name"], values["group_type"], values["group_id"]
	if len(tableNames) != len(groupTypes) || (len(groupIDs) != 0 && len(groupIDs) != len(tableNames)) {
		return nil, app_errors.BadRequestError(totals.ErrTotalsGroupIdMismatch).
			WithDescription("table_name, group_type and group_id must be repeated once per counter; group_id may be omitted for all of them")
	}
	counters := make([]totalGet.Counter, len(tableNames))
	for i := range tableNames {
		counters[i] = totalGet.Counter{TableName: tableNames[i], GroupType: groupTypes[i]}
		if len(groupIDs) != 0 {
			counters[i].GroupID = groupIDs[i]
		}
	}
	items, err := query.DispatchTyped[[]totals.Total](c.Request.Context(), h.queryBus, totalGet.NewQuery(counters...))
	if err != nil {
		return nil, err
	}
	return TotalsResponse{Items: items}, nil
}

func (h *GetTotalHandler) Success(c *gin.Context, result any) error {
	c.JSON(http.StatusOK, result)
	return nil
}

func (h *GetTotalHandler) Default(c *gin.Context) {
	c.Status(http.StatusInternalServerError)
}
