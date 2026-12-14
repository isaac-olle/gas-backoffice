package helpers_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/server/handlers/handlerstest"
	"github.com/isaac-olle/gas-backoffice/internal/server/handlers/helpers"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/criteria"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/stretchr/testify/require"
)

func TestListPage(t *testing.T) {
	t.Parallel()

	author, ok := handlerstest.ValidAuthorExtractor()(t.Context())
	require.True(t, ok)
	newRequest := func(query string) *gin.Context {
		_, c := handlerstest.NewCtx(http.MethodGet, nil)
		c.Request.URL.RawQuery = query
		c.Request = c.Request.WithContext(vo.WithAuthor(c.Request.Context(), author))
		return c
	}

	request, scope, err := helpers.ParseListPage(newRequest("limit=1"), "clients")
	require.NoError(t, err)
	makePage := func(items []criteria.PageKey) helpers.ListPage[criteria.PageKey] {
		t.Helper()
		identity := func(key criteria.PageKey) criteria.PageKey { return key }
		page, err := helpers.MakeListPage(criteria.Page[criteria.PageKey]{Items: items, Total: 0}, request, scope, identity, identity)
		require.NoError(t, err)
		return page
	}

	first := criteria.PageKey{Value: "Repeated name", ID: "first"}
	second := criteria.PageKey{Value: first.Value, ID: "second"}
	page := makePage([]criteria.PageKey{first, second})
	require.Equal(t, []criteria.PageKey{first}, page.Items)
	require.Zero(t, page.Pagination.Total)
	require.True(t, page.Pagination.HasMore)
	require.NotNil(t, page.Pagination.NextCursor)

	cursorQuery := "cursor=" + url.QueryEscape(*page.Pagination.NextCursor)
	next, _, err := helpers.ParseListPage(newRequest(cursorQuery), "clients")
	require.NoError(t, err)
	require.Equal(t, &first, next.After)
	require.Equal(t, 50, next.Limit)

	last := makePage([]criteria.PageKey{second})
	require.False(t, last.Pagination.HasMore)
	require.Nil(t, last.Pagination.NextCursor)
	require.Equal(t, []criteria.PageKey{}, makePage(nil).Items)

	for _, tc := range []struct {
		name, query, endpoint string
	}{
		{"zero limit", "limit=0", "clients"},
		{"oversized limit", "limit=101", "clients"},
		{"duplicate limit", "limit=1&limit=2", "clients"},
		{"invalid encoding", "cursor=%ZZ", "clients"},
		{"malformed cursor", "cursor=bad!", "clients"},
		{"empty cursor", "cursor=", "clients"},
		{"different endpoint", cursorQuery, "protected-resources"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, _, err := helpers.ParseListPage(newRequest(tc.query), tc.endpoint)
			require.Error(t, err)
		})
	}
}
