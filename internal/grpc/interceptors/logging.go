package interceptors

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func Logging(logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		startedAt := time.Now()
		logger.InfoContext(ctx, "start handle gRPC request", "method", info.FullMethod)

		response, err := handler(ctx, req)

		code := status.Code(err)
		args := []any{
			"method", info.FullMethod,
			"code", code,
			"duration_ms", time.Since(startedAt).Milliseconds(),
		}

		if code == codes.Internal || code == codes.Unknown {
			logger.ErrorContext(ctx, "gRPC request handled", args...)
		} else {
			logger.InfoContext(ctx, "grpc request handled", args...)
		}

		return response, err
	}
}

func StreamLogging(logger *slog.Logger) grpc.StreamServerInterceptor {
	return func(service any, stream grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		startedAt := time.Now()
		logger.InfoContext(stream.Context(), "start handle gRPC stream", "method", info.FullMethod)

		err := handler(service, stream)

		code := status.Code(err)
		args := []any{
			"method", info.FullMethod,
			"code", code,
			"duration_ms", time.Since(startedAt).Milliseconds(),
		}

		if code == codes.Internal || code == codes.Unknown {
			logger.ErrorContext(stream.Context(), "gRPC stream handled", args...)
		} else {
			logger.InfoContext(stream.Context(), "gRPC stream handled", args...)
		}

		return err
	}
}
