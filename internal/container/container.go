package container

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	metricnoop "go.opentelemetry.io/otel/metric/noop"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthv1 "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	"github.com/MaksimKosarevHSE/avito-lab/api"
	"github.com/MaksimKosarevHSE/avito-lab/internal/config"
	"github.com/MaksimKosarevHSE/avito-lab/internal/consumer/tripcommands"
	"github.com/MaksimKosarevHSE/avito-lab/internal/coordination/triplock"
	pushgrpc "github.com/MaksimKosarevHSE/avito-lab/internal/gateway/push/grpc"
	pushhttp "github.com/MaksimKosarevHSE/avito-lab/internal/gateway/push/http"
	tripv1 "github.com/MaksimKosarevHSE/avito-lab/internal/generated/trip/v1"
	"github.com/MaksimKosarevHSE/avito-lab/internal/grpc/interceptors"
	tripgrpc "github.com/MaksimKosarevHSE/avito-lab/internal/grpc/trip"
	addpositiongrpc "github.com/MaksimKosarevHSE/avito-lab/internal/grpc/trip/add_position"
	creategrpc "github.com/MaksimKosarevHSE/avito-lab/internal/grpc/trip/create"
	finishgrpc "github.com/MaksimKosarevHSE/avito-lab/internal/grpc/trip/finish"
	getgrpc "github.com/MaksimKosarevHSE/avito-lab/internal/grpc/trip/get"
	listpositionsgrpc "github.com/MaksimKosarevHSE/avito-lab/internal/grpc/trip/list_positions"
	watchpositionsgrpc "github.com/MaksimKosarevHSE/avito-lab/internal/grpc/trip/watch_positions"
	httpapi "github.com/MaksimKosarevHSE/avito-lab/internal/http"
	"github.com/MaksimKosarevHSE/avito-lab/internal/http/domainerror"
	httpmiddleware "github.com/MaksimKosarevHSE/avito-lab/internal/http/middleware"
	createposhttp "github.com/MaksimKosarevHSE/avito-lab/internal/http/position/create"
	getposhttp "github.com/MaksimKosarevHSE/avito-lab/internal/http/position/get"
	createhttp "github.com/MaksimKosarevHSE/avito-lab/internal/http/trip/create"
	finishhttp "github.com/MaksimKosarevHSE/avito-lab/internal/http/trip/finish"
	gethttp "github.com/MaksimKosarevHSE/avito-lab/internal/http/trip/get"
	"github.com/MaksimKosarevHSE/avito-lab/internal/idempotency"
	"github.com/MaksimKosarevHSE/avito-lab/internal/infra/kafka"
	"github.com/MaksimKosarevHSE/avito-lab/internal/infra/postgres"
	"github.com/MaksimKosarevHSE/avito-lab/internal/infra/postgres/transaction"
	"github.com/MaksimKosarevHSE/avito-lab/internal/infra/telemetry"
	messagingmetrics "github.com/MaksimKosarevHSE/avito-lab/internal/infra/telemetry/messaging"
	posmetrics "github.com/MaksimKosarevHSE/avito-lab/internal/infra/telemetry/position"
	"github.com/MaksimKosarevHSE/avito-lab/internal/producer/tripevents"
	posrepo "github.com/MaksimKosarevHSE/avito-lab/internal/repository/postgres/position"
	"github.com/MaksimKosarevHSE/avito-lab/internal/repository/postgres/processedcommand"
	"github.com/MaksimKosarevHSE/avito-lab/internal/repository/postgres/trip"
	pubsubbroker "github.com/MaksimKosarevHSE/avito-lab/internal/stream/position"
	createpos "github.com/MaksimKosarevHSE/avito-lab/internal/usecase/position/create"
	getpos "github.com/MaksimKosarevHSE/avito-lab/internal/usecase/position/get"
	"github.com/MaksimKosarevHSE/avito-lab/internal/usecase/trip/create"
	"github.com/MaksimKosarevHSE/avito-lab/internal/usecase/trip/finish"
	"github.com/MaksimKosarevHSE/avito-lab/internal/usecase/trip/get"
	posworker "github.com/MaksimKosarevHSE/avito-lab/internal/worker/positions"
)

const (
	serviceName         = "trip-service"
	maxRequestBodyBytes = 1 << 20
)

type positionPushClient interface {
	posworker.PositionPusher
	Close() error
}

