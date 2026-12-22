package server_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/server/audit"
	auditmw "github.com/isaac-olle/gas-backoffice/internal/server/audit/middleware"
	"github.com/isaac-olle/gas-backoffice/internal/server/backoffice"
	backofficemw "github.com/isaac-olle/gas-backoffice/internal/server/backoffice/middleware"
	"github.com/isaac-olle/gas-backoffice/internal/server/protocol"
	"github.com/isaac-olle/gas-backoffice/internal/server/seed"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/middlewares"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/middlewares/authentication"
	"github.com/isaac-olle/gas-backoffice/internal/server/user_manager"
	usermanagermw "github.com/isaac-olle/gas-backoffice/internal/server/user_manager/middleware"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func registeredRoutes() map[string]bool {
	router := gin.New()
	executor := middlewares.NewHandlerMiddleware()
	jwtAuthenticator := authentication.JWTAuthenticator{}
	userAccess := usermanagermw.NewAuthentication(jwtAuthenticator, nil, nil, nil)
	backofficeAccess := backofficemw.NewAuthentication(jwtAuthenticator, nil, backofficemw.AuthenticationRules{})
	auditAccess := auditmw.NewAuthentication(jwtAuthenticator, nil, auditmw.AuthenticationRules{})

	user_manager.NewRouteProvider(executor, nil, nil, userAccess, nil, nil, nil).Register(&router.RouterGroup)
	backoffice.NewRouteProvider(executor, nil, nil, backofficeAccess).Register(&router.RouterGroup)
	audit.NewRouteProvider(executor, nil, auditAccess).Register(&router.RouterGroup)
	protocol.NewRouteProvider(executor, nil, nil, nil, nil, nil).Register(&router.RouterGroup)
	seed.NewRouteProvider(nil, nil, "token").Register(&router.RouterGroup)

	routes := make(map[string]bool)
	for _, route := range router.Routes() {
		routes[route.Method+" "+route.Path] = true
	}
	return routes
}

func TestEachBoundedContextServesItsOwnPrefix(t *testing.T) {
	t.Parallel()

	routes := registeredRoutes()
	for _, route := range []struct{ method, path string }{
		// user_manager
		{http.MethodGet, "/v1/user_manager/auth/login"},
		{http.MethodPost, "/v1/user_manager/auth/callback"},
		{http.MethodGet, "/v1/user_manager/auth/csrf"},
		{http.MethodPost, "/v1/user_manager/auth/refresh"},
		{http.MethodPost, "/v1/user_manager/auth/logout"},
		{http.MethodGet, "/v1/user_manager/users/me"},
		{http.MethodGet, "/v1/user_manager/users"},
		{http.MethodGet, "/v1/user_manager/subscriptions"},
		// backoffice
		{http.MethodPut, "/v1/backoffice/subscriptions/:subscription_id/protected-resources/:protected_resource_id"},
		{http.MethodPut, "/v1/backoffice/subscriptions/:subscription_id/clients/:client_id"},
		{http.MethodGet, "/v1/backoffice/scopes/:scope_id"},
		{http.MethodGet, "/v1/backoffice/clients"},
		{http.MethodPost, "/v1/backoffice/identity-providers"},
		// audit
		{http.MethodGet, "/v1/audit/events"},
		{http.MethodGet, "/v1/audit/errors"},
		{http.MethodGet, "/v1/audit/totals"},
		// protocol
		{http.MethodGet, "/v1/oauth2/authorize"},
		{http.MethodPost, "/v1/oauth2/token"},
		{http.MethodGet, "/v1/oauth2/jwks"},
		{http.MethodGet, "/v1/oauth2/callback/:idp_id"},
		// operational
		{http.MethodPost, "/v1/seed"},
	} {
		assert.Contains(t, routes, route.method+" "+route.path)
	}
}

func TestNoRouteLivesOutsideABoundedContextPrefix(t *testing.T) {
	t.Parallel()

	prefixes := []string{"/v1/user_manager/", "/v1/backoffice/", "/v1/audit/", "/v1/oauth2/", "/v1/seed"}
	for route := range registeredRoutes() {
		path := route[strings.Index(route, " ")+1:]
		covered := false
		for _, prefix := range prefixes {
			covered = covered || strings.HasPrefix(path, prefix)
		}
		require.True(t, covered, "route %s is outside the bounded context prefixes", route)
	}
}
