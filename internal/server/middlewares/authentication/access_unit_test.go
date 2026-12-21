package authentication_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/protocol/session"
	verifyJwt "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs/application/verify_jwt"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/application/authenticate"
	authDomainServices "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/domain_services"
	authInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/server/middlewares"
	"github.com/isaac-olle/gas-backoffice/internal/server/middlewares/authentication"
	"github.com/isaac-olle/gas-backoffice/internal/server/middlewares/authentication/authenticators"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	queryInfra "github.com/isaac-olle/gas-backoffice/internal/shared/buses/query/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
)

const (
	bearerOrigin   = "https://api-client.example.com"
	frontendOrigin = "https://backoffice.example.com"
	userSub        = "b1b2c3d4-e5f6-7890-abcd-000000000001"
)

// recordingVerifier answers verify_jwt queries and records whether verification was
// reached, so tests can tell a token was extracted from the expected transport.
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

func authenticationBus(verifier *recordingVerifier, issuer string, sessions *accessSessions) query.Bus {
	bus := queryInfra.NewQueryBus()
	bus.Register(verifyJwt.QueryType, verifier)
	resolver := authDomainServices.NewSessionTokenResolver(authInfra.NewAccessTokenVerifier(bus, issuer), nil, sessions)
	finder := authDomainServices.NewUserProjectionFinder(&accessUserProjections{})
	service := authenticate.NewService(resolver, finder)
	bus.Register(authenticate.QueryType, authenticate.NewQueryHandler(service))
	return bus
}

type accessUserProjections struct{}

func (*accessUserProjections) FindByEmail(context.Context, string) (*auth.UserProjection, error) {
	return nil, nil
}

func (*accessUserProjections) FindUser(_ context.Context, session *auth.Session) (*auth.CurrentAuthorization, error) {
	p := session.ToPrimitives()
	userID, err := ids.NewUserIdFromString(p.UserId)
	if err != nil {
		return nil, err
	}
	adminID, err := ids.NewUserIdFromString(p.UserId)
	if err != nil {
		return nil, err
	}
	role, err := vo.NewRole(p.Role)
	if err != nil {
		return nil, err
	}
	return &auth.CurrentAuthorization{UserId: userID, AdminId: adminID, Role: role, Memberships: p.Memberships}, nil
}

