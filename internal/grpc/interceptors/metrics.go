package interceptors

import (
	"context"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

type GRPCMetrics struct {
	duration metric.Float64Histogram
}

func NewGRPCMetrics(meter metric.Meter) (*GRPCMetrics, error) {
	duration, err := meter.Float64Histogram(
		"rpc.server.duration",
		metric.WithUnit("s"),
		metric.WithDescription("Duration of grpc request"),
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
		return nil, err
	}

	return &GRPCMetrics{
		duration: duration,
	}, nil
}

func (m *GRPCMetrics) UnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		startedAt := time.Now()

		response, err := handler(ctx, req)

		m.duration.Record(
			ctx,
			time.Since(startedAt).Seconds(),
			metric.WithAttributes(
				attribute.String("rpc.method", info.FullMethod),
				attribute.String("rpc.grpc.status_code", status.Code(err).String()),
			),
		)

		return response, err
	}
}

func (m *GRPCMetrics) StreamInterceptor() grpc.StreamServerInterceptor {
	return func(service any, stream grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		startedAt := time.Now()

		err := handler(service, stream)

		m.duration.Record(
			stream.Context(),
			time.Since(startedAt).Seconds(),
			metric.WithAttributes(
				attribute.String("rpc.method", info.FullMethod),
				attribute.String("rpc.grpc.status_code", status.Code(err).String()),
			),
		)

		return err
	}
}
