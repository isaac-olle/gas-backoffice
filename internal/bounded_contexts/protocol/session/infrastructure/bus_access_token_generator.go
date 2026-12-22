package infrastructure

import (
	"context"
	"fmt"

	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/protocol/session"
	generateJwtByPrId "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/security/key_pairs/application/generate_jwt_by_pr_id"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
)

type BusAccessTokenGenerator struct {
	queryBus  query.Bus
	audiences session.AudienceResolver
}

func NewBusAccessTokenGenerator(queryBus query.Bus, audiences session.AudienceResolver) *BusAccessTokenGenerator {
	return &BusAccessTokenGenerator{queryBus: queryBus, audiences: audiences}
}

func (g *BusAccessTokenGenerator) GenerateAccessToken(
	ctx context.Context,
	claims session.TokenClaims,
) (string, error) {
	audience, err := g.audiences.Audience(ctx, claims.ProtectedResourceId)
	if err != nil {
		return "", fmt.Errorf("resolve access token audience: %w", err)
	}
	qry := generateJwtByPrId.NewQuery(claims.ProtectedResourceId, claims.Subject, session.AccessTokenTTL).
		WithAudience(audience).
		WithExtraClaim("client_id", claims.ClientID).
		WithExtraClaim("scope", claims.Scope)
	if claims.GrantType == "client_credentials" {
		qry.WithExtraClaim("typ", session.MachineAccessTokenType)
	}
	if claims.IdpID != "" {
		qry.WithExtraClaim("idp_id", claims.IdpID)
	}
	result, err := g.queryBus.Dispatch(ctx, qry)
	if err != nil {
		return "", err
	}
	token, ok := result.(string)
	if !ok {
		return "", fmt.Errorf("unexpected result type from generate_jwt_by_pr_id query")
	}
	return token, nil
}
