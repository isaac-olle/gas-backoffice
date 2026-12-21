package authentication

import (
	"context"

	"github.com/gin-gonic/gin"
)

type jwtVerification func(context.Context, string) (context.Context, error)

// JWTAuthenticator runs the JWT verification strategy supplied for a request.
type JWTAuthenticator struct{}

func (JWTAuthenticator) authenticate(c *gin.Context, token string, verify jwtVerification) error {
	ctx, err := verify(c.Request.Context(), token)
	if err != nil {
		return err
	}
	c.Request = c.Request.WithContext(ctx)
	return nil
}

func access(authenticate func(*gin.Context) error, authorize gin.HandlerFunc) gin.HandlerFunc {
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
