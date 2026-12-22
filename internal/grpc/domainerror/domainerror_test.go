package domainerror_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc/codes"

	"github.com/MaksimKosarevHSE/avito-lab/internal/domain/position"
	"github.com/MaksimKosarevHSE/avito-lab/internal/domain/trip"
	"github.com/MaksimKosarevHSE/avito-lab/internal/grpc/domainerror"
)

func TestToStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		code codes.Code
	}{
		{
			name: "validation",
			err:  domainerror.NewValidationError("invalid field"),
			code: codes.InvalidArgument,
		},
		{name: "invalid trip", err: trip.ErrInvalidTrip, code: codes.InvalidArgument},
		{
			name: "invalid position",
			err:  position.ErrInvalidPosition,
			code: codes.InvalidArgument,
		},
		{name: "not found", err: trip.ErrTripNotFound, code: codes.NotFound},
		{name: "completed", err: trip.ErrTripCompleted, code: codes.FailedPrecondition},
		{name: "driver busy", err: trip.ErrDriverBusy, code: codes.AlreadyExists},
		{name: "wrapped", err: fmt.Errorf("wrapped: %w", trip.ErrTripNotFound), code: codes.NotFound},
		{name: "internal", err: assert.AnError, code: codes.Internal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.code, domainerror.ToStatus(tt.err).Code())
		})
	}
}
