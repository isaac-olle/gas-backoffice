package middlewares_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/middlewares"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGinLoggerRecordsRequestMetadata(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	router := gin.New()
	router.Use(middlewares.NewGinLogger(&output))
	router.POST("/callback/:provider", func(c *gin.Context) {
		body, err := c.GetRawData()
		if !assert.NoError(t, err) {
			return
		}
		assert.Equal(t, "request-value", string(body))
		c.Header("Location", "/next?state=redirect-value")
		c.String(http.StatusFound, "response-value")
	})
	router.GET("/health", func(c *gin.Context) { c.Status(http.StatusOK) })

	request := httptest.NewRequest(http.MethodPost, "/callback/path-value?code=query-value", strings.NewReader("request-value"))
	request.Header.Set("Authorization", "Bearer header-value")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/health", nil))

	require.Equal(t, http.StatusFound, response.Code)
	assert.Contains(t, output.String(), `method="POST" route="/callback/:provider" status=302 latency=`)
	assert.Equal(t, 1, strings.Count(output.String(), "\n"))
	for _, value := range []string{"path-value", "query-value", "request-value", "response-value", "redirect-value", "header-value"} {
		assert.NotContains(t, output.String(), value)
	}
}
