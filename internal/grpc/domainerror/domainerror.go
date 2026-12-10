package domainerror

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/MaksimKosarevHSE/avito-lab/internal/domain/position"
	domaintrip "github.com/MaksimKosarevHSE/avito-lab/internal/domain/trip"
)

func ToStatus(err error) *status.Status {
	var validationErr *ValidationError

	switch {
	case err == nil:
		return status.New(codes.OK, "")
	case errors.As(err, &validationErr):
		return status.New(codes.InvalidArgument, validationErr.Message)
	case errors.Is(err, context.Canceled):
		return status.New(codes.Canceled, context.Canceled.Error())
	case errors.Is(err, context.DeadlineExceeded):
		return status.New(codes.DeadlineExceeded, context.DeadlineExceeded.Error())
	case errors.Is(err, domaintrip.ErrInvalidTrip), errors.Is(err, position.ErrInvalidPosition):
		return status.New(codes.InvalidArgument, err.Error())
	case errors.Is(err, domaintrip.ErrTripNotFound):
		return status.New(codes.NotFound, err.Error())
	case errors.Is(err, domaintrip.ErrTripCompleted):
		return status.New(codes.FailedPrecondition, err.Error())
	case errors.Is(err, domaintrip.ErrDriverBusy),
		errors.Is(err, domaintrip.ErrIdempotencyConflict):
		return status.New(codes.AlreadyExists, err.Error())
	default:
		return internalError()
	}
}

func ToProtoError(err error) error {
	return ToStatus(err).Err()
}

func internalError() *status.Status {
	return status.New(codes.Internal, "internal server error")
}