type Container struct {
	HTTPServer       *http.Server
	GRPCServer       *grpc.Server
	CleanupJob       *idempotency.CleanupJob
	TripSelectionJob *posworker.SelectionJob
	PushWorkerPool   *posworker.WorkerPool
	TripConsumer     *tripcommands.Consumer

	Logger *slog.Logger

	pool               *pgxpool.Pool
	kafkaProducer      *kafka.Producer
	kafkaConsumer      *kafka.Consumer
	positionPushClient positionPushClient
	positionBroker     *pubsubbroker.SimplePubSubBroker
	telemetry          *telemetry.Providers
}

func New(
	ctx context.Context,
	cfg config.Config,
	serviceVersion string,
) (_ *Container, resultErr error) {
	openAPISpec, err := api.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load embedded OpenAPI specification: %w", err)
	}
	if err := openAPISpec.Validate(ctx); err != nil {
		return nil, fmt.Errorf("validate embedded OpenAPI specification: %w", err)
	}
	logger := telemetry.NewLogger(os.Stdout, cfg.LogLevel, serviceName)
	providers, err := telemetry.New(ctx, logger, serviceName, serviceVersion)
	if err != nil {
		return nil, fmt.Errorf("initialize telemetry: %w", err)
	}

	var (
		pool           *pgxpool.Pool
		positionPusher positionPushClient
		kafkaProducer  *kafka.Producer
		kafkaConsumer  *kafka.Consumer
		tripMetrics    *telemetry.TripMetrics
		created        bool
	)
	defer func() {
		if created {
			return
		}

		cleanupCtx, cancelCleanup := context.WithTimeout(
			context.WithoutCancel(ctx),
			cfg.ShutdownTimeout,
		)
		defer cancelCleanup()

		if kafkaConsumer != nil {
			kafkaConsumer.Close()
		}
		if kafkaProducer != nil {
			kafkaProducer.Close()
		}
		if positionPusher != nil {
			resultErr = errors.Join(resultErr, positionPusher.Close())
		}
		if pool != nil {
			resultErr = errors.Join(resultErr, postgres.Close(cleanupCtx, pool))
		}
		resultErr = errors.Join(resultErr, providers.Shutdown(cleanupCtx))
	}()

	startupCtx, startupSpan := providers.Traces.
		Tracer(serviceName+"/startup").
		Start(ctx, "service initialization")
	defer func() {
		if resultErr != nil {
			startupSpan.RecordError(resultErr)
			startupSpan.SetStatus(codes.Error, "service initialization failed")
		}
		startupSpan.End()
	}()

	dbTracer, err := postgres.NewDBTracer(providers.Traces, providers.Metrics)
	if err != nil {
		return nil, fmt.Errorf("create PostgreSQL telemetry: %w", err)
	}

	pool, err = postgres.Open(startupCtx, postgres.PoolConfig{
		URL:             cfg.Database.URL,
		MaxConns:        cfg.Database.MaxConns,
		MinConns:        cfg.Database.MinConns,
		MaxConnLifetime: cfg.Database.MaxConnLifetime,
		ConnectTimeout:  cfg.Database.ConnectTimeout,
		Tracer:          dbTracer,
	})
	if err != nil {
		return nil, fmt.Errorf("open PostgreSQL: %w", err)
	}

	txManager, err := transaction.New(pool, cfg.Database.QueryTimeout)
	if err != nil {
		return nil, fmt.Errorf("create transaction manager: %w", err)
	}

	database, err := postgres.NewDB(pool, txManager, cfg.Database.QueryTimeout)
	if err != nil {
		return nil, fmt.Errorf("create PostgreSQL gateway: %w", err)
	}

	repository := trip.New(database)
	activeTrips, err := repository.CountActive(startupCtx)
	if err != nil {
		return nil, fmt.Errorf("initialize active trips metric: %w", err)
	}

	tripMetrics, err = telemetry.NewTripMetrics(
		providers.Metrics.Meter(serviceName+"/business"),
		activeTrips,
	)
	if err != nil {
		return nil, fmt.Errorf("create trip metrics: %w", err)
	}
	httpMetrics, err := httpmiddleware.NewHTTPMetrics(
		providers.Metrics.Meter(serviceName + "/http"),
	)
	if err != nil {
		return nil, fmt.Errorf("create HTTP metrics: %w", err)
	}

	positionQueue := posworker.NewPriorityQueue(int(cfg.Position.QueueSize))
	positionTracer := providers.Traces.Tracer(serviceName + "/positions")

	positionMetrics, err := posmetrics.NewPositionsMetrics(
		providers.Metrics.Meter(serviceName+"/position"),
		positionQueue.Len,
	)
	if err != nil {
		return nil, fmt.Errorf("create position metrics: %w", err)
	}

	positionRepository := posrepo.NewRepository(database)
	positionSelectionJob := posworker.NewSelectionJob(
		cfg.Position.StaleAfter,
		cfg.Position.ScanBatchSize,
		cfg.Position.CheckInterval,
		posworker.NewSystemClock(),
		repository, positionQueue,
		logger,
		positionMetrics,
		positionTracer,
	)

	switch cfg.Push.Transport {
	case config.PushTransportHTTP:
		positionPusher, err = pushhttp.NewPushHTTPClient(cfg.Push.HTTPURL, cfg.Push.RequestTimeout)
		if err != nil {
			return nil, fmt.Errorf("create HTTP client for push service: %w", err)
		}
	case config.PushTransportGRPC:
		positionPusher, err = pushgrpc.NewPushGRPCClient(
			cfg.Push.GRPCAddr,
			cfg.Push.RequestTimeout,
			providers.Metrics.Meter(serviceName+"/push-client"),
			providers.Traces,
			logger,
		)
		if err != nil {
			return nil, fmt.Errorf("create gRPC client for push service: %w", err)
		}
	default:
		return nil, fmt.Errorf("unsupported Push Service transport %q", cfg.Push.Transport)
	}

	positionWorkerPool := posworker.NewWorkerPool(cfg.Position.Workers,
		positionQueue,
		repository,
		positionPusher,
		logger,
		positionMetrics,
		positionTracer,
	)

	pubSubBroker := pubsubbroker.NewSimplePubSubBroker(int(cfg.Position.StreamBufferSize))
	positionTripLocker := &triplock.Locker{}
	messagingMetrics, err := messagingmetrics.NewMessagingMetrics(
		providers.Metrics.Meter(serviceName + "/messaging"),
	)
	if err != nil {
		return nil, fmt.Errorf("create messaging metrics: %w", err)
	}

	kafkaProducer, err = kafka.NewProducerClient(
		cfg.Broker.Brokers,
		providers.Metrics,
		providers.Traces,
		messagingMetrics,
	)
	if err != nil {
		return nil, fmt.Errorf("create Kafka producer: %w", err)
	}
	tripCompletedPublisher := tripevents.NewPublisher(
		kafkaProducer,
		cfg.Broker.EventsTopic,
		messagingMetrics,
	)

	createPosService := createpos.NewService(positionRepository,
		repository,
		txManager,
		positionQueue,
		positionMetrics,
		pubSubBroker,
		positionTripLocker,
		logger,
	)

	getPosService := getpos.NewService(positionRepository, repository)

	createService := create.NewService(
		txManager,
		repository,
		cfg.IdempotencyTTL,
		create.WithObservability(logger, tripMetrics),
	)
	getService := get.NewService(repository)
	finishService := finish.NewService(
		txManager,
		repository,
		pubSubBroker,
		positionTripLocker,
		logger,
		finish.WithMetrics(tripMetrics),
		finish.WithTripCompletedPublisher(tripCompletedPublisher),
	)

	processedCommandRepository := processedcommand.New(database)
	tripCommandHandler := tripcommands.NewHandler(
		createService,
		processedCommandRepository,
		txManager,
	)
	kafkaConsumer, err = kafka.NewConsumerClient(
		cfg.Broker.Brokers,
		cfg.Broker.CommandsTopic,
		cfg.Broker.ConsumerGroup,
		providers.Metrics,
		providers.Traces,
	)
	if err != nil {
		return nil, fmt.Errorf("create Kafka consumer: %w", err)
	}
	if err := messagingMetrics.RegisterConsumerLag(kafkaConsumer); err != nil {
		return nil, fmt.Errorf("register consumer lag metric: %w", err)
	}
	dlqPublisher := tripcommands.NewDLQPublisher(kafkaProducer, cfg.Broker.DLQTopic)
	tripCommandConsumer := tripcommands.NewConsumer(
		kafkaConsumer,
		tripCommandHandler,
		dlqPublisher,
		logger,
		messagingMetrics,
	)

	httpHandler := httpapi.NewHandler(
		createhttp.New(createService, logger),
		gethttp.New(getService, logger),
		finishhttp.New(finishService, logger),
		getposhttp.New(getPosService, logger),
		createposhttp.New(createPosService, logger),
		pool,
		cfg.Database.QueryTimeout,
		logger,
	)

	problems := domainerror.NewWriter(logger)
	requestValidator := httpmiddleware.OpenAPIValidator(openAPISpec, problems)
	router := chi.NewRouter()
	router.Use(
		httpmiddleware.Recover(logger),
		httpmiddleware.Tracing(providers.Traces),
		httpmiddleware.Logging(logger),
		httpmiddleware.Metrics(httpMetrics, router),
		httpmiddleware.BodyLimit(maxRequestBodyBytes, problems),
	)
	generatedHandler := api.HandlerWithOptions(httpHandler, api.ChiServerOptions{
		BaseRouter:       router,
		Middlewares:      []api.MiddlewareFunc{requestValidator},
		ErrorHandlerFunc: httpHandler.HandleParameterError,
	})
	server := &http.Server{
		Addr:              cfg.HTTP.Addr,
		Handler:           generatedHandler,
		ReadTimeout:       cfg.HTTP.ReadTimeout,
		ReadHeaderTimeout: cfg.HTTP.ReadHeaderTimeout,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		IdleTimeout:       cfg.HTTP.IdleTimeout,
	}

	createTripGRPCHandler := creategrpc.New(createService)
	getTripGRPCHandler := getgrpc.New(getService)
	finishTripGRPCHandler := finishgrpc.New(finishService)
	addPositionGRPCHandler := addpositiongrpc.New(createPosService)
	listPositionsGRPCHandler := listpositionsgrpc.New(getPosService)
	watchPositionsGRPCHandler := watchpositionsgrpc.New(pubSubBroker, getService)

	tripGRPCServer := tripgrpc.New(
		createTripGRPCHandler,
		getTripGRPCHandler,
		finishTripGRPCHandler,
		addPositionGRPCHandler,
		listPositionsGRPCHandler,
		watchPositionsGRPCHandler,
	)

	grpcMetrics, err := interceptors.NewGRPCMetrics(providers.Metrics.Meter(serviceName + "/grpc"))
	if err != nil {
		return nil, err
	}
	grpcServer := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler(
			otelgrpc.WithTracerProvider(providers.Traces),
			otelgrpc.WithMeterProvider(metricnoop.NewMeterProvider()),
			otelgrpc.WithPropagators(otel.GetTextMapPropagator()),
		)),
		grpc.ChainUnaryInterceptor(
			interceptors.Tracing(),
			interceptors.Logging(logger),
			grpcMetrics.UnaryInterceptor(),
			interceptors.Recovery(logger),
		),
		grpc.ChainStreamInterceptor(
			interceptors.StreamTracing(),
			interceptors.StreamLogging(logger),
			grpcMetrics.StreamInterceptor(),
			interceptors.StreamRecovery(logger),
		),
	)

	tripv1.RegisterTripServiceServer(grpcServer, tripGRPCServer)
	healthv1.RegisterHealthServer(grpcServer, health.NewServer())
	reflection.Register(grpcServer)

	cleanupJob := idempotency.NewCleanupJob(repository,
		cfg.IdempotencyCleanupInterval,
		logger,
		providers.Traces.Tracer(serviceName+"/idempotency-cleanup"),
	)

	created = true

	return &Container{
		HTTPServer:       server,
		GRPCServer:       grpcServer,
		CleanupJob:       cleanupJob,
		TripSelectionJob: positionSelectionJob,
		TripConsumer:     tripCommandConsumer,

		PushWorkerPool:     positionWorkerPool,
		Logger:             logger,
		pool:               pool,
		kafkaProducer:      kafkaProducer,
		kafkaConsumer:      kafkaConsumer,
		positionPushClient: positionPusher,
		positionBroker:     pubSubBroker,
		telemetry:          providers,
	}, nil
}

func (c *Container) ClosePositionStreams() {
	if c == nil || c.positionBroker == nil {
		return
	}

	c.positionBroker.Close()
}

func (c *Container) Close(ctx context.Context) error {
	if c == nil {
		return nil
	}

	c.ClosePositionStreams()

	var result error
	if c.kafkaConsumer != nil {
		c.kafkaConsumer.Close()
	}
	if c.kafkaProducer != nil {
		c.kafkaProducer.Close()
	}
	err := c.positionPushClient.Close()
	if err != nil {
		result = errors.Join(result, err)
	}

	if c.pool != nil {
		result = errors.Join(result, postgres.Close(ctx, c.pool))
	}
	if c.telemetry != nil {
		if err := c.telemetry.Shutdown(ctx); err != nil {
			c.Logger.WarnContext(
				context.WithoutCancel(ctx),
				"OpenTelemetry shutdown failed",
				"error", err,
			)
		}
	}

	return result
}
