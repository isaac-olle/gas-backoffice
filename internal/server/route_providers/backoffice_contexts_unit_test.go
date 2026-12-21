package route_providers_test

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/server/middlewares"
	"github.com/isaac-olle/gas-backoffice/internal/server/middlewares/authentication"
	"github.com/isaac-olle/gas-backoffice/internal/server/middlewares/authentication/authenticators"
	"github.com/isaac-olle/gas-backoffice/internal/server/route_providers"
	"github.com/stretchr/testify/require"
)

func TestBackofficeContextsPreservePublicRoutes(t *testing.T) {
	t.Parallel()

	router := gin.New()
	executor := middlewares.NewHandlerMiddleware()
	jwtAuthenticator := authentication.JWTAuthenticator{}
	access := authentication.NewUserManager(jwtAuthenticator, authenticators.NewUserManager(nil), nil, nil)
	backofficeAccess := authentication.NewBackoffice(jwtAuthenticator, authenticators.NewBackoffice(nil, ""), access)
	userManager := route_providers.NewUserManager(executor, nil, nil, access, nil, nil, nil)
	backoffice := route_providers.NewBackoffice(executor, nil, nil, backofficeAccess)
	audit := route_providers.NewAudit(executor, nil, access)

	userManager.Register(&router.RouterGroup)
	backoffice.Register(&router.RouterGroup)
	audit.Register(&router.RouterGroup)

	routes := make(map[string]bool)
	for _, route := range router.Routes() {
		routes[route.Method+" "+route.Path] = true
	}

	for _, route := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/auth/login"},
		{http.MethodPost, "/auth/callback"},
		{http.MethodGet, "/auth/csrf"},
		{http.MethodPost, "/auth/refresh"},
		{http.MethodPost, "/auth/logout"},
		{http.MethodGet, "/users/me"},
		{http.MethodGet, "/subscriptions"},
		{http.MethodPut, "/subscriptions/:subscription_id/protected-resources/:protected_resource_id"},
		{http.MethodPut, "/subscriptions/:subscription_id/clients/:client_id"},
		{http.MethodGet, "/scopes/:scope_id"},
		{http.MethodPost, "/identity-providers"},
		{http.MethodGet, "/events"},
		{http.MethodGet, "/errors"},
	} {
		require.Contains(t, routes, route.method+" /v1/backoffice"+route.path)
	}
}
