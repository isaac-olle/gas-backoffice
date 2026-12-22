package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newCtx(t *testing.T, setup func(r *http.Request)) *gin.Context {
	t.Helper()

	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	setup(c.Request)
	return c
}

func TestCookieAuthenticator(t *testing.T) {
	t.Parallel()

	const origin = "https://backoffice.example.com"

	for _, tt := range []struct {
		name          string
		origins       []string
		authorization []string
		want          bool
	}{
		{name: "allowed_origin", origins: []string{origin}, want: true},
		{name: "missing_origin"},
		{name: "other_origin", origins: []string{"https://other.example.com"}},
		{name: "multiple_origins", origins: []string{origin, "https://other.example.com"}},
		{name: "explicit_bearer", origins: []string{origin}, authorization: []string{"Bearer abc"}, want: true},
		{name: "empty_authorization", origins: []string{origin}, authorization: []string{""}, want: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c := newCtx(t, func(r *http.Request) {
				r.Header["Origin"] = tt.origins
				r.Header["Authorization"] = tt.authorization
				r.AddCookie(&http.Cookie{Name: AccessTokenCookieName, Value: "abc"})
			})
			assert.Equal(t, tt.want, hasOrigin(c, []string{origin}))
		})
	}

	t.Run("missing_cookie_errors", func(t *testing.T) {
		t.Parallel()
		c := newCtx(t, func(r *http.Request) {})
		_, err := cookieToken(c)
		assert.Error(t, err)
	})

	t.Run("ignores_bearer_header", func(t *testing.T) {
		t.Parallel()
		c := newCtx(t, func(r *http.Request) { r.Header.Set("Authorization", "Bearer abc") })
		_, err := cookieToken(c)
		assert.Error(t, err)
	})

	t.Run("cookie_returns_token", func(t *testing.T) {
		t.Parallel()
		c := newCtx(t, func(r *http.Request) {
			r.AddCookie(&http.Cookie{Name: AccessTokenCookieName, Value: "abc"})
		})
		token, err := cookieToken(c)
		require.NoError(t, err)
		assert.Equal(t, "abc", token)
	})
}
