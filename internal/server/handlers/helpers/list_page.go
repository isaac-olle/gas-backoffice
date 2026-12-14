package helpers

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
)

type cursor struct {
	Version int
	Scope   string
	Key     criteria.PageKey
}

type ListPage[T any] struct {
	Items      []T            `json:"items"`
	Pagination ListPagination `json:"pagination"`
}

type ListPagination struct {
	Limit      int     `json:"limit"`
	NextCursor *string `json:"next_cursor"`
	HasMore    bool    `json:"has_more"`
	Total      int64   `json:"total"`
}

func ParseListPage(c *gin.Context, endpoint string) (criteria.PageRequest, string, error) {
	page := criteria.PageRequest{Limit: 50}
	params, err := url.ParseQuery(c.Request.URL.RawQuery)
	if err != nil {
		return page, "", app_errors.BadRequestError("INVALID_LIST_QUERY")
	}
	if limits := params["limit"]; len(limits) > 0 {
		limit, err := strconv.Atoi(limits[0])
		if len(limits) != 1 || err != nil || limit < 1 || limit > 100 {
			return page, "", app_errors.BadRequestError("INVALID_LIST_LIMIT")
		}
		page.Limit = limit
	}
	scope := endpoint
	if author, ok := vo.AuthorFromContext(c.Request.Context()); ok {
		scope += "|" + author.Id.String() + "|" + author.Role.String()
		if !author.Role.IsSystemAdministrator() {
			ids := make([]string, 0)
			for _, id := range author.SubscriptionIDs() {
				ids = append(ids, id.String())
			}
			slices.Sort(ids)
			for _, id := range ids {
				scope += "|" + id
			}
		}
	}
	scope = fmt.Sprintf("%x", sha256.Sum256([]byte(scope)))
	cursors := params["cursor"]
	if len(cursors) == 0 {
		return page, scope, nil
	}
	invalid := app_errors.BadRequestError("INVALID_LIST_CURSOR")
	if len(cursors) != 1 || len(cursors[0]) > 8192 {
		return page, "", invalid
	}
	data, err := base64.RawURLEncoding.DecodeString(cursors[0])
	var parsed cursor
	if err != nil || json.Unmarshal(data, &parsed) != nil || parsed.Version != 1 || parsed.Scope != scope || parsed.Key.ID == "" {
		return page, "", invalid
	}
	if strings.ContainsRune(parsed.Key.ID, 0) || strings.ContainsRune(parsed.Key.Value, 0) {
		return page, "", invalid
	}
	if endpoint == "events" || endpoint == "errors" {
		if endpoint == "events" {
			eventID, err := uuid.Parse(parsed.Key.ID)
			if err != nil || parsed.Key.Value == "" {
				return page, "", invalid
			}
			parsed.Key.ID = eventID.String()
		}
		if parsed.Key.Value != "" {
			if _, err := time.Parse(time.RFC3339Nano, parsed.Key.Value); err != nil {
				return page, "", invalid
			}
		}
	}
	page.After = &parsed.Key
	return page, scope, nil
}

func MakeListPage[T, U any](result criteria.Page[T], request criteria.PageRequest, scope string, item func(T) U, key func(U) criteria.PageKey) (ListPage[U], error) {
	length := min(len(result.Items), request.Limit)
	items := make([]U, 0, length)
	for _, row := range result.Items[:length] {
		items = append(items, item(row))
	}
	response := ListPage[U]{Items: items, Pagination: ListPagination{Limit: request.Limit, Total: result.Total}}
	if len(result.Items) > length {
		response.Pagination.HasMore = true
		data, err := json.Marshal(cursor{Version: 1, Scope: scope, Key: key(items[length-1])})
		if err != nil {
			return ListPage[U]{}, err
		}
		next := base64.RawURLEncoding.EncodeToString(data)
		response.Pagination.NextCursor = &next
	}
	return response, nil
}
