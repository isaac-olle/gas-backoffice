package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/command"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	shared_logger "github.com/isaac-olle/gas-backoffice/internal/shared/logger"

	"github.com/gin-gonic/gin"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/middlewares"
)

const maxRequestBodyBytes = 1 << 20

type Server struct {
	httpAddr   string
	engine     *gin.Engine
	logger     shared_logger.Logger
	shutdown   time.Duration
	commandBus command.Bus
	queryBus   query.Bus
}

func New(
	port int,
	shutdownTimeout time.Duration,
	commandBus command.Bus,
	queryBus query.Bus,
	logger shared_logger.Logger,
	presenter app_errors.ErrorPresenter,
	errorManagers []app_errors.ErrorManager,
	allowedOrigins []string,
	providers ...RouteProvider,
) Server {
	router := gin.New()
	router.Use(middlewares.NewGinLogger(os.Stdout))
	router.Use(gin.RecoveryWithWriter(nil))
	router.Use(middlewares.CORS(allowedOrigins))
	router.Use(middlewares.LimitRequestBody(maxRequestBodyBytes))
	router.GET("/health", func(c *gin.Context) { c.Status(http.StatusOK) })

	srv := Server{
		engine:     router,
		httpAddr:   fmt.Sprintf("0.0.0.0:%d", port),
		logger:     logger,
		shutdown:   shutdownTimeout,
		commandBus: commandBus,
		queryBus:   queryBus,
	}

	srv.registerRoutes(presenter, errorManagers, providers...)

	return srv
}

func (s *Server) registerRoutes(
	presenter app_errors.ErrorPresenter,
	errorManagers []app_errors.ErrorManager,
	providers ...RouteProvider,
) {
	root := s.engine.Group("")
	root.Use(middlewares.RequestID(), middlewares.HttpError(presenter, errorManagers...))

	// Each provider owns its own base path, /v1/<bounded_context>: user_manager,
	// backoffice, audit and oauth2 (the protocol context). The operational seed
	// endpoint keeps /v1/seed.
	for _, p := range providers {
		p.Register(root)
	}
}

func (s *Server) Run(ctx context.Context, logger shared_logger.Logger, serverReady chan<- struct{}) error {
	listener, err := net.Listen("tcp", s.httpAddr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", s.httpAddr, err)
	}
	close(serverReady)
	logger.Info(
		"Server running on",
		shared_logger.Field{Key: "port", Value: s.httpAddr},
	)

	srv := &http.Server{
		Addr:    s.httpAddr,
		Handler: s.engine,
	}

	//TODO saber que fa tot aixo
	serveError := make(chan error, 1)
	go func() { serveError <- srv.Serve(listener) }()

	select {
	case err := <-serveError:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
	}
	ctxShutDown, cancel := context.WithTimeout(context.Background(), s.shutdown)
	defer cancel()

	return srv.Shutdown(ctxShutDown)
}
