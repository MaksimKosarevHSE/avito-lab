package get_test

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
	grpcget "github.com/MaksimKosarevHSE/avito-lab/internal/grpc/trip/get"
)

func TestHandler_GetTrip(t *testing.T) {
	t.Parallel()

	controller := gomock.NewController(t)
	service := NewMocktripGetter(controller)
	handler := grpcget.New(service)

	tripID := uuid.New()
	finishedAt := time.Date(2026, time.December, 4, 11, 0, 0, 0, time.UTC)
	service.EXPECT().Get(gomock.Any(), tripID).Return(domaintrip.Trip{
		ID:         tripID,
		Status:     domaintrip.StatusCompleted,
		StartedAt:  finishedAt.Add(-time.Hour),
		FinishedAt: &finishedAt,
	}, nil)

	response, err := handler.GetTrip(context.Background(), &tripv1.GetTripRequest{
		TripId: tripID.String(),
	})

	require.NoError(t, err)
	assert.Equal(t, tripID.String(), response.GetId())
	assert.Equal(t, tripv1.Trip_TRIP_STATUS_COMPLETED, response.GetStatus())
	assert.Equal(t, finishedAt, response.GetFinishedAt().AsTime())
}

func TestHandler_GetTrip_RejectsInvalidID(t *testing.T) {
	t.Parallel()

	controller := gomock.NewController(t)
	handler := grpcget.New(NewMocktripGetter(controller))

	_, err := handler.GetTrip(context.Background(), &tripv1.GetTripRequest{
		TripId: "not-a-uuid",
	})

	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

func TestHandler_GetTrip_MapsServiceErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		serviceErr   error
		expectedCode codes.Code
	}{
		{name: "trip not found", serviceErr: domaintrip.ErrTripNotFound, expectedCode: codes.NotFound},
		{name: "internal error", serviceErr: assert.AnError, expectedCode: codes.Internal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			controller := gomock.NewController(t)
			service := NewMocktripGetter(controller)
			handler := grpcget.New(service)
			tripID := uuid.New()

			service.EXPECT().Get(gomock.Any(), tripID).Return(domaintrip.Trip{}, tt.serviceErr)

			_, err := handler.GetTrip(context.Background(), &tripv1.GetTripRequest{
				TripId: tripID.String(),
			})

			assert.Equal(t, tt.expectedCode, status.Code(err))
		})
	}
}
