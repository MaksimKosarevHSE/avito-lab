package listpositions_test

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
	grpclistpositions "github.com/MaksimKosarevHSE/avito-lab/internal/grpc/trip/list_positions"
)

func TestHandler_ListPositions_PassesFilters(t *testing.T) {
	t.Parallel()

	controller := gomock.NewController(t)
	service := NewMockpositionGetter(controller)
	handler := grpclistpositions.New(service)

	tripID := uuid.New()
	baseTime := time.Date(2026, time.December, 4, 14, 0, 0, 0, time.UTC)
	endTime := baseTime.Add(time.Minute)
	service.EXPECT().GetList(gomock.Any(), tripID, position.ListFilter{
		From: &baseTime, To: &endTime, Limit: 1,
	}).Return([]position.Position{
		{ID: 2, TripID: tripID, RecordedAt: baseTime},
	}, nil)

	response, err := handler.ListPositions(context.Background(), &tripv1.ListPositionsRequest{
		TripId: tripID.String(),
		From:   timestamppb.New(baseTime),
		To:     timestamppb.New(endTime),
		Limit:  1,
	})

	require.NoError(t, err)
	require.Len(t, response.GetPositions(), 1)
	assert.Equal(t, int64(2), response.GetPositions()[0].GetId())
}

func TestHandler_ListPositions_ValidatesRange(t *testing.T) {
	t.Parallel()

	controller := gomock.NewController(t)
	handler := grpclistpositions.New(NewMockpositionGetter(controller))

	now := time.Now().UTC()
	_, err := handler.ListPositions(context.Background(), &tripv1.ListPositionsRequest{
		TripId: uuid.NewString(),
		From:   timestamppb.New(now),
		To:     timestamppb.New(now.Add(-time.Minute)),
	})

	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

func TestHandler_ListPositions_MapsServiceErrors(t *testing.T) {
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
			service := NewMockpositionGetter(controller)
			handler := grpclistpositions.New(service)
			tripID := uuid.New()

			service.EXPECT().GetList(gomock.Any(), tripID, position.ListFilter{}).Return(nil, tt.serviceErr)

			_, err := handler.ListPositions(context.Background(), &tripv1.ListPositionsRequest{
				TripId: tripID.String(),
			})

			assert.Equal(t, tt.expectedCode, status.Code(err))
		})
	}
}
