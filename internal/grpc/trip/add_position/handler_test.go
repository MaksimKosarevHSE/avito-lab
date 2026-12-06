package addposition_test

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
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/MaksimKosarevHSE/avito-lab/internal/domain/position"
	domaintrip "github.com/MaksimKosarevHSE/avito-lab/internal/domain/trip"
	tripv1 "github.com/MaksimKosarevHSE/avito-lab/internal/generated/trip/v1"
	grpcaddposition "github.com/MaksimKosarevHSE/avito-lab/internal/grpc/trip/add_position"
	createuc "github.com/MaksimKosarevHSE/avito-lab/internal/usecase/position/create"
)

func TestHandler_AddPosition(t *testing.T) {
	t.Parallel()

	controller := gomock.NewController(t)
	service := NewMockpositionCreator(controller)
	handler := grpcaddposition.New(service)

	tripID := uuid.New()
	recordedAt := time.Date(2026, time.December, 4, 13, 0, 0, 0, time.UTC)
	service.EXPECT().Create(gomock.Any(), createuc.Input{
		TripID:     tripID,
		Latitude:   55.75,
		Longitude:  37.62,
		RecordedAt: recordedAt,
	}).Return(position.Position{
		ID:         42,
		TripID:     tripID,
		Latitude:   55.75,
		Longitude:  37.62,
		RecordedAt: recordedAt,
	}, nil)

	response, err := handler.AddPosition(context.Background(), &tripv1.AddPositionRequest{
		TripId: tripID.String(),
		Coordinates: &tripv1.Coordinates{
			Latitude:  55.75,
			Longitude: 37.62,
		},
		RecordedAt: timestamppb.New(recordedAt),
	})

	require.NoError(t, err)
	assert.Equal(t, int64(42), response.GetId())
	assert.Equal(t, recordedAt, response.GetRecordedAt().AsTime())
}

func TestHandler_AddPosition_RequiresTimestamp(t *testing.T) {
	t.Parallel()

	controller := gomock.NewController(t)
	handler := grpcaddposition.New(NewMockpositionCreator(controller))

	_, err := handler.AddPosition(context.Background(), &tripv1.AddPositionRequest{
		TripId:      uuid.NewString(),
		Coordinates: &tripv1.Coordinates{},
	})

	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

func TestHandler_AddPosition_MapsServiceErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		serviceErr   error
		expectedCode codes.Code
	}{
		{name: "invalid position", serviceErr: position.ErrInvalidPosition, expectedCode: codes.InvalidArgument},
		{name: "trip not found", serviceErr: domaintrip.ErrTripNotFound, expectedCode: codes.NotFound},
		{name: "trip completed", serviceErr: domaintrip.ErrTripCompleted, expectedCode: codes.FailedPrecondition},
		{name: "internal error", serviceErr: assert.AnError, expectedCode: codes.Internal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			controller := gomock.NewController(t)
			service := NewMockpositionCreator(controller)
			handler := grpcaddposition.New(service)
			tripID := uuid.New()

			service.EXPECT().Create(gomock.Any(), gomock.Any()).Return(position.Position{}, tt.serviceErr)

			_, err := handler.AddPosition(context.Background(), &tripv1.AddPositionRequest{
				TripId: tripID.String(),
				Coordinates: &tripv1.Coordinates{
					Latitude: 55.75,
				},
				RecordedAt: timestamppb.Now(),
			})

			assert.Equal(t, tt.expectedCode, status.Code(err))
		})
	}
}
