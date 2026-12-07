package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	httpAddrEnv                 = "HTTP_ADDR"
	grpcAddrEnv                 = "GRPC_ADDR"
	httpReadTimeoutEnv          = "HTTP_READ_TIMEOUT"
	httpReadHeaderTimeoutEnv    = "HTTP_READ_HEADER_TIMEOUT"
	httpResponseTimeoutEnv      = "HTTP_WRITE_TIMEOUT"
	httpIdleTimeoutEnv          = "HTTP_IDLE_TIMEOUT"
	logLevelEnv                 = "LOG_LEVEL"
	shutdownTimeoutEnv          = "SHUTDOWN_TIMEOUT"
	idempotencyTTLEnv           = "IDEMPOTENCY_TTL"
	idempotencyCleanupEnv       = "IDEMPOTENCY_CLEANUP_INTERVAL"
	databaseURLEnv              = "DATABASE_URL"
	databaseMaxConnsEnv         = "DATABASE_MAX_CONNS"
	databaseMinConnsEnv         = "DATABASE_MIN_CONNS"
	databaseMaxLifetimeEnv      = "DATABASE_MAX_CONN_LIFETIME"
	databaseConnectEnv          = "DATABASE_CONNECT_TIMEOUT"
	databaseQueryEnv            = "DATABASE_QUERY_TIMEOUT"
	positionCheckIntervalEnv    = "POSITION_CHECK_INTERVAL"
	positionsStaleAfterEnv      = "POSITION_STALE_AFTER"
	positionsWorkersEnv         = "POSITION_WORKERS"
	positionsQueueSizeEnv       = "POSITION_QUEUE_SIZE"
	positionsScanBatchSizeEnv   = "POSITION_SCAN_BATCH_SIZE"
	pushHTTPURLEnv              = "PUSH_HTTP_URL"
	pushRequestTimeoutEnv       = "PUSH_REQUEST_TIMEOUT"
	pushGRPCAddrEnv             = "PUSH_GRPC_ADDR"
	pushTransportEnv            = "PUSH_TRANSPORT"
	positionStreamBufferSizeEnv = "POSITION_STREAM_BUFFER_SIZE"

	brokerBrokersEnv        = "BROKER_BROKERS"
	tripEventsTopicEnv      = "TRIP_EVENTS_TOPIC"
	tripCommandsTopicEnv    = "TRIP_COMMANDS_TOPIC"
	tripCommandsDlqTopicEnv = "TRIP_COMMANDS_DLQ_TOPIC"
	consumerGroupEnv        = "CONSUMER_GROUP"
)

type PushTransport string

const (
	PushTransportHTTP PushTransport = "http"
	PushTransportGRPC PushTransport = "grpc"
)

type Config struct {
	HTTP                       HTTPConfig
	GRPC                       GRPCConfig
	Database                   DatabaseConfig
	LogLevel                   slog.Level
	ShutdownTimeout            time.Duration
	IdempotencyTTL             time.Duration
	IdempotencyCleanupInterval time.Duration
	Position                   PositionConfig
	Push                       PushConfig
	Broker                     BrokerConfig
}

type PositionConfig struct {
	CheckInterval    time.Duration
	StaleAfter       time.Duration
	ScanBatchSize    int32
	Workers          int32
	QueueSize        int32
	StreamBufferSize int32
}

type PushConfig struct {
	HTTPURL        string
	GRPCAddr       string
	Transport      PushTransport
	RequestTimeout time.Duration
}
type HTTPConfig struct {
	Addr              string
	ReadTimeout       time.Duration
	ReadHeaderTimeout time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
}

type GRPCConfig struct {
	Addr string
}

type DatabaseConfig struct {
	URL             string
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
	ConnectTimeout  time.Duration
	QueryTimeout    time.Duration
}

type BrokerConfig struct {
	Brokers       []string
	EventsTopic   string
	CommandsTopic string
	DLQTopic      string
	ConsumerGroup string
}

