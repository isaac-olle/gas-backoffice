package protocol

import (
	"github.com/gin-gonic/gin"
	getJwks "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/protocol/jwks/application/get_jwks"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/protocol/session"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/protocol/session/application/authenticate_client"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/protocol/session/application/authorize"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/protocol/session/application/create_session"
	"github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/protocol/session/application/token"
	protocolHandler "github.com/isaac-olle/gas-backoffice/internal/server/protocol/handlers"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/middlewares"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	error_presenters "github.com/isaac-olle/gas-backoffice/internal/shared/app_errors/error_presenters"
)

// apiPath is the base path of every protocol endpoint.
const apiPath = "/v1/oauth2"

// RouteProvider registers the OAuth2 / OpenID Connect provider endpoints.
type RouteProvider struct {
	executor             *middlewares.HandlerMiddleware
	authorizeService     *authorize.Service
	tokenService         *token.Service
	authClientService    *authenticate_client.Service
	jwksService          *getJwks.Service
	createSessionService *create_session.Service
	managers             []app_errors.ErrorManager
}

func NewRouteProvider(
	hm *middlewares.HandlerMiddleware,
	authorizeService *authorize.Service,
	tokenService *token.Service,
	authClientService *authenticate_client.Service,
	jwksService *getJwks.Service,
	createSessionService *create_session.Service,
	managers ...app_errors.ErrorManager,
) *RouteProvider {
	return &RouteProvider{
		executor:             hm,
		authorizeService:     authorizeService,
		tokenService:         tokenService,
		authClientService:    authClientService,
		jwksService:          jwksService,
		createSessionService: createSessionService,
		managers:             managers,
	}
}

func (p *RouteProvider) Register(root *gin.RouterGroup) {
	authorizePresenter := error_presenters.NewOpenIDAuthorizeErrorPresenter(
		session.ErrInvalidRedirectURI,
		session.ErrClientNotFound,
	)
	tokenPresenter := error_presenters.NewOAuth2TokenErrorPresenter()

	// OAuth2 / OpenID Connect provider surface under /v1/oauth2/*
	group := root.Group(apiPath)

	group.GET("/authorize",
		middlewares.HttpError(authorizePresenter, p.managers...),
		p.executor.Run(protocolHandler.NewAuthorizeHandler(p.authorizeService)),
	)
	group.POST("/token",
		middlewares.HttpError(tokenPresenter, p.managers...),
		protocolHandler.TokenAuthentication(p.authClientService),
		p.executor.Run(protocolHandler.NewTokenHandler(p.tokenService)),
	)
	group.GET("/jwks",
		p.executor.Run(protocolHandler.NewJwksHandler(p.jwksService)),
	)

	// External IDP redirect target — :idp_id is the IDP reference name (e.g. google)
	group.GET("/callback/:idp_id",
		p.executor.Run(protocolHandler.NewCallbackHandler(p.createSessionService)),
	)
}
