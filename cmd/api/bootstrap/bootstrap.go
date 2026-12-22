package bootstrap

import (
	"context"
	"errors"
	"fmt"
	totalsInfra "github.com/isaac-olle/gas-backoffice/internal/bounded_contexts/audit/totals/infrastructure"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/isaac-olle/gas-backoffice/cmd/api/bootstrap/modules"
	"github.com/isaac-olle/gas-backoffice/config"
	"github.com/isaac-olle/gas-backoffice/internal/server"
	audit "github.com/isaac-olle/gas-backoffice/internal/server/audit"
	auditMiddleware "github.com/isaac-olle/gas-backoffice/internal/server/audit/middleware"
	backofficeRoutes "github.com/isaac-olle/gas-backoffice/internal/server/backoffice"
	backofficeMiddleware "github.com/isaac-olle/gas-backoffice/internal/server/backoffice/middleware"
	protocolRoutes "github.com/isaac-olle/gas-backoffice/internal/server/protocol"
	seedRoutes "github.com/isaac-olle/gas-backoffice/internal/server/seed"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/middlewares"
	"github.com/isaac-olle/gas-backoffice/internal/server/shared/middlewares/authentication"
	userManagerRoutes "github.com/isaac-olle/gas-backoffice/internal/server/user_manager"
	userManagerMiddleware "github.com/isaac-olle/gas-backoffice/internal/server/user_manager/middleware"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors/error_managers"
	"github.com/isaac-olle/gas-backoffice/internal/shared/app_errors/error_presenters"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/command"
	commandInfra "github.com/isaac-olle/gas-backoffice/internal/shared/buses/command/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event"
	outboxapp "github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/application/outbox"
	outboxfailed "github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/application/pull_failed_events"
	eventinfra "github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/infrastructure/failover_strategies"
	eventPersistance "github.com/isaac-olle/gas-backoffice/internal/shared/buses/event/infrastructure/persistance"
	"github.com/isaac-olle/gas-backoffice/internal/shared/buses/query"
	queryInfra "github.com/isaac-olle/gas-backoffice/internal/shared/buses/query/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/domain/vo/ids"
	graceful "github.com/isaac-olle/gas-backoffice/internal/shared/graceful_shutdown"
	"github.com/isaac-olle/gas-backoffice/internal/shared/logger"
	persistanceInfra "github.com/isaac-olle/gas-backoffice/internal/shared/persistance/infrastructure"
	"github.com/isaac-olle/gas-backoffice/internal/shared/workers"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	log, err := logger.NewZapLogger(cfg.Environment)
	if err != nil {
		return fmt.Errorf("failed to create logger: %w", err)
	}

	postgresPool, err := pgxpool.New(context.Background(), cfg.Databases.Postgres)
	if err != nil {
		return fmt.Errorf("failed to connect to postgres: %w", err)
	}
	var shutdownTimedOut bool
	defer func() {
		// Close waits for checked-out connections, which a timed-out participant may still hold.
		if !shutdownTimedOut {
			postgresPool.Close()
		}
	}()

	registered, err := registerModules(cfg, postgresPool, log)
	if err != nil {
		return err
	}
	srv, err := buildHTTPServer(cfg, registered, log)
	if err != nil {
		return err
	}
	serverReady := make(chan struct{})
	signalCtx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()
	eventBus, consumer := setupOutbox(signalCtx, postgresPool, registered.outbox, registered.builders,
		registered.subscribers, serverReady, log)
	err = run(signalCtx, srv, serverReady, cfg.Server.ShutdownTimeout(), log, eventBus, consumer)
	shutdownTimedOut = errors.Is(err, graceful.ErrShutdownTimeout)
	return err
}

func run(
	applicationContext context.Context, srv server.Server,
	serverReady chan struct{}, shutdownTimeout time.Duration, log logger.Logger,
	participants ...graceful.Participant,
) error {
	ctx, stop := context.WithCancel(applicationContext)

	shutdown := graceful.NewPool(ctx, shutdownTimeout, participants...)
	serverErr := srv.Run(ctx, log, serverReady)
	stop()
	return errors.Join(serverErr, shutdown.Wait(context.WithoutCancel(ctx)))
}

