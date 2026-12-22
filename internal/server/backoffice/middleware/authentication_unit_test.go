package middleware_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/protocol/session"
	verifyJwt "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs/application/verify_jwt"
	"github.com/isaac-olle/gas-backoffice/internal/server/backoffice/middleware"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/middlewares/authentication"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	queryInfra "github.com/isaac-olle/gas-backoffice/internal/shared/buses/query/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

const clientSub = "b1b2c3d4-e5f6-7890-abcd-000000000001"

// recordingVerifier answers verify_jwt queries and records the verification asked for.
type recordingVerifier struct {
	result any
	err    error
	called bool
	verify *verifyJwt.Query
}

func (b *recordingVerifier) Handle(_ context.Context, q query.Query) (any, error) {
	if verify, ok := q.(*verifyJwt.Query); ok {
		b.called = true
		b.verify = verify
	}
	return b.result, b.err
}

func busWith(verifier *recordingVerifier) query.Bus {
	bus := queryInfra.NewQueryBus()
	bus.Register(verifyJwt.QueryType, verifier)
	return bus
}

func request(bearer bool) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if bearer {
		req.Header.Set("Authorization", "Bearer machine-token")
	}
	// A cookie alone never authenticates a bearer-only context.
	req.AddCookie(&http.Cookie{Name: "access_token", Value: "cookie-token"})
	return req
}

func expectedQuery(issuer, audience string) *verifyJwt.Query {
	return verifyJwt.NewQuery("machine-token").
		WithExpectedClaim("iss", issuer).
		WithExpectedClaim("aud", audience).
		WithExpectedClaim("typ", session.MachineAccessTokenType).
		WithVerifyExpiration().
		WithClaimsToReturn(map[string]any{"client_id": nil, "sub": nil, "scope": nil})
}

func TestOnlyClientsMakesTheGasSubscriptionTheOwner(t *testing.T) {
	t.Parallel()
	gas := ids.NewSubscriptionId()
	claims := map[string]any{"client_id": clientSub, "sub": clientSub, "scope": "clients:list protected_resources:list"}
	for _, tc := range []struct {
		name       string
		bearer     bool
		wantCalled bool
	}{
		{name: "valid bearer", bearer: true, wantCalled: true},
		{name: "missing bearer"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			verifier := &recordingVerifier{result: claims}
			rules := middleware.AuthenticationRules{ProtectedResourceId: "issuer", URL: "https://backoffice.example", Subscription: gas}
			access := middleware.NewAuthentication(authentication.JWTAuthenticator{}, busWith(verifier), rules)
			called := false
			router := gin.New()
			router.GET("/", access.OnlyClients(), func(c *gin.Context) {
				called = true
				owner, ok := vo.SubscriptionOwnerFromContext(c.Request.Context())
				require.True(t, ok)
				require.Equal(t, gas, owner)
				require.True(t, vo.HasScope(c.Request.Context(), "clients:list"))
			})
			router.ServeHTTP(httptest.NewRecorder(), request(tc.bearer))
			require.Equal(t, tc.wantCalled, called)
			if tc.bearer {
				require.Equal(t, expectedQuery("issuer", "https://backoffice.example"), verifier.verify)
			}
		})
	}
}

func TestOnlyClientsRejectsTokensFailingTheRules(t *testing.T) {
	t.Parallel()
	access := middleware.NewAuthentication(authentication.JWTAuthenticator{}, busWith(&recordingVerifier{err: errors.New("wrong audience")}),
		middleware.AuthenticationRules{ProtectedResourceId: "issuer", URL: "https://backoffice.example", Subscription: ids.NewSubscriptionId()})
	router := gin.New()
	router.GET("/", access.OnlyClients(), func(*gin.Context) { t.Fatal("handler must not run") })
	router.ServeHTTP(httptest.NewRecorder(), request(true))
}