func TestAuthenticationRequiresBackofficeAccessToken(t *testing.T) {
	const issuer = "backoffice"
	const token = "access-token"
	verifier := &recordingVerifier{result: validClaims()}
	bus := authenticationBus(verifier, issuer, &accessSessions{active: true})
	router := gin.New()
	router.GET("/", authentication.NewUserManager(authentication.JWTAuthenticator{}, authenticators.NewUserManager(bus), []string{frontendOrigin}, []string{frontendOrigin}).OnlyUsers(nil), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Origin", frontendOrigin)
	request.AddCookie(&http.Cookie{Name: authentication.AccessTokenCookieName, Value: token})
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	require.Equal(t, http.StatusNoContent, response.Code)
	require.Equal(t, verifyJwt.NewQuery(token).
		WithExpectedClaim("iss", issuer).
		WithExpectedClaim("aud", issuer).
		WithExpectedClaim(auth.TokenTypeClaim, auth.AccessTokenType).
		WithVerifyExpiration().
		WithClaimsToReturn(map[string]any{"sub": nil, "sid": nil, "jti": nil, "system_role": nil, "memberships": nil, "picture": nil, "scope": nil}),
		verifier.verify)
}

type accessSessions struct {
	auth.SessionRepository
	active bool
}

func (s *accessSessions) SearchById(_ context.Context, id ids.SessionId) (*auth.Session, error) {
	if !s.active {
		return nil, nil
	}
	refreshID := ids.NewTokenId()
	expiresAt := time.Now().Add(time.Hour)
	return auth.SessionFromPrimitives(auth.SessionPrimitives{
		SessionId: id.String(), UserId: userSub, Role: vo.SystemAdministratorClaim,
		ExpiresAt: expiresAt, Version: 1, CSRFToken: "csrf-token", Scopes: []string{"users:read"},
		AccessToken:  auth.AccessTokenPrimitives{JTI: userSub, ExpiresAt: expiresAt},
		RefreshToken: auth.RefreshTokenPrimitives{JTI: refreshID.String(), ExpiresAt: expiresAt},
	})
}

func validClaims() map[string]any {
	return map[string]any{"sub": userSub, "sid": userSub, "jti": userSub, "system_role": vo.SystemAdministratorClaim, "memberships": []any{}, "scope": "users:read"}
}

func TestAuthentication(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		origin     string
		bearer     string
		authHeader *string
		cookie     string
		busResult  any
		busErr     error
		wantNext   bool
		wantVerify bool
		method     string
		csrf       string
		revoked    bool
		roles      []vo.Role
	}{
		{name: "cookie_origin_uses_cookie", origin: frontendOrigin, cookie: "cookie-token", busResult: validClaims(), wantNext: true, wantVerify: true},
		{
			name: "cookie_session_matches_one_of_the_roles", origin: frontendOrigin, cookie: "cookie-token",
			busResult: validClaims(), roles: []vo.Role{vo.SubscriptionUserRole, vo.SystemAdministratorRole}, wantNext: true, wantVerify: true,
		},
		{
			name: "cookie_session_lacks_required_role", origin: frontendOrigin, cookie: "cookie-token",
			busResult: validClaims(), roles: []vo.Role{vo.SubscriptionUserRole}, wantVerify: true,
		},
		{name: "frontend_bearer_alone_is_rejected", method: http.MethodPost, origin: frontendOrigin, bearer: "bearer-token", busResult: validClaims()},
		{name: "frontend_cookie_with_empty_header", origin: frontendOrigin, authHeader: new(string), cookie: "cookie-token", busResult: validClaims(), wantNext: true, wantVerify: true},
		{name: "frontend_bearer_and_cookie_still_require_csrf", method: http.MethodPost, origin: frontendOrigin, bearer: "bearer-token", cookie: "cookie-token", busResult: validClaims(), wantVerify: true},
		{name: "cookie_write_checks_csrf", method: http.MethodPost, origin: frontendOrigin, cookie: "cookie-token", csrf: "csrf-token", busResult: validClaims(), wantNext: true, wantVerify: true},
		{name: "csrf_failure_aborts_cookie_write", method: http.MethodPost, origin: frontendOrigin, cookie: "cookie-token", busResult: validClaims(), csrf: "wrong-csrf-token", wantVerify: true},
		{name: "cookie_origin_without_cookie_aborts", origin: frontendOrigin, wantNext: false},
		{name: "allowed_non_cookie_origin_rejects_user_bearer", origin: bearerOrigin, bearer: "bearer-token", busResult: validClaims()},
		{name: "unlisted_origin_rejected_with_bearer", origin: "https://other.example.com", bearer: "bearer-token", busResult: validClaims()},
		{name: "bearer_origin_rejects_cookie", origin: bearerOrigin, cookie: "cookie-token", busResult: validClaims()},
		{name: "other_origin_ignores_cookie", origin: "https://evil.example.com", cookie: "cookie-token", wantNext: false},
		{name: "no_origin_rejected_with_bearer", bearer: "bearer-token", busResult: validClaims()},
		{name: "no_origin_without_bearer_aborts", wantNext: false},
		{name: "verification_error_aborts", origin: frontendOrigin, cookie: "cookie-token", busErr: errors.New("invalid token"), wantNext: false, wantVerify: true},
		{name: "revoked_session_aborts", origin: frontendOrigin, cookie: "cookie-token", busResult: validClaims(), revoked: true, wantVerify: true},
		{name: "unregistered_token_jti_aborts", origin: frontendOrigin, cookie: "cookie-token", busResult: map[string]any{
			"sub": userSub, "sid": userSub, "jti": ids.NewTokenId().String(), "system_role": vo.SystemAdministratorClaim, "memberships": []any{},
		}, wantVerify: true},
		{name: "missing_token_jti_aborts", origin: frontendOrigin, cookie: "cookie-token", busResult: map[string]any{
			"sub": userSub, "sid": userSub, "system_role": vo.SystemAdministratorClaim,
		}, wantVerify: true},
		{name: "invalid_system_role_aborts", origin: frontendOrigin, cookie: "cookie-token", busResult: map[string]any{"sub": userSub, "sid": userSub, "system_role": "nope"}, wantVerify: true},
		{name: "missing_system_role_aborts", origin: frontendOrigin, cookie: "cookie-token", busResult: map[string]any{"sub": userSub, "sid": userSub}, wantVerify: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			verifier := &recordingVerifier{result: tt.busResult, err: tt.busErr}
			bus := authenticationBus(verifier, "issuer", &accessSessions{active: !tt.revoked})
			method := tt.method
			if method == "" {
				method = http.MethodGet
			}

			nextCalled := false
			var gotAuthor *vo.UserAuthor
			r := gin.New()
			access := authentication.NewUserManager(authentication.JWTAuthenticator{}, authenticators.NewUserManager(bus), []string{frontendOrigin, bearerOrigin}, []string{frontendOrigin})
			var roleMiddleware gin.HandlerFunc
			if len(tt.roles) > 0 {
				roleMiddleware = middlewares.RoleMiddleware(tt.roles...)
			}
			r.Handle(method, "/test", access.OnlyUsers(roleMiddleware), func(c *gin.Context) {
				nextCalled = true
				gotAuthor, _ = vo.AuthorFromContext(c.Request.Context())
				c.Status(http.StatusOK)
			})

			req := httptest.NewRequest(method, "/test", nil)
			req.Header.Set("X-CSRF-Token", tt.csrf)
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			if tt.bearer != "" {
				req.Header.Set("Authorization", "Bearer "+tt.bearer)
			}
			if tt.authHeader != nil {
				req.Header.Set("Authorization", *tt.authHeader)
			}
			if tt.cookie != "" {
				req.AddCookie(&http.Cookie{Name: authentication.AccessTokenCookieName, Value: tt.cookie})
			}
			r.ServeHTTP(httptest.NewRecorder(), req)

			assert.Equal(t, tt.wantNext, nextCalled)
			assert.Equal(t, tt.wantVerify, verifier.called)
			if tt.wantNext {
				require.NotNil(t, gotAuthor)
				assert.Equal(t, userSub, gotAuthor.Id.String())
				assert.Equal(t, userSub, gotAuthor.AdminId.String())
			}
		})
	}
}

