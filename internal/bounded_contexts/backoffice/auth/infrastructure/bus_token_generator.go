package infrastructure

import (
	"context"
	"fmt"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/backoffice/auth"
	generateJwtByPrId "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs/application/generate_jwt_by_pr_id"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo"
)

type BusTokenGenerator struct {
	queryBus            query.Bus
	protectedResourceId string
}

func NewBusTokenGenerator(queryBus query.Bus, protectedResourceId string) *BusTokenGenerator {
	return &BusTokenGenerator{queryBus: queryBus, protectedResourceId: protectedResourceId}
}

func (g *BusTokenGenerator) Generate(ctx context.Context, session *auth.Session) (string, error) {
	p := session.ToPrimitives()
	qry := g.sessionTokenQuery(p, auth.AccessTokenTTL, auth.AccessTokenType).
		WithExpirationDeadline(session.AccessExpiresAt())
	return g.dispatch(ctx, qry, "generate jwt query")
}

func (g *BusTokenGenerator) GenerateRefreshToken(ctx context.Context, session *auth.Session) (string, error) {
	p := session.ToPrimitives()
	qry := g.sessionTokenQuery(p, auth.SessionTTL, auth.RefreshTokenType).
		WithExpirationDeadline(session.ExpiresAt()).
		WithJTI(session.RefreshTokenId().String())
	return g.dispatch(ctx, qry, "generate refresh jwt query")
}

func (g *BusTokenGenerator) sessionTokenQuery(p *auth.SessionPrimitives, expiresIn time.Duration, tokenType string) *generateJwtByPrId.Query {
	qry := generateJwtByPrId.NewQuery(g.protectedResourceId, p.UserId, expiresIn).
		WithAudience(g.protectedResourceId).
		WithExtraClaim(auth.TokenTypeClaim, tokenType).
		WithExtraClaim("sid", p.SessionId).
		WithExtraClaim("system_role", p.Role).
		WithExtraClaim("picture", p.Picture)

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
