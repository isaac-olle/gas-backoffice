package infrastructure

import (
	"context"
	"fmt"
	"strings"
	"time"

	generateJwtByPrId "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs/application/generate_jwt_by_pr_id"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/user_manager/auth"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
)

type BusTokenGenerator struct {
	queryBus            query.Bus
	protectedResourceId string
	audience            string
}

// NewBusTokenGenerator signs session tokens with the key of protectedResourceId. audience is the
// user manager's own URL, which its verifiers require as "aud".
func NewBusTokenGenerator(queryBus query.Bus, protectedResourceId, audience string) *BusTokenGenerator {
	return &BusTokenGenerator{queryBus: queryBus, protectedResourceId: protectedResourceId, audience: audience}
}

func (g *BusTokenGenerator) Generate(ctx context.Context, session *auth.Session) (string, error) {
	p := session.ToPrimitives()
	qry := g.sessionTokenQuery(p, auth.AccessTokenTTL, auth.AccessTokenType).
		WithExpirationDeadline(p.AccessToken.ExpiresAt).
		WithJTI(p.AccessToken.JTI)
	return g.dispatch(ctx, qry, "generate jwt query")
}

func (g *BusTokenGenerator) GenerateRefreshToken(ctx context.Context, session *auth.Session) (string, error) {
	p := session.ToPrimitives()
	qry := g.sessionTokenQuery(p, auth.SessionTTL, auth.RefreshTokenType).
		WithExpirationDeadline(p.RefreshToken.ExpiresAt).
		WithJTI(p.RefreshToken.JTI)
	return g.dispatch(ctx, qry, "generate refresh jwt query")
}

func (g *BusTokenGenerator) sessionTokenQuery(p *auth.SessionPrimitives, expiresIn time.Duration, tokenType string) *generateJwtByPrId.Query {
	qry := generateJwtByPrId.NewQuery(g.protectedResourceId, p.UserId, expiresIn).
		WithAudience(g.audience).
		WithExtraClaim(auth.TokenTypeClaim, tokenType).
		WithExtraClaim("sid", p.SessionId).
		WithExtraClaim("system_role", p.Role).
		WithExtraClaim("picture", p.Picture)
	if tokenType == auth.AccessTokenType {
		qry.WithExtraClaim("scope", strings.Join(p.Scopes, " "))
	}

	memberships := p.Memberships
	if memberships == nil {
		memberships = []vo.SubscriptionMembership{}
	}
	qry.WithExtraClaim("memberships", memberships)
	return qry
}

func (g *BusTokenGenerator) dispatch(ctx context.Context, qry *generateJwtByPrId.Query, description string) (string, error) {
	result, err := g.queryBus.Dispatch(ctx, qry)
	if err != nil {
		return "", err
	}
	token, ok := result.(string)
	if !ok {
		return "", fmt.Errorf("unexpected result type from %s", description)
	}
	return token, nil
}