func TestOnlyClientsVerifiesProtocolBearer(t *testing.T) {
	t.Parallel()
	const audience = "gas"
	const token = "protocol-token"
	for _, tc := range []struct {
		name, origin, cookie         string
		omitBearer                   bool
		wantVerification, wantClient bool
	}{
		{name: "machine without origin", wantVerification: true, wantClient: true},
		{name: "machine from cookie origin without cookie", origin: frontendOrigin, wantVerification: true, wantClient: true},
		{name: "client-only route uses the bearer", origin: frontendOrigin, cookie: "irrelevant", wantVerification: true, wantClient: true},
		{name: "client-only route rejects a cookie alone", omitBearer: true, origin: frontendOrigin, cookie: "cookie-token"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			verifier := &recordingVerifier{result: map[string]any{"client_id": userSub, "sub": userSub, "scope": "scopes:read"}}
			bus := queryInfra.NewQueryBus()
			bus.Register(verifyJwt.QueryType, verifier)
			router := gin.New()
			called := false
			access := authentication.NewBackoffice(authentication.JWTAuthenticator{}, authenticators.NewBackoffice(bus, audience), nil)
			router.GET("/", access.OnlyClients(), func(c *gin.Context) {
				called = true
				client, ok := vo.ClientActorFromContext(c.Request.Context())
				require.True(t, ok)
				require.Equal(t, userSub, client.String())
				require.True(t, vo.HasScope(c.Request.Context(), "scopes:read"))
			})
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if !tc.omitBearer {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if tc.cookie != "" {
				req.AddCookie(&http.Cookie{Name: authentication.AccessTokenCookieName, Value: tc.cookie})
			}
			router.ServeHTTP(httptest.NewRecorder(), req)
			require.Equal(t, tc.wantClient, called)
			require.Equal(t, tc.wantVerification, verifier.called)
			if tc.wantVerification {
				require.Equal(t, verifyJwt.NewQuery(token).WithExpectedClaim("iss", audience).WithExpectedClaim("aud", audience).WithExpectedClaim("typ", session.MachineAccessTokenType).WithVerifyExpiration().WithClaimsToReturn(map[string]any{"client_id": nil, "sub": nil, "scope": nil}), verifier.verify)
			}
		})
	}
}

func TestOnlyClientsRejectsSessionBearer(t *testing.T) {
	t.Parallel()
	actor := ids.NewUserId()
	user := vo.NewAuthContext(actor, actor, vo.SubscriptionUserRole, nil, ids.NewSessionId(), "", nil)
	for _, origin := range []string{bearerOrigin, frontendOrigin, "", "https://other.example.com"} {
		t.Run("origin="+origin, func(t *testing.T) {
			machine := &recordingVerifier{err: errors.New("not a protocol access token")}
			bus := queryInfra.NewQueryBus()
			bus.Register(verifyJwt.QueryType, machine)
			bus.Register(authenticate.QueryType, &recordingVerifier{result: user})
			access := authentication.NewBackoffice(authentication.JWTAuthenticator{}, authenticators.NewBackoffice(bus, "gas"), nil)
			router := gin.New()
			called := false
			router.GET("/", access.OnlyClients(), func(c *gin.Context) {
				called = true
				author, ok := vo.AuthorFromContext(c.Request.Context())
				require.True(t, ok)
				require.Equal(t, actor, author.Id)
				_, ok = vo.ClientActorFromContext(c.Request.Context())
				require.False(t, ok)
			})
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if origin != "" {
				req.Header.Set("Origin", origin)
			}
			req.Header.Set("Authorization", "Bearer user-token")
			router.ServeHTTP(httptest.NewRecorder(), req)
			require.True(t, machine.called)
			require.False(t, called)
		})
	}
}
