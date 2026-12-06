package finish_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	domaintrip "github.com/MaksimKosarevHSE/avito-lab/internal/domain/trip"
	tripv1 "github.com/MaksimKosarevHSE/avito-lab/internal/generated/trip/v1"
	grpcfinish "github.com/MaksimKosarevHSE/avito-lab/internal/grpc/trip/finish"
)

func TestHandler_FinishTrip(t *testing.T) {
	t.Parallel()

	controller := gomock.NewController(t)
	service := NewMocktripFinisher(controller)
	handler := grpcfinish.New(service)

	tripID := uuid.New()
	finishedAt := time.Date(2026, time.December, 4, 12, 0, 0, 0, time.UTC)
	service.EXPECT().Finish(gomock.Any(), tripID).Return(domaintrip.Trip{
		ID:         tripID,
		Status:     domaintrip.StatusCompleted,
		StartedAt:  finishedAt.Add(-time.Hour),
		FinishedAt: &finishedAt,
	}, nil)

	response, err := handler.FinishTrip(context.Background(), &tripv1.FinishTripRequest{
		TripId: tripID.String(),
	})

	require.NoError(t, err)
	assert.Equal(t, tripv1.Trip_TRIP_STATUS_COMPLETED, response.GetStatus())
	assert.Equal(t, finishedAt, response.GetFinishedAt().AsTime())
}

func TestHandler_FinishTrip_RejectsInvalidID(t *testing.T) {
	t.Parallel()

	controller := gomock.NewController(t)
	handler := grpcfinish.New(NewMocktripFinisher(controller))

	_, err := handler.FinishTrip(context.Background(), &tripv1.FinishTripRequest{
		TripId: "not-a-uuid",
	})

	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

func TestHandler_FinishTrip_MapsServiceErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		serviceErr   error
		expectedCode codes.Code
	}{
		{name: "trip not found", serviceErr: domaintrip.ErrTripNotFound, expectedCode: codes.NotFound},
		{name: "trip completed", serviceErr: domaintrip.ErrTripCompleted, expectedCode: codes.FailedPrecondition},
		{name: "internal error", serviceErr: assert.AnError, expectedCode: codes.Internal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			controller := gomock.NewController(t)
			service := NewMocktripFinisher(controller)
			handler := grpcfinish.New(service)
			tripID := uuid.New()

			service.EXPECT().Finish(gomock.Any(), tripID).Return(domaintrip.Trip{}, tt.serviceErr)

			_, err := handler.FinishTrip(context.Background(), &tripv1.FinishTripRequest{
				TripId: tripID.String(),
			})

			assert.Equal(t, tt.expectedCode, status.Code(err))
		})
	}
}
