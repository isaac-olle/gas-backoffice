package middlewares_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/middlewares"
	"github.com/stretchr/testify/assert"
)

func TestLimitRequestBody(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name        string
		body        string
		unknownSize bool
		wantStatus  int
		wantHandler bool
	}{
		{"body at the limit", "1234", false, http.StatusOK, true},
		{"content length above limit", "12345", false, http.StatusRequestEntityTooLarge, false},
		{"stream above limit", "12345", true, http.StatusRequestEntityTooLarge, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			called := false
			router := gin.New()
			router.Use(middlewares.LimitRequestBody(4))
			router.POST("/", func(c *gin.Context) {
				called = true
				body, err := c.GetRawData()
				if err != nil {
					assert.ErrorAs(t, err, new(*http.MaxBytesError))
					c.Status(http.StatusRequestEntityTooLarge)
					return
				}
				assert.Equal(t, test.body, string(body))
				c.Status(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(test.body))
			if test.unknownSize {
				req.ContentLength = -1
			}
			response := httptest.NewRecorder()
			router.ServeHTTP(response, req)
			assert.Equal(t, test.wantStatus, response.Code)
			assert.Equal(t, test.wantHandler, called)
		})
	}
}