type registeredModules struct {
	outbox        *eventPersistance.Repository
	builders      *event.BuilderRegistry
	subscribers   event.SubscriberRegistry
	commands      command.Bus
	queries       query.Bus
	errorManagers []app_errors.ErrorManager
	routes        []server.RouteProvider
}

func registerModules(cfg *config.Config, postgresPool *pgxpool.Pool, log logger.Logger) (registeredModules, error) {
	registry := event.NewBuilderRegistry()
	modules.RegisterEventBuilders(registry)
	outboxRepo := eventPersistance.NewOutboxRepository(postgresPool, registry)
	outboxBus := eventinfra.NewEventBus(outboxRepo, log)
	subscribers := eventinfra.NewInMemorySubscriberRegistry()

	uow := persistanceInfra.NewPostgresUnitOfWork(postgresPool)
	commands := commandInfra.NewCommandBus()
	cmdBus := commandInfra.NewTransactionalCommandBus(commands, uow)
	commandExecutor := commandInfra.NewCommandExecutor(cmdBus, uow)
	qryBus := queryInfra.NewQueryBus()

	totalsRepository := totalsInfra.NewTotalsRepository(postgresPool)
	modules.RegisterAudit(postgresPool, totalsRepository, commands, qryBus, subscribers, uow, log)

	encrypter, err := persistanceInfra.NewAESEncrypter(cfg.Security.EncryptionKey)
	if err != nil {
		return registeredModules{}, fmt.Errorf("failed to create encrypter: %w", err)
	}

	authorizeService, tokenService, authClientService, createSessionService, jwksService, _ := modules.RegisterProtocol(
		postgresPool,
		qryBus,
		outboxBus,
		subscribers,
		encrypter,
		uow,
	)
	tokenEndpoint := cfg.Protocol.URL + "/v1/oauth2/token"
	authorizeEndpoint := cfg.Protocol.URL + "/v1/oauth2/authorize"
	jwksEndpoint := cfg.Protocol.URL + "/v1/oauth2/jwks"
	sessionResolver := modules.RegisterUserManager(
		postgresPool,
		totalsRepository,
		cmdBus,
		qryBus,
		outboxBus,
		subscribers,
		encrypter,
		uow,
		cfg.UserManager.BackofficeClientId,
		cfg.Backoffice.ProtectedResourceId,
		cfg.UserManager.BackofficeClientRedirectUri,
		cfg.UserManager.BackofficeClientSecret,
		cfg.UserManager.URL,
		tokenEndpoint,
		authorizeEndpoint,
		jwksEndpoint,
	)
	// The seed creates this subscription; the client of every new protected resource is registered in it.
	gasSubscription, err := ids.NewSubscriptionIdFromString(cfg.Backoffice.GasSubscriptionId)
	if err != nil {
		return registeredModules{}, fmt.Errorf("invalid backoffice.gas_subscription_id: %w", err)
	}
	modules.RegisterBackoffice(postgresPool, totalsRepository, cmdBus, qryBus, outboxBus, subscribers, encrypter, uow,
		cfg.Backoffice.ProtectedResourceId, gasSubscription)
	modules.RegisterSecurity(
		postgresPool,
		cmdBus,
		qryBus,
		outboxBus,
		subscribers,
		encrypter,
		cfg.Security.ClientAssertionAudience,
	)

	managers := []app_errors.ErrorManager{
		error_managers.NewLogErrorPresenter(log),
		error_managers.NewPostgresErrorManager(commands),
	}
	hm := middlewares.NewHandlerMiddleware()
	// Each bounded context defines its authentication rules in its own middleware; they all delegate
	// to the shared JWT authenticator.
	jwtAuthenticator := authentication.JWTAuthenticator{}
	userManagerClient, err := ids.NewClientIdFromString(cfg.UserManager.BackofficeClientId)
	if err != nil {
		return registeredModules{}, fmt.Errorf("invalid user_manager.backoffice_client_id: %w", err)
	}
	userAccess := userManagerMiddleware.NewAuthentication(jwtAuthenticator, qryBus, cfg.Server.AllowedOrigins, cfg.Server.CookieOrigins)
	backofficeAccess := backofficeMiddleware.NewAuthentication(jwtAuthenticator, qryBus, backofficeMiddleware.AuthenticationRules{
		ProtectedResourceId: cfg.Backoffice.ProtectedResourceId,
		URL:                 cfg.Backoffice.URL,
		Subscription:        gasSubscription,
	})
	auditAccess := auditMiddleware.NewAuthentication(jwtAuthenticator, qryBus, auditMiddleware.AuthenticationRules{
		ProtectedResourceId: cfg.Audit.ProtectedResourceId,
		URL:                 cfg.Audit.URL,
		Client:              userManagerClient,
	})

	return registeredModules{
		outbox:        outboxRepo,
		builders:      registry,
		subscribers:   subscribers,
		commands:      cmdBus,
		queries:       qryBus,
		errorManagers: managers,
		routes: []server.RouteProvider{
			userManagerRoutes.NewRouteProvider(hm, qryBus, commandExecutor, userAccess, sessionResolver, cfg.Server.AllowedOrigins, cfg.Server.CookieOrigins),
			backofficeRoutes.NewRouteProvider(hm, qryBus, commandExecutor, backofficeAccess),
			audit.NewRouteProvider(hm, qryBus, auditAccess),
			protocolRoutes.NewRouteProvider(hm, authorizeService, tokenService, authClientService, jwksService, createSessionService, managers...),
			seedRoutes.NewRouteProvider(postgresPool, commandExecutor, cfg.UserManager.SeedToken),
		},
	}, nil
}

