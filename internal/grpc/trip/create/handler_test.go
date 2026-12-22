package create_test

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
	grpccreate "github.com/MaksimKosarevHSE/avito-lab/internal/grpc/trip/create"
	createuc "github.com/MaksimKosarevHSE/avito-lab/internal/usecase/trip/create"
)

func TestHandler_CreateTrip(t *testing.T) {
	t.Parallel()

	controller := gomock.NewController(t)
	service := NewMocktripCreator(controller)
	handler := grpccreate.New(service)

	userID := uuid.New()
	driverID := uuid.New()
	tripID := uuid.New()
	startedAt := time.Date(2026, time.December, 4, 10, 0, 0, 0, time.UTC)

	service.EXPECT().Create(gomock.Any(), createuc.CreateInput{
		UserID:         userID,
		DriverID:       driverID,
		StartLatitude:  55.75,
		StartLongitude: 37.62,
		EndLatitude:    55.80,
		EndLongitude:   37.70,
		Price:          1000,
	}).Return(createuc.CreateResult{Trip: domaintrip.Trip{
		ID:             tripID,
		UserID:         userID,
		DriverID:       driverID,
		StartLatitude:  55.75,
		StartLongitude: 37.62,
		EndLatitude:    55.80,
		EndLongitude:   37.70,
		Price:          1000,
		Status:         domaintrip.StatusActive,
		StartedAt:      startedAt,
	}}, nil)

	response, err := handler.CreateTrip(context.Background(), &tripv1.CreateTripRequest{
		UserId:   userID.String(),
		DriverId: driverID.String(),
		StartPoint: &tripv1.Coordinates{
			Latitude:  55.75,
			Longitude: 37.62,
		},
		EndPoint: &tripv1.Coordinates{
			Latitude:  55.80,
			Longitude: 37.70,
		},
		Price: 1000,
	})

	require.NoError(t, err)
	assert.Equal(t, tripID.String(), response.GetId())
	assert.Equal(t, tripv1.Trip_TRIP_STATUS_ACTIVE, response.GetStatus())
	assert.Nil(t, response.GetFinishedAt())
	assert.Nil(t, response.GetLastPositionAt())
}

func TestHandler_CreateTrip_ValidatesRequest(t *testing.T) {
	t.Parallel()

	controller := gomock.NewController(t)
	handler := grpccreate.New(NewMocktripCreator(controller))

	_, err := handler.CreateTrip(context.Background(), &tripv1.CreateTripRequest{
		UserId:   uuid.NewString(),
		DriverId: uuid.NewString(),
	})

	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

func TestHandler_CreateTrip_MapsServiceErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		serviceErr   error
		expectedCode codes.Code
	}{
		{name: "driver is busy", serviceErr: domaintrip.ErrDriverBusy, expectedCode: codes.AlreadyExists},
		{name: "internal error", serviceErr: assert.AnError, expectedCode: codes.Internal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			controller := gomock.NewController(t)
			service := NewMocktripCreator(controller)
			handler := grpccreate.New(service)

			service.EXPECT().Create(gomock.Any(), gomock.Any()).Return(createuc.CreateResult{}, tt.serviceErr)

			_, err := handler.CreateTrip(context.Background(), &tripv1.CreateTripRequest{
				UserId:   uuid.NewString(),
				DriverId: uuid.NewString(),
				StartPoint: &tripv1.Coordinates{
					Latitude: 55.75,
				},
				EndPoint: &tripv1.Coordinates{
					Latitude: 55.80,
				},
				Price: 1000,
			})

			assert.Equal(t, tt.expectedCode, status.Code(err))
		})
	}
}
