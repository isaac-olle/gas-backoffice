package auth_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/application/get_csrf_token"
	authHandlers "github.com/isaac-olle/gas-backoffice/internal/server/handlers/auth"
	"github.com/isaac-olle/gas-backoffice/internal/server/handlers/handlerstest"
	"github.com/isaac-olle/gas-backoffice/internal/server/middlewares"
	"github.com/isaac-olle/gas-backoffice/internal/server/middlewares/authentication"
	"github.com/stretchr/testify/mock"
)

func TestCSRFHandlerDispatchesSessionCookies(t *testing.T) {
	t.Parallel()
	bus := handlerstest.NewQueryBus("session-csrf", nil)
	handler := authHandlers.NewCSRFHandler(bus)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/backoffice/auth/csrf", nil)
	c.Request.AddCookie(&http.Cookie{Name: authentication.AccessTokenCookieName, Value: "expired"})
	c.Request.AddCookie(&http.Cookie{Name: authentication.RefreshTokenCookieName, Value: "refresh"})

	result, err := handler.Execute(c)
	require.NoError(t, err)
	bus.AssertCalled(t, "Dispatch", mock.Anything, get_csrf_token.NewQuery("expired", "refresh"))
	require.NoError(t, handler.Success(c, result))
	require.Equal(t, http.StatusOK, w.Code)
	require.Empty(t, w.Result().Cookies())
	require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	require.JSONEq(t, `{"csrf_token":"session-csrf"}`, w.Body.String())
}

func TestCSRFRequiresAllowedOrigin(t *testing.T) {
	const frontend = "https://backoffice.example.com"
	for _, origin := range []string{"", "null", "https://other.example.com", frontend} {
		t.Run(origin, func(t *testing.T) {
			reached := false
			router := gin.New()
			router.GET("/csrf", middlewares.RequireAllowedOrigin([]string{frontend}), func(c *gin.Context) {
				reached = true
				c.Status(http.StatusOK)
			})
			req := httptest.NewRequest(http.MethodGet, "/csrf", nil)
			if origin != "" {
				req.Header.Set("Origin", origin)
			}
			router.ServeHTTP(httptest.NewRecorder(), req)
			require.Equal(t, origin == frontend, reached)
		})
	}
}