func buildHTTPServer(cfg *config.Config, registered registeredModules, log logger.Logger) (server.Server, error) {
	port, err := strconv.Atoi(cfg.Server.Port)
	if err != nil {
		return server.Server{}, fmt.Errorf("invalid server port: %w", err)
	}

	return server.New(
		port,
		cfg.Server.ShutdownTimeout(),
		registered.commands,
		registered.queries,
		log,
		error_presenters.NewHttpErrorPresenter(),
		registered.errorManagers,
		cfg.Server.AllowedOrigins,
		registered.routes...,
	), nil
}

func setupOutbox(
	ctx context.Context, postgresPool *pgxpool.Pool, outboxRepo *eventPersistance.Repository,
	builders *event.BuilderRegistry, subscribers event.SubscriberRegistry,
	serverReady <-chan struct{}, log logger.Logger,
) (*eventinfra.InMemoryEventBus, *outboxapp.Consumer) {
	const eventWorkers = 10
	const maxRetries = 3
	const retryDelay = 5 * time.Millisecond
	failedEventsRepo := eventPersistance.NewPostgresFailedEventsRepository(postgresPool, builders)
	subscriberErrorsRepo := eventPersistance.NewPostgresSubscriberErrorsRepository(postgresPool)
	finalFailover := failover_strategies.NewFinalFailover(log)
	sender := eventinfra.NewInMemorySubscriberSender(workers.NewPool(eventWorkers))
	failover := failover_strategies.NewRetry(maxRetries, retryDelay, subscriberErrorsRepo, subscribers, sender,
		failover_strategies.NewSaveFailed(failedEventsRepo), finalFailover)
	eventBus := eventinfra.NewInMemoryEventBus(subscribers, sender, failover, finalFailover)
	failedEventsPuller := outboxfailed.NewService(failedEventsRepo, subscribers, sender, failover, log)
	consumer := outboxapp.NewOutboxConsumer(ctx, outboxRepo, eventBus, serverReady, 500*time.Millisecond, 100, log, failedEventsPuller)
	return eventBus, consumer
}
