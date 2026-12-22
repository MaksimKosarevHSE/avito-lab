package grpc

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	metricnoop "go.opentelemetry.io/otel/metric/noop"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	pushv1 "github.com/MaksimKosarevHSE/avito-lab/internal/generated/push/v1"
)

type PushGRPCClient struct {
	connection     *grpc.ClientConn
	client         pushv1.PushServiceClient
	requestTimeout time.Duration
	requests       metric.Int64Counter
	duration       metric.Float64Histogram
	logger         *slog.Logger
}

func NewPushGRPCClient(
	address string,
	requestTimeout time.Duration,
	meter metric.Meter,
	tracerProvider trace.TracerProvider,
	logger *slog.Logger,
) (*PushGRPCClient, error) {
	connection, err := grpc.NewClient(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler(
			otelgrpc.WithTracerProvider(tracerProvider),
			otelgrpc.WithMeterProvider(metricnoop.NewMeterProvider()),
			otelgrpc.WithPropagators(otel.GetTextMapPropagator()),
		)),
	)
	if err != nil {
		return nil, fmt.Errorf("create push gRPC connection: %w", err)
	}

	requests, err := meter.Int64Counter("tripgo.push.requests")
	if err != nil {
		_ = connection.Close()
		return nil, fmt.Errorf("create push request counter: %w", err)
	}
	duration, err := meter.Float64Histogram(
		"rpc.client.duration",
		metric.WithUnit("s"),
		metric.WithExplicitBucketBoundaries(
			0.005,
			0.01,
			0.025,
			0.05,
			0.075,
			0.1,
			0.25,
			0.5,
			0.75,
			1,
			2.5,
			5,
			7.5,
			10,
		),
	)
	if err != nil {
		_ = connection.Close()
		return nil, fmt.Errorf("create push request duration histogram: %w", err)
	}

	return &PushGRPCClient{
		connection:     connection,
		client:         pushv1.NewPushServiceClient(connection),
		requestTimeout: requestTimeout,
		requests:       requests,
		duration:       duration,
		logger:         logger,
	}, nil
}

var (
	ErrServiceUnavailable = errors.New("push service unavailable")
	ErrRequestError       = errors.New("push service respond invalid argument status")
	ErrUnexpectedResponse = errors.New("push service respond unexpected error")
)

func (c *PushGRPCClient) PushPosition(ctx context.Context, tripID, driverID uuid.UUID) error {
	data := map[string]string{"trip_id": tripID.String()}

	request := pushv1.SendPushRequest{
		RequestId:   uuid.NewString(),
		Data:        data,
		RecipientId: driverID.String(),
		Kind:        pushv1.PushKind_PUSH_KIND_REQUEST_POSITION,
	}

	callCtx, cancel := context.WithTimeout(ctx, c.requestTimeout)
	defer cancel()

	startedAt := time.Now()
	_, err := c.client.SendPush(callCtx, &request)
	code := status.Code(err)
	attributes := metric.WithAttributes(
		attribute.String("rpc.method", pushv1.PushService_SendPush_FullMethodName),
		attribute.String("rpc.grpc.status_code", code.String()),
	)

	c.requests.Add(ctx, 1, attributes)
	c.duration.Record(ctx, time.Since(startedAt).Seconds(), attributes)

	if err == nil {
		return nil
	}

	switch code {
	case codes.Unavailable:
		c.logger.WarnContext(ctx, "push service unavailable", "grpc_code", code.String())
	case codes.DeadlineExceeded:
		c.logger.WarnContext(ctx, "push request deadline exceeded", "grpc_code", code.String())
	case codes.ResourceExhausted:
		c.logger.WarnContext(ctx, "push service resource exhausted", "grpc_code", code.String())
	}

	switch code {
	case codes.Internal, codes.Unavailable:
		return fmt.Errorf("%w: status code %d", ErrServiceUnavailable, code)
	case codes.InvalidArgument:
		return fmt.Errorf("%w: status code %d", ErrRequestError, code)
	default:
		return fmt.Errorf("%w: status code %d", ErrUnexpectedResponse, code)
	}
}

func (c *PushGRPCClient) Close() error {
	return c.connection.Close()
}
