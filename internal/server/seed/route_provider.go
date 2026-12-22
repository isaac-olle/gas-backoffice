package seed

import (
	"github.com/gin-gonic/gin"
	seedmw "github.com/isaac-olle/gas-backoffice/internal/server/seed/middleware"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/command"
	sharedSeed "github.com/isaac-olle/gas-backoffice/internal/shared/seed"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RouteProvider registers the operational seed endpoint. It is not a bounded context and keeps
// its own path, POST /v1/seed, protected by the seed token.
type RouteProvider struct {
	pool      *pgxpool.Pool
	executor  command.CommandExecutor
	seedToken string
}

func NewRouteProvider(pool *pgxpool.Pool, executor command.CommandExecutor, seedToken string) *RouteProvider {
	return &RouteProvider{pool: pool, executor: executor, seedToken: seedToken}
}

func (p *RouteProvider) Register(root *gin.RouterGroup) {
	g := root.Group("/v1/seed")
	g.Use(seedmw.SeedToken(p.seedToken))
	h := NewHandler(sharedSeed.NewRepository(p.pool), p.executor)
	g.POST("", h.Execute)
}
