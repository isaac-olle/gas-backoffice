package authentication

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

func TestBearerAuthenticator(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		header  string
		want    string
		wantErr bool
	}{
		{name: "missing_header_errors", header: "", wantErr: true},
		{name: "non_bearer_header_errors", header: "Basic abc", wantErr: true},
		{name: "empty_bearer_errors", header: "Bearer ", wantErr: true},
		{name: "bearer_with_multiple_values_errors", header: "Bearer abc def", wantErr: true},
		{name: "bearer_returns_token", header: "Bearer abc", want: "abc"},
		{name: "bearer_scheme_is_case_insensitive", header: "bearer abc", want: "abc"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c := newCtx(t, func(r *http.Request) {
				if tt.header != "" {
					r.Header.Set("Authorization", tt.header)
				}
			})

			token, err := BearerToken(c)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, token)
		})
	}
}
