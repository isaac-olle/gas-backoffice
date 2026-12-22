package authentication

import (
	"context"

	"github.com/gin-gonic/gin"
)

// Verification applies a bounded context's rules to a token: it checks the claims that context
// requires and returns the request context enriched with who is calling.
type Verification func(ctx context.Context, token string) (context.Context, error)

// JWTAuthenticator is the shared mechanism every context's authentication middleware delegates to.
// A context defines its rules as a Verification (issuer, audience, accepted callers) and this type
// extracts the token, applies the rules and aborts the request when they are not met.
type JWTAuthenticator struct{}

// Authenticate applies verify to token and stores the enriched context in the request.
func (JWTAuthenticator) Authenticate(c *gin.Context, token string, verify Verification) error {
	ctx, err := verify(c.Request.Context(), token)
	if err != nil {
		return err
	}
	c.Request = c.Request.WithContext(ctx)
	return nil
}

// Bearer builds a middleware that reads the Authorization bearer token and applies verify.
func (a JWTAuthenticator) Bearer(verify Verification) gin.HandlerFunc {
	return Access(func(c *gin.Context) error {
		token, err := BearerToken(c)
		if err != nil {
			return err
		}
		return a.Authenticate(c, token, verify)
	}, nil)
}

// Access runs authenticate and, when it succeeds, the optional authorize handler. A failure is
// reported to the error middleware and aborts the chain.
func Access(authenticate func(*gin.Context) error, authorize gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := authenticate(c); err != nil {
			_ = c.Error(err)
			c.Abort()
			return
		}
		if authorize != nil {
			authorize(c)
			return
		}
		c.Next()
	}
}