func Load() (Config, error) {
	var (
		cfg Config
		err error
	)

	cfg.Broker, err = loadBrokerConfig()
	if err != nil {
		return Config{}, err
	}

	cfg.HTTP.Addr, err = requiredString(httpAddrEnv)
	if err != nil {
		return Config{}, err
	}
	cfg.HTTP.ReadTimeout, err = requiredPositiveDuration(httpReadTimeoutEnv)
	if err != nil {
		return Config{}, err
	}
	cfg.HTTP.ReadHeaderTimeout, err = requiredPositiveDuration(httpReadHeaderTimeoutEnv)
	if err != nil {
		return Config{}, err
	}
	cfg.HTTP.WriteTimeout, err = requiredPositiveDuration(httpResponseTimeoutEnv)
	if err != nil {
		return Config{}, err
	}
	cfg.HTTP.IdleTimeout, err = requiredPositiveDuration(httpIdleTimeoutEnv)
	if err != nil {
		return Config{}, err
	}
	cfg.GRPC.Addr, err = requiredString(grpcAddrEnv)
	if err != nil {
		return Config{}, err
	}

	logLevel, err := requiredString(logLevelEnv)
	if err != nil {
		return Config{}, err
	}
	cfg.LogLevel, err = parseLogLevel(logLevel)
	if err != nil {
		return Config{}, err
	}
	cfg.ShutdownTimeout, err = requiredPositiveDuration(shutdownTimeoutEnv)
	if err != nil {
		return Config{}, err
	}
	cfg.IdempotencyTTL, err = requiredPositiveDuration(idempotencyTTLEnv)
	if err != nil {
		return Config{}, err
	}
	if cfg.IdempotencyTTL < time.Microsecond {
		return Config{}, fmt.Errorf("%s must be at least %s", idempotencyTTLEnv, time.Microsecond)
	}
	cfg.IdempotencyCleanupInterval, err = requiredPositiveDuration(idempotencyCleanupEnv)
	if err != nil {
		return Config{}, err
	}

	cfg.Database.URL, err = requiredString(databaseURLEnv)
	if err != nil {
		return Config{}, err
	}
	cfg.Database.MaxConns, err = requiredInt32(databaseMaxConnsEnv, 1)
	if err != nil {
		return Config{}, err
	}
	cfg.Database.MinConns, err = requiredInt32(databaseMinConnsEnv, 0)
	if err != nil {
		return Config{}, err
	}
	if cfg.Database.MinConns > cfg.Database.MaxConns {
		return Config{}, fmt.Errorf(
			"%s must be less than or equal to %s",
			databaseMinConnsEnv,
			databaseMaxConnsEnv,
		)
	}
	cfg.Database.MaxConnLifetime, err = requiredPositiveDuration(databaseMaxLifetimeEnv)
	if err != nil {
		return Config{}, err
	}
	cfg.Database.ConnectTimeout, err = requiredPositiveDuration(databaseConnectEnv)
	if err != nil {
		return Config{}, err
	}
	cfg.Database.QueryTimeout, err = requiredPositiveDuration(databaseQueryEnv)
	if err != nil {
		return Config{}, err
	}

	cfg.Position.CheckInterval, err = requiredPositiveDuration(positionCheckIntervalEnv)
	if err != nil {
		return Config{}, err
	}
	cfg.Position.ScanBatchSize, err = requiredInt32(positionsScanBatchSizeEnv, 1)
	if err != nil {
		return Config{}, err
	}
	cfg.Position.QueueSize, err = requiredInt32(positionsQueueSizeEnv, 1)
	if err != nil {
		return Config{}, err
	}
	cfg.Position.Workers, err = requiredInt32(positionsWorkersEnv, 1)
	if err != nil {
		return Config{}, err
	}
	cfg.Position.StaleAfter, err = requiredPositiveDuration(positionsStaleAfterEnv)
	if err != nil {
		return Config{}, err
	}
	cfg.Push, err = loadPushConfig()
	if err != nil {
		return Config{}, err
	}

	cfg.Position.StreamBufferSize, err = requiredInt32(positionStreamBufferSizeEnv, 1)
	if err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func loadPushConfig() (PushConfig, error) {
	var (
		cfg PushConfig
		err error
	)

	cfg.RequestTimeout, err = requiredPositiveDuration(pushRequestTimeoutEnv)
	if err != nil {
		return PushConfig{}, err
	}

	transport, err := requiredString(pushTransportEnv)
	if err != nil {
		return PushConfig{}, err
	}
	cfg.Transport = PushTransport(transport)

	switch cfg.Transport {
	case PushTransportGRPC:
		cfg.GRPCAddr, err = requiredString(pushGRPCAddrEnv)
	case PushTransportHTTP:
		cfg.HTTPURL, err = requiredString(pushHTTPURLEnv)
	default:
		return PushConfig{}, fmt.Errorf("%s must be http or grpc", pushTransportEnv)
	}
	if err != nil {
		return PushConfig{}, err
	}

	return cfg, nil
}

func loadBrokerConfig() (BrokerConfig, error) {
	var (
		cfg BrokerConfig
		err error
	)

	brokers, err := requiredString(brokerBrokersEnv)
	if err != nil {
		return BrokerConfig{}, err
	}
	cfg.Brokers = strings.Split(brokers, ",")

	cfg.EventsTopic, err = requiredString(tripEventsTopicEnv)
	if err != nil {
		return BrokerConfig{}, err
	}

	cfg.CommandsTopic, err = requiredString(tripCommandsTopicEnv)
	if err != nil {
		return BrokerConfig{}, err
	}

	cfg.DLQTopic, err = requiredString(tripCommandsDlqTopicEnv)
	if err != nil {
		return BrokerConfig{}, err
	}

	cfg.ConsumerGroup, err = requiredString(consumerGroupEnv)
	if err != nil {
		return BrokerConfig{}, err
	}

	return cfg, nil
}

func requiredString(name string) (string, error) {
	value, ok := os.LookupEnv(name)
	if !ok || strings.TrimSpace(value) == "" {
		return "", fmt.Errorf("%s is required", name)
	}

	return strings.TrimSpace(value), nil
}

func requiredPositiveDuration(name string) (time.Duration, error) {
	value, err := requiredString(name)
	if err != nil {
		return 0, err
	}

	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid duration: %w", name, err)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("%s must be greater than zero", name)
	}

	return duration, nil
}

func requiredInt32(name string, minimum int64) (int32, error) {
	value, err := requiredString(name)
	if err != nil {
		return 0, err
	}

	parsed, err := strconv.ParseInt(value, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid 32-bit integer: %w", name, err)
	}
	if parsed < minimum {
		return 0, fmt.Errorf("%s must be greater than or equal to %d", name, minimum)
	}

	return int32(parsed), nil
}

func parseLogLevel(value string) (slog.Level, error) {
	switch strings.ToLower(value) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("%s must be one of: debug, info, warn, error", logLevelEnv)
	}
}
